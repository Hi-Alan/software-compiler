<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase4;

use Closure;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\RoleGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestContract;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;
use SoftwareCompiler\SraLaravel\WriteScope\AttributeWriteScopeBinding;

/** TC-R2-* — Write-Scope Binding on create/update. */
final class WriteScopeBindingTest extends TestCase
{
    private function authorizer(): SraAuthorizer
    {
        $l1 = new RoleGrantSource(
            roleAbilities: [
                'sales' => ['create' => true, 'update' => true],
            ],
            userRoles: Closure::fromCallable(
                fn (mixed $user) => $user instanceof TestUser ? $user->roles : []
            ),
        );

        $wsb = new AttributeWriteScopeBinding(
            abilities: ['create', 'update'],
            resourceTypes: [TestContract::class],
            attribute: 'department_id',
            allowedValues: fn (mixed $user) => $user instanceof TestUser
                ? array_merge($user->managed_orgs, $user->org_ids)
                : [],
        );

        return new SraAuthorizer(
            grantSources: [$l1],
            writeScopeBindings: [$wsb],
        );
    }

    #[Test]
    public function tc_r2_01_create_in_own_dept_allowed(): void
    {
        $user = new TestUser('u_sales_east', roles: ['sales'], org_ids: ['OrgEast']);
        $decision = $this->authorizer()->explain(
            $user,
            'create',
            TestContract::class,
            ['department_id' => 'OrgEast']
        );

        $this->assertTrue($decision->allowed);
        $this->assertNotContains(ReasonCode::Wsb, array_map(fn ($p) => $p->path, $decision->paths));
    }

    #[Test]
    public function tc_r2_02_create_outside_dept_denied_by_wsb(): void
    {
        $user = new TestUser('u_sales_east', roles: ['sales'], org_ids: ['OrgEast']);
        $decision = $this->authorizer()->explain(
            $user,
            'create',
            TestContract::class,
            ['department_id' => 'OrgWest']
        );

        $this->assertFalse($decision->allowed);
        $this->assertSame(ReasonCode::Wsb, $decision->denyReason);
        $this->assertSame(ReasonCode::Wsb, $decision->paths[0]->path);
    }

    #[Test]
    public function tc_r2_03_update_out_of_scope_denied_by_wsb(): void
    {
        $user = new TestUser('u_sales_east', roles: ['sales'], org_ids: ['OrgEast']);
        $contract = new TestContract('contract_1', 'OrgEast');

        $decision = $this->authorizer()->explain(
            $user,
            'update',
            $contract,
            ['department_id' => 'OrgWest']
        );

        $this->assertFalse($decision->allowed);
        $this->assertSame(ReasonCode::Wsb, $decision->denyReason);
    }
}
