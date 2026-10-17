<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

/**
 * Quote-aware scanning of generated SQL for `:name` tokens.
 *
 * The committed statements are parameterized (named `:from` / `:to` / `:p0` /
 * `:k_true` … plus the predicate tokens `:scc_auth_<n>`), and string literals
 * appear only inside the committed SQL's format strings (`'%Y-%m'`,
 * `'+30 days'`). Scanning for tokens while tracking single-quote and
 * backtick state keeps a literal that happens to contain a colon from being
 * mistaken for a parameter.
 */
final class SqlScanner
{
    /**
     * Named tokens referenced by the statement, in order of first appearance.
     *
     * @return list<string>
     */
    public static function namedTokens(string $sql): array
    {
        $tokens = [];
        $seen = [];

        foreach (self::scan($sql) as [$name]) {
            if (! isset($seen[$name])) {
                $seen[$name] = true;
                $tokens[] = $name;
            }
        }

        return $tokens;
    }

    public static function hasSlotToken(string $sql): bool
    {
        foreach (self::scan($sql) as [$name]) {
            if (str_starts_with($name, 'scc_auth_')) {
                return true;
            }
        }

        return false;
    }

    /**
     * Walks the SQL, yielding [name, position] for every `:name` outside
     * string literals and identifier quotes.
     *
     * @return list<array{0: string, 1: int}>
     */
    private static function scan(string $sql): array
    {
        $found = [];
        $len = strlen($sql);
        $inSingle = false;
        $inBacktick = false;

        for ($i = 0; $i < $len; $i++) {
            $c = $sql[$i];

            if ($inSingle) {
                if ($c === '\\' && $i + 1 < $len) {
                    $i++;
                } elseif ($c === "'") {
                    $inSingle = false;
                }
                continue;
            }

            if ($inBacktick) {
                if ($c === '`') {
                    $inBacktick = false;
                }
                continue;
            }

            if ($c === "'") {
                $inSingle = true;
                continue;
            }

            if ($c === '`') {
                $inBacktick = true;
                continue;
            }

            if ($c !== ':') {
                continue;
            }

            // `::`-style casts (not present in the committed statements, but a
            // literal `::name` must not scan as a token named `name`).
            if ($i > 0 && $sql[$i - 1] === ':') {
                continue;
            }

            $start = $i + 1;
            $j = $start;
            while ($j < $len && (ctype_alnum($sql[$j]) || $sql[$j] === '_')) {
                $j++;
            }
            if ($j > $start && ! ctype_digit($sql[$start])) {
                $found[] = [substr($sql, $start, $j - $start), $i];
                $i = $j - 1;
            }
        }

        return $found;
    }
}
