# The School of Software Compilation
## 软件编译学派：理论体系总览

> 一个项目会过时，一套理论不会。
>
> Software Compiler 是这套理论的参考实现（Reference Implementation），而不是理论本身。

---

## 1. 为什么需要一个学派

“AI 写代码”类工具的竞争，最终都会收敛到模型能力的竞争——而模型能力不属于任何一家工具。真正能建立长期壁垒的，是**一套完整的、可检验的、能指导企业软件开发的理论体系**，以及在这套理论下沉淀出的业务资产（Business Model、Pattern、Target）。

因此，Software Compiler 的定位不是一个开源仓库，而是**软件编译学派（The School of Software Compilation）**的参考实现。学派由四个相互支撑的理论构成：

| 理论 | 全称 | 层次 | 回答的问题 |
|------|------|------|-----------|
| [BOSE](BOSE.md) | Business-Oriented Software Engineering | 价值层（世界观） | 软件的源代码是什么？工程应围绕什么组织？ |
| [BCT](BCT.md) | Business Compiler Theory | 机制层（方法论） | 业务如何被形式化、编译和验证？ |
| [POEA](POEA.md) | Pattern-Oriented Enterprise Architecture | 资产层（知识体系） | 企业软件中什么是真正可复用的？ |
| [AAC](AAC.md) | AI-Augmented Compiler | 协作层（人机分工） | AI 在软件生产中应处于什么位置？ |

四者的依赖关系：

```mermaid
flowchart TD
    BOSE["BOSE 业务导向软件工程<br/>价值层：Business is Source Code"]
    BCT["BCT 业务编译理论<br/>机制层：DSL / IR / Pass / Renderer"]
    POEA["POEA 模式导向企业架构<br/>资产层：可执行的 Business Pattern"]
    AAC["AAC AI 增强编译器<br/>协作层：AI proposes, Compiler disposes"]

    BOSE -->|"确立编译对象：业务"| BCT
    BCT -->|"提供 Pattern 的执行载体：IR 变换"| POEA
    BCT -->|"提供 AI 的接入点：Compiler Pass"| AAC
    POEA -->|"为 AI 提供推荐与补全的词汇表"| AAC
```

阅读顺序即上表顺序：BOSE 立论，BCT 给出机制，POEA 沉淀资产，AAC 界定人机边界。

BCT 管线的扩展输入（非第四理论，而是机制层并列规格）：

| 文档 | 角色 | 回答的问题 |
|------|------|-----------|
| [Presentation Spec](PRESENTATION.md) | 产品呈现规格 | 信息如何组织？视图如何声明消费？ |
| [Interaction Pattern](INTERACTION.md) | 呈现侧交互模式库 | 交互壳如何 Pattern 化且与业务 Pattern 分库？ |
| [Data Projection](DATA-PROJECTION.md) | 信息需求派生中间态 | 页面需要什么数据？如何同步前后端？与集成对接如何分仓？ |

理论层之下有两份互补文档：

| 文档 | 角色 | 回答的问题 |
|------|------|-----------|
| [BM-Spec 设计](BM-SPEC.md) | 设计论述 | 为什么四层架构？表达力边界？如何构建规范？ |
| [**BM Spec 正式规范**](../spec/README.md) | **规范正文** | **Business Model 必须满足什么？** |
| [DDD 对照](DDD-vs-SoftwareCompiler.md) | 思想谱系展开 | 与 DDD 何处承继、何处分歧？哪些痛点可机制化解决？ |
| [SDD 对照](SDD-vs-SoftwareCompiler.md) | 思想谱系展开 | 与 Spec-Driven Development 有何不同？哪些流程成果可借鉴？ |
| [MDA 遗产](MDA-Legacy.md) / [可落地建议集](mda/README.md) | 思想谱系展开 | MDA 虽败，其 OCL / 追溯性 / QVT / MOF 等成果哪些仍可借鉴？单篇论述见 `MDA-Legacy.md`；逐条锚定项目真实文件并给出草拟片段的可执行系列见 `mda/`（P0 表达式与溯源、P1 纪律与组合、P2 语义 diff / fUML / ODM） |
| [A2UI / AGenUI 对照](A2UI-vs-Presentation.md) | 思想谱系展开 | 与 Agent→UI 协议及 AGenUI 何处同构、何处分歧？PS 可吸收什么？ |
| [当代本体论对照](Ontology-vs-SoftwareCompiler.md) | 思想谱系展开 | 与 Palantir / OWL / Agent 语境本体何处同构、何处分歧？Domain DSL 该接哪一层？ |

[BM-Spec 设计](BM-SPEC.md) 是 BCT 开放问题 1、3 的设计答案；[spec/](../spec/README.md) 是将设计落地为可检验 normative 文本的载体。语料驱动的证据见 [corpus/](../corpus/README.md)；ERP/CRM 域 Pattern 纳入判断见 [corpus/erp-crm-patterns.md](../corpus/erp-crm-patterns.md)。

本轮理论构建对话的浓缩决策见 [对话核心纪要](对话核心纪要.md)（独立纪要，不替代正式理论正文）。

权限观察命名（非规范）：[SRA 干系人关系型授权](SRA.md)——来自交付型系统的三层权限标尺（系统境 × 对象境 × 关系传导），对照 RFC-0001 与权限族缺口。与 Casbin 等策略引擎的对照见 [SRA-vs-Casbin.md](SRA-vs-Casbin.md)。

---

## 2. 思想谱系与前车之鉴

学派不是凭空发明的。诚实地列出承继与批判的对象，是理论成立的前提。

### 2.1 承继

- **编译原理**：Source → AST → IR → Target 的分层思想、Pass 架构、语义保持（semantic preservation）的正确性标准。
- **DDD（Eric Evans, 2003）**：统一语言（Ubiquitous Language）、领域模型是核心资产。BOSE 接受其问题定义，拒绝其解决方案——DDD 把领域模型仍然写在代码里，模型与实现没有机器可验证的对应关系。对照与展望见 [DDD-vs-SoftwareCompiler.md](DDD-vs-SoftwareCompiler.md)。
- **Analysis Patterns（Martin Fowler, 1996）**：企业业务存在可复用的分析模式。POEA 接受其观察，批判其形态——Fowler 的模式是给人读的文档，POEA 要求模式是可执行、可参数化的编译单元。
- **Language Workbenches（JetBrains MPS、Xtext）**：DSL 工程化是可行的，但它们服务于“造语言的人”，没有回答“企业软件该用什么语言描述”。

### 2.2 批判：为什么 MDA 失败了

OMG 的 MDA（Model-Driven Architecture, 2001）与本学派高度同构：PIM（平台无关模型）对应 Business IR，PSM（平台相关模型）对应 Target IR，模型变换对应 Compiler Pass。**MDA 失败了，学派必须回答为什么这次不同。**

MDA 的四个致命伤，以及本学派的对应回答：

| MDA 的失败原因 | 本学派的回答 |
|---------------|-------------|
| **建模成本高于编码成本**：UML 模型比代码更难写、更难改，收益倒挂 | AI 承担建模成本：补全、推断、推荐（见 [AAC](AAC.md)）；DSL 采用轻量文本格式（YAML/DSL），可 diff、可版本化，建模成本低于编码成本 |
| **模型表达力不足，模型外扩展失控**：模型覆盖不了的部分靠手写代码补，最终模型与代码失同步，模型沦为文档 | 以 Pattern 提高表达密度（见 [POEA](POEA.md)）；明确适用边界（见 BOSE §6），不宣称覆盖一切；生成物与模型的同步由确定性重编译保证，而非人工维护 |
| **重量级标准与厂商锁定**：UML/XMI/MOF 标准繁重，工具链封闭昂贵 | 开源、纯文本 IR、schema 公开；Target 可由任何团队自行扩展，不存在唯一权威 |
| **忽视了“模式”这一层**：MDA 只有元模型，没有沉淀业务模式，每个模型都从零画起 | Pattern 是一等公民：CRUD、审批、主从、树等直接作为语言级构造（见 [POEA](POEA.md)） |

一句话总结：**MDA 死于建模成本与表达力，而大模型恰好消解了这两个成本。** 这是时机论据，不是技术论据——时机论据同样重要，深度学习理论在 1980 年代就存在，成立却在 GPU 之后。

批判之外，MDA 仍有可借鉴的成果（OCL 约束范式、模型追溯性、QVT 声明式变换、MOF 分层纪律等）。单篇论述见 [MDA-Legacy.md](MDA-Legacy.md)；逐条锚定本项目真实文件（spec/、internal/、docs/rfcs/）并给出可落地的草拟片段（schema 字段、Go 签名、RFC 草稿、conformance 用例）的可执行系列见 [mda/README.md](mda/README.md)。

### 2.3 与同时代路线的区别

- **Low-Code/No-Code**：面向 UI 与流程拖拽，业务语义锁死在私有运行时里，无法迁移、无法 diff、无法被 AI 理解。学派要求业务定义是开放文本。
- **AI Coding（Copilot/Cursor 范式）**：以代码为最终产物，无稳定中间表示，同一意图多次生成结果漂移，无回归锚点（详见 [AAC](AAC.md) §2）。学派把 AI 放进编译管线而非输出端。
- **Spec-Driven Development（GitHub Spec Kit 等）**：以结构化规格（PRD / Plan / Tasks）为可执行源，经 AI Agent 生成实现；与学派共享「意图高于代码」的前提，但规格仍是自然语言 Markdown，确定性编译与 Dual IR 不在其主路径上。对照与借鉴见 [SDD-vs-SoftwareCompiler.md](SDD-vs-SoftwareCompiler.md)。
- **当代本体论（Palantir Ontology、Agent 语境本体、OWL 回潮）**：共享「业务必须机器可读、AI 不能当事实源」的诊断，但把结构做成已有软件之上的运行时孪生 / Agent 上下文，而不是可编译的源代码。对照见 [Ontology-vs-SoftwareCompiler.md](Ontology-vs-SoftwareCompiler.md)。
- **Scaffold/Generator**：一次性生成后靠人维护，业务变更无法重编译。学派要求生成是可重复的编译，不是一次性的脚手架。

---

## 3. 学派的可证伪性

一套不能被证伪的理论只是修辞。学派对自己提出以下可检验命题，任何一条被证伪都要求修订理论：

1. **表达力命题**（BOSE/POEA）：一个真实 CRM 的结构化部分（实体、关系、CRUD、权限、审批）能被 Business Model 完整表达，模型外扩展占比低于 20%。
2. **稳定性命题**（BCT）：同一 Business IR 重复编译，输出逐字节一致；业务不变而更换 Target（如 Laravel → Spring），Business IR 零修改。
3. **收敛命题**（POEA）：随样本增长，企业信息系统所需的业务模式集合收敛于低两位数（约 20–30 个），而非线性发散。
4. **协作命题**（AAC）：AI 参与的每一个 Pass，其输出经确定性验证后的缺陷率显著低于 AI 直接生成等价代码的缺陷率。
5. **资产命题**（BOSE）：以 Business Model 为资产的系统，其技术栈迁移成本相比传统系统下降一个数量级。

五项命题的样本单位、对照组、公式、阈值与当前证据状态统一定义在 [实验协议](VALIDATION.md)。现有 MVP 与 corpus 只提供可执行性和机制存在性的初步证据；在没有按协议取得基线数据前，表达力、收敛、协作与资产结论均属于**未验证假说**。

---

## 4. 术语表（Canonical Vocabulary）

学派内所有文档使用统一术语，定义以本表为准：

| 术语 | 定义 | 所属理论 |
|------|------|---------|
| Business Knowledge | 关于企业如何运作的知识：实体、规则、流程、权限 | BOSE |
| Technical Knowledge | 关于如何在特定平台实现的知识：框架、数据库、协议 | BOSE |
| Business Model | 对一个企业业务的完整描述，软件真正的源代码 | BOSE |
| Business DSL | 供人书写 Business Model 的具体语法 | BCT |
| Business IR | Business Model 的规范化机器表示，技术无关 | BCT |
| Capability IR | 实现层中间表示：Pattern 展开产生的可移植、业务能力级中间表示（actions / pages / menus），不含物理表名；位于 Business IR 与 Target IR 之间。概念架构归入 Target IR 一侧的派生中间态，不改变 Dual IR 两层哲学 | BCT / POEA |
| Target IR | 面向一类平台的可移植技术表示，不含具体框架词法 | BCT |
| Presentation Spec | 与 BIR 并列的呈现规格：视图、列序、组合列、强调档位；只引用 BIR 符号；可绑定 Interaction Pattern；可声明信息需求 | BCT / [PRESENTATION](PRESENTATION.md) |
| Interaction Pattern | 呈现侧可执行交互模式（页壳/向导/抽屉等）；与 POEA 业务 Pattern 分库 | [INTERACTION](INTERACTION.md) |
| Data Projection | 由 PS 消费声明派生的信息需求图；经授权裁剪后 Lower 到前后端数据契约；非第三业务源；**不是**对外集成口 | BCT / [DATA-PROJECTION](DATA-PROJECTION.md) |
| Integration Contract | 对外/中间件对接契约（常经 Declared Service）；与 Data Projection 同族兄弟、分仓，禁止写入 Presentation | [BM-SPEC](BM-SPEC.md) §3 / [DATA-PROJECTION §5](DATA-PROJECTION.md) |
| Compiler Pass | IR → IR 的变换，编译管线的组成单元 | BCT |
| Renderer | Target IR → 代码的最后一步，唯一允许出现框架词法的层 | BCT |
| Pattern | 可参数化、可组合、可执行的**业务**模式，语言级一等公民（不含 UI 交互壳） | POEA |
| Expansion | Pattern 在 IR 上的展开：一次确定性的 IR → IR 变换 | POEA |
| AI Pass | 由 AI 驱动、输出必须经确定性验证的 Compiler Pass | AAC |
| Business Engineer | 学派设想的新职业角色：设计与审计 Business Model 的人 | BOSE |
| Kernel | Business Model 语言的极小内核：实体/字段/关系/约束元模型 | BM-Spec |
| Expression | 受限表达式语言：非图灵完备、无副作用、保证终止 | BM-Spec |
| Controlled Extension | 受控扩展层：模型无法表达的能力通过契约、登记和命名扩展点显式接入；既有分类标识为 `Escape` | BM-Spec |
| Model-external Extension Ratio | 模型外扩展占比：衡量必须依赖模型外实现的业务规则或能力点；20% 为诊断性警戒线 | BM-Spec / BOSE |
| Capability Registry | 能力注册表：统一登记 Function / Service 的契约，供编译器与建模环节发现 | BM-Spec |
| Declared Function | 声明式计算/校验函数：契约在模型内，实现在模型外；可进入 Expression | BM-Spec |
| Declared Service | 声明式系统服务：允许副作用；用于 Workflow / Action / Agent，默认禁止进入 Expression | BM-Spec |
| Capability Catalog | 能力发现接口：list / get / resolve / search，暴露清单与详细用法 | BM-Spec |
| Projection Degradation | 投影降级：含外部能力的规则或动作显式收缩为部分层执行 | BM-Spec |
| Conformance Level | 实现声明符合 BM Spec 的能力子集（Level 1–3） | [spec/07-conformance.md](../spec/07-conformance.md) |
| BM Spec | Business Model 的正式规范正文（normative） | [spec/README.md](../spec/README.md) |

**简写展开**（`Q2C`、`BIR`、`SRA` 等缩写 → 全称）见 [docs/abbreviations.md](../docs/abbreviations.md)；概念定义仍以本表为准。

---

## 5. 理论与实现的关系

理论指导实现，实现检验理论。本仓库的映射关系：

| 理论构造 | 仓库实现 |
|---------|---------|
| Business IR | `schemas/business.ir.schema.yaml`、`internal/bir/` |
| Capability IR | `schemas/capability.ir.schema.yaml`、`internal/capir/` |
| Presentation Spec | `schemas/presentation.spec.schema.yaml`、`examples/crm/presentation.yaml`（`presentation.x6` 已接线） |
| Data Projection | 理论见 [DATA-PROJECTION.md](DATA-PROJECTION.md)；Pass 未接线（今日近似为视图字段消费集） |
| Target IR | `schemas/backend.ir.schema.yaml`、`schemas/frontend.ir.schema.yaml`、`internal/tir/` |
| Compiler Pass | `internal/pass/` |
| Renderer 与词法边界 | `internal/render/`、`templates/*/overlays/` |
| Pattern（Level 2 Core） | crud、master-detail、lifecycle、ownership、RBAC 的声明与展开；lookup 为扩展 |
| AI Pass | 尚未实现（MVP 明确不做，见 `MVP.md`） |

实现落后于理论是正常状态；理论声称而实现长期无法兑现的部分，应回到 §3 的证伪流程。
