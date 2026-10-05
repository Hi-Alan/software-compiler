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
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Tests\Support\ProbeSubject;
use SoftwareCompiler\SraLaravel\Tests\TestCase;

/**
 * The contract for `SubjectAttribute::entityId()`, which returns `?string`.
 *
 * WHY THIS FILE EXISTS
 * -------------------
 * `entityId()` is the only reader in this package that hands back a NULLABLE
 * id, and nullability there is a loaded weapon:
 *
 *     where('entity_id', null)  =>  "entity_id is null"   // MATCHES rows
 *     where('entity_id', '')    =>  "entity_id = ?"       // matches nothing
 *
 * Until now that was a docblock. A docblock is a claim; this file makes it an
 * assertion. Every call site must collapse the null to '' before it reaches a
 * query, and the last two sections make "must collapse" checkable rather than
 * merely documented.
 *
 * THE TWO CONTRACT CLAIMS, AND WHY THEY ARE SEPARATE
 * -------------------------------------------------
 * 1. `entityId()` returns `?string`: "no id" (null) and "id is the empty
 *    string" ('') are DIFFERENT answers. Pinned by
 *    entityId_distinguishes_no_id_from_the_empty_string.
 * 2. Every CALL SITE collapses null to '' before a query. Pinned per call site
 *    by resolver_never_compiles_a_null_entity_id_to_is_null.
 *
 * Claim 2 is the dangerous one, because a reader that returns `?string` is a
 * loaded gun and every future call site is a new opportunity to fire it. That
 * is why the guard at the bottom of this file walks the AST rather than
 * trusting review.
 *
 * WHY THE MATRIX BELOW MIXES SHAPES AND COMPARISONS
 * -------------------------------------------------
 * A pure-logic assertion on `(string) $raw` cannot tell the correct reader
 * from a lazy one: both answer correctly for a subject whose id is already a
 * plain scalar. So every row that CAN reach SQL is also driven through a real
 * query against a table with a genuine NULL row in it — a legal value that the
 * filter COMPARES against, which is what proves the comparison rather than
 * merely the read.
 */
final class EntityIdContractTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();

        // A host-shaped table whose entity_id is NULLABLE, exactly as a host's
        // own entity_id may be. The package's own migration declares
        // `entity_id` NOT NULL, so on sra_stakeholders an `IS NULL` filter
        // would match zero rows and the fail-open would be unreachable — which
        // would make any assertion about it vacuously true. This table exists
        // so the fail-open is REACHABLE and therefore observable.
        Schema::create('host_entities', function (Blueprint $table) {
            $table->id();
            $table->string('entity_type');
            $table->string('entity_id')->nullable();
            $table->string('role_code');
            $table->string('subject_id');
        });
    }

    // -----------------------------------------------------------------------
    // The fixture premise. If this fails, nothing below proves anything.
    // -----------------------------------------------------------------------

    /**
     * The host table must actually be able to hold the row an `IS NULL`
     * filter collects, or every "never IS NULL" assertion below would pass
     * against a table where the fail-open is impossible — and would therefore
     * prove nothing.
     */
    #[Test]
    public function the_fixture_really_does_admit_a_null_entity_row(): void
    {
        DB::table('host_entities')->insert([
            ['entity_type' => ProbeSubject::class, 'entity_id' => null, 'role_code' => 'assistant', 'subject_id' => 'u_null'],
        ]);

        $this->assertSame(
            1,
            DB::table('host_entities')->whereNull('entity_id')->count(),
            'the fail-open must be reachable in this fixture, or the guards below are vacuous'
        );
    }

    // -----------------------------------------------------------------------
    // Claim 1: the full behaviour matrix, including what null means
    // -----------------------------------------------------------------------

    /**
     * `entityId()` over every subject shape the package can be handed.
     *
     * The Eloquent rows are the reason this reader exists at all, and they are
     * the rows a `(string)` cast or a `getKey()` call gets WRONG: a model with
     * a string primary key and the default keyType='int' hands back `int(0)`
     * from getKey() for every row, collapsing distinct resources onto one
     * authorization key. The raw-attribute rows below are the answer to that,
     * and a lazy implementation cannot reproduce them.
     *
     * The non-scalar and unreachable rows matter just as much: an `id` that is
     * an array, and a private property, must both be null ("cannot tell")
     * rather than a stringified something. "塞垃圾" here is a LEGAL value the
     * filter compares, not just unreadable content.
     *
     * @return array<string, array{0: mixed, 1: ?string}>
     */
    public static function entityShapes(): array
    {
        return [
            // Eloquent, read through the raw attribute.
            'Eloquent int key'              => [new ProbeSubject(['id' => 7]), '7'],
            'Eloquent numeric-string key'   => [new ProbeSubject(['id' => '7']), '7'],
            'Eloquent string key, int keyType' => [new ProbeSubject(['id' => 'u_zhang']), 'u_zhang'],
            'Eloquent string key, declared' => [ProbeSubject::withStringKey(['id' => 'u_li']), 'u_li'],
            'Eloquent zero int key'         => [new ProbeSubject(['id' => 0]), '0'],
            'Eloquent zero string key'      => [new ProbeSubject(['id' => '0']), '0'],
            'Eloquent empty-string key'     => [new ProbeSubject(['id' => '']), ''],
            'Eloquent false key'            => [new ProbeSubject(['id' => false]), ''],
            'Eloquent no id attribute'      => [new ProbeSubject(['name' => 'no id']), null],
            'Eloquent explicit null id'     => [new ProbeSubject(['id' => null]), null],
            'Eloquent unrelated key only'   => [new ProbeSubject(['uid' => 'u_1']), null],

            // Plain objects: an `id` property, then a getKey() fallback.
            'stdClass with id'              => [(object) ['id' => 'so-1'], 'so-1'],
            'stdClass zero-string id'       => [(object) ['id' => '0'], '0'],
            'stdClass empty-string id'      => [(object) ['id' => ''], ''],
            'stdClass Stringable id'        => [(object) ['id' => new \Illuminate\Support\Stringable('sy-1')], 'sy-1'],
            'stdClass without id'           => [(object) ['name' => 'x'], null],
            'stdClass explicit null id'     => [(object) ['id' => null], null],
            'stdClass array id'             => [(object) ['id' => ['a']], null],
            'GenericUser with id'           => [new GenericUser(['id' => 'gu-1']), 'gu-1'],
            'GenericUser without id'        => [new GenericUser(['name' => 'x']), null],

            // getKey() is the documented fallback for a non-model that names
            // its key that way; dropping it would silently change the answer.
            'object naming its key via getKey' => [
                new class
                {
                    public function getKey(): string
                    {
                        return 'gk-9';
                    }
                },
                'gk-9',
            ],

            // A declared PUBLIC property is readable; a PRIVATE one is not.
            // The second is the case a `property_exists` probe would have got
            // backwards, and the reason the reader asks through __get instead.
            'object with declared public id' => [
                new class
                {
                    public string $id = 'io-7';
                },
                'io-7',
            ],
            'object with private id' => [
                new class
                {
                    private string $id = 'p-1';
                },
                null,
            ],

            // Non-objects are not resources. `entityId()` must say so rather
            // than inventing an id, which is what `userId()` treats as its own
            // job for scalars — the two readers answer differently by design.
            'plain string'  => ['a-plain-string', null],
            'int'           => [123, null],
            'null'          => [null, null],
            'true'          => [true, null],
        ];
    }

    /**
     * The matrix, asserted on exact values — null and '' are told apart by
     * assertSame, so this test is also the executable form of claim 1.
     *
     * Rows a lazy implementation fails: the string-keyed Eloquent rows (a
     * cast or getKey() returns '0' for all of them, collapsing distinct
     * resources onto one authorization key), the private-property row (a cast
     * of an unreadable property is not an answer at all), and the array-id row
     * (`(string) ['a']` is an Array-to-string warning, not an id).
     */
    #[Test]
    #[DataProvider('entityShapes')]
    public function entityId_answers_exactly(mixed $entity, ?string $expected): void
    {
        $this->assertSame($expected, SubjectAttribute::entityId($entity));
    }

    // -----------------------------------------------------------------------
    // Claim 1, isolated: null and '' must be DIFFERENT answers
    // -----------------------------------------------------------------------

    /**
     * THE reason the return type is `?string` at all.
     *
     * "This resource has no id" (null) and "this resource's id is the empty
     * string" ('') are different facts, and a reader that collapsed them would
     * report a resource as unkeyed when it is in fact keyed — or the reverse.
     * If this test cannot tell them apart, the `?string` carries no
     * information and the signature itself is wrong.
     */
    #[Test]
    public function entityId_distinguishes_no_id_from_the_empty_string(): void
    {
        $noId = new ProbeSubject(['name' => 'no id']);
        $emptyId = new ProbeSubject(['id' => '']);

        $this->assertNull(SubjectAttribute::entityId($noId), 'a resource with no id is null');
        $this->assertSame('', SubjectAttribute::entityId($emptyId), 'a resource whose id is "" holds the empty string');

        $this->assertNotSame(
            SubjectAttribute::entityId($noId),
            SubjectAttribute::entityId($emptyId),
            'collapsing these two is what makes the nullable return meaningless'
        );

        // Same distinction on the non-model path, so it is the reader's
        // contract and not one branch's accident.
        $this->assertNull(SubjectAttribute::entityId((object) ['name' => 'x']));
        $this->assertSame('', SubjectAttribute::entityId((object) ['id' => '']));

        // ...and on the caller's side the distinction is deliberately SPENT:
        // both deny, and neither can reach a query as null. That is the whole
        // design — keep the fact here, spend it safely there.
        $this->assertSame('', SubjectAttribute::userId($noId));
        $this->assertSame('', SubjectAttribute::userId($emptyId));
    }

    /**
     * Two DISTINCT string-keyed resources must stay distinguishable, because
     * the id is what keys the authorization matrix. Under a `getKey()` cast
     * both are '0', so a grant scoped to one is reachable through the other —
     * a cross-resource grant, which is the opposite of a denial.
     */
    #[Test]
    public function entityId_keeps_two_string_keyed_resources_apart(): void
    {
        $zhang = new ProbeSubject(['id' => 'doc_zhang']);
        $li = new ProbeSubject(['id' => 'doc_li']);

        $this->assertNotSame(
            SubjectAttribute::entityId($zhang),
            SubjectAttribute::entityId($li),
            'two resources sharing an authorization key is a cross-resource grant'
        );

        // The hazard itself, pinned so the fix cannot be "simplified" back.
        $this->assertSame(
            0,
            $zhang->getKey(),
            'getKey() still casts the string key away; this is what the reader must NOT use'
        );
    }

    // -----------------------------------------------------------------------
    // Claim 2, part 1: what null WOULD do — proven on real SQL
    // -----------------------------------------------------------------------

    /**
     * @return array<string, array{0: mixed}>
     */
    public static function unreadableResources(): array
    {
        return [
            'Eloquent without id'     => [new ProbeSubject(['name' => 'no id'])],
            'Eloquent explicit null'  => [new ProbeSubject(['id' => null])],
            'stdClass without id'     => [(object) ['name' => 'no id']],
            'GenericUser without id'  => [new GenericUser(['name' => 'x'])],
            'object with private id'  => [new class
            {
                private string $id = 'p-1';
            }],
        ];
    }

    /**
     * THE consequence, on a real table, for every shape that yields null.
     *
     * This is the assertion that would go RED if a call site stopped
     * collapsing, and it is deliberately not a SQL-text assertion: seeding a
     * genuine NULL row and showing the filter COLLECTS it proves the leak is
     * real. Illegal content would only prove the value was read; null is a
     * perfectly legal column value, so this proves it was COMPARED.
     *
     * The mutation this pins: replace `?? ''` at a call site with the bare
     * `?string`, and this returns ['u_null'] instead of [] — an unkeyed
     * resource collecting a grant belonging to the unowned row.
     */
    #[Test]
    #[DataProvider('unreadableResources')]
    public function a_bare_null_entity_id_would_match_the_unowned_row(mixed $entity): void
    {
        DB::table('host_entities')->insert([
            ['entity_type' => ProbeSubject::class, 'entity_id' => null, 'role_code' => 'assistant', 'subject_id' => 'u_null'],
            ['entity_type' => ProbeSubject::class, 'entity_id' => 'doc_real', 'role_code' => 'assistant', 'subject_id' => 'u_real'],
        ]);

        // What a NON-collapsing call site would produce. Asserted as fact, not
        // as hypothetical: this is the state the guard below exists to prevent.
        $this->assertSame(
            ['u_null'],
            DB::table('host_entities')
                ->where('entity_id', SubjectAttribute::entityId($entity))
                ->pluck('subject_id')
                ->all(),
            'a bare ?string reaching the filter must be shown to actually match the NULL row, or the guard below proves nothing'
        );
    }

    // -----------------------------------------------------------------------
    // Claim 2, part 2: the real call site, through the real resolver
    // -----------------------------------------------------------------------

    /**
     * The call site itself: `TableStakeholderResolver::entityKey()`.
     *
     * Asserted through the resolver rather than through a hand-rebuilt
     * where(), so a future change to the resolver cannot leave this test
     * passing against a query the package no longer runs.
     *
     * Both directions are asserted. The negative one ("unreadable collects
     * nothing") is what a non-collapsing call site would break; the positive
     * one ("a readable id still finds its own row") is what stops this from
     * passing merely because the fixture never matches anything.
     */
    #[Test]
    #[DataProvider('unreadableResources')]
    public function resolver_never_compiles_a_null_entity_id_to_is_null(mixed $entity): void
    {
        DB::table('host_entities')->insert([
            ['entity_type' => ProbeSubject::class, 'entity_id' => null, 'role_code' => 'assistant', 'subject_id' => 'u_null'],
            ['entity_type' => ProbeSubject::class, 'entity_id' => 'doc_real', 'role_code' => 'assistant', 'subject_id' => 'u_real'],
        ]);

        $resolver = new TableStakeholderResolver(table: 'host_entities');

        $this->assertSame(
            [],
            $resolver->subjects($entity, 'assistant'),
            'an unkeyed resource must collect no rows, and above all not the unowned one'
        );

        $this->assertSame(
            ['u_real'],
            $resolver->subjects(new ProbeSubject(['id' => 'doc_real']), 'assistant'),
            'a readable id must still find its own row — without this the assertion above could pass on an inert fixture'
        );
    }

    /**
     * The same call site seen from the SQL the resolver actually emits.
     *
     * Complements the row-count assertion above: a row count of 0 is also what
     * "the query failed to compile" looks like, so the shape of the statement
     * is asserted too. `IS NULL` is the fingerprint of an uncollapsed null.
     */
    #[Test]
    public function the_resolver_query_text_carries_an_equality_never_is_null(): void
    {
        $resolver = new TableStakeholderResolver(table: 'host_entities');
        $query = DB::table('host_entities')->where('entity_id', $resolver->entityKey(new ProbeSubject(['name' => 'no id']))[1]);

        $this->assertStringNotContainsString('is null', strtolower($query->toSql()));
        $this->assertSame([''], $query->getBindings(), "an uncollapsed null would bind nothing and compile to IS NULL");
    }

    // -----------------------------------------------------------------------
    // Claim 2, made checkable: the call-site guard
    // -----------------------------------------------------------------------

    /**
     * Every `SubjectAttribute::entityId()` call site, and whether it collapses
     * the null before the value can move on.
     *
     * WHY A GUARD AND NOT A REVIEW RULE
     * --------------------------------
     * The collapse is invisible at the call site in half of them: one site
     * returns the `?string` straight out of a `?string` helper and collapses it
     * in the CALLER, so the shape of the call expression alone cannot tell a
     * safe site from an unsafe one. Reading the five sites and judging them by
     * eye is therefore not a rule that can be applied to a sixth.
     *
     * What IS mechanically decidable, and is what this pins: **which sites
     * collapse the null in the expression itself** (`?? ''`), and **which ones
     * hand the raw `?string` onward**. Both lists are enumerated with their
     * reasoning below, so:
     *
     *   - dropping a `?? ''`   => the site moves to the raw list, test goes red
     *   - adding a 6th site    => it lands in neither list, test goes red
     *
     * and in both cases the diff says which file, so the new site gets the same
     * scrutiny as the five that were reviewed by hand.
     *
     * @return array<string, array{0: string, 1: list<string>}> path => [path, shapes]
     */
    public static function expectedEntityIdCallSites(): array
    {
        $reviewed = [
            // Collapse in the expression. Null cannot leave the expression.
            'src/Support/SubjectAttribute.php' => ['coalesced'],
            'src/Stakeholders/TableStakeholderResolver.php' => ['coalesced'],
            'src/Parent/ControlledByParent.php' => ['coalesced'],

            // Hand the raw `?string` onward. Safe, but only because of what
            // the receiver does with it — which is why these are enumerated
            // rather than pattern-matched, and why a new raw site must be
            // added here with that receiver checked.
            //
            // OrgEdgeMatrixGrantSource::entityId() is a `?string` passthrough;
            // both of its callers (compileSubjects, hit) compare the result to
            // null and return early, and orgEdges() then takes a plain `string`.
            // ArrayGrantSource::resourceKey() assigns to $id and immediately
            // collapses it in a ternary, so the array key is never built from a
            // null.
            //
            // The value is a LIST, one entry per call site in the file. With a
            // single string a file holding two calls would record only the
            // first, and a second, unreviewed site would hide behind it — which
            // is the exact hazard this guard exists to catch.
            'src/GrantSources/OrgEdgeMatrixGrantSource.php' => ['raw-passthrough'],
            'src/GrantSources/ArrayGrantSource.php' => ['raw-assigned'],
        ];

        // Each dataset is [path, shapes]; the inventory map is what the guard
        // compares against, so it is derived from this same list rather than
        // written twice.
        return array_map(fn (string $path, array $shapes) => [$path, $shapes], array_keys($reviewed), $reviewed);
    }

    /**
     * Walks `src/` with PHP's own tokenizer and classifies each call site.
     *
     * token_get_all, not a regex: a regex over `entityId(` cannot tell a call
     * from a declaration, a string, or a comment, and a check that misfires on
     * those is worse than no check. The tokenizer also gives balanced-paren
     * matching for free, which is what makes "is the next token `??`" a
     * question about the AST rather than about the text.
     *
     * @return array<string, list<string>> path => one shape per call site
     */
    private function classifyEntityIdCallSites(): array
    {
        $root = dirname(__DIR__, 2);
        $src = $root.'/src';
        $sites = [];

        $files = new \RecursiveIteratorIterator(new \RecursiveDirectoryIterator($src));

        foreach ($files as $file) {
            if ($file->getExtension() !== 'php') {
                continue;
            }

            // realpath on both sides: the iterator hands back a resolved path,
            // so slicing the prefix off an unresolved one would leave every key
            // prefixed with '../..' and match nothing.
            $path = (string) $file->getRealPath();
            $tokens = array_values(array_filter(
                token_get_all((string) file_get_contents($path)),
                fn ($t) => ! is_array($t) || ! in_array($t[0], [T_WHITESPACE, T_COMMENT, T_DOC_COMMENT], true)
            ));

            foreach ($tokens as $i => $token) {
                // `SubjectAttribute::entityId(` / `self::entityId(` only — not
                // a declaration, not `$this->entityId(`, not a mention in a
                // docblock (those are single tokens, not T_STRING + '(').
                if (! is_array($token) || $token[0] !== T_STRING || $token[1] !== 'entityId') {
                    continue;
                }

                if (($tokens[$i - 1][0] ?? null) !== T_DOUBLE_COLON
                    || ! in_array($tokens[$i - 2][1] ?? null, ['SubjectAttribute', 'self'], true)) {
                    continue;
                }

                // Walk to the matching ')' so the next significant token is the
                // one that decides the shape.
                $depth = 0;
                for ($j = $i + 1; $j < count($tokens); $j++) {
                    $text = is_array($tokens[$j]) ? $tokens[$j][1] : $tokens[$j];

                    if ($text === '(') {
                        $depth++;
                    } elseif ($text === ')') {
                        if (--$depth === 0) {
                            break;
                        }
                    }
                }

                $next = $tokens[$j + 1] ?? null;
                $relative = substr($path, strlen(realpath($root)) + 1);

                // `??` right after the call is the collapse. Otherwise the raw
                // ?string leaves the expression, and whether it was parked in a
                // variable first is read from the token BEFORE the call —
                // `$id = entityId(...)` — which is what tells an assignment
                // apart from a bare `return entityId(...)`.
                $before = is_array($tokens[$i - 3] ?? null) ? $tokens[$i - 3][1] : ($tokens[$i - 3] ?? null);

                $sites[$relative][] = match (true) {
                    is_array($next) && $next[0] === T_COALESCE => 'coalesced',
                    $before === '=' => 'raw-assigned',
                    default => 'raw-passthrough',
                };
            }
        }

        ksort($sites);

        return array_map('array_values', $sites);
    }

    /**
     * The guard.
     *
     * Asserting the whole inventory rather than a count, because a count says
     * only that the number moved; naming every site says which one moved. A new
     * call site has to appear in one of the two lists above — with its
     * collapsing reviewed — before this goes green again.
     *
     * @param  string  $path  the file the reviewed call site lives in
     * @param  list<string>  $shapes  the shapes that file was reviewed as having,
     *                               one per call site it contains
     */
    #[Test]
    #[DataProvider('expectedEntityIdCallSites')]
    public function every_entity_id_call_site_is_reviewed_for_null_collapsing(string $path, array $shapes): void
    {
        $actual = $this->classifyEntityIdCallSites();

        // Named per site, not merely counted: this says a reviewer looked at
        // ControlledByParent and saw what happens to its null. A count could
        // stay at five while the contents were reshuffled.
        $this->assertArrayHasKey(
            $path,
            $actual,
            "the call site in {$path} is gone or no longer calls SubjectAttribute::entityId()"
        );
        $this->assertSame(
            $shapes,
            $actual[$path],
            "{$path} changed. If a site lost its `?? ''`, the null it returns can now reach a query as IS NULL;\n".
            "if a site was ADDED, it has not been reviewed at all — check where its null goes, then add it here.\n".
            'A raw site is safe only if its receiver collapses the null before any query.'
        );

        $this->assertSame(
            $this->reviewedCallSiteMap(),
            $actual,
            "every entityId() call site must appear in expectedEntityIdCallSites() with the shape reviewed for it.\n".
            "A site that changed shape lost its `?? ''`, and a site that is new has not been reviewed at all.\n".
            'A raw site is safe only if its receiver collapses the null before any query — check that before adding one.'
        );
    }

    /**
     * The reviewed inventory as a plain path => shapes map, rebuilt from the
     * data provider so the list is written down exactly once.
     *
     * @return array<string, list<string>>
     */
    private function reviewedCallSiteMap(): array
    {
        $map = [];

        foreach (self::expectedEntityIdCallSites() as [$path, $shapes]) {
            $map[$path] = $shapes;
        }

        ksort($map);

        return $map;
    }

    /**
     * The fail-open this whole file exists to prevent, stated once as SQL so
     * the two forms can never be confused again:
     *
     *   null => "is null" => MATCHES the unowned row   (fail OPEN)
     *   ''   => "= ?"     => matches nothing          (fail closed)
     */
    #[Test]
    public function null_and_empty_string_are_different_queries(): void
    {
        DB::table('host_entities')->insert([
            ['entity_type' => ProbeSubject::class, 'entity_id' => null, 'role_code' => 'assistant', 'subject_id' => 'u_null'],
        ]);

        $asNull = DB::table('host_entities')->where('entity_id', null);
        $asEmpty = DB::table('host_entities')->where('entity_id', '');

        $this->assertStringContainsString('is null', strtolower($asNull->toSql()));
        $this->assertSame([], $asNull->getBindings(), 'IS NULL takes no binding — the value never reaches the driver');

        $this->assertStringNotContainsString('is null', strtolower($asEmpty->toSql()));
        $this->assertSame([''], $asEmpty->getBindings());

        // And the consequence, once, on rows.
        $this->assertSame(['u_null'], $asNull->pluck('subject_id')->all(), 'null collects the unowned row');
        $this->assertSame([], $asEmpty->pluck('subject_id')->all(), "'' collects nothing");
    }
}