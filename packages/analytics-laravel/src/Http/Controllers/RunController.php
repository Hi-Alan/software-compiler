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
 * Body: { "query": "<id>", "fields": ["Entity.field", …] (optional),
 *         "subject": <opaque, resolved by the host's user_resolver> (optional) }
 *
 * Refusals are explicit 422s with a machine-readable code — never a silent
 * empty result.
 */
final class RunController
{
    public function __invoke(Request $request, QueryRunner $runner): JsonResponse
    {
        $payload = $request->json()->all();

        $queryId = $payload['query'] ?? null;
        if (! is_string($queryId) || $queryId === '') {
            return $this->error('missing_query', 'The request must name a query id.', 400);
        }

        $fields = $payload['fields'] ?? [];
        if (! is_array($fields)) {
            return $this->error('invalid_fields', 'The fields member must be a list of field names.', 400);
        }

        try {
            $user = $this->resolveUser($payload);

            $result = $runner->run($queryId, $user, array_values($fields), SlotMode::Sra);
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
