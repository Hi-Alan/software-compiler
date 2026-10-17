<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use SoftwareCompiler\AnalyticsLaravel\Exceptions\UncoveredShapeException;

/**
 * The committed analytics.x6 artifacts — the ONLY inputs the host reads
 * (D-41 #2: multiple files allowed; the compiler is never re-run).
 *
 *   analytics.json           per-query params, columns (dim/measure), keys, rows
 *   catalog.json             the compile-time intersection, serialized verbatim
 *   analytics.slots.json     per-query predicate tokens (entity, alias, required)
 *   analytics.projection.json physical tables, dialect vocabulary, field authorization
 *   sql/<id>.<dialect>.sql   the statements to execute (with predicate holes)
 */
final class Artifacts
{
    private function __construct(
        public readonly string $path,
        public readonly array $manifest,
        public readonly array $catalog,
        public readonly array $slots,
        public readonly array $projection,
    ) {}

    public static function load(string $path): self
    {
        if (! is_dir($path)) {
            throw new UncoveredShapeException("Artifacts directory [{$path}] does not exist.");
        }

        return new self(
            path: rtrim($path, '/'),
            manifest: self::readJson($path, 'analytics.json'),
            catalog: self::readJson($path, 'catalog.json'),
            slots: self::readJson($path, 'analytics.slots.json'),
            projection: self::readJson($path, 'analytics.projection.json'),
        );
    }

    /** @return array<string, mixed>|null */
    public function query(string $queryId): ?array
    {
        foreach ($this->manifest['queries'] ?? [] as $query) {
            if (($query['id'] ?? null) === $queryId) {
                return $query;
            }
        }

        return null;
    }

    /** @return list<string> */
    public function queryIds(): array
    {
        return array_values(array_map(
            static fn (array $query): string => (string) $query['id'],
            $this->manifest['queries'] ?? [],
        ));
    }

    /** @return array<string, mixed>|null */
    public function slotsFor(string $queryId): ?array
    {
        foreach ($this->slots['queries'] ?? [] as $entry) {
            if (($entry['query_id'] ?? null) === $queryId) {
                return $entry;
            }
        }

        return null;
    }

    public function sqlFor(string $queryId, string $dialect): ?string
    {
        $file = $this->path.'/sql/'.$queryId.'.'.$dialect.'.sql';

        return is_file($file) ? (string) file_get_contents($file) : null;
    }

    public function tableFor(string $entity): ?string
    {
        foreach ($this->projection['tables'] ?? [] as $table) {
            if (($table['entity'] ?? null) === $entity) {
                return $table['table'] ?? null;
            }
        }

        return null;
    }

    private static function readJson(string $path, string $file): array
    {
        $full = $path.'/'.$file;

        if (! is_file($full)) {
            throw new UncoveredShapeException("Artifact [{$file}] is missing from [{$path}].");
        }

        $decoded = json_decode((string) file_get_contents($full), true);

        if (! is_array($decoded)) {
            throw new UncoveredShapeException("Artifact [{$file}] is not valid JSON.");
        }

        return $decoded;
    }
}
