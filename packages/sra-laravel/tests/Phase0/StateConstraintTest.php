<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase0;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestOrder;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-STATE-01, TC-STATE-02 — business state gate short-circuits grants. */
final class StateConstraintTest extends TestCase
{
    private function authorizer(): SraAuthorizer
    {
        $order1 = new TestOrder('order_1', 'draft', 'u_zhang');
        $order2 = new TestOrder('order_2', 'pending_approval', 'u_zhang');

        $l2 = new ArrayGrantSource(
            matrix: [
                TestOrder::class.':order_1' => ['update' => ['u_zhang' => true]],
                TestOrder::class.':order_2' => ['update' => ['u_zhang' => true]],
            ],
            reasonCode: ReasonCode::L2eUser,
            roleCodes: [
                TestOrder::class.':order_1' => 'assistant',
                TestOrder::class.':order_2' => 'assistant',
            ],
        );

        $state = new FieldStateConstraint(
            rules: [
                'update' => ['status' => ['!=' => 'pending_approval']],
            ],
        );

        return new SraAuthorizer(
            stateConstraints: [$state],
            grantSources: [$l2],
            registeredAbilities: ['update'],
        );
    }

    #[Test]
    public function tc_state_01_pending_approval_order_cannot_be_updated(): void
    {
        $authz = $this->authorizer();
        $user = new TestUser('u_zhang');
        $order = new TestOrder('order_2', 'pending_approval', 'u_zhang');

        $decision = $authz->explain($user, 'update', $order);

        $this->assertFalse($decision->allowed);
        $this->assertSame(ReasonCode::State, $decision->denyReason);
        $this->assertCount(1, $decision->paths);
        $this->assertSame(ReasonCode::State, $decision->paths[0]->path);
    }

    #[Test]
    public function tc_state_02_draft_order_can_be_updated_via_grant(): void
    {
        $authz = $this->authorizer();
        $user = new TestUser('u_zhang');
        $order = new TestOrder('order_1', 'draft', 'u_zhang');

        $decision = $authz->explain($user, 'update', $order);

        $this->assertTrue($decision->allowed);
        $this->assertNull($decision->denyReason);
        $this->assertNotContains(ReasonCode::State, array_map(fn ($p) => $p->path, $decision->paths));
        $this->assertContains(ReasonCode::L2eUser, array_map(fn ($p) => $p->path, $decision->paths));
    }
}
