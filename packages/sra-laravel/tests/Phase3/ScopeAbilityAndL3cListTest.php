<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase3;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\FieldScopeGrantSource;
use SoftwareCompiler\SraLaravel\Parent\ControlledByParent;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-R1-03 + TC-LIST-03 — L3-C scopeVisible + listable scopeAbility. */
final class ScopeAbilityAndL3cListTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();

        Schema::create('orders', function (Blueprint $table) {
            $table->string('id')->primary();
            $table->string('owner_id');
            $table->string('status')->default('draft');
        });

        Schema::create('order_lines', function (Blueprint $table) {
            $table->string('id')->primary();
            $table->string('order_id');
        });

        OrderEloquent::query()->insert([
            ['id' => 'order_1', 'owner_id' => 'u_zhang', 'status' => 'draft'],
            ['id' => 'order_2', 'owner_id' => 'u_zhang', 'status' => 'draft'],
            ['id' => 'order_other', 'owner_id' => 'u_outsider', 'status' => 'draft'],
        ]);

        OrderLineEloquent::query()->insert([
            ['id' => 'line_1', 'order_id' => 'order_1'],
            ['id' => 'line_2', 'order_id' => 'order_2'],
            ['id' => 'line_other', 'order_id' => 'order_other'],
        ]);
    }

    #[Test]
    public function tc_r1_03_scope_visible_lines_via_parent_semi_join(): void
    {
        $ownerGrant = new FieldScopeGrantSource(
            abilities: ['read' => true, 'visible' => true],
            column: 'owner_id',
            userValue: fn (mixed $user) => $user instanceof TestUser ? $user->id : (string) $user,
            reasonCode: ReasonCode::L1,
        );

        $controlled = new ControlledByParent([
            OrderLineEloquent::class => [
                'parent' => OrderEloquent::class,
                'parent_id_field' => 'order_id',
                'parent_table' => 'orders',
                'parent_key' => 'id',
            ],
        ]);

        $authz = new SraAuthorizer(
            grantSources: [$ownerGrant],
            controlledByParent: $controlled,
        );

        $query = OrderLineEloquent::query();
        $authz->scopeVisible(new TestUser('u_zhang'), $query);

        $sql = strtolower($query->toSql());
        $this->assertTrue(
            str_contains($sql, 'exists') || str_contains($sql, 'order_id'),
            'expected SQL semi-join to parent orders'
        );

        $ids = $query->orderBy('id')->pluck('id')->all();
        $this->assertSame(['line_1', 'line_2'], $ids);
    }

    #[Test]
    public function tc_list_03_listable_scope_ability_compiles(): void
    {
        $queue = new FieldScopeGrantSource(
            abilities: ['sales_appr' => true],
            column: 'owner_id',
            userValue: fn (mixed $user) => $user instanceof TestUser ? $user->id : (string) $user,
        );

        $authz = new SraAuthorizer(
            grantSources: [$queue],
            listableAbilities: ['sales_appr'],
        );

        $query = OrderEloquent::query();
        $authz->scopeAbility(new TestUser('u_zhang'), 'sales_appr', $query);

        $sql = strtolower($query->toSql());
        $this->assertStringContainsString('owner_id', $sql);

        $ids = $query->orderBy('id')->pluck('id')->all();
        $this->assertSame(['order_1', 'order_2'], $ids);
    }
}

final class OrderEloquent extends Model
{
    protected $table = 'orders';

    public $incrementing = false;

    protected $keyType = 'string';

    public $timestamps = false;

    protected $fillable = ['id', 'owner_id', 'status'];
}

final class OrderLineEloquent extends Model
{
    protected $table = 'order_lines';

    public $incrementing = false;

    protected $keyType = 'string';

    public $timestamps = false;

    protected $fillable = ['id', 'order_id'];
}
