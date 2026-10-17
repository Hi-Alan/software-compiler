<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;

/**
 * End-to-end through the router: the two endpoints the construction order
 * names (GET <prefix>/session-analytics/catalog, POST <prefix>/session-analytics/run),
 * on the SRA runtime path with a grant source configured.
 */
final class RunEndpointTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();

        $this->grantAllRows();
    }

    #[Test]
    public function run_executes_a_committed_query_end_to_end(): void
    {
        $response = $this->postJson('/analytics-test/session-analytics/run', ['query' => 'visits_by_status']);

        $response->assertOk();
        $this->assertSame('visits_by_status', $response->json('query'));
        $this->assertSame('sqlite', $response->json('dialect'));
        // Declared order (RFC-0018 §7.2): the wire contract iterates the
        // dimension's declared keys, so `planned` leads even though the
        // committed SQL's ORDER BY is alphabetical. Values are the committed
        // ones; only the row sequence is the response layer's.
        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 1],
            ['status' => 'done', 'visit_count' => 3],
            ['status' => 'lost', 'visit_count' => 1],
        ], $response->json('rows'));
        $this->assertSame([], $response->json('zero_filled'));
    }

    #[Test]
    public function run_without_any_grant_source_denies_all_rows(): void
    {
        // D-36 #3: no authorization source ⇒ the substituted predicate is
        // `0 = 1`. On a closed-set dimension that surfaces as every declared
        // key at zero.
        $this->configureGrants(null);

        $response = $this->postJson('/analytics-test/session-analytics/run', ['query' => 'visits_by_status']);

        $response->assertOk();
        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 0],
            ['status' => 'done', 'visit_count' => 0],
            ['status' => 'lost', 'visit_count' => 0],
        ], $response->json('rows'));
        $this->assertSame(['planned', 'done', 'lost'], $response->json('zero_filled'));
    }

    #[Test]
    public function run_refuses_an_unknown_query_id(): void
    {
        $response = $this->postJson('/analytics-test/session-analytics/run', ['query' => 'nope']);

        $response->assertStatus(422);
        $this->assertSame('uncovered_shape', $response->json('error.code'));
    }

    #[Test]
    public function run_refuses_a_request_without_a_query_id(): void
    {
        $response = $this->postJson('/analytics-test/session-analytics/run', []);

        $response->assertStatus(400);
        $this->assertSame('missing_query', $response->json('error.code'));
    }

    #[Test]
    public function catalog_is_served_end_to_end(): void
    {
        $response = $this->getJson('/analytics-test/session-analytics/catalog');

        $response->assertOk();
        $this->assertSame('analytics_x6', $response->json('app'));
        $this->assertSame('finance', $response->json('subject'));
    }
}
