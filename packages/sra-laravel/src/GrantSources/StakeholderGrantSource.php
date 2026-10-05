<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Contracts\StakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * L2-E grants from stakeholder table edges (user + org).
 *
 * User edges grant check/list immediately. Org edges appear in subjectCategories /
 * explain metadata; user expansion via org matrix is Phase 4 (L2-D).
 */
final class StakeholderGrantSource implements GrantSource
{
    /**
     * @param  array<string, array<string, bool>>  $roleAbilities
     * @param  string[]  $roleDictionary  optional known role codes for describeSubjects at type level
     */
    public function __construct(
        private readonly StakeholderResolver $resolver,
        private readonly array $roleAbilities,
        private readonly array $roleDictionary = [],
        private readonly string $stakeholderTable = 'sra_stakeholders',
    ) {}

    public function name(): string
    {
        return 'l2e_stakeholder_table';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->matchingUserRoles($user, $resource, $ability) !== [];
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->matchingUserRoles($user, $resource, $ability) !== [];
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        $roles = $this->matchingUserRoles($user, $resource, $ability);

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
        $roles = $this->rolesForAbility($ability);

        if ($this->isTypeLevel($target)) {
            foreach ($roles as $role) {
                $subjectTypes = $this->dictionarySubjectTypes($role);
                foreach ($subjectTypes as $type) {
                    $categories[] = new SubjectCategory(
                        path: $type === SubjectType::Org ? ReasonCode::L2eOrg : ReasonCode::L2eUser,
                        roleCode: $role,
                        description: "stakeholder role {$role} ({$type->value})",
                    );
                }
            }

            return $categories;
        }

        $userRoles = [];
        $orgRoles = $this->resolver->orgRolesOn($target);

        foreach ($roles as $role) {
            $users = $this->resolver->subjects($target, $role, SubjectType::User);
            if ($users !== []) {
                $userRoles[$role] = true;
            }
        }

        foreach (array_keys($userRoles) as $role) {
            $categories[] = new SubjectCategory(
                path: ReasonCode::L2eUser,
                roleCode: $role,
                description: 'explicit user stakeholders',
            );
        }

        foreach ($orgRoles as $role) {
            if (! in_array($role, $roles, true)) {
                continue;
            }
            $categories[] = new SubjectCategory(
                path: ReasonCode::L2eOrg,
                roleCode: $role,
                orgRel: $role,
                description: 'explicit org stakeholder edge (user expansion Phase 4)',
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

        foreach ($this->rolesForAbility($ability) as $role) {
            $users = array_merge(
                $users,
                $this->resolver->subjects($target, $role, SubjectType::User)
            );
        }

        return array_values(array_unique($users));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        $roles = $this->rolesForAbility($ability === 'visible' ? null : $ability);

        if ($ability === 'visible') {
            $roles = array_values(array_filter(
                array_keys($this->roleAbilities),
                fn (string $role) => $this->roleGrantsVisible($this->roleAbilities[$role] ?? [])
            ));
        }

        if ($roles === []) {
            return null;
        }

        $userId = $this->userId($user);
        $table = $this->stakeholderTable;

        return function (Builder $query) use ($userId, $roles, $table) {
            $model = $query->getModel();
            $entityType = $model::class;
            $keyName = $model->getQualifiedKeyName();

            $query->whereExists(function ($sub) use ($userId, $roles, $table, $entityType, $keyName) {
                $sub->selectRaw('1')
                    ->from($table)
                    ->whereColumn("{$table}.entity_id", $keyName)
                    ->where("{$table}.entity_type", $entityType)
                    ->where("{$table}.subject_type", SubjectType::User->value)
                    ->where("{$table}.subject_id", $userId)
                    ->whereIn("{$table}.role_code", $roles);
            });
        };
    }

    /**
     * @return string[]
     */
    private function matchingUserRoles(mixed $user, mixed $resource, string $ability): array
    {
        $matched = [];

        foreach ($this->resolver->rolesOn($user, $resource) as $role) {
            if ($this->roleAbilities[$role][$ability] ?? false) {
                $matched[] = $role;
            }
        }

        return $matched;
    }

    /**
     * @return string[]
     */
    private function rolesForAbility(?string $ability): array
    {
        if ($ability === null) {
            return array_keys($this->roleAbilities);
        }

        $roles = [];

        foreach ($this->roleAbilities as $role => $abilities) {
            if ($abilities[$ability] ?? false) {
                $roles[] = $role;
            }
        }

        return $roles;
    }

    /**
     * @param  array<string, bool>  $abilities
     */
    private function roleGrantsVisible(array $abilities): bool
    {
        return ($abilities['read'] ?? false)
            || ($abilities['view'] ?? false)
            || ($abilities['visible'] ?? false)
            || ($abilities['*'] ?? false);
    }

    /**
     * @return SubjectType[]
     */
    private function dictionarySubjectTypes(string $role): array
    {
        // Convention: *_dept roles are org edges; others default to user (+ org if in dictionary hint)
        if (str_ends_with($role, '_dept') || str_contains($role, '_dept_')) {
            return [SubjectType::Org];
        }

        if ($this->roleDictionary !== [] && ! in_array($role, $this->roleDictionary, true)) {
            return [SubjectType::User];
        }

        return [SubjectType::User];
    }

    private function userId(mixed $user): string
    {
        if (is_object($user)) {
            return SubjectAttribute::value($user, 'id') ?? '';
        }

        return (string) $user;
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
