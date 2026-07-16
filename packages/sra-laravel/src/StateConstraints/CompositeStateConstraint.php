<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\StateConstraints;

use SoftwareCompiler\SraLaravel\Contracts\StateConstraint;

final class CompositeStateConstraint implements StateConstraint
{
    /**
     * @param  StateConstraint[]  $constraints
     */
    public function __construct(
        private readonly array $constraints,
    ) {}

    public function supports(string $ability, mixed $resource): bool
    {
        foreach ($this->constraints as $constraint) {
            if ($constraint->supports($ability, $resource)) {
                return true;
            }
        }

        return false;
    }

    public function allows(string $ability, mixed $resource, ?array $attributes = null): bool
    {
        foreach ($this->constraints as $constraint) {
            if (! $constraint->supports($ability, $resource)) {
                continue;
            }

            if (! $constraint->allows($ability, $resource, $attributes)) {
                return false;
            }
        }

        return true;
    }
}
