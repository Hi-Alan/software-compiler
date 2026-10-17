#!/usr/bin/env php
<?php

declare(strict_types=1);

/*
 * Emits, per query, exactly the statement the analytics runtime would
 * execute — in both the named-parameter form (the record of what runs) and
 * the literal form (for engines that cannot take named parameters).
 *
 * The MySQL acceptance gate (scripts/analytics-mysql-gate.sh) has no
 * pdo_mysql driver available, so it executes the committed statements through
 * the mysql CLI, which does not understand `:name`. Emitting the literal form
 * here — through the same prepare() the runtime uses, with the same no-op
 * slot fill the committed golden was generated with — keeps the gate proving
 * the committed SQL rather than a re-rendering of it.
 *
 * Usage:
 *   php bin/golden-emit.php [--artifacts=DIR] [--dialect=mysql]
 *                           [--base-date=YYYY-MM-DD] [--query=ID ...]
 *
 * With no --query, every query in the manifest is emitted. The JSON goes to
 * stdout (pure); the human summary goes to stderr.
 */

use SoftwareCompiler\AnalyticsLaravel\Exceptions\AnalyticsException;
use SoftwareCompiler\AnalyticsLaravel\Support\Artifacts;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;
use SoftwareCompiler\AnalyticsLaravel\Support\SqlBindings;

if (PHP_SAPI !== 'cli') {
    fwrite(STDERR, "golden-emit.php runs on the CLI only.\n");
    exit(1);
}

$autoload = __DIR__.'/../vendor/autoload.php';
if (! is_file($autoload)) {
    fwrite(STDERR, "vendor/autoload.php not found — run composer install first.\n");
    exit(1);
}
require $autoload;

$artifacts = null;
$dialect = 'mysql';
$baseDate = '2026-01-01';
$queryIds = [];

for ($i = 1; $i < $argc; $i++) {
    $arg = $argv[$i];
    if (! str_starts_with($arg, '--')) {
        fwrite(STDERR, "Unexpected argument [{$arg}]; options are --artifacts=, --dialect=, --base-date=, --query=.\n");
        exit(2);
    }
    [$name, $value] = array_pad(explode('=', substr($arg, 2), 2), 2, null);
    if ($value === null || $value === '') {
        fwrite(STDERR, "Option [{$name}] needs a value (--{$name}=VALUE).\n");
        exit(2);
    }
    switch ($name) {
        case 'artifacts':
            $artifacts = $value;
            break;
        case 'dialect':
            $dialect = $value;
            break;
        case 'base-date':
            $baseDate = $value;
            break;
        case 'query':
            $queryIds[] = $value;
            break;
        default:
            fwrite(STDERR, "Unknown option [--{$name}].\n");
            exit(2);
    }
}

if ($artifacts === null) {
    fwrite(STDERR, "--artifacts=DIR is required (the committed artifacts directory).\n");
    exit(2);
}

try {
    $loaded = Artifacts::load($artifacts);
    $ids = $queryIds === [] ? $loaded->queryIds() : $queryIds;

    // The runtime's own prepare(): dialect gate → manifest gate → SQL file →
    // window bindings → no-op slot fill → only the tokens the statement
    // references. No database connection is opened (no-op fill never resolves
    // the authorizer), so this emitter is dependency-light by construction.
    $runner = new QueryRunner($loaded, [
        'artifacts_path' => $artifacts,
        'dialect' => $dialect,
        'connection' => 'mysql',
        'base_date' => $baseDate,
        'models' => [],
    ]);

    $queries = [];
    foreach ($ids as $id) {
        $prepared = $runner->prepare($id, null, SlotMode::Noop);

        $queries[] = [
            'query' => $id,
            'sql' => $prepared['sql'],
            // Keys are the token names WITHOUT the leading colon; values are
            // the bound parameters in the runtime's own binding order.
            'bindings' => $prepared['bindings'],
            'literal_sql' => SqlBindings::toLiteralSql($prepared['sql'], $prepared['bindings']),
        ];
    }
} catch (AnalyticsException $exception) {
    fwrite(STDERR, 'golden-emit refused: '.$exception->getMessage()."\n");
    exit(1);
} catch (Throwable $exception) {
    fwrite(STDERR, 'golden-emit failed: '.$exception->getMessage()."\n");
    exit(1);
}

echo json_encode(
    [
        'dialect' => $dialect,
        'base_date' => $baseDate,
        'artifacts_path' => rtrim($artifacts, '/'),
        'queries' => $queries,
    ],
    JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE,
), PHP_EOL;

fwrite(STDERR, sprintf("emitted %d statements (dialect %s)\n", count($queries), $dialect));
