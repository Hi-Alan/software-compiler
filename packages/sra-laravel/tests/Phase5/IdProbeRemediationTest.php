<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase5;

use Illuminate\Auth\GenericUser;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\Facade\AuthzCompiler;
use SoftwareCompiler\SraLaravel\Facade\AuthzHooks;
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\FieldScopeGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\PropagationGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\StakeholderGrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectType;
use SoftwareCompiler\SraLaravel\Tests\Support\ProbeChild;
use SoftwareCompiler\SraLaravel\Tests\Support\ProbeSubject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/**
 * The `id` probe: `property_exists($subject, 'id')` as an authorization guard.
 *
 * WHY THIS FILE EXISTS
 * -------------------
 * The guard asked "is `id` a declared PHP property?", which is a different
 * question from "does this subject have an id". An Eloquent model keeps its
 * columns in an internal array and serves them through __get, so the guard is
 * false for every column. The code then fell through to `(string) $subject`, and
 * Eloquent's __toString returned the model's whole JSON:
 *
 *   property_exists($model, 'id')  === false
 *   (string) $model                === '{"id":1,"roles":"admin","dept":"d7"}'
 *   $model->getKey()               === 1        // the correct value, unread
 *
 * So an authorization matrix configured for subject id "1" was keyed "1" for a
 * stdClass user and '{"id":1,...}' for an Eloquent one. Same user, same id, two
 * different answers — the subject's CLASS decided the authorization result. Not a
 * fail-closed bug: a wrong-grant bug.
 *
 * Every subject below is a ProbeSubject (columns via setRawAttributes) or a
 * GenericUser. TestUser and stdClass are deliberately NOT used as the subject of
 * an id assertion: both declare a real `id` property, so property_exists is
 * true, so they walk past the guard and can never reach the broken fallback.
 * They were the reason 77 tests could be green with the probe wrong. See
 * ProbeSubject for the full argument; `test_fixture_would_have_hidden_the_bug`
 * pins it as an executable claim rather than a comment.
 *
 * Each case names the production call site it covers, so reverting one fix fails
 * exactly one case.
 */
final class IdProbeRemediationTest extends TestCase
{
    // -----------------------------------------------------------------------
    // The fixture itself
    // -----------------------------------------------------------------------

    /**
     * Pins the premise of this whole file as an assertion.
     *
     * If a future Laravel made property_exists() see Eloquent attributes, the
     * probe would stop being wrong — and this test would go red telling us the
     * fixtures no longer prove anything, rather than the suite silently
     * continuing to pass for the wrong reason.
     */
    #[Test]
    public function fixture_would_have_hidden_the_bug(): void
    {
        $model = new ProbeSubject(['id' => 1]);

        // The defect: false for an id the model plainly has.
        $this->assertFalse(
            property_exists($model, 'id'),
            'ProbeSubject no longer reproduces the defect — the other cases in '
            .'this file can no longer prove the probe was fixed.'
        );

        // The mask: declared properties DO pass the guard, which is why the
        // pre-existing stdClass / TestUser fixtures could not catch this.
        $this->assertTrue(property_exists(new TestUser('1'), 'id'));
        $this->assertTrue(property_exists((object) ['id' => 1], 'id'));

        // Both masked shapes still answer correctly through the fixed reader,
        // so their presence in the rest of the suite stays valid.
        $this->assertSame('1', SubjectAttribute::castedValue(new TestUser('1'), 'id'));
        $this->assertSame('1', SubjectAttribute::castedValue((object) ['id' => 1], 'id'));
    }

    // -----------------------------------------------------------------------
    // SubjectAttribute::castedValue() — the shared reader
    // -----------------------------------------------------------------------

    #[Test]
    public function value_reads_an_eloquent_column(): void
    {
        $this->assertSame('1', SubjectAttribute::castedValue(new ProbeSubject(['id' => 1]), 'id'));

        // A string-keyed host declares keyType='string'; the reader must then
        // hand back the string the column actually holds.
        $this->assertSame(
            'u_zhang',
            SubjectAttribute::castedValue(ProbeSubject::withStringKey(['id' => 'u_zhang']), 'id')
        );
    }

    /**
     * The 500. `(string) $genericUser` raised `Error: Object of class
     * Illuminate\Auth\GenericUser could not be converted to string`, and
     * Auth::user() may return a GenericUser — so this was a fatal in the middle
     * of an authorization check, not a denial.
     */
    #[Test]
    public function value_reads_generic_user_instead_of_throwing(): void
    {
        $user = new GenericUser(['id' => 1]);

        $this->assertSame('1', SubjectAttribute::castedValue($user, 'id'));
    }

    /**
     * A subject that cannot answer returns null, never a cast and never an
     * error. null is the fail-closed answer and is deliberately distinct from
     * '' — conflating them is what let the probe stay wrong so long.
     */
    #[Test]
    public function value_returns_null_for_subjects_it_cannot_read(): void
    {
        $this->assertNull(SubjectAttribute::castedValue(new ProbeSubject(['x' => 1]), 'id'));
        $this->assertNull(SubjectAttribute::castedValue((object) ['name' => 'x'], 'id'));
        $this->assertNull(SubjectAttribute::castedValue(new GenericUser(['x' => 1]), 'id'));
        $this->assertNull(SubjectAttribute::castedValue('a-plain-string', 'id'));
        $this->assertNull(SubjectAttribute::castedValue(null, 'id'));
    }

    /**
     * '' is a value a subject can hold, so it must survive as '' and not be
     * confused with the null above.
     */
    #[Test]
    public function value_distinguishes_empty_string_from_null(): void
    {
        $this->assertSame(
            '',
            SubjectAttribute::castedValue(ProbeSubject::withStringKey(['id' => '']), 'id')
        );
        $this->assertNull(SubjectAttribute::castedValue(new ProbeSubject(['other' => 1]), 'id'));
    }

    /**
     * value() is for single-valued facts. Handed a list it declines (null)
     * rather than inventing a joined or json-encoded id nobody configured.
     */
    #[Test]
    public function value_declines_a_list_valued_attribute(): void
    {
        $model = new ProbeSubject(['id' => 1, 'managed_orgs' => ['o1', 'o2']]);

        $this->assertNull(SubjectAttribute::castedValue($model, 'managed_orgs'));
        $this->assertSame(['o1', 'o2'], SubjectAttribute::strings($model, 'managed_orgs'));
    }

    // -----------------------------------------------------------------------
    // AuthzHooks::managedOrgs  (call site: AuthzHooks.php:38)
    // -----------------------------------------------------------------------

    /**
     * No managedOrgs closure is passed anywhere in this file — the default
     * branch is the subject under test, and a closure here would make every
     * managed_orgs case below pass without executing it.
     *
     * This is the same reasoning DefaultRoleSourceTest gives for userRoles.
     */
    #[Test]
    public function authz_hooks_reads_managed_orgs_from_an_eloquent_column(): void
    {
        $hooks = new AuthzHooks;
        $user = new ProbeSubject(['id' => 1, 'managed_orgs' => ['o1', 'o2']]);

        $this->assertSame(['o1', 'o2'], $hooks->managedOrgs($user));
    }

    /**
     * A managed_orgs column that is unreadable must yield no orgs, not the
     * model's JSON — the deny-everything answer, which is the safe direction.
     */
    #[Test]
    public function authz_hooks_denies_when_managed_orgs_is_unreadable(): void
    {
        $hooks = new AuthzHooks;

        $this->assertSame([], $hooks->managedOrgs(new ProbeSubject(['id' => 1])));
        $this->assertSame([], $hooks->managedOrgs((object) ['id' => 1]));
    }

    #[Test]
    public function authz_hooks_reads_managed_orgs_from_generic_user(): void
    {
        $hooks = new AuthzHooks;
        $user = new GenericUser(['id' => 1, 'managed_orgs' => ['o1']]);

        $this->assertSame(['o1'], $hooks->managedOrgs($user));
    }

    // -----------------------------------------------------------------------
    // OrgScopeGrantSource::resolveManagedOrgs  (call site: :146)
    // -----------------------------------------------------------------------

    /**
     * This call site is unreachable from AuthzCompiler, which always injects a
     * `fn ($user) => $hooks->managedOrgs($user)` closure (:339). It is covered
     * anyway because two tests construct this class directly, so the branch is
     * live under test — and because leaving one copy of this probe behind is
     * exactly the drift that produced the defect.
     *
     * Both copies now delegate to SubjectAttribute::strings, so this and the
     * AuthzHooks case above cannot disagree.
     */
    #[Test]
    public function org_scope_grant_source_reads_managed_orgs_from_an_eloquent_column(): void
    {
        // managedOrgs left null on purpose: that is what selects the default branch.
        $source = new OrgScopeGrantSource(abilities: ['read' => true]);
        $user = new ProbeSubject(['id' => 1, 'managed_orgs' => ['o1']]);
        $resource = new ProbeSubject(['id' => 'r1', 'department_id' => 'o1']);

        $this->assertTrue($source->check($user, 'read', $resource));
    }

    /**
     * The pre-fix behaviour for this exact subject: the guard was false, so the
     * org list came back empty and the grant was denied despite the column
     * plainly holding 'o1'.
     */
    #[Test]
    public function org_scope_grant_source_denies_when_the_column_is_absent(): void
    {
        $source = new OrgScopeGrantSource(abilities: ['read' => true]);
        $user = new ProbeSubject(['id' => 1]);
        $resource = new ProbeSubject(['id' => 'r1', 'department_id' => 'o1']);

        $this->assertFalse($source->check($user, 'read', $resource));
    }

    // -----------------------------------------------------------------------
    // FieldScopeGrantSource::resolveUserValue  (call site: :119)
    // -----------------------------------------------------------------------

    /**
     * The matrix-shaped assertion: the compiled scope must filter on '1', the
     * column value. Before the fix it filtered on the model's whole JSON.
     */
    #[Test]
    public function field_scope_compiles_the_eloquent_id_column(): void
    {
        $source = new FieldScopeGrantSource(abilities: ['read' => true], column: 'owner_id');
        $user = new ProbeSubject(['id' => 1]);

        $query = $this->eloquentQuery();
        ($source->compileScope($user, 'read'))($query);

        $this->assertStringContainsString(
            '"owner_id" = ?',
            $query->toSql(),
            'field scope must constrain on the owner_id column'
        );
        $this->assertSame(['1'], $query->getBindings());
    }

    /**
     * An unreadable id must compile to a value that matches no row. '' is safe
     * here precisely because `where(col, '')` stays an equality test; passing
     * the null straight through would have become `IS NULL`, which MATCHES
     * rows — a fail-open. That is why the callers keep a string return.
     */
    #[Test]
    public function field_scope_matches_nothing_when_the_id_is_unreadable(): void
    {
        $source = new FieldScopeGrantSource(abilities: ['read' => true], column: 'owner_id');
        $user = new ProbeSubject(['name' => 'no id here']);

        $query = $this->eloquentQuery();
        ($source->compileScope($user, 'read'))($query);

        $this->assertStringNotContainsString('is null', strtolower($query->toSql()));
        $this->assertSame([''], $query->getBindings());
    }

    // -----------------------------------------------------------------------
    // ArrayGrantSource  (call sites: :114 resourceKey, :127 userId)
    // -----------------------------------------------------------------------

    /**
     * The end-to-end shape of the defect: one matrix, id "1", two subject
     * classes. Pre-fix the Eloquent user was keyed '{"id":1,...}' and denied
     * while the stdClass user was keyed '1' and granted.
     */
    #[Test]
    public function array_matrix_grants_the_same_id_regardless_of_subject_class(): void
    {
        $key = ProbeSubject::class.':7';
        $source = new ArrayGrantSource([
            $key => ['read' => ['1' => true]],
        ]);
        $resource = new ProbeSubject(['id' => 7]);

        $eloquentUser = new ProbeSubject(['id' => 1]);
        $plainUser = (object) ['id' => 1];

        $this->assertTrue(
            $source->check($eloquentUser, 'read', $resource),
            'an Eloquent user must key the matrix by its id column'
        );
        $this->assertTrue(
            $source->check($plainUser, 'read', $resource),
            'the same id on a plain object must reach the same grant'
        );
    }

    /**
     * resourceKey (call site :114) — the resource side. Pre-fix this read
     * $resource->id behind a false guard, so the key became the model's JSON and
     * no configured row could ever match.
     */
    #[Test]
    public function array_matrix_keys_the_resource_by_its_eloquent_id(): void
    {
        $source = new ArrayGrantSource([
            ProbeSubject::class.':7' => ['read' => ['1' => true]],
        ]);

        $this->assertTrue($source->check(
            new ProbeSubject(['id' => 1]),
            'read',
            new ProbeSubject(['id' => 7])
        ));
    }

    /**
     * userId (call site :127) — the user side, denied when unreadable.
     */
    #[Test]
    public function array_matrix_denies_an_unreadable_user_id(): void
    {
        $source = new ArrayGrantSource([
            ProbeSubject::class.':7' => ['read' => ['1' => true]],
        ]);

        $this->assertFalse($source->check(
            new ProbeSubject(['name' => 'no id']),
            'read',
            new ProbeSubject(['id' => 7])
        ));
    }

    // -----------------------------------------------------------------------
    // The DB-backed call sites
    //
    // These read the subject id through a SQL `where subject_id = ...`, so they
    // need a real table. Pre-fix, the id reached that query as the model's whole
    // JSON, which matched no row — silently denying every Eloquent user.
    // -----------------------------------------------------------------------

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
    }

    /**
     * Seeds one user edge whose subject_id is '1'.
     */
    private function seedUserEdge(string $entityType, string $entityId, string $roleCode = 'assistant'): void
    {
        Stakeholder::query()->insert([
            'entity_type' => $entityType,
            'entity_id' => $entityId,
            'role_code' => $roleCode,
            'subject_type' => SubjectType::User->value,
            'subject_id' => '1',
            'created_at' => now(),
            'updated_at' => now(),
        ]);
    }

    /**
     * Call site: TableStakeholderResolver.php:97 — reached via
     * rolesOn(), which filters subject rows by the resolved user id.
     */
    #[Test]
    public function table_stakeholder_resolver_finds_roles_by_eloquent_user_id(): void
    {
        $this->seedUserEdge(ProbeSubject::class, 'r1');

        $resolver = new TableStakeholderResolver;
        $user = new ProbeSubject(['id' => 1]);
        $resource = ProbeSubject::withStringKey(['id' => 'r1']);

        $this->assertSame(['assistant'], $resolver->rolesOn($user, $resource));
    }

    #[Test]
    public function table_stakeholder_resolver_finds_nothing_for_an_unreadable_user_id(): void
    {
        $this->seedUserEdge(ProbeSubject::class, 'r1');

        $resolver = new TableStakeholderResolver;
        $user = new ProbeSubject(['name' => 'no id']);
        $resource = ProbeSubject::withStringKey(['id' => 'r1']);

        $this->assertSame([], $resolver->rolesOn($user, $resource));
    }

    /**
     * Call site: StakeholderGrantSource.php:241 — the compiled scope must bind
     * the id column, not the model's JSON.
     */
    #[Test]
    public function stakeholder_grant_source_scopes_on_the_eloquent_user_id(): void
    {
        $this->seedUserEdge(ProbeSubject::class, 'r1');

        $source = new StakeholderGrantSource(
            resolver: new TableStakeholderResolver,
            roleAbilities: ['assistant' => ['read' => true]],
        );

        $query = $this->eloquentQuery();
        $scope = $source->compileScope(new ProbeSubject(['id' => 1]), 'read');

        $this->assertNotNull($scope);
        $scope($query);
        $this->assertContains('1', $query->getBindings(), 'scope must bind the id column value');
        $this->assertNotContains(
            '{"id":1}',
            $query->getBindings(),
            'scope must never bind the model JSON that the old fallback produced'
        );
    }

    /**
     * Call site: DataRoleStakeholderResolver.php:122 — rolesOn() compares the
     * resolved id against the subject list held in a resource column.
     */
    #[Test]
    public function data_role_resolver_matches_roles_by_eloquent_user_id(): void
    {
        $resolver = new DataRoleStakeholderResolver([
            'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
        ]);

        $user = new ProbeSubject(['id' => 1]);
        $resource = new ProbeSubject(['id' => 'r1', 'assistant_ids' => ['1']]);

        $this->assertSame(['assistant'], $resolver->rolesOn($user, $resource));
    }

    /**
     * Call site: DataRoleGrantSource.php:218 — the compiled scope must bind the
     * id column value.
     */
    #[Test]
    public function data_role_grant_source_scopes_on_the_eloquent_user_id(): void
    {
        $source = new DataRoleGrantSource(
            resolver: new DataRoleStakeholderResolver([
                'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
            ]),
            roleAbilities: ['assistant' => ['read' => true]],
            modelClass: ProbeSubject::class,
        );

        $query = $this->eloquentQuery();
        $scope = $source->compileScope(new ProbeSubject(['id' => 1]), 'read');

        $this->assertNotNull($scope);
        $scope($query);
        $this->assertContains('1', $query->getBindings());
        $this->assertNotContains('{"id":1}', $query->getBindings());
    }

    /**
     * Call site: PropagationGrantSource.php:320 — reached through the
     * hasRuleOn-style check, which filters subject rows by the user id.
     *
     * Shaped like PropagationTest: a child entity carries parent_id, the role
     * edge lives on the parent, and to_entity differs from from_entity.
     */
    #[Test]
    public function propagation_grant_source_matches_rules_by_eloquent_user_id(): void
    {
        $this->seedUserEdge(ProbeSubject::class, 'proj_A', 'doc_admin');

        $source = $this->propagationSource();

        $this->assertTrue($source->check(
            new ProbeSubject(['id' => 1]),
            'read',
            $this->childEntity()
        ));
    }

    #[Test]
    public function propagation_grant_source_denies_an_unreadable_user_id(): void
    {
        $this->seedUserEdge(ProbeSubject::class, 'proj_A', 'doc_admin');

        $source = $this->propagationSource();

        $this->assertFalse($source->check(
            new ProbeSubject(['name' => 'no id']),
            'read',
            $this->childEntity()
        ));
    }

    private function propagationSource(): PropagationGrantSource
    {
        return new PropagationGrantSource(
            rules: [[
                'from_entity' => ProbeSubject::class,
                'from_role' => 'doc_admin',
                'to_entity' => ProbeChild::class,
                'parent_id_field' => 'parent_id',
                'ability' => 'read',
            ]],
            resolver: new TableStakeholderResolver,
        );
    }

    private function childEntity(): ProbeChild
    {
        return new ProbeChild(['id' => 'c1', 'parent_id' => 'proj_A']);
    }

    // -----------------------------------------------------------------------
    // The two managed_orgs paths, end to end through AuthzCompiler
    //
    // Both axes matter, and the write axis matters more: field visibility only
    // hides a column, whereas write_scope decides which department a row may be
    // filed under. Both route through AuthzHooks::managedOrgs, so both were
    // denying every Eloquent host before this fix.
    // -----------------------------------------------------------------------

    /**
     * Read axis — AuthzCompiler:339 (org_scope).
     */
    #[Test]
    public function authz_compiler_org_scope_grants_an_eloquent_user_its_managed_org(): void
    {
        $authz = (new AuthzCompiler(new AuthzHooks))->compile([
            ProbeSubject::class => [
                'abilities' => ['read'],
                'org_scope' => ['abilities' => ['read']],
            ],
        ]);

        $user = new ProbeSubject(['id' => 1, 'managed_orgs' => ['OrgEast']]);
        $inside = ProbeSubject::withStringKey(['id' => 'r1', 'department_id' => 'OrgEast']);
        $outside = ProbeSubject::withStringKey(['id' => 'r2', 'department_id' => 'OrgWest']);

        $this->assertTrue($authz->check($user, 'read', $inside));
        $this->assertFalse(
            $authz->check($user, 'read', $outside),
            'the org list must scope the grant, not blanket-allow it'
        );
    }

    /**
     * Write axis — AuthzCompiler:539 (write_scope). Same hook, stricter
     * consequence: this decides the department a created row may claim.
     */
    #[Test]
    public function authz_compiler_write_scope_grants_an_eloquent_user_its_managed_org(): void
    {
        $authz = (new AuthzCompiler(new AuthzHooks))->compile([
            ProbeSubject::class => [
                'abilities' => ['create'],
                'roles' => ['sales' => ['create']],
                'write_scope' => [
                    'create' => ['attribute' => 'department_id'],
                ],
            ],
        ]);

        // The role axis must not be what carries this decision, so the subject
        // is granted create via roles and scoped via managed_orgs.
        $user = new ProbeSubject([
            'id' => 1,
            'roles' => ['sales'],
            'managed_orgs' => ['OrgEast'],
        ]);

        $allowed = $authz->explain($user, 'create', ProbeSubject::class, ['department_id' => 'OrgEast']);
        $this->assertTrue($allowed->allowed);

        $denied = $authz->explain($user, 'create', ProbeSubject::class, ['department_id' => 'OrgWest']);
        $this->assertFalse(
            $denied->allowed,
            'write_scope must reject a department outside managed_orgs'
        );
    }

    /**
     * The denial direction, on the write axis, for a user whose managed_orgs
     * cannot be read. Pre-fix this was a wrong value; post-fix it is an empty
     * set, so nothing is authorized.
     */
    #[Test]
    public function authz_compiler_write_scope_denies_when_managed_orgs_is_unreadable(): void
    {
        $authz = (new AuthzCompiler(new AuthzHooks))->compile([
            ProbeSubject::class => [
                'abilities' => ['create'],
                'roles' => ['sales' => ['create']],
                'write_scope' => ['create' => ['attribute' => 'department_id']],
            ],
        ]);

        // Same user, minus the managed_orgs column.
        $user = new ProbeSubject(['id' => 1, 'roles' => ['sales']]);

        $decision = $authz->explain($user, 'create', ProbeSubject::class, ['department_id' => 'OrgEast']);

        $this->assertFalse($decision->allowed);
    }

    // -----------------------------------------------------------------------
    // Helpers
    // -----------------------------------------------------------------------

    private function eloquentQuery(): \Illuminate\Database\Eloquent\Builder
    {
        $model = new class extends \Illuminate\Database\Eloquent\Model
        {
            protected $table = 'probe_rows';

            public $timestamps = false;
        };

        return $model->newQuery();
    }
}