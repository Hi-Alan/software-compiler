<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase3;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;
use SoftwareCompiler\SraLaravel\Parent\ControlledByParent;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestOrder;
use SoftwareCompiler\SraLaravel\Tests\Support\TestOrderLine;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-R1-01 / TC-R1-02 — L3-C Controlled-by-Parent. */
final class ControlledByParentTest extends TestCase
{
    private function authorizer(): SraAuthorizer
    {
        $l2 = new ArrayGrantSource(
            matrix: [
                TestOrder::class.':order_1' => ['update' => ['u_zhang' => true], 'read' => ['u_zhang' => true]],
                TestOrder::class.':order_2' => ['update' => ['u_zhang' => true], 'read' => ['u_zhang' => true]],
            ],
            reasonCode: ReasonCode::L2eUser,
            roleCodes: [
                TestOrder::class.':order_1' => 'owner',
                TestOrder::class.':order_2' => 'owner',
            ],
        );

        $state = new FieldStateConstraint(rules: [
            'update' => ['status' => ['!=' => 'pending_approval']],
        ]);

        $controlled = new ControlledByParent([
            TestOrderLine::class => [
                'parent' => TestOrder::class,
                'resolve' => fn (TestOrderLine $line) => $line->order
                    ?? new TestOrder($line->order_id, 'draft', 'u_zhang'),
            ],
        ]);

        return new SraAuthorizer(
            stateConstraints: [$state],
            grantSources: [$l2],
            controlledByParent: $controlled,
        );
    }

    #[Test]
    public function tc_r1_01_line_update_reduces_to_parent(): void
    {
        $order = new TestOrder('order_1', 'draft', 'u_zhang');
        $line = new TestOrderLine('line_1', 'order_1', $order);

        $decision = $this->authorizer()->explain(new TestUser('u_zhang'), 'update', $line);

        $this->assertTrue($decision->allowed);
        $paths = array_map(fn ($p) => $p->path, $decision->paths);
        $this->assertContains(ReasonCode::L3c, $paths);
        $this->assertSame(ReasonCode::L3c, $decision->paths[0]->path);
        $this->assertStringContainsString('order_1', (string) $decision->paths[0]->description);
    }

    #[Test]
    public function tc_r1_02_parent_pending_denies_line_update(): void
    {
        $order = new TestOrder('order_2', 'pending_approval', 'u_zhang');
        $line = new TestOrderLine('line_2', 'order_2', $order);

        $decision = $this->authorizer()->explain(new TestUser('u_zhang'), 'update', $line);

        $this->assertFalse($decision->allowed);
        $paths = array_map(fn ($p) => $p->path, $decision->paths);
        $this->assertContains(ReasonCode::L3c, $paths);
        $this->assertContains(ReasonCode::State, $paths);
        $this->assertSame(ReasonCode::State, $decision->denyReason);
    }
}
