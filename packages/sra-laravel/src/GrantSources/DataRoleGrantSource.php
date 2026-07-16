<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Contracts\StakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * L2-E grants from dataRoles fixed slots (scalar / array fields on the model).
 */
final class DataRoleGrantSource implements GrantSource
{
    /**
     * @param  array<string, array<string, bool>>  $roleAbilities  role => ability => allowed
     */
    public function __construct(
        private readonly StakeholderResolver $resolver,
        private readonly array $roleAbilities,
    ) {}

    public function name(): string
    {
        return 'l2e_data_roles';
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
            path: ReasonCode::L2eUser,
            roleCode: $roles[0],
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
                path: ReasonCode::L2eUser,
                roleCode: $role,
                description: "dataRoles slot {$role}",
            );
        }

        return $categories;
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        return ! $this->isTypeLevel($target);
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        if ($this->isTypeLevel($target)) {
            return null;
        }

        $users = [];

        foreach ($this->roleAbilities as $role => $abilities) {
            if (! ($abilities[$ability] ?? false)) {
                continue;
            }

            $users = array_merge($users, $this->resolver->subjects($target, $role));
        }

        return array_values(array_unique($users));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        $userId = $this->userId($user);
        $clauses = [];

        foreach ($this->roleAbilities as $role => $abilities) {
            if (! $this->roleGrantsAbility($abilities, $ability)) {
                continue;
            }

            $slot = $this->resolver->slots()[$role] ?? null;
            if ($slot === null) {
                continue;
            }

            $clauses[] = $slot;
        }

        if ($clauses === []) {
            return null;
        }

        return function (Builder $query) use ($userId, $clauses) {
            foreach ($clauses as $slot) {
                $field = $slot['field'];
                $type = $slot['type'];

                if ($type === 'array' || $type === 'json') {
                    $query->orWhereJsonContains($field, $userId);
                } else {
                    $query->orWhere($field, $userId);
                }
            }
        };
    }

    /**
     * @param  array<string, bool>  $abilities
     */
    private function roleGrantsAbility(array $abilities, string $ability): bool
    {
        if ($ability === 'visible') {
            return ($abilities['read'] ?? false)
                || ($abilities['view'] ?? false)
                || ($abilities['visible'] ?? false)
                || ($abilities['*'] ?? false);
        }

        return $abilities[$ability] ?? false;
    }

    /**
     * @return string[]
     */
    private function matchingRoles(mixed $user, mixed $resource, string $ability): array
    {
        $matched = [];

        foreach ($this->resolver->rolesOn($user, $resource) as $role) {
            if ($this->roleAbilities[$role][$ability] ?? false) {
                $matched[] = $role;
            }
        }

        return $matched;
    }

    private function userId(mixed $user): string
    {
        if (is_object($user) && property_exists($user, 'id')) {
            return (string) $user->id;
        }

        return (string) $user;
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
