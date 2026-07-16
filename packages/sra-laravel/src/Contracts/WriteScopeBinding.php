<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

/**
 * Write-Scope Binding — constrains proposed attributes on create/update (Phase 4).
 * May only tighten authorization; never expand grants.
 */
interface WriteScopeBinding
{
    public function supports(string $ability, mixed $resource): bool;

    public function allows(mixed $user, string $ability, mixed $resource, ?array $attributes = null): bool;
}
