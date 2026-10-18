<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;

/**
 * The session path through the router: a spec submitted with the request is
 * compiled by the released compiler program and executed, and the answer has
 * the same shape as a precompiled query's.
 *
 * # Why these tests skip without a binary
 *
 * The compiler is a Go program, and this suite is a PHP suite: a runner without
 * the program cannot compile anything. Rather than fake the process boundary —
 * which would test the fake, not the seam — these cases skip unless
 * ANALYTICS_COMPILER_BINARY names the built program. The Go side of the seam is
 * covered by internal/analytics/session_test.go, which needs no PHP:
 *
 *   go build -o /tmp/scc-analytics-session ./internal/analytics/cmd/scc-analytics-session
 *   ANALYTICS_COMPILER_BINARY=/tmp/scc-analytics-session vendor/bin/phpunit
 *
 * # What the executable cases prove
 *
 *   - a session spec reaches the same rows a committed query returns, so the
 *     two paths agree about the answer and not only about the SQL text;
 *   - the compiler's refusals arrive as 4xx codes, never as an empty result;
 *   - a host without a compiler answers 503 and the precompiled path keeps
 *     working.
 */
final class SessionRunEndpointTest extends TestCase
{
    private const STATUS_SPEC = [
        'version' => '0.1',
        'app' => 'analytics_x6',
        'queries' => [
            [
                'id' => 'visits_by_status',
                'entity' => 'Visit',
                'window' => ['period' => 'month'],
                'dimensions' => [['field' => 'status']],
                'measures' => [['name' => 'visit_count', 'agg' => 'count']],
                'order' => 'key_asc',
            ],
        ],
    ];

    protected function setUp(): void
    {
        parent::setUp();

        $this->grantAllRows();
    }

    #[Test]
    public function run_executes_a_session_spec_end_to_end(): void
    {
        $this->requireCompiler();

        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'spec' => self::STATUS_SPEC,
            'subject' => 'finance',
        ]);

        $response->assertOk();
        $this->assertSame('visits_by_status', $response->json('query'));
        $this->assertSame('sqlite', $response->json('dialect'));

        // The committed query's own answer (RunEndpointTest). The session path
        // must produce the SAME values: both statements come from one lowering,
        // so a divergence here is either a different spec or a broken seam.
        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 1],
            ['status' => 'done', 'visit_count' => 3],
            ['status' => 'lost', 'visit_count' => 1],
        ], $response->json('rows'));
        $this->assertSame([], $response->json('zero_filled'));
    }

    #[Test]
    public function run_session_denies_every_row_without_a_grant_source(): void
    {
        $this->requireCompiler();
        $this->configureGrants(null);

        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'spec' => self::STATUS_SPEC,
            'subject' => 'finance',
        ]);

        $response->assertOk();
        $this->assertSame([
            ['status' => 'planned', 'visit_count' => 0],
            ['status' => 'done', 'visit_count' => 0],
            ['status' => 'lost', 'visit_count' => 0],
        ], $response->json('rows'));
        $this->assertSame(['planned', 'done', 'lost'], $response->json('zero_filled'));
    }

    #[Test]
    public function run_refuses_a_multi_query_session_spec(): void
    {
        $this->requireCompiler();

        $spec = self::STATUS_SPEC;
        $spec['queries'][] = ['id' => 'second', 'entity' => 'Visit', 'measures' => [['name' => 'n', 'agg' => 'count']]];

        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'spec' => $spec,
            'subject' => 'finance',
        ]);

        $response->assertStatus(422);
        $this->assertSame('session_multi_query', $response->json('error.code'));
    }

    #[Test]
    public function run_refuses_a_via_grouping_at_the_session_seam(): void
    {
        $this->requireCompiler();

        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'spec' => [
                'version' => '0.1',
                'app' => 'analytics_x6',
                'queries' => [[
                    'id' => 'by_level',
                    'entity' => 'Visit',
                    'dimensions' => [['field' => 'level', 'via' => ['customer']]],
                    'measures' => [['name' => 'n', 'agg' => 'count']],
                ]],
            ],
            'subject' => 'finance',
        ]);

        // PRES-047: the hop's row visibility has no hole on the join's ON
        // condition, so the compile refuses rather than lowering an unguarded
        // join. The session path must not become the door that lets it in.
        $response->assertStatus(422);
        $this->assertSame('spec_invalid', $response->json('error.code'));
        $codes = array_column($response->json('error.diagnostics') ?? [], 'code');
        $this->assertContains('PRES-047', $codes);
    }

    #[Test]
    public function run_refuses_a_request_naming_both_a_query_id_and_a_spec(): void
    {
        $response = $this->postJson('/analytics-test/session-analytics/run', [
            'query' => 'visits_by_status',
            'spec' => self::STATUS_SPEC,
        ]);

        $response->assertStatus(400);
        $this->assertSame('ambiguous_request', $response->json('error.code'));
    }

    #[Test]
    public function run_without_a_configured_compiler_answers_503_and_the_precompiled_path_still_works(): void
    {
        config(['analytics.compiler' => ['binary' => null]]);

        $refused = $this->postJson('/analytics-test/session-analytics/run', [
            'spec' => self::STATUS_SPEC,
            'subject' => 'finance',
        ]);

        $refused->assertStatus(503);
        $this->assertSame('compiler_unavailable', $refused->json('error.code'));

        // The precompiled path is unaffected: the session seam is additive.
        $this->postJson('/analytics-test/session-analytics/run', ['query' => 'visits_by_status'])
            ->assertOk();
    }

    /**
     * Points the package at the built compiler program, or skips.
     *
     * The application directory defaults to the corpus input that sits beside
     * the committed artifacts, so a runner that built the program needs one
     * environment variable, not two.
     */
    private function requireCompiler(): void
    {
        $binary = getenv('ANALYTICS_COMPILER_BINARY');
        if ($binary === false || $binary === '' || ! is_file($binary) || ! is_executable($binary)) {
            $this->markTestSkipped(
                'ANALYTICS_COMPILER_BINARY is not set to a built scc-analytics-session program; '.
                'build it with: go build -o /tmp/scc-analytics-session ./internal/analytics/cmd/scc-analytics-session'
            );
        }

        $app = getenv('ANALYTICS_COMPILER_APP');
        if ($app === false || $app === '') {
            $app = dirname(self::artifactsPath()).'/input';
        }

        config(['analytics.compiler' => [
            'binary' => $binary,
            'app_path' => $app,
            'templates_path' => dirname(__DIR__, 3).'/templates',
            'backend' => 'laravel',
            'protocol_version' => '1',
            'timeout' => 10,
        ]]);
    }
}
