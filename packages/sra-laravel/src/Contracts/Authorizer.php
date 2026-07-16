<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Contracts;

use SoftwareCompiler\SraLaravel\Support\Decision;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

interface Authorizer
{
    public function check(mixed $user, string $ability, mixed $resource, ?array $attributes = null): bool;

    /**
     * @return string[]
     */
    public function abilities(mixed $user, mixed $resource, ?array $attributes = null): array;

    public function explain(mixed $user, string $ability, mixed $resource, ?array $attributes = null): Decision;

    /**
     * @return SubjectCategory[]
     */
    public function subjectCategories(string $ability, mixed $target): array;

    /**
     * @return mixed[] user identifiers (bounded enumeration)
     */
    public function subjects(string $ability, mixed $target, int $page = 1, int $perPage = 50): array;

    /**
     * Apply SQL-compiled read visibility to an Eloquent query (OR of grant scopes).
     *
     * @param  \Illuminate\Database\Eloquent\Builder  $query
     * @return \Illuminate\Database\Eloquent\Builder
     */
    public function scopeVisible(mixed $user, mixed $query): mixed;

    /**
     * Apply SQL-compiled ability filter. Ability must be declared listable.
     *
     * @param  \Illuminate\Database\Eloquent\Builder  $query
     * @return \Illuminate\Database\Eloquent\Builder
     */
    public function scopeAbility(mixed $user, string $ability, mixed $query): mixed;
}
