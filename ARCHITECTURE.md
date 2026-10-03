# Software Compiler Architecture

> **状态分层：** 下文描述**目标架构**。当前可运行切片见 [MVP.md](MVP.md) 与 [docs/mvp/ir-mvp.md](docs/mvp/ir-mvp.md)。未标注「MVP」的 Pass / 产出均属目标态。

## Overview

Software Compiler 并不是代码生成器（Code Generator），而是一套真正意义上的 Compiler。

整体流程（目标）：

```mermaid
flowchart TD
    BM[Business Model] --> BIR[Business IR]
    BIR --> Passes[Compiler Passes]
    BIR --> PS[Presentation Spec]
    PS -->|"可绑定 Interaction Pattern"| IP[Interaction Expand]
    Passes --> TIR[Target IR]
    PS -->|"Presentation Lower"| TIR
    IP -->|page shell overlay| TIR
    TIR --> Renderer[Renderer]
    Renderer --> SW[Deployable Software]
```

术语以 [theory/README.md](theory/README.md) §4 为准：顶层输入是 **Business Model**（非「Domain Model」独立层）。MVP 从手写 Business IR 起步，跳过 DSL / Parser。

整个编译过程始终围绕**业务语义**展开，而不是围绕代码展开。

### 管线对照

| 视角 | 阶段 | 说明 |
|------|------|------|
| **BM Spec 抽象**（[spec/06](spec/06-processing-and-diagnostics.md)） | Normalize → Expand → Validate | 规范目标形态；Level 1 参考实现见该章豁免说明 |
| **当前 Level 2 Core** | Strict Parse → Normalize → Validate/CEL/Relation → Expand(L2 30+ Pattern) → LowerToTarget → Render | Level 1/2 结构化诊断 + conformance 一致性套件 + golden 测试；30+ Pattern（结构族/流程族/权限族/协作数据族）；完整工作流/AI Pass 仍不做 |
| **目标架构** | 上表 + Permission / Workflow / Menu 等 Pass；PS + Interaction 接线 | 见下文各节标注 |

---

## Compiler Pipeline

### Business Model（目标）

描述企业世界的核心概念（Customer、Contact、Order…）。这一层完全不知道 Laravel、Vue 或数据库——只有企业世界本身。

**MVP：** 不写独立 Domain DSL；直接维护 `business.ir.yaml`。

### Business DSL / Parser（目标）

DSL 是业务语言的人写形态；Parser 产出 AST。**MVP：未实现。**

### Business IR

这是整个系统最重要的一层，描述企业软件本身，完全独立于任何编程语言：

| 概念 | |
|------|---|
| Entity | Field |
| Relation | Permission（目标） |
| Menu（目标） | Workflow（目标） |
| Dashboard | Approval |

**MVP：** Entity / Field / Relation / `crud` Pattern；呈现仍用 BIR 上的 `list_columns` / `form_fields` hints（过渡）。

---

## Compiler Pass

目标 Pass 链：

```mermaid
flowchart TD
    N[Normalize Pass] --> E[Expand Pass]
    E --> V[Validate Pass]
    V --> R[Relation Pass]
    R --> P[Permission Pass]
    P --> W[Workflow Pass]
    W --> M[Menu Pass]
    M --> A[API Pass]
    A --> TB[Lower / Target Builder]
```

| Pass | 状态 | 说明 |
|------|------|------|
| Normalize | **MVP** | 缺省补全 |
| Relation | **MVP** | 关系 enrichment |
| Expand / Validate（独立） | MVP（已实现） | Pattern Registry 驱动 Expander；诊断内嵌于 Pass（Structured Diagnostic / `diagnostics.json`） |
| Permission / Workflow / Menu | 目标 | MVP **不做**——权限由旁路运行时 `packages/sra-laravel` 承担 |
| LowerToTarget | **MVP** | BIR → portable Target IR |
| Presentation Lower | 扩展实现 | `presentation.x6` 已接线；不计入 Level 1/2 核心符合性 |
| Interaction Expand | 设计态 | 未接线；不属于本轮范围 |

---

## 呈现层（目标）

与 BIR **并列**的编译输入，不污染业务半衰期：

| 构件 | 职责 | 权威文档 | 接线 |
|------|------|----------|------|
| **Presentation Spec** | 信息架构：视图、列序、组合列、强调档位；只引用 BIR 符号 | [theory/PRESENTATION.md](theory/PRESENTATION.md) | `presentation.x6` 扩展已接线；样例 `examples/crm/presentation.yaml` |
| **Interaction Pattern** | 呈现侧交互壳（list-page / wizard / drawer…）；与 POEA **业务** Pattern **分库** | [theory/INTERACTION.md](theory/INTERACTION.md) | 未接线；不改当前 schema |

Presentation Lower overlay 进 Frontend Target IR；Interaction Expand 展开页壳。控件皮肤仍归 Renderer；权限真相留在 BIR。

**MVP：** 仅 BIR presentation hints；正式 PS / Interaction 见 theory。

---

## Target IR

Business IR 中的 `Customer` 无法直接表达 Laravel Controller 或 Vue Component，因此需要 Target IR 作为技术层的中间表示。

| 子 IR | 内容 | 状态 |
|-------|------|------|
| portable TIR | schema / resource / endpoint / page；MVP 落盘为 `backend.ir.yaml`（schema / resources / endpoints）与 `frontend.ir.yaml`（menus / pages / apis） | **MVP** |
| Backend 中的 Policy / Service 等 | 权限与领域服务投影 | 目标（ARCHITECTURE 愿景） |
| Frontend 页壳扩展（compose / emphasis / interaction） | PS / Interaction 产物 | 目标 |
| WorkflowIR / AgentIR | — | 目标 |

---

## Renderer

Renderer 只负责将 Target IR 输出为代码，**绝不能修改业务**。

**MVP：** `laravel`、`vue-tdesign`。愿景：Flutter、React、Spring 等。

客户扩展 Render（overlays / 新 Target）与 Pattern / Interaction 扩展的分工见 [docs/extension-mechanism.md](docs/extension-mechanism.md)。Target 实操见 [docs/mvp/extending-targets.md](docs/mvp/extending-targets.md)。

### 输出契约：staging + manifest + once

编译先渲染到 staging 目录，再整体原子发布。发布出去的产物里带一份
`.scc-manifest.json`，逐文件记录 `path` / `mode` / `bytes` / `sha256`：

| `mode` | 含义 |
|---|---|
| `generated` | 编译器所有，每次编译重写 |
| `written_once` | 编译器首次写出，此后归开发者 |
| `preserved` | 上次输出已存在，本次原样保留 |

**归属由 target 声明。** overlay 的 `registry.yaml` 可写 `once:` 列出归开发者所有的
产物路径（相对该 target 的输出目录）：

```yaml
once:
  - app/Services/OrderService.php
```

**三条契约**：

1. **once 文件跨编译存活。** 只要旧输出里存在，每次编译都原样拷回，不被渲染结果覆盖。
   声明 `once` 但当前没有任何模板产出该路径时，编译输出 `scc: declared once but not
   produced by any template: …` 提示——声明本身不会凭空造出文件。
2. **一次归属，终身归属。** 路径一旦被记为 once，后续编译即使 target 撤掉声明也仍是
   once。编译器不会把开发者已经接手的文件收回来。
3. **不在 manifest 里的文件，发布时被清除。** 因为发布是整目录替换，旧输出中既未被本次
   编译产出、也不是 once 的文件会消失。手写文件若要存活，必须由 target 声明为 once。

manifest 记录的是**输出根下的相对路径**，不含时间戳、不含绝对路径：确定性检查会把同一
输入编译两次到不同目录并逐字节比对产物树，出现绝对路径或 mtime 会直接让构建失败。

原子性不变：**staging 失败时不发布**，旧输出保持完整。

---

## Dual IR

```mermaid
flowchart TD
    B[Business Model] --> BIR[Business IR<br/>技术无关：实体 / 字段 / 关系 / pattern]
    BIR --> PS[Presentation Spec]
    BIR --> TIR[Target IR<br/>可移植语义：schema / resource / endpoint / page]
    PS --> TIR
    TIR --> R[Target-specific Renderer + templates]
    R --> C[Code]
```

**对比两种错误做法：**

| 做法 | 问题 |
|------|------|
| Business → Template → Code | 模板最终会变成另一种程序 |
| 每 Target 一份互不兼容的 codegen 配置直接当 IR | 业务语义与技术细节耦合 |

**双 IR 的含义：**

- **Business IR** 永远保持业务语义稳定，不含 ORM / 框架 DSL
- **Target IR** 是可移植中间层；框架词法只存在于 Renderer / templates
- 扩展新 Target：实现 Renderer + 注册 + templates；仅当语义不足时扩展 TIR 形状

> **实现注记：** Expand Pass 在 Business IR 与 Target IR 之间产出 **Capability IR**（actions / pages / menus，不含物理表名），属编译器内部中间态，概念架构上归入 Target IR 一侧的派生中间表示——不改变 Dual IR 两层哲学。详见 [MVP.md](MVP.md) 与 [docs/mvp/ir-mvp.md](docs/mvp/ir-mvp.md)。

---

## Backend / Frontend

| | MVP | 目标 |
|---|-----|------|
| Backend | Migration、Model、Controller、Route、Request… | + Policy、Service、Repository 等 |
| Frontend | List、Form、Search、Dialog、Table（TDesign） | + Interaction 页壳、多视图等 |

---

## Agent

未来，AI Agent 也是一种 Renderer，输出 Prompt、Tool、Workflow、Memory。Agent 并不是外挂，而是 Business 的另一种运行方式。

---

## 旁路：权限运行时

编译器 MVP **不做**权限。仓库内 [`packages/sra-laravel`](packages/README.md) 是独立的 SRA 授权运行时，与 Permission Pass / Policy 代码生成是不同轨道；集成见该包 `docs/COMPILER-BRIDGE.md`。

该运行时不仅是求值引擎，也是**企业个性化配置面**（角色任命、矩阵 overlay 等）。[BM-SPEC §1.5](theory/BM-SPEC.md) 双姿态：

- **product：** BIR 包络 + 管理员 overlay；
- **embedded：** BIR 封闭规则 + 默认 `admin: off`（静态求值，编译产物最轻）。

同一运行时库用 `admin: overlay|off`（及模型级 `config_posture`）裁剪配置面重量。见该包 `docs/USAGE.md` 的 `floor` / `recommend` / `ceiling` / `admin`。

---

## 为什么这样设计？

| | 没有 Compiler | 有 Compiler |
|---|--------------|------------|
| 链路 | 业务 → 程序员 → 代码 | 业务 → Compiler → 软件 |
| 程序员角色 | CRUD Engineer | Compiler Engineer |

形式规范见 [spec/](spec/README.md)；理论见 [theory/](theory/README.md)。
