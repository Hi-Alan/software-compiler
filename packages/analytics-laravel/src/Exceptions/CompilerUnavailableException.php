<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Exceptions;

/**
 * The session path needs the released compiler program and cannot reach it.
 *
 * This is a deployment fault, not a request fault: the spec may be perfectly
 * valid and the endpoint simply has nowhere to send it. It is a 503 so a client
 * retries against a healthy instance instead of correcting a document that was
 * never read.
 */
final class CompilerUnavailableException extends AnalyticsException
{
    public function __construct(string $binary, string $reason)
    {
        parent::__construct("The analytics compiler [{$binary}] is unavailable: {$reason}.");
    }

    public function status(): int
    {
        return 503;
    }

    public function errorCode(): string
    {
        return 'compiler_unavailable';
    }
}
