<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase1;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\Exceptions\AbilityNotListableException;
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/** TC-LIST-01 / TC-LIST-02 — scopeVisible compiles to SQL; non-listable scopeAbility fails. */
final class ScopeVisibleTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();

        Schema::create('contracts', function (Blueprint $table) {
            $table->string('id')->primary();
            $table->string('department_id');
        });

        ContractModel::query()->create(['id' => 'contract_1', 'department_id' => 'OrgEast']);
        ContractModel::query()->create(['id' => 'contract_2', 'department_id' => 'OrgWest']);
    }

    #[Test]
    public function tc_list_01_scope_visible_compiles_org_scope_to_sql(): void
    {
        $l1 = new OrgScopeGrantSource(
            abilities: ['read' => true],
            departmentColumn: 'department_id',
            managedOrgs: fn (mixed $user) => $user instanceof TestUser ? $user->managed_orgs : [],
        );

        $authz = new SraAuthorizer(grantSources: [$l1]);
        $mgr = new TestUser('u_mgr_east', managed_orgs: ['OrgEast']);

        $query = ContractModel::query();
        $authz->scopeVisible($mgr, $query);

        $sql = $query->toSql();
        $this->assertStringContainsString('department_id', $sql);
        $this->assertDoesNotMatchRegularExpression('/\bselect\b.*\bfrom\b.*\bwhere\b.*\bin\b.*check/i', $sql);

        $ids = $query->pluck('id')->all();
        $this->assertSame(['contract_1'], $ids);
    }

    #[Test]
    public function tc_list_02_non_listable_scope_ability_throws(): void
    {
        $authz = new SraAuthorizer(
            grantSources: [],
            listableAbilities: ['sales_appr'],
        );

        $this->expectException(AbilityNotListableException::class);
        $authz->scopeAbility(new TestUser('u_zhang'), 'update', ContractModel::query());
    }
}

final class ContractModel extends Model
{
    protected $table = 'contracts';

    public $incrementing = false;

    protected $keyType = 'string';

    public $timestamps = false;

    protected $fillable = ['id', 'department_id'];
}
