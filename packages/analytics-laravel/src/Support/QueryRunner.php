<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use Illuminate\Support\Facades\DB;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\DialectNotSupportedException;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\UncoveredShapeException;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;

/**
 * The run pipeline: validate the shape → fill the predicate holes → bind the
 * window parameters → execute → zero-fill → project the requested fields.
 *
 * Every step's authority is a committed artifact; nothing is recompiled and
 * no SQL is assembled here — the statements are the compiler's, byte for byte,
 * with only the `:scc_auth_<n>` tokens replaced (D-36 #3).
 */
final class QueryRunner
{
    public function __construct(
        private readonly Artifacts $artifacts,
        private readonly array $config,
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

        $windowBindings = (new WindowBinder($this->baseDate()))->bindings($query['params'] ?? []);

        $filler = new SlotFiller($this->artifacts, $this->config, fn (): Authorizer => app(Authorizer::class));
        [$filled, $slotBindings] = $filler->fill($sql, $queryId, $user, $mode);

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

        return ['sql' => $filled, 'bindings' => $bindings];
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

        $rows = $this->execute($prepared['sql'], $prepared['bindings']);

        $zeroFilled = (new ZeroFiller())->fill($query, $rows);

        return [
            'query' => $queryId,
            'dialect' => $this->dialect(),
            'rows' => (new FieldValidator())->project($zeroFilled['rows'], $fields),
            'zero_filled' => $zeroFilled['filled'],
        ];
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
