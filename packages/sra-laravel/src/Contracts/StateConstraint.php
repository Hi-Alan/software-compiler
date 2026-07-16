<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

interface StateConstraint
{
    public function supports(string $ability, mixed $resource): bool;

    public function allows(string $ability, mixed $resource, ?array $attributes = null): bool;
}
