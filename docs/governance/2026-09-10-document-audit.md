# 文档全量分类与落地审计报告

> **Doc-status:** snapshot
> **As-of:** 2026-09-10
> **Authority:** no（产出于主仓 `software-compiler`@main 的时点快照；本仓只继承其分类方法与冲突裁决，不继承其「文件处置」结论）

## 0. 适用范围（本仓收录说明）

本文件原产出于主仓 `software-compiler`，2026-10-21 收录进本仓作为 `doc-style.md` §1、§4 的事故依据。三点限制 MUST 先读：

1. **§8「文件处置」不适用于本仓。** 该节称「D/E/H 类关键文件已加 Doc-status 头」，本仓实测仅 1 个文件有该头部；本仓的头部回填进度以 `scripts/doc-style-lint.py` 基线为准。
2. **`PATTERN_PROGRESS.md` 在本仓不存在。** 该文件缺席时，`§1`、`§3`、`§8` 中与之相关的条目按「历史对象已移除」读。
3. **`output/` 是本仓生成物目录**，主仓原文写作 `outputs/`。其余路径引用按名称就近对应。

---

## 1. 执行摘要

仓库约 230+ 份项目 markdown（不含 `baselines/` 528 份基线工程文档）。核心问题不是缺文档，而是**同一事实有多套进度叙事**。本报告按八类分类，并对决策类文档给出：**已实现 / 已否定 / 审查过时 / 未实现 / 冲突** 五类结论。

**权威口径（固定）：**

1. 规范状态 → RFC Status + `docs/rfcs/README.md` + `spec/appendix-b-open-decisions.md`
2. 实现进度 → `docs/patterns/README.md` 机器块 + `DefaultRegistry()`（`status_index_test.go`）
3. `RFC accepted` ≠ 编译器 `implemented`

**Presentation 裁决：** DP v0 + `presentation.x6` 已接线；PS 全指令 / Interaction Expand / DP includes v1 **未做**。

---

## 2. RFC 与 appendix-b（批次 1）

| RFC | 规范状态 | 实现证据 | 审计结论 |
|-----|----------|----------|----------|
| 0001 权限组合代数 | accepted | rbac/ownership/sharing 组合纪律 | **已实现**（规范+部分 Expand） |
| 0002 传导横切 | accepted | propagation.go validation-only；master-detail controlled_by_parent | **部分**（纪律在 spec；L3-P 能力投影未做） |
| 0003 账本 | draft | ledger.go validation-only + CapIR 投影 | **未实现**（规范 draft） |
| 0004 Workflow 边界 | draft | approval+lifecycle；无自由 workflow | **已否定**自由图进 BIR（RFC 草案） |
| 0005 关系强度 | accepted | masterdetail.go + BIR strength | **已实现** |
| 0006 多租户 | draft | multicompany.go validation-only | **未实现** |
| 0007 i18n | draft | i18n 非 Pattern；localized_string 未进 Kernel 实现 | **未实现**；**已否定** i18n Pattern |
| 0008 extends | draft | 无 Kernel extends | **未实现** |
| 0009 sharing | accepted | sharing.go 已注册 + CapIR FieldGrants | **部分**（Expand 有；L2 Profile 未纳入；运行时 Phase 2） |
| 0010 lookup/X5/X6 | draft / scope-bounded | lookup.go；presentation+projection 接线 | **部分**（X5 draft；X6 v0 已做） |
| 0011 PS 默认 | draft | loader 未实现 | **未实现** |
| 0012 权限谓词子集 | draft | 自由 predicate 仍在 org-scope/sharing YAML | **未实现** |
| 0013 统一词表 | draft | OnDelete/角色词表仍分裂 | **未实现** |
| 0014 UserFinder | draft | approval 无 finder 注册表 | **未实现** |
| 0015 字段类型 | accepted | `internal/bir/field_types.go` BIR 0.3 | **已实现** |
| RFC-0XXX → **0016 候选** | proposal-draft | DP includes 深度参数化 | **未实现**（v0 已由 derive-data-projection 完成） |

**appendix-b 仍开放：** G1–G9、G11–G15（G10 accepted）、X3、X4；X7 informed；X8 draft。

---

## 3. 快照审查（批次 2）

| 文档 | 审计 | 说明 |
|------|------|------|
| `docs/审查-2026-07-28.md` | **过时** | 6 pattern / CRM 仅 crud / PS 未读 — 现 28 expander，X6 v0 已接线 |
| `docs/审查-pattern提案-2026-08-19/` | **部分过时** | S1 分叉缝等已吸收（bypass_to、merge_approval_events 等）；RFC-0012/0013 仍 draft |
| `pattern-review-2026-08-25.md` | **过时** | sharing/assignment「未注册」— 现已注册 |
| `pattern-review-production-2026-08-26.md` | **部分有效** | approval 线性步骤、pagination 移除 — 已执行 |
| `pattern-check-2026-08-26.md` | **过时** | 注册集已变 |
| `pattern-audit-2026-08-27.md` | **部分过时** | assignment P0 阻塞 — assignment.go 已存在 |
| `pattern-production-review-2026-09-10.md` | **误判为主** | sharing 未注册、assignment/audit-log 零 CapIR — 与 README/Go 不符 |
| `docs/spec-2026-07-28.md` | **过时** | 评估 0.2.0-draft |
| `docs/progress-2026-08-03.md` | **过时** | 理论成熟度快照 |
| `outputs/pattern-audit/*` | **过时** | 2026-08-27 时点；sharing.go 等已后续落地 |
| `docs/mvp/document-consistency-report.md` | **部分有效** | §1 Dual IR 已修正；§2 S1–S5 已在批次 4 收口 |

**08-19 S1–S7 吸收对照（摘要）：**

| 建议 | 状态 |
|------|------|
| S1 lifecycle×approval 分叉缝 | **已吸收**（bypass_to 等） |
| S2 权限谓词子集 RFC | **仍开放**（RFC-0012 draft） |
| S3 MAY 措辞确定性 | **已吸收**（audit-log merge 规则） |
| S4 静态组合校验 | **部分**（sequence reset×mask、propagation 环检测等已有） |
| S5 render_touches 义务键 | **仍开放** |
| S6 词汇统一 | **仍开放**（RFC-0013 draft） |
| S7 lifecycle 钉子 | **部分**（document-flow source_gate） |

**document-flow 参数冲突裁决：** BIR/Go 权威为 `from` / `action` / `preserve`（`documentflow.go`）；registry YAML 的 `source_entity` / `derive_action` 为**草案漂移**，待 registry 与 Go 对齐（非 BIR 作者面）。

---

## 4. 执行计划（批次 3）

| 文档 | 审计 |
|------|------|
| `.codebuddy/plans/cel-expression-decision` | **已实现** |
| `.codebuddy/plans/cel-runtime-eval-fix` | **已实现** |
| `.codebuddy/plans/fix-2_3-2_4-diagnostics-relation` | **已实现**（B/C/D 组明确不做） |
| `.codebuddy/plans/second-end-to-end-pattern` | **已实现** |
| `.codebuddy/plans/derive-data-projection-pass` | **已实现** |
| `.codebuddy/plans/close-p1-rfcs` | **已实现**（文档层） |
| `.codebuddy/plans/i18n_与多租户` | **已实现**（RFC 起草） |
| `.codebuddy/plans/完善_Interaction_Pattern` | **已实现**（理论文档） |
| `.codebuddy/plans/mof-layering-operational-template` | **已实现** |
| `.codebuddy/plans/ai-software-compilation-11` | **已实现** |
| `.codebuddy/plans/extend-lookup…(未完成)` | **superseded**（lookup 已实现哨兵/排序等） |
| `docs/planning/phase1-production-readiness.md` | **superseded**（assignment 等已与现状重叠） |
| `docs/superpowers/plans/2026-07-15-sra-laravel-authz.md` | **已实现** |
| `docs/superpowers/plans/2026-08-13-palantir-ontology-action-roadmap.md` | **仍开放** |
| `docs/field-type-system.md` | **已实现**（实施计划；RFC-0015 已 accepted） |
| `TODO.md` | **仍开放**（CI/发布/L2 conformance） |
| `outputs/conversation-plan/` M1 checklist | **归档**；不得提升为全局 TODO |

---

## 5. 入口一致性（批次 4）

已统一：**BM Spec 0.3.0-rc.1**、**BIR 0.2（L2 核心）/ 0.3（字段类型）**、**Laravel 12**、**npm ci**、**Presentation v0 / X6 已接线** 表述。详见 `README.md`、`MVP.md`、`AGENTS-01.md`、`conformance/README.md`、`docs/mvp/ir-mvp.md`。

---

## 6. 叙事与记忆（批次 5）

| 区域 | 处置 |
|------|------|
| `docs/blog/`、`theory/`（非 mda 草案） | **Living**；非规范 |
| `docs/whitepaper-software-compiler.md` | **Living**；成果数字 as-of 2026-08，见 DOC-MAP |
| `.codebuddy/memory/`、`.workbuddy/memory/` | **G 类**；不进导航 |
| `outputs/`、`.deeprun/knowledge/` | **生成物**；时点快照 |
| `baselines/` | **不治理** |

---

## 7. 冲突清单（已裁决）

1. **进度权威** → 只信 `docs/patterns/README.md` + Go  
2. **sharing** → RFC-0009 accepted + sharing.go 已注册（审查 C 级过时）  
3. **X6** → v0 已做 ≠ PS 全功能 / Interaction 未做  
4. **document-flow 参数** → Go `from/action` 为准  
5. **lookup 哨兵计划** → superseded  
6. **版本四源** → 以 spec/conformance 0.3.0-rc.1 为准  
7. **phase1 assignment P0** → superseded（已有 assignment.go）  
8. **field-type-system vs RFC-0015** → RFC accepted，计划为历史实施记录  

---

## 8. 文件处置（批次 6）

- D/E/H 类关键文件已加 **Doc-status** 头（见各文件文首）  
- `docs/PATTERN_PROGRESS.md` → **H 类**，非进度权威  
- `docs/DOC-MAP.md` → 活索引  
- `AGENTS.md` §6 → 增加 DOC-MAP 与 patterns 语义入口修正  

---

## 9. 仍开放的最高优先级（非本文档任务）

1. RFC-0012/0013 review → accepted  
2. registry YAML 与 Go 参数名对齐（spec drift）  
3. permission-propagation 能力投影  
4. G2 Action Contract（Palantir roadmap）  
5. TODO.md：CI 真跑、0.1.0 发布、L2 lifecycle/ownership conformance  
6. JSON Schema 运行期加载（07-28 审查 B 组，未决）
