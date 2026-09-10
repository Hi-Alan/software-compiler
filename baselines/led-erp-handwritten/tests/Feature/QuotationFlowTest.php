<?php

namespace Tests\Feature;

use App\Models\Partner;
use App\Models\Product;
use App\Models\Quotation;
use App\Models\QuotationLine;
use App\Models\User;
use Database\Seeders\RolesAndAbilitiesSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Silber\Bouncer\Database\Role;
use Tests\TestCase;

/**
 * M1-4 Quotation stack end-to-end (Track A): owner data-role authorization
 * (RB-02 ownership, RB-03 owner list scope), lifecycle transitions + role
 * gate (RB-01 approve manager-only), master-detail cascade delete (QA-01),
 * computed read-only (CM-01) and detail validation (VL-02).
 */
class QuotationFlowTest extends TestCase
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

    /** QA-01：删报价单级联删除报价行（物理 cascade FK）。 */
    public function test_delete_quotation_cascades_to_lines(): void
    {
        $this->actingAsRole('sales');
        [$partner, $product] = $this->seedPartnerAndProduct();

        $quotation = Quotation::create([
            'quote_no' => 'QT-0001',
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);
        $line = QuotationLine::create([
            'quotation_id' => $quotation->id,
            'product_id' => $product->id,
            'qty' => 2,
            'unit_price_cents' => 5000,
        ]);

        $this->assertDatabaseHas('m_quotation_line', ['id' => $line->id]);

        $this->deleteJson("/api/quotations/{$quotation->id}")->assertOk();

        $this->assertDatabaseMissing('m_quotation', ['id' => $quotation->id]);
        $this->assertDatabaseMissing('m_quotation_line', ['id' => $line->id]);
    }

    /** RB-02：sales_b 不能修改 sales 的报价（owner 越权 → 403）。 */
    public function test_sales_cannot_update_other_sales_quotation(): void
    {
        $this->actingAsRole('sales');
        [$partner] = $this->seedPartnerAndProduct();

        $owner = auth()->user();
        $quotation = Quotation::create([
            'quote_no' => 'QT-OWN',
            'partner_id' => $partner->id,
            'owner' => $owner->id,
            'state' => 'draft',
        ]);

        // 切换到另一 sales（sales_b）——同一角色不同用户
        $this->actingAsRole('sales', 'sales_b');

        $this->postJson("/api/quotations/{$quotation->id}", [
            '_method' => 'PUT',
            'quote_no' => 'HACK-01',
            'partner_id' => $partner->id,
        ])->assertStatus(403);

        // 数据未被篡改
        $this->assertDatabaseHas('m_quotation', [
            'id' => $quotation->id,
            'quote_no' => 'QT-OWN',
        ]);
    }

    /** RB-02 正向：owner sales 可以修改自己的草稿报价。 */
    public function test_owner_sales_can_update_own_quotation(): void
    {
        $this->actingAsRole('sales');
        [$partner] = $this->seedPartnerAndProduct();

        $quotation = Quotation::create([
            'quote_no' => 'QT-OWN',
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        $this->postJson("/api/quotations/{$quotation->id}", [
            '_method' => 'PUT',
            'quote_no' => 'QT-UPDATED',
            'partner_id' => $partner->id,
        ])->assertOk();

        $this->assertDatabaseHas('m_quotation', [
            'id' => $quotation->id,
            'quote_no' => 'QT-UPDATED',
        ]);
    }

    /** RB-03：sales 列表只见自己的报价；manager 见全部。 */
    public function test_owner_list_scope_sales_vs_manager(): void
    {
        $this->actingAsRole('sales');
        [$partner] = $this->seedPartnerAndProduct();

        $salesA = auth()->user();
        $quotationA = Quotation::create([
            'quote_no' => 'QT-A',
            'partner_id' => $partner->id,
            'owner' => $salesA->id,
            'state' => 'draft',
        ]);

        // 第二个 sales（sales_b）也有报价
        $userB = User::factory()->create(['email' => 'sales_b@acceptance.local', 'name' => 'Sales B']);
        $userB->assign('sales');
        $quotationB = Quotation::create([
            'quote_no' => 'QT-B',
            'partner_id' => $partner->id,
            'owner' => $userB->id,
            'state' => 'draft',
        ]);

        // sales 视角：只见自己的
        $this->postJson('/api/quotations', ['_method' => 'GET', '@pageSize' => 20])
            ->assertOk()
            ->assertJsonPath('meta.total', 1)
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.id', $quotationA->id);

        // manager 视角：见全部
        $this->actingAsRole('manager');
        $this->postJson('/api/quotations', ['_method' => 'GET', '@pageSize' => 20])
            ->assertOk()
            ->assertJsonPath('meta.total', 2);
    }

    /** RB-01：approve 仅 manager；sales 越权 403。 */
    public function test_approve_requires_manager(): void
    {
        $this->actingAsRole('sales');
        [$partner] = $this->seedPartnerAndProduct();

        $quotation = Quotation::create([
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        // sales（owner）提交到 pending_approval
        $this->postJson("/api/quotations/{$quotation->id}/transitions/submit")
            ->assertOk();
        $this->assertDatabaseHas('m_quotation', ['id' => $quotation->id, 'state' => 'pending_approval']);

        // sales 尝试 approve → 403（无 grant）
        $this->postJson("/api/quotations/{$quotation->id}/transitions/approve")
            ->assertStatus(403);

        // manager approve → 通过
        $this->actingAsRole('manager');
        $this->postJson("/api/quotations/{$quotation->id}/transitions/approve")
            ->assertOk();
        $this->assertDatabaseHas('m_quotation', ['id' => $quotation->id, 'state' => 'approved']);
    }

    /** 生命周期状态门：draft 直接 approve（未 submit）→ 422。 */
    public function test_approve_from_draft_is_illegal(): void
    {
        $this->actingAsRole('manager');
        [$partner] = $this->seedPartnerAndProduct();

        $quotation = Quotation::create([
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        $this->postJson("/api/quotations/{$quotation->id}/transitions/approve")
            ->assertStatus(422);
    }

    /** CM-01 语义：computed line_total_cents 提交即 422。 */
    public function test_computed_line_total_is_read_only(): void
    {
        $this->actingAsRole('sales');
        [$partner, $product] = $this->seedPartnerAndProduct();

        $quotation = Quotation::create([
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        $this->postJson('/api/quotation-lines', [
            'quotation_id' => $quotation->id,
            'product_id' => $product->id,
            'qty' => 1,
            'unit_price_cents' => 2000,
            'line_total_cents' => 1, // 客户端尝试写 computed
        ])->assertStatus(422);
    }

    /** VL-02 语义：qty 必须 > 0。 */
    public function test_line_qty_must_be_positive(): void
    {
        $this->actingAsRole('sales');
        [$partner, $product] = $this->seedPartnerAndProduct();

        $quotation = Quotation::create([
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        $this->postJson('/api/quotation-lines', [
            'quotation_id' => $quotation->id,
            'product_id' => $product->id,
            'qty' => 0,
            'unit_price_cents' => 800,
        ])->assertStatus(422);
    }

    /** computed 正确生成：line_total_cents = qty × unit_price_cents。 */
    public function test_line_total_is_computed(): void
    {
        $this->actingAsRole('sales');
        [$partner, $product] = $this->seedPartnerAndProduct();

        $quotation = Quotation::create([
            'partner_id' => $partner->id,
            'owner' => auth()->id(),
            'state' => 'draft',
        ]);

        $this->postJson('/api/quotation-lines', [
            'quotation_id' => $quotation->id,
            'product_id' => $product->id,
            'qty' => 10,
            'unit_price_cents' => 12800,
        ])->assertOk();

        $line = QuotationLine::where('quotation_id', $quotation->id)->first();
        $this->assertSame(128000, (int) $line->line_total_cents);
    }
}
