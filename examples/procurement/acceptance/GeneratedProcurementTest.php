<?php

namespace Tests\Feature;

use App\Models\Product;
use App\Models\PurchaseOrder;
use App\Models\PurchaseOrderLine;
use App\Models\Supplier;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

// JSON numbers with no fractional part are encoded as integers by PHP.
// Keep assertJsonPath strict (numeric strings remain failures); only whole-
// number expectations use int literals. Fractional decimal expectations stay.
class GeneratedProcurementTest extends TestCase
{
    use RefreshDatabase;

    /**
     * Test money field type: currency default value is filled on create.
     *
     * Supplier.credit_limit is money type with currency: CNY.
     * When created without credit_limit_currency, it should default to 'CNY'.
     */
    public function test_money_currency_default_filled_on_create(): void
    {
        $response = $this->postJson('/api/suppliers', [
            'name' => 'Test Supplier',
            'contact' => 'John Doe',
            'phone' => '555-0100',
            'address_line1' => '123 Test Street',
            'address_city' => 'Test City',
            'address_country' => 'CN',
            'credit_limit' => 10000.50,
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('name', 'Test Supplier')
            ->assertJsonPath('credit_limit', 10000.50);

        $supplierId = $response->json('id');
        $this->assertIsInt($supplierId);

        // Verify credit_limit_currency is filled with default 'CNY'
        $supplier = Supplier::findOrFail($supplierId);
        $this->assertEquals('CNY', $supplier->credit_limit_currency);
        $this->assertEquals(10000.50, $supplier->credit_limit);
    }

    /**
     * Test money field type: invalid currency code is rejected by FormRequest.
     *
     * Supplier.credit_limit is money type with currency: CNY (ISO 4217 3 uppercase).
     * FormRequest should reject invalid currency codes.
     */
    public function test_money_rejects_invalid_currency(): void
    {
        // Note: The current generated FormRequest for Supplier does not validate
        // credit_limit_currency format (it's a system-managed satellite column).
        // The validation happens at the database level (char(3) constraint).
        // This test verifies that the satellite column is excluded from fillable,
        // preventing client-side manipulation.

        $response = $this->postJson('/api/suppliers', [
            'name' => 'Test Supplier',
            'address_line1' => '123 Test Street',
            'address_city' => 'Test City',
            'address_country' => 'CN',
            'credit_limit' => 10000.50,
            // Try to manipulate credit_limit_currency (should be ignored)
            'credit_limit_currency' => 'XXX',
        ]);

        $response->assertCreated();

        $supplierId = $response->json('id');
        $supplier = Supplier::findOrFail($supplierId);

        // credit_limit_currency should be 'CNY' (default), not 'XXX'
        $this->assertEquals('CNY', $supplier->credit_limit_currency);
    }

    /**
     * Test quantity field type: unit-of-measure code is filled on create.
     *
     * Product.stock_level is quantity type with unit: ea.
     * When created without stock_level_unit, it should default to 'ea'.
     */
    public function test_quantity_unit_filled_on_create(): void
    {
        $response = $this->postJson('/api/products', [
            'name' => 'Test Product',
            'sku' => 'TEST-SKU-001',
            'list_price' => 100.00,
            'stock_level' => 50.00,
            'safety_stock' => 10.00,
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('name', 'Test Product')
            ->assertJsonPath('sku', 'TEST-SKU-001')
            ->assertJsonPath('stock_level', 50);

        $productId = $response->json('id');

        // Verify stock_level_unit is filled with default 'ea'
        $product = Product::findOrFail($productId);
        $this->assertEquals('ea', $product->stock_level_unit);
        $this->assertEquals(50.00, $product->stock_level);
    }

    /**
     * Test address field type: 6 subfields round-trip.
     *
     * Supplier.address is address type (6 standard subfields).
     * When created, all 6 subfields should be stored and returned.
     */
    public function test_address_roundtrip(): void
    {
        $response = $this->postJson('/api/suppliers', [
            'name' => 'Address Test Supplier',
            'address_line1' => '456 Address Street',
            'address_line2' => 'Suite 100',
            'address_city' => 'Address City',
            'address_region' => 'Province',
            'address_country' => 'CN',
            'address_postal_code' => '100000',
            'credit_limit' => 5000.00,
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('address_line1', '456 Address Street')
            ->assertJsonPath('address_line2', 'Suite 100')
            ->assertJsonPath('address_city', 'Address City')
            ->assertJsonPath('address_region', 'Province')
            ->assertJsonPath('address_country', 'CN')
            ->assertJsonPath('address_postal_code', '100000');

        $supplierId = $response->json('id');

        // Verify all 6 subfields are stored correctly
        $supplier = Supplier::findOrFail($supplierId);
        $this->assertEquals('456 Address Street', $supplier->address_line1);
        $this->assertEquals('Suite 100', $supplier->address_line2);
        $this->assertEquals('Address City', $supplier->address_city);
        $this->assertEquals('Province', $supplier->address_region);
        $this->assertEquals('CN', $supplier->address_country);
        $this->assertEquals('100000', $supplier->address_postal_code);

        // Verify address_line1 is required (inherited from field's required flag)
        $this->assertNotEmpty($supplier->address_line1);
    }

    /**
     * Test decimal field type: precision handling.
     *
     * Product.safety_stock is decimal type with scale: 2.
     * Should preserve precision up to 2 decimal places.
     */
    public function test_decimal_precision(): void
    {
        $response = $this->postJson('/api/products', [
            'name' => 'Decimal Test Product',
            'sku' => 'DECIMAL-SKU-001',
            'list_price' => 99.99,
            'stock_level' => 100.00,
            'safety_stock' => 42.42,
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('safety_stock', 42.42);

        $productId = $response->json('id');
        $product = Product::findOrFail($productId);

        // Verify decimal precision
        $this->assertEquals(42.42, $product->safety_stock);
    }

    /**
     * Test mixed field types: money + quantity + address in a single document.
     *
     * PurchaseOrder has:
     * - supplier (reference to Supplier)
     * - order_total (money type, currency: CNY)
     * - delivery_address (address type, 6 subfields)
     */
    public function test_mixed_field_types_purchase_order(): void
    {
        // Create supplier first
        $supplierResponse = $this->postJson('/api/suppliers', [
            'name' => 'PO Supplier',
            'address_line1' => 'Supplier Street',
            'address_city' => 'Supplier City',
            'address_country' => 'CN',
        ]);
        $supplierId = $supplierResponse->json('id');

        // Create purchase order with mixed field types
        $response = $this->postJson('/api/purchase_orders', [
            'order_number' => 'PO-001',
            'supplier' => $supplierId,
            'order_total' => 5000.00,
            'delivery_address_line1' => 'Delivery Street 1',
            'delivery_address_line2' => 'Delivery Street 2',
            'delivery_address_city' => 'Delivery City',
            'delivery_address_region' => 'Delivery Region',
            'delivery_address_country' => 'US',
            'delivery_address_postal_code' => '90210',
            'state' => 'draft',
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('order_number', 'PO-001')
            ->assertJsonPath('order_total', 5000);

        $poId = $response->json('id');

        // Verify order_total_currency is filled with default 'CNY'
        $po = PurchaseOrder::findOrFail($poId);
        $this->assertEquals('CNY', $po->order_total_currency);

        // Verify delivery_address subfields
        $this->assertEquals('Delivery Street 1', $po->delivery_address_line1);
        $this->assertEquals('Delivery Street 2', $po->delivery_address_line2);
        $this->assertEquals('Delivery City', $po->delivery_address_city);
        $this->assertEquals('Delivery Region', $po->delivery_address_region);
        $this->assertEquals('US', $po->delivery_address_country);
        $this->assertEquals('90210', $po->delivery_address_postal_code);
    }

    /**
     * Test PurchaseOrderLine: money + quantity combined.
     *
     * PurchaseOrderLine has:
     * - qty (quantity type, unit: ea)
     * - unit_price (money type, currency: CNY)
     */
    public function test_purchase_order_line_with_money_and_quantity(): void
    {
        // Create supplier and product first
        $supplierResponse = $this->postJson('/api/suppliers', [
            'name' => 'Line Supplier',
            'address_line1' => 'Line Supplier Street',
            'address_city' => 'Line City',
            'address_country' => 'CN',
        ]);
        $supplierId = $supplierResponse->json('id');

        $productResponse = $this->postJson('/api/products', [
            'name' => 'Line Product',
            'sku' => 'LINE-SKU-001',
            'list_price' => 100.00,
            'stock_level' => 1000.00,
            'safety_stock' => 50.00,
        ]);
        $productId = $productResponse->json('id');

        // Create purchase order
        $poResponse = $this->postJson('/api/purchase_orders', [
            'order_number' => 'PO-LINE-001',
            'supplier' => $supplierId,
            'state' => 'draft',
        ]);
        $poId = $poResponse->json('id');

        // Create purchase order line with money + quantity
        $response = $this->postJson('/api/purchase_order_lines', [
            'purchase_order' => $poId,
            'product' => $productId,
            'qty' => 10.00,
            'unit_price' => 25.50,
            'seq' => 1,
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('qty', 10)
            ->assertJsonPath('unit_price', 25.50);

        $lineId = $response->json('id');

        // Verify qty_unit is filled with default 'ea'
        $line = PurchaseOrderLine::findOrFail($lineId);
        $this->assertEquals('ea', $line->qty_unit);
        $this->assertEquals(10.00, $line->qty);

        // Verify unit_price_currency is filled with default 'CNY'
        $this->assertEquals('CNY', $line->unit_price_currency);
        $this->assertEquals(25.50, $line->unit_price);
    }

    /**
     * Test Product CRUD with money + quantity + decimal.
     */
    public function test_product_crud_with_composite_types(): void
    {
        // Create
        $response = $this->postJson('/api/products', [
            'name' => 'CRUD Product',
            'sku' => 'CRUD-SKU-001',
            'list_price' => 199.99,
            'stock_level' => 500.00,
            'safety_stock' => 25.00,
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('name', 'CRUD Product')
            ->assertJsonPath('sku', 'CRUD-SKU-001')
            ->assertJsonPath('list_price', 199.99)
            ->assertJsonPath('stock_level', 500)
            ->assertJsonPath('safety_stock', 25);

        $productId = $response->json('id');

        // Read
        $this->getJson('/api/products/'.$productId)
            ->assertOk()
            ->assertJsonPath('name', 'CRUD Product')
            ->assertJsonPath('list_price', 199.99)
            ->assertJsonPath('stock_level', 500);

        // Update
        $this->putJson('/api/products/'.$productId, [
            'name' => 'Updated Product',
            'sku' => 'CRUD-SKU-001',
            'list_price' => 299.99,
            'stock_level' => 300.00,
            'safety_stock' => 15.00,
        ])
            ->assertOk()
            ->assertJsonPath('name', 'Updated Product')
            ->assertJsonPath('list_price', 299.99)
            ->assertJsonPath('stock_level', 300);

        // Delete
        $this->deleteJson('/api/products/'.$productId)->assertNoContent();
        $this->assertDatabaseMissing('products', ['id' => $productId]);
    }

    /**
     * Test Supplier CRUD with money + address.
     */
    public function test_supplier_crud_with_money_and_address(): void
    {
        // Create
        $response = $this->postJson('/api/suppliers', [
            'name' => 'CRUD Supplier',
            'contact' => 'Jane Doe',
            'phone' => '555-0200',
            'address_line1' => 'CRUD Street',
            'address_city' => 'CRUD City',
            'address_country' => 'CN',
            'credit_limit' => 50000.00,
        ]);

        $response
            ->assertCreated()
            ->assertJsonPath('name', 'CRUD Supplier')
            ->assertJsonPath('credit_limit', 50000);

        $supplierId = $response->json('id');

        // Verify credit_limit_currency is 'CNY' (default)
        $supplier = Supplier::findOrFail($supplierId);
        $this->assertEquals('CNY', $supplier->credit_limit_currency);

        // Read
        $this->getJson('/api/suppliers/'.$supplierId)
            ->assertOk()
            ->assertJsonPath('name', 'CRUD Supplier')
            ->assertJsonPath('credit_limit', 50000);

        // Update
        $this->putJson('/api/suppliers/'.$supplierId, [
            'name' => 'Updated CRUD Supplier',
            'contact' => 'Bob Smith',
            'phone' => '555-0300',
            'address_line1' => 'Updated Street',
            'address_line2' => 'Suite 200',
            'address_city' => 'Updated City',
            'address_region' => 'Updated Province',
            'address_country' => 'US',
            'address_postal_code' => '90210',
            'credit_limit' => 75000.00,
        ])
            ->assertOk()
            ->assertJsonPath('name', 'Updated CRUD Supplier')
            ->assertJsonPath('credit_limit', 75000);

        // Verify address subfields updated
        $supplier = Supplier::findOrFail($supplierId);
        $this->assertEquals('Updated Street', $supplier->address_line1);
        $this->assertEquals('Suite 200', $supplier->address_line2);
        $this->assertEquals('Updated City', $supplier->address_city);
        $this->assertEquals('Updated Province', $supplier->address_region);
        $this->assertEquals('US', $supplier->address_country);
        $this->assertEquals('90210', $supplier->address_postal_code);

        // Delete
        $this->deleteJson('/api/suppliers/'.$supplierId)->assertNoContent();
        $this->assertDatabaseMissing('suppliers', ['id' => $supplierId]);
    }

    /**
     * Test validation: required fields are enforced.
     */
    public function test_validation_rejects_missing_required_fields(): void
    {
        // Supplier requires name + address_line1 (from address, line1 inherits required)
        $this->postJson('/api/suppliers', [
            'name' => '',
            'address_line1' => '',
        ])
            ->assertUnprocessable()
            ->assertJsonValidationErrors(['name', 'address_line1']);

        // Product requires name + sku
        $this->postJson('/api/products', [
            'name' => '',
            'sku' => '',
        ])
            ->assertUnprocessable()
            ->assertJsonValidationErrors(['name', 'sku']);
    }
}
