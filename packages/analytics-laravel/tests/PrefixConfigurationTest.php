<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;

/**
 * The route prefix is a host parameter (D-36: the endpoints are
 * `GET <prefix>/session-analytics/catalog` and `POST <prefix>/session-analytics/run`).
 * The prefix is read when routes are registered (boot), so configurability is
 * proven with a dedicated environment rather than a mid-test config change.
 */
final class PrefixConfigurationTest extends TestCase
{
    protected function defineEnvironment($app): void
    {
        parent::defineEnvironment($app);

        $app['config']->set('analytics.prefix', 'other-prefix');
    }

    #[Test]
    public function catalog_is_served_under_the_configured_prefix(): void
    {
        $this->getJson('/other-prefix/session-analytics/catalog')->assertOk();
        $this->getJson('/analytics-test/session-analytics/catalog')->assertNotFound();
    }

    #[Test]
    public function run_is_served_under_the_configured_prefix(): void
    {
        $this->postJson('/other-prefix/session-analytics/run', ['query' => 'visits_by_status'])->assertOk();
        $this->postJson('/analytics-test/session-analytics/run', ['query' => 'visits_by_status'])->assertNotFound();
    }
}
