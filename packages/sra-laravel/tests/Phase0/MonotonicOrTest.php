<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase0;

use Closure;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\RoleGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestOrder;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** Golden: monotone OR — any single grant allows; adding grants never revokes. */
final class MonotonicOrTest extends TestCase
{
    #[Test]
    public function either_l1_or_l2_grant_allows(): void
    {
        $order = new TestOrder('order_1', 'draft', 'u_outsider');

        $l1 = new RoleGrantSource(
            roleAbilities: ['sales' => ['read' => true]],
            userRoles: Closure::fromCallable(fn (mixed $user) => $user instanceof TestUser ? $user->roles : []),
        );

        $l2 = new ArrayGrantSource(
            matrix: [TestOrder::class.':order_1' => ['read' => ['u_zhang' => true]]],
            reasonCode: ReasonCode::L2eUser,
        );

        $authz = new SraAuthorizer(grantSources: [$l1, $l2]);

        $zhang = new TestUser('u_zhang', ['sales']);
        $outsider = new TestUser('u_outsider');

        $zhangDecision = $authz->explain($zhang, 'read', $order);
        $this->assertTrue($zhangDecision->allowed);
        $this->assertGreaterThanOrEqual(1, count($zhangDecision->paths));

        $outsiderDecision = $authz->explain($outsider, 'read', $order);
        $this->assertFalse($outsiderDecision->allowed);
    }
}
