<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Http\Controllers;

use Illuminate\Http\JsonResponse;
use SoftwareCompiler\AnalyticsLaravel\Support\QueryRunner;

/**
 * GET <prefix>/session-analytics/catalog
 *
 * Serializes the committed catalog.json — the compile-time intersection of
 * business queryable fields and the declared subject's authorization. The
 * response carries no table or column names (D-36 #4).
 */
final class CatalogController
{
    public function __invoke(QueryRunner $runner): JsonResponse
    {
        return response()->json($runner->catalog());
    }
}
