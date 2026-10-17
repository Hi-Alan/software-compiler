<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Exceptions;

use RuntimeException;

/**
 * Base for every refusal this package makes. A refusal is a 422-class answer
 * with a stable machine code, never a silent fallback: D-36's completion line
 * treats "uncovered shape silently executed" as a violation.
 */
abstract class AnalyticsException extends RuntimeException
{
    public function status(): int
    {
        return 422;
    }

    public function errorCode(): string
    {
        return 'analytics_error';
    }

    /** @return array<string, mixed> */
    public function context(): array
    {
        return [];
    }
}
