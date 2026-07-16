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
}
