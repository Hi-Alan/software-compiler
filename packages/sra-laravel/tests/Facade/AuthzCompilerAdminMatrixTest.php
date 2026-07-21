<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Facade;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\Facade\AuthzCompiler;
use SoftwareCompiler\SraLaravel\Facade\AuthzHooks;
use SoftwareCompiler\SraLaravel\Facade\InvalidAuthzDefinitionException;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestOrder;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** data_roles admin off|overlay + Bouncer template matrix. */
final class AuthzCompilerAdminMatrixTest extends TestCase
{
    /**
     * @param  array<string, list<string>>  $store  Bouncer role name => abilities
     */
    private function hooksWithBouncer(array &$store): AuthzHooks
    {
        return new AuthzHooks(
            bouncerRoleAbilities: function (string $roleName) use (&$store): array {
                return $store[$roleName] ?? [];
            },
        );
    }

    #[Test]
    public function admin_off_ignores_bouncer_store(): void
    {
        $store = [
            'TestOrder--owner' => ['read', 'update', 'delete'],
        ];

        $authz = (new AuthzCompiler($this->hooksWithBouncer($store)))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'update', 'delete'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'admin' => 'off',
                        'abilities' => ['read'],
                    ],
                ],
            ],
        ]);

        $owner = new TestUser('u_zhang');
        $order = new TestOrder('order_1', 'draft', 'u_zhang');

        $this->assertTrue($authz->check($owner, 'read', $order));
        $this->assertFalse($authz->check($owner, 'update', $order));
        $this->assertFalse($authz->check($owner, 'delete', $order));
    }

    #[Test]
    public function admin_overlay_reads_bouncer_and_keeps_floor(): void
    {
        $store = [
            'TestOrder--owner' => ['update'], // no read in Bouncer
        ];

        $authz = (new AuthzCompiler($this->hooksWithBouncer($store)))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'update', 'submit'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'admin' => 'overlay',
                        'floor' => ['read'],
                        'recommend' => ['read', 'update'],
                        'ceiling' => ['read', 'update', 'submit'],
                    ],
                ],
            ],
        ]);

        $owner = new TestUser('u_zhang');
        $order = new TestOrder('order_1', 'draft', 'u_zhang');

        $this->assertTrue($authz->check($owner, 'read', $order), 'floor read must survive');
        $this->assertTrue($authz->check($owner, 'update', $order), 'bouncer update overlay');
        $this->assertFalse($authz->check($owner, 'submit', $order));

        $decision = $authz->explain($owner, 'read', $order);
        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L2eUser, $decision->paths[0]->path);
        $this->assertSame('owner', $decision->paths[0]->roleCode);
    }

    #[Test]
    public function admin_overlay_clamps_to_ceiling(): void
    {
        $store = [
            'TestOrder--owner' => ['read', 'update', 'delete'],
        ];

        $authz = (new AuthzCompiler($this->hooksWithBouncer($store)))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'update', 'delete'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'admin' => 'overlay',
                        'floor' => ['read'],
                        'ceiling' => ['read', 'update'],
                    ],
                ],
            ],
        ]);

        $owner = new TestUser('u_zhang');
        $order = new TestOrder('order_1', 'draft', 'u_zhang');

        $this->assertTrue($authz->check($owner, 'update', $order));
        $this->assertFalse($authz->check($owner, 'delete', $order), 'delete above ceiling');
    }

    #[Test]
    public function admin_overlay_falls_back_to_recommend_when_bouncer_empty(): void
    {
        $store = [];

        $authz = (new AuthzCompiler($this->hooksWithBouncer($store)))->compile([
            TestOrder::class => [
                'abilities' => ['read', 'update'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'admin' => 'overlay',
                        'floor' => ['read'],
                        'recommend' => ['read', 'update'],
                        'ceiling' => ['read', 'update'],
                    ],
                ],
            ],
        ]);

        $owner = new TestUser('u_zhang');
        $order = new TestOrder('order_1', 'draft', 'u_zhang');

        $this->assertTrue($authz->check($owner, 'update', $order));
    }

    #[Test]
    public function admin_overlay_requires_bouncer_hook(): void
    {
        $this->expectException(InvalidAuthzDefinitionException::class);

        (new AuthzCompiler(new AuthzHooks))->compile([
            TestOrder::class => [
                'abilities' => ['read'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'type' => 'scalar',
                        'admin' => 'overlay',
                        'floor' => ['read'],
                    ],
                ],
            ],
        ]);
    }

    #[Test]
    public function template_role_names_helper_lists_bouncer_roles(): void
    {
        $names = \SoftwareCompiler\SraLaravel\Facade\DataRoleTemplateRoles::names([
            TestOrder::class => [
                'abilities' => ['read'],
                'data_roles' => [
                    'owner' => [
                        'field' => 'owner_id',
                        'admin' => 'overlay',
                        'floor' => ['read'],
                    ],
                    'assistant' => [
                        'field' => 'assistant_ids',
                        'type' => 'array',
                        'admin' => 'off',
                        'abilities' => ['read'],
                    ],
                ],
            ],
        ]);

        $this->assertSame(['TestOrder--owner'], $names);
    }
}
