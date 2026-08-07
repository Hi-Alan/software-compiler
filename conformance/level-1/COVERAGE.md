# Level 1 Conformance Coverage

> **Profile:** [BM Spec Level 1](../../spec/level-1-profile.md)  
> **Executable entry:** `scc conformance`

本矩阵把 Level 1 的每项规范要求映射到可执行证据。目录名即
`negative/` 或 `warnings/` 下的 case 名；正例 golden 位于
`quote-to-cash/expected/`。

| Clause | Profile requirement | Executable evidence |
|---|---|---|
| `L1-SER-001` | Public declaration, BIR `0.1`, closed serialization | `declaration`, `invalid-kernel`, `unknown-field` |
| `L1-PAT-001` | Level 1 PatternInstance is scalar `crud` only | `invalid-kernel`, `duplicate-pattern`, Pattern loader tests |
| `L1-KERN-001` | Required members, identifiers and uniqueness | `missing-required`, `invalid-kernel`, `duplicate-entity`, `duplicate-members` |
| `L1-KERN-002` | Field types and type-specific parameters | `unsupported-field-type`, `invalid-enum-values`, `invalid-field-parameters`, `missing-target` |
| `L1-REL-001` | Relation kinds, uniqueness and reciprocal pairing | `duplicate-edges`, `unpaired-reference`, `unpaired-collection`, `unsupported-relation` |
| `L1-HINT-001` | Hint warnings remain non-fatal | `warnings/unknown-hint`, `warnings/duplicate-hint` |
| `L1-NORM-001` | Defaults and idempotence | normalized golden, `positive.normalize_idempotence` |
| `L1-EXP-001` | CRUD expansion | `capability.ir.yaml` golden |
| `L1-DIAG-001` | Structured diagnostics; errors stop publish | diagnostic goldens, `negative.no_publish` |
| `L1-CONF-001` | Projection and complete-tree determinism | backend/frontend goldens, `positive.determinism` |
| `PROC-TRACE-001` | Target IR and diagnostic provenance | `TestTraceabilityMandatory` |
| `PAT-INV-001` | Pattern expansion preserves declared invariants | CRUD golden and Pattern contract tests |
| `PAT-CONFLICT-001` | Incompatible same-slot contributions fail | `registry_merge_test.go` conflict cases |

### Detailed case inventory

| Profile requirement | Executable evidence |
|---|---|
| BIR version `0.1` | `invalid-kernel` (`PROC-001`) |
| Closed serialization / unknown fields | `unknown-field` (`PROC-004`) |
| Required app/document members | `missing-required` (`KERN-007`) |
| Identifier shapes | `invalid-kernel` (`KERN-006`) |
| Entity uniqueness | `duplicate-entity` (`KERN-001`) |
| Field/member uniqueness | `duplicate-members` (`KERN-002`, `KERN-008`) |
| Pattern existence and uniqueness | `invalid-kernel`, `duplicate-pattern` |
| CRUD field precondition | `missing-required` (`KERN-007`; valid Kernel 后 `PAT-003` 不可达) |
| Supported Field types | `unsupported-field-type` (`KERN-009`) |
| Enum non-empty/unique values | `invalid-enum-values`, `invalid-field-parameters` |
| Type-specific `values` / `target` | `invalid-field-parameters` |
| Target referential integrity | `missing-target` (`KERN-003`) |
| One reference/collection per entity pair | `duplicate-edges` (`KERN-010`) |
| Reciprocal reference required | `unpaired-reference` (`KERN-011`) |
| Reciprocal collection required | `unpaired-collection` (`KERN-011`) |
| Level 1 Relation kind | `unsupported-relation` (`KERN-008`) |
| Unknown hint warning | `warnings/unknown-hint` (`KERN-005`) |
| Duplicate hint warning | `warnings/duplicate-hint` (`KERN-005`) |
| Warning does not stop compile | warning cases compile and emit `diagnostics.json` |
| Error stops Lower/Render | `negative.no_publish` executable check |
| Normalize defaults | `business.ir.normalized.yaml` golden |
| Normalize idempotence | `positive.normalize_idempotence` + unit regression |
| CRUD expansion | `capability.ir.yaml` golden |
| Backend/Frontend projection | `backend.ir.yaml`, `frontend.ir.yaml` golden |
| Full output determinism | `positive.determinism` complete tree comparison |
| Pattern merge permutation equivalence (`comp.permutation.semantic_equivalence`) | `internal/pattern/registry_merge_test.go::TestRegistryMergesCrudAndLookupInEitherOrder`（`crud × lookup` 两种 BIR 声明顺序 → 语义等价 CapIR）；运行期顺序不得决定合并胜负 |

`scc conformance` 必须全部通过才可维持 Level 1 声明。新增 Level 1 MUST
条款时，必须先在本矩阵登记并提供失败前的 conformance case。
