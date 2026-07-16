<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\WriteScope;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\WriteScopeBinding;

/**
 * WSB: proposed attribute must fall within an authorized value set (R2).
 */
final class AttributeWriteScopeBinding implements WriteScopeBinding
{
    /**
     * @param  string[]  $abilities
     * @param  string[]  $resourceTypes  class-strings
     * @param  (Closure(mixed): string[])  $allowedValues
     */
    public function __construct(
        private readonly array $abilities,
        private readonly array $resourceTypes,
        private readonly string $attribute,
        private readonly Closure $allowedValues,
    ) {}

    public function supports(string $ability, mixed $resource): bool
    {
        if (! in_array($ability, $this->abilities, true)) {
            return false;
        }

        return $this->matchesType($resource);
    }

    public function allows(mixed $user, string $ability, mixed $resource, ?array $attributes = null): bool
    {
        if (! $this->supports($ability, $resource)) {
            return true;
        }

        if ($attributes === null || ! array_key_exists($this->attribute, $attributes)) {
            return true;
        }

        $proposed = $attributes[$this->attribute];
        $allowed = array_map('strval', ($this->allowedValues)($user));

        return in_array((string) $proposed, $allowed, true);
    }

    private function matchesType(mixed $resource): bool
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
