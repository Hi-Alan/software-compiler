<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

/**
 * Zero-fill for closed-set dimensions, and nothing else.
 *
 * Authority (RFC-0018 §7.2, D-41 #3):
 *   - a closed-set dimension (own enum/boolean field) carries one row per
 *     declared key, in the declared order; a key the GROUP BY did not return
 *     is filled, not missing;
 *   - runtime-set dimensions (bucket / via / reference target) are never
 *     filled — their key set is unknown at compile time;
 *   - ONLY additive measures get a fill value (count, sum). avg / median /
 *     count_distinct / filtered measures get no fill value and their missing
 *     rows are never synthesized: an empty set's mean is not 0. If a query
 *     pairs a closed-set dimension with any non-additive measure, the query
 *     is not filled at all — the rows come back exactly as executed.
 */
final class ZeroFiller
{
    /**
     * @param array<string, mixed> $query the manifest entry for the query
     * @param list<array<string, mixed>> $rows executed rows, as executed
     * @return array{rows: list<array<string, mixed>>, filled: list<string>}
     */
    public function fill(array $query, array $rows): array
    {
        $columns = $query['columns'] ?? [];
        $dims = array_values(array_filter(
            $columns,
            static fn (array $column): bool => ($column['role'] ?? null) === 'dim'
                && is_array($column['keys'] ?? null)
                && $column['keys'] !== [],
        ));
        $measures = array_values(array_filter(
            $columns,
            static fn (array $column): bool => ($column['role'] ?? null) === 'measure',
        ));

        // More than one closed-set dimension would need a cartesian product
        // this slice's golden does not cover — execute as-is.
        if (count($dims) !== 1 || $measures === []) {
            return ['rows' => $rows, 'filled' => []];
        }

        // Any non-additive measure (or a filtered one) disables the fill for
        // the whole query: synthesizing its missing rows would invent values
        // the compiler never defined.
        foreach ($measures as $measure) {
            if (! self::isAdditive($measure)) {
                return ['rows' => $rows, 'filled' => []];
            }
        }

        $dim = $dims[0];
        $dimName = (string) $dim['name'];
        $keys = array_map(static fn (mixed $key): string => (string) $key, $dim['keys']);

        $byKey = [];
        foreach ($rows as $row) {
            $byKey[(string) ($row[$dimName] ?? '')] = $row;
        }

        $out = [];
        $filled = [];
        foreach ($keys as $key) {
            if (isset($byKey[$key])) {
                $out[] = $byKey[$key];
                unset($byKey[$key]);
                continue;
            }

            $row = [$dimName => $key];
            foreach ($measures as $measure) {
                $row[(string) $measure['name']] = 0;
            }
            $out[] = $row;
            $filled[] = $key;
        }

        // A group key outside the declared closure has no place in the
        // response shape (RFC-0018 §7.2); whatever $byKey still holds is
        // dropped here.
        return ['rows' => $out, 'filled' => $filled];
    }

    /**
     * @param array<string, mixed> $measure
     */
    private static function isAdditive(array $measure): bool
    {
        if (isset($measure['filter']) && is_array($measure['filter']) && $measure['filter'] !== []) {
            return false;
        }

        return in_array(($measure['agg'] ?? null), ['count', 'sum'], true);
    }
}
