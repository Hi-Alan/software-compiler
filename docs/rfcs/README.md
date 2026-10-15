# RFCs — Business Model Specification

本目录存放 BM Spec 的 RFC。流程与状态机见 [spec/08-versioning-and-evolution.md](../../spec/08-versioning-and-evolution.md) §4。开放决策登记见 [spec/appendix-b-open-decisions.md](../../spec/appendix-b-open-decisions.md)。

## 状态

```
draft → review → accepted → implemented → superseded
```

## Index

| RFC | Title | Closes | Status |
|-----|-------|--------|--------|
| [RFC-0001](RFC-0001-permission-composition-algebra.md) | Permission Composition Algebra | X1 | accepted |
| [RFC-0002](RFC-0002-permission-propagation-and-crosscuts.md) | Permission Propagation, Controlled-by-Parent, and Write-Scope Binding | SRA L3-P/L3-C/WSB 落点（非 appendix-b 单号） | accepted |
| [RFC-0003](RFC-0003-ledger-multi-bucket-balance.md) | Ledger — Multi-Bucket Balance from Immutable Events | G15 | draft |
| [RFC-0004](RFC-0004-workflow-bir-boundary.md) | Workflow–BIR Boundary | （非 appendix-b 单号；approval / 自由 workflow 划界） | draft |
| [RFC-0005](RFC-0005-relation-ownership-strength.md) | Relation Ownership Strength (Lookup vs Master-Detail) | X2 | accepted |
| [RFC-0006](RFC-0006-multi-company-tenancy.md) | Multi-Company / Multi-Tenant (数据切分轴 Pattern) | X7 | draft |
| [RFC-0007](RFC-0007-i18n-localization.md) | i18n & Localization (`localized_string`) | X8 | accepted（D-35；裁定在 §11；阶段 B 未派） |
| [RFC-0008](RFC-0008-entity-inheritance.md) | Entity Inheritance (Kernel `extends`) | G13 | draft |
| [RFC-0009](RFC-0009-instance-sharing-permission.md) | Instance-Level Sharing Permission | G10 | accepted |
| [RFC-0010](RFC-0010-lookup-expansion-enrichment-presentation.md) | Lookup Expansion · Enrichment (X5) · Presentation Spec Wiring (X6) | X5, X6 | draft（X5）/ scope-bounded（X6） |
| [RFC-0011](RFC-0011-pattern-presentation-defaults-and-interaction.md) | Pattern-Level Presentation Defaults & Interaction Patterns | 呈现层规范空白（非 appendix-b 单号） | draft（proposal-grade） |
| [RFC-0012](RFC-0012-permission-predicate-subset.md) | Permission Predicate Subset（权限谓词子集） | 横切（审查 2026-08-19 S2；修订 RFC-0001/0002 相关条目） | draft |
| [RFC-0013](RFC-0013-unified-cross-pattern-vocabulary.md) | Unified Cross-Pattern Vocabulary（删除行为 · 角色词表 · 生命周期钉子 · 主体与退化码） | 横切（审查 2026-08-19 S6/S7；修订 RFC-0005 §6.0/6.2、RFC-0010 §6.1） | draft |
| [RFC-0014](RFC-0014-user-finder-registry.md) | UserFinder Registry（审批人解析策略词表：契约式注册 · 词表解析 · 运行时执行） | 审批人路由词表空白（approval 判别联合之外的域解析策略无表达通道） | draft |
| [RFC-0015](RFC-0015-field-type-system.md) | Field Type System (decimal / money / quantity / address) | appendix-b §8.1 | accepted |
| [RFC-0016](RFC-0016-endpoint-identity-key.md) | Endpoint Identity Key in Pattern Composition (`resource` → `(resource, path)`) | 非 appendix-b 单号（Endpoint 身份键定义空白） | accepted |
| [RFC-0017](RFC-0017-unit-conversion.md) | Unit Table and Numeric Rounding (计量单位表 · 数值舍入) | ADR-0001 §14ter Q15 补充裁决；修订 RFC-0015 的 quantity 分支（不关闭 X9 整体） | accepted |
| [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) | Reporting Pattern 承载 Metrics、Ranges、Dimensions、Breakdowns（报表度量 · 窗口 · 分组） | ADR-0001 §5 D-met-1..4 / D-bd-1..3；§14 Q5（跨实体同名 range） | accepted |
| [RFC-0019](RFC-0019-declared-service-export.md) | Declared Service（契约重写 · 实现只写一次）与 export 导出投影 | [BCT.md](../../theory/BCT.md) §5 第 164 行缺口（命名扩展点在重编译中幸存） | accepted |
| [RFC-0020](RFC-0020-action-contract.md) | Canonical Action Contract（G2 声明半边：crud 子集 · 合并 · 统一端点 sync 半边） | appendix-b G2 的**声明半边**（事件半边推迟） | accepted |
| [RFC-0021](RFC-0021-accumulating-effect.md) | Accumulating Effect（声明式跨记录累计） | `capability-matrix.md` 的 `transition_hooks`（窄槽） | draft |
| [RFC-0022](RFC-0022-remaining-bir-concepts.md) | Remaining BIR Concepts（剩余三概念：Scopes · ViaChain · 序关系） | `00-decisions.md` §7 命名切片剩余部分（Scopes）；`code-mapping.md` §4.10 `SCP-*` 落点确认 | accepted |
| [RFC-0023](RFC-0023-bir-temporal-types.md) | BIR Temporal Types (`date` / `datetime`) | G14（部分）；提升 RFC-0015 §9 的 date/datetime 一半 | accepted |
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) | sc-mini → software-compiler 整合底座决策（sc-mini 机制吸收与重新设计的范围） | （非 appendix-b 单号；sc-mini 整合计划 §0–§12 的父项目正式记录） | accepted |

> **消歧（编号争用）**：`spec/03-rfc/0023-pipeline-arch-review.md` **不在本索引内**，与本索引的
> [RFC-0023](RFC-0023-bir-temporal-types.md) **无关**——它是 `8287ce2` 引入的**未归属（unattributed）历史草稿**，
> 内容为 sc-mini `c7ca4aa..HEAD` 29 次提交的管线架构审查，`docs/planning/integrate-sc-mini/reports/workspace-closure-2026-10-08.md:63`
> 已记为「**无关草稿**」。**本索引只登记 `docs/rfcs/` 下的 RFC**；`spec/03-rfc/` 不在登记范围内，
> 该目录内的编号与本索引无对应关系。

规划中的扩展机制 RFC（尚未起草）：Pattern Registry + L1 声明式 Expand DSL — 见 [extension-mechanism.md](../extension-mechanism.md) §12。

## Authoring

新 RFC MUST 使用下一序号 `RFC-NNNN`，文件名 `RFC-NNNN-<kebab-title>.md`，并包含 08 §4.2 要求的全部章节。

### 伴随文档（对已定稿 RFC 的同号补充件）

对已定稿 RFC 的**修订提案**与**决策材料**（现存两例：`RFC-0020-revision-ownership-ring.md`、`RFC-0021-decision-brief.md`）
按项目惯例**单独追加**为同目录下的伴随文档，命名为「`RFC-NNNN-<用途后缀>.md`」：

- ✅ 它们 **不是** RFC 本体：只声明**用途 / 性质**（如「修订提案 …… 本提案不改原文」「决策辅助，不修改正文」），
  **不声明** `draft → review → accepted → implemented → superseded` 生命周期状态
  ⇒ ⛔ **不在上方 Index 单列行**（Index 只登记 RFC 本体）。
- ✅ 它们**不占用** RFC 序号：`RFC-NNNN` 仍指其对应的 RFC 本体，同名伴随件可有多份。
- ✅ 修改 RFC **正文**仍须走 [08 §4](../../spec/08-versioning-and-evolution.md) 的流程；
  伴随文档本身不改原文，裁决通过后以**勘误节**形式落回正文。
