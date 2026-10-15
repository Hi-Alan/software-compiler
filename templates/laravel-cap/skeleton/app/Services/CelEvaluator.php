<?php

namespace App\Services;

use Cel;
use Illuminate\Validation\ValidationException;

/**
 * Runtime adapter for the CEL expressions emitted by the compiler.
 *
 * The Business IR carries CEL expressions in a target-agnostic form. This
 * service is the PHP target's CEL runtime, powered by
 * carthage-software/cel-php. Inputs are coerced to their declared scalar types
 * (the Params map) before evaluation so that request strings are treated as
 * the integers/booleans the expression expects.
 */
final class CelEvaluator
{
    /**
     * Evaluate a computed (derived) field and coerce the result to its type.
     *
     * @param  array<string, mixed>  $variables  field name => value
     * @param  array<string, string>  $types     field name => scalar type
     */
    public static function evaluateComputed(string $expression, array $variables, string $returnType, array $types): mixed
    {
        $result = Cel\evaluate($expression, self::coerceVars($variables, $types));

        return self::coerce($result->getRawValue(), $returnType);
    }

    /**
     * Assert an invariant/validation expression holds, otherwise throw.
     *
     * @param  array<string, mixed>  $variables  field name => value
     * @param  array<string, string>  $types     field name => scalar type
     */
    public static function assertConstraint(string $key, string $expression, array $variables, string $message, array $types): void
    {
        $result = Cel\evaluate($expression, self::coerceVars($variables, $types));

        if ($result->getRawValue() !== true) {
            throw ValidationException::withMessages([$key => $message]);
        }
    }

    /**
     * Evaluate a predicate expression and report whether it holds.
     *
     * The action gate's CEL rings (RFC-0020 §11) need a verdict, not a
     * thrown validation error: a guard that does not hold is one ring's
     * denial among several, each with its own stable code. The coercion is
     * this class's, so the gate and the computed/constraint paths cannot
     * disagree about what a request string means to an expression.
     *
     * @param  array<string, mixed>  $variables  field name => value
     * @param  array<string, string>  $types     field name => scalar type
     */
    public static function evaluateBool(string $expression, array $variables, array $types): bool
    {
        if ($expression === '') {
            return true;
        }

        return Cel\evaluate($expression, self::coerceVars($variables, $types))->getRawValue() === true;
    }

    /**
     * @param  array<string, mixed>  $variables
     * @param  array<string, string>  $types
     * @return array<string, mixed>
     */
    private static function coerceVars(array $variables, array $types): array
    {
        $out = [];
        foreach ($variables as $name => $value) {
            $type = $types[$name] ?? null;
            $out[$name] = match ($type) {
                'int' => is_numeric($value) ? (int) $value : $value,
                'bool' => is_bool($value) ? $value : (bool) $value,
                'string' => (string) $value,
                default => $value,
            };
        }

        return $out;
    }

    private static function coerce(mixed $value, string $returnType): mixed
    {
        return match ($returnType) {
            'int' => (int) $value,
            'bool' => (bool) $value,
            'string' => (string) $value,
            default => $value,
        };
    }
}
