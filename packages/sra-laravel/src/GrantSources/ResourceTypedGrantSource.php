<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use Illuminate\Database\Eloquent\Builder;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * Restricts an inner GrantSource to declared resource class-strings.
 */
final class ResourceTypedGrantSource implements GrantSource
{
    /**
     * @param  class-string[]  $resourceTypes
     */
    public function __construct(
        private readonly GrantSource $inner,
        private readonly array $resourceTypes,
    ) {}

    public function name(): string
    {
        return $this->inner->name().':typed';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->matches($resource) && $this->inner->supports($ability, $resource, $user);
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return $this->matches($resource) && $this->inner->check($user, $ability, $resource);
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        if (! $this->matches($resource)) {
            return null;
        }

        return $this->inner->explain($user, $ability, $resource);
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        if (! $this->matches($target)) {
            return [];
        }

        return $this->inner->describeSubjects($ability, $target);
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        if (! $this->matches($target)) {
            return true;
        }

        return $this->inner->isBoundedForSubjectLookup($ability, $target);
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        if (! $this->matches($target)) {
            return [];
        }

        return $this->inner->compileSubjects($ability, $target);
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        $inner = $this->inner->compileScope($user, $ability);

        if ($inner === null) {
            return null;
        }

        $types = $this->resourceTypes;

        return function (Builder $query) use ($inner, $types): void {
            if (! in_array($query->getModel()::class, $types, true)) {
                $query->whereRaw('0 = 1');

                return;
            }

            $inner($query);
        };
    }

    private function matches(mixed $resource): bool
    {
        if (is_string($resource)) {
            return in_array($resource, $this->resourceTypes, true);
        }

        if (is_object($resource)) {
            return in_array($resource::class, $this->resourceTypes, true);
        }

        return false;
    }
}
