<?php

namespace Tests\Feature;

use App\Models\Linkman;
use App\Models\Partner;
use App\Models\Product;
use App\Models\ProductCategory;
use App\Models\User;
use Database\Seeders\RolesAndAbilitiesSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

/**
 * M1-4 master-data stack (Track A): Product / ProductCategory / Linkman.
 *
 * All three are public master data (accessAll) — no owner/tenant scope.
 * Covers CRUD, list protocol (keyword/filter/sort), validation constraints
 * (sku required, status enum, unit_price_cents >= 0, partner reference
 * required) and the lookup semantics of ProductCategory (sort by sort_order).
 */
class MasterDataFlowTest extends TestCase
{
    use RefreshDatabase;

    private function actingAsRole(string $role = 'sales'): User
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

    /** ProductCategory CRUD + lookup 排序（sort_order）。 */
    public function test_product_category_crud_and_lookup_sort(): void
    {
        $this->actingAsRole();

        // create
        $this->postJson('/api/product-categories', [
            'name' => '洗墙灯类', 'sort_order' => 2,
        ])->assertOk();
        $this->postJson('/api/product-categories', [
            'name' => '线条灯类', 'sort_order' => 1,
        ])->assertOk();
        $this->postJson('/api/product-categories', [
            'name' => '备选哨兵', 'sort_order' => 9, 'is_sentinel' => true,
        ])->assertOk();

        $this->assertDatabaseCount('m_product_category', 3);

        // lookup 排序（@sort=sort_order asc → 线条灯类 第一）
        $this->postJson('/api/product-categories', [
            '_method' => 'GET',
            '@sort' => 'sort_order asc',
            '@pageSize' => 20,
        ])->assertOk()
            ->assertJsonPath('data.0.name', '线条灯类')
            ->assertJsonPath('meta.total', 3);

        // update + delete
        $sentinel = ProductCategory::where('name', '备选哨兵')->first();
        $this->postJson("/api/product-categories/{$sentinel->id}", [
            '_method' => 'PUT',
            'name' => '哨兵已改名',
        ])->assertOk();
        $this->assertDatabaseHas('m_product_category', ['id' => $sentinel->id, 'name' => '哨兵已改名']);

        $this->deleteJson("/api/product-categories/{$sentinel->id}")->assertOk();
        $this->assertDatabaseMissing('m_product_category', ['id' => $sentinel->id]);
    }

    /** Product CRUD：sku/name 必填、unit_price_cents>=0、status 枚举。 */
    public function test_product_crud_and_validation(): void
    {
        $this->actingAsRole();
        $category = ProductCategory::create(['name' => '洗墙灯类', 'sort_order' => 1]);

        // create（含 category lookup 引用）
        $this->postJson('/api/products', [
            'sku' => 'L-100',
            'name' => '洗墙灯',
            'unit_price_cents' => 12800,
            'product_category_id' => $category->id,
        ])->assertOk();
        $this->assertDatabaseHas('m_product', [
            'sku' => 'L-100',
            'name' => '洗墙灯',
            'unit_price_cents' => 12800,
            'status' => 'active', // enum 默认 active
        ]);

        // sku 缺失 → 422
        $this->postJson('/api/products', [
            'name' => '缺 SKU', 'unit_price_cents' => 100,
        ])->assertStatus(422);

        // unit_price_cents 负 → 422
        $this->postJson('/api/products', [
            'sku' => 'L-NEG', 'name' => '负价', 'unit_price_cents' => -1,
        ])->assertStatus(422);

        // status 非法枚举 → 422
        $this->postJson('/api/products', [
            'sku' => 'L-BAD', 'name' => '坏状态', 'unit_price_cents' => 100, 'status' => 'deleted',
        ])->assertStatus(422);

        // update status → discontinued
        $product = Product::where('sku', 'L-100')->first();
        $this->postJson("/api/products/{$product->id}", [
            '_method' => 'PUT',
            'status' => 'discontinued',
        ])->assertOk();
        $this->assertDatabaseHas('m_product', ['id' => $product->id, 'status' => 'discontinued']);

        // delete
        $this->deleteJson("/api/products/{$product->id}")->assertOk();
        $this->assertDatabaseMissing('m_product', ['id' => $product->id]);
    }

    /** Product 列表协议：关键字搜索（SR-01 语义 name/sku）与 status 过滤。 */
    public function test_product_list_keyword_and_filter(): void
    {
        $this->actingAsRole();

        Product::create(['sku' => 'L-100', 'name' => '洗墙灯', 'unit_price_cents' => 12800]);
        Product::create(['sku' => 'L-200', 'name' => '线条灯', 'unit_price_cents' => 8800]);
        Product::create(['sku' => 'L-300', 'name' => '洗墙灯 Pro', 'unit_price_cents' => 19800, 'status' => 'discontinued']);

        // 关键字 name
        $this->postJson('/api/products', [
            '_method' => 'GET', '@keywords' => '洗墙灯', '@pageSize' => 20,
        ])->assertOk()
            ->assertJsonPath('meta.total', 2);

        // 关键字 sku
        $this->postJson('/api/products', [
            '_method' => 'GET', '@keywords' => 'L-200', '@pageSize' => 20,
        ])->assertOk()
            ->assertJsonPath('meta.total', 1)
            ->assertJsonPath('data.0.name', '线条灯');

        // 状态过滤
        $this->postJson('/api/products', [
            '_method' => 'GET',
            '@filter' => [['status', '=', 'discontinued']],
            '@pageSize' => 20,
        ])->assertOk()
            ->assertJsonPath('meta.total', 1);
    }

    /** Linkman CRUD：partner 引用必填 + partner 过滤。 */
    public function test_linkman_crud_and_partner_filter(): void
    {
        $this->actingAsRole();
        $p1 = Partner::create(['name' => '华东照明', 'code' => 'P-001']);
        $p2 = Partner::create(['name' => '华南照明', 'code' => 'P-002']);

        // partner 引用缺失 → 422
        $this->postJson('/api/linkmen', ['name' => '张三'])
            ->assertStatus(422);

        // create
        $this->postJson('/api/linkmen', [
            'name' => '张三', 'phone' => '13800000000', 'email' => 'zhang@example.com',
            'is_primary' => true, 'partner_id' => $p1->id,
        ])->assertOk();
        $this->postJson('/api/linkmen', [
            'name' => '李四', 'partner_id' => $p2->id,
        ])->assertOk();

        $this->assertDatabaseCount('m_linkman', 2);

        // partner 过滤
        $this->postJson('/api/linkmen', [
            '_method' => 'GET',
            '@filter' => [['partner_id', '=', $p1->id]],
            '@pageSize' => 20,
        ])->assertOk()
            ->assertJsonPath('meta.total', 1)
            ->assertJsonPath('data.0.name', '张三');

        // 关键字搜索（email/name）
        $this->postJson('/api/linkmen', [
            '_method' => 'GET', '@keywords' => 'zhang@', '@pageSize' => 20,
        ])->assertOk()
            ->assertJsonPath('meta.total', 1);

        // update + delete
        $linkman = Linkman::where('name', '张三')->first();
        $this->postJson("/api/linkmen/{$linkman->id}", [
            '_method' => 'PUT', 'phone' => '13900000000',
        ])->assertOk();
        $this->assertDatabaseHas('m_linkman', ['id' => $linkman->id, 'phone' => '13900000000']);

        $this->deleteJson("/api/linkmen/{$linkman->id}")->assertOk();
        $this->assertDatabaseMissing('m_linkman', ['id' => $linkman->id]);
    }
}
