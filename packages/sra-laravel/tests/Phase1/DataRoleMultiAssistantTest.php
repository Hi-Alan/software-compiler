<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase1;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-R5-MULTI-01 — multiple assistants share the same L2-E role via dataRoles slot. */
final class DataRoleMultiAssistantTest extends TestCase
{
    private function authorizer(): SraAuthorizer
    {
        $resolver = new DataRoleStakeholderResolver([
            'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
            'doc_admin' => ['field' => 'doc_admin_id', 'type' => 'scalar'],
        ]);

        $l2 = new DataRoleGrantSource(
            resolver: $resolver,
            roleAbilities: [
                'assistant' => ['read' => true],
                'doc_admin' => ['read' => true],
            ],
        );

        return new SraAuthorizer(grantSources: [$l2]);
    }

    private function project(): TestProject
    {
        return new TestProject(
            id: 'proj_A',
            assistant_ids: ['u_zhang', 'u_li'],
            doc_admin_id: 'u_zhang',
        );
    }

    #[Test]
    public function tc_r5_multi_01_zhang_and_li_can_read_as_assistants(): void
    {
        $authz = $this->authorizer();
        $project = $this->project();

        $zhang = $authz->explain(new TestUser('u_zhang'), 'read', $project);
        $this->assertTrue($zhang->allowed);
        $this->assertSame(ReasonCode::L2eUser, $zhang->paths[0]->path);
        $this->assertSame('assistant', $zhang->paths[0]->roleCode);

        $li = $authz->explain(new TestUser('u_li'), 'read', $project);
        $this->assertTrue($li->allowed);
        $this->assertSame(ReasonCode::L2eUser, $li->paths[0]->path);
        $this->assertSame('assistant', $li->paths[0]->roleCode);

        $outsider = $authz->explain(new TestUser('u_outsider'), 'read', $project);
        $this->assertFalse($outsider->allowed);
    }

    #[Test]
    public function tc_r5_multi_02_assistant_slot_has_cardinality_n(): void
    {
        $resolver = new DataRoleStakeholderResolver([
            'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
        ]);

        $subjects = $resolver->subjects($this->project(), 'assistant');

        $this->assertGreaterThanOrEqual(2, count($subjects));
        $this->assertEqualsCanonicalizing(['u_zhang', 'u_li'], $subjects);
    }
}
