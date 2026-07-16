<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

/**
 * Write-Scope Binding — constrains proposed attributes on create/update (Phase 4).
 */
interface WriteScopeBinding
{
    public function supports(string $ability, mixed $resource): bool;

    public function allows(string $ability, mixed $resource, ?array $attributes = null): bool;
}
