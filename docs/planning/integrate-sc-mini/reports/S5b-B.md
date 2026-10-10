# S5b-B — RFC-0020 Canonical Action Contract

Implementation report for the S5b-B code phase of RFC-0020 (Canonical Action
Contract). This file is appended batch-by-batch.

---

## B-4 — Six-ring gate, command effects, CAP-018

Scope: B-4 ONLY. No B-5 (vue), no B-6 (conformance `actions.x6`). The five
server-side predicate rings (authorization∩ownership∩field-security,
parameters, lifecycle case, preconditions, CEL/structured guards) are emitted
as integration hooks in the generated PHP; their runtime evaluation is the
B-6 behavioral layer.

### Deliverables

**(1) Six-ring gate — fixed order, short-circuit, first failing ring wins.**
- `internal/render/v2/actiongate.go` — `SixRingSpec` is the canonical ordered
  table (RFC-0020 §11, sole source of truth for error semantics):
  `authorization_denied/403`, `parameters_invalid/422`, `case_not_allowed/422`,
  `precondition_failed/422`, `guard_failed/422`, `binding_incomplete/422`.
  `EvaluateActionGate` runs rings in order and stops at the first failure.
- `templates/laravel.v2/overlays/action_controller.php.jet` — single unified
  `ActionController` whose `GATE` constant mirrors the same six rings in the
  same order; `run()` dispatches through them. Ring ordering is validated by
  the render smoke test (403 first, precedes `parameters_invalid`).
- Acceptance test `TestGateDoubleViolationReturnsAuthorization`: a request
  violating BOTH ring1 (authorization) AND ring4 (preconditions) returns
  `authorization_denied`/403 with only ring1 evaluated — first failing ring
  wins, later rings are NOT reached.

**(2) Command effects → S5 Declared Service, one transaction.**
- `ExecuteCommandEffects` + `RunAction` in `actiongate.go`: when an action's
  effect has `mode == "sync"`, the service `Contract::execute(...)` is invoked
  inside the same `Transaction`. `RunAction` commits on success and rolls back
  on ANY ring failure OR service error. Non-sync modes are skipped (out of
  scope). Service error codes pass through.
- PHP: `run()` wraps command effects in `DB::transaction`, invoking
  `App\Services\Generated\{Service}Contract::execute($args)`; bindings are
  mapped to service args by `bindInputs`.

**(3) CAP-018 active.**
- `internal/diagnostic/codes.go` — flipped `CAP-018` from `StatusReserved` to
  `StatusActive`; meaning now "an action effect references a service not
  declared in the capability registry (sc-mini SVC-008)".
- `internal/pass/contract.go` — detection inside `deriveEntityContracts`: when
  an effect's `service` is absent from the capability `services` map, append a
  `CAP-018` diagnostic and skip the effect.
- `internal/pass/contract_test.go` — `TestContractUndeclaredServiceEffectCAP018`
  asserts `ExpandPass` fails with exactly `CAP-018` on a command action that
  references `ghost_service`.

**(4) Tests.**
- `internal/render/v2/actiongate_test.go`: six-ring order/canonicality,
  per-ring code+HTTP, six negative categories, double-violation→authorization,
  short-circuit, all-pass, commit-on-success, roll-back-on-service-error,
  roll-back-on-gate-failure, effect stops-at-first-failure, skips non-sync.
- `internal/render/v2/action_controller_test.go`: `TestRenderActionControllerThroughLaravel`
  renders the REAL laravel.v2 target (command + transition actions on the wire
  contract) and asserts the six codes in order, `DB::transaction`,
  `sync_erp_order`, `ringBindingComplete`, and the command route registration.
  This exercises the laravel v2 render WITHOUT docker (render-error / smoke
  style). Runtime predicate evaluation of rings 1–5 is B-6.

### Wiring (golden-safe)
- `internal/projection/wire/actions.go` — added `Effects []ActionEffectWire`
  (omitempty) to `ActionShape`, populated by `AttachActions`. Confirmed the 6
  v2 IR golden examples declare no BIR `actions:` blocks, so this is
  golden-safe.
- `internal/render/v2/context.go` — `AppContext.Actions` carries
  `r.Wire.Actions`.
- `registry.yaml` / `target.v2.yaml` / `scc_api.php.jet` — register the
  `action_controller` overlay and the command route.

### Verification
- `go build ./...` — GREEN (B-1/B-2/B-3 gates unaffected).
- `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build` — scc built
  once into `/tmp/scc-regress/scc`.
- `regress.sh test ./internal/render/v2 ./internal/bir ./internal/pass ./internal/diagnostic ./internal/capir`:
  `PASS render/v2`, `PASS bir`, `PASS pass`, `PASS diagnostic`,
  `SKIP capir (no test files)`.
- **Falsification evidence (render smoke):** tampered the GATE code string
  `authorization_denied` → `authorization_BLOCKED_TAMPER` in
  `action_controller.php.jet`; `TestRenderActionControllerThroughLaravel` went
  RED (FAIL). Restored the string; test returned GREEN (ok). Proves the gate
  ordering/codes are genuinely emitted, not silently absent.

### Notes for downstream (B-6)
- The generated PHP leaves rings 1–5 as no-op integration hooks
  (`ringAuthorization`/`ringParametersValid`/`ringCaseAllowed`/`ringPreconditions`/
  `ringActionGuards`) returning null; B-6 wires the real runtime checks there.
  `ringBindingComplete` is implemented in PHP (fully derivable from bindings).
- `internal/diagnostic/codes.go` CAP-002 / CAP-PROJ-001 (declared-but-`usable_in`
  lacks `action_effect`, from RFC-0019 §8) remain for B-6.
