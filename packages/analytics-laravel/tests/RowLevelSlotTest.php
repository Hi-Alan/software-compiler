<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\UnreplacedSlotException;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;

/**
 * D-36 completion line, item 4 (row-level slots):
 *   - every token declared in analytics.slots.json is replaceable;
 *   - a token the manifest does not declare (or a token left behind) refuses
 *     execution — the Go side proved an unfilled token silently binds NULL
 *     and returns a wrong answer without erroring;
 *   - with no authorization source the predicate substituted is `0 = 1`
 *     (ScopeCompiler's own documented fallback), not `1 = 1`.
 */
final class RowLevelSlotTest extends TestCase
{
    #[Test]
    public function every_declared_token_in_every_query_is_replaced(): void
    {
        $this->grantCustomers([1, 2, 3]);

        $runner = app(QueryRunner::class);
        $slots = json_decode((string) file_get_contents(TestCase::artifactsPath().'/analytics.slots.json'), true);

        $this->assertSame(16, count($slots['queries']));

        foreach ($slots['queries'] as $entry) {
            $queryId = $entry['query_id'];
            $prepared = $runner->prepare($queryId, null, SlotMode::Sra);

            $this->assertDoesNotMatchRegularExpression(
                '/:scc_auth_\d+/',
                $prepared['sql'],
                "{$queryId}: a slot token survived the fill",
            );

            // Each declared slot was filled with the grant predicate
            // (customer_id in (…, …, …)), i.e. one named binding triple per
            // slot, in slot order. prepare()'s binding map also carries the
            // statement's window parameters, so the slot predicates are read
            // off the `scc_w_*` keys the fill itself introduced.
            $slotBindings = [];
            foreach ($prepared['bindings'] as $name => $value) {
                if (str_starts_with($name, 'scc_w_')) {
                    $slotBindings[] = $value;
                }
            }
            $expectedBindings = array_merge(...array_fill(0, count($entry['slots']), [1, 2, 3]));
            $this->assertSame($expectedBindings, $slotBindings, "{$queryId}: slot predicates and their bindings");
            $this->assertGreaterThanOrEqual(
                count($entry['slots']),
                substr_count($prepared['sql'], ':scc_w_'),
                "{$queryId}: expected at least one named binding per slot",
            );
        }
    }

    #[Test]
    public function a_token_the_manifest_does_not_declare_refuses_execution(): void
    {
        config(['analytics.artifacts_path' => $this->makeTempArtifacts([], 'visits_linked_prior')]);

        $this->expectException(UnreplacedSlotException::class);
        $this->expectExceptionMessage('visits_linked_prior');

        // The SQL still carries :scc_auth_0 / :scc_auth_1; with the manifest
        // entry gone there is nothing to fill them with, so execution must be
        // refused rather than run with an unfilled token.
        app(QueryRunner::class)->prepare('visits_linked_prior', null, SlotMode::Sra);
    }

    #[Test]
    public function with_no_authorization_source_the_predicate_is_0_equals_1(): void
    {
        // No grant source configured at all: ScopeCompiler's no-source
        // fallback is whereRaw('0 = 1'), and that is what must be substituted.
        $prepared = app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Sra);

        $this->assertStringContainsString('0 = 1', $prepared['sql']);

        $result = app(QueryRunner::class)->run('visits_by_status', null, [], SlotMode::Sra);

        // Deny-all through a closed-set dimension: no rows come back and the
        // zero-fill carries every declared key at 0.
        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 0],
            ['status' => 'done', 'visit_count' => 0],
            ['status' => 'lost', 'visit_count' => 0],
        ], $result['rows']);
        $this->assertSame(['planned', 'done', 'lost'], $result['zero_filled']);
    }

    #[Test]
    public function a_real_grant_source_replaces_the_token_with_its_predicate(): void
    {
        $this->grantAllRows();

        $prepared = app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Sra);
        $this->assertStringContainsString('1 = 1', $prepared['sql']);
        $this->assertDoesNotMatchRegularExpression('/:scc_auth_\d+/', $prepared['sql']);

        $result = app(QueryRunner::class)->run('visits_by_status', null, [], SlotMode::Sra);
        // Declared order (RFC-0018 §7.2), committed values.
        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 1],
            ['status' => 'done', 'visit_count' => 3],
            ['status' => 'lost', 'visit_count' => 1],
        ], $result['rows']);
        $this->assertSame([], $result['zero_filled']);
    }

    #[Test]
    public function the_exists_subquery_slot_applies_in_the_inner_scope(): void
    {
        // visits_linked_prior carries TWO slots: :scc_auth_0 on the EXISTS
        // inner relation (alias reqvisit) and :scc_auth_1 on the outer
        // relation (alias visits). Restricting both to customer 1 leaves the
        // two in-window visits of customer 1 (each has a same-customer visit
        // within 30 days) = 2; unrestricted = 5.
        $this->grantCustomers([1]);
        $result = app(QueryRunner::class)->run('visits_linked_prior', null, [], SlotMode::Sra);
        $this->assertSame([['visit_count' => 2]], $result['rows']);

        $this->grantAllRows();
        $result = app(QueryRunner::class)->run('visits_linked_prior', null, [], SlotMode::Sra);
        $this->assertSame([['visit_count' => 5]], $result['rows']);
    }
}
