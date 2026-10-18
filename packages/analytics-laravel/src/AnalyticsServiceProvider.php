<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel;

use Illuminate\Support\ServiceProvider;
use SoftwareCompiler\AnalyticsLaravel\Support\Artifacts;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SessionCompiler;
use SoftwareCompiler\SraLaravel\SraServiceProvider;

/**
 * Wires the analytics runtime into a host application.
 *
 * Composition, not reimplementation: row- and field-level authorization is
 * sra-laravel's (this provider pulls its provider in transitively).
 *
 * Two authorities provide a statement, and neither is PHP:
 *
 *   - the committed artifacts (`sql/<id>.<dialect>.sql`), read per request;
 *   - the released compiler program (SessionCompiler), asked per request for a
 *     session spec (D-36 #1).
 *
 * The wire is registered unconditionally: whether the session path is USABLE is
 * answered when it is called (CompilerUnavailableException, a 503), because a
 * host that never submits a spec must not fail to boot over a missing binary —
 * and a host that does submit one must get a refusal rather than a mystery.
 */
class AnalyticsServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        // The analytics runtime composes SRA authorization rather than
        // reimplementing it. Registering is idempotent for hosts that already
        // discovered sra-laravel through package discovery.
        $this->app->register(SraServiceProvider::class);

        // Not a singleton on purpose: D-36 #4 says the host reads the
        // projection artifacts at request time, and a host may legitimately
        // point analytics.artifacts_path at a different corpus at runtime.
        // Each resolution re-reads the committed files — four JSON documents
        // and the SQL directory — rather than caching a compile-time snapshot.
        $this->app->bind(QueryRunner::class, function ($app): QueryRunner {
            $config = (array) config('analytics');

            return new QueryRunner(
                artifacts: Artifacts::load((string) config('analytics.artifacts_path')),
                config: $config,
                compiler: new SessionCompiler((array) ($config['compiler'] ?? [])),
            );
        });
    }

    public function boot(): void
    {
        // Merge first: routes.php reads analytics.prefix at registration time.
        $this->mergeConfigFrom(__DIR__.'/../config/analytics.php', 'analytics');

        $this->loadRoutesFrom(__DIR__.'/../routes.php');
    }
}
