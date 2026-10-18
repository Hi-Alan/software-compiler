# Analytics Laravel

Laravel runtime for compiler-produced analytics artifacts. It serves the
committed `catalog.json` verbatim, executes either a committed
`sql/<id>.<dialect>.sql` statement or one the session compiler program produced
for the request, and composes row- and field-level authorization from
[sra-laravel](../sra-laravel).

**The host never re-implements the compiler.** A precompiled query reads every
value — including the catalog — from the committed artifacts at request time.
A session spec (`POST …/run` with a `spec`) is turned into SQL by the released
compiler program (`scc-analytics-session`, D-36 #1); PHP routes, authorizes,
binds, executes, zero-fills and projects, and never assembles SQL itself.

The dashboard's `/stats` and breakdown queries stay on the precompiled path:
they are compiled at build time and executed from `sql/`. The session path is
for a question composed at request time, not a replacement for the served ones.

## Install

尚未发布到 Packagist。从本 monorepo 用 path 仓库安装（与 `sra-laravel` 同级）：

```json
{
    "repositories": [
        { "type": "path", "url": "../sra-laravel" },
        { "type": "path", "url": "../analytics-laravel" }
    ],
    "require": {
        "software-compiler/analytics-laravel": "*"
    }
}
```

`composer.lock` is committed so the acceptance runs on pinned versions
(laravel/framework v12.70.0, orchestra/testbench v10.12.0, phpunit 11.5.57).

## Configuration

Published/merged as the `analytics` config group (see `config/analytics.php`):

| key | meaning |
|---|---|
| `artifacts_path` | directory holding `analytics.json`, `catalog.json`, `analytics.slots.json`, `analytics.projection.json`, `sql/` |
| `connection` | the database connection the committed statements run on |
| `dialect` | `mysql` or `sqlite` — the stage closure; anything else is refused before execution |
| `base_date` | the reference instant the window anchors resolve against (the committed corpus's `BASE`) |
| `prefix` | the route prefix (read when routes register, at boot) |
| `models` | projection entity → host Eloquent model, for the row-level probe query |
| `user_resolver` | `fn (mixed $subject): mixed` — resolves the request's subject; `null` means the subject itself |
| `compiler.binary` | the released session compiler program; unset means the session path answers 503 and the precompiled path keeps working |
| `compiler.app_path` | the application directory the program compiles a spec against |
| `compiler.templates_path` | templates root holding the target's storage vocabulary (default `templates`) |
| `compiler.backend` | target name to spell the SQL against (e.g. `laravel`); required when the templates root declares several backends |
| `compiler.protocol_version` | the request/response shape the host speaks (default `1`); a mismatch is refused |
| `compiler.timeout` | seconds to wait for an answer (default 10); a timeout is a 504 |

## Endpoints

```
GET  <prefix>/session-analytics/catalog   the committed intersection, verbatim
POST <prefix>/session-analytics/run       { "query": "<id>", "fields": [...]? }
                                          { "spec": { …analysis document… }, "fields": [...]? }
```

`run` answers `{query, dialect, rows, zero_filled}` the same way for both
bodies. A request naming both `query` and `spec` is refused (`ambiguous_request`)
rather than resolved by precedence.

A session spec is the same document shape `analysis.yaml` has, with exactly one
query and no `compare`. The compiler refuses anything else
(`session_multi_query`, `session_compare_unsupported`) instead of answering a
narrower question than the one submitted.

Refusals are explicit 422s with a machine-readable `error.code`, never a silent
empty result:

| code | when |
|---|---|
| `uncovered_shape` | the query id is not in the manifest, has no SQL for the dialect, or references a binding the manifest does not declare |
| `dialect_not_supported` | the dialect is outside the stage closure |
| `unauthorized_field` | a requested field is outside the catalog intersection, or the compiler refused a spec field |
| `unreplaced_slot` | a `:scc_auth_<n>` predicate token could not be filled |
| `analytics_error` | any other refusal from this package |

The session path forwards the compiler's own codes rather than re-labelling
them: `invalid_request` (400), `spec_version_unsupported`, `app_mismatch`,
`session_multi_query`, `session_compare_unsupported`, `spec_invalid`,
`unauthorized_field`, `dialect_not_supported` (422); `protocol_version_mismatch`,
`app_compile_failed`, `sql_generation_failed` (500); `compiler_unavailable`
(503); `compiler_timeout` (504). `spec_invalid` carries the compiler's
`diagnostics`, and `unauthorized_field` carries its `rejected_fields`.

`missing_query` / `invalid_fields` / `invalid_spec` / `invalid_subject` /
`ambiguous_request` are 400s (malformed request, not a refusal).

## What the runtime does at request time

0. **Obtain the statement.** A `query` id is looked up in the committed
   manifest and its SQL file for the configured dialect; a `spec` is compiled
   by the session compiler program (spec on stdin, one statement + column list
   + hole list back). The session answer is the same statement the build would
   have written for the same spec, because both go through the same Go
   lowering.
1. **Validate the shape** — the query id must be in the manifest and have SQL
   for the configured dialect; a requested field must be in the intersection
   (catalog fields ∪ query measure columns).
2. **Fill the predicate holes** — each `:scc_auth_<n>` token is replaced by the
   current subject's row-visibility predicate, extracted from sra-laravel's
   authorizer through a probe query built with the compiler-given alias. With
   no authorization source the authorizer's own `0 = 1` is what lands in the
   statement. A token that cannot be filled refuses execution. The session path
   takes its hole list AND its entity → physical-table map from the compiler's
   answer instead of `analytics.slots.json` / the projection (a session query
   may scan an entity the build never did); the fill itself is the same code.
3. **Bind the window parameters** — anchors resolve against `base_date`
   (month → month start, year → year start, day/week → the base itself), then
   the offsets apply. Only the tokens the statement references are bound.
4. **Execute** the statement, byte for byte, with the holes filled.
5. **Zero-fill** closed-set dimensions — one row per declared key, in declared
   order, additive measures only (count/sum, no filter). Runtime-set dimensions
   are never filled; keys outside the declared closure are dropped.
6. **Project** the requested fields.

### Compiler cost

The session program loads the application's front half (BIR → patterns →
snapshot) per invocation, because a one-shot program has no world to inherit.
That is the price of "one lowering for both paths"; a deployment that serves
many session queries should keep the program resident behind the same
stdin/stdout contract rather than relax the `app_path` input. Nothing in this
package caches a snapshot, and no snapshot is written to an artifact.

## Gates

- `vendor/bin/phpunit` — the value gate (every committed query executed against
  the committed seed, compared to `results.json`), catalog/field/row
  authorization, zero-fill and the two conservation identities, the window
  binder, the dialect and shape gates, the golden emitter. The seed is parsed
  out of the committed `internal/conformance/testdata/agui-e2e/gen_results.py`
  — there is no second copy of the corpus in this package.
- `scripts/analytics-mysql-gate.sh` — executes the committed MySQL statements
  on a real mysql:8.0 container and compares against `results.json`.
- `scripts/clean-install-acceptance.sh` — installs and runs the suite in a
  clean directory with no repo source mounted.
- `scripts/mutation-verify.py` — mutates each protected behavior and requires
  the suite to go red (the gates are proven load-bearing, not merely green).

## Row-level scope of the duration/median queries

`duration_by_stage`, `duration_decision_days` and `median_decision_days`
declare exactly one predicate slot, on the **outer** `Deal` relation. Their
inner `visits` aggregate (the correlated `MIN(visited_on)` subquery) carries no
slot token: the inner visits scan has **no row-level hole**, and the runtime
does **not** claim row-level full coverage for these queries — a subject who
can see a deal sees that deal's span computed over every visit of its
customer, including visits the subject cannot see. This is the accepted
behavior for this slice (D-41 #4); closing it is a compiler-side change.
