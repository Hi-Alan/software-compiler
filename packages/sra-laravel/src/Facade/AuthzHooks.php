<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Facade;

use Closure;

/**
 * Host-specific callbacks for AuthzCompiler (orgs, roles, parent lookup, @fn).
 */
final class AuthzHooks
{
    /**
     * @param  (Closure(mixed): string[])|null  $managedOrgs
     * @param  (Closure(mixed, mixed): string[])|null  $userRoles
     * @param  (Closure(string, string): mixed)|null  $resolveParent  (entityClass, id) → parent
     * @param  array<string, Closure>  $callables  named @fn for state constraints
     */
    public function __construct(
        private readonly ?Closure $managedOrgs = null,
        private readonly ?Closure $userRoles = null,
        private readonly ?Closure $resolveParent = null,
        private readonly array $callables = [],
    ) {}

    /**
     * @return string[]
     */
    public function managedOrgs(mixed $user): array
    {
        if ($this->managedOrgs === null) {
            if (is_object($user) && property_exists($user, 'managed_orgs') && is_array($user->managed_orgs)) {
                return array_map('strval', $user->managed_orgs);
            }

            return [];
        }

        return array_map('strval', ($this->managedOrgs)($user));
    }

    /**
     * @return string[]
     */
    public function userRoles(mixed $user, mixed $resource = null): array
    {
        if ($this->userRoles === null) {
            if (is_object($user) && property_exists($user, 'roles') && is_array($user->roles)) {
                return array_map('strval', $user->roles);
            }

            return [];
        }

        return array_map('strval', ($this->userRoles)($user, $resource));
    }

    public function resolveParent(string $entityClass, string $id): mixed
    {
        if ($this->resolveParent === null) {
            return null;
        }

        return ($this->resolveParent)($entityClass, $id);
    }

    public function callable(string $name): ?Closure
    {
        return $this->callables[$name] ?? null;
    }
}
