<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase0;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-EXPLAIN-01 — explain returns auditable decision paths. */
final class ExplainTest extends TestCase
{
    #[Test]
    public function tc_explain_01_returns_decision_with_role_code(): void
    {
        $project = new TestProject('proj_A');

        $l2 = new ArrayGrantSource(
            matrix: [
                TestProject::class.':proj_A' => ['read' => ['u_zhang' => true]],
            ],
            reasonCode: ReasonCode::L2eUser,
            roleCodes: [TestProject::class.':proj_A' => 'assistant'],
        );

        $authz = new SraAuthorizer(grantSources: [$l2]);
        $user = new TestUser('u_zhang');

        $decision = $authz->explain($user, 'read', $project);

        $this->assertTrue($decision->allowed);
        $this->assertSame('l2e_user', $decision->paths[0]->path->value);
        $this->assertSame('assistant', $decision->paths[0]->roleCode);

        $array = $decision->toArray();
        $this->assertArrayHasKey('allowed', $array);
        $this->assertArrayHasKey('paths', $array);
        $this->assertSame('assistant', $array['paths'][0]['role_code']);
    }
}
