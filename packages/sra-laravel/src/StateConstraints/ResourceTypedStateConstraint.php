<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\StateConstraints;

use SoftwareCompiler\SraLaravel\Contracts\StateConstraint;

/**
 * Applies an inner StateConstraint only for declared resource types.
 */
final class ResourceTypedStateConstraint implements StateConstraint
{
    /**
     * @param  class-string[]  $resourceTypes
     */
    public function __construct(
        private readonly StateConstraint $inner,
        private readonly array $resourceTypes,
    ) {}

    public function supports(string $ability, mixed $resource): bool
    {
        return $this->matches($resource) && $this->inner->supports($ability, $resource);
    }

    public function allows(string $ability, mixed $resource, ?array $attributes = null): bool
    {
        if (! $this->matches($resource)) {
            return true;
        }

        return $this->inner->allows($ability, $resource, $attributes);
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
