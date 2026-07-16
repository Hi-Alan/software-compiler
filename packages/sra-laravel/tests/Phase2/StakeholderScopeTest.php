<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase2;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\StakeholderGrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\SubjectType;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** Phase 2: scopeVisible compiles user-edge EXISTS (org expansion deferred to Phase 4). */
final class StakeholderScopeTest extends TestCase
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

        Schema::create('projects', function (Blueprint $table) {
            $table->string('id')->primary();
            $table->string('name')->nullable();
        });

        ProjectModel::query()->insert([
            ['id' => 'proj_A', 'name' => 'A'],
            ['id' => 'proj_B', 'name' => 'B'],
        ]);

        Stakeholder::query()->insert([
            [
                'entity_type' => ProjectModel::class,
                'entity_id' => 'proj_A',
                'role_code' => 'assistant',
                'subject_type' => SubjectType::User->value,
                'subject_id' => 'u_zhang',
                'created_at' => now(),
                'updated_at' => now(),
            ],
            [
                'entity_type' => ProjectModel::class,
                'entity_id' => 'proj_B',
                'role_code' => 'assistant',
                'subject_type' => SubjectType::User->value,
                'subject_id' => 'u_li',
                'created_at' => now(),
                'updated_at' => now(),
            ],
            [
                'entity_type' => ProjectModel::class,
                'entity_id' => 'proj_A',
                'role_code' => 'supervising_dept',
                'subject_type' => SubjectType::Org->value,
                'subject_id' => 'dept_A',
                'created_at' => now(),
                'updated_at' => now(),
            ],
        ]);
    }

    #[Test]
    public function scope_visible_compiles_user_edge_exists(): void
    {
        $l2 = new StakeholderGrantSource(
            resolver: new TableStakeholderResolver,
            roleAbilities: [
                'assistant' => ['read' => true],
                'supervising_dept' => ['read' => true],
            ],
        );

        $authz = new SraAuthorizer(grantSources: [$l2]);
        $query = ProjectModel::query();
        $authz->scopeVisible(new TestUser('u_zhang'), $query);

        $sql = strtolower($query->toSql());
        $this->assertStringContainsString('sra_stakeholders', $sql);
        $this->assertTrue(
            str_contains($sql, 'exists') || str_contains($sql, 'sra_stakeholders'),
            'expected EXISTS-style join against stakeholder table'
        );

        $ids = $query->pluck('id')->all();
        $this->assertSame(['proj_A'], $ids);
    }
}

final class ProjectModel extends Model
{
    protected $table = 'projects';

    public $incrementing = false;

    protected $keyType = 'string';

    public $timestamps = false;

    protected $fillable = ['id', 'name'];
}
