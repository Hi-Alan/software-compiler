<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Tests;

use Orchestra\Testbench\TestCase as Orchestra;
use SoftwareCompiler\SraLaravel\SraServiceProvider;

abstract class TestCase extends Orchestra
{
    protected function getPackageProviders($app): array
    {
        return [SraServiceProvider::class];
    }

    protected function defineEnvironment($app): void
    {
        $app['config']->set('database.default', 'testing');
        $app['config']->set('database.connections.testing', [
            'driver' => 'sqlite',
            'database' => ':memory:',
            'prefix' => '',
        ]);
    }
}
