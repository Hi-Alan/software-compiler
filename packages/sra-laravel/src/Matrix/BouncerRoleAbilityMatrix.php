<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Matrix;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\RoleAbilityMatrix;

/**
 * Reads abilities from Bouncer template roles (or any host callback).
 *
 * Default role name: {class_basename(Model)}--{role_code} (realsee-compatible).
 * Does not assign users to these roles — only the ability matrix lives in Bouncer.
 */
final class BouncerRoleAbilityMatrix implements RoleAbilityMatrix
{
    /**
     * @param  Closure(string): list<string>  $bouncerRoleAbilities  role name → ability names
     * @param  (Closure(string, string): string)|null  $roleName  (modelClass, roleCode) → Bouncer role name
     */
    public function __construct(
        private readonly Closure $bouncerRoleAbilities,
        private readonly ?Closure $roleName = null,
    ) {}

    public function abilitiesFor(string $modelClass, string $roleCode): array
    {
        $name = $this->resolveRoleName($modelClass, $roleCode);
        $abilities = ($this->bouncerRoleAbilities)($name);

        return array_fill_keys(array_map('strval', $abilities), true);
    }

    public function resolveRoleName(string $modelClass, string $roleCode): string
    {
        if ($this->roleName !== null) {
            return ($this->roleName)($modelClass, $roleCode);
        }

        return class_basename($modelClass).'--'.$roleCode;
    }
}
