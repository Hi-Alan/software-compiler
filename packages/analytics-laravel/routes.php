<?php

declare(strict_types=1);

use Illuminate\Support\Facades\Route;
use SoftwareCompiler\AnalyticsLaravel\Http\Controllers\CatalogController;
use SoftwareCompiler\AnalyticsLaravel\Http\Controllers\RunController;

/*
|--------------------------------------------------------------------------
| Analytics endpoints
|--------------------------------------------------------------------------
|
| The two endpoints the construction order names (D-36):
|
|   GET  <prefix>/session-analytics/catalog   the committed intersection, verbatim
|   POST <prefix>/session-analytics/run       run a committed query (a `query`
|                                             id) or a session spec (a `spec`
|                                             document) under SRA
|
| The prefix is a host parameter (config('analytics.prefix')), read once here
| at registration time. Neither route rewrites SQL: the run endpoint fills the
| compiler's predicate holes, binds the window parameters, executes, and
| shapes the response (zero-fill + field projection). Whether the statement
| came from the committed artifacts or from the session compiler program
| (D-36 #1), the guarding steps are the same code.
|
| Controllers are invokable single-action classes; the QueryRunner they need
| is resolved from the container (registered as a singleton by the provider).
*/

Route::prefix(config('analytics.prefix', 'api'))->group(function (): void {
    Route::get('session-analytics/catalog', CatalogController::class);
    Route::post('session-analytics/run', RunController::class);
});
