<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\StateConstraints;

use Closure;
use SoftwareCompiler\SraLaravel\Contracts\StateConstraint;

/**
 * Field-predicate state gate (abilityLogic-style).
 *
 * Predicates are AND-ed; all must pass. State can only tighten — never expand grants.
 */
final class FieldStateConstraint implements StateConstraint
{
    /**
     * @param  array<string, array<string, mixed>>  $rules  ability => field => expected value
     * @param  array<string, Closure>  $callables  ability => @fn callback
     */
    public function __construct(
        private readonly array $rules = [],
        private readonly array $callables = [],
    ) {}

    public function supports(string $ability, mixed $resource): bool
    {
        return isset($this->rules[$ability]) || isset($this->callables[$ability]);
    }

    public function allows(string $ability, mixed $resource, ?array $attributes = null): bool
    {
        if (! $this->supports($ability, $resource)) {
            return true;
        }

        $subject = $attributes ?? $resource;

        foreach ($this->rules[$ability] ?? [] as $field => $expected) {
            $actual = $this->readField($subject, $field);
            if (is_array($expected) && array_key_exists('!=', $expected)) {
                if ($actual === $expected['!=']) {
                    return false;
                }
            } elseif ($actual !== $expected) {
                return false;
            }
        }

        if (isset($this->callables[$ability])) {
            return (bool) ($this->callables[$ability])($subject, $resource, $attributes);
        }

        return true;
    }

    private function readField(mixed $subject, string $field): mixed
    {
        if (is_array($subject)) {
            return $subject[$field] ?? null;
        }

        if (is_object($subject)) {
            return $subject->{$field} ?? null;
        }

        return null;
    }
}
