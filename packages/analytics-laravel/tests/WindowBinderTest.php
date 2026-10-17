<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;
use SoftwareCompiler\AnalyticsLaravel\Support\WindowBinder;

/**
 * Window parameters resolve exactly like the committed generator's
 * resolve_bound (gen_results.py): the anchor names the calendar instant
 * (month → month start, year → year start, day/week → the base itself), then
 * years/months/days are added. The end-to-end proof is the value gate; this
 * unit pins the arithmetic, including the day anchor's offset window.
 */
final class WindowBinderTest extends TestCase
{
    private WindowBinder $binder;

    protected function setUp(): void
    {
        parent::setUp();

        $this->binder = new WindowBinder('2026-01-01');
    }

    #[Test]
    public function month_anchor_resolves_to_the_month_start_and_offsets(): void
    {
        $this->assertSame('2026-01-01', $this->bound(['anchor' => 'month']));
        $this->assertSame('2026-02-01', $this->bound(['anchor' => 'month', 'months' => 1]));
        $this->assertSame('2025-12-01', $this->bound(['anchor' => 'month', 'months' => -1]));
        $this->assertSame('2025-01-01', $this->bound(['anchor' => 'month', 'months' => -12]));
    }

    #[Test]
    public function anchors_normalize_a_mid_period_base(): void
    {
        // The committed corpus's base is a month start AND a year start, so
        // normalization is invisible there — the anchor would look like the
        // day anchor. A mid-period base is what makes the calendar semantics
        // observable: month → the 1st, year → January 1st, day → unchanged.
        $binder = new WindowBinder('2026-01-17');

        $this->assertSame('2026-01-01', $this->boundWith($binder, ['anchor' => 'month']));
        $this->assertSame('2026-02-01', $this->boundWith($binder, ['anchor' => 'month', 'months' => 1]));
        $this->assertSame('2026-01-01', $this->boundWith($binder, ['anchor' => 'year']));
        $this->assertSame('2027-01-01', $this->boundWith($binder, ['anchor' => 'year', 'years' => 1]));
        $this->assertSame('2026-01-17', $this->boundWith($binder, ['anchor' => 'day']));
        $this->assertSame('2026-01-20', $this->boundWith($binder, ['anchor' => 'day', 'days' => 3]));
    }

    #[Test]
    public function year_anchor_resolves_to_the_year_start_and_offsets(): void
    {
        $this->assertSame('2026-01-01', $this->bound(['anchor' => 'year']));
        $this->assertSame('2027-01-01', $this->bound(['anchor' => 'year', 'years' => 1]));
        $this->assertSame('2025-01-01', $this->bound(['anchor' => 'year', 'years' => -1]));
    }

    #[Test]
    public function day_anchor_resolves_to_the_base_itself_and_offsets(): void
    {
        $this->assertSame('2026-01-01', $this->bound(['anchor' => 'day']));
        $this->assertSame('2026-01-02', $this->bound(['anchor' => 'day', 'days' => 1]));
        // visits_by_month's rolling window: [2025-07-06, 2026-01-02).
        $this->assertSame('2025-07-06', $this->bound(['anchor' => 'day', 'days' => -179]));
    }

    #[Test]
    public function week_anchor_behaves_like_day(): void
    {
        $this->assertSame('2026-01-01', $this->bound(['anchor' => 'week']));
    }

    #[Test]
    public function value_params_and_dateless_params_bind_as_declared(): void
    {
        $bindings = $this->binder->bindings([
            ['name' => 'p0', 'kind' => 'text', 'value' => 'done'],
            ['name' => 'k_true', 'kind' => 'text', 'value' => 'true'],
            ['name' => 'from', 'kind' => 'date', 'layout' => '2006-01-02', 'bound' => ['anchor' => 'month']],
            ['name' => 'to', 'kind' => 'date', 'layout' => '2006-01-02', 'bound' => ['anchor' => 'month', 'months' => 1]],
        ]);

        $this->assertSame(['p0' => 'done', 'k_true' => 'true', 'from' => '2026-01-01', 'to' => '2026-02-01'], $bindings);
    }

    #[Test]
    public function the_monthly_rolling_window_of_the_committed_corpus_resolves_as_expected(): void
    {
        // The corpus's BASE is 2026-01-01, so every committed main-period
        // query lands on [2026-01-01, 2026-02-01).
        $bindings = $this->binder->bindings([
            ['name' => 'from', 'kind' => 'date', 'bound' => ['anchor' => 'month']],
            ['name' => 'to', 'kind' => 'date', 'bound' => ['anchor' => 'month', 'months' => 1]],
        ]);

        $this->assertSame(['from' => '2026-01-01', 'to' => '2026-02-01'], $bindings);
    }

    #[Test]
    public function the_runner_only_binds_tokens_the_statement_references(): void
    {
        // scoped_total references :p0/:from/:to; visits_by_status references
        // only :from/:to. Binding an unreferenced named parameter is a PDO
        // error under native prepares, so the runner scans the statement.
        $runner = app(QueryRunner::class);

        $prepared = $runner->prepare('scoped_total', null, SlotMode::Noop);
        $this->assertSame(['p0', 'from', 'to'], array_keys($prepared['bindings']));

        $prepared = $runner->prepare('visits_by_status', null, SlotMode::Noop);
        $this->assertSame(['from', 'to'], array_keys($prepared['bindings']));
    }

    #[Test]
    public function a_declared_param_the_statement_does_not_reference_is_not_bound(): void
    {
        // The committed corpus happens to reference every param it declares,
        // so the scan above is not exercised by it. This pins the contract
        // against a manifest that declares more than the statement references:
        // binding the surplus is a PDO error under native prepares, so the
        // runner must bind exactly the tokens the statement names.
        $manifest = json_decode((string) file_get_contents(self::artifactsPath().'/analytics.json'), true);
        foreach ($manifest['queries'] as &$query) {
            if (($query['id'] ?? null) === 'visits_by_status') {
                $query['params'][] = ['name' => 'unused', 'kind' => 'text', 'value' => 'never-referenced'];
            }
        }
        unset($query);

        $temp = $this->makeTempArtifacts();
        unlink($temp.'/analytics.json'); // the helper symlinks the committed manifest
        file_put_contents($temp.'/analytics.json', json_encode($manifest, JSON_PRETTY_PRINT));

        config(['analytics.artifacts_path' => $temp]);

        $prepared = app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Noop);

        $this->assertSame(['from' => '2026-01-01', 'to' => '2026-02-01'], $prepared['bindings']);
    }

    private function bound(array $bound): string
    {
        return $this->boundWith($this->binder, $bound);
    }

    private function boundWith(WindowBinder $binder, array $bound): string
    {
        $bindings = $binder->bindings([['name' => 'x', 'kind' => 'date', 'bound' => $bound]]);

        return $bindings['x'];
    }
}
