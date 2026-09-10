<?php

namespace Tests\Unit;

use App\Models\BaseModel;
use App\Models\Role;
use App\Policies\PolicyBase;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

/**
 * M1-3 port regression: the realsee ModelList/PolicyBase machinery ported
 * into the Track A baseline must stay runnable so M1-4 entity policies can
 * build on it. Covers the operator table, abilityLogic state gating and
 * dataRoles → actor-field extraction (the C13/C14 mechanics).
 */
class PolicyBasePortTest extends TestCase
{
    #[Test]
    public function role_constants_survive_the_m1_port(): void
    {
        $this->assertSame('access-tentant', Role::AccessTentant);
        $this->assertSame('access-across-tenant', Role::AccessAll);
        $this->assertSame('roles', (new Role())->getMorphClass());
    }

    #[Test]
    public function op_table_resolves_realsee_operators(): void
    {
        $policy = new class extends PolicyBase
        {
            public const ModelClass = \App\Models\User::class;
            public const Title = '匿名测试';
        };

        $this->assertSame('eq', $policy->op('='));
        $this->assertSame('in', $policy->op('in'));
        $this->assertSame('neq', $policy->op('!='));
        $this->assertSame('isNotNull', $policy->op('not null'));
        $this->assertNull($policy->op('bogus-op'));
    }

    #[Test]
    public function ability_logic_state_gate_blocks_and_passes(): void
    {
        $policy = new class extends PolicyBase
        {
            public const ModelClass = \App\Models\User::class;
            public const Title = '状态机策略';

            public function abilityNames()
            {
                return ['update' => ['name' => '编辑'], 'delete' => ['name' => '删除']];
            }

            public function abilityLogic()
            {
                return [
                    // in 算子参数为数组（realsee DSL：field => [op, ...args]）
                    'update' => ['status' => ['in', ['draft']]],
                    'delete' => ['status' => ['=', 'draft']],
                ];
            }
        };

        $draft = new class extends BaseModel
        {
            protected $attributes = ['status' => 'draft'];
        };
        $approved = new class extends BaseModel
        {
            protected $attributes = ['status' => 'approved'];
        };

        $this->assertTrue($policy->hasAbilityInLogic('update', $draft));
        $this->assertFalse($policy->hasAbilityInLogic('update', $approved));
        // 未声明逻辑的能力默认放行
        $this->assertNull($policy->hasAbilityInLogic('view', $draft));

        // 状态门拦截时 before() 抛出 AuthorizationException，携带能力名
        $this->expectExceptionMessage('当前状态下不允许执行此操作:编辑');
        $policy->before(new \App\Models\User(), 'update', $approved);
    }

    #[Test]
    public function data_roles_feed_actor_fields(): void
    {
        $policy = new class extends PolicyBase
        {
            public const ModelClass = \App\Models\User::class;
            public const Title = '归属策略';

            public function dataRoles(): array
            {
                return [
                    ['role' => 'owner', 'field' => 'created_by', 'type' => 'user', 'title' => '创建者'],
                ];
            }
        };

        $this->assertSame(['created_by'], $policy->getActorUserIdFields());
        $this->assertSame([], $policy->getOwnerUserIdField());
    }
}
