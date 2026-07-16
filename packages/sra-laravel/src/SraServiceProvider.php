<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel;

use Illuminate\Support\ServiceProvider;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;
use SoftwareCompiler\SraLaravel\Gate\SraGate;
use SoftwareCompiler\SraLaravel\Policy\AbilityRegistry;

class SraServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->app->singleton(AbilityRegistry::class);

        $this->app->singleton(Authorizer::class, function ($app) {
            $registry = $app->make(AbilityRegistry::class);

            return new SraAuthorizer(
                stateConstraints: config('sra.state_constraints', []),
                grantSources: config('sra.grant_sources', []),
                writeScopeBindings: config('sra.write_scope_bindings', []),
                registeredAbilities: $registry->abilities(),
                subjectListableAbilities: $registry->subjectListableAbilities(),
                listableAbilities: $registry->listableAbilities(),
            );
        });

        $this->app->alias(Authorizer::class, 'sra');
    }

    public function boot(): void
    {
        $this->mergeConfigFrom(__DIR__.'/../config/sra.php', 'sra');

        $this->loadMigrationsFrom(__DIR__.'/../database/migrations');

        if (config('sra.register_gate_before', false)) {
            SraGate::registerBefore($this->app->make(Authorizer::class));
        }
    }
}
