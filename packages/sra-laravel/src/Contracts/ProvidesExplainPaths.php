<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

use SoftwareCompiler\SraLaravel\Support\ExplainPath;

/**
 * Optional GrantSource capability for multi-path explain (e.g. L3-P + underlying L2-D).
 */
interface ProvidesExplainPaths
{
    /**
     * @return ExplainPath[]
     */
    public function explainPaths(mixed $user, string $ability, mixed $resource): array;
}
