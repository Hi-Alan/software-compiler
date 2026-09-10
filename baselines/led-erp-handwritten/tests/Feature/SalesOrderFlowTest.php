<?php

namespace Tests\Feature;

use App\Models\OrderLine;
use App\Models\Partner;
use App\Models\Product;
use App\Models\SalesOrder;
use App\Models\User;
use Database\Seeders\RolesAndAbilitiesSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

/**
 * M1-4 SalesOrder stack end-to-end (Track A): three-state lifecycle
 * (draft → approved | cancelled) with manager-only approve (RB-01/SO-01),
 * owner data-role authorization (RB-02 ownership, RB-03 owner list scope),
 * master-detail cascade delete, computed read-only (CM-01) and detail
 * validation (qty > 0).
 */
class SalesOrderFlowTest extends TestCase
{
    use RefreshDatabase;

    private function actingAsRole(string $role, string $label = ''): User
    {
        $this->seed(RolesAndAbilitiesSeeder::class);

        $email = ($label ?: $role).'@acceptance.local';
        $user = User::factory()->create([
            'email' => $email,
            'name' => ucfirst($label ?: $role),
        ]);
        $user->assign($role);
        Sanctum::actingAs($user);

        return $user;
    }

    private function seedPartnerAndProduct(): array
    {
        $partner = Partner::create(['name' => '华东照明', 'code' => 'P-001']);
        $product = Product::create(['sku' => 'L-100', 'name' => '洗墙灯', 'unit_price_cents' => 12800]);

        return [$partner, $product];
    }

    private function seedOrder(string $orderNo = 'SO-0001'): SalesOrder
    {
        [$partner] = $this->seedPartnerAndProduct();

        return SalesOrder::create([
            'order_no' => $orderNo,
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);
    }

    /** SO-01：建单（sales）+ 行金额 computed → manager approve → approved。 */
    public function test_order_with_lines_approve_flow_and_computed(): void
    {
        $this->actingAsRole('sales');
        [$partner, $product] = $this->seedPartnerAndProduct();

        // sales 建单（无 order_no 也允许 —— BIR order_no nullable）
        $store = $this->postJson('/api/sales-orders', [
            'partner_id' => $partner->id,
        ])->assertOk();

        $orderId = $store->json('record.id');
        $this->assertDatabaseHas('m_sales_order', [
            'id' => $orderId,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        // 加行：qty 10 × 12800 → line_total_cents 128000
        $this->postJson('/api/order-lines', [
            'sales_order_id' => $orderId,
            'product_id' => $product->id,
            'qty' => 10,
            'unit_price_cents' => 12800,
        ])->assertOk();

        $line = OrderLine::where('sales_order_id', $orderId)->first();
        $this->assertSame(128000, $line->line_total_cents);

        // manager approve（draft 直达 approved —— 三态无中间态）
        $this->actingAsRole('manager');
        $this->postJson("/api/sales-orders/{$orderId}/transitions/approve")
            ->assertOk();

        $this->assertDatabaseHas('m_sales_order', ['id' => $orderId, 'state' => 'approved']);
    }

    /** RB-01：仅 manager 可 approve；sales 越权 403。 */
    public function test_approve_requires_manager(): void
    {
        $this->actingAsRole('sales');
        $order = $this->seedOrder('SO-RB01');

        // sales（owner）尝试 approve → 403（sales 全局与 owner data role 均无 approve grant）
        $this->postJson("/api/sales-orders/{$order->id}/transitions/approve")
            ->assertStatus(403);

        // manager approve → 通过
        $this->actingAsRole('manager');
        $this->postJson("/api/sales-orders/{$order->id}/transitions/approve")
            ->assertOk();
        $this->assertDatabaseHas('m_sales_order', ['id' => $order->id, 'state' => 'approved']);
    }

    /** RB-02：sales_b 不能修改 sales 的订单（owner 越权 → 403）。 */
    public function test_sales_cannot_update_other_sales_order(): void
    {
        $this->actingAsRole('sales');
        [$partner] = $this->seedPartnerAndProduct();

        $owner = auth()->user();
        $order = SalesOrder::create([
            'order_no' => 'SO-OWN',
            'partner_id' => $partner->id,
            'owner' => $owner->id,
            'state' => 'draft',
        ]);

        // 切换到另一 sales（sales_b）——同一角色不同用户
        $this->actingAsRole('sales', 'sales_b');

        $this->postJson("/api/sales-orders/{$order->id}", [
            '_method' => 'PUT',
            'order_no' => 'HACK-01',
            'partner_id' => $partner->id,
        ])->assertStatus(403);

        // 数据未被篡改
        $this->assertDatabaseHas('m_sales_order', [
            'id' => $order->id,
            'order_no' => 'SO-OWN',
        ]);
    }

    /** RB-02 正向：owner sales 可以修改自己的草稿订单。 */
    public function test_owner_sales_can_update_own_order(): void
    {
        $this->actingAsRole('sales');
        [$partner] = $this->seedPartnerAndProduct();

        $order = SalesOrder::create([
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        $this->postJson("/api/sales-orders/{$order->id}", [
            '_method' => 'PUT',
            'order_no' => 'SO-UPDATED',
            'partner_id' => $partner->id,
        ])->assertOk();

        $this->assertDatabaseHas('m_sales_order', [
            'id' => $order->id,
            'order_no' => 'SO-UPDATED',
        ]);
    }

    /** RB-03：sales 列表只见本人订单；manager 见全部。 */
    public function test_owner_list_scope_sales_vs_manager(): void
    {
        $this->actingAsRole('sales');
        [$partner] = $this->seedPartnerAndProduct();

        $salesA = auth()->user();
        $orderA = SalesOrder::create([
            'order_no' => 'SO-A',
            'partner_id' => $partner->id,
            'owner' => $salesA->id,
            'state' => 'draft',
        ]);

        // 第二个 sales（sales_b）也有订单
        $userB = User::factory()->create(['email' => 'sales_b@acceptance.local', 'name' => 'Sales B']);
        $userB->assign('sales');
        $orderB = SalesOrder::create([
            'order_no' => 'SO-B',
            'partner_id' => $partner->id,
            'owner' => $userB->id,
            'state' => 'draft',
        ]);

        // sales 视角：只见自己的
        $this->postJson('/api/sales-orders', ['_method' => 'GET', '@pageSize' => 20])
            ->assertOk()
            ->assertJsonPath('meta.total', 1)
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.id', $orderA->id);

        // manager 视角：见全部
        $this->actingAsRole('manager');
        $this->postJson('/api/sales-orders', ['_method' => 'GET', '@pageSize' => 20])
            ->assertOk()
            ->assertJsonPath('meta.total', 2)
            ->assertJsonCount(2, 'data');
    }

    /** 级联删除：删订单连带删除订单行（物理 cascade FK，QA-01 同构）。 */
    public function test_delete_order_cascades_to_lines(): void
    {
        $this->actingAsRole('sales');
        [$partner, $product] = $this->seedPartnerAndProduct();

        $order = SalesOrder::create([
            'order_no' => 'SO-CAS',
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        $line = OrderLine::create([
            'sales_order_id' => $order->id,
            'product_id' => $product->id,
            'qty' => 2,
            'unit_price_cents' => 5000,
        ]);

        $this->assertDatabaseHas('m_sales_order_line', ['id' => $line->id]);

        $this->deleteJson("/api/sales-orders/{$order->id}")->assertOk();

        $this->assertDatabaseMissing('m_sales_order', ['id' => $order->id]);
        $this->assertDatabaseMissing('m_sales_order_line', ['id' => $line->id]);
    }

    /** 三态状态门：approved 再 approve → 422；approved 可 cancel → cancelled。 */
    public function test_three_state_transition_gates(): void
    {
        $this->actingAsRole('manager');
        $order = $this->seedOrder('SO-STATE');

        // draft → approved
        $this->postJson("/api/sales-orders/{$order->id}/transitions/approve")
            ->assertOk();

        // approved 再 approve → 422（非法转移：allowedFrom 仅 draft）
        $this->postJson("/api/sales-orders/{$order->id}/transitions/approve")
            ->assertStatus(422);

        // approved → cancelled（cancel 允许 draft/approved 双源）
        $this->postJson("/api/sales-orders/{$order->id}/transitions/cancel")
            ->assertOk();
        $this->assertDatabaseHas('m_sales_order', ['id' => $order->id, 'state' => 'cancelled']);

        // cancelled 再 cancel → 422
        $this->postJson("/api/sales-orders/{$order->id}/transitions/cancel")
            ->assertStatus(422);
    }

    /** VL：qty ≤ 0 → 422；CM-01：computed line_total_cents 提交即 422。 */
    public function test_line_validation_and_computed_read_only(): void
    {
        $this->actingAsRole('sales');
        $order = $this->seedOrder('SO-VL');
        [$partner, $product] = $this->seedPartnerAndProduct();

        // qty = 0 → 422（qty > 0）
        $this->postJson('/api/order-lines', [
            'sales_order_id' => $order->id,
            'product_id' => $product->id,
            'qty' => 0,
            'unit_price_cents' => 100,
        ])->assertStatus(422);

        // 提交 computed 字段 → 422（CM-01 只读）
        $this->postJson('/api/order-lines', [
            'sales_order_id' => $order->id,
            'product_id' => $product->id,
            'qty' => 1,
            'unit_price_cents' => 100,
            'line_total_cents' => 999,
        ])->assertStatus(422);
    }
}
