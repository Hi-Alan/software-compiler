<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Gate;

use Illuminate\Support\Facades\Gate;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;

/**
 * Registers SRA as a Gate::before callback so Policies can compose rather than inherit a god-base.
 */
final class SraGate
{
    public static function registerBefore(Authorizer $authorizer): void
    {
        Gate::before(function (mixed $user, string $ability, array $arguments) use ($authorizer) {
            if ($user === null || $arguments === []) {
                return null;
            }

            $resource = $arguments[0];
            $attributes = $arguments[1] ?? null;

            if (! is_object($resource) && ! is_string($resource)) {
                return null;
            }

            $attrs = is_array($attributes) ? $attributes : null;

            return $authorizer->check($user, $ability, $resource, $attrs) ?: null;
        });
    }
}
