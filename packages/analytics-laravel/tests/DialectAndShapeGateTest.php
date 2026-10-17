<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\DialectNotSupportedException;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\UncoveredShapeException;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;

/**
 * D-36 completion line, tail sentence: a shape the Go compiler can produce but
 * this slice's golden does not cover is REFUSED, not silently run. Plus the
 * dialect closure (mysql for production, sqlite for tests, everything else
 * refused).
 */
final class DialectAndShapeGateTest extends TestCase
{
    #[Test]
    public function a_dialect_outside_the_stage_closure_is_refused(): void
    {
        config(['analytics.dialect' => 'postgres']);

        $this->expectException(DialectNotSupportedException::class);
        $this->expectExceptionMessage('postgres');

        app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Noop);
    }

    #[Test]
    public function a_query_id_outside_the_manifest_is_refused(): void
    {
        $this->expectException(UncoveredShapeException::class);
        $this->expectExceptionMessage('not_a_query');

        app(QueryRunner::class)->prepare('not_a_query', null, SlotMode::Noop);
    }

    #[Test]
    public function a_query_with_sql_but_no_manifest_entry_is_refused(): void
    {
        // The manifest is the authority on which shapes EXIST. Here the SQL
        // file is present but the manifest entry is gone. The refusal is
        // observable; which authority fires is pinned by the next test.
        config(['analytics.artifacts_path' => $this->makeTempArtifacts([], null, 'visits_by_status')]);

        $this->expectException(UncoveredShapeException::class);
        $this->expectExceptionMessage('visits_by_status');

        app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Noop);
    }

    #[Test]
    public function a_shape_with_no_manifest_entry_and_no_tokens_is_refused(): void
    {
        // The discriminating case for the manifest gate itself: a statement
        // with no window parameters and no predicate slots has nothing
        // downstream to refuse it (the binding gate only fires for undeclared
        // tokens), so if the manifest gate did not fire FIRST, this shape
        // would execute silently — the exact failure D-36 names.
        $temp = $this->makeTempArtifacts();
        file_put_contents($temp.'/sql/undeclared_shape.sqlite.sql', "SELECT 1 AS one;\n");

        config(['analytics.artifacts_path' => $temp]);

        $this->expectException(UncoveredShapeException::class);
        $this->expectExceptionMessage('undeclared_shape');

        app(QueryRunner::class)->prepare('undeclared_shape', null, SlotMode::Noop);
    }

    #[Test]
    public function a_missing_sql_file_for_the_dialect_is_refused(): void
    {
        config(['analytics.artifacts_path' => $this->makeTempArtifacts(['visits_by_status.sqlite.sql'])]);

        $this->expectException(UncoveredShapeException::class);
        $this->expectExceptionMessage('visits_by_status');

        app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Noop);
    }

    #[Test]
    public function a_manifest_without_the_configured_dialect_is_refused(): void
    {
        // The manifest's per-query `files` map is the authority on which
        // dialects a query has SQL for; a dialect absent from it is uncovered.
        config(['analytics.artifacts_path' => $this->makeTempArtifacts(['visits_by_status.mysql.sql'])]);

        config(['analytics.dialect' => 'mysql']);

        $this->expectException(UncoveredShapeException::class);

        app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Noop);
    }

    #[Test]
    public function the_documented_noop_fill_is_the_only_fill_the_golden_uses(): void
    {
        // The golden (results.json) was produced with `1 = 1` — the faithful
        // no-op. Filling with anything else (e.g. `1 = 0`) must break the
        // value gate; this is the guard that keeps the two in lockstep.
        $prepared = app(QueryRunner::class)->prepare('visits_by_status', null, SlotMode::Noop);

        $this->assertStringContainsString('1 = 1', $prepared['sql']);
        // The fill binds nothing of its own: what the statement carries is its
        // window parameters and nothing else. A slot predicate with values
        // would surface as `scc_w_*` keys — that is the SRA runtime path, not
        // the golden's no-op path.
        $this->assertSame(['from' => '2026-01-01', 'to' => '2026-02-01'], $prepared['bindings']);
    }
}
