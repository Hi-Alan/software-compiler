<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Support\Facades\Schema;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Contracts\ParentRoleProvider;
use SoftwareCompiler\SraLaravel\Contracts\ProvidesExplainPaths;
use SoftwareCompiler\SraLaravel\Contracts\StakeholderResolver;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * L3-P: role on parent entity propagates ability on child.
 *
 * @phpstan-type PropagationRule array{
 *   from_entity: class-string,
 *   from_role: string,
 *   to_entity: class-string,
 *   ability: string,
 *   parent_id_field: string
 * }
 */
final class PropagationGrantSource implements GrantSource, ProvidesExplainPaths
{
    /**
     * @param  PropagationRule[]  $rules
     * @param  ParentRoleProvider[]  $parentRoleProviders
     * @param  (Closure(string, string): mixed)|null  $resolveParent  (entityClass, id) → parent resource
     */
    public function __construct(
        private readonly array $rules,
        private readonly StakeholderResolver $resolver,
        private readonly string $stakeholderTable = 'sra_stakeholders',
        private readonly array $parentRoleProviders = [],
        private readonly ?Closure $resolveParent = null,
    ) {}

    public function name(): string
    {
        return 'l3p';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->matchingRules($ability, $resource) !== [];
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->explainPaths($user, $ability, $resource) !== [];
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        $paths = $this->explainPaths($user, $ability, $resource);

        return $paths[0] ?? null;
    }

    public function explainPaths(mixed $user, string $ability, mixed $resource): array
    {
        foreach ($this->matchingRules($ability, $resource) as $rule) {
            $parentId = $this->parentId($resource, $rule['parent_id_field']);
            if ($parentId === null) {
                continue;
            }

            $parent = $this->resolveParentEntity($rule['from_entity'], $parentId);
            $paths = $this->rolePaths($user, $parent, $rule['from_entity'], $parentId, $rule['from_role']);

            if ($paths !== []) {
                $l3p = new ExplainPath(
                    path: ReasonCode::L3p,
                    roleCode: $rule['from_role'],
                    description: class_basename($rule['from_entity']).'.'.$rule['from_role'],
                );

                return array_merge([$l3p], $paths);
            }
        }

        return [];
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        $categories = [];

        foreach ($this->rules as $rule) {
            if (! $this->ruleMatchesAbility($rule, $ability)) {
                continue;
            }

            if (! $this->targetsEntity($target, $rule['to_entity'])) {
                continue;
            }

            $categories[] = new SubjectCategory(
                path: ReasonCode::L3p,
                roleCode: $rule['from_role'],
                description: class_basename($rule['from_entity']).'.'.$rule['from_role'],
            );
        }

        return $categories;
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        return ! $this->isTypeLevel($target) && $this->matchingRules($ability, $target) !== [];
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        if ($this->isTypeLevel($target)) {
            return null;
        }

        $users = [];

        foreach ($this->matchingRules($ability, $target) as $rule) {
            $parentId = $this->parentId($target, $rule['parent_id_field']);
            if ($parentId === null) {
                continue;
            }

            $parent = $this->resolveParentEntity($rule['from_entity'], $parentId);

            $users = array_merge(
                $users,
                Stakeholder::query()
                    ->from($this->stakeholderTable)
                    ->where('entity_type', $rule['from_entity'])
                    ->where('entity_id', $parentId)
                    ->where('role_code', $rule['from_role'])
                    ->where('subject_type', SubjectType::User->value)
                    ->pluck('subject_id')
                    ->map(fn ($id) => (string) $id)
                    ->all()
            );

            if ($parent !== null) {
                foreach ($this->parentRoleProviders as $provider) {
                    $users = array_merge($users, $provider->subjectsWithRole($parent, $rule['from_role']));
                }
            }
        }

        return array_values(array_unique($users));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        $rules = array_values(array_filter(
            $this->rules,
            fn (array $rule) => $this->ruleMatchesAbility($rule, $ability)
        ));

        if ($rules === []) {
            return null;
        }

        $userId = $this->userId($user);
        $table = $this->stakeholderTable;

        return function (Builder $query) use ($userId, $rules, $table) {
            $modelClass = $query->getModel()::class;
            $applied = false;

            foreach ($rules as $rule) {
                if ($rule['to_entity'] !== $modelClass) {
                    continue;
                }

                $qualifiedParent = $query->getModel()->getTable().'.'.$rule['parent_id_field'];
                $fromEntity = $rule['from_entity'];
                $fromRole = $rule['from_role'];

                $query->orWhereExists(function ($sub) use ($userId, $table, $fromEntity, $fromRole, $qualifiedParent) {
                    $sub->selectRaw('1')
                        ->from($table)
                        ->whereColumn("{$table}.entity_id", $qualifiedParent)
                        ->where("{$table}.entity_type", $fromEntity)
                        ->where("{$table}.role_code", $fromRole)
                        ->where("{$table}.subject_type", SubjectType::User->value)
                        ->where("{$table}.subject_id", $userId);
                });
                $applied = true;
            }

            if (! $applied) {
                $query->whereRaw('0 = 1');
            }
        };
    }

    /**
     * @return ExplainPath[] underlying L2 paths (without L3-P wrapper)
     */
    private function rolePaths(
        mixed $user,
        mixed $parent,
        string $entityType,
        string $entityId,
        string $role,
    ): array {
        $paths = [];

        if ($this->userHasTableRole($user, $entityType, $entityId, $role)) {
            $paths[] = new ExplainPath(
                path: ReasonCode::L2eUser,
                roleCode: $role,
                description: 'explicit stakeholder on parent',
            );
        }

        if ($parent !== null) {
            foreach ($this->parentRoleProviders as $provider) {
                if ($provider->hasRole($user, $parent, $role)) {
                    $derived = $provider->explainRole($user, $parent, $role);
                    if ($derived !== null) {
                        $paths[] = $derived;
                    }
                }
            }
        }

        return $paths;
    }

    private function resolveParentEntity(string $entityClass, string $id): mixed
    {
        if ($this->resolveParent !== null) {
            return ($this->resolveParent)($entityClass, $id);
        }

        return null;
    }

    private function userHasTableRole(mixed $user, string $entityType, string $entityId, string $role): bool
    {
        if (! Schema::hasTable($this->stakeholderTable)) {
            return false;
        }

        return Stakeholder::query()
            ->from($this->stakeholderTable)
            ->where('entity_type', $entityType)
            ->where('entity_id', $entityId)
            ->where('role_code', $role)
            ->where('subject_type', SubjectType::User->value)
            ->where('subject_id', $this->userId($user))
            ->exists();
    }

    /**
     * @param  PropagationRule  $rule
     */
    private function ruleMatchesAbility(array $rule, string $ability): bool
    {
        if ($ability === 'visible') {
            return in_array($rule['ability'], ['read', 'view', 'visible'], true);
        }

        return $rule['ability'] === $ability;
    }

    /**
     * @return PropagationRule[]
     */
    private function matchingRules(string $ability, mixed $resource): array
    {
        $matched = [];

        foreach ($this->rules as $rule) {
            if ($rule['ability'] !== $ability) {
                continue;
            }

            if (! $this->targetsEntity($resource, $rule['to_entity'])) {
                continue;
            }

            $matched[] = $rule;
        }

        return $matched;
    }

    private function targetsEntity(mixed $resource, string $entityClass): bool
    {
        if (is_string($resource)) {
            return $resource === $entityClass;
        }

        return is_object($resource) && $resource::class === $entityClass;
    }

    private function parentId(mixed $resource, string $field): ?string
    {
        if (! is_object($resource)) {
            return null;
        }

        $value = $resource->{$field} ?? null;

        return $value === null ? null : (string) $value;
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
