<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use RuntimeException;

/**
 * Rewrites a named-parameter statement into a literal one.
 *
 * The runtime executes statements through PDO, which understands named
 * parameters. The MySQL acceptance gate has no PDO-mysql driver available
 * (the acceptance image ships pdo_sqlite only), so it executes the very same
 * statements through the mysql CLI — which does not understand `:name` at
 * all. This class produces the literal form of exactly the statement the
 * runtime would execute, so the gate proves the committed SQL rather than a
 * re-rendering of it.
 *
 * The scanning rule is SqlScanner's (quote-aware: a `:name` inside a string
 * literal or identifier quote is data, not a parameter) — deliberately not a
 * second implementation in the gate's scripting language.
 */
final class SqlBindings
{
    /**
     * Every `:name` outside quotes replaced by its value as an SQL literal.
     *
     * @param array<string, mixed> $named
     * @throws RuntimeException when the statement references a token with no binding
     */
    public static function toLiteralSql(string $sql, array $named): string
    {
        $out = '';
        $len = strlen($sql);
        $inSingle = false;
        $inBacktick = false;

        for ($i = 0; $i < $len; $i++) {
            $c = $sql[$i];

            if ($inSingle) {
                $out .= $c;
                if ($c === '\\' && $i + 1 < $len) {
                    $out .= $sql[++$i];
                } elseif ($c === "'") {
                    $inSingle = false;
                }
                continue;
            }

            if ($inBacktick) {
                $out .= $c;
                if ($c === '`') {
                    $inBacktick = false;
                }
                continue;
            }

            if ($c === "'") {
                $inSingle = true;
                $out .= $c;
                continue;
            }

            if ($c === '`') {
                $inBacktick = true;
                $out .= $c;
                continue;
            }

            if ($c !== ':') {
                $out .= $c;
                continue;
            }

            // `::`-style casts: the colon is not a parameter introducer.
            if ($i > 0 && $sql[$i - 1] === ':') {
                $out .= $c;
                continue;
            }

            $start = $i + 1;
            $j = $start;
            while ($j < $len && (ctype_alnum($sql[$j]) || $sql[$j] === '_')) {
                $j++;
            }
            if ($j > $start && ! ctype_digit($sql[$start])) {
                $name = substr($sql, $start, $j - $start);
                if (! array_key_exists($name, $named)) {
                    throw new RuntimeException("Statement references :{$name} but no binding was supplied.");
                }
                $out .= self::literal($named[$name]);
                $i = $j - 1;
                continue;
            }

            $out .= $c;
        }

        return $out;
    }

    /**
     * A value as an SQL literal, under MySQL's default escape semantics
     * (backslash is an escape character inside string literals). The gate's
     * statements bind dates and short strings only; numeric and NULL forms
     * exist so the rule is total rather than silently wrong on a future
     * manifest that adds an integer value param.
     */
    public static function literal(mixed $value): string
    {
        if (is_int($value) || is_float($value)) {
            return (string) $value;
        }

        if (is_bool($value)) {
            return $value ? '1' : '0';
        }

        if ($value === null) {
            return 'NULL';
        }

        return "'".str_replace(['\\', "'"], ['\\\\', "\\'"], (string) $value)."'";
    }
}
