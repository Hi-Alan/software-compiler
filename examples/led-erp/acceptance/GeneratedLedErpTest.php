<?php

namespace Tests\Feature;

use App\Models\QuotationLine;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

/**
 * GeneratedLedErpTest — LED 灯饰 B2B 分销演示样例验收（注入生成后端后执行）。
 *
 * 覆盖（全部为「已渲染」pattern 的硬断言）：
 *   crud / search / reference 关系 / validation constraints / computed
 *   lifecycle（transition 端点 + 直改 state 422）
 *   ownership（owner 自动落库 + 读隔离 + 记录级 403）
 *   rbac（sales/general_manager/warehouse/finance 角色分离 + 无角色 403）
 *   lookup（哨兵行禁删/禁改名）
 *   master-detail（头行级联删除）
 *
 * 与 realsee 单据链对应：Quotation(报价) → SalesOrder(订单) → DeliveryOrder(发货)
 * → Receipt(收款)；Lead 线索独立状态机。跨实体转换（source_quote）为手工串联。
 */
class GeneratedLedErpTest extends TestCase
{
    use RefreshDatabase;

    private function subject(string $email, string $role): User
    {
        $user = User::factory()->create(['email' => $email]);
        $user->forceFill(['role' => $role]);

        return $user;
    }

    public function test_led_erp_full_chain_lifecycle_and_permissions(): void
    {
        $salesA = $this->subject('sales-a@example.test', 'sales');
        $salesB = $this->subject('sales-b@example.test', 'sales');
        $manager = $this->subject('manager@example.test', 'general_manager');
        $warehouse = $this->subject('warehouse@example.test', 'warehouse');
        $finance = $this->subject('finance@example.test', 'finance');
        $none = $this->subject('none@example.test', 'none');

        // ---- 基础档案（open 资源，走真实 API 创建） ----
        $partner = $this->actingAs($salesA)->postJson('/api/partners', [
            'name' => 'Acme Lighting', 'code' => 'P-001', 'level' => 'gold', 'region' => '华东',
        ])->assertCreated()->json();

        $this->actingAs($salesA)->postJson('/api/partners', [
            'name' => 'Beta 照明', 'code' => 'P-002', 'level' => 'silver',
        ])->assertCreated();

        // 搜索（crud 单列 like）
        $this->actingAs($salesA)->getJson('/api/partners?search=Acme')
            ->assertOk()->assertJsonCount(1, 'data');

        $linkman = $this->actingAs($salesA)->postJson('/api/linkmans', [
            'name' => '张三', 'phone' => '13800000000', 'email' => 'zhang@acme.test',
            'is_primary' => true, 'partner' => $partner['id'],
        ])->assertCreated()->json();
        $this->assertSame($partner['id'], $linkman['partner']);

        // ---- lookup：哨兵行保护 ----
        $category = $this->actingAs($salesA)->postJson('/api/product_categories', [
            'name' => '线性灯', 'sort_order' => 1, 'is_sentinel' => false,
        ])->assertCreated()->json();
        $sentinel = $this->actingAs($salesA)->postJson('/api/product_categories', [
            'name' => '其他', 'sort_order' => 99, 'is_sentinel' => true,
        ])->assertCreated()->json();

        $this->actingAs($salesA)
            ->deleteJson('/api/product_categories/'.$sentinel['id'])
            ->assertStatus(422);
        $this->actingAs($salesA)
            ->putJson('/api/product_categories/'.$sentinel['id'], ['name' => '其它类别'])
            ->assertStatus(422);

        // ---- Product：enum/exists/validation 约束 ----
        $product = $this->actingAs($salesA)->postJson('/api/products', [
            'category' => $category['id'], 'sku' => 'LED-01', 'name' => '线性灯 30W',
            'price' => 120, 'status' => 'active',
        ])->assertCreated()->json();
        $this->assertSame($category['id'], $product['category']);

        $this->actingAs($salesA)->postJson('/api/products', [
            'sku' => 'LED-BAD', 'name' => '坏价格', 'price' => 0,
        ])->assertUnprocessable()->assertJsonValidationErrors('price');

        // ---- Lead：owner 自动落库 + 状态机 + 读隔离 ----
        $lead = $this->actingAs($salesA)->postJson('/api/leads', [
            'company' => 'Acme 新项目', 'contact' => '李四', 'phone' => '13900000000',
            'source' => 'web', 'partner' => $partner['id'],
        ])->assertCreated()->json();
        $this->assertSame((string) $salesA->id, (string) $lead['owner']);
        $this->assertSame('new', $lead['state']);

        $this->actingAs($salesB)->getJson('/api/leads')->assertOk()->assertJsonCount(0, 'data');
        $this->actingAs($salesB)->getJson('/api/leads/'.$lead['id'])->assertForbidden();
        $this->actingAs($none)->getJson('/api/leads')->assertForbidden();
        $this->actingAs($manager)->getJson('/api/leads')->assertOk()->assertJsonCount(1, 'data');

        $this->actingAs($salesA)->postJson('/api/leads/'.$lead['id'].'/transitions/contact')
            ->assertOk()->assertJsonPath('state', 'contacting');
        $this->actingAs($salesA)->postJson('/api/leads/'.$lead['id'].'/transitions/qualify')
            ->assertOk()->assertJsonPath('state', 'qualified');
        $this->actingAs($salesA)->putJson('/api/leads/'.$lead['id'], ['state' => 'won'])
            ->assertUnprocessable();
        $this->actingAs($salesA)->postJson('/api/leads/'.$lead['id'].'/transitions/mark_won')
            ->assertOk()->assertJsonPath('state', 'won');

        // ---- Quotation 头行：owner + computed + 审批状态机 ----
        $quote = $this->actingAs($salesA)->postJson('/api/quotations', [
            'quote_no' => 'QT-2026-001', 'partner' => $partner['id'],
        ])->assertCreated()->json();
        $this->assertSame((string) $salesA->id, (string) $quote['owner']);
        $this->assertSame('draft', $quote['state']);

        $this->actingAs($salesA)->postJson('/api/quotation_lines', [
            'quotation' => $quote['id'], 'product' => $product['id'], 'qty' => 3, 'unit_price' => 125,
        ])->assertCreated()->assertJsonPath('line_total', 375);

        $this->actingAs($salesA)->postJson('/api/quotation_lines', [
            'quotation' => $quote['id'], 'product' => $product['id'], 'qty' => 3,
            'unit_price' => 125, 'line_total' => 999999,
        ])->assertUnprocessable()->assertJsonValidationErrors('line_total');

        $this->actingAs($salesA)->postJson('/api/quotation_lines', [
            'quotation' => $quote['id'], 'product' => $product['id'], 'qty' => 0, 'unit_price' => 125,
        ])->assertUnprocessable()->assertJsonValidationErrors('qty');

        $this->actingAs($salesB)->getJson('/api/quotations')->assertOk()->assertJsonCount(0, 'data');
        $this->actingAs($none)->getJson('/api/quotations')->assertForbidden();
        $this->actingAs($manager)->getJson('/api/quotations')->assertOk()->assertJsonCount(1, 'data');

        $this->actingAs($salesA)->postJson('/api/quotations/'.$quote['id'].'/transitions/submit')
            ->assertOk()->assertJsonPath('state', 'pending_approval');
        $this->actingAs($salesA)->postJson('/api/quotations/'.$quote['id'].'/transitions/approve')
            ->assertOk()->assertJsonPath('state', 'sent');
        $this->actingAs($salesA)->postJson('/api/quotations/'.$quote['id'].'/transitions/approve')
            ->assertUnprocessable();
        $this->actingAs($salesA)->putJson('/api/quotations/'.$quote['id'], ['state' => 'won'])
            ->assertUnprocessable();

        // ---- master-detail 级联：删报价头清行 ----
        $tempQuote = $this->actingAs($salesA)->postJson('/api/quotations', [
            'quote_no' => 'QT-2026-002', 'partner' => $partner['id'],
        ])->assertCreated()->json();
        $this->actingAs($salesA)->postJson('/api/quotation_lines', [
            'quotation' => $tempQuote['id'], 'product' => $product['id'], 'qty' => 1, 'unit_price' => 50,
        ])->assertCreated();
        $this->actingAs($salesA)->deleteJson('/api/quotations/'.$tempQuote['id'])->assertNoContent();
        $this->assertSame(0, QuotationLine::query()->where('quotation_id', $tempQuote['id'])->count());

        // ---- SalesOrder：报价转订单（手工串联）+ 状态机 ----
        $order = $this->actingAs($salesA)->postJson('/api/sales_orders', [
            'order_no' => 'SO-2026-001', 'partner' => $partner['id'],
            'source_quote' => $quote['id'],
        ])->assertCreated()->json();
        $this->assertSame((string) $salesA->id, (string) $order['owner']);
        $this->assertSame('draft', $order['state']);

        $this->actingAs($salesA)->postJson('/api/order_lines', [
            'order' => $order['id'], 'product' => $product['id'], 'qty' => 10, 'unit_price' => 100,
        ])->assertCreated()->assertJsonPath('line_total', 1000);

        $this->actingAs($salesB)->getJson('/api/sales_orders')->assertOk()->assertJsonCount(0, 'data');

        $this->actingAs($salesA)->postJson('/api/sales_orders/'.$order['id'].'/transitions/confirm')
            ->assertOk()->assertJsonPath('state', 'confirmed');
        $this->actingAs($salesA)->putJson('/api/sales_orders/'.$order['id'], ['state' => 'cancelled'])
            ->assertUnprocessable();
        $this->actingAs($salesA)->postJson('/api/sales_orders/'.$order['id'].'/transitions/cancel')
            ->assertOk()->assertJsonPath('state', 'cancelled');

        // 重建一张 confirmed 订单供发货/收款（realsee：确认后进下游）
        $order2 = $this->actingAs($salesA)->postJson('/api/sales_orders', [
            'order_no' => 'SO-2026-002', 'partner' => $partner['id'],
        ])->assertCreated()->json();
        $this->actingAs($salesA)->postJson('/api/sales_orders/'.$order2['id'].'/transitions/confirm')
            ->assertOk();

        // ---- DeliveryOrder：仓储角色 ----
        $delivery = $this->actingAs($warehouse)->postJson('/api/delivery_orders', [
            'order' => $order2['id'], 'partner' => $partner['id'], 'remark' => '加急',
        ])->assertCreated()->json();
        $this->assertSame('draft', $delivery['state']);

        $this->actingAs($finance)->postJson('/api/delivery_orders', [
            'order' => $order2['id'], 'partner' => $partner['id'],
        ])->assertForbidden();
        $this->actingAs($salesA)->postJson('/api/delivery_orders/'.$delivery['id'].'/transitions/start_delivery')
            ->assertForbidden();
        $this->actingAs($none)->getJson('/api/delivery_orders')->assertForbidden();

        $this->actingAs($warehouse)
            ->postJson('/api/delivery_orders/'.$delivery['id'].'/transitions/start_delivery')
            ->assertOk()->assertJsonPath('state', 'delivering');
        $this->actingAs($warehouse)
            ->postJson('/api/delivery_orders/'.$delivery['id'].'/transitions/complete_delivery')
            ->assertOk()->assertJsonPath('state', 'delivered');

        // ---- Receipt：财务角色 ----
        $receipt = $this->actingAs($finance)->postJson('/api/receipts', [
            'order' => $order2['id'], 'partner' => $partner['id'],
            'amount' => 1000, 'method' => 'transfer',
        ])->assertCreated()->json();
        $this->assertSame('draft', $receipt['state']);

        $this->actingAs($warehouse)->postJson('/api/receipts', [
            'order' => $order2['id'], 'partner' => $partner['id'], 'amount' => 100, 'method' => 'cash',
        ])->assertForbidden();
        $this->actingAs($none)->getJson('/api/receipts')->assertForbidden();

        $this->actingAs($finance)->postJson('/api/receipts/'.$receipt['id'].'/transitions/confirm')
            ->assertOk()->assertJsonPath('state', 'confirmed');
        $this->actingAs($finance)->postJson('/api/receipts/'.$receipt['id'].'/transitions/confirm')
            ->assertUnprocessable();

        // ---- RBAC 收口：manager 对下游单据 all_within_tenant 可见 ----
        $this->actingAs($manager)->getJson('/api/delivery_orders')
            ->assertOk()->assertJsonCount(1, 'data');
        $this->actingAs($manager)->getJson('/api/receipts')
            ->assertOk()->assertJsonCount(1, 'data');
        $this->actingAs($manager)->getJson('/api/sales_orders')
            ->assertOk()->assertJsonCount(2, 'data');
    }
}
