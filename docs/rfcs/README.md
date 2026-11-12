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
| [RFC-0007](RFC-0007-i18n-localization.md) | i18n & Localization (`localized_string`) | X8 | accepted（D-35；§11 阶段 B 已交付，0.6） |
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
| [RFC-0025](RFC-0025-presentation-spec-x6.md) | Presentation Spec (X6)：交互面、页面几何与作者契约 | GAP-PRESENT-1…7 | accepted（§7.2–§7.4 已吸收进 [spec/11](../../spec/11-presentation-authoring.md)） |
| [RFC-0026](RFC-0026-analytics-track.md) | Analysis Track：`analysis.yaml` 编译期契约、产物与宿主运行时接缝 | GAP-ANL-01、GAP-ANL-02 | accepted（§5–§8 已吸收进 [spec/12](../../spec/12-analytics-track.md)） |
| [RFC-0027](RFC-0027-data-projection.md) | Data Projection（L1–L4）与授权分拣 | GAP-PERM-1 | draft |
| [RFC-0032](RFC-0032-layered-conformance.md) | Layered Conformance（T0/T1/T2、target 委托、skipped 计分、Level 推导、once/ABI 所有权） | GAP-INFRA-4/5/8/9/10、STALE-INFRA-1 | accepted |
| [RFC-0033](RFC-0033-interaction-shell-machine-declaration.md) | Interaction Shell 机器声明与 Expand 落点 | interaction shell 无机器形态 | draft |
| [ADR-0001](ADR-0001-integrate-sc-mini-foundation.md) | sc-mini → software-compiler 整合底座决策（sc-mini 机制吸收与重新设计的范围） | （非 appendix-b 单号；sc-mini 整合计划 §0–§12 的父项目正式记录） | accepted |

## 规范落点台账

权威顺序见 [spec/README.md §1.1](../../spec/README.md)：Level Profile → `spec/` 正文 → 被 Profile 纳入的 accepted RFC。**同一条 MUST 最终以 `spec/` 为唯一现行法律**；RFC 在 `implemented` 后应改为指向 spec，不再并列完整 Normative Text（见 [spec/08 §4.2](../../spec/08-versioning-and-evolution.md)）。

| 落点标记 | 含义 | 对外口径（D-47 Q1） |
|----------|------|---------------------|
| **双源，待收口** | `spec/` 已吸收摘要或正文，RFC §6 仍保留完整 MUST；尚未标 `implemented` | 符合性声称以 **`spec/` 正文为准**；RFC §6 为决策档案，不得与 spec 并列作第二份 MUST |
| **已收口（spec 正文）** | Normative 已写入 `spec/`；RFC §6 已改为 Informative 指针 | 同左；RFC 仅作追溯 |
| **accepted 未吸收** | RFC `accepted`，规范正文尚未写入（阶段 B 未派） | **不得**声称符合该 RFC 的 Normative；超前实现视为实验产物 |
| **Profile 外** | RFC `accepted`，但当前 Level Profile 未纳入，不得增加现行符合性要求 | **不得**增加当前 Level 的符合性要求（见 [spec/README.md §1.1](../../spec/README.md)） |
| **RFC 决策** | `draft` 或 informative；`spec/` 仅登记 / 摘要 | 仅登记 / 摘要，非现行 MUST |
| **非 spec 正文** | 主要落点在 registry、实现或 theory | 符合性看 `spec/`；registry/实现为伴随物 |
| **伴随文档（第四档）** | 修订提案 / 决策材料；无 RFC 生命周期状态 | **Informative**；结论仅作裁决输入；**裁决落地以本体勘误回写为完成标志** |

| RFC | Status | 规范落点 | 主要 spec / 其它落点 |
|-----|--------|----------|----------------------|
| 0001 | accepted | **已收口（spec 正文）** | [03-patterns §3.2.1](../../spec/03-patterns.md)；RFC §6 为指针 |
| 0002 | accepted | **已收口（spec 正文；Profile 外）** | [03-patterns §3.2.2](../../spec/03-patterns.md)（未纳入 Level 2 Core）；RFC §6 为指针 |
| 0003 | draft | RFC 决策 | appendix-b G15；[ledger pattern](../../docs/patterns/ledger.md) |
| 0004 | draft | RFC 决策 | [07-conformance §3](../../spec/07-conformance.md) 边界引用 |
| 0005 | accepted | **已收口（spec 正文）** | [02-kernel §2.5.1](../../spec/02-kernel.md)；RFC §6 为指针 |
| 0006 | draft | RFC 决策 | [03-patterns inventory](../../spec/03-patterns.md) |
| 0007 | accepted | **已收口（spec 正文 + §11 静态轨）** | [02-kernel §2.4](../../spec/02-kernel.md)、appendix-b X8；RFC §11.1.1 坐标代数；§11 阶段 B 已交付 |
| 0008 | draft | RFC 决策 | [02-kernel §2.2](../../spec/02-kernel.md) 提案引用；§7 Unspecified |
| 0009 | accepted | **Profile 外** | [03-patterns](../../spec/03-patterns.md)（未纳入 0.3.0-rc.1 Profile） |
| 0010 | draft / scope-bounded | RFC 决策 | [02-kernel §4](../../spec/02-kernel.md)、theory/PRESENTATION |
| 0011–0014 | draft | RFC 决策 | [03-patterns](../../spec/03-patterns.md) 摘要或 pattern 文档 |
| 0015 | accepted | **已收口（spec 正文）** | [02-kernel §2.4](../../spec/02-kernel.md)、[level-2-profile §8](../../spec/level-2-profile.md)；quantity 由 0017 修订 |
| 0016 | accepted | **已收口（spec 正文）** | [03-pattern-composition §3.2](../../spec/03-pattern-composition.md)；RFC §5 为指针 |
| 0017 | accepted | **已收口（spec 正文）** | [02-kernel §2.4.1–2.4.2](../../spec/02-kernel.md)、level-2-profile |
| 0018 | accepted | **非 spec 正文** | [patterns/registry/reporting.yaml](../../patterns/registry/reporting.yaml)、实现；本代仅运营统计面（交叉表 / 财年 / 层级 = Level 3 候选 / S7a） |
| 0019 | accepted | **accepted 未吸收** | [05-actions](../../spec/05-actions-and-capabilities.md) 的 service 形仍为 Future Level 3；RFC §11 为闭集与 `once` 勘误 |
| 0020 | accepted | **accepted 未吸收** | [02-kernel §2.6](../../spec/02-kernel.md)、05-actions 待阶段 B；RFC §14.1 已回写 403 / ring 1 勘误 |
| 0021 | draft | RFC 决策 | capability-matrix；决策材料见伴随文档（选项已标追认项） |
| 0022 | accepted | **accepted 未吸收** | kernel §2.6、search/reporting registry 待阶段 B；§6 已补 `via` 词条引用 |
| 0023 | accepted | **已收口（spec 正文）** | [02-kernel §2.4](../../spec/02-kernel.md)、appendix-b G14（部分）、level-2-profile |
| 0025 | accepted | **已收口（spec 正文；§7.2–§7.4；Profile 外）** | [11-presentation-authoring](../../spec/11-presentation-authoring.md)；RFC §7.2–§7.4 为 informative 指针，§7.0/§7.1/§7.5 仍为 RFC 条款；逐码条件以 `spec/11 §5` 为准（`PRES-030/032/058` 随 §7.5 未吸收；命名空间登记 `spec/06 §5.3`）；分析族 `PRES-033…069` 另属 [spec/12](../../spec/12-analytics-track.md)；实现 `internal/presentation`、`internal/layouttree`；`conformance/extensions/presentation.x6` 待补用例 |
| 0026 | accepted | **已收口（spec 正文；§5–§8；Profile 外）** | [12-analytics-track](../../spec/12-analytics-track.md)；RFC §5–§8 为 informative 指针；逐码条件以 `spec/12 §7` 为准（命名空间登记 `spec/06 §5.3`）；分析轨定级仍为 L3 候选（`spec/07 §4.4` 只记落点）；实现 `internal/analytics`、`internal/analytics/cmd/scc-analytics-session`、`packages/analytics-laravel`；语料 `conformance/extensions/analytics.x6` |
| 0027 | draft | **已收口（spec 正文）** | [09-data-projection](../../spec/09-data-projection.md)；RFC §2 为指针；`PRES-PROJ`/`WIRE` 命名空间与状态已由 `spec/06 §5.3` 登记（4.7） |
| 0032 | accepted | accepted 未吸收（`spec/07 §4.4` 为 Normative 指针 + 核心边界 + 映射摘要） | [07-conformance §4.4](../../spec/07-conformance.md)、§5.1 术语；Level 推导 / once-ABI / manifest / scenario / CLI 完整 MUST 待阶段 B |

> **D-47 Q1 收口批（2026-10-19）口径：** 「已收口」仅指该 RFC 的 Normative 节已改为
> Informative 指针、且 `spec/` 正文已承载对应 MUST；**不**表示 RFC 状态升级为 `implemented`。
> `0019` / `0020` / `0022` 因 `spec/05` 章首仍为 Future Level 3、`spec/02 §2.6` 仍 Unspecified，
> 保持 **accepted 未吸收**；超前实现只能视为实验产物。

> **消歧（编号争用）**：原 `spec/03-rfc/0023-pipeline-arch-review.md` 曾误用「RFC-0023」标题，**不在本索引内**，
> 与本索引的 [RFC-0023](RFC-0023-bir-temporal-types.md) **无关**。该稿已移出规范树，归档为
> [`sc-mini-pipeline-arch-review-2026-10-05.md`](../planning/integrate-sc-mini/reports/sc-mini-pipeline-arch-review-2026-10-05.md)
>（`8287ce2` 引入的 unattributed 审查报告）。**本索引只登记 `docs/rfcs/` 下的 RFC**。

规划中的扩展机制 RFC（尚未起草）：Pattern Registry + L1 声明式 Expand DSL — 见 [extension-mechanism.md](../extension-mechanism.md) §12。

## Authoring

新 RFC MUST 使用下一序号 `RFC-NNNN`，文件名 `RFC-NNNN-<kebab-title>.md`，并包含 08 §4.2 要求的全部章节。

### 伴随文档（对已定稿 RFC 的同号补充件）

对已定稿 RFC 的**修订提案**与**决策材料**（现存两例：`RFC-0020-revision-ownership-ring.md`、`RFC-0021-decision-brief.md`）
按项目惯例**单独追加**为同目录下的伴随文档，命名为「`RFC-NNNN-<用途后缀>.md`」：

**伴随文档双闸门（D-29）：** 时序闸门 + 完备性闸门；另设落地闸门（D-47 Q1）。

- ✅ 它们 **不是** RFC 本体：只声明**用途 / 性质**（如「修订提案 …… 本提案不改原文」「决策辅助，不修改正文」），
  **不声明** `draft → review → accepted → implemented → superseded` 生命周期状态
  ⇒ ⛔ **不在上方 Index 单列行**（Index 只登记 RFC 本体）。
- ✅ 它们**不占用** RFC 序号：`RFC-NNNN` 仍指其对应的 RFC 本体，同名伴随件可有多份。
- ✅ 修改 RFC **正文**仍须走 [08 §4](../../spec/08-versioning-and-evolution.md) 的流程；
  伴随文档本身不改原文，裁决通过后以**勘误节**形式落回正文。
- ✅ **时序闸门（D-47 Q1 / D-29）**：决策材料只列**未开工**的选项；已在代码中落地的选项 MUST 标为「追认项」并注明落地提交号；不得先实现后补材料当作未裁选项。
- ✅ **完备性闸门**：决策材料每问选项表 SHOULD 含「spec 落点 / 诊断 / registry」三列；末尾 SHOULD 附「已知不可表达」清单（场景、语料、候选落点、登记动作）。
- ✅ **落地闸门**：伴随文档所裁结论若已落地实现，MUST 同批改 `docs/rfcs/` **本体**勘误节；否则视为**未落地**（见 D-47 Q1）。
