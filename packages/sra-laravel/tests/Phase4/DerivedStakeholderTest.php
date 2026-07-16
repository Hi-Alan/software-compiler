<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase4;

use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\DerivedStakeholderGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\PropagationGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Tests\Support\TestContract;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-R4-* — L2-D derived stakeholders. */
final class DerivedStakeholderTest extends TestCase
{
    /** @var array<string, array<string, string[]>> */
    private array $deptRoles = [
        'dept_D' => ['dept_assistant' => ['u_dept_asst_D']],
    ];

    /** @var array<string, TestProject> */
    private array $projects = [];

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

        $this->projects = [
            'proj_type_match' => new TestProject('proj_type_match', type: 'special_type', department_id: 'dept_D'),
            'proj_type_other' => new TestProject('proj_type_other', type: 'other', department_id: 'dept_D'),
        ];
    }

    private function derivedSource(): DerivedStakeholderGrantSource
    {
        return new DerivedStakeholderGrantSource(
            rules: [
                [
                    'id' => 'rule_dept_asst_doc_admin',
                    'entity' => TestProject::class,
                    'virtual_role' => 'doc_admin',
                    'abilities' => ['read' => true],
                    'match' => function (mixed $user, mixed $project): bool {
                        if (! $user instanceof TestUser || ! $project instanceof TestProject) {
                            return false;
                        }
                        if (($project->type ?? null) !== 'special_type') {
                            return false;
                        }
                        $dept = $project->department_id ?? null;
                        if ($dept === null) {
                            return false;
                        }

                        return in_array($user->id, $this->deptRoles[$dept]['dept_assistant'] ?? [], true);
                    },
                    'subjects' => function (mixed $project): array {
                        if (! $project instanceof TestProject || ($project->type ?? null) !== 'special_type') {
                            return [];
                        }
                        $dept = $project->department_id ?? null;

                        return $dept === null ? [] : ($this->deptRoles[$dept]['dept_assistant'] ?? []);
                    },
                ],
            ],
        );
    }

    private function authorizer(): SraAuthorizer
    {
        $derived = $this->derivedSource();

        $l3p = new PropagationGrantSource(
            rules: [
                [
                    'from_entity' => TestProject::class,
                    'from_role' => 'doc_admin',
                    'to_entity' => TestContract::class,
                    'ability' => 'read',
                    'parent_id_field' => 'project_id',
                ],
            ],
            resolver: new TableStakeholderResolver,
            parentRoleProviders: [$derived],
            resolveParent: fn (string $entityClass, string $id) => $this->projects[$id] ?? null,
        );

        return new SraAuthorizer(grantSources: [$derived, $l3p]);
    }

    #[Test]
    public function tc_r4_01_dept_assistant_derives_doc_admin_read(): void
    {
        $decision = $this->authorizer()->explain(
            new TestUser('u_dept_asst_D'),
            'read',
            $this->projects['proj_type_match']
        );

        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L2d, $decision->paths[0]->path);
        $this->assertSame('rule_dept_asst_doc_admin', $decision->paths[0]->ruleId);
    }

    #[Test]
    public function tc_r4_02_type_mismatch_no_derive(): void
    {
        $this->assertFalse(
            $this->authorizer()->check(
                new TestUser('u_dept_asst_D'),
                'read',
                $this->projects['proj_type_other']
            )
        );
    }

    #[Test]
    public function tc_r4_03_assistant_swap_without_project_user_edges(): void
    {
        $authz = $this->authorizer();
        $project = $this->projects['proj_type_match'];

        $this->assertTrue($authz->check(new TestUser('u_dept_asst_D'), 'read', $project));

        $this->deptRoles['dept_D']['dept_assistant'] = ['u_dept_asst_D_new'];

        $this->assertFalse($authz->check(new TestUser('u_dept_asst_D'), 'read', $project));
        $decision = $authz->explain(new TestUser('u_dept_asst_D_new'), 'read', $project);
        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L2d, $decision->paths[0]->path);
        $this->assertSame(0, \SoftwareCompiler\SraLaravel\Models\Stakeholder::query()->count());
    }

    #[Test]
    public function tc_r4_04_derived_doc_admin_reads_contract_via_l3p(): void
    {
        $contract = new TestContract('contract_dept_D', 'dept_D', 'proj_type_match');
        $decision = $this->authorizer()->explain(new TestUser('u_dept_asst_D'), 'read', $contract);

        $this->assertTrue($decision->allowed);
        $paths = array_map(fn ($p) => $p->path, $decision->paths);
        $this->assertContains(ReasonCode::L3p, $paths);
        $this->assertContains(ReasonCode::L2d, $paths);
    }

    #[Test]
    public function tc_r6_r4_categories_and_subjects(): void
    {
        $authz = $this->authorizer();
        $categories = $authz->subjectCategories('read', TestProject::class);
        $ruleIds = array_map(fn ($c) => $c->ruleId, $categories);
        $this->assertContains('rule_dept_asst_doc_admin', $ruleIds);

        $subjects = $authz->subjects('read', $this->projects['proj_type_match']);
        $this->assertContains('u_dept_asst_D', $subjects);
        $this->assertNotContains('u_dept_asst_D_new', $subjects);
    }
}
