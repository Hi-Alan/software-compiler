<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * L1 org-scope: resource.department_id ∈ user.managed_orgs.
 */
final class OrgScopeGrantSource implements GrantSource
{
    /**
     * @param  array<string, bool>  $abilities
     * @param  (Closure(mixed): string[])|null  $managedOrgs
     * @param  (Closure(string): string[])|null  $orgMembers  org id → user ids (R6 instance subjects)
     */
    public function __construct(
        private readonly array $abilities,
        private readonly string $departmentColumn = 'department_id',
        private readonly ?Closure $managedOrgs = null,
        private readonly string $l1Role = 'org_scope',
        private readonly ?Closure $orgMembers = null,
    ) {}

    public function name(): string
    {
        return 'l1_org_scope';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->check($user, $ability, $resource);
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        if (! $this->abilityAllowed($ability)) {
            return false;
        }

        $dept = $this->readField($resource, $this->departmentColumn);
        $orgs = $this->resolveManagedOrgs($user);

        return $dept !== null && in_array((string) $dept, $orgs, true);
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        if (! $this->check($user, $ability, $resource)) {
            return null;
        }

        return new ExplainPath(
            path: ReasonCode::L1,
            l1Role: $this->l1Role,
            description: 'org_scope via '.$this->departmentColumn,
        );
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        if (! $this->abilityAllowed($ability)) {
            return [];
        }

        return [
            new SubjectCategory(
                path: ReasonCode::L1,
                l1Role: $this->l1Role,
                description: 'org_scope',
            ),
        ];
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        if ($this->isTypeLevel($target)) {
            return false;
        }

        return $this->orgMembers !== null && $this->abilityAllowed($ability);
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        if ($this->isTypeLevel($target) || $this->orgMembers === null || ! $this->abilityAllowed($ability)) {
            return null;
        }

        $dept = $this->readField($target, $this->departmentColumn);

        if ($dept === null) {
            return [];
        }

        return array_map('strval', ($this->orgMembers)((string) $dept));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        if (! $this->abilityAllowed($ability)) {
            return null;
        }

        $orgs = $this->resolveManagedOrgs($user);

        if ($orgs === []) {
            return null;
        }

        $column = $this->departmentColumn;

        return function (Builder $query) use ($column, $orgs) {
            $query->whereIn($column, $orgs);
        };
    }

    private function abilityAllowed(string $ability): bool
    {
        if ($ability === 'visible') {
            return ($this->abilities['read'] ?? false)
                || ($this->abilities['view'] ?? false)
                || ($this->abilities['visible'] ?? false)
                || ($this->abilities['*'] ?? false);
        }

        return $this->abilities[$ability] ?? false;
    }

    /**
     * @return string[]
     */
    private function resolveManagedOrgs(mixed $user): array
    {
        if ($this->managedOrgs !== null) {
            return array_map('strval', ($this->managedOrgs)($user));
        }

        if (is_object($user) && property_exists($user, 'managed_orgs')) {
            return array_map('strval', (array) $user->managed_orgs);
        }

        return [];
    }

    private function readField(mixed $resource, string $field): mixed
    {
        if (is_array($resource)) {
            return $resource[$field] ?? null;
        }

        if (is_object($resource)) {
            return $resource->{$field} ?? null;
        }

        return null;
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
