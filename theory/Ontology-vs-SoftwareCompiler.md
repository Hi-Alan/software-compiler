# 当代「本体论」浪潮与软件编译学派：对照

> **Status:** Informative  
> **Date:** 2026-08-13  
> **依据：** [README.md](README.md)、[BOSE.md](BOSE.md)、[BCT.md](BCT.md)、[POEA.md](POEA.md)、[AAC.md](AAC.md)、[BM-SPEC.md](BM-SPEC.md)、[MDA-Legacy.md](MDA-Legacy.md) §7、[mda/07-odm-domain-dsl.md](mda/07-odm-domain-dsl.md)、[Palantir Ontology](https://palantir.com/docs/foundry/ontology/overview/)、[AWS Context Ontology Accelerator](https://aws.amazon.com/about-aws/whats-new/2026/07/aws-context--ontology-accelarator-generally-available/)（2026-07-31）、Latent Space *Ontologies Are So Back*（2026）

本文回答两件事：2024–2026 年被重新炒热的「本体论」实际在卖什么；它与软件编译学派是不是同一条路。非正式规范；实现符合性以 [spec/](../spec/) 为准。

**结论先行：** 诊断层部分同构——企业不能把业务真相交给非结构化文本、一次性代码或 Prompt。机制层不是同一条路。流行本体论回答「AI 如何理解并操作已经在跑的企业」；本学派回答「企业运作规则如何成为软件本身」。把两者说成一回事，会同时低估 Palantir 的运行时野心，和低估本项目的编译主张。

---

## 1. 一句话定位

- **共识：** 业务概念必须有一份机器可读的结构；AI 不能只靠 RAG / Prompt 理解企业。
- **分歧：** 流行本体论把这份结构做成**运行时世界模型**（数字孪生、Agent 上下文、知识图谱）；本项目把它做成**可编译的源代码**（Business Model / BIR），经确定性 Pass 投影成软件。
- **关系：** 共享「语义必须先于实现」的诊断；分叉在产物、位置、确定性和开放程度。本项目已规划、但尚未实现的 Domain DSL（ODM 遗产）更接近学术本体论，而不是 Palantir 那套。

---

## 2. 先消歧：现在流行的不是哪一种本体论

「本体论」至少有三层互不相同的含义。2024–2026 的热度几乎全部落在第 2、3 层，而不是第 1 层。

| 层 | 是什么 | 代表 | 2026 年是否「流行」 |
|----|--------|------|-------------------|
| 哲学 | 存在者如何分类、世界由什么构成 | 亚里士多德、Quine | 否（学术常在，不是本轮热潮） |
| 形式知识表示 | 概念、分类、等价、公理、推理 | OWL / RDF / BFO / UFO / ODM | 工具层回潮，但不是大众叙事主角 |
| 企业运行时语义层 | 把企业的对象、关系、动作、权限做成 AI 和人都能操作的数字孪生 | **Palantir Ontology**、Agent 用 KG、AWS Context Ontology | **是；本轮热潮的主体** |

Palantir 自己的定义最干净：Ontology 是组织的 **operational layer**，覆盖已接入平台的数据集与模型，连到真实世界对应物；包含语义要素（objects / properties / links）和动能要素（actions / functions / dynamic security）。官方还特意声明：它**不是**一层薄的 semantic layer。

学术本体论者通常不会把这套认作 OWL 意义上的本体——没有 TBox 推理、没有形式语义、Functions 可以是任意 TypeScript/Python。这不是贬义，是分类：流行话语借用了「本体论」这个词，实际交付的是**带治理的对象图 + 动作 + 安全模型**。

下文「当代本体论」默认指第 3 层（以 Palantir 为旗舰），并在需要时对照第 2 层（OWL / ODM）和第 3 层的开源变体（AWS、ontology-to-tools）。

---

## 3. 三股同时在涨的浪潮

### 3.1 Palantir Ontology：企业操作系统叙事

这是本轮最成功的产品化。结构可以压成一句：

```text
已有系统（ERP / CRM / MES / 数据湖 / 传感器）
        ↓ 映射
  Object Types · Properties · Link Types     ← 语义（名词）
  Action Types · Functions · Security        ← 动能（动词）
        ↓
  Workshop / AIP / Agent 在这份孪生世界上读写
```

关键设计选择：

1. **坐在已有软件之上，不取代它们。** 数据从系统 of record 流入，Action 再写回。Ontology 是统一操作面，不是新的 CRM/ERP 编译器。
2. **语义必须配动能。** 只描述「航班 / 病床 / 工单是什么」不够；还要定义谁能改什么、改完写回哪里。这是它对传统只读语义层的主要攻击点。
3. **AI 的位置是操作者。** AIP 用 Ontology Augmented Generation（OAG）代替纯 RAG：Agent 看到的是类型化对象和受权动作，而不是文档切片。
4. **封闭平台。** 语言、引擎、工具链（OSDK）绑在 Foundry 上。建模一次，应用与 Agent 复用；代价是厂商锁定。

### 3.2 Agent 语境本体：让概率模型老实

2026 年出现一条更工程化的口号：*Ontologies are so back*。驱动力不是复活 Semantic Web 理想，而是 Agent 在生产环境里不可审计。

典型形态：

- OWL / SHACL / 知识图谱作 **guardrail**：非法动作在执行前被拒绝（OntoGuard 一类）。
- LLM 帮助**起草**本体，专家批准，再存进图谱。
- AWS Context Ontology Accelerator（2026-07-31，Apache 2.0）：从结构/非结构数据起草业务本体（产品、客户、政策、运作规则）→ 专家审改 → 自有知识图谱（W3C）→ 经 MCP 供给任意 Agent。

AWS 这条链路的人机分工，几乎就是本学派 [AAC](AAC.md) 的「AI 提案、人裁决」——但它的消费端是 **Agent 决策**，不是 **编译出软件**。

### 3.3 Ontology-to-tools：把本体编译成 Agent 工具

2026 年出现明确的「编译」提法：把本体论规格编译成可执行 tool interface（常经 MCP），Agent 只能通过这些工具创建/修改知识图谱实例，从而在生成时强制语义约束，而不是事后校验。

这与本项目共享一个机制直觉：**约束应被编译进接口，而不是写进 Prompt。** 编译目标完全不同——一边是 Agent 工具，一边是可部署的企业软件。

---

## 4. 核心对照表

| 维度 | Palantir Ontology | 形式本体（OWL / ODM） | Agent 语境本体（AWS 等） | 软件编译学派 |
|------|-------------------|----------------------|--------------------------|--------------|
| **要解决的问题** | 已有系统碎片化，AI/人无法在同一世界上做决策 | 概念分类、等价、可推理 | Agent 幻觉、不可审计 | 业务写在短半衰期代码里，无法重编译 |
| **本体是什么** | 运行时数字孪生（语义 + 动能 + 安全） | 概念体系（TBox）+ 实例（ABox） | 给 Agent 的受治理上下文 | **源代码**：Business Model / BIR |
| **在栈中的位置** | 已有软件之上的 operational layer | 知识层，独立于应用 | Agent 之前的上下文层 | 软件**之前**的编译输入 |
| **产物** | Foundry 应用、AIP Agent、写回源系统 | 推理结果、对齐、查询 | MCP 工具 / 可解释答案 | Backend / Frontend / DB |
| **复用单元** | Object / Action / Function（企业级） | Class / Property / Axiom | 概念 + 政策 + 规则 | **可执行 Pattern**（跨企业） |
| **动能（动词）** | 一等公民（Action Types） | 弱（描述世界，少编译动作） | 编译成 tools | Pattern Expansion → CRUD / lifecycle / approval |
| **任意逻辑** | Functions = 任意代码 | 公理 + 推理器 | 视实现而定 | Expression 非图灵完备；其余走 Declared Service |
| **AI 的位置** | 在本体上操作（OAG） | 可协助构建 / 查询 | 起草 + 经 MCP 消费 | 提案 IR 增量；编译器裁决（[AAC](AAC.md)） |
| **确定性** | 平台运行时保证事务与权限；逻辑可含 LLM | 推理器确定；构建过程常不 | 图谱确定；起草不 | **同一 BIR 重复编译应对齐** |
| **开放程度** | 封闭平台 | 开放标准（W3C） | 加速器开源，存储可选开放 | 开放文本 IR；Target 可自扩展 |
| **对已有系统** | 映射 + 写回，默认不重写 | 对齐 / 映射 | 连接数据源 | 结构化 80% 应被编译出来，而不是再盖一层 |
| **本项目成熟度对照** | 生产平台 | Domain DSL 为 P2，未实现 | AAC 职责矩阵有，AI Pass 未实现 | MVP：手写 BIR → Laravel + Vue |

---

## 5. 诊断层：确实同构的部分

这些共同点是真的，不必为了划清界限而否认。

**1. 非结构化载体当不了企业合同。**  
Palantir 说传统数仓把操作压扁成窄表，丢失决策；AWS 说实体、规则、政策散落在几十套互相冲突的 schema 和 Prompt 里。BOSE 公理一说企业软件的源代码是业务知识，代码是编译产物。三者打的是同一个靶：Excel、Wiki、对话记录、一次性生成代码，都不能当长期事实源。

**2. 名词不够，还要动词和权限。**  
Palantir 的 kinetic layer（Action + Security）与本项目的 Pattern 族（结构 / 流程 / 权限）同构：企业软件不是只读目录。`ownership`、`rbac`、`approval` 就是动能与治理，只是被做成可展开的编译单元，而不是平台里的 Action Type。

**3. AI 需要类型化世界，而不是文档切片。**  
OAG vs RAG，与 AAC「AI 输出必须是 IR 增量、必须过同一套 Validate」是同一类判断：概率模型可以提案，不能成为事实源。AWS「专家批准每一个元素」几乎是 AAC §4 的人审策略原文。

**4. 一份定义，多处消费。**  
Palantir：对象定义一次，Workshop / Quiver / Agent / OSDK 共用。BOSE 推论 1：同一业务事实禁止二次定义，DB / API / 前端 / 权限都是投影。差别在「消费」是运行时查询还是编译期投影。

---

## 6. 机制层：不是同一条路

同构止于诊断。下面四条分叉决定了产品形态，不能靠换词抹平。

### 6.1 覆盖层 vs 源代码

Palantir 的前提是：**软件已经在跑**（往往是多套、异构、买不掉的）。Ontology 的工作是映射，让人和 Agent 在一份孪生世界上决策，必要时写回。

本项目的前提是：企业信息系统的结构化部分**本来就可以、而且应该**从业务模型编译出来。若 BIR 是源，编译产物的表、API、页面、权限是投影，再在这套投影上盖一层 Palantir 式 Ontology，是第二次定义同一业务——直接违反 BOSE「单一事实源」。

因此：

| 场景 | 更合适的路线 |
|------|-------------|
| 无法重写的遗留 ERP / 多厂商系统林立，要先让 AI 能操作 | 运行时本体（Palantir 类） |
| 新系统或可重编译的结构化业务（CRM / OA / 管理后台） | 编译（本项目） |
| 两者同时存在 | 遗留侧用映射层；本项目编译的系统**不应**再造一份平行本体 |

把 Palantir 的成功直接当成「所以本项目也是本体论」，会漏掉它真正卖掉的东西：在**不能重写**的世界里做操作面。本项目若成立，是让其中一块世界变得**可重写（可重编译）**。

### 6.2 企业级对象图 vs 跨企业 Pattern

Palantir 的 Object Type 是**这一家企业**的数字孪生：这家航司的航班、这所医院的病床。复用发生在平台内（同一 Ontology 上长出许多应用和 Agent）。

POEA 的主张是：真正可复用的不是「客户对象」，而是 **CRUD / 主从 / 审批 / 归属** 这类跨企业重复的机制。Object Type 解决「我们有什么」；Pattern 解决「这类东西通常怎么运作」。没有 Pattern 层，每个企业的本体都从零画对象——这正是学派对 MDA 的第四条批判（只有元模型，没有业务模式）。

Palantir Interfaces（对象形状的多态）接近本项目未做的 Domain DSL 继承，仍然不是 Pattern。`approval` 不是「一种对象形状」，而是一次带不变量的 IR 展开。

### 6.3 任意 Functions vs 最小威力

Palantir 允许 Action 背后的 logic 是业务规则、传统 ML、LLM function、或多步编排。这在操作平台上是诚实的：决策本来就杂。

对本学派，这是 MDA 的原罪重演：**模型外扩展失控**。BM-Spec 的核心不是「表达一切」，而是最小威力：结构用 Kernel，规则用受限 Expression，特异用 Declared Service，并统计 20% 警戒线。Functions 图灵完备之日，就是「可验证、可 diff、可跨层投影」丧失之日。

所以：Palantir 优化的是**表达力与落地速度**；本项目优化的是**可分析性与重编译**。两者都合理，不能同时在同一层语言里取最大值。

### 6.4 封闭运行时 vs 开放编译产物

Low-Code 批判在 [BOSE](BOSE.md) 里已经写过：业务锁进私有运行时，无法迁移、无法 diff、无法被平台外的 AI 稳定理解。Palantir Ontology 在能力上远强于典型 Low-Code，但**资产形态**同类——Ontology 活在 Foundry 里。

本项目要求 Business Model、IR、Pattern 是开放文本。换 Target（Laravel → Spring）时 BIR 零修改，是稳定性命题，不是平台功能开关。

AWS 用 W3C 存自有图谱，在开放程度上更接近本项目；它仍然不编译软件。开放本体 ≠ 可编译业务源。

### 6.5 AI 是操作者还是建模助手

| | 流行本体论 | 本学派 AAC |
|--|-----------|-----------|
| AI 看见什么 | 已发布的对象与动作 | 良构 IR + 明确任务 |
| AI 产出什么 | 决策、写回、工作流编排 | IR 增量提案 |
| 最后一公里有没有 AI | 有（Agent 执行 Action；logic 可含 LLM） | **没有**（Renderer 必须确定） |

AAC 的信任模型是：不信任 AI，信任验证器与编译器。OAG 的信任模型是：信任本体边界（类型、权限、动作目录）去约束 AI。前者把 AI 关在编译管线里；后者把 AI 关在运行时沙箱里。可并存，但不是同一个闸门。

---

## 7. 与本项目已有 ODM / Domain DSL 的关系

本仓库**不是**没有想过本体论。位置很清楚，而且尚未兑现：

- [MDA-Legacy.md](MDA-Legacy.md) §7：ODM（OWL/RDF × MOF）对应尚未实现的 Domain DSL——分类学、等价、属性继承。
- [mda/07-odm-domain-dsl.md](mda/07-odm-domain-dsl.md)：P2 草案；Domain DSL 是 Kernel（M2）与具体 BIR（M1）之间的领域层（M1.5），描述「领域本身」，不是某一个系统的业务模型。
- [POEA.md](POEA.md) §3 的六族是 **Pattern 分类学**，不是领域概念本体。文档自己写了这条界限。

当前 MVP 的 BIR（`entities` + `patterns: [crud]`）是**可编译的业务模式**，不是 OWL 本体，也不是 Palantir Object Type 全集。缺的正是 ODM 那一层：`Customer` / `Client` / 「客商」的等价、`Party → Organization | Person` 的分类、跨系统共享字段上提。

因此：

```text
学术/ODM 本体论  ──►  Domain DSL（P2，未做）     领域不变知识
Palantir Object Type ──►  近似今日 Entity + 关系   某一企业的名词
Palantir Action Type ──►  Pattern Expansion 的产物 某一企业的动词
POEA Pattern         ──►  跨企业可执行机制         本项目真正要沉淀的资产
BIR                  ──►  某一系统的可编译源       今日实现所在
```

若把流行本体论整包吸收进 BIR，会把「这一家的对象图」和「跨企业的模式」压进同一层，Domain DSL 与 Pattern 的分工会塌掉。

---

## 8. 可借鉴 / 不应吸收

### 应认真借鉴

1. **动能必须一等公民。** 只建实体目录、没有 Action / 权限 / 生命周期，AI 仍然只能问答。本项目已有权限族与流程族；缺的是把「动词目录」像 Palantir Action Type 那样当作对外稳定合同（部分已在 Capability IR 的 actions 方向上）。
2. **AI 起草、专家批准、开放存储。** AWS 加速器是 AAC Elicitation 的现成产品形态。可借鉴流程，不要借鉴「批准之后只给 Agent 用」——批准后的制品应是 BIR，而不是仅 MCP 上下文。
3. **约束编译进接口。** Ontology-to-tools 证明：与其靠 Prompt 约束 Agent，不如把合法操作编译成 tool。对本项目，合法操作本就应是编译产物（API / 页面动作 / 权限）；Agent 若要操作本系统，应对准编译出来的契约，而不是另写一套工具描述。
4. **遗留林立时承认映射层。** 学派适用域是结构化信息系统的 80%。集成无法重编译的外部系统时，Declared Service + Integration Contract 才是本体对齐该待的地方，而不是把外部 ERP 的表结构写进 BIR。

### 不应吸收

1. **不要把 BIR 做成 Foundry Ontology。** 坐在已有软件上的数字孪生，与编译软件的源，职责相反。合一的结果通常是：模型既不能重编译，也不能当操作面。
2. **不要引入图灵完备 Functions 作为业务层默认。** 这是 MDA 失败路径。特异逻辑走 Capability Registry，并计入模型外占比。
3. **不要用 OWL 全套作为 Kernel。** 表达力过大则不可判定；BM-Spec 已经拒绝这条路。ODM 只作 Domain DSL 的设计输入（分类 / 等价 / 继承），不进 M2。
4. **不要把 Pattern 降级成某一企业的 Object Type。** 资产命题依赖跨项目收敛（约 20–30 个模式），不是每家公司一份独一无二的孪生。
5. **不要让 Agent 成为最后一公里。** 运行时 Agent 写回可以是 Target 侧能力；编译期 Renderer 必须确定。否则稳定性命题直接不可检验。

---

## 9. 互补、竞争、证伪

三者可以同时为真：

- 对**买不掉的遗留庄园**，运行时本体是目前最能落地的 AI 操作面。
- 对**可重编译的结构化业务**，再盖一层孪生是重复定义。
- 对**跨企业重复的机制**，Object Type 沉淀不够，需要 Pattern。

若出现以下经验，本对照需要修订（而不是靠措辞维持）：

1. 企业信息系统的结构化部分无法以 Business Model 表达，模型外占比长期 ≫ 20%——则 Palantir 式「任意 Functions + 映射已有系统」更诚实。
2. 同一 BIR 换 Target 无法保持业务语义——则「开放编译」相对封闭平台的优势不成立，资产会重新锁进运行时。
3. Pattern 集合随样本线性发散——则企业级对象图（每家一份 Ontology）比跨企业 Pattern 库更符合现实。
4. Agent 操作编译产物的契约，稳定性和治理仍系统性地弱于独立 Ontology 平台——则「编译即本体实例化」这句推论失败，映射层必须成为一等公民，而不是集成特例。

当前证据状态与学派其他命题相同：方向可辩，基线未按 [VALIDATION.md](VALIDATION.md) 取得。本文不把流行度当作正确性证明。

---

## 10. 结论

当代流行的本体论，核心不是亚里士多德，也主要不是 OWL，而是：**给已有企业做一个带权限的、人和 AI 都能读写的对象—动作世界。** Palantir 把它做成封闭操作系统；AWS 等把它做成开源 Agent 上下文；研究侧把它编译成 tools。

与本项目：

- **同：** 业务必须结构化；AI 不能当事实源；名词之外要有动词和治理；一份定义多处消费。
- **不同：** 他们把结构放在软件之上当操作面；本项目把结构放在软件之前当源。他们沉淀的是某一企业的孪生；本项目要沉淀的是跨企业可执行的 Pattern。他们允许任意 logic；本项目用最小威力换可分析性。

一句话：**流行本体论是 AI 时代的企业运行时语义层；软件编译学派是 AI 时代的企业软件编译器。** 诊断撞车，产品不撞车。Domain DSL（P2）才是本项目与形式本体论该对接的层；今日 BIR 不要假装自己已经是本体。
