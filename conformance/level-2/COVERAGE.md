# Level 2 executable coverage

Level 2 is cumulative: every Level 2 run first executes the frozen Level 1
suite, then the checks below.

| Gate | Executable evidence |
|---|---|
| BIR 0.2 and strict 0.1 boundary | `negative/version-mismatch` |
| CEL type checking and projection | QuoteLine goldens; `negative/invalid-expression`, `expression-wrong-type`, `unprojectable-expression` |
| Computed field write protection | frontend/backend goldens; `negative/computed-editable` |
| Lifecycle validation and projection | Quote lifecycle goldens; `negative/invalid-lifecycle`, `duplicate-transition` |
| Ownership and RBAC monotone grants | permission IR goldens and generated Laravel acceptance |
| deny/revoke rejection | `negative/permission-deny` |
| unknown RBAC action rejection | `negative/unknown-rbac-action` |
| Approval freezes update via non-monotonic interaction (`comp.approval_crud_adds_guard`) | `internal/pattern/registry_merge_test.go::TestApprovalFreezesUpdateViaInteraction`; `update` stays in vocabulary, guard credits `approval` as contributor |
| replace_if gated until ≥2 real use cases (`comp.replace_if`, P2 roadmap) | `internal/pattern/registry_merge_test.go::TestReplaceIfIsGatedUntilRealUseCases`; reserved, not enabled; cross-entity validator and declarative DSL deferred |
| deterministic compilation | runner determinism check |
| failed compile does not publish | runner no-publish check |
| Presentation Spec projection (X6) | `level-2/presentation` goldens: `scc compile` reads `presentation.yaml` and projects a compose column (`identity`, derived from `name`+`tier`) plus label/emphasis overrides onto the frontend IR |

The generated-target acceptance source is
`examples/quote-to-cash/acceptance/GeneratedLevel2Test.php`. CI executes it
against MySQL 8 and also runs Composer audit, Vue audit, typecheck, and
production build.
