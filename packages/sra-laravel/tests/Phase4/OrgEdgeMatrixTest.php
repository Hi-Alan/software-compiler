<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase4;

use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\OrgEdgeMatrixGrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectType;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-R5-ORG-* — L2-D org edge × L1 role matrix. */
final class OrgEdgeMatrixTest extends TestCase
{
    /** @var array<string, array<string, string[]>> */
    private array $deptRoles = [
        'dept_A' => ['auditor' => ['u_auditor_A']],
        'dept_B' => ['pm' => ['u_pm_B']],
        'dept_C' => ['assistant' => ['u_coord_asst_C']],
        'dept_D' => ['dept_assistant' => ['u_dept_asst_D']],
    ];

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
        });

        $entity = TestProject::class;
        foreach (
            [
                ['supervising_dept', 'dept_A'],
                ['executing_dept', 'dept_B'],
                ['coordinating_dept', 'dept_C'],
            ] as [$role, $dept]
        ) {
            Stakeholder::query()->create([
                'entity_type' => $entity,
                'entity_id' => 'proj_A',
                'role_code' => $role,
                'subject_type' => SubjectType::Org->value,
                'subject_id' => $dept,
            ]);
        }
    }

    private function authorizer(): SraAuthorizer
    {
        $matrix = new OrgEdgeMatrixGrantSource(
            matrix: [
                ['rel' => 'supervising_dept', 'l1_role' => 'auditor', 'abilities' => ['project.read', 'project.audit']],
                ['rel' => 'executing_dept', 'l1_role' => 'pm', 'abilities' => ['project.read', 'project.update']],
                ['rel' => 'coordinating_dept', 'l1_role' => 'assistant', 'abilities' => ['project.read', 'project.comment']],
            ],
            entityClass: TestProject::class,
            membership: fn (string $dept, string $l1Role): array => $this->deptRoles[$dept][$l1Role] ?? [],
            userMemberships: function (TestUser $user): array {
                $out = [];
                foreach ($this->deptRoles as $dept => $roles) {
                    foreach ($roles as $role => $users) {
                        if (in_array($user->id, $users, true)) {
                            $out[] = ['dept' => $dept, 'l1_role' => $role];
                        }
                    }
                }

                return $out;
            },
        );

        return new SraAuthorizer(grantSources: [$matrix]);
    }

    #[Test]
    public function tc_r5_org_01_supervising_auditor(): void
    {
        $authz = $this->authorizer();
        $project = new TestProject('proj_A');
        $user = new TestUser('u_auditor_A');

        $read = $authz->explain($user, 'project.read', $project);
        $this->assertTrue($read->allowed);
        $this->assertSame(ReasonCode::L2dOrgEdge, $read->paths[0]->path);
        $this->assertSame('supervising_dept', $read->paths[0]->orgRel);

        $this->assertTrue($authz->check($user, 'project.audit', $project));
        $this->assertFalse($authz->check($user, 'project.update', $project));
    }

    #[Test]
    public function tc_r5_org_02_executing_pm(): void
    {
        $authz = $this->authorizer();
        $project = new TestProject('proj_A');
        $user = new TestUser('u_pm_B');

        $this->assertTrue($authz->check($user, 'project.read', $project));
        $this->assertTrue($authz->check($user, 'project.update', $project));
        $this->assertFalse($authz->check($user, 'project.audit', $project));

        $decision = $authz->explain($user, 'project.update', $project);
        $this->assertSame(ReasonCode::L2dOrgEdge, $decision->paths[0]->path);
        $this->assertSame('executing_dept', $decision->paths[0]->orgRel);
    }

    #[Test]
    public function tc_r5_org_03_coordinating_assistant(): void
    {
        $authz = $this->authorizer();
        $project = new TestProject('proj_A');
        $user = new TestUser('u_coord_asst_C');

        $this->assertTrue($authz->check($user, 'project.read', $project));
        $this->assertTrue($authz->check($user, 'project.comment', $project));
        $this->assertFalse($authz->check($user, 'project.update', $project));
        $this->assertFalse($authz->check($user, 'project.audit', $project));
    }

    #[Test]
    public function tc_r5_org_04_unrelated_dept_denied(): void
    {
        $this->assertFalse(
            $this->authorizer()->check(new TestUser('u_dept_asst_D'), 'project.read', new TestProject('proj_A'))
        );
    }

    #[Test]
    public function tc_r5_org_05_member_swap_without_changing_org_edges(): void
    {
        $authz = $this->authorizer();
        $project = new TestProject('proj_A');

        $this->assertTrue($authz->check(new TestUser('u_auditor_A'), 'project.audit', $project));

        $this->deptRoles['dept_A']['auditor'] = ['u_auditor_A2'];

        $this->assertFalse($authz->check(new TestUser('u_auditor_A'), 'project.audit', $project));
        $decision = $authz->explain(new TestUser('u_auditor_A2'), 'project.audit', $project);
        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L2dOrgEdge, $decision->paths[0]->path);

        $this->assertSame(
            3,
            Stakeholder::query()->where('subject_type', SubjectType::Org->value)->count()
        );
    }

    #[Test]
    public function tc_r6_r5_categories_and_subjects(): void
    {
        $authz = $this->authorizer();
        $categories = $authz->subjectCategories('project.audit', TestProject::class);
        $orgRels = array_map(fn ($c) => $c->orgRel, array_filter(
            $categories,
            fn ($c) => $c->path === ReasonCode::L2dOrgEdge
        ));
        $this->assertContains('supervising_dept', $orgRels);

        $l1Roles = array_map(fn ($c) => $c->l1Role, array_filter(
            $categories,
            fn ($c) => $c->path === ReasonCode::L2dOrgEdge
        ));
        $this->assertContains('auditor', $l1Roles);

        $subjects = $authz->subjects('project.audit', new TestProject('proj_A'));
        $this->assertContains('u_auditor_A', $subjects);
        $this->assertNotContains('u_pm_B', $subjects);
    }
}
