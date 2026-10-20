# Business Model Specification

> **Status:** Release candidate — Level 1/2 executable profiles (`v0.3.0-rc.1`)
> **Normative from:** This directory  
> **Design rationale:** [theory/BM-SPEC.md](../theory/BM-SPEC.md)

本目录是 **Business Model Specification**（以下简称 **BM Spec**）的正式规范文本。它规定 Business Model 的抽象语义、良构条件、变换约束与一致性级别——回答「实现必须满足什么」，而非「为什么这样设计」。

设计依据、表达力论证与语料方法论见 [theory/BM-SPEC.md](../theory/BM-SPEC.md)。编译管线与 IR 变换机制见 [theory/BCT.md](../theory/BCT.md)。Pattern 分类学与组合代数见 [theory/POEA.md](../theory/POEA.md)。

---

## 1. 版本与状态

| 字段 | 值 |
|------|-----|
| 规范版本 | `0.3.0-rc.1` |
| 状态 | **Release candidate** — Level 1 与核心 Level 2 已形成可执行候选；通过全部发布门禁后方可升为 Final |
| 对应 BIR schema | [schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml)（MVP 伴随物，非规范正文） |
| 参考实现 | [Software Compiler](../README.md)（实现落后于规范是正常状态） |

**Release candidate** 的含义：

- [Level 1 Profile](level-1-profile.md) 已冻结 Kernel + `crud` MVP 的最小语义与验收门槛；
- [Level 2 Profile](level-2-profile.md) 冻结 master-detail、标量 CEL、lifecycle 与 ownership/RBAC 核心闭环；
- 各章节的 **Purpose / Abstract Syntax / Static Semantics / …** 结构继续承载后续 RFC；
- 未通过 RFC 裁决的能力一律标为 **Unspecified in this version**，不得被解读为 MUST 要求；
- Level 2/3 manifest 是设计输入，不代表参考实现已符合。

### 1.1 权威顺序

发生冲突时 MUST 按以下顺序裁决：

1. 本次发布的 Level Profile；
2. 本目录 Normative 正文章节；
3. 被 Profile 显式纳入的 accepted RFC；
4. schema 与 conformance 伴随物；
5. theory、appendix、corpus 等 Informative 材料。

RFC `accepted` 仅表示设计决策被接受；未被当前 Profile 纳入时，MUST NOT
据此增加当前 Level 的符合性要求。

---

## 2. 规范性材料边界

### 2.1 规范性（Normative）

以下文件中的 **MUST / MUST NOT / SHOULD / MAY** 语句对本规范的符合性判定具有约束力（在当前版本范围内，多数章节仅约束文档结构与元规则，而非具体字段语义）：

| 文件 | 范围 |
|------|------|
| [00-conventions.md](00-conventions.md) | 规范语言、术语引用、标识符、诊断格式 |
| [01-scope-and-model.md](01-scope-and-model.md) | 适用域、非目标、Business Model / DSL / IR 关系 |
| [02-kernel.md](02-kernel.md) | Kernel 层章节槽位与扩展准入规则 |
| [03-patterns.md](03-patterns.md) | Pattern 层章节槽位 |
| [03-pattern-composition.md](03-pattern-composition.md) | Pattern Expand 的 Capability IR 组合代数 |
| [04-expressions.md](04-expressions.md) | Expression 层章节槽位 |
| [05-actions-and-capabilities.md](05-actions-and-capabilities.md) | Action / Capability 层章节槽位 |
| [06-processing-and-diagnostics.md](06-processing-and-diagnostics.md) | 处理阶段、确定性、诊断分类 |
| [07-conformance.md](07-conformance.md) | 一致性级别声明方式 |
| [09-data-projection.md](09-data-projection.md) | Data Projection L1–L4、授权分拣与诊断（RFC-0027） |
| [10-target-vocabulary.md](10-target-vocabulary.md) | Target manifest 闭集与缺声明语义（RFC-0024） |
| [11-presentation-authoring.md](11-presentation-authoring.md) | Presentation Spec 作者契约：交互三分、布局几何、页面路由（X6；**不在** Level 1/2 范围内） |
| [12-analytics-track.md](12-analytics-track.md) | 分析轨：`analysis.yaml` 契约、产物与闸门、session 协议、宿主运行时孔（RFC-0026；**不在** Level 1/2 范围内） |
| [08-versioning-and-evolution.md](08-versioning-and-evolution.md) | 版本、兼容、RFC、弃用 |
| [level-1-profile.md](level-1-profile.md) | Level 1 可执行范围、语义与 conformance gates |
| [level-2-profile.md](level-2-profile.md) | Level 2 累计 Profile、BIR 0.2 与生成目标验收 |

### 2.2 非规范性（Informative）

| 材料 | 角色 |
|------|------|
| [theory/BM-SPEC.md](../theory/BM-SPEC.md) | 设计论述与方法论；**不是**符合性依据 |
| [theory/PRESENTATION.md](../theory/PRESENTATION.md) | Presentation Spec 设计正文（BCT 并列输入）；**不在** BM Spec 符合性范围内 |
| [corpus/](../corpus/) | 不完整语料证据；需求追溯来源，非完备性证明 |
| [appendix-a-traceability.md](appendix-a-traceability.md) | 追溯矩阵格式与索引；不定义 MUST |
| [appendix-b-open-decisions.md](appendix-b-open-decisions.md) | 待 RFC 裁决事项登记 |
| [docs/mvp/](../docs/mvp/) | 参考实现 MVP 切片说明 |
| 各章 **Examples** 小节 | 说明性示例；除非显式标注为 conformance test，否则无约束力 |

### 2.3 伴随物（Accompanying artifacts）

| 伴随物 | 与规范的关系 |
|--------|-------------|
| `schemas/business.ir.schema.yaml` | Business IR 的**可执行序列化约束**；规范正文是语义来源，schema 不得反向定义语义 |
| `conformance.yaml` | 参考实现公开的一致性声明；版本常量由测试保证同步 |
| `schemas/presentation.spec.schema.yaml` | Presentation Spec 序列化形状（BCT / PRESENTATION）；**非** BM Spec 符合性伴随物 |
| `testdata/` | golden 测试雏形；未来 conformance suite 的载体 |
| 参考实现 `internal/bir/`、`internal/pass/` | 实现检验理论，不定义规范 |

---

## 3. 阅读顺序

```mermaid
flowchart TD
    R[README.md] --> C[00-conventions.md]
    C --> S[01-scope-and-model.md]
    S --> K[02-kernel.md]
    S --> P[03-patterns.md]
    S --> E[04-expressions.md]
    S --> A[05-actions-and-capabilities.md]
    K --> PR[06-processing-and-diagnostics.md]
    P --> PC[03-pattern-composition.md]
    PC --> PR
    E --> PR
    A --> PR
    PR --> CF[07-conformance.md]
    CF --> V[08-versioning-and-evolution.md]
    V --> TA[appendix-a-traceability.md]
    V --> TB[appendix-b-open-decisions.md]
```

1. **首次阅读**：README → 00 → 01，建立边界与术语。
2. **实现者**：按 Conformance Level 声明（07）确定目标级别，再读对应层的 02–05 槽位与 06 处理规则。
3. **规范贡献者**：读 08 的 RFC 流程与 appendix-b 的开放决策，再提交 RFC 填充 02–05 的具体语义。

---

## 4. 与学派其他文档的关系

| 文档 | 层次 | 回答的问题 |
|------|------|-----------|
| [theory/BOSE.md](../theory/BOSE.md) | 价值层 | 软件的源代码是什么？ |
| [theory/BCT.md](../theory/BCT.md) | 机制层 | 业务如何被形式化、编译和验证？ |
| [theory/POEA.md](../theory/POEA.md) | 资产层 | 企业软件中什么是可复用的 Pattern？ |
| [theory/BM-SPEC.md](../theory/BM-SPEC.md) | 规范设计 | 为什么四层架构？如何构建规范？ |
| **本目录 `spec/`** | **规范正文** | **Business Model 必须满足什么？** |

---

## 5. 变更记录

| 版本 | 日期 | 变更 |
|------|------|------|
| 0.3.0-rc.1 | 2026-08-03 | 收敛 Level 2 核心闭环；X6 拆为扩展；统一 provenance、条款覆盖、版本与生成目标门禁 |
| 0.2.0 | — | 未发布；保留给通过全部 RC 门禁后的正式版本 |
| 0.2.0-draft | 2026-07-28 | 冻结可执行 Level 2 核心闭环：master-detail、受限 CEL、lifecycle、ownership/RBAC |
| 0.1.0-draft | 2026-07-28 | 指定 Pattern Expand 的 Capability IR 字段级组合、冲突与保留规则 |
| 0.1.0-draft | 2026-07-27 | 冻结 Level 1 Profile：严格序列化、Kernel、crud Expand、诊断与一致性门槛 |
| 0.1.0-skeleton | 2026-07-15 | 初始骨架：目录结构、写作约定、章节槽位、追溯与开放决策附录 |
