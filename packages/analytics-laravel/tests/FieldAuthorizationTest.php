<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\UnauthorizedFieldException;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;

/**
 * D-36 completion line, item 2: a field outside the catalog intersection is
 * REFUSED — not silently ignored, not returned as null. An empty column would
 * let the caller read "unauthorized" as "no data".
 *
 * The corpus's two out-of-intersection fields are declared in
 * input/business.ir.yaml and deliberately absent from catalog.json:
 * `remark` (sensitive) and `internal_token` (write_only).
 */
final class FieldAuthorizationTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();

        // Endpoint tests want real values through the runtime (SRA) path.
        $this->grantAllRows();
    }

    #[Test]
    public function a_field_outside_the_intersection_is_refused(): void
    {
        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'query' => 'visits_by_status',
            'fields' => ['Visit.status', 'Visit.remark'],
        ]);

        $response->assertStatus(422);
        $this->assertSame('unauthorized_field', $response->json('error.code'));
        $this->assertSame('Visit.remark', $response->json('error.field'));
        $this->assertArrayNotHasKey('rows', $response->json());
    }

    #[Test]
    public function a_write_only_field_outside_the_intersection_is_refused(): void
    {
        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'query' => 'visits_by_status',
            'fields' => ['internal_token'],
        ]);

        $response->assertStatus(422);
        $this->assertSame('internal_token', $response->json('error.field'));
    }

    #[Test]
    public function a_field_inside_the_intersection_is_accepted(): void
    {
        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'query' => 'visits_by_status',
            'fields' => ['Visit.status'],
        ]);

        $response->assertOk();
        // The response is the dimension's declared closed set in DECLARATION
        // order (RFC-0018 §7.2; sc-mini templates/gin/overlays/metrics.go.tmpl
        // builds the response by iterating the declared keys). results.json's
        // alphabetical order is the SQL layer's ORDER BY, not the wire
        // contract's — the value gate compares row sets for that reason.
        $this->assertSame(['planned', 'done', 'lost'], array_column($response->json('rows'), 'status'));
    }

    #[Test]
    public function a_query_measure_is_not_a_business_field_and_is_accepted(): void
    {
        // Measures are computed columns of the precompiled query, not business
        // fields; requesting one must not trip the catalog gate.
        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'query' => 'visits_by_status',
            'fields' => ['status', 'visit_count'],
        ]);

        $response->assertOk();
        $this->assertSame(['planned', 'done', 'lost'], array_column($response->json('rows'), 'status'));
        $this->assertSame([1, 3, 1], array_column($response->json('rows'), 'visit_count'));
    }

    #[Test]
    public function the_runner_itself_throws_naming_the_field(): void
    {
        $this->expectException(UnauthorizedFieldException::class);
        $this->expectExceptionMessage('Visit.remark');

        app(QueryRunner::class)->run('visits_by_status', null, ['Visit.remark'], SlotMode::Noop);
    }
}
