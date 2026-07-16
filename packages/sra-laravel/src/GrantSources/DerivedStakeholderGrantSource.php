<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Contracts\ParentRoleProvider;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * L2-D: derived stakeholder rules (R4). Roles are computed, not stored per entity.
 *
 * @phpstan-type DerivedRule array{
 *   id: string,
 *   entity: class-string,
 *   virtual_role: string,
 *   abilities: array<string, bool>,
 *   match: Closure(mixed, mixed): bool,
 *   subjects: Closure(mixed): string[]
 * }
 */
final class DerivedStakeholderGrantSource implements GrantSource, ParentRoleProvider
{
    /**
     * @param  DerivedRule[]  $rules
     */
    public function __construct(
        private readonly array $rules,
    ) {}

    public function name(): string
    {
        return 'l2d';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->matchingRules($user, $resource, $ability) !== [];
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->matchingRules($user, $resource, $ability) !== [];
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        $matched = $this->matchingRules($user, $resource, $ability);

        if ($matched === []) {
            return null;
        }

        $rule = $matched[0];

        return new ExplainPath(
            path: ReasonCode::L2d,
            roleCode: $rule['virtual_role'],
            ruleId: $rule['id'],
            description: 'derived stakeholder',
        );
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        $categories = [];

        foreach ($this->rules as $rule) {
            if (! $this->targetsEntity($target, $rule['entity'])) {
                continue;
            }

            if ($ability !== 'visible' && ! ($rule['abilities'][$ability] ?? false)) {
                // Still describe rule for type-level when ability matches virtual role grants
                if (! ($rule['abilities'][$ability] ?? false)) {
                    continue;
                }
            }

            if ($ability === 'visible' && ! $this->grantsVisible($rule['abilities'])) {
                continue;
            }

            $categories[] = new SubjectCategory(
                path: ReasonCode::L2d,
                roleCode: $rule['virtual_role'],
                ruleId: $rule['id'],
                description: 'derived rule '.$rule['id'],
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

        foreach ($this->rules as $rule) {
            if (! $this->targetsEntity($target, $rule['entity'])) {
                continue;
            }

            if (! ($rule['abilities'][$ability] ?? false) && $ability !== 'visible') {
                continue;
            }

            if ($ability === 'visible' && ! $this->grantsVisible($rule['abilities'])) {
                continue;
            }

            $users = array_merge($users, array_map('strval', ($rule['subjects'])($target)));
        }

        return array_values(array_unique($users));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        // Derived list compilation is host-specific; Phase 4 requires instance check/R6 first.
        return null;
    }

    public function hasRole(mixed $user, mixed $parent, string $roleCode): bool
    {
        foreach ($this->rules as $rule) {
            if ($rule['virtual_role'] !== $roleCode) {
                continue;
            }

            if (! $this->targetsEntity($parent, $rule['entity'])) {
                continue;
            }

            if (($rule['match'])($user, $parent)) {
                return true;
            }
        }

        return false;
    }

    public function explainRole(mixed $user, mixed $parent, string $roleCode): ?ExplainPath
    {
        foreach ($this->rules as $rule) {
            if ($rule['virtual_role'] !== $roleCode) {
                continue;
            }

            if (! $this->targetsEntity($parent, $rule['entity'])) {
                continue;
            }

            if (($rule['match'])($user, $parent)) {
                return new ExplainPath(
                    path: ReasonCode::L2d,
                    roleCode: $roleCode,
                    ruleId: $rule['id'],
                    description: 'derived stakeholder',
                );
            }
        }

        return null;
    }

    public function subjectsWithRole(mixed $parent, string $roleCode): array
    {
        $users = [];

        foreach ($this->rules as $rule) {
            if ($rule['virtual_role'] !== $roleCode) {
                continue;
            }

            if (! $this->targetsEntity($parent, $rule['entity'])) {
                continue;
            }

            $users = array_merge($users, array_map('strval', ($rule['subjects'])($parent)));
        }

        return array_values(array_unique($users));
    }

    /**
     * @return DerivedRule[]
     */
    private function matchingRules(mixed $user, mixed $resource, string $ability): array
    {
        $matched = [];

        foreach ($this->rules as $rule) {
            if (! $this->targetsEntity($resource, $rule['entity'])) {
                continue;
            }

            if (! ($rule['abilities'][$ability] ?? false)) {
                continue;
            }

            if (($rule['match'])($user, $resource)) {
                $matched[] = $rule;
            }
        }

        return $matched;
    }

    /**
     * @param  array<string, bool>  $abilities
     */
    private function grantsVisible(array $abilities): bool
    {
        return ($abilities['read'] ?? false)
            || ($abilities['view'] ?? false)
            || ($abilities['visible'] ?? false)
            || ($abilities['*'] ?? false);
    }

    private function targetsEntity(mixed $resource, string $entityClass): bool
    {
        if (is_string($resource)) {
            return $resource === $entityClass;
        }

        return is_object($resource) && $resource::class === $entityClass;
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
