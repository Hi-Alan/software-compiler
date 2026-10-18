<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use Illuminate\Support\Facades\DB;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\CompilerUnavailableException;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\DialectNotSupportedException;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\UncoveredShapeException;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;

/**
 * The run pipeline: validate the shape → fill the predicate holes → bind the
 * window parameters → execute → zero-fill → project the requested fields.
 *
 * The pipeline serves two entry points that differ only in where the statement
 * was born:
 *
 *   - run()        a query id in the committed manifest (the build path, and
 *                  what the dashboard's precompiled queries keep using);
 *   - runSession() a session spec the compiler program lowered at request time
 *                  (D-36 #1, the reopened "spec → SQL" path).
 *
 * From the hole list onwards they are the SAME code. That is the point: a
 * session statement is guarded, bound, executed and shaped exactly like a
 * committed one, so the two cannot diverge in what they allow.
 *
 * Every step's authority is a committed artifact or the compiler's own answer;
 * no SQL is assembled here — the statements are the compiler's, byte for byte,
 * with only the `:scc_auth_<n>` tokens replaced (D-36 #3).
 */
final class QueryRunner
{
    public function __construct(
        private readonly Artifacts $artifacts,
        private readonly array $config,
        private readonly ?SessionCompiler $compiler = null,
    ) {}

    /**
     * Everything short of execution: the statement the engine will run and the
     * named bindings it references. Shared by the run endpoint and the golden
     * emitter (bin/golden-emit.php), so the golden executes exactly what the
     * runtime would execute.
     *
     * @return array{sql: string, bindings: array<string, mixed>}
     */
    public function prepare(string $queryId, mixed $user, SlotMode $mode): array
    {
        $dialect = $this->dialect();

        $query = $this->artifacts->query($queryId);
        if ($query === null) {
            throw new UncoveredShapeException("Query [{$queryId}] is not in the analytics manifest.");
        }

        $sql = $this->artifacts->sqlFor($queryId, $dialect);
        if ($sql === null) {
            throw new UncoveredShapeException("Query [{$queryId}] has no SQL for dialect [{$dialect}].");
        }

        $filler = $this->filler();
        [$filled, $slotBindings] = $filler->fill($sql, $queryId, $user, $mode);

        return ['sql' => $filled, 'bindings' => $this->bindingsFor($queryId, $query, $filled, $slotBindings)];
    }

    /**
     * @return array{query: string, dialect: string, rows: list<array<string, mixed>>, zero_filled: list<string>}
     */
    public function run(string $queryId, mixed $user, array $fields = [], SlotMode $mode = SlotMode::Sra): array
    {
        $this->dialect();

        $query = $this->artifacts->query($queryId);
        if ($query === null) {
            throw new UncoveredShapeException("Query [{$queryId}] is not in the analytics manifest.");
        }

        (new FieldValidator())->validate($fields, $query, $this->artifacts->catalog);

        $prepared = $this->prepare($queryId, $user, $mode);

        return $this->answer($queryId, $query, $prepared['sql'], $prepared['bindings'], $fields);
    }

    /**
     * The session path: a spec submitted with the request, compiled by the
     * released compiler program, then run through the identical pipeline.
     *
     * `$subject` is the ROLE the compile is authorized for — a string, because
     * that is what the compiler's authorization pass takes. `$user` is the
     * opaque subject the host's authorizer resolves for row visibility. They
     * are two different questions ("which columns may this role read" vs
     * "which rows may this caller see") and are deliberately not conflated: a
     * host that resolved a user without a role passes the empty string, which
     * the compiler reads as "no role grants", i.e. the stricter world.
     *
     * @param array<string, mixed> $spec the session document (analysis.yaml shape)
     * @return array{query: string, dialect: string, rows: list<array<string, mixed>>, zero_filled: list<string>}
     */
    public function runSession(array $spec, string $subject, mixed $user, array $fields = [], SlotMode $mode = SlotMode::Sra): array
    {
        $dialect = $this->dialect();

        if ($this->compiler === null) {
            throw new CompilerUnavailableException(
                '(unset)',
                'the QueryRunner was built without a SessionCompiler; the session path needs one',
            );
        }

        $compiled = $this->compiler->compile($spec, $subject, $dialect);

        $query = $compiled['query'];
        $queryId = is_string($query['id'] ?? null) ? $query['id'] : '';

        (new FieldValidator())->validate($fields, $query, $this->artifacts->catalog);

        // The holes come from the compiler's answer, not from the committed
        // slots artifact: this statement was not part of the build. Its
        // entity → table map travels with them for the same reason — the probe
        // query the row-visibility predicate is extracted from needs a physical
        // table, and the build's projection only knows the entities it scanned.
        // Everything after this line is the precompiled path's own code.
        $filler = $this->filler();
        [$filled, $slotBindings] = $filler->fillWithSlots(
            $compiled['sql'],
            $queryId,
            $compiled['slots'],
            $user,
            $mode,
            $compiled['tables'],
        );

        $bindings = $this->bindingsFor($queryId, $query, $filled, $slotBindings);

        return $this->answer($queryId, $query, $filled, $bindings, $fields);
    }

    /**
     * The catalog endpoint's payload: the committed intersection, verbatim.
     * The compiler computed it (only readable fields, no table or column
     * names); the host serializes it and re-derives nothing.
     *
     * @return array<string, mixed>
     */
    public function catalog(): array
    {
        return $this->artifacts->catalog;
    }

    /**
     * Resolves the statement's named tokens to concrete bindings.
     *
     * Window parameters resolve against the configured base instant; the
     * predicate holes contribute the bindings their actual predicate carried.
     * Only tokens the text references are bound, and a referenced token with no
     * declared binding refuses the query: the engine would otherwise read it as
     * NULL and silently answer over no rows.
     *
     * @param array<string, mixed> $query the manifest entry for the query
     * @param array<string, mixed> $slotBindings
     * @return array<string, mixed>
     */
    private function bindingsFor(string $queryId, array $query, string $filled, array $slotBindings): array
    {
        $windowBindings = (new WindowBinder($this->baseDate()))->bindings($query['params'] ?? []);

        $declared = array_merge($windowBindings, $slotBindings);

        $bindings = [];
        foreach (SqlScanner::namedTokens($filled) as $name) {
            if (! array_key_exists($name, $declared)) {
                throw new UncoveredShapeException(
                    "Query [{$queryId}] references :{$name} but the manifest declares no binding for it."
                );
            }
            $bindings[$name] = $declared[$name];
        }

        return $bindings;
    }

    /**
     * Executes one prepared statement and shapes the answer.
     *
     * @param array<string, mixed> $query the manifest entry for the query
     * @param array<string, mixed> $bindings
     * @param list<string> $fields
     * @return array{query: string, dialect: string, rows: list<array<string, mixed>>, zero_filled: list<string>}
     */
    private function answer(string $queryId, array $query, string $sql, array $bindings, array $fields): array
    {
        $rows = $this->execute($sql, $bindings);

        $zeroFilled = (new ZeroFiller())->fill($query, $rows);

        return [
            'query' => $queryId,
            'dialect' => $this->dialect(),
            'rows' => (new FieldValidator())->project($zeroFilled['rows'], $fields),
            'zero_filled' => $zeroFilled['filled'],
        ];
    }

    private function filler(): SlotFiller
    {
        return new SlotFiller($this->artifacts, $this->config, fn (): Authorizer => app(Authorizer::class));
    }

    /**
     * @param array<string, mixed> $bindings
     * @return list<array<string, mixed>>
     */
    private function execute(string $sql, array $bindings): array
    {
        $connection = (string) ($this->config['connection'] ?? 'mysql');

        $results = DB::connection($connection)->select($sql, $bindings);

        return array_map(static fn (object $row): array => (array) $row, $results);
    }

    private function dialect(): string
    {
        $dialect = (string) ($this->config['dialect'] ?? '');

        if (! in_array($dialect, ['mysql', 'sqlite'], true)) {
            throw new DialectNotSupportedException($dialect);
        }

        return $dialect;
    }

    private function baseDate(): string
    {
        $base = $this->config['base_date'] ?? null;

        return is_string($base) && $base !== '' ? $base : date('Y-m-d');
    }
}
