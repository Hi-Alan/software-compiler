# 01 — Scope and Model

> **Status:** Normative  
> **Version:** 0.3.0-rc.1

---

## 1. Purpose

本章定义 BM Spec 的适用域、非目标，以及 Business Model、Business DSL、Business IR 三者的关系与抽象处理流程。读本章后，实现者与规范贡献者应能回答：规范管什么、不管什么、Business Model 在编译管线中处于哪一层。

---

## 2. Scope

### 2.1 本规范管什么

BM Spec MUST 规范以下内容：

1. **Business Model 的抽象语义** — 实体、字段、关系、约束、Pattern 实例、Expression、Action/Capability 引用的含义；
2. **良构条件（Well-formedness）** — BIR 必须满足的静态可检查条件；
3. **变换约束** — Normalize / Expand / Validate Pass 允许对 BIR 做的变换及其确定性要求；
4. **一致性级别（Conformance Levels）** — 实现可声明符合的能力子集及判定方式；
5. **版本与演进规则** — schema 演化、RFC、弃用。

### 2.2 非目标（Out of scope）

BM Spec **MUST NOT** 规范以下内容：

| 非目标 | 归属 |
|--------|------|
| 具体 Renderer 或 Target 框架行为 | Target 文档 / Renderer 实现 |
| UI 组件库、样式、皮肤、布局引擎（像素/画布） | Renderer / 主题 |
| 信息架构与可移植呈现语义（视图、列序、组合列、强调档位） | **[spec/11](11-presentation-authoring.md)**（作者面契约）与 [theory/PRESENTATION.md](../theory/PRESENTATION.md)（设计正文）；BCT 管线并列输入，X6 扩展，**不在** Level 1/2 Profile |
| 数据库物理设计（索引策略、分片） | Target / 运维 |
| AI Pass 的模型选择与 prompt 工程 | [theory/AAC.md](../theory/AAC.md) |
| Pattern 库的具体行业扩展内容 | POEA 行业库 / 企业私有库 |
| 运行时部署、伸缩、监控 | 运维 / 平台 |
| 租户管理员授权 UI 与矩阵持久化 | Target / [授权运行时旁路](../ARCHITECTURE.md)（如 `packages/sra-laravel`） |

**Informative：** Frontend Target IR 承载 PS Lower 后的可移植 page/column 结构；BM Spec 不规定 PS 语法。BIR 上的 `list_columns` / `form_fields` 为过渡 presentation hint，见 [02-kernel.md §3.3](02-kernel.md)。

### 2.3 BIR 不变知识 vs 企业个性化

一级原则与双姿态见 [theory/BM-SPEC.md §1.5](../theory/BM-SPEC.md)。本规范对配置分层的 Scope 对照：

| 进 BM / BIR | 归属租户配置 / Target |
|-------------|----------------------|
| 权限策略形状、敏感域、floor/ceiling 意图 | L1 角色任命、字段/对象矩阵 overlay（**product**） |
| 角色**码词汇**（产品角色名作为引用符号） | 客户自建角色及其授权勾选（**product**） |
| Pattern 组合与记录谓词 | 目录数据行（lookup） |
| `config_posture: product \| embedded`（根元数据；或 Target 默认，BIR 显式优先） | embedded 下通常**无**热配矩阵；改规则 = 改 BIR 再编译 |

- **product：** 角色任命与矩阵终态**不进** BIR（列表为 recommend）。
- **embedded：** 封闭角色枚举 + 编译期矩阵**可以**写进 BIR；`readable_by` / rbac `roles` 即终态；默认 `admin: off`。

开放裁决登记见 [appendix-b X7](appendix-b-open-decisions.md)；G1 仅覆盖自定义字段/实体，勿与 X7 混为一谈。

### 2.4 适用域声明

BM Spec 首要适用域是**企业信息系统**的结构化部分：实体拓扑、CRUD、权限、生命周期、审批、协作、报表等。见 [theory/BM-SPEC.md §1](../theory/BM-SPEC.md) 的表达力谱段。

以下域能力在本版本 **Unspecified in this version**（见 [appendix-b-open-decisions.md](appendix-b-open-decisions.md)）：

- 实体继承（G13）
- 时态 / effective dating 数据模型（G14）
- 运行时自定义字段/实体的完整语义（G1）
- 声明式副作用动作的完整编排语义（G2）

实现 MAY 在文档中声明扩展域，但 MUST NOT 声称符合 BM Spec 中未定义的能力。

---

## 3. Business Model、DSL、IR 三者关系

```mermaid
flowchart LR
    BM["Business Model<br/>(语义对象)"]
    DSL["Business DSL<br/>(人书写语法)"]
    BIR["Business IR<br/>(规范化机器表示)"]
    SER["Serialization<br/>(YAML/JSON/...)"]

    DSL -->|Parse| BIR
    BM -.->|denotes| BIR
    BIR <-->|round-trip| SER
```

| 概念 | 角色 | 权威性 |
|------|------|--------|
| **Business Model** | 业务域的完整语义意图 | 规范正文定义其**应有**语义 |
| **Business DSL** | 人可读写的具体语法 | **Unspecified in this version** — MVP 直写 BIR YAML；DSL 语法待 Level 2 RFC |
| **Business IR (BIR)** | 技术无关、可 diff 的机器表示 | 规范正文 + schema 伴随物 |
| **Serialization** | BIR 的磁盘/传输格式 | [schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml) 约束形状，不定义语义 |

**Normative requirement：** 规范正文是 BIR 语义的**唯一权威来源**。Schema MUST NOT 反向引入规范未定义的概念。若 schema 与正文冲突，以正文为准并修正 schema。

**Informative note：** 当前参考实现 MVP 跳过 DSL，直接手写 BIR YAML（[examples/crm/business.ir.yaml](../examples/crm/business.ir.yaml)）。Quote-to-Cash 参考案例采用分层命名：[`business.model.yaml`](../examples/quote-to-cash/business.model.yaml)（语义对象）、[`business.ir.yaml`](../examples/quote-to-cash/business.ir.yaml)（L1 IR）、[`business.ir.normalized.yaml`](../examples/quote-to-cash/business.ir.normalized.yaml)（L2 七元组 IR）。这不改变「DSL 是长期人机界面」的设计方向。

---

## 4. BIR 抽象结构

BIR 在概念上是一个七元组（与 [theory/BCT.md §2.1](../theory/BCT.md) 对齐）：

```
BIR = (App, E, F, R, P, C, W)

App   应用元数据（name, title, …）；BIR 格式版本在**文档根级** `version`，见 08
E     实体集合 Entities
F     字段映射 Fields: E → FieldList
R     关系集合 Relations
P     Pattern 实例集合 Patterns: E → PatternInstance[]
C     约束集合 Constraints
W     流程/工作流集合 Workflows
```

### 4.1 当前 MVP 子集

参考实现的 Level 2 Core 已实现 `(App, E, F, R, P_partial, C, W_lifecycle)`；
`P_partial` 包含 `crud`、`master-detail`、`lifecycle`、`ownership` 与 `rbac`。
完整 Workflow、Action/Capability Registry 与 Level 3 能力仍为 **Unspecified in this version**。

### 4.2 良构性（Well-formedness）原则

BIR MUST 满足的可机械检查条件（具体条目在各层 Static Semantics 中展开）：

1. 所有 `reference` / `collection` 的 target 实体存在于 `E`；
2. 同一实体内字段名唯一；
3. Pattern 实例参数满足该 Pattern 的 Params 签名（Pattern 定义见 [03-patterns.md](03-patterns.md)）；
4. 禁止出现 Target 词汇（见 [00-conventions.md §3.3](00-conventions.md)）；
5. 根级 `version` 字段 MUST 存在且符合 [08-versioning-and-evolution.md](08-versioning-and-evolution.md) §2.2 的 BIR 版本格式（`MAJOR.MINOR`）。

---

## 5. 四层语言架构（规范视角）

BM Spec 将 Business Model 知识分为四层，表达力递增、可分析性递减，**层间边界由编译器强制**：

```mermaid
flowchart TD
    K["Kernel<br/>02-kernel.md"]
    P["Pattern<br/>03-patterns.md"]
    E["Expression<br/>04-expressions.md"]
    X["Actions & Capabilities<br/>05-actions-and-capabilities.md"]
    K --> P --> E --> X
```

| 层 | 规范章节 | 本版本状态 |
|----|---------|-----------|
| Kernel | [02-kernel.md](02-kernel.md) | 骨架 + MVP 子集映射 |
| Pattern | [03-patterns.md](03-patterns.md) | Level 1 `crud`；Level 2 Core 另含 master-detail、lifecycle、ownership、RBAC |
| Expression | [04-expressions.md](04-expressions.md) | 骨架；语义 Unspecified |
| Actions & Capabilities | [05-actions-and-capabilities.md](05-actions-and-capabilities.md) | 骨架；语义 Unspecified |

设计动机见 [theory/BM-SPEC.md §2](../theory/BM-SPEC.md)。**Normative requirement：** 编译器 MUST 按层 enforcing 边界——Expression 中禁止调用 Declared Service；Declared Function 进入 Expression 须满足 `pure: true`（详见 05）。

---

## 6. 抽象处理流程

规范不要求特定实现语言，但 MUST 支持以下抽象处理阶段（详见 [06-processing-and-diagnostics.md](06-processing-and-diagnostics.md)）：

```mermaid
flowchart TD
    IN["Input: BIR or DSL"]
    N["Normalize"]
    X["Expand Patterns"]
    V["Validate"]
    OUT["Output: Well-formed BIR + Diagnostics"]

    IN --> N --> X --> V --> OUT
```

| 阶段 | 职责 |
|------|------|
| **Normalize** | 补全缺省、统一形态（Convention over Configuration） |
| **Expand** | 将 Pattern 实例展开为具体 IR 构造 |
| **Validate** | 良构性 + 业务一致性；产出 Diagnostics |

**Normative requirement：** 对同一输入 BIR 与同一规范版本，处理管线的输出 MUST 确定性等价（见 06）。目标形态为 Normalize → Expand → Validate；Level 1 参考实现豁免见 [06 §7](06-processing-and-diagnostics.md)。

Lowering（BIR → Target IR）与 Rendering（Target IR → Code）属于 [theory/BCT.md](../theory/BCT.md) 范畴，不在 BM Spec 正文定义语义，但 Lower 阶段的输入 MUST 是已通过 Validate 的 BIR（或 Level 1 豁免下等价的良构诊断策略）。

---

## 7. 投影（Projection）与语义保持

BM Spec 采用 [theory/BCT.md §3](../theory/BCT.md) 的正确性分级。规范正文关注 **L2 语义保持** 对 BIR 构造的要求：

> Business IR 中的每一条业务事实，在产物中 MUST 存在可追溯的投影，且各层投影口径一致。

**Example（Informative）：** 字段 `required: true` 应同时投影为存储层 NOT NULL、服务端校验、客户端必填——三者由同一 BIR 字段派生。

含 Declared Function / Service 时的投影收缩规则见 [05-actions-and-capabilities.md](05-actions-and-capabilities.md) 与 [theory/BM-SPEC.md §3.4](../theory/BM-SPEC.md)。

---

## 8. Conformance

| Level | 本规范章节要求 |
|-------|---------------|
| Level 1 | 读本节 + [02-kernel.md](02-kernel.md) Kernel MVP 子集 + [03-patterns.md](03-patterns.md) `crud` |
| Level 2 | Level 1 + master-detail + 标量 CEL + lifecycle + ownership + RBAC；见 [Level 2 Profile](level-2-profile.md) |
| Level 3 | Future；不计入 `0.2.0-rc.1` 符合性 |

---

## 9. Traceability

| 主题 | 链接 |
|------|------|
| BIR 七元组 | [theory/BCT.md §2.1](../theory/BCT.md) |
| 四层架构设计 | [theory/BM-SPEC.md §2](../theory/BM-SPEC.md) |
| MVP 实现边界 | [docs/mvp/ir-mvp.md](../docs/mvp/ir-mvp.md) |
| 语料驱动的 Level 2 候选 | [corpus/inventory.md §6](../corpus/inventory.md) |
| 开放决策 | [appendix-b-open-decisions.md](appendix-b-open-decisions.md) |
