下面这篇文章，综合了我们这几天对于 **Software Compiler** 的所有讨论，包括：

* 为什么今天的软件开发已经遇到瓶颈
* 为什么 AI 并没有真正解决企业软件开发
* Software Compiler 的核心思想
* Business Model / Business IR / Target IR 的设计
* MVP 规划
* 长期愿景

整体风格偏 **技术思想 + 产品理念**，适合作为 GitHub、知乎、微信公众号、个人博客的第一篇介绍文章。

---

# 从代码生成，到软件编译 —— 我想重新定义企业软件开发

> Software Compiler：面向 AI 时代的软件编译体系

---

## 为什么今天的软件开发越来越难？

过去二十年，软件行业一直在追求更高的开发效率。

我们经历了：

* 面向对象
* MVC
* ORM
* Low Code
* No Code
* 微服务
* Serverless
* AI Coding

几乎每隔几年，就会出现一种新的技术，希望能够减少程序员编写代码的工作量。

而今天，大模型（LLM）的出现，更让很多人认为：

> 以后只需要写 Prompt，不需要写代码了。

事实真的是这样吗？

我认为不是。

---

## AI 并没有解决真正的问题

AI 的确可以生成代码，而且越来越优秀。

但是企业软件真正困难的地方，从来都不是写代码。

真正困难的是：

**如何把业务知识准确地表达出来。**

例如：

一个 CRM。

程序员需要理解：

* 客户
* 联系人
* 商机
* 跟进记录
* 权限
* 审批
* 流程
* 数据约束

这些并不是代码问题。

这些都是业务问题。

AI 可以帮你写 Controller。

但是：

AI 无法替你定义企业真正需要什么。

今天几乎所有 AI Coding 产品，都把注意力放在：

> 如何更快地产生代码。

而真正值得思考的问题应该是：

> 如何表达业务。

---

# 企业软件最大的资产，其实不是代码

很多企业用了十几年 ERP。

很多企业用了十几年 CRM。

真正有价值的，并不是里面几十万行代码。

而是：

企业沉淀下来的业务规则。

例如：

```
客户必须属于某个组织

联系人可以属于多个客户

订单审批金额超过100万需要董事长审批

合同必须关联客户

发票只能关联已经审核通过的合同
```

这些知识，

才是真正决定软件价值的地方。

遗憾的是，

今天几乎所有系统，都把这些知识：

写进代码。

于是导致：

业务知识无法复用。

无法迁移。

无法演进。

更无法被 AI 理解。

---

# 企业软件真正需要的是 Compiler

如果把企业软件重新思考，我们会发现：

它其实更像一个编译器。

程序语言里面：

```
Source Code
      ↓
AST
      ↓
IR
      ↓
Machine Code
```

那么企业软件为什么不能也是这样？

我提出的软件编译体系：

```
Business Workspace
        ↓

Business Model
        ↓

Business IR
        ↓

Target IR
        ↓

Generator
        ↓

Backend
Frontend
Database
Workflow
API
Agent
```

这里最重要的，并不是 Generator。

真正重要的是：

Business Model。

---

# Business Model 才是企业软件真正的源代码

传统 Low Code：

很多都是画页面。

很多 No Code：

很多都是拖流程。

但是企业真正需要描述的是：

业务。

例如：

```
Customer

拥有：

联系人

合同

订单

回款

信用等级

生命周期

客户经理

权限策略
```

这些都是业务语言。

而不是数据库语言。

Business Model 应该能够表达：

* 领域模型（Domain）
* 业务规则（Rules）
* 生命周期（Lifecycle）
* 权限（Permission）
* 工作流（Workflow）
* UI 意图（Intent）
* AI 能力（Agent）

Business Model 不应该关心：

Laravel

Spring

React

Vue

Flutter

甚至不关心数据库。

因为：

这些都属于实现。

---

# 为什么需要双 IR？

很多代码生成工具只有一层 IR。

但是随着项目越来越复杂，就会出现大量 Generator 与业务模型直接耦合的问题。

因此我设计了：

```
Business Model

↓

Business IR

↓

Target IR
```

Business IR：

描述：

> 软件应该做什么。

例如：

```
Entity

Action

Permission

Workflow

Event

Constraint

Validation
```

Target IR：

描述：

> 如何在某个平台实现。

例如：

Laravel：

```
Controller

Policy

Migration

Route

Model

Request
```

React：

```
Page

Component

Form

Table

Action
```

Business IR 是稳定的。

Target IR 可以无限扩展。

这意味着：

新增一个平台，

无需修改业务模型。

---

# AI 在这里扮演什么角色？

很多人认为：

AI 会取代 Compiler。

我的观点恰恰相反。

AI 应该成为 Compiler 的能力增强器。

例如：

Business Model：

```
Customer

联系人

销售机会

```

AI 可以：

自动补全：

```
列表

详情

创建

编辑

删除

搜索

权限

导入导出
```

还可以：

自动发现：

```
命名问题

约束冲突

字段重复

权限漏洞

生命周期异常
```

甚至：

自动生成：

Business Pattern。

因此：

AI 擅长创造。

Compiler 擅长保证一致性。

二者结合，才能真正落地企业软件。

---

# Compiler 不只是生成代码

未来我希望它不仅能够生成：

Backend。

还能够生成：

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

最终：

Business Model 成为唯一需要维护的内容。

整个软件：

全部自动编译。

---

# 为什么先做 MVP？

很多人会希望：

一开始支持：

所有行业。

所有框架。

所有语言。

所有数据库。

这是错误的。

Compiler 的价值，

不是支持多少平台。

而是验证：

Business Model 是否足够表达业务。

因此 MVP 我选择：

CRM。

技术栈：

```
Laravel

React

MySQL
```

只验证：

Business Model

↓

Business IR

↓

Laravel

React

是否能够完整闭环。

如果能够做到：

一个 CRM：

完全由 Business Model 自动生成。

那么整个体系就是成立的。

---

# 长期规划

我希望未来形成如下体系：

```
Business Workspace

↓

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

最终：

企业的软件资产，

不再是几十万行代码。

而是一份：

Business Model。

任何时候：

都可以：

重新编译。

重新部署。

重新生成。

迁移到新的技术栈。

而业务知识，

永远不会丢失。

---

# 我希望改变什么？

过去几十年。

软件行业一直围绕：

代码。

未来几十年。

我认为软件行业应该围绕：

业务知识。

代码只是业务知识的一种表现形式。

真正值得长期沉淀的，不是代码，而是企业如何运作、如何决策、如何协同的规则和模型。

AI 可以帮助我们更快地生成实现，但只有将这些业务知识抽象为稳定、可演进的模型，才能让软件真正摆脱技术栈的束缚。

如果把今天的软件开发比作手工编写汇编，那么我希望 **Software Compiler** 能够成为企业软件领域的高级语言编译器：

开发者描述业务，而不是重复实现；AI 提供创造力，而编译器提供确定性；业务知识成为可持续积累、可审计、可迁移、可复用的核心资产。

这不是一个新的代码生成器，而是一种新的软件构建方式。

我相信，未来的软件开发，将从 **Code First** 走向 **Business First**，从「写代码」走向「编译业务」。

而 **Software Compiler**，正是朝着这个方向的一次尝试。
