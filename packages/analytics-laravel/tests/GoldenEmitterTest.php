<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;

/**
 * The golden emitter (bin/golden-emit.php) — the tool the MySQL acceptance
 * gate consumes. The gate executes the emitter's literal statements through
 * the mysql CLI and compares against results.json, so if the emitter emitted
 * anything other than the statements the runtime would execute, the gate
 * would prove nothing about the committed SQL. This test runs the real binary
 * as a subprocess and pins its contract:
 *
 *   - every manifest query is emitted, in manifest order;
 *   - the recorded `sql` is the parameterized statement with the predicate
 *     holes no-op filled (the same fill the committed golden was generated
 *     with) — no `:scc_auth_` token survives;
 *   - `bindings` are exactly the tokens the statement references, resolved
 *     (windows against the base date, values from the manifest);
 *   - `literal_sql` is the same statement with every token replaced by its
 *     literal — nothing token-shaped is left for the mysql CLI to choke on;
 *   - a refusal (unknown dialect, unknown query) exits non-zero with an empty
 *     stdout, so the gate can never silently execute a partial emission.
 */
final class GoldenEmitterTest extends TestCase
{
    #[Test]
    public function emits_every_committed_query_for_the_mysql_dialect(): void
    {
        $emission = $this->emit(['--dialect=mysql']);

        $this->assertSame('mysql', $emission['dialect']);
        $this->assertSame('2026-01-01', $emission['base_date']);

        $manifest = json_decode((string) file_get_contents(self::artifactsPath().'/analytics.json'), true);
        $this->assertSame(
            array_map(static fn (array $query): string => (string) $query['id'], $manifest['queries']),
            array_column($emission['queries'], 'query'),
        );

        foreach ($emission['queries'] as $entry) {
            $this->assertArrayHasKey('sql', $entry);
            $this->assertArrayHasKey('bindings', $entry);
            $this->assertArrayHasKey('literal_sql', $entry);

            // The no-op fill the committed golden was generated with.
            $this->assertDoesNotMatchRegularExpression(
                '/:scc_auth_\d+/',
                $entry['sql'],
                $entry['query'].': a predicate token survived the no-op fill',
            );

            // The literal form the mysql CLI executes must carry no token at
            // all — the CLI would otherwise bind nothing and answer wrongly.
            $this->assertDoesNotMatchRegularExpression(
                '/:[a-zA-Z_][a-zA-Z0-9_]*/',
                $entry['literal_sql'],
                $entry['query'].': a named token survived literal substitution',
            );

            // The literal form is the parameterized form, literally filled.
            $this->assertSame(
                \SoftwareCompiler\AnalyticsLaravel\Support\SqlBindings::toLiteralSql($entry['sql'], $entry['bindings']),
                $entry['literal_sql'],
                $entry['query'].': literal_sql is not sql with its bindings substituted',
            );
        }
    }

    #[Test]
    public function window_and_value_params_resolve_in_the_emitted_bindings(): void
    {
        $emission = $this->emit(['--dialect=mysql']);

        $byQuery = [];
        foreach ($emission['queries'] as $entry) {
            $byQuery[$entry['query']] = $entry;
        }

        // The main-period window resolves against the base date (month anchor).
        $this->assertSame(['from' => '2026-01-01', 'to' => '2026-02-01'], $byQuery['visits_by_status']['bindings']);
        // The value param comes from the manifest, not from a window.
        $this->assertSame(
            ['p0' => 'done', 'from' => '2026-01-01', 'to' => '2026-02-01'],
            $byQuery['scoped_total']['bindings'],
        );
        // A day-anchored rolling window: 2026-01-01 minus 179 days.
        $this->assertSame('2025-07-06', $byQuery['visits_by_month']['bindings']['from']);
        $this->assertSame('2026-01-02', $byQuery['visits_by_month']['bindings']['to']);
    }

    #[Test]
    public function a_single_query_can_be_requested(): void
    {
        $emission = $this->emit(['--dialect=mysql', '--query=visits_by_status']);

        $this->assertSame(['visits_by_status'], array_column($emission['queries'], 'query'));
    }

    #[Test]
    public function a_refusal_exits_non_zero_with_no_output(): void
    {
        $artifacts = ['--artifacts='.self::artifactsPath()];

        // Unknown dialect: the emitter refuses before emitting anything, so a
        // gate consuming its stdout can never execute a partial emission.
        [$code, $stdout, $stderr] = $this->runEmitter(array_merge($artifacts, ['--dialect=postgres']));
        $this->assertSame(1, $code);
        $this->assertSame('', $stdout);
        $this->assertStringContainsString('postgres', $stderr);

        // Unknown query id.
        [$code, $stdout, $stderr] = $this->runEmitter(array_merge($artifacts, ['--dialect=mysql', '--query=nope']));
        $this->assertSame(1, $code);
        $this->assertSame('', $stdout);
        $this->assertStringContainsString('nope', $stderr);

        // Missing required option — a usage error, distinct from a refusal.
        [$code, $stdout, $stderr] = $this->runEmitter(['--dialect=mysql']);
        $this->assertSame(2, $code);
        $this->assertSame('', $stdout);
        $this->assertStringContainsString('--artifacts', $stderr);
    }

    /**
     * @param list<string> $args
     * @return array<string, mixed>
     */
    private function emit(array $args): array
    {
        [$code, $stdout, $stderr] = $this->runEmitter(array_merge(
            ['--artifacts='.self::artifactsPath(), '--base-date=2026-01-01'],
            $args,
        ));

        $this->assertSame(0, $code, 'emitter failed: '.$stderr);

        $decoded = json_decode($stdout, true);
        $this->assertIsArray($decoded, 'emitter stdout is not JSON: '.$stdout);

        return $decoded;
    }

    /**
     * @param list<string> $args
     * @return array{0: int, 1: string, 2: string}
     */
    private function runEmitter(array $args): array
    {
        $command = array_merge(
            [PHP_BINARY, dirname(__DIR__, 1).'/bin/golden-emit.php'],
            $args,
        );

        $process = proc_open(
            implode(' ', array_map(static fn (string $part): string => escapeshellarg($part), $command)),
            [1 => ['pipe', 'w'], 2 => ['pipe', 'w']],
            $pipes,
        );
        $this->assertIsResource($process, 'could not start the emitter');

        $stdout = (string) stream_get_contents($pipes[1]);
        $stderr = (string) stream_get_contents($pipes[2]);
        fclose($pipes[1]);
        fclose($pipes[2]);
        $code = proc_close($process);

        return [$code, $stdout, $stderr];
    }
}
