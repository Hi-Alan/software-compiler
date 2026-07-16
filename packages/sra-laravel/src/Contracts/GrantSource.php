<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

use Closure;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

interface GrantSource
{
    public function name(): string;

    public function supports(string $ability, mixed $resource, mixed $user): bool;

    public function check(mixed $user, string $ability, mixed $resource): bool;

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath;

    /**
     * @return SubjectCategory[]
     */
    public function describeSubjects(string $ability, mixed $target): array;

    /**
     * Whether this source can enumerate subjects without scanning all users.
     */
    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool;

    /**
     * Bounded user enumeration for reverse subject lookup (R6).
     *
     * @return mixed[]|null null when not compilable / not bounded
     */
    public function compileSubjects(string $ability, mixed $target): ?array;

    /**
     * Compile a list-scope predicate for Eloquent (Phase 1+).
     *
     * Returns a Closure that receives Builder and adds WHERE clauses (without outer OR),
     * or null when this source cannot contribute to collection queries.
     *
     * @return (Closure(\Illuminate\Database\Eloquent\Builder): void)|null
     */
    public function compileScope(mixed $user, string $ability): ?Closure;
}
