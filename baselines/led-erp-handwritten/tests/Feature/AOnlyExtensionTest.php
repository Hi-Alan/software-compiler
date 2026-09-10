<?php

namespace Tests\Feature;

use App\Models\AutoCodeRule;
use App\Models\Quotation;
use App\Models\SalesOrder;
use App\Models\Tenant;
use App\Models\TenantCredit;
use App\Models\User;
use Database\Seeders\AutoCodeRuleSeeder;
use Database\Seeders\RolesAndAbilitiesSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

/**
 * M1-4 A-only extensions (Track A — NOT in BIR, counted as model-external
 * extension numerator in M1-9): rule-driven AutoCode number generation and
 * the Tenant/TenantCredit credit ledger.
 */
class AOnlyExtensionTest extends TestCase
{
    use RefreshDatabase;

    private function actingAsRole(string $role = 'sales'): User
    {
        $this->seed([RolesAndAbilitiesSeeder::class, AutoCodeRuleSeeder::class]);

        $user = User::factory()->create([
            'email' => $role.'@acceptance.local',
            'name' => ucfirst($role),
        ]);
        $user->assign($role);
        Sanctum::actingAs($user);

        return $user;
    }

    /** AutoCode：genCode 格式 <prefix>-YYYYMMDD-<4位补零>。 */
    public function test_gen_code_format_and_daily_increment(): void
    {
        $this->actingAsRole();

        $order = SalesOrder::factory()->create(['order_no' => null]);
        $code1 = AutoCodeRule::genCode($order, 'order_no');
        $this->assertMatchesRegularExpression('/^SO-\d{8}-\d{4}$/', $code1);

        // 同日二次生成 → 递增
        $code2 = AutoCodeRule::genCode($order, 'order_no');
        $this->assertSame(1, (int) substr($code1, -4));
        $this->assertSame(2, (int) substr($code2, -4));

        // 字符串顺序递增
        $this->assertSame('0002', substr($code2, -4));

        // 无规则模型 → 占位符（不自造单号）
        $this->assertSame('-no-rule-', AutoCodeRule::genCode($order, 'nope'));
    }

    /** AutoCode 接入：store 未传 order_no → controller 自动生成并落库。 */
    public function test_store_order_auto_generates_order_no(): void
    {
        $this->actingAsRole();
        $partner = \App\Models\Partner::factory()->create();

        $store = $this->postJson('/api/sales-orders', [
            'partner_id' => $partner->id,
        ])->assertOk();

        $orderNo = $store->json('record.order_no');
        $this->assertMatchesRegularExpression('/^SO-\d{8}-\d{4}$/', $orderNo);

        // 传了 order_no 则不覆盖
        $this->postJson('/api/sales-orders', [
            'order_no' => 'SO-MANUAL',
            'partner_id' => $partner->id,
        ])->assertOk()
            ->assertJsonPath('record.order_no', 'SO-MANUAL');
    }

    /** AutoCode 接入：Quotation 未传 quote_no 自动生成。 */
    public function test_store_quotation_auto_generates_quote_no(): void
    {
        $this->actingAsRole();
        $partner = \App\Models\Partner::factory()->create();

        $store = $this->postJson('/api/quotations', [
            'partner_id' => $partner->id,
        ])->assertOk();

        $this->assertMatchesRegularExpression('/^QT-\d{8}-\d{4}$/', $store->json('record.quote_no'));
    }

    /** Tenant/TenantCredit：授信账本模型 + 关系。 */
    public function test_tenant_credit_ledger(): void
    {
        $this->actingAsRole();

        $tA = Tenant::create(['name' => '甲照明', 'code' => 'T-A']);
        $tB = Tenant::create(['name' => '乙照明', 'code' => 'T-B']);

        $credit = TenantCredit::create([
            'tenant_id' => $tA->id,
            'to_tenant_id' => $tB->id,
            'credit_amount' => 50000.00,
        ]);

        $this->assertDatabaseHas('m_tenant_credit', [
            'id' => $credit->id,
            'tenant_id' => $tA->id,
            'to_tenant_id' => $tB->id,
        ]);

        // 关系投影
        $this->assertSame(1, $tA->creditsGiven()->count());
        $this->assertSame(1, $tB->creditsReceived()->count());
        $this->assertSame('甲照明', $credit->tenant->name);
        $this->assertSame('乙照明', $credit->toTenant->name);
        $this->assertSame('50000.00', (string) $credit->credit_amount);
    }
}
