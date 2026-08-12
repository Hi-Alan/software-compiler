# Business-Oriented Software Engineering (BOSE)
## 业务导向软件工程

> Structured programming 面向控制流，Object-Oriented 面向数据与行为的封装，
> Business-Oriented 面向企业运作本身。

BOSE 是学派的价值层理论。它不规定任何技术方案，只回答一个问题：**软件工程应该围绕什么组织？** 它的答案是：围绕业务知识，而不是围绕代码。

---

## 1. 三条公理

BOSE 建立在三条公理之上。公理不被证明，但可以被经验反驳（见 [README §3](README.md)）。

**公理一（源代码公理）：企业软件的源代码是业务知识，代码是编译产物。**

企业购买的是 CRM 不是 PHP，是 ERP 不是 Java。判断一个表述属于源代码还是产物，标准是：**它是否会因为技术选型变化而变化。**「客户可以拥有多个联系人」不因 Laravel 换成 Spring 而变化，它是源代码；`class CustomerController` 会，它是产物。

**公理二（半衰期公理）：业务知识的半衰期远长于技术知识的半衰期。**

企业的核心实体（客户、订单、合同、发票）与核心规则（审批、权限、生命周期）通常以十年计；主流技术栈的大版本周期以两三年计。一个把长半衰期知识写进短半衰期载体的工程体系，必然周期性地把资产变成负债——这就是「技术栈迁移等于重写」的根源。

**公理三（分离公理）：业务知识与技术知识可以、且必须被机器可验证地分离。**

「可以分离」是经验命题：企业信息系统的结构化部分（实体、关系、CRUD、权限、流程）确实能技术无关地表达——本仓库的 Business IR schema 就是构造性证据。「必须分离」是工程命题：只要两类知识混在同一载体（代码）里，修改业务就要冒技术风险，升级技术就要冒业务风险，两类演进互相锁死。「机器可验证」是与 DDD 的分水岭：分离不能靠纪律和文档，必须靠形式化载体与编译器强制。

---

## 2. 从公理到推论

**推论 1（单一事实源）：** 业务知识在系统中只能有一份定义。数据库约束、API 校验、前端表单校验、权限判断，都是同一条业务规则在不同层的投影。传统开发中这些投影靠人肉同步，口径漂移是必然而非偶然。BOSE 要求所有投影由编译器从同一份 Business Model 派生。

**推论 2（资产倒置）：** 企业软件资产负债表应当倒置——Business Model 是资产，生成的代码是易耗品（expendable）。代码可以随时丢弃重新编译，就像没有人把 `.o` 文件当资产。由此，「代码库膨胀」「遗留系统」这两个概念在 BOSE 下被重新定义：只要 Business Model 是清晰的，就不存在遗留系统，只存在待重编译的系统。

**推论 3（变更的分类）：** 一切变更请求可分为四类，由不同角色处理、有不同的审计路径、互不阻塞：

| 变更类型 | 改什么 | 典型角色 |
|---------|--------|---------|
| 业务变更 | Business Model / BIR | Business Engineer |
| 模式变更 | Pattern 库 | Compiler Engineer |
| **呈现变更** | **[Presentation Spec](PRESENTATION.md)**（可绑定 [Interaction Pattern](INTERACTION.md)） | 产品 / UX |
| 技术变更 | Target / Renderer / 主题 | 前端 / 平台 |

呈现变更回答「信息如何组织、如何交互与强调」，不改业务规则；其 diff 应可与业务 diff 分离审查。传统开发把四类混在同一个 PR 里，这是 code review 难以回答「业务是否还是原来那套」的原因。

呈现变更的**管线影响面**仍可细分（Layout / Component / Interaction / Data Projection / Query）——详见 [DATA-PROJECTION §5](DATA-PROJECTION.md)。其中仅 Layout/皮肤类应只触 Frontend；引入新字段消费或关联 Include 时，Compiler MUST 经 Data Projection 同步 Backend 投影。**「呈现永远不影响后端」不是正确目标**；正确目标是依赖感知的增量重编译。

**推论 3′（语义稳定、呈现独立）：**

> **Semantic Stability, Presentation Independence**  
> 业务语义保持稳定，表现层可以独立演进。

同一 Business Model 可对应多套 Presentation（桌面管理端、移动端、嵌入控件、Agent UI），而不复制业务源。该原则与推论 3 配套：独立演进的是 PS / Interaction / 主题；业务真相仍只有一份 BIR。

**推论 4（角色演化）：** 程序员的工作重心从实现业务转向两个方向——设计业务（Business Engineer：建模、审计、演进 Business Model）与建设编译器（Compiler Engineer：Pattern、Target、Pass）。产品侧则通过 Presentation Spec（及 Interaction Pattern 选型）演进信息架构与操作流，而不必改业务源。字段→语义组件→技术控件的映射属呈现/Target 侧，不进入 Business Model。这不是「取代程序员」，而是把重复实现与呈现拧绳拆开，如同编译器出现后汇编程序员的演化。

---

## 3. 与既有学说的关系

| 学说 | 共识 | 分歧 |
|------|------|------|
| DDD | 领域模型是核心；统一语言 | DDD 的模型活在代码里，与实现的一致性靠人维护；BOSE 要求模型是机器可验证的形式化制品，实现由编译派生（展开见 [DDD-vs-SoftwareCompiler.md](DDD-vs-SoftwareCompiler.md)） |
| MDA | 模型驱动、PIM/PSM 分层 | MDA 死于建模成本与表达力（详见 [README §2.2](README.md)）；BOSE 以 AI 降低建模成本、以 Pattern 提高表达密度 |
| Low-Code | 减少手写代码 | Low-Code 把业务锁进私有运行时；BOSE 要求业务定义是开放、可 diff、可迁移的文本 |
| AI Coding | AI 极大降低了实现成本 | AI Coding 以代码为终点，无稳定合同；BOSE 以 Business Model 为终点，代码只是投影（详见 [AAC](AAC.md)） |

---

## 4. 工程原则

BOSE 对具体工程实践的约束，按优先级排列：

1. **Business First**：任何设计讨论从业务模型开始，而不是从表结构或 API 开始。
2. **One Source of Truth**：同一业务事实禁止二次定义；发现重复定义即架构缺陷。
3. **Determinism at the Core**：从 Business Model 到软件的路径必须确定、可重放（这条原则在 [BCT](BCT.md) 中形式化，在 [AAC](AAC.md) 中界定 AI 的位置）。
4. **Open Artifacts**：Business Model、IR、Pattern 一律为开放文本格式，可版本化、可 diff、可审计。
5. **显式划界（Controlled Extension）**：模型覆盖不了的部分明确标注为模型外实现，纳入统计（见 §6 的 20% 警戒线），而不是悄悄混入生成物。
6. **Semantic Stability, Presentation Independence**：业务语义稳定沉淀；Presentation / Interaction / 主题可独立演进（推论 3′）。呈现提出的信息需求由 [Data Projection](DATA-PROJECTION.md) 同步运行结构，禁止把业务规则搬进 PS。

---

## 5. 度量体系

BOSE 主张工程度量从代码指标转向业务指标：

| 传统指标 | BOSE 指标 |
|---------|----------|
| 代码行数、提交数 | Business Model 覆盖率（结构化需求中被模型表达的比例） |
| 代码复用率 | Pattern 命中率（新需求被既有 Pattern 覆盖的比例） |
| 测试覆盖率 | 业务规则可审计率（能从模型直接追溯到各层投影的规则比例） |
| 技术债 | 模型外扩展占比（必须手写的业务规则加权点数 / 全部结构化业务规则加权点数；以 [VALIDATION](VALIDATION.md) 为准） |
| 迁移工时 | 重编译成本（换 Target 所需的模型改动量，理论值为零） |
| UI 改版与业务改版搅在一起 | 呈现 diff 可分离率（仅改 Presentation Spec 即可完成的产品改版占比） |

---

## 6. 适用边界（诚实条款）

一个宣称适用于一切的理论不可信。BOSE 明确声明其适用域与不适用域：

**适用域**：结构与规则密集型软件——企业信息系统（CRM、ERP、OA、MES、WMS）、管理后台、SaaS 业务层。特征：实体关系明确、规则可枚举、交互模式收敛。

**不适用域**：
- **算法密集型**：编译器本身、数据库内核、推荐算法——复杂度在算法而非业务结构。
- **体验密集型**：游戏、创意交互、营销页——价值在于独特性，而 BOSE 的价值恰恰在于收敛性。
- **性能关键路径**：需要手工调优的热点代码。
- **探索期业务**：业务本身尚未定型时，形式化为时过早；BOSE 适用于业务从混沌走向结构之后。

企业软件的典型形态是「80% 结构化 + 20% 特异性」。BOSE 的主张不是消灭那 20%，而是让 80% 不再消耗 80% 的人力，并让 20% 的手写扩展有明确的挂载点与审计边界。模型外扩展占比若长期超过 20% 警戒线，说明要么 Pattern 库不成熟，要么该系统不在适用域内——两种情况都应如实承认，而不是扭曲模型去硬套。
