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

    /**
     * The field axis of SRA: drop the fields the subject may not read.
     *
     * The compiler keeps a `readable_by` field in the resource shape when some
     * declared role may read it, and passes the role list here. Because the
     * field is in the shape, this filter is the only thing between an
     * unauthorized reader and the value — a permissive implementation is a data
     * leak, not a cosmetic difference.
     *
     * Composition is OR over roles (RFC-0001): holding any one role in a
     * field's list grants that field. A field absent from the authorization map
     * is not restricted and always passes. Roles come from the same subject
     * role source as every other path, so record and field authorization cannot
     * disagree about who the subject is.
     *
     * @param  list<string>  $fields  the response shape, in response order
     * @param  array<string, list<string>>  $fieldAuthorizations  field => readable_by roles
     * @return list<string>  the subset of $fields the subject may read, order preserved
     */
    public function visibleFields(mixed $user, array $fields, array $fieldAuthorizations = []): array;
}
