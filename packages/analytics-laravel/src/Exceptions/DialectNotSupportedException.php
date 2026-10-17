<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Exceptions;

/**
 * The configured dialect is outside this stage's closure: `mysql` for
 * production, `sqlite` for tests (D-36 #2). Everything else is refused.
 */
final class DialectNotSupportedException extends AnalyticsException
{
    public function __construct(string $dialect)
    {
        parent::__construct("Dialect [{$dialect}] is not supported; this stage accepts mysql (sqlite for tests).");
    }

    public function errorCode(): string
    {
        return 'dialect_not_supported';
    }
}
