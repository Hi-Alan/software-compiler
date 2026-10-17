<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests\Support;

use RuntimeException;

/**
 * Reads the committed e2e seed straight out of its single source of truth:
 * internal/conformance/testdata/agui-e2e/gen_results.py.
 *
 * Why a parser instead of a PHP copy of the seed: a second copy of the corpus
 * inside packages/ is forbidden (it would drift), and the value gate is only
 * meaningful when the PHP runtime executes against the SAME rows the committed
 * results.json was produced from. This class parses the committed Python
 * literals (SCHEMA / SEED_CUSTOMERS / SEED_VISITS / SEED_DEALS / BASE); if the
 * committed file ever changes shape, the parser fails loudly instead of
 * silently loading a different database.
 */
final class SeedFixture
{
    private function __construct(
        private readonly string $schema,
        private readonly array $customers,
        private readonly array $visits,
        private readonly array $deals,
        private readonly string $base,
    ) {}

    public static function fromArtifactsPath(string $artifactsPath): self
    {
        // The artifacts live at <repo>/conformance/extensions/analytics.x6/expected
        // — four levels below the repository root. The env override must point
        // at a copy that keeps this layout (or at the committed directory
        // itself); anything else fails loudly below rather than loading a
        // different seed.
        $repo = dirname($artifactsPath, 4);
        $file = $repo.'/internal/conformance/testdata/agui-e2e/gen_results.py';

        if (! is_file($file)) {
            throw new RuntimeException("seed fixture not found: {$file}");
        }

        $source = file_get_contents($file);

        $schema = self::tripleQuoted($source, 'SCHEMA');
        if ($schema === null) {
            throw new RuntimeException('SCHEMA literal not found in gen_results.py');
        }

        $customers = self::tupleList($source, 'SEED_CUSTOMERS');
        $visits = self::tupleList($source, 'SEED_VISITS');
        $deals = self::tupleList($source, 'SEED_DEALS');

        if (! preg_match('/BASE\s*=\s*datetime\.date\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*\)/', $source, $m)) {
            throw new RuntimeException('BASE instant not found in gen_results.py');
        }
        $base = sprintf('%04d-%02d-%02d', (int) $m[1], (int) $m[2], (int) $m[3]);

        // Parser coverage pins: these counts describe the committed file as of
        // 2026-10-15. If the corpus grows, update them deliberately — a silent
        // mismatch here means the parser and the corpus have diverged.
        self::assertCount('SEED_CUSTOMERS', $customers, 5);
        self::assertCount('SEED_VISITS', $visits, 10);
        self::assertCount('SEED_DEALS', $deals, 6);

        return new self($schema, $customers, $visits, $deals, $base);
    }

    public function baseDate(): string
    {
        return $this->base;
    }

    /** @return list<string> */
    public function schemaStatements(): array
    {
        $statements = [];
        foreach (explode(';', $this->schema) as $chunk) {
            $chunk = trim($chunk);
            if ($chunk !== '') {
                $statements[] = $chunk;
            }
        }

        return $statements;
    }

    /** @return list<array<string, mixed>> */
    public function customerRows(): array
    {
        $rows = [];
        foreach ($this->customers as [$id, $name, $level, $source]) {
            $rows[] = ['id' => $id, 'name' => $name, 'level' => $level, 'source' => $source];
        }

        return $rows;
    }

    /** @return list<array<string, mixed>> */
    public function visitRows(): array
    {
        $rows = [];
        foreach ($this->visits as [$id, $customerId, $status, $kind, $amount, $isPriority, $createdAt, $visitedOn]) {
            $rows[] = [
                'id' => $id,
                'customer_id' => $customerId,
                'status' => $status,
                'kind' => $kind,
                'amount' => $amount,
                'is_priority' => $isPriority,
                'created_at' => $createdAt,
                'visited_on' => $visitedOn,
                'remark' => null,
                'internal_token' => null,
            ];
        }

        return $rows;
    }

    /** @return list<array<string, mixed>> */
    public function dealRows(): array
    {
        $rows = [];
        foreach ($this->deals as [$id, $customerId, $closedOn, $stage]) {
            $rows[] = ['id' => $id, 'customer_id' => $customerId, 'closed_on' => $closedOn, 'stage' => $stage];
        }

        return $rows;
    }

    private static function assertCount(string $name, array $tuples, int $expected): void
    {
        if (count($tuples) !== $expected) {
            throw new RuntimeException(sprintf(
                '%s parsed %d tuples, expected %d — the committed gen_results.py changed shape',
                $name,
                count($tuples),
                $expected,
            ));
        }
    }

    private static function tripleQuoted(string $source, string $name): ?string
    {
        return preg_match('/'.preg_quote($name, '/').'\s*=\s*"""(.*?)"""/s', $source, $m) === 1
            ? $m[1]
            : null;
    }

    /**
     * Parses `NAME = [ (a, b, ...), ... ]` — a Python list of flat tuples whose
     * items are integers or double-quoted strings, possibly interleaved with
     * `#` comments.
     *
     * @return list<list<mixed>>
     */
    private static function tupleList(string $source, string $name): array
    {
        $anchor = preg_match('/'.preg_quote($name, '/').'\s*=\s*\[/', $source, $m, PREG_OFFSET_CAPTURE);
        if ($anchor !== 1) {
            throw new RuntimeException("{$name} literal not found in gen_results.py");
        }

        $start = $m[0][1] + strlen($m[0][0]);
        $depth = 1;
        $end = null;
        $len = strlen($source);
        $inString = false;
        for ($i = $start; $i < $len; $i++) {
            $c = $source[$i];

            if ($inString) {
                if ($c === '\\' && $i + 1 < $len) {
                    $i++;
                } elseif ($c === '"') {
                    $inString = false;
                }
                continue;
            }

            if ($c === '"') {
                $inString = true;
                continue;
            }

            // A `#` outside a literal opens a comment that runs to the end of
            // the line. The corpus documents itself in comments that contain
            // half-open interval notation — `[2026-01-01,2026-02-01)` — whose
            // unmatched `[` must not be counted as structure.
            if ($c === '#') {
                while ($i < $len && $source[$i] !== "\n") {
                    $i++;
                }
                continue;
            }

            if ($c === '[') {
                $depth++;
            } elseif ($c === ']') {
                $depth--;
                if ($depth === 0) {
                    $end = $i;
                    break;
                }
            }
        }
        if ($end === null) {
            throw new RuntimeException("{$name} literal is not balanced in gen_results.py");
        }

        $body = self::stripComments(substr($source, $start, $end - $start));

        $tuples = [];
        $offset = 0;
        while (($open = strpos($body, '(', $offset)) !== false) {
            $close = strpos($body, ')', $open);
            if ($close === false) {
                throw new RuntimeException("{$name} tuple is not balanced in gen_results.py");
            }
            $items = self::splitItems(substr($body, $open + 1, $close - $open - 1));
            $tuples[] = $items;
            $offset = $close + 1;
        }

        return $tuples;
    }

    private static function stripComments(string $body): string
    {
        $out = '';
        $inString = false;
        $len = strlen($body);
        for ($i = 0; $i < $len; $i++) {
            $c = $body[$i];
            if ($inString) {
                $out .= $c;
                if ($c === '\\' && $i + 1 < $len) {
                    $out .= $body[++$i];
                } elseif ($c === '"') {
                    $inString = false;
                }
                continue;
            }
            if ($c === '"') {
                $inString = true;
                $out .= $c;
                continue;
            }
            if ($c === '#') {
                while ($i < $len && $body[$i] !== "\n") {
                    $i++;
                }
                $out .= "\n";
                continue;
            }
            $out .= $c;
        }

        return $out;
    }

    /** @return list<mixed> */
    private static function splitItems(string $inner): array
    {
        $items = [];
        foreach (explode(',', $inner) as $raw) {
            $item = trim($raw);
            if ($item === '') {
                continue;
            }
            if (preg_match('/^-?\d+$/', $item) === 1) {
                $items[] = (int) $item;
            } elseif (preg_match('/^"((?:[^"\\\\]|\\\\.)*)"$/', $item, $m) === 1) {
                $items[] = stripslashes($m[1]);
            } else {
                throw new RuntimeException("unparsed seed item: {$item}");
            }
        }

        return $items;
    }
}
