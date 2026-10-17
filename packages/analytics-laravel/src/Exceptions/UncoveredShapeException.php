<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Exceptions;

/**
 * The requested query id is not in the manifest, has no SQL for the configured
 * dialect, or its SQL file is missing — a shape this slice's golden does not
 * cover (D-36 #5, tail sentence).
 */
final class UncoveredShapeException extends AnalyticsException
{
    public function errorCode(): string
    {
        return 'uncovered_shape';
    }
}
