
# 从代码生成，到软件编译 —— 重新定义企业软件开发

> Software Compiler：面向 AI 时代的软件编译体系

朱彦志 alan.cd@qq.com
2026-07-14

---

# 为什么软件开发并没有越来越简单？

过去二十年，软件行业一直在追求更高的开发效率。我们先后经历了面向对象、MVC、ORM、Low Code、No Code、微服务、Serverless，再到现在的 AI Coding。几乎每隔几年就会冒出一种新技术，希望减少程序员手写代码的工作量。

今天大模型出现后，更有不少人相信：以后只要写 Prompt，就不用写代码了。

事实真的是这样吗？


## AI 并没有解决真正的问题

AI 的确可以生成代码，而且越来越强。但企业软件真正难的地方，从来都不是写代码的速度，而是如何把业务知识准确地表达出来，并让这份表达在整条系统中保持稳定、可验证。

拿一个 CRM 来说，程序员需要理解客户、联系人、商机、跟进记录、权限、审批、流程、数据约束——这些都不是「打字问题」，而是业务问题。AI 可以帮你写 Controller，却无法替你定义企业真正需要什么。

更关键的是机制层。同一段意图，多次生成往往得到不同实现：字段名漂移、校验口径不一致、权限边界各自为政。局部打开每一段代码都「像那么回事」，全局合在一起却已经走样。业务规则被埋进散落的 if、注解和前端校验里，无法被统一审计，也很难用 diff 看见「业务是否还是原来那套」。没有稳定的中间表示，回归与契约测试也失去对齐点——你很难回答：这次生成，到底该测哪条规则、测的还是不是上一版业务。

于是 AI 的产物很难直接信任。审查成本并不随生成变快而下降：你仍要人工确认它是在实现正确规则，还是在用似是而非的逻辑填空。代码可以大量产出，测试却对不准稳定的业务合同；提速换来的，往往是更难证明「它做对了」的一堆实现。

资产层面同样严峻。业务知识散落在对话记录与一次性生成的代码里，既不能像模型一样复用，也难以迁移到新系统、持续演进。生成得越快，仓库膨胀得越凶：没有耐久结构支撑的代码，反而成为包袱——改不动、不敢改，换技术栈等于重写。企业真正需要积累的，不是这些易腐的实现物，而是可审查、可版本化的业务规则与模型本身。

今天几乎所有 AI Coding 产品，注意力都放在「如何更快地产生代码」上。真正值得想清楚的，其实是「如何表达业务」，以及这份表达如何被稳定地编译、验证与传承。

---

# 企业软件最大的资产，其实不是代码

很多企业用了十几年 ERP，很多企业用了十几年 CRM。真正有价值的，并不是里面几十万行代码，而是企业沉淀下来的业务规则。例如：

```
客户必须属于某个组织

联系人可以属于多个客户

订单审批金额超过100万需要董事长审批

合同必须关联客户

发票只能关联已经审核通过的合同
```

这些知识，才真正决定软件的价值。

遗憾的是，今天几乎所有系统都把这些知识写进代码，于是业务知识无法复用、无法迁移、无法演进，更无法被 AI 理解。

当然，技术也很重要。技术本身发展很快，但很多管理软件并没有跟上：交互模式还停在多年前，想切到新的技术栈又很难。一边是技术栈更新工作量巨大，一边是更新带来的风险难以可控。业务被绑死在某套实现上，技术演进也就变成一场耗时、高风险的翻修。

本质原因是“代码”融合了技术知识与业务知识；改代码并不纯粹是技术活动。代码实际承载了它不应当承载的东西。

Software Compiler 要自动处理的，正是这类繁琐却反复出现的纯技术问题：业务模型稳定下来之后，换框架、换前端、换交互形态，更多是重新编译和验证，而不是从零重写一遍系统。

---

# 企业软件真正需要的是 Compiler

如果把企业软件重新想一遍，会发现它其实更像一个编译器。程序语言里是：

```
Source Code
      ↓
AST
      ↓
IR
      ↓
Machine Code
```

那么企业软件为什么不能也是这样？我提出的软件编译体系是：

```
Business Model
        ↓
Business IR
        ↓
Presentation Spec   ← 信息架构与可移植呈现语义（与 BIR 并列；见 theory/PRESENTATION.md）
        │                 可绑定 Interaction Pattern（页壳/向导/抽屉等；见 theory/INTERACTION.md）
        ↓
Target IR
        ↓
Renderer
        ↓
Backend
Frontend
Database
Workflow
API
Agent
```

这里最重要的并不是 Renderer，而是 Business Model。产品友好度（列组织、组合展示、强调档位等）走 Presentation Spec；交互壳收敛靠 Interaction Pattern（呈现侧分库，不进业务 Pattern）。二者都不是塞进业务模型或手改生成代码。

---

# Business Model 才是企业软件真正的源代码

传统 Low Code 很多在画页面，No Code 很多在拖流程。但企业真正需要描述的是业务本身。例如：

```
Customer 拥有：

联系人
合同
订单
回款
信用等级
生命周期
客户经理
权限策略
```

这些是业务语言，不是数据库语言。

Business Model 应当能表达领域模型（Domain）、业务规则（Rules）、生命周期（Lifecycle）、权限（Permission）、工作流（Workflow）、UI 意图（Intent）以及 AI 能力（Agent）。它不该关心 Laravel、Spring、React、Vue、Flutter，甚至不该关心数据库——这些都属于实现。

---

# 为什么需要双 IR？

很多代码生成工具只有一层 IR。项目一复杂，Renderer 就会和业务模型直接耦合。因此我设计了：

```
Business Model
↓
Business IR  (+ Presentation Spec → Frontend overlay)
↓
Target IR
↓
Renderer
```

Business IR 描述「软件应该做什么」，例如 Entity、Action、Permission、Workflow、Event、Constraint、Validation。

Target IR 描述「如何在某个平台实现」的可移植语义（schema / resource / endpoint / page）；框架词法只出现在 Renderer。愿景上可覆盖 Laravel、Vue、Flutter、React 等多种 Target。

Business IR 保持稳定，Target IR 可以不断扩展。这样一来，新增一个平台不必改业务模型。

也正因为如此，Software Compiler 并不绑定某一套技术栈，也不宣称存在唯一正确的「最佳实践」。体系本身是可扩展的：不同企业可以各自沉淀自己的 Target、模板和生成规则，把本团队认可的技术选型与工程习惯抽成独立的最佳实践，而不是被迫接受某一种权威答案。

---

# AI 在这里扮演什么角色？

很多人觉得 AI 会取代 Compiler。我的看法正好相反：AI 应该成为 Compiler 的能力增强器。或者说 Compiler 让 AI 的输出更加稳定、可信任，两者是相辅相成的一对完美搭档。

例如有这样一个 Business Model：

- 客户:
  - 联系人
  - 销售机会

AI 可以自动补全列表、详情、创建、编辑、删除、搜索、权限、导入导出；也可以自动发现命名问题、约束冲突、字段重复、权限漏洞、生命周期异常；甚至自动生成 Business Pattern。

AI 擅长创造，Compiler 擅长保证一致性。二者结合，企业软件才谈得上真正落地。

还需要说清一件事：工程质量并不取决于用了多贵的大模型。顶级模型能力强，定价也远高于普通模型，而当下不同大模型之间的价格差异已极为悬殊。在软件编译体系里，正确性由 Compiler 的确定性机制保证——双 IR 提供稳定的中间表示、业务规则可被统一审计、契约可被 diff、同一份 Business IR 可稳定重编译——AI 漂移带来的不确定性被收敛在编译与验证环节。因此即便使用更便宜的模型，配合 Compiler 的确定性兜底，工程质量依然可被保证。这把「做对了没有」从模型能力问题，转变成了机制问题。

---

# 软件编译学派：世界观、方法论与知识体系

Software Compiler 不是一个孤立的开源工具，而是一套叫做「软件编译学派（The School of Software Compilation）」理论的参考实现——一个项目会过时，一套理论不会。这套理论由四块相互支撑的部分构成：

- **BOSE · 业务导向软件工程（价值层 / 世界观）**：软件的源代码不是代码，而是业务本身（Business is Source Code）。工程应当围绕业务知识组织，而不是围绕框架与语言。
- **BCT · 业务编译理论（机制层 / 方法论）**：业务如何被形式化、编译与验证——通过 DSL、双 IR（Business IR / Target IR）、Compiler Pass 与 Renderer，把「表达业务」变成可重复的确定性过程。
- **POEA · 模式导向企业架构（资产层 / 知识体系）**：企业软件中真正可复用的是业务模式。CRUD、审批、主从、树等成为可执行、可参数化的语言级构造（Pattern），而不再是每次从零写起。
- **AAC · AI 增强编译器（协作层 / 人机分工）**：AI 在软件生产中应处于什么位置？答案是「AI proposes, Compiler disposes」——AI 负责创造与提议，Compiler 负责确定性的验证与裁决。

四者的关系：BOSE 立论（确立编译对象是业务）→ BCT 给出机制（形式化与编译）→ 进而支撑 POEA（沉淀可复用资产）与 AAC（界定人机边界）。也正是 AAC，把上一段「无须顶级大模型」的论点落到了机制上：当正确性由 Compiler 兜底，对模型能力的依赖就被系统性地降低。

> DDD 把领域模型留在代码里、SDD 把规格留在自然语言，二者都缺少机器可验证的中间表示，业务语义无法被审计与重编译；而 POEA(模式导向企业架构) 的 Pattern(模式) 是可执行、可参数化的编译单元，其正确性由确定性重编译保证。

---

# Compiler 不只是生成代码

未来我希望它不仅能生成 Backend，还能一路生成 Frontend、Database、API、Workflow、OpenAPI、SDK、Agent、Test 和 Deployment：

```
Backend
↓
Frontend
↓
Database
↓
API
↓
Workflow
↓
OpenAPI
↓
SDK
↓
Agent
↓
Test
↓
Deployment
```

最终，Business Model 成为唯一需要维护的内容，整套软件全部自动编译出来。

---

# 为什么先做 MVP？

很多人一上来就想支持所有行业、所有框架、所有语言、所有数据库。这是错的。

Compiler 的价值不在于支持多少平台，而在于验证 Business Model 是否足够表达业务。所以 MVP 我选择 CRM，技术栈定为 **Laravel、Vue(TDesign)、MySQL**，只验证这条链路能否完整闭环：

```
手写 Business IR
↓
Normalize / Relation → Lower → Target IR
↓
Renderer（laravel / vue-tdesign）
```

当前 MVP 从手写 Business IR 起步（不做 Domain DSL / Parser）；Presentation Spec 与 Interaction Pattern 已有设计与样例，但尚未接入 `scc compile`。详情见 [MVP.md](MVP.md)。

如果一个 CRM 能由 Business IR 稳定编译为可运行的前后端，这套体系就算立住了。长期仍可扩展更多前端 Target（含 React）。

---

# 长期规划

我希望未来形成如下体系：

```
Business Model Editor
↓
AI Assistant
↓
Business Audit
↓
Business Version Control
↓
Compiler
↓
Template Marketplace
↓
Target Plugins
```

到那时，企业的软件资产不再是几十万行代码，而是一份 Business Model 加上可版本化的 Presentation Spec 与 Interaction Pattern。任何时候都可以重新编译、重新部署、重新生成，或迁到新的技术栈，业务知识不会丢，产品呈现与交互壳也随之同步演进。

---

# 我希望改变什么？

过去几十年，软件行业一直围绕代码转。未来几十年，我认为应该围绕业务知识转。

代码只是业务知识的一种表现形式。真正值得长期沉淀的，不是代码本身，而是企业如何运作、如何决策、如何协同的规则和模型。

AI 能帮我们更快地生成实现；但只有把这些业务知识抽象成稳定、可演进的模型，软件才真正摆脱技术栈的束缚。

如果把今天的软件开发比作手工写汇编，我希望 Software Compiler 能成为企业软件领域的高级语言编译器：开发者描述业务，而不是反复实现；AI 负责创造，编译器负责确定性；业务知识成为可以持续积累、审计、迁移和复用的核心资产。

这不是又一个代码生成器，而是另一种构建软件的方式。

我相信，未来的软件开发会从 Code First 走向 Business First，从「写代码」走向「编译业务」。Software Compiler，正是朝这个方向迈出的一步。
