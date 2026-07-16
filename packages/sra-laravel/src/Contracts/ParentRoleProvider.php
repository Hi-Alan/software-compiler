<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

use SoftwareCompiler\SraLaravel\Support\ExplainPath;

/**
 * Provides parent-entity roles beyond explicit L2-E table edges (e.g. L2-D derived).
 */
interface ParentRoleProvider
{
    public function hasRole(mixed $user, mixed $parent, string $roleCode): bool;

    public function explainRole(mixed $user, mixed $parent, string $roleCode): ?ExplainPath;

    /**
     * @return string[] user ids
     */
    public function subjectsWithRole(mixed $parent, string $roleCode): array;
}
