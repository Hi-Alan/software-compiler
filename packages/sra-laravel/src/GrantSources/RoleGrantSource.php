<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * L1 RBAC grant source — role × ability matrix with optional scope predicate.
 *
 * Serves as the Bouncer adapter surface for Phase 0; production apps may wrap Silber\Bouncer.
 */
final class RoleGrantSource implements GrantSource
{
    /**
     * @param  array<string, array<string, bool>>  $roleAbilities  role => ability => allowed
     * @param  (Closure(mixed, mixed): string[])|null  $userRoles
     * @param  (Closure(mixed, mixed): bool)|null  $scopePredicate
     * @param  bool  $boundedForTypeLevelSubjects  false for tenant-wide roles (R6 hard reject)
     */
    public function __construct(
        private readonly array $roleAbilities,
        private readonly ?Closure $userRoles = null,
        private readonly ?Closure $scopePredicate = null,
        private readonly bool $boundedForTypeLevelSubjects = true,
        private readonly ?string $tenantAdminRole = 'tenant-admin',
    ) {}

    public function name(): string
    {
        return 'l1';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->matchingRoles($user, $resource, $ability) !== [];
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->matchingRoles($user, $resource, $ability) !== [];
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        $roles = $this->matchingRoles($user, $resource, $ability);

        if ($roles === []) {
            return null;
        }

        return new ExplainPath(
            path: ReasonCode::L1,
            l1Role: $roles[0],
        );
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        $categories = [];

        foreach ($this->roleAbilities as $role => $abilities) {
            if (! ($abilities[$ability] ?? false)) {
                continue;
            }

            $categories[] = new SubjectCategory(
                path: ReasonCode::L1,
                l1Role: $role,
                description: $role === $this->tenantAdminRole
                    ? 'tenant-wide (unbounded for type-level subjects)'
                    : "role {$role}",
            );
        }

        return $categories;
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        if ($this->isTypeLevel($target) && ! $this->boundedForTypeLevelSubjects) {
            return false;
        }

        return $this->compileSubjects($ability, $target) !== null;
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        if ($this->isTypeLevel($target) && ! $this->boundedForTypeLevelSubjects) {
            return null;
        }

        if (! is_callable($this->userRoles)) {
            return [];
        }

        $users = [];
        foreach (($this->userRoles)('__enumerate__', $target) as $userId => $roles) {
            foreach ($roles as $role) {
                if ($this->roleAbilities[$role][$ability] ?? false) {
                    $users[] = $userId;
                    break;
                }
            }
        }

        return array_values(array_unique($users));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        return null;
    }

    /**
     * @return string[]
     */
    private function matchingRoles(mixed $user, mixed $resource, string $ability): array
    {
        $roles = $this->resolveRoles($user, $resource);
        $matched = [];

        foreach ($roles as $role) {
            if ($this->roleAbilities[$role][$ability] ?? false) {
                if ($this->scopePredicate !== null && ! ($this->scopePredicate)($user, $resource)) {
                    continue;
                }
                $matched[] = $role;
            }
        }

        return $matched;
    }

    /**
     * @return string[]
     */
    private function resolveRoles(mixed $user, mixed $resource): array
    {
        if ($this->userRoles === null) {
            return is_object($user) && property_exists($user, 'roles')
                ? (array) $user->roles
                : [];
        }

        return ($this->userRoles)($user, $resource);
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
