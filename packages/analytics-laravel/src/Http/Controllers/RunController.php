<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\AnalyticsException;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;
use SoftwareCompiler\AnalyticsLaravel\Support\SlotMode;

/**
 * POST <prefix>/session-analytics/run
 *
 * Two request shapes, one endpoint, because they are one question ("run this
 * analysis") asked of two different authorities:
 *
 *   { "query": "<id>", "fields": [...]?, "subject": ... }
 *       a query the build compiled and committed — what the dashboard's
 *       precompiled queries use;
 *
 *   { "spec": { "version": "0.1", "queries": [ … ] }, "fields": [...]?, "subject": ... }
 *       a session spec, compiled at request time by the released compiler
 *       program (D-36 #1). The response has the same shape either way.
 *
 * A request naming both is refused rather than resolved by precedence: picking
 * one silently would answer a question the caller did not ask, and the
 * difference between the two (a committed statement vs a freshly compiled one)
 * is exactly what a client might be trying to pin down.
 *
 * Refusals are explicit with a machine-readable code — never a silent empty
 * result. A session refusal carries the COMPILER's code verbatim
 * (`session_multi_query`, `unauthorized_field`, …), so a client can branch on
 * the same token the compiler emitted.
 */
final class RunController
{
    public function __invoke(Request $request, QueryRunner $runner): JsonResponse
    {
        $payload = $request->json()->all();

        $queryId = $payload['query'] ?? null;
        $spec = $payload['spec'] ?? null;

        if ($queryId !== null && $spec !== null) {
            return $this->error(
                'ambiguous_request',
                'A request names either a query id or a session spec, not both.',
                400,
            );
        }

        $fields = $payload['fields'] ?? [];
        if (! is_array($fields)) {
            return $this->error('invalid_fields', 'The fields member must be a list of field names.', 400);
        }

        if ($spec !== null && ! is_array($spec)) {
            return $this->error('invalid_spec', 'The spec member must be an analysis document.', 400);
        }

        if ($spec === null && (! is_string($queryId) || $queryId === '')) {
            return $this->error('missing_query', 'The request must name a query id or carry a session spec.', 400);
        }

        // The compile-time subject is a ROLE name (the compiler's authorization
        // pass is role-based). It is read off the request rather than derived
        // from the resolved user: a host whose resolver returns a model would
        // otherwise have its role silently guessed, and "guessed" here means
        // "authorized against the wrong column set".
        $subject = $payload['subject'] ?? '';
        if (! is_string($subject)) {
            return $this->error('invalid_subject', 'The subject member must be a role name.', 400);
        }

        try {
            $user = $this->resolveUser($payload);

            $result = $spec !== null
                ? $runner->runSession($spec, $subject, $user, array_values($fields), SlotMode::Sra)
                : $runner->run($queryId, $user, array_values($fields), SlotMode::Sra);
        } catch (AnalyticsException $exception) {
            return $this->error(
                $exception->errorCode(),
                $exception->getMessage(),
                $exception->status(),
                $exception->context(),
            );
        }

        return response()->json($result);
    }

    /**
     * @param array<string, mixed> $payload
     */
    private function resolveUser(array $payload): mixed
    {
        $subject = $payload['subject'] ?? null;
        $resolver = config('analytics.user_resolver');

        return $resolver !== null ? $resolver($subject) : $subject;
    }

    /**
     * @param array<string, mixed> $context
     */
    private function error(string $code, string $message, int $status, array $context = []): JsonResponse
    {
        return response()->json(['error' => $context + ['code' => $code, 'message' => $message]], $status);
    }
}
