<?php
namespace Tests\Feature;

use App\Models\{Tenant, Partner, Product, SalesOrder, OrderLine, DeliveryOrder, DeliveryOrderLine, User};
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class GeneratedDocumentFlowTest extends TestCase
{
    use RefreshDatabase;

    private function fixture(): array
    {
        $tenant = Tenant::create(['code' => 'DF', 'name' => 'Document flow']);
        $partner = Partner::create(['tenant_id' => $tenant->id, 'name' => 'Customer']);
        $product = Product::create(['tenant_id' => $tenant->id, 'sku' => 'DF', 'name' => 'Lamp', 'unit_price_cents' => 800]);
        $user = User::factory()->create();
        $user->forceFill(['role' => 'warehouse', 'tenant_id' => $tenant->id]);
        $order = SalesOrder::create(['tenant_id' => $tenant->id, 'partner_id' => $partner->id, 'owner' => (string) $user->id, 'state' => 'approved']);
        OrderLine::create(['tenant_id' => $tenant->id, 'sales_order_id' => $order->id, 'product_id' => $product->id, 'qty' => 4, 'unit_price_cents' => 800, 'seq' => 2]);
        return [$user, $order, $partner, $product, $tenant];
    }

    public function test_declared_derive_copies_header_lines_and_rejects_rederive(): void
    {
        [$user, $order, $partner, $product, $tenant] = $this->fixture();
        $response = $this->actingAs($user)->postJson('/api/sales_orders/'.$order->id.'/derive/ship_from_order')->assertSuccessful();
        $delivery = DeliveryOrder::sole();
        $this->assertSame('pending', $delivery->state);
        $this->assertEquals($partner->id, $delivery->partner_id);
        $this->assertEquals($order->id, $delivery->sales_order_id);
        $this->assertEquals($tenant->id, $delivery->tenant_id);
        $this->assertSame((string) $user->id, $delivery->owner);
        $line = DeliveryOrderLine::sole();
        $this->assertEquals($delivery->id, $line->delivery_order_id);
        $this->assertEquals($product->id, $line->product_id);
        $this->assertEquals(4, $line->shipped_qty);
        $this->assertEquals(2, $line->seq);
        $this->assertEquals($tenant->id, $line->tenant_id);
        $this->actingAs($user)->postJson('/api/sales_orders/'.$order->id.'/derive/ship_from_order')->assertStatus(422);
        $this->assertSame(1, DeliveryOrder::count());
        $this->assertSame(1, DeliveryOrderLine::count());
    }

    public function test_source_gate_and_unknown_action_do_not_write(): void
    {
        [$user, $order] = $this->fixture();
        $order->update(['state' => 'draft']);
        $this->actingAs($user)->postJson('/api/sales_orders/'.$order->id.'/derive/ship_from_order')->assertStatus(422);
        $this->actingAs($user)->postJson('/api/sales_orders/'.$order->id.'/derive/unknown')->assertStatus(422);
        $this->assertSame(0, DeliveryOrder::count());
        $this->assertSame(0, DeliveryOrderLine::count());
    }

    public function test_target_create_authorization_is_required(): void
    {
        [$user, $order] = $this->fixture();
        $user->forceFill(['role' => 'sales']);
        $this->actingAs($user)->postJson('/api/sales_orders/'.$order->id.'/derive/ship_from_order')->assertStatus(403);
        $this->assertSame(0, DeliveryOrder::count());
    }
}
