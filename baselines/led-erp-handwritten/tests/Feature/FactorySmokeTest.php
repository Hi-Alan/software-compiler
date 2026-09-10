<?php

namespace Tests\Feature;

use App\Models\Linkman;
use App\Models\OrderLine;
use App\Models\Partner;
use App\Models\Product;
use App\Models\ProductCategory;
use App\Models\Quotation;
use App\Models\QuotationLine;
use App\Models\SalesOrder;
use App\Models\User;
use Database\Seeders\RolesAndAbilitiesSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

/**
 * M1-4 Factory acceptance: every entity model exposes a working factory
 * (plan M1-4 acceptance — HasFactory lives on BaseModel). Also anchors the
 * cascade/computed semantics factories rely on (OrderLine line_total_cents
 * is computed by the model booted hook, not the factory).
 */
class FactorySmokeTest extends TestCase
{
    use RefreshDatabase;

    public function test_all_entity_factories_create(): void
    {
        $this->seed(RolesAndAbilitiesSeeder::class);
        $user = User::factory()->create();

        $partner = Partner::factory()->create();
        $category = ProductCategory::factory()->create();
        $product = Product::factory()->create(['product_category_id' => $category->id]);
        $linkman = Linkman::factory()->create(['partner_id' => $partner->id]);

        $quotation = Quotation::factory()->create(['partner_id' => $partner->id, 'owner' => $user->id]);
        $qLine = QuotationLine::factory()->create([
            'quotation_id' => $quotation->id,
            'product_id' => $product->id,
            'qty' => 3,
            'unit_price_cents' => 1000,
        ]);

        $order = SalesOrder::factory()->create([
            'partner_id' => $partner->id,
            'source_quote_id' => $quotation->id,
            'owner' => $user->id,
        ]);
        $oLine = OrderLine::factory()->create([
            'sales_order_id' => $order->id,
            'product_id' => $product->id,
            'qty' => 5,
            'unit_price_cents' => 2000,
        ]);

        $this->assertDatabaseHas('m_partner', ['id' => $partner->id]);
        $this->assertDatabaseHas('m_product_category', ['id' => $category->id]);
        $this->assertDatabaseHas('m_product', ['id' => $product->id, 'status' => 'active']);
        $this->assertDatabaseHas('m_linkman', ['id' => $linkman->id]);
        $this->assertDatabaseHas('m_quotation', ['id' => $quotation->id, 'state' => 'draft', 'owner' => $user->id]);
        $this->assertDatabaseHas('m_quotation_line', ['id' => $qLine->id]);
        $this->assertDatabaseHas('m_sales_order', ['id' => $order->id, 'state' => 'draft', 'owner' => $user->id]);
        $this->assertDatabaseHas('m_sales_order_line', ['id' => $oLine->id]);

        // computed 由模型 booted 计算（非 factory）
        $this->assertSame(3000, $qLine->refresh()->line_total_cents);
        $this->assertSame(10000, $oLine->refresh()->line_total_cents);
    }
}
