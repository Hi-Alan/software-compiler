<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

/**
 * Resolves which abilities a data-role / stakeholder role_code grants on a model type.
 *
 * Appointment (who holds the role on a record) is orthogonal — see StakeholderResolver.
 */
interface RoleAbilityMatrix
{
    /**
     * @return array<string, bool> ability => allowed
     */
    public function abilitiesFor(string $modelClass, string $roleCode): array;
}
