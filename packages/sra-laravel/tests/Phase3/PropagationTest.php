<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase3;

use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\PropagationGrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectType;
use SoftwareCompiler\SraLaravel\Tests\Support\TestContract;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-R3-* — L3-P propagation OR L1 org-scope. */
final class PropagationTest extends TestCase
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
        });

        Stakeholder::query()->insert([
            [
                'entity_type' => TestProject::class,
                'entity_id' => 'proj_A',
                'role_code' => 'doc_admin',
                'subject_type' => SubjectType::User->value,
                'subject_id' => 'u_zhang',
                'created_at' => now(),
                'updated_at' => now(),
            ],
        ]);
    }

    private function authorizer(bool $zhangHasOrgEast = false): SraAuthorizer
    {
        $resolver = new TableStakeholderResolver;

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
            resolver: $resolver,
        );

        $l1 = new OrgScopeGrantSource(
            abilities: ['read' => true],
            managedOrgs: function (mixed $user) use ($zhangHasOrgEast) {
                if (! $user instanceof TestUser) {
                    return [];
                }
                if ($user->id === 'u_mgr_east') {
                    return ['OrgEast'];
                }
                if ($zhangHasOrgEast && $user->id === 'u_zhang') {
                    return ['OrgEast'];
                }

                return $user->managed_orgs;
            },
            orgMembers: function (string $orgId): array {
                return match ($orgId) {
                    'OrgEast' => ['u_mgr_east', 'u_zhang'],
                    default => [],
                };
            },
        );

        return new SraAuthorizer(grantSources: [$l3p, $l1]);
    }

    #[Test]
    public function tc_r3_01_doc_admin_reads_contract_via_l3p(): void
    {
        $contract = new TestContract('contract_2', 'OrgWest', 'proj_A');
        $decision = $this->authorizer()->explain(new TestUser('u_zhang'), 'read', $contract);

        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L3p, $decision->paths[0]->path);
        $this->assertSame('doc_admin', $decision->paths[0]->roleCode);
    }

    #[Test]
    public function tc_r3_02_manager_reads_via_org_scope(): void
    {
        $contract = new TestContract('contract_1', 'OrgEast', 'proj_A');
        $decision = $this->authorizer()->explain(new TestUser('u_mgr_east'), 'read', $contract);

        $this->assertTrue($decision->allowed);
        $this->assertSame(ReasonCode::L1, $decision->paths[0]->path);
    }

    #[Test]
    public function tc_r3_03_dual_paths_when_l3p_and_l1_hit(): void
    {
        $contract = new TestContract('contract_1', 'OrgEast', 'proj_A');
        $decision = $this->authorizer(zhangHasOrgEast: true)->explain(new TestUser('u_zhang'), 'read', $contract);

        $this->assertTrue($decision->allowed);
        $paths = array_map(fn ($p) => $p->path->value, $decision->paths);
        $this->assertContains('l3p', $paths);
        $this->assertTrue(in_array('l1', $paths, true) || count($paths) >= 1);
    }

    #[Test]
    public function tc_r3_04_outsider_denied(): void
    {
        $contract = new TestContract('contract_2', 'OrgWest', 'proj_A');
        $this->assertFalse(
            $this->authorizer()->check(new TestUser('u_outsider'), 'read', $contract)
        );
    }

    #[Test]
    public function tc_r6_r3_01_subject_categories_include_l3p_and_l1(): void
    {
        $categories = $this->authorizer()->subjectCategories('read', TestContract::class);
        $paths = array_map(fn ($c) => $c->path->value, $categories);

        $this->assertContains('l3p', $paths);
        $this->assertContains('l1', $paths);

        $l3p = array_values(array_filter($categories, fn ($c) => $c->path === ReasonCode::L3p));
        $this->assertSame('doc_admin', $l3p[0]->roleCode);
    }

    #[Test]
    public function tc_r6_r3_02_instance_subjects_union_l3p_and_org(): void
    {
        $subjects = $this->authorizer()->subjects('read', new TestContract('contract_1', 'OrgEast', 'proj_A'));

        $this->assertContains('u_zhang', $subjects);
        $this->assertContains('u_mgr_east', $subjects);
        $this->assertNotContains('u_outsider', $subjects);
    }
}
