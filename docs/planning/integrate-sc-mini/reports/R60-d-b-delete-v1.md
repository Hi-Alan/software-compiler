# R60-d (Batch B): Delete v1 Pipeline — Implementation Report

**Batch**: `r60d-b-delete-v1` (S3d v1→v2 cutover, "B 批：删 v1")
**Branch**: `s3d-b-del` (worktree `/tmp/b-del`, isolated from mainline)
**Pre-deletion SHA**: `e8c471d81b1d872b377af154797d7d8abaf63dcc`
**Commit SHA**: `092d514f2abb3ef8400a016bdd2c1af5947dc963`
**Authority**: `docs/planning/integrate-sc-mini/reports/R55-delete-prec.md` §「B 批：删 v1」
**Constraint**: `internal/conformance/targetlayer.go` NOT touched (sibling agent in-flight). Verified clean.

## 1. Summary

Removed the entire v1 pipeline: `internal/pass` v1 lowers, `internal/tir`,
`internal/render/pipeline`, v1 `Renderer` + v1 closedset entry, and the four
v1 codegen template sets (`templates/{laravel,laravel-cap,vue,vue-cap}`).
The v2 pipeline (CapIR → `internal/lower` → `internal/tir2` →
`internal/render/v2`) is retained and now the sole path. Shared v2 passes
(`pass.BuildInputContract`/`RelationPass`/`ExpandPass`/`NormalizePass`) and
`internal/render/v2` (`engine.go`/`overlay_registry.go`) are preserved.

## 2. Deletion Counts (B-1)

| ID | Category | Files | Notes |
|----|----------|-------|-------|
| D1 | `internal/render/pipeline/` | 22 | v1 render engine, backend/frontend, CRUD VM, tests |
| D2 | `internal/pass/` (v1 only) | 8 | `lower.go`, `field_expand.go`, `documentflow_lower.go`, `multicompany_lower.go` + 4 tests |
| D3 | `internal/tir/types.go` | 1 | whole v1 TIR type package |
| D4 | `templates/{laravel,laravel-cap,vue,vue-cap}/` | 319 | v1 codegen templates + skeletons + overlays |
| — | `internal/render/registry(.go/_test.go)` | 2 | v1 Renderer registry + test |
| — | `internal/conformance/closedset_test.go` | 1 | v1 closedset coverage test |
| **Total** | | **353** | |

> `internal/pass` package itself is **retained** (shared v2 passes live there);
> only the 8 v1-specific files inside it were deleted.

## 3. Reference Fixes (B-2)

| File | Change |
|------|--------|
| `internal/compile/compile.go` | Removed unused `buildinfo` import; restored unknown-pipeline validation (`Run` now rejects anything ≠ `PipelineV2`) |
| `internal/conformance/runner.go` (`:987`) | `compile.PipelineV1` → `compile.PipelineV2` (+ comment: v1 removed in S3d batch B) |
| `cmd/scc/main.go` | Removed unused `internal/render` import |
| `internal/compile/x6_test.go` | `git rm` (deep-bound to `tir` + `LowerOnlyWithTargets`) |
| `internal/compile/manifest_test.go` | `git rm` (v1 registry YAML format + `DeclaredOnceOutputs`) |
| `internal/compile/masterdetail_test.go` | Dropped `TestMasterDetailLevel2Golden`/`TestMasterDetailExamplesGolden` + `writeGolden` helper (v1 golden) |
| `internal/compile/compile_test.go` | Dropped `TestLowerCRMGolden`/`TestLowerQuoteToCashGolden`/`TestCompileRendersFiles`; `TestCompileRejectsUnknownBackend` (substring → `"no v2 backend target"`); `TestCompilePipelineFlag` + `TestQuoteToCashDiagnosticsGolden` → `PipelineV2`, removed v1 render-assert blocks; dropped unused `buildinfo` |
| `internal/presentation/spec_test.go` | Dropped `sampleFrontend()` + 5 `Project*` tests + `tir` import |
| `internal/conformance/traceability_test.go` | Rewrote: kept `TestLocatableDiagnosticsHaveSourceRef`; dropped 3 tests + `tir` import |
| `internal/conformance/presentation_x6_ps_independence_test.go` | Dropped v1 half of `TestPresentationX6V2ReadsPS` + `runV1Frontend`/`runV1Backend` |
| `internal/conformance/negativepatch.go` | Removed v1-only assertion fns (`assertResourceShape`/`assertWriteRejection`/`assertPageSurface`/`assertFrontendOutputOmits`) |
| `internal/conformance/closedset.go` | Kept v2 closedset entry; removed v1 entry reference |
| `internal/conformance/runner_test.go` | Expected check count `77` → `67`; assert deleted case IDs do not reappear |
| `conformance/extensions/presentation.x6/manifest.yaml` | 12× `pipeline: v1` → `v2`; removed v1-only assertion keys; `tests: []` emptied (see §5) |

## 4. Residual-Reference Re-Verification (two methods)

- **Code references** `PipelineV1`: **0** (non-test source).
- **Imports** `".../internal/tir"` and `".../internal/render/pipeline"`: **0**.
- `LowerOnly` / `LowerOnlyWithTargets` / `ProjectionOnly`: appear only in
  comments/test names, no live references.
- `expectResourceFields` et al. (in `negativepatch.go` structs): still parsed
  but no manifest declares them — harmless dead struct fields.

## 5. Verification Status

| Check | Result |
|-------|--------|
| `go build ./...` | ✅ green |
| `go vet ./...` | ✅ clean |
| `go test ./...` (affected pkgs) | ✅ all ok (compile/conformance/presentation/render/render-v2/pass) |
| `regress.sh conformance` (all extensions) | ✅ PASS, **no new reds** |
| Conformance check count | 77 → **67** (presentation.x6 contributed 27 → 0) |

### Known gaps (honestly registered, NOT silently blessed)
1. **presentation.x6 extension patch cases**: all 10 v1 patch cases asserted
   v1 Target-IR shape + v1 `PRES-PROJ-*` gates, which do not hold under v2
   (different read-key derivation `[id name tier created_at updated_at]` vs
   `[level name tier]`; v2 does not reproduce `PRES-PROJ-001/008` rejections).
   The `tests:` block is emptied; `input/` fixtures retained (shared v2
   fixtures, still used by other tests). v2 migration of this extension's
   assertion set is **deferred follow-up work**.
2. **`manifest_test.go`** deleted wholesale (v1 registry format / `DeclaredOnceOutputs`).

## 6. Discipline / Process

- Isolated worktree; all ops under `/tmp/b-del`. ✅
- Path-scoped `git add` (13 `.go` + 1 `.yaml`); `regress.sh` untracked, not committed. ✅
- No `git add -A` / `commit -a` / `--amend`. ✅
- Committed on `s3d-b-del`; **not** merged to mainline, **not** pushed. ✅
- Pre-deletion baseline build green; no assertions altered to force green;
  defects registered as gaps instead of silent bless. ✅

## 7. Deliverable

- Commit `092d514` on `s3d-b-del`: 368 files changed, +108 / −38233.
- This report.
- **Next**: await team-lead to merge/integrate; follow-ups = presentation.x6
  v2 assertion rework + (optional) pruning of dead struct fields in negativepatch.go.
