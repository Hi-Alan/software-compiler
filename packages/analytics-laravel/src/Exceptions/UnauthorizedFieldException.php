<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Exceptions;

/**
 * The request names a field outside the catalog intersection (business
 * queryable fields ∩ current subject authorization). Refused, not ignored and
 * not nulled: an empty column would read as "no data".
 */
final class UnauthorizedFieldException extends AnalyticsException
{
    public function __construct(public readonly string $field)
    {
        parent::__construct("Field [{$field}] is not in the catalog intersection for this subject.");
    }

    public function errorCode(): string
    {
        return 'unauthorized_field';
    }

    /** @return array<string, mixed> */
    public function context(): array
    {
        return ['field' => $this->field];
    }
}
