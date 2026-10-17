# Analytics Laravel

Laravel runtime for compiler-produced analytics artifacts. It serves the
committed `catalog.json` verbatim and executes the committed
`sql/<id>.<dialect>.sql` statements, composing row- and field-level
authorization from [sra-laravel](../sra-laravel).

**The host never re-runs the compiler.** Every value the runtime needs —
including the catalog itself — is read from the committed artifacts at request
time. Nothing in this package recompiles business IR, re-derives projections,
or assembles SQL.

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

## Endpoints

```
GET  <prefix>/session-analytics/catalog   the committed intersection, verbatim
POST <prefix>/session-analytics/run       { "query": "<id>", "fields": [...]? }
```

`run` answers `{query, dialect, rows, zero_filled}`. Refusals are explicit
422s with a machine-readable `error.code`, never a silent empty result:

| code | when |
|---|---|
| `uncovered_shape` | the query id is not in the manifest, has no SQL for the dialect, or references a binding the manifest does not declare |
| `dialect_not_supported` | the dialect is outside the stage closure |
| `unauthorized_field` | a requested field is outside the catalog intersection |
| `unreplaced_slot` | a `:scc_auth_<n>` predicate token could not be filled |
| `analytics_error` | any other refusal from this package |

`missing_query` / `invalid_fields` are 400s (malformed request, not a refusal).

## What the runtime does at request time

1. **Validate the shape** — the query id must be in the manifest and have SQL
   for the configured dialect; a requested field must be in the intersection
   (catalog fields ∪ query measure columns).
2. **Fill the predicate holes** — each `:scc_auth_<n>` token is replaced by the
   current subject's row-visibility predicate, extracted from sra-laravel's
   authorizer through a probe query built with the compiler-given alias. With
   no authorization source the authorizer's own `0 = 1` is what lands in the
   statement. A token that cannot be filled refuses execution.
3. **Bind the window parameters** — anchors resolve against `base_date`
   (month → month start, year → year start, day/week → the base itself), then
   the offsets apply. Only the tokens the statement references are bound.
4. **Execute** the committed statement, byte for byte, with the holes filled.
5. **Zero-fill** closed-set dimensions — one row per declared key, in declared
   order, additive measures only (count/sum, no filter). Runtime-set dimensions
   are never filled; keys outside the declared closure are dropped.
6. **Project** the requested fields.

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
