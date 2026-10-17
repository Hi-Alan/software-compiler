<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel;

use Illuminate\Support\ServiceProvider;
use SoftwareCompiler\AnalyticsLaravel\Support\Artifacts;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\SraLaravel\SraServiceProvider;

/**
 * Wires the analytics runtime into a host application.
 *
 * Composition, not reimplementation: row- and field-level authorization is
 * sra-laravel's (this provider pulls its provider in transitively), and the
 * analytics runtime never re-runs the compiler — it reads the committed
 * artifacts at request time (D-36 #4).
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
            return new QueryRunner(
                artifacts: Artifacts::load((string) config('analytics.artifacts_path')),
                config: (array) config('analytics'),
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
