<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests;

use PHPUnit\Framework\Attributes\Test;
use RuntimeException;
use SoftwareCompiler\AnalyticsLaravel\Support\SqlBindings;

/**
 * The literal-substitution the MySQL acceptance gate depends on: the mysql CLI
 * has no named parameters, so the emitter hands it a literal statement. If the
 * substitution were wrong (a token left behind, a value mis-quoted, a token
 * inside a string literal mistaken for a parameter), the gate would execute a
 * different statement than the runtime — proving nothing about the committed
 * SQL. These tests pin the substitution itself.
 */
final class SqlBindingsTest extends TestCase
{
    #[Test]
    public function a_string_value_is_quoted_with_mysql_escape_semantics(): void
    {
        $this->assertSame("'done'", SqlBindings::literal('done'));
        $this->assertSame("'2026-01-01'", SqlBindings::literal('2026-01-01'));
        // Backslash is an escape character in MySQL string literals.
        $this->assertSame("'a\\\\b'", SqlBindings::literal('a\\b'));
        $this->assertSame("'a\\'b'", SqlBindings::literal("a'b"));
    }

    #[Test]
    public function non_string_values_have_their_own_literal_forms(): void
    {
        $this->assertSame('0', SqlBindings::literal(0));
        $this->assertSame('42', SqlBindings::literal(42));
        $this->assertSame('1.5', SqlBindings::literal(1.5));
        $this->assertSame('1', SqlBindings::literal(true));
        $this->assertSame('0', SqlBindings::literal(false));
        $this->assertSame('NULL', SqlBindings::literal(null));
    }

    #[Test]
    public function tokens_outside_quotes_are_replaced_by_their_literals(): void
    {
        $sql = "SELECT * FROM t WHERE a >= :from AND b < :to AND c = :p0 AND d = :from";

        $this->assertSame(
            "SELECT * FROM t WHERE a >= '2026-01-01' AND b < '2026-02-01' AND c = 'done' AND d = '2026-01-01'",
            SqlBindings::toLiteralSql($sql, ['from' => '2026-01-01', 'to' => '2026-02-01', 'p0' => 'done']),
        );
    }

    #[Test]
    public function a_token_shaped_substring_inside_a_literal_is_data_not_a_parameter(): void
    {
        // The committed statements carry format strings like '%Y-%m'; a colon
        // inside a string literal or identifier quote must not be substituted.
        $sql = "SELECT DATE_FORMAT(d, '%Y-%m') AS k, ':from' AS label, `:to` AS ident FROM t WHERE d >= :from";

        $this->assertSame(
            "SELECT DATE_FORMAT(d, '%Y-%m') AS k, ':from' AS label, `:to` AS ident FROM t WHERE d >= '2026-01-01'",
            SqlBindings::toLiteralSql($sql, ['from' => '2026-01-01', 'to' => '2026-02-01']),
        );
    }

    #[Test]
    public function a_cast_style_double_colon_is_not_a_token(): void
    {
        $sql = 'SELECT a::text FROM t WHERE d >= :from';

        $this->assertSame(
            "SELECT a::text FROM t WHERE d >= '2026-01-01'",
            SqlBindings::toLiteralSql($sql, ['from' => '2026-01-01']),
        );
    }

    #[Test]
    public function a_token_without_a_binding_fails_loudly(): void
    {
        $this->expectException(RuntimeException::class);
        $this->expectExceptionMessage(':to');

        SqlBindings::toLiteralSql('SELECT 1 FROM t WHERE d >= :from AND d < :to', ['from' => '2026-01-01']);
    }
}
