<?php

namespace Tests\Feature;

use App\Models\Partner;
use App\Models\User;
use Database\Seeders\RolesAndAbilitiesSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Silber\Bouncer\Database\Role;
use Tests\TestCase;

/**
 * M1-4 Partner end-to-end (Track A): ModelList list protocol, role×action
 * authorization (C12), CRUD and input validation. Uses Sanctum bearer auth
 * mirroring the shared acceptance runner's actor model.
 */
class PartnerCrudTest extends TestCase
{
    use RefreshDatabase;

    private function actingAsRole(string $role): User
    {
        $this->seed(RolesAndAbilitiesSeeder::class);

        $user = User::factory()->create([
            'email' => $role.'@acceptance.local',
            'name' => ucfirst($role),
        ]);
        $user->assign($role);

        Sanctum::actingAs($user);

        return $user;
    }

    public function test_sales_can_create_partner(): void
    {
        $this->actingAsRole('sales');

        // Track A store 成功 = 200（realsee 响应契约，M1 自洽即可）
        $this->postJson('/api/partners', [
            'name' => '华东照明',
            'code' => 'P-001',
            'level' => 'gold',
            'phone' => '021-8888',
            'region' => '华东',
        ])->assertOk();

        $this->assertDatabaseHas('m_partner', [
            'code' => 'P-001',
            'name' => '华东照明',
            'level' => 'gold',
        ]);
    }

    public function test_partner_code_must_be_unique(): void
    {
        $this->actingAsRole('sales');

        Partner::create(['name' => '已有', 'code' => 'P-001']);
        $this->postJson('/api/partners', [
            'name' => '重复',
            'code' => 'P-001',
        ])->assertStatus(422);
    }

    public function test_partner_level_must_be_in_enum(): void
    {
        $this->actingAsRole('sales');

        $this->postJson('/api/partners', [
            'name' => '非法等级',
            'level' => 'platinum',
        ])->assertStatus(422);
    }

    public function test_unauthorized_user_cannot_create_partner(): void
    {
        // 无任何角色的用户：Bouncer 不授任何 Partner 能力 → 403
        $user = User::factory()->create(['email' => 'nobody@acceptance.local']);
        Sanctum::actingAs($user);

        $this->postJson('/api/partners', ['name' => '无权限'])
            ->assertStatus(403);
    }

    public function test_list_protocol_keyword_and_filter_and_sort(): void
    {
        $this->actingAsRole('sales');

        Partner::create(['name' => '华东照明', 'code' => 'P-001', 'level' => 'gold', 'region' => '华东']);
        Partner::create(['name' => '华南照明', 'code' => 'P-002', 'level' => 'silver', 'region' => '华南']);
        Partner::create(['name' => '光明灯具', 'code' => 'P-003', 'level' => 'gold', 'region' => '华北']);

        // 列表走 POST + _method=GET + @ 前缀参数（realsee getWithBody 协议）
        $this->postJson('/api/partners', [
            '_method' => 'GET',
            '@pageNum' => 1,
            '@pageSize' => 10,
            '@keywords' => '照明',
        ])->assertOk()
            ->assertJsonCount(2, 'data');

        // 过滤器：level = gold
        $this->postJson('/api/partners', [
            '_method' => 'GET',
            '@filter' => [['level', '=', 'gold']],
        ])->assertOk()
            ->assertJsonCount(2, 'data');

        // 排序白名单 name asc → 首条为 光明灯具
        $this->postJson('/api/partners', [
            '_method' => 'GET',
            '@sort' => 'name asc',
        ])->assertOk()
            ->assertJsonPath('data.0.name', '光明灯具');
    }

    public function test_list_protocol_pagination_clamps_and_slices(): void
    {
        $this->actingAsRole('sales');

        foreach (['甲', '乙', '丙', '丁', '戊', '己'] as $i => $name) {
            Partner::create(['name' => $name.'照明', 'code' => 'P-'.str_pad((string) ($i + 1), 3, '0', STR_PAD_LEFT)]);
        }

        // allowPageSize=[5,10,...]：@pageSize=2 被钳制到最小 5；6 条数据 → 第一页 5 条
        $this->postJson('/api/partners', [
            '_method' => 'GET',
            '@pageSize' => 2,
        ])->assertOk()
            ->assertJsonPath('meta.total', 6)
            ->assertJsonPath('meta.pageSize', 5)
            ->assertJsonPath('meta.last_page', 2)
            ->assertJsonCount(5, 'data');

        // 第二页：@pageNum=2 → 余 1 条
        $this->postJson('/api/partners', [
            '_method' => 'GET',
            '@pageNum' => 2,
            '@pageSize' => 5,
        ])->assertOk()
            ->assertJsonCount(1, 'data');
    }

    public function test_update_and_delete_partner(): void
    {
        $this->actingAsRole('manager');

        $partner = Partner::create(['name' => '原名称', 'code' => 'P-009']);

        $this->putJson('/api/partners/'.$partner->id, [
            'name' => '新名称',
            'code' => 'P-009',
        ])->assertOk()
            ->assertJsonPath('record.name', '新名称');

        $this->deleteJson('/api/partners/'.$partner->id)
            ->assertOk();

        $this->assertDatabaseMissing('m_partner', ['id' => $partner->id]);
    }

    public function test_show_partner_returns_record_and_abilities(): void
    {
        $this->actingAsRole('sales');

        $partner = Partner::create(['name' => '详情测试', 'code' => 'P-010']);

        $this->getJson('/api/partners/'.$partner->id)
            ->assertOk()
            ->assertJsonPath('data.name', '详情测试')
            ->assertJsonStructure(['data' => ['id', 'name', 'code'], 'abilities']);
    }
}
