<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * Simple column-equality grant (owner_id = user) with SQL compileScope — useful for queues / listable.
 */
final class FieldScopeGrantSource implements GrantSource
{
    /**
     * @param  array<string, bool>  $abilities
     * @param  (Closure(mixed): string)|null  $userValue
     */
    public function __construct(
        private readonly array $abilities,
        private readonly string $column,
        private readonly ?Closure $userValue = null,
        private readonly ReasonCode $reasonCode = ReasonCode::L1,
    ) {}

    public function name(): string
    {
        return 'field_scope';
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

        $field = is_object($resource) ? ($resource->{$this->column} ?? null) : null;

        return $field !== null && (string) $field === $this->resolveUserValue($user);
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        if (! $this->check($user, $ability, $resource)) {
            return null;
        }

        return new ExplainPath(
            path: $this->reasonCode,
            description: $this->column.' match',
        );
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        if (! $this->abilityAllowed($ability)) {
            return [];
        }

        return [
            new SubjectCategory(
                path: $this->reasonCode,
                description: "field scope on {$this->column}",
            ),
        ];
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        return false;
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        return null;
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        if (! $this->abilityAllowed($ability)) {
            return null;
        }

        $value = $this->resolveUserValue($user);
        $column = $this->column;

        return function (Builder $query) use ($column, $value) {
            $query->where($column, $value);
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

    private function resolveUserValue(mixed $user): string
    {
        if ($this->userValue !== null) {
            return (string) ($this->userValue)($user);
        }

        if (is_object($user)) {
            return SubjectAttribute::value($user, 'id') ?? '';
        }

        return (string) $user;
    }
}
