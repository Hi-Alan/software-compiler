<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel;

use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\Authorizer;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Contracts\StateConstraint;
use SoftwareCompiler\SraLaravel\Contracts\WriteScopeBinding;
use SoftwareCompiler\SraLaravel\Exceptions\AbilityNotListableException;
use SoftwareCompiler\SraLaravel\Exceptions\AbilityNotSubjectListableException;
use SoftwareCompiler\SraLaravel\Exceptions\UnboundedSubjectLookupException;
use SoftwareCompiler\SraLaravel\Scope\ScopeCompiler;
use SoftwareCompiler\SraLaravel\Support\Decision;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * SRA authorization pipeline: State → WSB → OR(Grants) → Decision.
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
     */
    public function __construct(
        private readonly array $stateConstraints = [],
        private readonly array $grantSources = [],
        private readonly array $writeScopeBindings = [],
        private readonly array $registeredAbilities = [],
        private readonly array $subjectListableAbilities = [],
        private readonly array $listableAbilities = [],
        ?ScopeCompiler $scopeCompiler = null,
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

            if (! $binding->allows($ability, $resource, $attributes)) {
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

            if ($source->check($user, $ability, $resource)) {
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

    public function subjectCategories(string $ability, mixed $target): array
    {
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

        return $this->scopeCompiler->applyAbility($user, $ability, $query, $this->grantSources);
    }

    private function isTypeLevel(mixed $target): bool
    {
        return is_string($target) && class_exists($target);
    }
}
