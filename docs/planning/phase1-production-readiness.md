# Phase 1: Production Readiness (75分内部工具可用计划)

> **目标**: 从当前 ~55分提升至 ~75分，交付可验证的企业级 CRM 完整功能闭环  
> **时间跨度**: 6周（标准节奏）  
> **范围**: Compiler Core 补全 + Pattern Coverage 修复 + Cross-Pattern Conflicts 清零  
> **验收标准**: `go test ./...` pass + `scc conformance --level all` pass + CRM 端到端 MySQL 8 验证通过

---

## 一、执行概览

### 当前基线 (55/100) vs 目标 (75/100)

| 维度 | 当前 | 预期 | 提升点 |
|------|------|------|--------|
| Compiler Core Pipeline | ✅ 70% | ✅ 80% | Conformance + golden tests 增量覆盖 |
| Pattern Execution Subset | ⚠️ 60% | ✅ 85% | 补全 assignment/field-security-deep/ownership-core/approval-alignment/lifecycle-field-rules |
| Cross-Pattern Conflicts | ❌ ~73% unresolved | ✅ ~20% unresolved | freeze+FLS AND + may_approve 合取生成 |
| Renderer (Laravel+Vue) | ✅ 75% | ✅ 78% | 微调试联 |
| SRA Runtime Integration | ⚠️ 40% | — | Phase 2 范围，Phase 1 不触及 |

### 核心策略: 精准修补，不动结构

所有目标改动均集中在 `internal/pattern/`、`capir/types.go`、`internal/mask/` 目录，**不涉及 Pipeline 架构变更、IR schema 变更或 Template 层重构**。风险可控。

---

## 二、任务分解 + 里程碑 WBS

### Timeline Overview

```
Week 1-2:   [P0-M1] Assignment Pattern (最高优先级阻塞项)
Week 2-3:   [P0-M2] Field-Security Deep (65%缺口补全)
Week 3-4:   [P0-M3] Ownership Core + Approval Alignment
Week 4-5:   [P1-M4] Lifecycle Field-Rules + CRUD-Behaviors
Week 5-5:   [P1-M5] Cross-Pattern Conflicts Resolution (freeze+FLS/AND)
Week 6:     [V-FIN] Verification Final + Documentation Sync + Conformance Patch
```

---

### Milestone M1: Assignment Pattern MVP (Week 1-2, Priority 🔴 P0-Critical阻塞)

**目标**: 实现 `internal/pattern/assignment.go` (~130行 Go)，解除 rbac / audit-log / notification 级联阻塞。

#### Task 1.1: CapIR Schema Extension

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M1-T1 | `capir/types.go`: 新增 `AssignmentCapabilities` struct + EntityCapabilities.Assignment字段 | `internal/capir/types.go` | ~30行 (+Add) |
| M1-T2 | `merge.go`: AssignmentCapabilities merge logic (action vocab union) | `internal/pattern/merge.go` | ~15行 (+Add) |

#### Task 1.2: Assignment Pattern Go实现

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M1-T3 | 创建 `internal/pattern/assignment.go` (~130行): <br>• PAT-002 validation (mode, actions closure)<br>• Action vocabulary injection: [assign, reassign, claim]<br>• CapIR AssignmentCapabilities projection<br>• Registry YAML params → Go struct mapping | `internal/pattern/assignment.go` (new file) | ~130行 (新建) |
| M1-T4 | 注册 assignment pattern: DefaultRegistry() insert | `internal/pattern/default_registry.go` | ~5行 (+Add) |

#### Task 1.3: Assignment Test Suite

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M1-T5 | `assignment_test.go`: <br>• Valid: mode=auto, actions full vocab<br>• Invalid: unknown action, empty mode<br>• CapIR projection verification | `internal/pattern/assignment_test.go` (new file) | ~120行 (新建) |

#### Task 1.4: Integration Verification

| # | 任务描述 | 执行命令 |
|---|----------|----------|
| M1-T6 | Run pattern tests | `go test -count=1 ./internal/pattern/...` |
| M1-T7 | Run full Go test suite | `go test -count=1 ./...` |
| M1-T8 | Conformance Level 2 | `go run ./cmd/scc conformance --level all` |
| M1-T9 | Compile CRM example + verify backend assignment-capable | `go run ./cmd/scc compile examples/crm -o output/e2e-m1 && cd output/e2m1/backend && composer install && php artisan migrate && php artisan test tests/Feature/AssignedTest.php` (如有) |

#### M1 验收标准  
- `assignment.go` 文件存在，~130行
- DefaultRegistry() 包含 assignment pattern
- PAT-002 / PAT-003 验证通过
- Action vocabulary [assign, reassign, claim] 正确投影到 CapIR
- **级联解除**: audit-log + notification 的 `hasPattern(ctx, "assignment")` 检测可触发

---

### Milestone M2: Field-Security Deep (Week 2-3, Priority 🔴 P0-GDPR Compliance)

**目标**: 补全 mask / exportable / searchable / storage / when / profiles 维度 (~150行 Go)。

#### Task 2.1: CapIR Schema Extension for Field Security Dimensions

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M2-T1 | `capir/types.go` `FieldGrant` struct extensions: <br>• MaskConfig (struct)<br>• Exportable bool<br>• Searchable bool<br>• StorageConfig (struct) + WhenOverrides ([]WhenOverride)<br>• ProfileName string | `internal/capir/types.go` | ~50行 (+Add) |
| M2-T2 | 5 new helper structs: `MaskConfig`, `ExportableConfig`, `SearchableConfig`, `StorageConfig`, `WhenOverride`, `ProfileConfig` | `internal/capir/types.go` | ~60行 (+Add) |

#### Task 2.2: Field-Security Pattern Implementation Extension

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M2-T3 | `field_security.go`: <br>• Parse mask config (PII降级, regex-based pattern)<br>• Parse exportable boolean<br>• Parse searchable boolean<br>• Parse storage config (encrypt_at_rest enum)<br>• Parse when overrides (time dimension)<br>• Profiles resolve to field-defaults<br>• CapIR FieldGrant projection for all new dimensions | `internal/pattern/field_security.go` | ~150行 (+Add) |
| M2-T4 | Registry YAML validation rules for new dimensions | `patterns/registry/field-security.yaml` (如有) | ~30行 (+Add) |

#### Task 2.3: Field-Security Test Suite Extension

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M2-T5 | `field_security_test.go`: <br>• Valid: mask=SSN with PII regex, exportable=false, searchable=false<br>• Invalid: storage=plaintext (when policy requires encryption)<br>• Invalid: when overrides beyond allowed time window<br>• CapIR projection verification for all 6 dimensions | `internal/pattern/field_security_test.go` | ~80行 (+Add) |
| M2-T6 | Compliance scenario test: GDPR-sensitive entity with PIIs + field-security overlay | `internal/pattern/field_security_gdpr_test.go` (new file) | ~50行 (新建) |

#### Task 2.4: Cross-Integration Verification

| # | 任务描述 |
|---|----------|
| M2-T7 | Verify audit-log storage encryption + import-export FLS linkage (L2P0 conflict resolution) |
| M2-T8 | Verify field-security mask projection to Vue table cell obfuscation in templates |

#### M2 验收标准  
- FieldGrant struct 有 MaskConfig, Exportable, Searchable, Storage, WhenOverrides, ProfileName
- All 6 dimensions 有 PAT-002 验证和 CapIR 投影
- GDPR compliance test passes (mask PII data at rest)
- **Cross-pattern fix**: storage encryption + import-export FLS linkage implemented

---

### Milestone M3: Ownership Core + Approval Alignment (Week 3-4, Priority 🔴 P0 + 🟠 P1)

#### Part A: Ownership Core Extensions

**目标**: required_owner / target:Group / investiture handover (~100行 Go)。

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M3-T1 | `ownership.go`: <br>• Parse `required_owner` flag (default false, true → entity must have owner)<br>• Parse `target: Group` predicate validation (+ Group principal support)<br>• Parse `investiture_handover` enum (reassign/unclaimed/escalate) with runtime semantics<br>• CapIR ownership.Capability extension | `internal/pattern/ownership.go` | ~100行 (+Add) |
| M3-T2 | `ownership_test.go`: <br>• Valid: required_owner=true + target=Group\n• Invalid: target=InvalidEnum<br>• Handover strategy verification (reassign/unclaimed/escalate valid states)| `internal/pattern/ownership_test.go` | ~60行 (+Add) |

#### Part B: Approval Alignment & May_Approve 合取生成

**目标**: 验证 +295 行合并质量，修复 may_approve 合取生成 (~80行 Go)。

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M3-T3 | **Verification first, implement second**:<br>• Review approval.go +295 line diff against Registry YAML<br>• Verify: struct fields = registry required params (when/skip_initiator/freeze_guard等)<br>• Identify divergences (if any) | `internal/pattern/approval.go` + `patterns/registry/approval.yaml` | Code review only, no code change initially |
| M3-T4 | 如存在 divergence: 修复 struct / params mapping | `internal/pattern/approval.go` | Variance-based (~0-80行) |
| M3-T5 | May_approve 合取逻辑补全 (approval + rbac + ownership monotone_OR intersection) | `internal/pattern/merge.go` (approval-capir merge block) | ~50行 (+Add) |

#### M3 验收标准  
- Ownership required_owner / target:Group handover strategies working
- Approval struct vs Registry YAML aligned (all params → Go fields)
- May_approve合取生成 CapIR FieldGrants correctly
- **Cross-pattern fix**: approval event merge into audit-log fully functional (already verified post-M1/M2)

---

### Milestone M4: Lifecycle Field-Rules + CRUD-Behaviors Fix (Week 4-5, Priority 🟠 P1)

**目标**: lifecycle field_rules / terminal CRUD restriction / optimistic_lock retry (~180行 Go)。

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M4-T1 | `lifecycle.go`: <br>• Parse `field_rules` (state → field-level CRUD restrictions)<br>• Terminal state CRUD restriction projection: terminal state → no update/delete via API<br>• Guards expression evaluation stub (when condition → pre-transition validation) | `internal/pattern/lifecycle.go` | ~120行 (+Add) |
| M4-T2 | `crud_behaviors.go`: <br>• Optimistic lock retry logic detection (version_field type-check: accept int/bigint/varchar + Go native)<br>• Version_field type validation fix (previous audit flag: accepts wrong types) | `internal/pattern/crud_behaviors.go` | ~40行 (+Add/Fix) |
| M4-T3 | Test suite extensions for lifecycle terminal + optimistic_lock retry | `internal/pattern/lifecycle_test.go`, `crud_behaviors_test.go` | ~50行 (+Add) |

#### M4 验收标准  
- Terminal state entity no update/delete (enforced by runtime via CapIR, not compiler directly — but CapIR must emit signal)
- Optimistic_lock version_field type accepts valid types (int, bigint, varchar), rejects invalid
- Lifecycle field_rules correctly projected to CapIR for downstream enforcement

---

### Milestone M5: Cross-Pattern Conflicts Resolution (Week 5, Priority 🟠 P1)

**目标**: 清零 L2P0 cross-pattern 冲突矩阵 (~73% unresolved → ~20%)。

| # | Conflict ID | 描述 | 任务映射 |
|---|-------------|------|----------|
| C-01 | freeze + field_security AND logic | lifecycle freeze_on_submit × field-security writable_by=false monotone_OR intersection | M2-T7 (freeze+FLS) |
| C-02 | may_approve合取生成 | approval + rbac + ownership monotone_OR intersection to CapIR | M3-T5 (may_approve) |
| C-03 | unified event vocab submit→approve→reject→audit trail | audit-log 已修复 (M1); approval去 CapIR 注入待验证; notification auto_subscribe仍依赖assignment | M1 + M3 完成后 verification |

#### Task 5.1: freeze + field_security AND 逻辑

| # | 任务描述 | 文件路径 | 预期改动量 |
|---|----------|----------|-----------|
| M5-T1 | `freeze_and_fieldsecurity.go` (new OR inline): <br>• Detect entity with lifecycle.freeze_on_submit + field-security writable_by=false <br>• AND logic → during transition, ALL writable fields locked (even those not in freeze list)<br>• CapIR: FreezeState + FieldLock union | `internal/pattern/freeze_fieldlock.go` (new file) OR inline to `merge.go` | ~80行 (+Add/Inline) |
| M5-T2 | Test: freeze_on_submit entity with multiple field-security overlay → all fields locked during submit transition | `internal/pattern/freeze_fieldlock_test.go` (new OR extend lifecycle/field_security test) | ~40行 (新建/扩展) |

#### Task 5.2: Audit-Log + Approval Event Vocab Union (Verification, already implemented post-M1/M3)

| # | 任务描述 |
|---|----------|
| M5-T3 | Verify: audit-log has mergedEvents = [state_change] ∪ approval.actionVocab (submit/approve/reject) |
| M5-T4 | Verify: notification auto_subscribe picks up mergedEvents from audit-log |

#### M5 验收标准  
- C-01 freeze + field_security AND logic verified via test
- C-02 may_approve合取生成 CapIR FieldGrants correctly
- C-03 unified event vocab chain: approval → notify → audit → notification (full pipeline)

---

### Milestone V-FIN: Verification Final (Week 6, Priority 🔴 Deliverable Gate)

**目标**: 全量验证 + 文档同步 conformance 补丁。

| # | 任务描述 | 验收标准 |
|---|----------|----------|
| V-T1 | `go test -count=1 ./...` — ALL PASS | 0 failures, 0 regressions |
| V-T2 | `go test -race ./...` — no race conditions detected | Race detector clean |
| V-T3 | `go vet ./...` — all clean | Vet clean |
| V-T4 | `scc conformance --level all` — 41 checks pass | Level 2 conformance green |
| V-T5 | `scc compile examples/crm -o output/e2e-fin` + backend migration + test pass | CRM CRUD + master-detail + lifecycle + ownership/rbac + assignment + field-security functional in generation |
| V-T6 | `scc compile conformance/level-2/quote-to-cash -o .artifacts-l2` + backend test pass | L2 multi-pattern acceptance passes |
| V-T7 | Frontend build: `npm ci && npm run typecheck && npm run build` | Frontend compiles without errors |
| V-T8 | Document sync: UPDATE patterns/README.md executable set, AGENTS.md §8.1 status_index_test block conformance level mention | README + AGENTS.md 已同步最新状态 (30+ pattern 实际实现) |
| V-T9 | Golden test update: if any IR shape changed, `scc conformance` golden files re-generated and committed | Golden files up-to-date |

#### Deliverable Checklist (Week 6 交付物)

- [ ] Compiler: `go version` + conformance green + CRM e2e verification pass
- [ ] Pattern coverage: 30+ pattern → **可执行 ~29 / validation-only ~4** (up from 27 exec + 7 val = 34 total, now 29 exec)
- [ ] Documentation: README.md §仓库结构摘要 updated; AGENTS.md §8.1 + §2 latest status
- [ ] New files created checklist: `assignment.go`, `freeze_and_field_lock.go` (or inline merge), test suite for each new/changed pattern

---

## 三、Risk Management

### Pre-Mortem Risk Log

| # | 风险描述 | 可能性 | 影响 | Mitigation 策略 |
|---|----------|--------|------|-----------------|
| R1 | `assignment.go` +295 行 approval 合并可能引起 merge() conflicts in `merge.go` | 中 | 高 | M4-T3: 先 git diff review 再修改; merge.go 改动分 PR isolation |
| R2 | Field-Security mask/storage/when 新 CapIR 字段影响旧版 Renderer template expectation | 低 | 中 | CapIR struct 扩展为 ADD ONLY, no field removal or rename; backward-compat by default nil checks |
| R3 | `freeze_on_submit` AND逻辑可能与现有 lifecycle transition logic conflict in generated Laravel code | 低 | 高 (blocking) | Freeze logic 仅通过 CapIR projection 传递意图给 Laravel runtime (非编译器直接 enforcing); Phase 2 SRA 运行时做最终执行 |
| R4 | Cross-pattern event vocab chain approval→audit→notification test fixtures need shared state / setup fixture across test packages | 中 | 低 | Use inline helpers within single `freeze_fieldlock_test.go`; avoid cross-package import cycles |
| R5 | Week 6 verification fails because of regression in unrelated pattern (e.g. master-detail golden file mismatch) | 高 | 中高 | 每个 milestone V-FIN 阶段做 incremental commit and test; don't batch everything to week 6 |

---

## 四、Milestone Dependency Graph

```
M1 (Assignment) ───────┐
                        ├──→ M2 (Field-Security Deep) ────┐
                        │                                   ├──→ M3 (Ownership + Approval) ────┐
                        │                                   │                                  │
M4 (Lifecycle CRD) ────────────────────────────────────────│←── Verification & Merge Layer
                        │                                   │                                  │
M5 (Cross-Pattern Conflict Resolution)<────────────────────┘──────────────────────────────────┘
        │
        ▼
    V-FIN  (Full Verification + Doc Sync)
```

**Dependencies**:  
- M2 depends on M1 only indirectly (assignment is pre-condition for audit-log merge verification)  
- C-01 (freeze+FLS) requires both lifecycle + field-security to be complete → M5
- C-02 (may_approve合取) requires approval struct alignment + rbac/ownership capability projection → M3 completion

---

## 五、验收标准 Summary (Definition of Done for Phase 1)

### Technical Gates

| Gate | Requirement | Metric |
|------|-------------|--------|
| Go Unit Tests | All new + existing tests pass | 0 failure, 0 regression |
| Race Detector | No data races detected | Clean race output |
| Conformance Level 2 | `scc conformance --level all` | 41/41 checks ✓ |
| Example Compilation | CRM + quote-to-cash compile successfully | No errors in pipeline output, golden tests pass |
| Generated Backend | Laravel 12 backend migration + test pass (MySQL 8) | `php artisan test` passes acceptance suite |
| Generated Frontend | Vue 3 / TDesign npm build successful | `npm run build` no errors |
| Pattern Coverage | Executable subset expanded from 27 → ~29 patterns | README.md 机器校验块 updated |

### Business / Product Gates

| Gate | Requirement | Verification |
|------|-------------|--------------|
| CRM Full Flow | Customer/Contact CRUD + lifecycle + ownership/rbac + assignment + field-security (mask sensitive fields) | end-to-end compile + runtime verification |
| GDPR Compliance Baseline | PII fields marked with field-security mask → CapIR projection present (runtime enforcement in Phase 2 SRA) | Unit test `field_security_gdpr_test.go` passes |
| Approval-Event Chain | approval submit/approve/reject events visible in audit-log + auto-trigger notification | Integration test passes (verification only, no new fixtures needed yet due to validation-only status of audit-log/notification) |

---

## 六、Next Steps After Phase 1

Phase 1 完成后, 编译器达到 **75分**，核心能力闭环。Phase 2 建议：

1. **SRA Laravel 运行时完全对接**: 权限运行时从旁路 → 与编译器 CapIR 直接联动
2. **audit-log CapIR 投影**: validation-only → 完整执行子集
3. **document-flow / ledger / snapshot / multi-company**: L3 pattern CapIR expansion
4. **import-export + field-security storage encryption linkage**: data security pipeline closure

预计 Phase 2: 8-12周, 从 75分 → 85+分 (企业级可交付标准)。

---

## 七、文件变更清单 (预期)

### Newly Created Files

| 文件 | 行数估计 | 描述 |
|------|----------|------|
| `internal/pattern/assignment.go` | ~130行 | Assignment MVP |
| `internal/pattern/assignment_test.go` | ~120行 | Assignment test suite |
| `internal/pattern/freeze_fieldlock.go` OR inline merge to `merge.go` | ~80行 | freeze + field-security AND logic |
| `internal/pattern/freeze_fieldlock_test.go` OR inline test | ~40行 | freeze+FLS verification |
| `internal/pattern/field_security_gdpr_test.go` | ~50行 | GDPR compliance scenario test |

### Modified Files

| 文件 | 改动量估计 | 描述 |
|------|-----------|------|
| `internal/capir/types.go` | ~240行 (+Add) | AssignmentCapabilities + FieldGrant dimensions (6 new fields, 5+ helper structs) |
| `internal/pattern/field_security.go` | ~150行 (+Add) | Parse mask/exportable/searchable/storage/when/profiles |
| `internal/pattern/ownership.go` | ~100行 (+Add) | required_owner/target:Group/handover strategies |
| `internal/pattern/approval.go` | ~0-80行 (fix/variance dependent) | Struct vs Registry alignment (post-review only) |
| `internal/pattern/lifecycle.go` | ~120行 (+Add) | field_rules/terminal CRUD restriction/guard expressions |
| `internal/pattern/crud_behaviors.go` | ~40行 (+Fix) | Optimistic lock version_field type-check fix |
| `internal/pattern/merge.go` | ~150行 (+Add) | merge logic for assignment/ownership/approval + freeze+FLS AND |
| `patterns/registry/*.yaml` | ~30行 (Add/Fix) | Field-security registry validation rules (if separate file needed) |

**总改动量估计**: ~1,420-1,590 行 Go (+新增 +修改)，约 6 个新文件，约 9 个修改文件。

---

## 八、Commit Strategy (Per Milestone)

遵循"小 PR + 每 PR 独立可验证"原则:

```
Milestone M1 (Week 1-2):
  commit 1: add assignment.go (~130行) + DefaultRegistry registration
  commit 2: extend CapIR for AssignmentCapabilities in types.go/merge.go
  commit 3: add assignment_test.go
  Verify before committing: all Go tests pass

Milestone M2 (Week 2-3):
  commit 1: extend FieldGrant + helper structs in capir/types.go (~240行)
  commit 2: implement field_security extensions in pattern/field_security.go (~150行)  
  commit 3: add field_security_test.go + field_security_gdpr_test.go

Milestone M3 (Week 3-4):
  commit 1: review approval.go vs registry.yaml, document divergences
  commit 2: fix ownership core extensions (required_owner/target/handover)
  commit 3: add may_approve合取 to merge.go

Milestone M4 (Week 4-5):
  commit 1: lifecycle field_rules/terminal CRUD projection
  commit 2: crud_behaviors optimistic_lock version_field type-check fix

Milestone M5 (Week 5):
  commit 1: freeze+FLS AND logic (if new file, else inline to merge.go)
  commit 2: event vocab chain integration verification
  Finalize: update README.md + AGENTS.md pattern executable set block

Milestone V-FIN (Week 6):
  commit 1: incremental test fixes / golden file patches
  commit 2: documentation sync
  commit 3: [tag] phase1-production-readiness-v75 (if tagging desired)
```

---

*本文档由 AI 自动生成，基于对项目当前状态的深度审查评估。可根据实际开发反馈调整里程碑粒度与时间预期。建议每周五做一次 30min Sprint Review：run tests + scan diff + update progress log under `.workbuddy/memory/YYYY-MM-DD.md`.*
