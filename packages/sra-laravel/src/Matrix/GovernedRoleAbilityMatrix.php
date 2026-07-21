<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Matrix;

use SoftwareCompiler\SraLaravel\Contracts\RoleAbilityMatrix;

/**
 * Per-role governance: floor ∪ admin (optional) clamped to ceiling.
 *
 * @phpstan-type RoleGovernance array{
 *   admin: 'off'|'overlay',
 *   floor: list<string>,
 *   recommend: list<string>,
 *   ceiling: list<string>|null
 * }
 */
final class GovernedRoleAbilityMatrix implements RoleAbilityMatrix
{
    /**
     * @param  array<string, RoleGovernance>  $governance  role_code => meta
     */
    public function __construct(
        private readonly string $modelClass,
        private readonly array $governance,
        private readonly ?RoleAbilityMatrix $adminMatrix = null,
    ) {}

    public function abilitiesFor(string $modelClass, string $roleCode): array
    {
        $meta = $this->governance[$roleCode] ?? null;
        if ($meta === null) {
            return [];
        }

        $floor = array_fill_keys($meta['floor'], true);

        if ($meta['admin'] === 'off') {
            return $this->clamp($floor, $meta['ceiling']);
        }

        $admin = $this->adminMatrix?->abilitiesFor($this->modelClass, $roleCode) ?? [];

        if ($admin === []) {
            $base = array_fill_keys($meta['recommend'] !== [] ? $meta['recommend'] : $meta['floor'], true);
        } else {
            $base = $floor + $admin;
        }

        return $this->clamp($base, $meta['ceiling']);
    }

    /**
     * @param  array<string, bool>  $abilities
     * @param  list<string>|null  $ceiling
     * @return array<string, bool>
     */
    private function clamp(array $abilities, ?array $ceiling): array
    {
        if ($ceiling === null) {
            return $abilities;
        }

        $allowed = array_fill_keys($ceiling, true);
        $out = [];
        foreach ($abilities as $ability => $ok) {
            if ($ok && isset($allowed[$ability])) {
                $out[$ability] = true;
            }
        }

        return $out;
    }
}
