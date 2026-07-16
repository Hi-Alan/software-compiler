<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel;

use Illuminate\Support\ServiceProvider;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;
use SoftwareCompiler\SraLaravel\Policy\AbilityRegistry;

class SraServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->app->singleton(AbilityRegistry::class);

        $this->app->singleton(Authorizer::class, function ($app) {
            return new SraAuthorizer(
                stateConstraints: config('sra.state_constraints', []),
                grantSources: config('sra.grant_sources', []),
                writeScopeBindings: config('sra.write_scope_bindings', []),
                registeredAbilities: $app->make(AbilityRegistry::class)->abilities(),
                subjectListableAbilities: $app->make(AbilityRegistry::class)->subjectListableAbilities(),
            );
        });

        $this->app->alias(Authorizer::class, 'sra');
    }

    public function boot(): void
    {
        $this->mergeConfigFrom(__DIR__.'/../config/sra.php', 'sra');
    }
}
