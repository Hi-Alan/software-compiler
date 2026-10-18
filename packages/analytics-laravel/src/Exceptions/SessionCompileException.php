<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Exceptions;

/**
 * The compiler program refused a session spec, or answered a shape this host
 * cannot run.
 *
 * The refusal CODE is carried through verbatim — `session_multi_query`,
 * `unauthorized_field`, `spec_version_unsupported`, `dialect_not_supported`,
 * and the rest of the program's closed set. Rewriting it into one local token
 * would throw away the only thing a client can branch on, and the host has no
 * standing to reinterpret a verdict it did not make.
 *
 * The diagnostics and rejections the program sends are carried in the context,
 * for the same reason: "unauthorized" without the field and the basis is not an
 * answer a caller can act on.
 */
final class SessionCompileException extends AnalyticsException
{
    /**
     * @param array<string, mixed> $context
     */
    public function __construct(
        private readonly string $code,
        string $message,
        private readonly int $httpStatus,
        private readonly array $context = [],
    ) {
        parent::__construct($message);
    }

    /**
     * Builds the exception from the program's `error` envelope.
     *
     * The status mapping is the host's judgement about who can fix the
     * problem, not a restatement of the code:
     *
     *   400  the request itself is malformed;
     *   422  the caller's document or subject is wrong (the common case);
     *   500  the deployment is wrong (a spec/compile fault on the server side);
     *   504  the deployment did not answer in time.
     *
     * @param array<string, mixed> $error
     */
    public static function fromEnvelope(array $error): self
    {
        $code = is_string($error['code'] ?? null) && $error['code'] !== ''
            ? $error['code']
            : 'compiler_failed';
        $message = is_string($error['message'] ?? null) && $error['message'] !== ''
            ? $error['message']
            : 'The analytics compiler refused the session spec.';

        $context = [];
        if (is_array($error['diagnostics'] ?? null) && $error['diagnostics'] !== []) {
            $context['diagnostics'] = $error['diagnostics'];
        }
        if (is_array($error['rejected'] ?? null) && $error['rejected'] !== []) {
            $context['rejected_fields'] = $error['rejected'];
        }

        return new self($code, $message, self::statusFor($code), $context);
    }

    private static function statusFor(string $code): int
    {
        return match ($code) {
            'invalid_request' => 400,
            'protocol_version_mismatch', 'app_compile_failed', 'sql_generation_failed', 'compiler_failed' => 500,
            'compiler_timeout' => 504,
            'compiler_unavailable' => 503,
            default => 422,
        };
    }

    public function status(): int
    {
        return $this->httpStatus;
    }

    public function errorCode(): string
    {
        return $this->code;
    }

    /** @return array<string, mixed> */
    public function context(): array
    {
        return $this->context;
    }
}
