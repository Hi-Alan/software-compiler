<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;

/**
 * The PHP-side value gate: every committed analytics.x6 query, executed on the
 * committed seed through the package runtime (no-op slot fill + window
 * binding), compared row-by-row against the committed results.json.
 *
 * This is the cross-language golden the construction order asks for (§4): the
 * SQL text is the compiler's committed artifact; the numbers must be the ones
 * the Go side recorded. median_decision_days is pinned explicitly because
 * D-36's completion line requires median to be verified against a real
 * result, not a text-golden impression.
 */
final class GoldenValueGateTest extends TestCase
{
    #[Test]
    public function every_committed_query_executes_to_the_committed_result(): void
    {
        $expected = $this->committedResults();
        $runner = app(QueryRunner::class);

        $this->assertSame(16, count($expected), 'results.json must carry 16 queries');

        $actual = [];
        foreach (array_keys($expected) as $queryId) {
            $prepared = $runner->prepare($queryId, null, SlotMode::Noop);
            $this->assertDoesNotMatchRegularExpression('/:scc_auth_\d+/', $prepared['sql'], "{$queryId}: slot token left unfilled");

            $result = $runner->run($queryId, null, [], SlotMode::Noop);
            $actual[$queryId] = $result['rows'];
        }

        $this->assertSame(array_keys($expected), array_keys($actual));
        foreach ($expected as $queryId => $expectedRows) {
            $this->assertRowsEqual($expectedRows, $actual[$queryId], $queryId);
        }
    }

    #[Test]
    public function median_is_the_executed_value_not_a_text_golden_impression(): void
    {
        $result = app(QueryRunner::class)->run('median_decision_days', null, [], SlotMode::Noop);

        // Committed seed spans: 15, 9, 31 (the `open` deal is dropped by the
        // compiler's INNER JOIN — customer 4 has no visit). Median of
        // [9, 15, 31] is 15, and the window-function template averages the two
        // middle rows when the count is even, so this is a real computation.
        $this->assertSame([['decision_days' => 15.0]], $result['rows']);
    }

    #[Test]
    public function median_shift_detects_a_wrong_window(): void
    {
        // Semantic mutation control for the median pin: shifting the window by
        // one month must change the answer (empty set -> the template's
        // documented empty-set 0), proving the assertion above is load-bearing
        // and not satisfied by a constant.
        //
        // The runner captures its config at construction, so the shift is
        // applied BEFORE the runner is resolved — otherwise this would pass
        // against the unshifted window and prove nothing.
        config(['analytics.base_date' => '2026-02-01']);

        $result = app(QueryRunner::class)->run('median_decision_days', null, [], SlotMode::Noop);

        // The committed statement's empty-set fallback is the integer literal
        // 0 (COALESCE(AVG(_m._v), 0)); the non-empty answer above is a float
        // because it comes from AVG. The runtime reports what the engine
        // returns, type included.
        $this->assertSame([['decision_days' => 0]], $result['rows']);
    }

    /** @return array<string, list<array<string, mixed>>> */
    private function committedResults(): array
    {
        // The artifacts live at <repo>/conformance/extensions/analytics.x6/expected;
        // results.json sits at the repo's internal/conformance/testdata/agui-e2e.
        $file = dirname(TestCase::artifactsPath(), 4).'/internal/conformance/testdata/agui-e2e/results.json';

        $decoded = json_decode((string) file_get_contents($file), true);
        $this->assertIsArray($decoded);

        return $decoded;
    }

    /**
     * Compares the runtime's rows against the committed golden as SETS.
     *
     * Order is deliberately not compared: results.json records the SQL layer's
     * row sequence (ORDER BY), while the response is the dimension's declared
     * closed set in declaration order (RFC-0018 §7.2) — a different layer, so
     * the value gate pins (key, value) pairs, not the sequence. Column order
     * inside a row is likewise not compared: the golden's keys are
     * alphabetically sorted (json.dump sort_keys), the runtime's come back in
     * the statement's select order.
     *
     * @param list<array<string, mixed>> $expected
     * @param list<array<string, mixed>> $actual
     */
    private function assertRowsEqual(array $expected, array $actual, string $queryId): void
    {
        $this->assertCount(count($expected), $actual, "{$queryId}: row count");

        if ($expected !== [] && $actual !== []) {
            $this->assertSame(
                $this->sortedKeys($expected[0]),
                $this->sortedKeys($actual[0]),
                "{$queryId}: columns",
            );
        }

        $expectedRows = $this->sortedRows($expected);
        $actualRows = $this->sortedRows($actual);

        foreach ($expectedRows as $i => $expectedRow) {
            $actualRow = $actualRows[$i];
            $this->assertSame(array_keys($expectedRow), array_keys($actualRow), "{$queryId}[{$i}]: columns");
            foreach ($expectedRow as $column => $value) {
                $this->assertValueEquals($value, $actualRow[$column], "{$queryId}[{$i}].{$column}");
            }
        }
    }

    /**
     * Rows sorted by their canonical (key-sorted) serialization, so two
     * responses carrying the same (key, value) pairs in different orders
     * compare equal.
     *
     * @param list<array<string, mixed>> $rows
     * @return list<array<string, mixed>>
     */
    private function sortedRows(array $rows): array
    {
        $canonical = array_map(static fn (array $row): array => self::canonicalRow($row), $rows);
        usort($canonical, static fn (array $a, array $b): int => strcmp(json_encode($a), json_encode($b)));

        return $canonical;
    }

    /** @param array<string, mixed> $row */
    private static function canonicalRow(array $row): array
    {
        ksort($row);

        return $row;
    }

    /** @param array<string, mixed> $row */
    private function sortedKeys(array $row): array
    {
        $keys = array_keys($row);
        sort($keys);

        return $keys;
    }

    private function assertValueEquals(mixed $expected, mixed $actual, string $what): void
    {
        if (is_int($expected) || is_float($expected)) {
            $this->assertTrue(
                is_numeric($actual) && abs((float) $expected - (float) $actual) < 1e-9,
                "{$what}: expected {$expected}, got ".var_export($actual, true),
            );

            return;
        }

        $this->assertSame($expected, $actual, $what);
    }
}
