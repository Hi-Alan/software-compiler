<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use SoftwareCompiler\AnalyticsLaravel\Exceptions\UnauthorizedFieldException;

/**
 * The field axis of the composition: a request may name the fields it wants
 * to see, and every named field must be inside the catalog intersection
 * (business queryable fields ∩ current subject authorization) or be a measure
 * column of the requested query. Anything else is refused — an unauthorized
 * field is not silently dropped, because a dropped column reads as "no data".
 */
final class FieldValidator
{
    /**
     * @param list<string> $fields requested fields ("Entity.field" or "field")
     * @param array<string, mixed> $query the manifest entry for the query
     * @param array<string, mixed> $catalog the committed catalog (the intersection)
     * @return list<string> the requested fields, unchanged
     */
    public function validate(array $fields, array $query, array $catalog): array
    {
        if ($fields === []) {
            return [];
        }

        $allowed = $this->allowedNames($query, $catalog);

        foreach ($fields as $field) {
            if (! is_string($field) || ! in_array($field, $allowed, true)) {
                throw new UnauthorizedFieldException(is_string($field) ? $field : (string) json_encode($field));
            }
        }

        return $fields;
    }

    /**
     * Projects executed rows onto the requested fields. A requested field that
     * passed validation but is not a column of this query's result is simply
     * absent — validation already refused everything the subject may not see.
     *
     * @param list<array<string, mixed>> $rows
     * @param list<string> $fields
     * @return list<array<string, mixed>>
     */
    public function project(array $rows, array $fields): array
    {
        if ($fields === []) {
            return $rows;
        }

        $wanted = [];
        foreach ($fields as $field) {
            $wanted[] = self::bareName($field);
        }

        return array_map(static function (array $row) use ($wanted): array {
            $projected = [];
            foreach ($wanted as $name) {
                if (array_key_exists($name, $row)) {
                    $projected[$name] = $row[$name];
                }
            }

            return $projected;
        }, $rows);
    }

    /**
     * @param array<string, mixed> $query
     * @param array<string, mixed> $catalog
     * @return list<string>
     */
    private function allowedNames(array $query, array $catalog): array
    {
        $allowed = [];

        foreach ($catalog['fields'] ?? [] as $field) {
            $entity = (string) ($field['entity'] ?? '');
            $name = (string) ($field['field'] ?? '');
            if ($name === '') {
                continue;
            }
            $allowed[] = $name;
            if ($entity !== '') {
                $allowed[] = $entity.'.'.$name;
            }
        }

        // Measures are computed columns of the precompiled query, not business
        // fields; they are not part of the catalog intersection.
        foreach ($query['columns'] ?? [] as $column) {
            if (($column['role'] ?? null) === 'measure') {
                $allowed[] = (string) ($column['name'] ?? '');
            }
        }

        return array_values(array_unique($allowed));
    }

    private static function bareName(string $field): string
    {
        $position = strrpos($field, '.');

        return $position === false ? $field : substr($field, $position + 1);
    }
}
