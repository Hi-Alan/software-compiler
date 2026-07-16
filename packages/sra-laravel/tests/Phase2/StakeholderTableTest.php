<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase2;

use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\StakeholderGrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectType;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** Phase 2: stakeholder table — cardinality N, user|org polymorphism, explain l2e_*. */
final class StakeholderTableTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();

        Schema::create('sra_stakeholders', function (Blueprint $table) {
            $table->id();
            $table->string('entity_type');
            $table->string('entity_id');
            $table->string('role_code');
            $table->string('subject_type');
            $table->string('subject_id');
            $table->timestamps();

            $table->unique(
                ['entity_type', 'entity_id', 'role_code', 'subject_type', 'subject_id'],
                'sra_stakeholders_unique_edge'
            );
            $table->index(
                ['subject_type', 'subject_id', 'role_code'],
                'sra_stakeholders_subject_idx'
            );
        });

        $entity = TestProject::class;
        $eid = 'proj_A';

        Stakeholder::query()->insert([
            ['entity_type' => $entity, 'entity_id' => $eid, 'role_code' => 'assistant', 'subject_type' => 'user', 'subject_id' => 'u_zhang', 'created_at' => now(), 'updated_at' => now()],
            ['entity_type' => $entity, 'entity_id' => $eid, 'role_code' => 'assistant', 'subject_type' => 'user', 'subject_id' => 'u_li', 'created_at' => now(), 'updated_at' => now()],
            ['entity_type' => $entity, 'entity_id' => $eid, 'role_code' => 'doc_admin', 'subject_type' => 'user', 'subject_id' => 'u_zhang', 'created_at' => now(), 'updated_at' => now()],
            ['entity_type' => $entity, 'entity_id' => $eid, 'role_code' => 'supervising_dept', 'subject_type' => 'org', 'subject_id' => 'dept_A', 'created_at' => now(), 'updated_at' => now()],
            ['entity_type' => $entity, 'entity_id' => $eid, 'role_code' => 'executing_dept', 'subject_type' => 'org', 'subject_id' => 'dept_B', 'created_at' => now(), 'updated_at' => now()],
        ]);
    }

    private function authorizer(): SraAuthorizer
    {
        $resolver = new TableStakeholderResolver;

        $l2 = new StakeholderGrantSource(
            resolver: $resolver,
            roleAbilities: [
                'assistant' => ['read' => true],
                'doc_admin' => ['read' => true],
                'supervising_dept' => ['read' => true],
                'executing_dept' => ['read' => true],
            ],
        );

        return new SraAuthorizer(grantSources: [$l2]);
    }

    #[Test]
    public function multi_assistant_users_can_read_via_table(): void
    {
        $authz = $this->authorizer();
        $project = new TestProject('proj_A');

        $zhang = $authz->explain(new TestUser('u_zhang'), 'read', $project);
        $this->assertTrue($zhang->allowed);
        $this->assertSame(ReasonCode::L2eUser, $zhang->paths[0]->path);
        $this->assertSame('assistant', $zhang->paths[0]->roleCode);

        $li = $authz->explain(new TestUser('u_li'), 'read', $project);
        $this->assertTrue($li->allowed);
        $this->assertSame(ReasonCode::L2eUser, $li->paths[0]->path);

        $outsider = $authz->explain(new TestUser('u_outsider'), 'read', $project);
        $this->assertFalse($outsider->allowed);
    }

    #[Test]
    public function assistant_role_has_cardinality_n_on_table(): void
    {
        $resolver = new TableStakeholderResolver;
        $subjects = $resolver->subjects(new TestProject('proj_A'), 'assistant', SubjectType::User);

        $this->assertGreaterThanOrEqual(2, count($subjects));
        $this->assertEqualsCanonicalizing(['u_zhang', 'u_li'], $subjects);
    }

    #[Test]
    public function org_edges_are_stored_and_described_as_l2e_org(): void
    {
        $authz = $this->authorizer();
        $categories = $authz->subjectCategories('read', new TestProject('proj_A'));

        $paths = array_map(fn ($c) => $c->path, $categories);
        $this->assertContains(ReasonCode::L2eUser, $paths);
        $this->assertContains(ReasonCode::L2eOrg, $paths);

        $orgRoles = array_map(
            fn ($c) => $c->roleCode,
            array_filter($categories, fn ($c) => $c->path === ReasonCode::L2eOrg)
        );
        $this->assertContains('supervising_dept', $orgRoles);
        $this->assertContains('executing_dept', $orgRoles);
    }

    #[Test]
    public function instance_subjects_returns_bounded_user_edges_only(): void
    {
        $authz = $this->authorizer();
        $subjects = $authz->subjects('read', new TestProject('proj_A'));

        $this->assertContains('u_zhang', $subjects);
        $this->assertContains('u_li', $subjects);
        $this->assertNotContains('dept_A', $subjects);
        $this->assertNotContains('dept_B', $subjects);
    }

    #[Test]
    public function unique_edge_constraint_rejects_duplicate(): void
    {
        $this->expectException(\Illuminate\Database\QueryException::class);

        Stakeholder::query()->create([
            'entity_type' => TestProject::class,
            'entity_id' => 'proj_A',
            'role_code' => 'assistant',
            'subject_type' => SubjectType::User->value,
            'subject_id' => 'u_zhang',
        ]);
    }
}
