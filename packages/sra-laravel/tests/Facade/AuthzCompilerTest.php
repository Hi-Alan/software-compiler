<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Facade;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\Facade\AuthzCompiler;
use SoftwareCompiler\SraLaravel\Facade\AuthzHooks;
use SoftwareCompiler\SraLaravel\Facade\InvalidAuthzDefinitionException;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestContract;
use SoftwareCompiler\SraLaravel\Tests\Support\TestOrder;
use SoftwareCompiler\SraLaravel\Tests\Support\TestOrderLine;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** Declarative AuthzCompiler facade — narrow definition → SraAuthorizer. */
final class AuthzCompilerTest extends TestCase
{
    private function hooks(): AuthzHooks
    {
        return new AuthzHooks(
            managedOrgs: fn (mixed $user) => $user instanceof TestUser ? $user->managed_orgs : [],
            userRoles: fn (mixed $user) => $user instanceof TestUser ? $user->roles : [],
            resolveParent: function (string $entityClass, string $id): mixed {
                if ($entityClass === TestProject::class && $id === 'proj_A') {
                    return new TestProject(
                        id: 'proj_A',
                        assistant_ids: ['u_zhang'],
                        doc_admin_id: 'u_zhang',
                    );
                }
                if ($entityClass === TestOrder::class && $id === 'order_1') {
                    return new TestOrder('order_1', 'draft', 'u_zhang');
                }

                return null;
            },
        );
    }

    #[Test]
    public function compiles_data_roles_state_and_org_scope(): void
    {
        $authz = (new AuthzCompiler($this->hooks()))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'update'],
                'state' => [
                    'update' => ['status' => ['!=' => 'pending_approval']],
                ],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'abilities' => ['read', 'update'],
                    ],
                ],
                'org_scope' => [
                    'abilities' => ['read'],
                    'department_column' => 'department_id',
                ],
            ],
        ]);

        $owner = new TestUser('u_zhang');
        $draft = new TestOrder('order_1', 'draft', 'u_zhang');
        $pending = new TestOrder('order_2', 'pending_approval', 'u_zhang');

        $this->assertTrue($authz->check($owner, 'update', $draft));
        $this->assertFalse($authz->check($owner, 'update', $pending));

        $decision = $authz->explain($owner, 'read', $draft);
        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L2eUser, $decision->paths[0]->path);
        $this->assertSame('owner', $decision->paths[0]->roleCode);

        $this->assertSame(['read', 'update'], $authz->abilities($owner, $draft));
    }

    #[Test]
    public function multi_model_data_roles_do_not_cross_contaminate(): void
    {
        $authz = (new AuthzCompiler($this->hooks()))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'update'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'abilities' => ['read', 'update'],
                    ],
                ],
            ],
            TestProject::class => [
                'abilities' => ['read'],
                'data_roles' => [
                    'assistant' => [
                        'field' => 'assistant_ids',
                        'type' => 'array',
                        'abilities' => ['read'],
                    ],
                ],
            ],
        ]);

        $zhang = new TestUser('u_zhang');
        $order = new TestOrder('order_1', 'draft', 'u_zhang');
        $project = new TestProject(id: 'proj_A', assistant_ids: ['u_li']);

        $this->assertTrue($authz->check($zhang, 'update', $order));
        $this->assertFalse($authz->check($zhang, 'read', $project));

        $li = new TestUser('u_li');
        $this->assertTrue($authz->check($li, 'read', $project));
        $this->assertFalse($authz->check($li, 'read', $order));
    }

    #[Test]
    public function compiles_l1_roles(): void
    {
        $authz = (new AuthzCompiler($this->hooks()))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'create'],
                'roles' => [
                    'sales' => ['read', 'create'],
                ],
            ],
        ]);

        $sales = new TestUser('u_sales', roles: ['sales']);
        $clerk = new TestUser('u_clerk', roles: ['clerk']);

        $this->assertTrue($authz->check($sales, 'create', TestOrder::class));
        $this->assertFalse($authz->check($clerk, 'create', TestOrder::class));
    }

    #[Test]
    public function compiles_controlled_by_parent(): void
    {
        $authz = (new AuthzCompiler($this->hooks()))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'update'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'abilities' => ['read', 'update'],
                    ],
                ],
                'state' => [
                    'update' => ['status' => ['!=' => 'pending_approval']],
                ],
            ],
            TestOrderLine::class => [
                'abilities' => ['read', 'update'],
                'controlled_by_parent' => [
                    'parent' => TestOrder::class,
                    'parent_id' => 'order_id',
                ],
            ],
        ]);

        $zhang = new TestUser('u_zhang');
        $line = new TestOrderLine(
            id: 'line_1',
            order_id: 'order_1',
            order: new TestOrder('order_1', 'draft', 'u_zhang'),
        );

        $decision = $authz->explain($zhang, 'read', $line);
        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L3c, $decision->paths[0]->path);
    }

    #[Test]
    public function compiles_propagate_via_data_roles_on_parent(): void
    {
        $authz = (new AuthzCompiler($this->hooks()))->compile([
            TestProject::class => [
                'abilities' => ['read'],
                'data_roles' => [
                    'doc_admin' => [
                        'field' => 'doc_admin_id',
                        'type' => 'scalar',
                        'abilities' => ['read'],
                    ],
                ],
            ],
            TestContract::class => [
                'abilities' => ['read'],
                'propagate' => [
                    [
                        'from' => TestProject::class,
                        'role' => 'doc_admin',
                        'ability' => 'read',
                        'parent_id' => 'project_id',
                    ],
                ],
            ],
        ]);

        $zhang = new TestUser('u_zhang');
        $contract = new TestContract('contract_1', 'OrgWest', 'proj_A');
        $decision = $authz->explain($zhang, 'read', $contract);

        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L3p, $decision->paths[0]->path);
    }

    #[Test]
    public function compiles_write_scope(): void
    {
        $authz = (new AuthzCompiler($this->hooks()))->compile([
            TestContract::class => [
                'abilities' => ['create'],
                'roles' => [
                    'sales' => ['create'],
                ],
                'write_scope' => [
                    'create' => [
                        'attribute' => 'department_id',
                        'allowed' => 'managed_orgs',
                    ],
                ],
            ],
        ]);

        $sales = new TestUser('u_sales', roles: ['sales'], managed_orgs: ['OrgEast']);

        $this->assertTrue($authz->check(
            $sales,
            'create',
            TestContract::class,
            ['department_id' => 'OrgEast'],
        ));
        $this->assertFalse($authz->check(
            $sales,
            'create',
            TestContract::class,
            ['department_id' => 'OrgWest'],
        ));
    }

    #[Test]
    public function rejects_definition_without_abilities(): void
    {
        $this->expectException(InvalidAuthzDefinitionException::class);

        (new AuthzCompiler($this->hooks()))->compile([
            TestOrder::class => [
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'abilities' => ['read'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function rejects_unknown_top_level_keys(): void
    {
        $this->expectException(InvalidAuthzDefinitionException::class);

        (new AuthzCompiler($this->hooks()))->compile([
            TestOrder::class => [
                'abilities' => ['read'],
                'mystery' => true,
            ],
        ]);
    }

    #[Test]
    public function org_scope_is_scoped_to_declaring_model(): void
    {
        $authz = (new AuthzCompiler($this->hooks()))->compile([
            TestOrder::class => [
                'abilities' => ['read'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'abilities' => ['read'],
                    ],
                ],
            ],
            TestContract::class => [
                'abilities' => ['read'],
                'org_scope' => [
                    'abilities' => ['read'],
                ],
            ],
        ]);

        // Manager has OrgEast but is not order owner — must not gain Order.read via Contract's org_scope.
        $mgr = new TestUser('u_mgr', managed_orgs: ['OrgEast']);
        $order = new TestOrder('order_1', 'draft', 'u_other');

        $this->assertFalse($authz->check($mgr, 'read', $order));

        $contract = new TestContract('c1', 'OrgEast', 'proj_A');
        $this->assertTrue($authz->check($mgr, 'read', $contract));
    }
}
