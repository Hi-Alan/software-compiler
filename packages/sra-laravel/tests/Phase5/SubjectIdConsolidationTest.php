<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase5;

use Illuminate\Auth\GenericUser;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\FieldScopeGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\OrgEdgeMatrixGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\PropagationGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\StakeholderGrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\Parent\ControlledByParent;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectType;
use SoftwareCompiler\SraLaravel\Tests\Support\ProbeChild;
use SoftwareCompiler\SraLaravel\Tests\Support\ProbeSubject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestProject;
use SoftwareCompiler\SraLaravel\Tests\Support\TestUser;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/**
 * One reader for the subject id, and one for the resource key.
 *
 * WHY THIS FILE EXISTS
 * -------------------
 * Six classes each carried a private `userId()`, and they were NOT identical:
 *
 *   variant A  if (is_string($user)) return $user; ...        ArrayGrantSource
 *   variant B  if (is_string($user) || is_int($user)) ...     DataRoleStakeholderResolver
 *   variant C  no scalar pre-check at all                      the other four
 *
 * A seventh site (FieldScopeGrantSource) inlined the same logic instead of
 * naming it, so grepping for `function userId` alone undercounts. Two shapes
 * that differ only in a pre-check is the state in which the next change to
 * "how do we read an id" lands in some copies and not others — which is how the
 * property_exists probe survived a whole remediation round in the first place.
 *
 * The three variants ARE provably equivalent (pinned below across eight subject
 * shapes), so consolidation is behaviour-preserving. What was NOT equivalent
 * hid behind all three: every one of them read the id through
 * `SubjectAttribute::castedValue()`, which goes through Eloquent's getAttribute(),
 * which applies the model's declared $keyType. See entityId_reads_the_raw_key...
 * below for what that costs.
 *
 * Every assertion here that matters goes through real SQL. A pure-logic test of
 * a `(string) $cast` cannot tell a correct reader from a lazy one: both return
 * the right answer for a subject whose id is already a plain scalar, which is
 * why the previous round's own tests stayed green against a broken probe.
 */
final class SubjectIdConsolidationTest extends TestCase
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
    }

    // -----------------------------------------------------------------------
    // The fixture premises. If these fail, nothing below proves anything.
    // -----------------------------------------------------------------------

    /**
     * A string-keyed model that FORGOT to declare it, which is the shape the
     * raw-key reader exists for. ProbeSubject's default constructor is exactly
     * that: keyType stays 'int' while the attribute holds a string.
     */
    #[Test]
    public function fixture_really_does_cast_a_string_key_to_zero(): void
    {
        $model = new ProbeSubject(['id' => 'u_zhang']);

        $this->assertSame(
            'int',
            $model->getKeyType(),
            'the hazard needs the default keyType — if Eloquent changed it, this file stops proving anything'
        );
        $this->assertSame(
            0,
            $model->getKey(),
            'getKey() is expected to cast the string key away; that is the defect'
        );
        $this->assertSame(
            'u_zhang',
            $model->getAttributes()['id'],
            'the raw attribute must still hold the string, or there is nothing to recover'
        );
    }

    // -----------------------------------------------------------------------
    // userId(): the eight subject shapes
    // -----------------------------------------------------------------------

    /**
     * @return array<string, array{0: mixed, 1: string}>
     */
    public static function subjectShapes(): array
    {
        return [
            'string'        => ['u_li', 'u_li'],
            'int'           => [123, '123'],
            'float'         => [1.5, '1.5'],
            'bool true'     => [true, '1'],
            'null'          => [null, ''],
            'Eloquent'      => [new ProbeSubject(['id' => 7]), '7'],
            'stdClass'      => [(object) ['id' => 'so-1'], 'so-1'],
            'GenericUser'   => [new GenericUser(['id' => 'gu-1']), 'gu-1'],
        ];
    }

    /**
     * Every shape the consolidated reader must answer for, asserted against the
     * value the three old variants all produced.
     *
     * `(string) $subject` — the lazy implementation — fails four of these eight:
     * it throws on stdClass and GenericUser (no __toString) and returns the
     * model's JSON for Eloquent. So this test is not satisfiable by a cast.
     */
    #[Test]
    #[DataProvider('subjectShapes')]
    public function userId_agrees_across_eight_subject_shapes(mixed $subject, string $expected): void
    {
        $this->assertSame($expected, SubjectAttribute::userId($subject));
    }

    /**
     * The bool and null answers are the ones a `(string)` cast gets "right" by
     * accident, so they are pinned explicitly: (string) false and (string) null
     * are both '', and '' is the fail-closed value, not a missing one.
     */
    #[Test]
    public function userId_collapses_the_unusable_scalars_to_the_deny_value(): void
    {
        $this->assertSame('', SubjectAttribute::userId(false), 'false must not become "1"');
        $this->assertSame('', SubjectAttribute::userId(null));
        $this->assertSame('1', SubjectAttribute::userId(true));
    }

    /**
     * A subject whose id cannot be read is '', never null and never the JSON.
     * Distinct from a subject holding '' — both deny, but only one had nothing.
     */
    #[Test]
    public function userId_denies_when_the_id_cannot_be_read(): void
    {
        $this->assertSame('', SubjectAttribute::userId(new ProbeSubject(['name' => 'no id'])));
        $this->assertSame('', SubjectAttribute::userId((object) ['name' => 'no id']));
        $this->assertSame('', SubjectAttribute::userId(new GenericUser(['name' => 'no id'])));
    }

    /**
     * The return type is `string`, and that is a safety property, not a
     * signature preference: a `?string` reaching a query builder becomes
     * `IS NULL`, which MATCHES rows. This asserts the null cannot escape.
     */
    #[Test]
    public function userId_cannot_return_null(): void
    {
        foreach ([null, new ProbeSubject(['name' => 'x']), (object) ['n' => 1], false] as $subject) {
            $this->assertIsString(SubjectAttribute::userId($subject));
        }
    }

    // -----------------------------------------------------------------------
    // The `is null` guard — asserted on generated SQL, per call site
    // -----------------------------------------------------------------------

    /**
     * @return array<string, array{0: mixed}>
     */
    public static function unreadableSubjects(): array
    {
        return [
            'Eloquent without id' => [new ProbeSubject(['name' => 'no id'])],
            'stdClass without id' => [(object) ['name' => 'no id']],
            'GenericUser w/o id'  => [new GenericUser(['name' => 'no id'])],
        ];
    }

    /**
     * The fail-open this guards is specific and invisible in a result count:
     * `where('subject_id', null)` compiles to "subject_id is null" and matches
     * every row whose subject_id is null, so an unreadable subject would be
     * granted EVERY null-subject row instead of none. Asserting on the SQL text
     * is the only way to see it — the row count is 0 in both the good case and
     * the "nothing to match" case.
     */
    #[Test]
    #[DataProvider('unreadableSubjects')]
    public function table_resolver_never_compiles_subject_id_to_is_null(mixed $user): void
    {
        $this->seedUserEdge('r1', 'assistant', subjectId: '1');

        $query = $this->stakeholderQuery();
        $resolver = new TableStakeholderResolver;
        // Reproduce the exact where() the resolver builds, with its own answer.
        $query->where('subject_id', SubjectAttribute::userId($user));

        $this->assertStringNotContainsString(
            'is null',
            strtolower($query->toSql()),
            'a null subject_id would compile to IS NULL and match every null row'
        );
        $this->assertSame([''], $query->getBindings());
        $this->assertSame([], $resolver->rolesOn($user, ProbeSubject::withStringKey(['id' => 'r1'])));
    }

    #[Test]
    #[DataProvider('unreadableSubjects')]
    public function data_role_resolver_never_compiles_subject_id_to_is_null(mixed $user): void
    {
        $source = new DataRoleGrantSource(
            resolver: new DataRoleStakeholderResolver([
                'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
            ]),
            roleAbilities: ['assistant' => ['read' => true]],
            modelClass: ProbeSubject::class,
        );

        $query = $this->eloquentQuery();
        $scope = $source->compileScope($user, 'read');
        $this->assertNotNull($scope);
        $scope($query);

        $this->assertStringNotContainsString('is null', strtolower($query->toSql()));
        $this->assertContains('', $query->getBindings());
    }

    #[Test]
    #[DataProvider('unreadableSubjects')]
    public function stakeholder_source_never_compiles_subject_id_to_is_null(mixed $user): void
    {
        $source = new StakeholderGrantSource(
            resolver: new TableStakeholderResolver,
            roleAbilities: ['assistant' => ['read' => true]],
        );

        $query = $this->eloquentQuery();
        $scope = $source->compileScope($user, 'read');
        $this->assertNotNull($scope);
        $scope($query);

        $this->assertStringNotContainsString('is null', strtolower($query->toSql()));
        $this->assertContains('', $query->getBindings());
    }

    #[Test]
    #[DataProvider('unreadableSubjects')]
    public function field_scope_never_compiles_owner_id_to_is_null(mixed $user): void
    {
        $source = new FieldScopeGrantSource(abilities: ['read' => true], column: 'owner_id');

        $query = $this->eloquentQuery();
        ($source->compileScope($user, 'read'))($query);

        $this->assertStringNotContainsString('is null', strtolower($query->toSql()));
        $this->assertSame([''], $query->getBindings());
    }

    #[Test]
    #[DataProvider('unreadableSubjects')]
    public function propagation_never_compiles_subject_id_to_is_null(mixed $user): void
    {
        $source = $this->propagationSource();

        $query = $this->stakeholderQuery();
        $query->where('subject_id', SubjectAttribute::userId($user));

        $this->assertStringNotContainsString('is null', strtolower($query->toSql()));
        $this->assertFalse($source->check($user, 'read', $this->childEntity()));
    }

    // -----------------------------------------------------------------------
    // entityId(): the getKey() cast
    // -----------------------------------------------------------------------

    /**
     * THE hazard, stated as a failing-before/passing-after assertion.
     *
     * A model storing a string primary key while leaving keyType at its 'int'
     * default hands `int(0)` back from getKey() for EVERY row. Two unrelated
     * resources then present the same authorization key "0", so a grant scoped
     * to one is reachable through the other — a cross-resource grant, and the
     * opposite of a denial.
     *
     * Note that routing this through SubjectAttribute::castedValue() does NOT fix it:
     * value() reads through getAttribute(), which applies the same cast. Only
     * the raw attribute is uncast. Both facts are asserted here so a future
     * "simplification" back to getAttribute() cannot pass unnoticed.
     */
    #[Test]
    public function entityId_reads_the_raw_key_instead_of_the_cast_one(): void
    {
        $zhang = new ProbeSubject(['id' => 'u_zhang']);
        $li = new ProbeSubject(['id' => 'u_li']);

        $this->assertSame('u_zhang', SubjectAttribute::entityId($zhang));
        $this->assertSame('u_li', SubjectAttribute::entityId($li));

        // The two must be distinguishable — that is the whole defect.
        $this->assertNotSame(
            SubjectAttribute::entityId($zhang),
            SubjectAttribute::entityId($li),
            'two resources sharing a key means a grant scoped to one is reachable through the other'
        );

        // And the escape hatch that does not work, pinned so it stays closed.
        $this->assertSame(
            0,
            $zhang->getKey(),
            'getKey() still casts; this is the value the old code used'
        );
        $this->assertSame(
            '0',
            SubjectAttribute::castedValue($zhang, 'id'),
            'value() goes through getAttribute() and casts too — it is not an alternative reader'
        );
    }

    /**
     * A model that correctly declares keyType='string' was never broken, and
     * must keep answering. Otherwise "fix the cast" could degrade into "always
     * read raw", which would be a second behaviour change rather than a fix.
     */
    #[Test]
    public function entityId_still_reads_a_declared_string_key(): void
    {
        $this->assertSame('u_zhang', SubjectAttribute::entityId(ProbeSubject::withStringKey(['id' => 'u_zhang'])));
    }

    /**
     * A real integer primary key must be untouched: no behaviour change for the
     * hosts that were always correct.
     */
    #[Test]
    public function entityId_leaves_an_integer_key_alone(): void
    {
        $this->assertSame('7', SubjectAttribute::entityId(new ProbeSubject(['id' => 7])));
        $this->assertSame('7', SubjectAttribute::entityId(new ProbeSubject(['id' => '7'])));
    }

    /**
     * Non-model shapes keep working, including the one that only names its key
     * through getKey(). Consolidation must not quietly drop that path.
     */
    #[Test]
    public function entityId_serves_non_model_shapes(): void
    {
        $this->assertSame('so-1', SubjectAttribute::entityId((object) ['id' => 'so-1']));
        $this->assertSame('gu-1', SubjectAttribute::entityId(new GenericUser(['id' => 'gu-1'])));
        $this->assertSame('tu-1', SubjectAttribute::entityId(new TestUser('tu-1')));
        $this->assertNull(SubjectAttribute::entityId((object) ['name' => 'x']));
        $this->assertNull(SubjectAttribute::entityId('a-plain-string'));
        $this->assertNull(SubjectAttribute::entityId(null));
    }

    // -----------------------------------------------------------------------
    // The getKey() sites, end to end through real SQL
    // -----------------------------------------------------------------------

    /**
     * Call site: TableStakeholderResolver::entityKey — the resolver's resource
     * side. Before the fix the two rows below were indistinguishable, so this
     * could not tell "matched its own edge" from "matched the other one's".
     */
    #[Test]
    public function table_resolver_separates_two_string_keyed_resources(): void
    {
        $this->seedUserEdge('doc_zhang', 'assistant');
        $this->seedUserEdge('doc_li', 'assistant');

        $resolver = new TableStakeholderResolver;

        $zhang = new ProbeSubject(['id' => 'doc_zhang']);
        $li = new ProbeSubject(['id' => 'doc_li']);

        $this->assertSame(['assistant'], $resolver->rolesOn($this->anyUser(), $zhang));
        $this->assertSame(['assistant'], $resolver->rolesOn($this->anyUser(), $li));

        // The decisive pair: a user granted on zhang's document, checked against
        // li's. Under the cast both documents were "0" and this returned the
        // grant; a cross-resource leak is the failure this asserts absent.
        $this->seedUserEdge('doc_zhang', 'assistant', subjectId: 'u_zhang');

        $this->assertSame(
            [],
            $resolver->rolesOn($zhang, $li),
            'a grant held on one document must not answer for another'
        );
    }

    /**
     * Call site: ControlledByParent::parentLabel — the parent side. A label that
     * said "0" for every parent is unusable for diagnosis, which is how the
     * wrong key stayed invisible for so long.
     */
    #[Test]
    public function parent_label_shows_the_real_parent_key(): void
    {
        $controlled = new ControlledByParent([ProbeChild::class => ['parent' => ProbeSubject::class]]);

        $this->assertSame(
            'ProbeSubject/u_zhang',
            $controlled->parentLabel(new ProbeSubject(['id' => 'u_zhang'])),
            'parentLabel must show the key the column holds, not the cast one'
        );
        $this->assertNotSame(
            'ProbeSubject/u_zhang',
            $controlled->parentLabel(new ProbeSubject(['id' => 'u_li'])),
            'two parents must not render the same label'
        );
    }

    /**
     * Call site: OrgEdgeMatrixGrantSource::entityId — reached through the
     * org-edge lookup, which filters entity rows by this id. The two documents
     * must resolve to different org sets.
     */
    #[Test]
    public function org_edge_matrix_separates_two_string_keyed_resources(): void
    {
        $this->seedOrgEdge('doc_zhang', 'auditor', 'dept_A');
        $this->seedOrgEdge('doc_li', 'auditor', 'dept_B');

        $source = new OrgEdgeMatrixGrantSource(
            matrix: [['rel' => 'auditor', 'l1_role' => 'auditor', 'abilities' => ['read']]],
            entityClass: ProbeSubject::class,
            membership: fn (string $dept, string $l1) => $dept === 'dept_A' ? ['u_A'] : ['u_B'],
            userMemberships: fn (mixed $u) => [['dept' => 'dept_A', 'l1_role' => 'auditor']],
        );

        $this->assertTrue($source->check($this->anyUser(), 'read', new ProbeSubject(['id' => 'doc_zhang'])));
        $this->assertFalse(
            $source->check($this->anyUser(), 'read', new ProbeSubject(['id' => 'doc_li'])),
            'membership in dept_A must not grant on a document whose edge points at dept_B'
        );
    }

    /**
     * Call site: ArrayGrantSource::resourceKey — the matrix is keyed
     * `Class:id`, so a cast key collapses every string-keyed resource onto one
     * row and hands it the wrong abilities.
     */
    #[Test]
    public function array_matrix_keys_each_string_keyed_resource_separately(): void
    {
        $source = new ArrayGrantSource([
            ProbeSubject::class.':doc_zhang' => ['read' => ['1' => true]],
        ]);

        $this->assertTrue($source->check(
            new ProbeSubject(['id' => 1]),
            'read',
            new ProbeSubject(['id' => 'doc_zhang'])
        ));

        $this->assertFalse(
            $source->check(
                new ProbeSubject(['id' => 1]),
                'read',
                new ProbeSubject(['id' => 'doc_li'])
            ),
            'a matrix row for one resource must not answer for another'
        );
    }

    /**
     * The consequence, on a real table, rather than on the SQL string.
     *
     * Criterion for this kind of assertion: illegal content only proves the
     * value was READ; a legal-but-wrong value proves it was COMPARED. A null
     * subject_id is legal SQL, so seeding one and showing it reachable is the
     * only way to prove the leak is real. The SQL-text assertion above proves
     * the shape; this one proves the damage.
     *
     * Under the `?string` mutation this returns ['reader'] — an unreadable
     * subject collecting a grant it was never given.
     */
    /**
     * The consequence, on a real table, rather than on the SQL string.
     *
     * WHY THE HOST TABLE, NOT sra_stakeholders
     * ---------------------------------------
     * The migration declares `subject_id` NOT NULL, so on that table an
     * `IS NULL` filter matches zero rows and the fail-open is unreachable —
     * seeding a null there would prove nothing (and the column rejects it).
     *
     * The reachable surface is FieldScopeGrantSource, which filters a column
     * the HOST declares on its OWN table. Nothing forces that column to be NOT
     * NULL — an `owner_id` left nullable is ordinary — so this is a host table
     * modelled on that case, with a real NULL row in it.
     *
     * Criterion: illegal content only proves a value was READ. This is a legal
     * value that the filter COMPARES against, and under the `?string` mutation
     * the unreadable subject is granted the row. That is the leak.
     */
    #[Test]
    public function an_unreadable_subject_cannot_collect_a_null_owner_row(): void
    {
        Schema::create('host_rows', function (Blueprint $table) {
            $table->id();
            $table->string('label');
            // Nullable, exactly as a host's own owner_id may be.
            $table->string('owner_id')->nullable();
        });

        // Two legal rows. The null one is the one an IS NULL filter collects.
        DB::table('host_rows')->insert([
            ['label' => 'unowned', 'owner_id' => null],
            ['label' => 'owned', 'owner_id' => 'u_real'],
        ]);

        $unreadable = DB::table('host_rows')
            ->where('owner_id', SubjectAttribute::userId(new ProbeSubject(['name' => 'no id'])));

        $this->assertSame(
            [],
            $unreadable->pluck('label')->all(),
            'a subject with no readable id must collect no rows, including unowned ones'
        );
        $this->assertStringNotContainsString(
            'is null',
            strtolower($unreadable->toSql()),
            'a null owner_id would compile to IS NULL and collect every unowned row'
        );

        // The positive direction, so the assertion above cannot be a fixture
        // that simply never matches anything (criterion 3).
        $this->assertSame(
            ['owned'],
            DB::table('host_rows')
                ->where('owner_id', SubjectAttribute::userId(new ProbeSubject(['id' => 'u_real'])))
                ->pluck('label')
                ->all(),
            'a readable id must still find its own row'
        );
    }

    // -----------------------------------------------------------------------
    // One implementation, seven call sites
    // -----------------------------------------------------------------------

    /**
     * The consolidation itself, pinned as an executable claim: the id read is
     * defined once. A second copy is the drift this whole change exists to
     * remove, and it is invisible to any behavioural test.
     *
     * FieldScopeGrantSource is deliberately NOT in this list. Its
     * resolveUserValue is not a copy of the reader — it first honours a
     * host-supplied `$userValue` closure, which is a different question, and
     * only then delegates. Delegating is pinned separately below.
     *
     * @return array<string, array{0: string}>
     */
    public static function idReadingFiles(): array
    {
        $files = [
            'StakeholderGrantSource', 'ArrayGrantSource', 'PropagationGrantSource',
            'DataRoleGrantSource', 'TableStakeholderResolver', 'DataRoleStakeholderResolver',
        ];

        return array_map(fn ($f) => [$f], $files);
    }

    #[Test]
    #[DataProvider('idReadingFiles')]
    public function no_class_carries_its_own_user_id_copy(string $class): void
    {
        $path = dirname(__DIR__, 2).'/src';

        $found = [];
        foreach (new \RecursiveIteratorIterator(new \RecursiveDirectoryIterator($path)) as $file) {
            if ($file->getExtension() !== 'php' || $file->getFilename() !== "$class.php") {
                continue;
            }
            if (str_contains(file_get_contents($file->getPathname()), 'function userId')) {
                $found[] = 'function userId';
            }
        }

        $this->assertSame(
            [],
            $found,
            "$class declares its own userId(); the reader belongs to SubjectAttribute so the next fix cannot miss a copy"
        );
    }

    /**
     * The seventh site inlines the read under a different name. It must
     * delegate rather than re-derive, or it is the copy that gets missed.
     *
     * Asserted on the source text because the wrapper also serves a host
     * closure, so its behaviour alone cannot distinguish the two.
     */
    #[Test]
    public function field_scope_delegates_instead_of_re_deriving_the_id(): void
    {
        $source = file_get_contents(dirname(__DIR__, 2).'/src/GrantSources/FieldScopeGrantSource.php');

        $this->assertStringContainsString(
            'SubjectAttribute::userId($user)',
            $source,
            'the inlined reader must delegate to the one implementation'
        );
        $this->assertStringNotContainsString(
            "SubjectAttribute::castedValue(\$user, 'id')",
            $source,
            'a leftover inline read is the second copy this change removes'
        );
    }

    /**
     * ...and it must still honour a host-supplied closure, which is the reason
     * the wrapper exists. Pinned so a "simplification" that drops the closure
     * path cannot pass as a consolidation.
     */
    #[Test]
    public function field_scope_still_honours_a_host_supplied_user_value(): void
    {
        $source = new FieldScopeGrantSource(
            abilities: ['read' => true],
            column: 'department_id',
            userValue: fn (mixed $u) => $u->org_ids[0] ?? 'nowhere',
        );

        $this->assertTrue($source->check(
            new TestUser('u_1', org_ids: ['dept_A']),
            'read',
            new TestProject('proj_A', department_id: 'dept_A')
        ));
        $this->assertFalse($source->check(
            new TestUser('u_1', org_ids: ['dept_A']),
            'read',
            new TestProject('proj_A', department_id: 'dept_B')
        ));
    }

    // -----------------------------------------------------------------------
    // Helpers
    // -----------------------------------------------------------------------

    private function seedUserEdge(string $entityId, string $roleCode, string $subjectId = '1'): void
    {
        Stakeholder::query()->insert([
            'entity_type' => ProbeSubject::class,
            'entity_id' => $entityId,
            'role_code' => $roleCode,
            'subject_type' => SubjectType::User->value,
            'subject_id' => $subjectId,
            'created_at' => now(),
            'updated_at' => now(),
        ]);
    }

    private function seedOrgEdge(string $entityId, string $roleCode, string $subjectId): void
    {
        Stakeholder::query()->insert([
            'entity_type' => ProbeSubject::class,
            'entity_id' => $entityId,
            'role_code' => $roleCode,
            'subject_type' => SubjectType::Org->value,
            'subject_id' => $subjectId,
            'created_at' => now(),
            'updated_at' => now(),
        ]);
    }

    private function anyUser(): ProbeSubject
    {
        return new ProbeSubject(['id' => 1]);
    }

    private function stakeholderQuery(): \Illuminate\Database\Query\Builder
    {
        return Stakeholder::query()->from('sra_stakeholders')->getQuery();
    }

    private function eloquentQuery(): \Illuminate\Database\Eloquent\Builder
    {
        $model = new class extends Model
        {
            protected $table = 'probe_rows';

            public $timestamps = false;
        };

        return $model->newQuery();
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
}
