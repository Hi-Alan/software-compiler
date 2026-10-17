<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Query\Expression;

/**
 * Pulls the WHERE clause out of a mutated Eloquent builder — the mechanism
 * D-36 #3 prescribes for row-level visibility:
 *
 *   build a query for the entity with the compiler-given alias (from table as
 *   alias) on the analytics connection → hand it to the SRA authorizer
 *   (scopeVisible / scopeAbility mutate it) → compile its wheres to SQL.
 *
 * This uses Laravel framework members only (getQuery, $wheres, getGrammar,
 * compileWheres, getRawBindings). It does NOT add anything to sra-laravel's
 * public interface.
 *
 * Two properties the caller must know:
 *   - the compiled predicate references columns UNQUALIFIED (Laravel never
 *     qualifies where columns), so it resolves by SQL scope rules: inside an
 *     EXISTS subquery the innermost relation — which is exactly the slot's
 *     alias — owns the reference;
 *   - the placeholders are positional `?`; SlotFiller converts them to named
 *     parameters so the final statement stays all-named.
 */
final class WhereExtractor
{
    /**
     * @return array{0: string, 1: list<mixed>} predicate SQL (possibly empty) and its ordered bindings
     */
    public static function from(Builder $builder): array
    {
        $query = $builder->getQuery();

        if ($query->wheres === []) {
            return ['', []];
        }

        $sql = $query->getGrammar()->compileWheres($query);
        $bindings = $query->getRawBindings()['where'] ?? [];

        // compileWheres' contract includes the leading `where` keyword
        // (Grammar::concatenateWhereClauses: `where <predicate>`). The caller
        // substitutes this predicate into the MIDDLE of the committed
        // statement (`... AND <predicate>`), so the keyword must not ride
        // along — a statement like `AND where (0 = 1)` is a syntax error,
        // not a wrong answer, which is why this is worth being loud about
        // rather than lenient.
        if (str_starts_with($sql, 'where ')) {
            $sql = substr($sql, 6);
        } elseif (str_starts_with($sql, 'where')) {
            throw new \RuntimeException(
                'The grammar\'s compiled where clause no longer starts with "where " — the extraction contract changed.'
            );
        }

        foreach ($bindings as $binding) {
            if ($binding instanceof Expression) {
                // An Expression is not a bindable value; substituting it as one
                // would execute a different predicate than the source declared.
                // This is a host wiring fault (a grant source emitting a raw
                // expression), not a request-time refusal — fail loudly.
                throw new \RuntimeException(
                    'A grant source produced a non-bindable expression in its scope predicate.'
                );
            }
        }

        return [$sql, array_values($bindings)];
    }
}
