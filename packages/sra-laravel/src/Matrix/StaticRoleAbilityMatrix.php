<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Matrix;

use SoftwareCompiler\SraLaravel\Contracts\RoleAbilityMatrix;

/**
 * Fixed role => ability map (AuthzCompiler admin:off / legacy DataRoleGrantSource arrays).
 */
final class StaticRoleAbilityMatrix implements RoleAbilityMatrix
{
    /**
     * @param  array<string, array<string, bool>>  $byRole  role => ability => true
     */
    public function __construct(
        private readonly array $byRole,
    ) {}

    public function abilitiesFor(string $modelClass, string $roleCode): array
    {
        return $this->byRole[$roleCode] ?? [];
    }
}
