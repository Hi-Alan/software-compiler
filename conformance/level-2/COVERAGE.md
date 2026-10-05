# Level 2 executable coverage

Level 2 is cumulative: every Level 2 run first executes the frozen Level 1
suite, then the checks below.

| Clause | Gate | Executable evidence |
|---|---|---|
| `L2-SCOPE-001` | Cumulative closed Level 2 Core | Level 1 suite runs first; extension capabilities excluded |
| `L2-SER-001` | BIR 0.2 and strict 0.1 boundary | `negative/version-mismatch`, strict loader cases |
| `L2-PAT-001` | Closed Pattern object/params | Pattern unit tests; invalid/unknown params report `PAT-002` |
| `L2-KERN-001` | Principal, constraints and computed fields | target goldens; `negative/computed-editable` |
| `L2-EXPR-001` | CEL type checking and portable projection | QuoteLine goldens; expression negative cases |
| `L2-LIFE-001` | Lifecycle validation and projection | `conformance/level-2/lifecycle` goldens (normalized / CapIR / backend / frontend / diagnostics) via the `level2.lifecycle` check, plus `quote-to-cash` lifecycle goldens and the invalid/duplicate-transition negative cases |
| `L2-AUTH-001` | Ownership/RBAC monotone grants | permission IR golden, deny and unknown-action cases, Laravel acceptance |
| `L2-CONF-001` | Idempotence, diagnostics, projection, determinism, no-publish and generated targets | runner gates + CI generated-target jobs |
| `PROC-TRACE-001` | Target IR and diagnostic provenance | `TestTraceabilityMandatory` |
Presentation is not part of this matrix. Its independent evidence lives under
`conformance/extensions/presentation.x6` and runs only when explicitly requested.

## Reference-implementation regressions outside Level 2 Core

The following checks preserve implementation and extension behavior, but do
not add Level 2 Core requirements or contribute to its core check count.

| Capability | Executable evidence |
|---|---|
| Approval freezes update via non-monotonic interaction (`comp.approval_crud_adds_guard`) | `internal/pattern/registry_merge_test.go::TestApprovalFreezesUpdateViaInteraction`; `update` stays in the vocabulary and the guard credits `approval` as contributor |
| `replace_if` remains gated until at least two validated real use cases (`comp.replace_if`, P2 roadmap) | `internal/pattern/registry_merge_test.go::TestReplaceIfIsGatedUntilRealUseCases`; reserved, not enabled; cross-entity validation and a declarative override DSL remain deferred |
| Presentation Spec projection (`presentation.x6`) | `conformance/extensions/presentation.x6` goldens; run explicitly with `scc conformance --level all --extension presentation.x6` |
| Endpoint identity key is `(resource, path)`, so `crud + search` composes instead of colliding (`PAT-CONFLICT-001`) | `conformance/level-2/crud-search` golden via the `level2.endpoint_identity_key` check; `internal/pattern/registry_merge_test.go::TestCapabilityMergeRejectsConflictingClaims` keeps same-key shape divergence rejected. CapIR-only: `search`'s actions are unregistered in the Laravel overlay registry (RFC-0016 §9 F1, S3b) |
| Application-level unit / currency tables make `unit` and `currency` table references rather than opaque labels, and `money` / `quantity` lower to `bigint` with the scale read from the table (RFC-0017, BIR 0.4) | `conformance/level-2/unit-conversion` goldens via the `level2.unit_conversion` check; the four `negative/unknown-unit`, `negative/scale-exceeds-unit`, `negative/unknown-currency` and `negative/cross-dimension` cases pin the `KERN-009` diagnostics; `internal/bir/units_test.go` covers the table-consistency rules and `internal/render/pipeline/numeric_rounding_test.go` the `numeric.rounding` consumption point. The input carries 0-, 2- and 3-digit currencies so a compiler that ignored the table would render different bytes. Conversion itself is **not** asserted: the compiler emits no conversion expression, so `to_base` has no execution point (RFC-0017 batch 2 report, B8) |

The generated-target acceptance source is
`examples/quote-to-cash/acceptance/GeneratedLevel2Test.php`. CI executes it
against MySQL 8 and also runs Composer audit, Vue audit, typecheck, and
production build.
