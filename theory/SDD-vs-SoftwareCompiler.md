# Spec-Driven Development 与软件编译学派：对照与借鉴

> **Status:** Informative  
> **Date:** 2026-07-17  
> **依据：** [README.md](../README.md)、[ARCHITECTURE.md](../ARCHITECTURE.md)、[PHILOSOPHY.md](../PHILOSOPHY.md)、[Intro.md](../Intro.md)、[MVP.md](../MVP.md)、[AAC.md](AAC.md)、[GitHub Spec Kit](https://github.github.com/spec-kit/)、[spec-driven.md](https://github.com/github/spec-kit/blob/main/spec-driven.md)

本文总结 Spec-Driven Development（SDD，以 GitHub Spec Kit 为代表）与软件编译学派（SoftwareCompiler）的定位差异，以及前者哪些成果值得后者借鉴。非正式规范；实现符合性以 [spec/](../spec/) 为准。

---

## 1. 一句话定位

- **共识：** 代码不应是唯一真相；开发应围绕「意图 / 业务」组织，而非围绕实现细节。
- **分歧：** SDD 把**结构化规格（Markdown PRD / Plan / Tasks）**当作可执行源，经 AI 生成实现；软件编译学派把 **Business IR** 当作源代码，经 Compiler Pass + Renderer 确定性编译出软件。
- **关系：** SDD 是 **AI 时代的开发流程方法**；软件编译学派是 **企业软件的编译器体系**。前者管「如何把意图说清楚并交给 Agent」；后者管「如何把业务语义稳定地变成可部署系统」。

---

## 2. 核心对照表

| 维度 | Spec-Driven Development（SDD） | 软件编译学派（SoftwareCompiler） |
|------|-------------------------------|----------------------------------|
| **本质** | 开发方法论 + Agent 工作流 | 编译器体系（Domain → DSL → IR → Code） |
| **Source of Truth** | Markdown 规格 / PRD / Plan / Tasks | **Business IR**（结构化、可验证的业务语义） |
| **从意图到代码** | AI 解读规格并实现，靠模板与 checklist 降低漂移 | Compiler Pass + Renderer，语义变换可复现 |
| **适用域** | 通用软件（甚至非软件流程） | 企业软件（实体 / 关系 / 权限 / 工作流 / Pattern） |
| **技术栈处理** | Plan 阶段选定架构，AI 按计划写实现 | Dual IR：业务与技术分离，换 Target = 换 Renderer |
| **复用单元** | Constitution、模板、Preset、Extension | **Business Pattern**（CRUD、审批、主从…） |
| **AI 的位置** | 贯穿主链路（解读 spec、写 plan、写代码） | 辅助层（补全 Domain、推荐 Pattern）；最终产物仍走 Compiler |
| **确定性** | 同一 spec 多次实现可能不同（依赖模型与上下文） | 同一 IR 编译结果应对齐（可 golden / 契约测试） |
| **演进方式** | 改 spec → 再生成实现（实践中常与代码并存） | 改业务模型 → 重编译；代码是产物，不是资产核心 |
| **成熟度** | 生态成熟（Spec Kit：命令、模板、扩展、治理） | 理论 + MVP 阶段（IR ⇒ Code；DSL / 权限 / 工作流在路线图上） |

---

## 3. 两条主路径

```mermaid
flowchart LR
    subgraph sdd [SDD]
        I1[Intent / Spec] --> AI1[AI Agent]
        AI1 --> P1[Plan / Tasks]
        P1 --> AI2[AI Agent]
        AI2 --> C1[Code]
    end

    subgraph sc [SoftwareCompiler]
        B[Business] --> DSL[Business DSL]
        DSL --> BIR[Business IR]
        BIR --> Pass[Compiler Passes]
        Pass --> TIR[Target IR]
        TIR --> R[Renderer]
        R --> C2[Code]
    end
```

直觉上：

```text
SDD:  Intent/Spec ──(AI)──► Plan/Tasks ──(AI)──► Code
SC:   Business ──► IR ──(Passes)──► Target IR ──(Renderer)──► Code
```

[Intro.md](../Intro.md) 所批评的「机制层漂移、字段名不一致、无法审计业务合同」，正是 SDD 用流程约束在缓解、而软件编译学派用 IR 想从根上消除的问题。

---

## 4. 容易混淆的「表面相似」

两者口号接近（「spec / 业务是源，代码是产物」），但不应混为一谈：

### 4.1 「可执行」含义不同

| | SDD | 软件编译学派 |
|--|-----|-------------|
| 含义 | 规格足够细，能驱动 AI 生成实现 | 有类型 / 结构的 IR，能走 Pass、能验证、能 diff 业务语义 |
| 载体 | Markdown + 模板 + Agent 命令 | YAML / 结构化 BIR + 诊断码 |

### 4.2 「换技术栈」能力不同

- **SDD：** 同一份产品意图 → 新 plan → AI 再写一版（探索性强，可复现性弱）。
- **软件编译学派：** 同一份 Business IR → 新 Target Renderer（可移植性是架构承诺，见 [ARCHITECTURE.md](../ARCHITECTURE.md) Dual IR）。

### 4.3 成熟度不同

- **SDD：** Spec Kit 已是成熟 Agent 生态（35+ 集成、138 扩展、Constitution、CI Guard 等）。
- **软件编译学派：** 仍偏理论 + MVP（见 [MVP.md](../MVP.md)）；IR ⇒ Code 可证，完整管线待建。

客观判断：SDD 更像「AI 时代的软件工程流程」；软件编译学派更像「企业软件的 LLVM」。一个管过程，一个管语义机器。

---

## 5. SDD 工作流概览（Spec Kit）

Spec Kit 默认流程：**Spec → Plan → Tasks → Implement**。

| 阶段 | 命令 / 产物 | 作用 |
|------|------------|------|
| Specify | `/speckit.specify` → `spec.md` | 从模糊意图生成结构化 PRD、验收标准 |
| Plan | `/speckit.plan` → `plan.md`、`data-model.md`、`contracts/` | 技术翻译、架构决策、API 契约 |
| Tasks | `/speckit.tasks` → `tasks.md` | 可并行任务拆解，供 Agent 执行 |
| Implement | `/speckit.implement` | Agent 在约束下写代码 |

核心原则（摘自 [spec-driven.md](https://github.com/github/spec-kit/blob/main/spec-driven.md)）：

- **Specifications as the Lingua Franca** — 规格是主产物，代码是某种语言 / 框架下的表达。
- **Executable Specifications** — 规格精确、完整、无歧义，足以生成可运行系统。
- **Continuous Refinement** — 持续一致性检查，而非一次性门禁。
- **Bidirectional Feedback** — 生产指标、事故回流更新规格。
- **Branching for Exploration** — 同一规格可探索多种实现方案。

业界还区分三种规格严格度（参见社区实践）：

| 模式 | 含义 | 与软件编译学派的对应 |
|------|------|---------------------|
| Spec-First | 先写 spec 再写代码，代码仍可手改 | 意图澄清层；IR 尚未成为唯一源 |
| Spec-Anchored | spec 与代码共同演进，测试对齐 spec | 接近「IR + 生成代码 + 漂移检测」 |
| Spec-as-Source | 代码几乎完全由 spec 生成 | 接近「IR-as-Source」，但载体仍是自然语言 |

软件编译学派的目标更接近 **IR-as-Source**，而非 Markdown-as-Source。

---

## 6. 值得借鉴的成果（按优先级）

### 6.1 Constitution / 组织约束层（高优先）

**SDD 做法：** Spec Kit 用 `constitution` 把公司标准、安全基线、架构原则注入每一轮生成。

**借鉴方式：** 在软件编译学派中建立 **Compiler Constitution** —— 数据库规范、鉴权默认、命名约定、多租户策略 —— 作为 Pass 的硬约束，而不是散落在 Prompt 里。

**落点建议：** Pass 前置校验、conformance 规则扩展、Target 无关的组织策略包。

### 6.2 「IR 之上」的意图澄清流程（高优先）

**SDD 做法：** Specify → Plan → Tasks 的多步精炼，把模糊需求变成可执行上下文。

**借鉴方式：** 分层使用 SDD，而非用 SDD 替代 IR：

```text
[SDD 层]  意图澄清、验收标准、边界、非功能需求
    ↓  落成可验证产物
[编译层]  Business IR / Pattern / Pass / Dual IR / 确定性编译
    ↓
         Deployable Software
```

AI 负责「从对话到草案 IR」；Compiler 负责「从 IR 到软件」。这与 [AAC.md](AAC.md) 的「AI proposes, Compiler disposes」一致。

### 6.3 验收场景驱动的 Golden / 契约测试（高优先）

**SDD 做法：** Acceptance scenarios 写进 spec，并生成 `quickstart.md` 做关键路径验证。

**借鉴方式：** 将业务验收显式绑定到 IR 变更，形成 **业务合同回归**（golden IR、authz cases、投影一致性），而不只是代码快照对比。

**落点建议：** 扩展 `internal/sra/golden/` 类机制；spec 中的场景 → IR 级 fixture。

### 6.4 多步精炼，禁止 one-shot（中高）

**SDD 做法：** 强调多阶段产物互相喂入，避免一次性 Prompt 出系统。

**借鉴方式：** AI Pass 同样分步：**推断领域 → 建议 Pattern → 人审 → 写入 IR**，每步可审查、可回滚。

### 6.5 Spec 漂移治理（中）

**SDD 做法：** 社区扩展如 Canon 提供 spec-first / code-first / spec-drift 等模式。

**借鉴方式：** 软件编译学派接近 IR-as-Source，需明确「手改生成代码」的策略：

- 禁止直接改生成代码；或
- 标记为 override 并回灌 IR；或
- CI 检测 IR 与代码漂移。

否则 Dual IR 架构会被绕穿。

### 6.6 探索性分支（中）

**SDD 做法：** 同一规格生成多种实现方案（性能 / 成本 / UX 优化目标不同）。

**借鉴方式：** 同一 Business IR 上并行多个 Target Plan / Renderer 实验，比在代码层分叉更干净。

### 6.7 生产反馈回灌规格（中长期）

**SDD 做法：** 事故、性能瓶颈、安全漏洞回流更新 spec，而非只打 hotfix。

**借鉴方式：** 运行时发现的规则冲突、权限缺口 → 回流 **Business Model / Pattern 库**，而不是只 patch Laravel Controller。

### 6.8 Agent 工作流工程化（工具层）

**SDD 做法：** 命令化阶段、模板、跨产物一致性分析、CI Guard / Architecture Guard。

**借鉴方式：** 借鉴编排形态，而非 Markdown 当 IR。可设计为：

```text
sc specify   →  意图澄清（可接 SDD 模板）
sc ir        →  落入 / 校验 Business IR
sc compile   →  Pass + Renderer
sc verify    →  golden / conformance
```

---

## 7. 不建议照搬的做法

| SDD 做法 | 为何不宜直接搬进软件编译学派 |
|----------|----------------------------|
| Markdown PRD 作为长期 Source of Truth | 自然语言不可稳定 diff / 验证企业语义 |
| Plan 中混入框架细节并由此生成代码 | 重走「模板变第二种程序」的路，破坏 Dual IR（见 [PHILOSOPHY.md](../PHILOSOPHY.md)） |
| Spec-as-Source 但仍靠 AI 直接实现业务规则 | 与「Compiler 理解业务」目标冲突；AI 应停在 IR 边界外或辅助边界内 |
| 通用 SDD 覆盖所有软件形态 | 软件编译学派的优势在企业 Pattern 与业务语义；摊子铺太大会稀释 IR |
| 以 Agent 集成为核心竞争力 | 软件编译学派的核心壁垒是 BIR + Pattern + 确定性编译，Agent 是可替换前端 |

---

## 8. 与 AAC 的分工

[AAC.md](AAC.md) 已界定 AI 在编译器中的位置。结合 SDD 可进一步细化：

| 环节 | SDD 可承担 | Compiler 必须承担 |
|------|-----------|------------------|
| 需求对话 | ✓ Specify 阶段 | — |
| 领域推断 | ✓ AI 建议 | ✓ 写入 BIR 后校验 |
| Pattern 选择 | ✓ AI 推荐 | ✓ Expand Pass 执行 |
| 权限 / 工作流语义 | — | ✓ Pass + 规范（X1 等） |
| 代码生成 | AI 可直接写（SDD 路径） | ✓ Renderer 确定性输出 |
| 业务合同验证 | ✓ quickstart / acceptance | ✓ golden / conformance |

**原则：** SDD 解决「意图如何被说清楚」；Compiler 解决「业务如何被稳定编译」。

---

## 9. 定位建议：如何合用

```mermaid
flowchart TB
    subgraph human [人与 AI — 可借 SDD]
        C[Constitution]
        S[Specify / Plan / Tasks]
        A[Acceptance Scenarios]
    end

    subgraph compiler [Compiler — 软件编译学派核心]
        BIR[Business IR]
        PAT[Pattern Expand]
        PASS[Passes]
        TIR[Target IR]
        REN[Renderer]
    end

    C --> S
    S --> BIR
    A --> BIR
    BIR --> PAT --> PASS --> TIR --> REN
    REN --> SW[Deployable Software]
    SW -.->|生产反馈| S
```

- **短期（MVP）：** 手写 BIR + SDD 式文档辅助澄清需求；golden 测试对齐业务验收。
- **中期：** AI Pass 接入 Specify 产物，自动草案 BIR；Constitution 进 Pass 约束。
- **长期：** 完整 `sc` CLI；SDD 作为 IR 之上的可选前端，而非替代 Compiler。

---

## 10. 诚实边界

### 10.1 SDD 已解决、软件编译学派尚未覆盖的

- 通用软件的 Agent 编排与多工具集成
- 35+ Agent 平台的即插即用
- 非软件流程（如小说写作、产品管理）的 spec 工作流
- 快速 0→1 原型（vibe coding 的规范版）

### 10.2 软件编译学派承诺、SDD 不承诺的

- 业务语义与技术实现的强制分离（Dual IR）
- 同一 BIR 多 Target 可移植编译
- Business Pattern 作为第一公民复用
- 权限 / 工作流 / 关系的形式化与组合代数（X1 等）
- 企业软件资产（CRM / ERP / MES）的统一 Business IR

### 10.3 两者共同未解决的

- 多 Bounded Context / 多 BIR 联邦（见 [DDD-vs-SoftwareCompiler.md](DDD-vs-SoftwareCompiler.md) §5）
- 复杂算法域与体验密集型产品
- 生产环境业务规则与 IR 的自动双向同步

---

## 11. 相关材料

### 软件编译学派

- 架构与 Dual IR：[ARCHITECTURE.md](../ARCHITECTURE.md)
- 哲学与 One Source of Truth：[PHILOSOPHY.md](../PHILOSOPHY.md)
- AI 位置：[AAC.md](AAC.md)
- MVP 现状：[MVP.md](../MVP.md)
- 与 DDD 对照：[DDD-vs-SoftwareCompiler.md](DDD-vs-SoftwareCompiler.md)
- 思想谱系总览：[README.md](README.md)

### Spec-Driven Development

- [GitHub Spec Kit 文档](https://github.github.com/spec-kit/)
- [spec-driven.md 方法论原文](https://github.com/github/spec-kit/blob/main/spec-driven.md)
- [Spec Kit 仓库](https://github.com/github/spec-kit)
