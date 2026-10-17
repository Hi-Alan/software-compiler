<?php

declare(strict_types=1);

return [

    /*
    |--------------------------------------------------------------------------
    | Analytics artifacts (host reads, never recompiles)
    |--------------------------------------------------------------------------
    |
    | The directory holding the compiler-produced artifacts:
    |
    |   analytics.json            per-query params, columns (dim/measure), keys, rows
    |   catalog.json              the compile-time intersection, served verbatim
    |   analytics.slots.json      per-query predicate tokens (entity, alias, required)
    |   analytics.projection.json physical tables, dialect vocabulary, field authorization
    |   sql/<id>.<dialect>.sql    the statements to execute (with predicate holes)
    |
    | The host never re-runs the compiler: every value the runtime needs —
    | including the catalog itself — is read from these files (D-36 #4).
    */
    'artifacts_path' => env('ANALYTICS_ARTIFACTS_DIR', base_path('conformance/extensions/analytics.x6/expected')),

    /*
    |--------------------------------------------------------------------------
    | Execution
    |--------------------------------------------------------------------------
    |
    | The database connection the committed statements run on, the SQL dialect
    | (closed set: mysql, sqlite — anything else is refused before execution),
    | and the reference instant the window anchors resolve against. The
    | committed corpus's BASE is 2026-01-01; a host replaying a corpus with a
    | different base must declare it here, not in the SQL.
    */
    'connection' => env('ANALYTICS_DB_CONNECTION', 'mysql'),

    'dialect' => env('ANALYTICS_DIALECT', 'mysql'),

    'base_date' => env('ANALYTICS_BASE_DATE', '2026-01-01'),

    /*
    |--------------------------------------------------------------------------
    | Endpoint prefix
    |--------------------------------------------------------------------------
    |
    | The endpoints are `GET <prefix>/session-analytics/catalog` and
    | `POST <prefix>/session-analytics/run`. The prefix is read when routes are
    | registered (boot), so a host changes it here — not at request time.
    */
    'prefix' => env('ANALYTICS_ROUTE_PREFIX', 'api'),

    /*
    |--------------------------------------------------------------------------
    | Entity models
    |--------------------------------------------------------------------------
    |
    | Maps a projection entity (e.g. "Visit") to the host's Eloquent model. The
    | row-level slot fill builds its probe query FROM the entity's physical
    | table AS the compiler-given alias, on this model's connection, so grant
    | sources keyed on model class see the host's real models.
    |
    | An entity left unmapped falls back to an anonymous model over the
    | projection's physical table — correct for hosts whose authorization does
    | not discriminate by model class.
    */
    'models' => [
        // 'Visit' => \App\Models\Visit::class,
    ],

    /*
    |--------------------------------------------------------------------------
    | Request subject
    |--------------------------------------------------------------------------
    |
    | Resolves the request's subject (the entity SRA authorizes). Receives the
    | incoming Request; null means "no subject" — every row-level predicate
    | then degenerates to the authorizer's own deny-all (`0 = 1`).
    */
    'user_resolver' => null,

];
