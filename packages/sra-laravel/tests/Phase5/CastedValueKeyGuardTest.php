<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests\Phase5;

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
 * Why `castedValue()` and `entityId()` are two methods, made checkable.
 *
 * THE NAMING PROBLEM THIS FILE EXISTS TO CLOSE
 * --------------------------------------------
 * Both readers once took `(mixed $subject, string $attribute)` and both returned
 * `?string`, and they disagreed on the single most important attribute there is:
 *
 *   castedValue($model, 'id')  =>  '0'          // through getAttribute()'s cast
 *   entityId($model)           =>  'u_zhang'    // the raw column
 *
 * Identical signatures, opposite answers, nothing in the name to say which one
 * you were holding. So a later author reading a primary key reached for the
 * generic-looking `value()` and got `'0'` — silently, because `'0'` is a
 * perfectly plausible id.
 *
 * THAT ALREADY HAPPENED, so this is not a hypothetical
 * ---------------------------------------------------
 * `ArrayGrantSource::resourceKey()` did exactly this and was fixed only because
 * a reviewer went looking. Its docblock, meanwhile, had been in the file the
 * whole time explaining the cast. **A docblock that was read and ignored does
 * not become load-bearing by being made longer** — which is why the fix here is
 * a NAME (`castedValue`, so the cast is visible at the call site) plus a GUARD
 * (so the next one is caught), and not more prose.
 *
 * WHY THE FIRST HALF OF THIS FILE IS A PREMISE, NOT A TEST
 * -------------------------------------------------------
 * A guard that protects a hazard nobody can reach is theatre. So the hazard is
 * first demonstrated on real SQL with a LEGAL but wrong value: `'0'` is a valid
 * `entity_id`, and the filter COMPARES it, and the comparison collects a row
 * belonging to a different resource. Junk would only prove the value was read;
 * `'0'` proves it was compared and that the answer changes.
 *
 * @see EntityIdContractTest for the same discipline applied to entityId()'s null
 */
final class CastedValueKeyGuardTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();

        // Nullable entity_id, as a host's own column may be. On the package's
        // migration entity_id is NOT NULL, so an `IS NULL` fixture would make
        // assertions about collisions vacuously true.
        Schema::create('host_entities', function (Blueprint $table) {
            $table->id();
            $table->string('entity_type');
            $table->string('entity_id')->nullable();
            $table->string('role_code');
            $table->string('subject_id');
        });
    }

    // -----------------------------------------------------------------------
    // Premise 1: the two readers really disagree, and it is not a rounding error
    // -----------------------------------------------------------------------

    /**
     * The fixture premise. If this stops holding, the guard below is protecting a
     * hazard that no longer exists and should be revisited rather than trusted.
     */
    #[Test]
    public function the_fixture_really_does_make_the_two_readers_disagree(): void
    {
        $zhang = new ProbeSubject(['id' => 'u_zhang']);

        $this->assertSame(
            'u_zhang',
            $zhang->getAttributes()['id'],
            'the column must hold the string, or there is no cast to disagree about'
        );
        $this->assertSame(
            'int',
            $zhang->getKeyType(),
            'the hazard needs the default keyType — if Eloquent changed it, this file stops proving anything'
        );

        $this->assertSame('0', SubjectAttribute::castedValue($zhang, 'id'), 'the casted reader must be the wrong one here');
        $this->assertSame('u_zhang', SubjectAttribute::entityId($zhang), 'the raw reader must be the right one here');

        // And they are not merely different strings: one of them collapses every
        // string-keyed resource onto the same authorization key, which is the
        // cross-resource grant this file is about.
        $li = new ProbeSubject(['id' => 'u_li']);

        $this->assertSame(
            SubjectAttribute::castedValue($zhang, 'id'),
            SubjectAttribute::castedValue($li, 'id'),
            'the casted reader is expected to collapse two distinct resources onto one key'
        );
        $this->assertNotSame(
            SubjectAttribute::entityId($zhang),
            SubjectAttribute::entityId($li),
            'the raw reader must keep them apart — this is what the guard protects'
        );
    }

    // -----------------------------------------------------------------------
    // Premise 2: the collapse reaches SQL — a legal value that is COMPARED
    // -----------------------------------------------------------------------

    /**
     * The consequence, on a real table, with a legal value.
     *
     * A row owned by a different resource carries `entity_id = '0'` — the value
     * the casted reader hands back. So a resource id read the casted way is not
     * merely wrong in isolation: it MATCHES, and collects a grant that belongs
     * to somebody else. Junk would only have proved the read; `'0'` is a
     * well-formed key that the filter compares, which is what makes the leak
     * real rather than theoretical.
     *
     * The positive direction is asserted too, so this cannot pass on an inert
     * fixture where nothing matches either way.
     */
    #[Test]
    public function a_cast_read_id_collects_another_resources_row(): void
    {
        DB::table('host_entities')->insert([
            ['entity_type' => ProbeSubject::class, 'entity_id' => '0', 'role_code' => 'assistant', 'subject_id' => 'u_other'],
            ['entity_type' => ProbeSubject::class, 'entity_id' => 'u_zhang', 'role_code' => 'assistant', 'subject_id' => 'u_real'],
        ]);

        $zhang = new ProbeSubject(['id' => 'u_zhang']);

        // What reading the key the casted way would collect: someone else's row.
        $this->assertSame(
            ['u_other'],
            DB::table('host_entities')
                ->where('entity_id', SubjectAttribute::castedValue($zhang, 'id'))
                ->pluck('subject_id')
                ->all(),
            'the cast must be shown to actually match another row, or the guard below protects nothing'
        );

        // The correct reader finds only its own — without this, the assertion
        // above could be passing merely because the fixture matches nothing.
        $this->assertSame(
            ['u_real'],
            DB::table('host_entities')
                ->where('entity_id', SubjectAttribute::entityId($zhang))
                ->pluck('subject_id')
                ->all(),
            'the raw reader must find its own row and only its own'
        );
    }

    /**
     * The same collision through the real resolver, so the premise cannot go
     * stale against a query the package no longer runs.
     */
    #[Test]
    public function the_resolver_separates_what_a_cast_read_would_merge(): void
    {
        DB::table('host_entities')->insert([
            ['entity_type' => ProbeSubject::class, 'entity_id' => '0', 'role_code' => 'assistant', 'subject_id' => 'u_other'],
            ['entity_type' => ProbeSubject::class, 'entity_id' => 'u_zhang', 'role_code' => 'assistant', 'subject_id' => 'u_real'],
            ['entity_type' => ProbeSubject::class, 'entity_id' => 'u_li', 'role_code' => 'assistant', 'subject_id' => 'u_third'],
        ]);

        $resolver = new TableStakeholderResolver(table: 'host_entities');

        // The package's own reader: each resource sees only its own subjects.
        $this->assertSame(['u_real'], $resolver->subjects(new ProbeSubject(['id' => 'u_zhang']), 'assistant'));
        $this->assertSame(['u_third'], $resolver->subjects(new ProbeSubject(['id' => 'u_li']), 'assistant'));

        // The casted read, spelled out against the same table, would have handed
        // ONE resource the OTHER's subject. This is the grant that must not
        // exist, stated as a fact so it cannot be argued away.
        $this->assertSame(
            ['u_other'],
            DB::table('host_entities')
                ->where('entity_type', ProbeSubject::class)
                ->where('entity_id', SubjectAttribute::castedValue(new ProbeSubject(['id' => 'u_zhang']), 'id'))
                ->where('role_code', 'assistant')
                ->pluck('subject_id')
                ->all()
        );
    }

    // -----------------------------------------------------------------------
    // The guard: every castedValue() call site in src/, enumerated
    // -----------------------------------------------------------------------

    /**
     * Every `SubjectAttribute::castedValue()` / `self::castedValue()` call site
     * in src/, with the attribute it was handed.
     *
     * WHY AN INVENTORY AND NOT A RULE LIKE "never pass a key"
     * ------------------------------------------------------
     * Because that rule is not decidable from the call expression: the argument
     * is a string, and whether it names the primary key depends on the MODEL at
     * runtime, not on the text. A reviewer has to look. So what is pinned here
     * is the thing that IS decidable — which sites exist, and what each one
     * passes — and each is listed below with the reasoning that cleared it.
     * A new site therefore cannot be added unnoticed, exactly as with
     * EntityIdContractTest's inventory of entityId() sites.
     *
     * @return array<string, list<string>> path => one entry per call site
     */
    public static function reviewedCastedValueCallSites(): array
    {
        return [
            // The non-Model fallback inside entityId(). It DOES pass 'id', and
            // that is safe for a reason not visible at the call site: the
            // `instanceof Model` branch above it has already returned, so
            // neither $casts nor $keyType applies to what is left.
            // Pinned from both sides by the two tests below — the readers are
            // asserted EQUAL wherever castedValue() can answer off-model (so the
            // site cannot drift onto a path where they differ), and the Model
            // disagreement is asserted separately (so "no cast off-model"
            // cannot become "no cast anywhere").
            'src/Support/SubjectAttribute.php' => ["'id'"],
        ];
    }

    /**
     * The guard.
     *
     * Asserting the whole inventory rather than a count, because a count says
     * only that the number moved; naming every site says which one moved.
     *
     * The mutation this pins: route a primary key through the casted reader at
     * any new site — `SubjectAttribute::castedValue($resource, 'id')` — and it
     * lands in neither the inventory nor nowhere, so this goes red and names the
     * file. Reverting the rename to `value()` goes red for the same reason.
     */
    #[Test]
    public function every_cast_read_call_site_is_enumerated_for_review(): void
    {
        $this->assertSame(
            self::reviewedCastedValueCallSites(),
            $this->classifyCastedValueCallSites(),
            "a castedValue() call site was added, removed, or changed what it reads.\n".
            "A new site has not been reviewed: if it reads a primary key it returns the CAST\n".
            "(keyType defaults to 'int', so a string key becomes '0') and every string-keyed\n".
            "resource collapses onto one authorization key — entityId() is the correct reader.\n".
            'If the site is safe, say why in reviewedCastedValueCallSites().'
        );
    }

    /**
     * The allowance above is only safe because the two readers agree on every
     * non-model shape. Asserted over the shapes entityId()'s fallback actually
     * serves, so the allowance cannot outlive its justification.
     *
     * SCOPE, and why the getKey()-only shape is NOT here: entityId() is not a
     * rename of castedValue(), it is castedValue() PLUS a getKey() fallback for
     * objects that name their key that way. For such an object the two answers
     * differ BY DESIGN — castedValue() has no `id` to read and correctly says
     * "cannot tell" (null) where entityId() goes on to find 'gk-9'. Folding that
     * row in here would demand they be equal and so assert a lie about the
     * reader; it is pinned on its own terms in the test just below.
     *
     * If Eloquent ever made castedValue() disagree here, these go red — which is
     * the intended outcome: the reviewed site must be re-examined, not trusted.
     *
     * @return array<string, array{0: mixed}>
     */
    public static function nonModelResources(): array
    {
        return [
            'stdClass with id'          => [(object) ['id' => 'so-1']],
            'stdClass int id'           => [(object) ['id' => 7]],
            'stdClass empty id'         => [(object) ['id' => '']],
            'stdClass without id'       => [(object) ['name' => 'x']],
            'stdClass array id'         => [(object) ['id' => ['a']]],
            'GenericUser with id'       => [new \Illuminate\Auth\GenericUser(['id' => 'gu-1'])],
            'GenericUser without id'    => [new \Illuminate\Auth\GenericUser(['name' => 'x'])],
            'object declaring public id' => [new class
            {
                public string $id = 'io-7';
            }],
            'object with private id'    => [new class
            {
                private string $id = 'p-1';
            }],
        ];
    }

    /**
     * `castedValue()` and the raw attribute must be interchangeable off-model.
     *
     * This is the load-bearing half of the reviewed allowance: entityId() may
     * delegate to the casted reader for non-model resources ONLY because the two
     * cannot disagree there. A Model row is deliberately absent from this
     * provider — for a Model they disagree, which is the entire reason the
     * delegation is confined to the branch below the `instanceof Model` return.
     */
    #[Test]
    #[DataProvider('nonModelResources')]
    public function delegation_agrees_on_every_non_model_shape(mixed $entity): void
    {
        if (! is_object($entity)) {
            $this->fail('the fallback only ever runs for objects; a non-object here would not exercise it');
        }

        $this->assertNotInstanceOf(
            Model::class,
            $entity,
            'a Model in this provider invalidates the allowance — they disagree there on purpose'
        );

        $this->assertSame(
            SubjectAttribute::castedValue($entity, 'id'),
            SubjectAttribute::entityId($entity),
            'off-model the two readers must agree, or the one reviewed castedValue() site is not safe'
        );
    }

    /**
     * The one shape where entityId() is deliberately MORE than castedValue().
     *
     * Pinned so the equality above is not mistaken for the whole contract: the
     * getKey() fallback is real, separate behaviour, reached only after
     * castedValue() has answered "cannot tell". Dropping it would make the two
     * readers equal again — and this row goes red rather than passing quietly,
     * which is why it lives outside the provider above.
     */
    #[Test]
    public function entity_id_extends_the_cast_reader_with_a_getkey_fallback(): void
    {
        $viaGetKey = new class
        {
            public function getKey(): string
            {
                return 'gk-9';
            }
        };

        $this->assertNull(
            SubjectAttribute::castedValue($viaGetKey, 'id'),
            'there is no `id` attribute here, so the cast reader must say "cannot tell" rather than guess'
        );
        $this->assertSame('gk-9', SubjectAttribute::entityId($viaGetKey));
    }

    // -----------------------------------------------------------------------
    // The walker
    // -----------------------------------------------------------------------

    /**
     * Walks `src/` with PHP's own tokenizer and records each castedValue() call
     * with the attribute argument it was given.
     *
     * token_get_all, not a regex: a regex over `castedValue(` cannot tell a call
     * from a declaration, a string, or a comment, and a check that misfires on
     * those is worse than no check. Comments are dropped, so prose mentioning
     * the method (this file's own subject) cannot register as a call site.
     *
     * @return array<string, list<string>>
     */
    private function classifyCastedValueCallSites(): array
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
            // so slicing an unresolved prefix off would leave every key
            // prefixed with '../..' and match nothing.
            $path = (string) $file->getRealPath();
            $tokens = array_values(array_filter(
                token_get_all((string) file_get_contents($path)),
                fn ($t) => ! is_array($t) || ! in_array($t[0], [T_WHITESPACE, T_COMMENT, T_DOC_COMMENT], true)
            ));

            foreach ($tokens as $i => $token) {
                // `SubjectAttribute::castedValue(` / `self::castedValue(` only —
                // not a declaration, not `$this->castedValue(`, not prose.
                if (! is_array($token) || $token[0] !== T_STRING || $token[1] !== 'castedValue') {
                    continue;
                }

                if (($tokens[$i - 1][0] ?? null) !== T_DOUBLE_COLON
                    || ! in_array($tokens[$i - 2][1] ?? null, ['SubjectAttribute', 'self'], true)) {
                    continue;
                }

                // Collect the arguments up to the matching ')', splitting on
                // top-level commas so a nested call cannot be mistaken for one.
                $args = [];
                $current = [];
                $depth = 0;

                for ($j = $i + 1; $j < count($tokens); $j++) {
                    $text = is_array($tokens[$j]) ? $tokens[$j][1] : $tokens[$j];

                    if ($text === '(') {
                        $depth++;
                    } elseif ($text === ')') {
                        if (--$depth === 0) {
                            $args[] = $current;
                            break;
                        }
                    } elseif ($text === ',' && $depth === 1) {
                        $args[] = $current;
                        $current = [];

                        continue;
                    }

                    $current[] = $text;
                }

                $attribute = trim(implode('', $args[1] ?? []));

                $relative = substr($path, strlen(realpath($root)) + 1);
                $sites[$relative][] = $attribute === ''
                    ? '<none>'
                    : $attribute;
            }
        }

        ksort($sites);

        return $sites;
    }
}
