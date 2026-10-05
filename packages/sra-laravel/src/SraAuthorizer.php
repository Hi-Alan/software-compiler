<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Contracts\ProvidesExplainPaths;
use SoftwareCompiler\SraLaravel\Contracts\StateConstraint;
use SoftwareCompiler\SraLaravel\Contracts\WriteScopeBinding;
use SoftwareCompiler\SraLaravel\Exceptions\AbilityNotListableException;
use SoftwareCompiler\SraLaravel\Exceptions\AbilityNotSubjectListableException;
use SoftwareCompiler\SraLaravel\Exceptions\UnboundedSubjectLookupException;
use SoftwareCompiler\SraLaravel\Parent\ControlledByParent;
use SoftwareCompiler\SraLaravel\Scope\ScopeCompiler;
use SoftwareCompiler\SraLaravel\Support\Decision;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * SRA authorization pipeline: L3-C reduce → State → WSB → OR(Grants) → Decision.
 */
final class SraAuthorizer implements Authorizer
{
    private readonly ScopeCompiler $scopeCompiler;

    /**
     * @param  StateConstraint[]  $stateConstraints
     * @param  GrantSource[]  $grantSources
     * @param  WriteScopeBinding[]  $writeScopeBindings
     * @param  string[]  $registeredAbilities
     * @param  string[]  $subjectListableAbilities
     * @param  string[]  $listableAbilities
     * @param  (Closure(mixed, mixed): string[])|null  $userRoles  subject → its roles; shared with the L1 grant path
     */
    public function __construct(
        private readonly array $stateConstraints = [],
        private readonly array $grantSources = [],
        private readonly array $writeScopeBindings = [],
        private readonly array $registeredAbilities = [],
        private readonly array $subjectListableAbilities = [],
        private readonly array $listableAbilities = [],
        private readonly ?ControlledByParent $controlledByParent = null,
        ?ScopeCompiler $scopeCompiler = null,
        private readonly ?Closure $userRoles = null,
    ) {
        $this->scopeCompiler = $scopeCompiler ?? new ScopeCompiler;
    }

    public function check(mixed $user, string $ability, mixed $resource, ?array $attributes = null): bool
    {
        return $this->explain($user, $ability, $resource, $attributes)->allowed;
    }

    public function abilities(mixed $user, mixed $resource, ?array $attributes = null): array
    {
        $allowed = [];

        foreach ($this->registeredAbilities as $ability) {
            if ($this->check($user, $ability, $resource, $attributes)) {
                $allowed[] = $ability;
            }
        }

        return $allowed;
    }

    public function explain(mixed $user, string $ability, mixed $resource, ?array $attributes = null): Decision
    {
        if ($this->controlledByParent?->isControlled($resource)) {
            return $this->explainViaParent($user, $ability, $resource, $attributes);
        }

        return $this->explainDirect($user, $ability, $resource, $attributes);
    }

    public function subjectCategories(string $ability, mixed $target): array
    {
        if ($this->controlledByParent?->isControlled($target)) {
            $config = $this->controlledByParent->configFor($target);
            $parentClass = $config['parent'] ?? null;

            $categories = [
                new SubjectCategory(
                    path: ReasonCode::L3c,
                    description: $parentClass ? 'controlled_by_parent → '.class_basename($parentClass) : 'controlled_by_parent',
                ),
            ];

            if (is_string($parentClass)) {
                foreach ($this->subjectCategories($ability, $parentClass) as $category) {
                    $categories[] = $category;
                }
            }

            return $categories;
        }

        $categories = [];

        foreach ($this->grantSources as $source) {
            foreach ($source->describeSubjects($ability, $target) as $category) {
                $categories[] = $category;
            }
        }

        return $categories;
    }

    public function subjects(string $ability, mixed $target, int $page = 1, int $perPage = 50): array
    {
        if ($this->controlledByParent?->isControlled($target) && ! $this->isTypeLevel($target)) {
            $parent = $this->controlledByParent->parentOf($target);

            return $parent === null
                ? []
                : $this->subjects($ability, $parent, $page, $perPage);
        }

        if ($this->isTypeLevel($target) && ! in_array($ability, $this->subjectListableAbilities, true)) {
            throw new AbilityNotSubjectListableException(
                "Ability [{$ability}] is not declared subject_listable for type-level subjects lookup."
            );
        }

        $compiled = [];
        $hasUnbounded = false;

        foreach ($this->grantSources as $source) {
            if (! $source->isBoundedForSubjectLookup($ability, $target)) {
                if ($this->isTypeLevel($target)) {
                    $hasUnbounded = true;
                }
                continue;
            }

            $users = $source->compileSubjects($ability, $target);
            if ($users !== null) {
                $compiled = array_merge($compiled, $users);
            }
        }

        if ($this->isTypeLevel($target) && $hasUnbounded) {
            throw new UnboundedSubjectLookupException(
                "Type-level subjects lookup for [{$ability}] includes unbounded grant sources."
            );
        }

        $unique = array_values(array_unique($compiled));
        $offset = max(0, ($page - 1) * $perPage);

        return array_slice($unique, $offset, $perPage);
    }

    public function scopeVisible(mixed $user, mixed $query): mixed
    {
        if (! $query instanceof Builder) {
            throw new \InvalidArgumentException('scopeVisible expects an Eloquent Builder.');
        }

        $modelClass = $query->getModel()::class;

        if ($this->controlledByParent?->configFor($modelClass) !== null) {
            return $this->controlledByParent->applyScopeVisible(
                $query,
                fn (Builder $parentQuery) => $this->scopeCompiler->applyVisible(
                    $user,
                    $parentQuery,
                    $this->grantSources
                )
            );
        }

        return $this->scopeCompiler->applyVisible($user, $query, $this->grantSources);
    }

    public function scopeAbility(mixed $user, string $ability, mixed $query): mixed
    {
        if (! in_array($ability, $this->listableAbilities, true)) {
            throw new AbilityNotListableException(
                "Ability [{$ability}] is not declared listable; refuse N+1 scopeAbility."
            );
        }

        if (! $query instanceof Builder) {
            throw new \InvalidArgumentException('scopeAbility expects an Eloquent Builder.');
        }

        $modelClass = $query->getModel()::class;

        if ($this->controlledByParent?->configFor($modelClass) !== null) {
            return $this->controlledByParent->applyScopeVisible(
                $query,
                fn (Builder $parentQuery) => $this->scopeCompiler->applyAbility(
                    $user,
                    $ability,
                    $parentQuery,
                    $this->grantSources
                )
            );
        }

        return $this->scopeCompiler->applyAbility($user, $ability, $query, $this->grantSources);
    }

    /**
     * {@inheritDoc}
     *
     * The field axis is orthogonal to the record axis: it takes no resource and
     * makes no allow/deny decision, it only reports which field names this
     * subject's roles admit. Keeping it a pure function of (user, fields, map)
     * is what makes it safe to call from a serializer, where there is no record
     * to reason about and no place to fail closed later.
     */
    public function visibleFields(mixed $user, array $fields, array $fieldAuthorizations = []): array
    {
        if ($fieldAuthorizations === []) {
            return array_values($fields);
        }

        // Resolved once per call, not per field: a closure that hit the role
        // store per field would make a wide resource N queries, on the one code
        // path that runs for every response.
        $roles = array_flip($this->resolveRoles($user));

        return array_values(array_filter(
            $fields,
            function (string $field) use ($fieldAuthorizations, $roles): bool {
                $permitted = $fieldAuthorizations[$field] ?? null;
                if ($permitted === null) {
                    // Not restricted: no declaration names this field.
                    return true;
                }
                foreach ($permitted as $role) {
                    if (isset($roles[$role])) {
                        return true;
                    }
                }

                return false;
            }
        ));
    }

    /**
     * The subject's roles, from the host-supplied source when there is one.
     *
     * Falling back to a `roles` property matches what the L1 role grant source
     * does with no hook configured, so a host that configures neither path gets
     * one answer about the subject rather than two.
     *
     * @return list<string>
     */
    private function resolveRoles(mixed $user): array
    {
        if ($this->userRoles !== null) {
            return array_values(array_map('strval', ($this->userRoles)($user, null)));
        }

        if (is_object($user) && property_exists($user, 'roles') && is_array($user->roles)) {
            return array_values(array_map('strval', $user->roles));
        }

        return [];
    }

    private function explainViaParent(
        mixed $user,
        string $ability,
        mixed $resource,
        ?array $attributes,
    ): Decision {
        $parent = $this->controlledByParent?->parentOf($resource);

        if ($parent === null) {
            return new Decision(
                allowed: false,
                paths: [new ExplainPath(
                    path: ReasonCode::L3c,
                    description: 'parent missing',
                )],
                denyReason: ReasonCode::L3c,
            );
        }

        $parentDecision = $this->explain($user, $ability, $parent, $attributes);
        $l3c = new ExplainPath(
            path: ReasonCode::L3c,
            description: $this->controlledByParent->parentLabel($parent),
        );

        return new Decision(
            allowed: $parentDecision->allowed,
            paths: array_merge([$l3c], $parentDecision->paths),
            denyReason: $parentDecision->denyReason,
        );
    }

    private function explainDirect(
        mixed $user,
        string $ability,
        mixed $resource,
        ?array $attributes,
    ): Decision {
        foreach ($this->stateConstraints as $constraint) {
            if (! $constraint->supports($ability, $resource)) {
                continue;
            }

            if (! $constraint->allows($ability, $resource, $attributes)) {
                return new Decision(
                    allowed: false,
                    paths: [new ExplainPath(path: ReasonCode::State)],
                    denyReason: ReasonCode::State,
                );
            }
        }

        foreach ($this->writeScopeBindings as $binding) {
            if (! $binding->supports($ability, $resource)) {
                continue;
            }

            if (! $binding->allows($user, $ability, $resource, $attributes)) {
                return new Decision(
                    allowed: false,
                    paths: [new ExplainPath(path: ReasonCode::Wsb)],
                    denyReason: ReasonCode::Wsb,
                );
            }
        }

        $paths = [];

        foreach ($this->grantSources as $source) {
            if (! $source->supports($ability, $resource, $user)) {
                continue;
            }

            if (! $source->check($user, $ability, $resource)) {
                continue;
            }

            if ($source instanceof ProvidesExplainPaths) {
                $paths = array_merge($paths, $source->explainPaths($user, $ability, $resource));
            } else {
                $path = $source->explain($user, $ability, $resource);
                if ($path !== null) {
                    $paths[] = $path;
                }
            }
        }

        if ($paths !== []) {
            return new Decision(allowed: true, paths: $paths);
        }

        return new Decision(allowed: false, paths: []);
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
