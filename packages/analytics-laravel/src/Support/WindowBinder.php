<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use DateTimeImmutable;

/**
 * Resolves a query's `params` to concrete bindings, mirroring the committed
 * generator's resolve_bound (gen_results.py) exactly:
 *
 *   anchor month -> the month start of the base instant
 *   anchor year  -> the year start of the base instant
 *   anchor day/week -> the base instant itself
 *   then years/months/days offsets are applied.
 *
 * A param with a `value` binds that literal; a date param with no bound binds
 * the base instant itself.
 */
final class WindowBinder
{
    public function __construct(private readonly string $baseDate) {}

    /**
     * @param list<array<string, mixed>> $params
     * @return array<string, string>
     */
    public function bindings(array $params): array
    {
        $bindings = [];

        foreach ($params as $param) {
            $name = $param['name'] ?? null;
            if (! is_string($name) || $name === '') {
                continue;
            }

            if (isset($param['bound']) && is_array($param['bound'])) {
                $resolved = $this->resolveBound($param['bound']);
                if ($resolved !== null) {
                    $bindings[$name] = $resolved;
                }
                continue;
            }

            if (array_key_exists('value', $param)) {
                $bindings[$name] = (string) $param['value'];
                continue;
            }

            if (($param['kind'] ?? null) === 'date') {
                $bindings[$name] = $this->baseDate;
            }
        }

        return $bindings;
    }

    /**
     * @param array<string, mixed> $bound
     */
    private function resolveBound(array $bound): ?string
    {
        $anchor = $bound['anchor'] ?? null;
        if (! is_string($anchor)) {
            return null;
        }

        $base = new DateTimeImmutable($this->baseDate);

        $instant = match ($anchor) {
            'month' => $base->modify('first day of this month'),
            'year' => $base->modify('first day of january'),
            // day / week: the base instant itself, per the committed generator.
            default => $base,
        };

        $months = 12 * (int) ($bound['years'] ?? 0) + (int) ($bound['months'] ?? 0);
        $instant = $instant->modify(sprintf('%+d months', $months));
        $instant = $instant->modify(sprintf('%+d days', (int) ($bound['days'] ?? 0)));

        return $instant->format('Y-m-d');
    }
}
