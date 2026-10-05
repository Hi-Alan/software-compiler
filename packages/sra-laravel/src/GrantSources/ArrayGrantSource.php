<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\GrantSources;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\GrantSource;
use SoftwareCompiler\SraLaravel\Support\ExplainPath;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;
use SoftwareCompiler\SraLaravel\Support\SubjectAttribute;
use SoftwareCompiler\SraLaravel\Support\SubjectCategory;

/**
 * In-memory grant source for tests and simple L2-E simulation.
 */
final class ArrayGrantSource implements GrantSource
{
    /**
     * @param  array<string, array<string, array<string, bool>>>  $matrix
     *        resourceKey => ability => userId => allowed
     * @param  ReasonCode  $reasonCode
     * @param  array<string, string>  $roleCodes  resourceKey => role_code for explain
     */
    public function __construct(
        private readonly array $matrix,
        private readonly ReasonCode $reasonCode = ReasonCode::L2eUser,
        private readonly array $roleCodes = [],
        private readonly ?string $name = null,
    ) {}

    public function name(): string
    {
        return $this->name ?? 'array';
    }

    public function supports(string $ability, mixed $resource, mixed $user): bool
    {
        return $this->lookup($ability, $resource, $user) !== null;
    }

    public function check(mixed $user, string $ability, mixed $resource): bool
    {
        return (bool) $this->lookup($ability, $resource, $user);
    }

    public function explain(mixed $user, string $ability, mixed $resource): ?ExplainPath
    {
        if (! $this->check($user, $ability, $resource)) {
            return null;
        }

        $key = $this->resourceKey($resource);

        return new ExplainPath(
            path: $this->reasonCode,
            roleCode: $this->roleCodes[$key] ?? null,
        );
    }

    public function describeSubjects(string $ability, mixed $target): array
    {
        $key = $this->resourceKey($target);
        $users = array_keys($this->matrix[$key][$ability] ?? []);

        if ($users === []) {
            return [];
        }

        return [
            new SubjectCategory(
                path: $this->reasonCode,
                roleCode: $this->roleCodes[$key] ?? null,
                description: sprintf('%d explicit subjects', count($users)),
            ),
        ];
    }

    public function isBoundedForSubjectLookup(string $ability, mixed $target): bool
    {
        return $this->compileSubjects($ability, $target) !== null;
    }

    public function compileSubjects(string $ability, mixed $target): ?array
    {
        $key = $this->resourceKey($target);
        $users = $this->matrix[$key][$ability] ?? null;

        if ($users === null) {
            return null;
        }

        return array_keys(array_filter($users));
    }

    public function compileScope(mixed $user, string $ability): ?Closure
    {
        return null;
    }

    private function lookup(string $ability, mixed $resource, mixed $user): ?bool
    {
        $key = $this->resourceKey($resource);
        $userId = $this->userId($user);

        return $this->matrix[$key][$ability][$userId] ?? null;
    }

    private function resourceKey(mixed $resource): string
    {
        if (is_string($resource)) {
            return $resource;
        }

        if (is_object($resource)) {
            $id = SubjectAttribute::value($resource, 'id');

            return $id === null ? '' : $resource::class.':'.$id;
        }

        return (string) $resource;
    }

    private function userId(mixed $user): string
    {
        if (is_string($user)) {
            return $user;
        }

        if (is_object($user)) {
            return SubjectAttribute::value($user, 'id') ?? '';
        }

        return (string) $user;
    }
}
