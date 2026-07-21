<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Stakeholders;

use SoftwareCompiler\SraLaravel\Contracts\StakeholderResolver;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

/**
 * Dispatches stakeholder resolution by resource class (multi-model dataRoles / table mix).
 */
final class CompositeStakeholderResolver implements StakeholderResolver
{
    /**
     * @param  array<class-string, StakeholderResolver>  $byModel
     */
    public function __construct(
        private readonly array $byModel,
    ) {}

    public function subjects(mixed $resource, string $roleCode, ?SubjectType $subjectType = null): array
    {
        $resolver = $this->for($resource);

        return $resolver === null ? [] : $resolver->subjects($resource, $roleCode, $subjectType);
    }

    public function rolesOn(mixed $user, mixed $resource): array
    {
        $resolver = $this->for($resource);

        return $resolver === null ? [] : $resolver->rolesOn($user, $resource);
    }

    public function orgRolesOn(mixed $resource): array
    {
        $resolver = $this->for($resource);

        return $resolver === null ? [] : $resolver->orgRolesOn($resource);
    }

    public function slots(): array
    {
        $merged = [];

        foreach ($this->byModel as $resolver) {
            foreach ($resolver->slots() as $role => $slot) {
                $merged[$role] = $slot;
            }
        }

        return $merged;
    }

    /**
     * @return array<class-string, StakeholderResolver>
     */
    public function resolvers(): array
    {
        return $this->byModel;
    }

    private function for(mixed $resource): ?StakeholderResolver
    {
        $class = $this->resourceClass($resource);

        return $class === null ? null : ($this->byModel[$class] ?? null);
    }

    private function resourceClass(mixed $resource): ?string
    {
        if (is_string($resource) && class_exists($resource)) {
            return $resource;
        }

        if (is_object($resource)) {
            return $resource::class;
        }

        return null;
    }
}
