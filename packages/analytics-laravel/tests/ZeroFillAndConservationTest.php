<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use Illuminate\Support\Facades\DB;
use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;
use SoftwareCompiler\AnalyticsLaravel\Support\ZeroFiller;

/**
 * D-36 completion line, item 3: zero-fill and conservation.
 *
 * The authority for both is already in the repo and is not re-invented here:
 *   - only CLOSED-SET dimensions are zero-filled, and only for ADDITIVE
 *     measures (RFC-0018 §7.2; D-41 #3: avg / median / count_distinct /
 *     filtered measures get no fill value, missing rows are never synthesized);
 *   - the two conservation identities of RFC-0018 §7.3 — (:249) grouped counts
 *     of an unfiltered count metric sum to the same-interval summary, and
 *     (:250) a via/derived-table distribution tracks the live join.
 */
final class ZeroFillAndConservationTest extends TestCase
{
    #[Test]
    public function closed_set_dimension_zero_fills_additive_measures(): void
    {
        // Customer 1 owns one planned and one done visit inside the window;
        // the declared closure is [planned, done, lost] so `lost` is missing
        // and must be filled with 0 — in the declared order.
        $this->grantCustomers([1]);

        $result = app(QueryRunner::class)->run('visits_by_status', null, [], SlotMode::Sra);

        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 1],
            ['status' => 'done', 'visit_count' => 1],
            ['status' => 'lost', 'visit_count' => 0],
        ], $result['rows']);
        $this->assertSame(['lost'], $result['zero_filled']);
    }

    #[Test]
    public function boolean_dimension_zero_fills_both_declared_keys(): void
    {
        // Customer 2's two in-window visits are both non-priority, so the
        // `true` key is missing from the GROUP BY and must be filled.
        $this->grantCustomers([2]);

        $result = app(QueryRunner::class)->run('visits_by_priority', null, [], SlotMode::Sra);

        $this->assertSame([
            ['is_priority' => 'false', 'visit_count' => 2],
            ['is_priority' => 'true', 'visit_count' => 0],
        ], $result['rows']);
        $this->assertSame(['true'], $result['zero_filled']);
    }

    #[Test]
    public function non_additive_measures_are_never_zero_filled(): void
    {
        // duration_by_stage pairs the closed-set `stage` dimension with an AVG.
        // The `open` group is dropped by the compiler's INNER JOIN (customer 4
        // owns no visit), the committed results.json has no `open` row, and
        // none may be synthesized — an empty set's mean is not 0.
        $result = app(QueryRunner::class)->run('duration_by_stage', null, [], SlotMode::Noop);

        $this->assertSame([['stage' => 'won', 'decision_days' => 18.333333333333332]], $result['rows']);
        $this->assertSame([], $result['zero_filled']);
    }

    #[Test]
    public function a_synthetic_count_distinct_measure_is_never_zero_filled(): void
    {
        $query = [
            'id' => 'synthetic_count_distinct',
            'columns' => [
                ['name' => 'status', 'role' => 'dim', 'keys' => ['planned', 'done', 'lost']],
                ['name' => 'customers', 'role' => 'measure', 'agg' => 'count_distinct'],
            ],
        ];
        $rows = [['status' => 'done', 'customers' => 2]];

        $filled = (new ZeroFiller())->fill($query, $rows);

        $this->assertSame($rows, $filled['rows']);
        $this->assertSame([], $filled['filled']);
    }

    #[Test]
    public function a_synthetic_filtered_measure_is_never_zero_filled(): void
    {
        // D-41 #3 lists filtered measures among the shapes with no fill value.
        $query = [
            'id' => 'synthetic_filtered_sum',
            'columns' => [
                ['name' => 'status', 'role' => 'dim', 'keys' => ['planned', 'done', 'lost']],
                ['name' => 'total', 'role' => 'measure', 'agg' => 'sum', 'filter' => [
                    ['field' => 'status', 'op' => 'one_of', 'values' => ['done']],
                ]],
            ],
        ];
        $rows = [['status' => 'done', 'total' => 790]];

        $filled = (new ZeroFiller())->fill($query, $rows);

        $this->assertSame($rows, $filled['rows']);
        $this->assertSame([], $filled['filled']);
    }

    #[Test]
    public function a_group_key_outside_the_declared_closure_is_discarded(): void
    {
        // RFC-0018 §7.2: the response shape is the wire contract; a GROUP BY
        // key outside the declared closure has no place in it.
        $query = [
            'id' => 'synthetic_outside_closure',
            'columns' => [
                ['name' => 'status', 'role' => 'dim', 'keys' => ['planned', 'done', 'lost']],
                ['name' => 'visit_count', 'role' => 'measure', 'agg' => 'count'],
            ],
        ];
        $rows = [
            ['status' => 'done', 'visit_count' => 3],
            ['status' => 'undeclared', 'visit_count' => 9],
        ];

        $filled = (new ZeroFiller())->fill($query, $rows);

        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 0],
            ['status' => 'done', 'visit_count' => 3],
            ['status' => 'lost', 'visit_count' => 0],
        ], $filled['rows']);
        $this->assertSame(['planned', 'lost'], $filled['filled']);
    }

    #[Test]
    public function conservation_grouped_counts_equal_the_summary_count(): void
    {
        // RFC-0018 §7.3 (:249): an unfiltered count metric, grouped over a
        // closed-set dimension, sums to the same-interval summary. Both
        // queries bind the SAME window ([month, +1)); the grant predicate is
        // applied to both, so the identity must hold under restriction too.
        $runner = app(QueryRunner::class);

        foreach ([[1], [2], [1, 2, 3]] as $customerIds) {
            $this->grantCustomers($customerIds);

            $grouped = $runner->run('visits_by_status', null, [], SlotMode::Sra);
            $summary = $runner->run('visits_year_ago', null, [], SlotMode::Sra);

            $groupedSum = array_sum(array_column($grouped['rows'], 'visit_count'));
            $this->assertSame(
                $summary['rows'][0]['visit_count'],
                $groupedSum,
                'conservation (D) failed for customers '.implode(',', $customerIds),
            );
            $this->assertGreaterThan(0, $groupedSum, 'the scenario must be discriminating');
        }
    }

    #[Test]
    public function via_conservation_the_distribution_tracks_the_live_join(): void
    {
        // RFC-0018 §7.3 (:250): the duration family reads through the
        // compiler's derived table (INNER JOIN over each customer's earliest
        // visit). Grouped distribution and summary must agree, and moving the
        // REFERENCE rows must move both — the join is live, not a snapshot.
        $runner = app(QueryRunner::class);

        $baselineDays = $this->decisionDays($runner);
        $this->assertEqualsWithDelta(55 / 3, $baselineDays, 1e-9, 'baseline summary');

        $baselineStages = $runner->run('duration_by_stage', null, [], SlotMode::Noop)['rows'];
        $this->assertCount(1, $baselineStages);
        $this->assertSame('won', $baselineStages[0]['stage']);
        $this->assertEqualsWithDelta(55 / 3, $baselineStages[0]['decision_days'], 1e-9, 'baseline group');
        $this->assertEqualsWithDelta(15.0, $this->median($runner), 1e-9, 'baseline median');

        // Move customer 2's earliest visit back to 2025-12-20: deal 2's span
        // becomes 27 days instead of 9.
        DB::connection('testing')->statement("UPDATE visits SET visited_on = '2025-12-20' WHERE id = 3");

        $movedDays = $this->decisionDays($runner);
        $this->assertEqualsWithDelta(73 / 3, $movedDays, 1e-9, 'summary after the reference moved');
        $this->assertEqualsWithDelta(27.0, $this->median($runner), 1e-9, 'median after the reference moved');

        // Give customer 4 a visit: its `open` deal now survives the INNER JOIN
        // with a 5-day span, so a second group materializes.
        DB::connection('testing')->statement(
            "INSERT INTO visits (id, customer_id, status, kind, amount, is_priority, created_at, visited_on, remark, internal_token)
             VALUES (11, 4, 'done', 'phone', 10, 0, '2026-01-10T09:00:00Z', '2026-01-10', NULL, NULL)"
        );

        $stages = $runner->run('duration_by_stage', null, [], SlotMode::Noop)['rows'];
        $this->assertSame(['open', 'won'], array_column($stages, 'stage'));
        $byStage = [];
        foreach ($stages as $row) {
            $byStage[$row['stage']] = $row['decision_days'];
        }
        $this->assertEqualsWithDelta(5.0, $byStage['open'], 1e-9, 'open group');
        $this->assertEqualsWithDelta(73 / 3, $byStage['won'], 1e-9, 'won group');

        // Grouped distribution and summary agree: the overall mean is the
        // group means weighted by the live join's per-group cardinalities.
        $counts = DB::connection('testing')->select(
            "SELECT deals.stage AS stage, COUNT(*) AS n
             FROM deals
             INNER JOIN (SELECT customer_id, MIN(visited_on) AS first_on FROM visits GROUP BY customer_id) dur0
               ON dur0.customer_id = deals.customer_id
             WHERE deals.closed_on >= '2026-01-01' AND deals.closed_on < '2026-02-01'
             GROUP BY deals.stage"
        );
        $weighted = 0.0;
        $total = 0;
        foreach ($counts as $row) {
            $weighted += (int) $row->n * (float) $byStage[$row->stage];
            $total += (int) $row->n;
        }
        $this->assertSame(4, $total);
        $this->assertEqualsWithDelta($weighted / $total, $this->decisionDays($runner), 1e-9, 'grouped vs summary');
    }

    private function decisionDays(QueryRunner $runner): float
    {
        return (float) $runner->run('duration_decision_days', null, [], SlotMode::Noop)['rows'][0]['decision_days'];
    }

    private function median(QueryRunner $runner): float
    {
        return (float) $runner->run('median_decision_days', null, [], SlotMode::Noop)['rows'][0]['decision_days'];
    }
}
