# Software Compiler Philosophy

> Software is no longer written.
>
> Software is compiled from business.

---

## Introduction

过去几十年，软件开发的核心工作一直是**编写代码**。整个行业围绕这条链路运转：

```mermaid
flowchart LR
    A[Business] --> B[Requirements] --> C[Programmer] --> D[Code] --> E[Software]
```

程序员负责理解需求、设计数据库、编写 API、页面、权限和工作流。代码成为软件唯一的表达方式。

AI 的出现改变了这一切。今天，大模型已经能够稳定生成大量代码。代码开始逐渐成为一种中间产物，而不再是最终目标。Software Compiler 正是建立在这一变化之上。

---

## The Problem

真正复杂的，从来不是代码，而是**企业如何运作**。

例如：

- 一个客户可以拥有多个联系人
- 合同审批需要经过三级审批
- 发票只能由财务确认
- 销售经理只能查看自己的客户
- 超过一定金额必须升级审批

这些都属于 **Business Knowledge**，而不是 Programming Knowledge。

---

## Business is the Source Code

Software Compiler 提出一个新的观点：**企业业务，就是软件真正的源代码。**

程序员不应该重复实现这些业务；Compiler 应该负责把业务编译成为软件。

| 传统方式 | Software Compiler |
|---------|-------------------|
| Business → Programmer → Code | Business → Compiler → Software |

---

## Code is an Artifact

代码仍然重要，但它只是 Compiler 的输出，而不是设计的核心。

Laravel、Vue、Flutter、Spring、Go——都只是 Target，而不是 Architecture。

---

## Business before Technology

企业不会因为 Laravel 升级而改变自己的业务，也不会因为 Vue 升级而改变自己的审批流程。

因此，业务必须独立于技术。Software Compiler 永远坚持 **Business First**。

---

## Dual IR

很多代码生成器走这条路：

```mermaid
flowchart LR
    A[Template] --> B[Code]
```

看起来简单，实际上模板会越来越复杂，最终变成另一种程序。

Software Compiler 使用双 IR 架构：

```mermaid
flowchart LR
    A[Business IR] --> B[Target IR] --> C[Renderer] --> D[Code]
```

- **Business IR** 保持业务语义
- **Target IR** 表达技术细节

两者互不污染。

---

## Pattern is More Important than Code

绝大部分企业软件都在重复：CRUD、Master Detail、Approval、Dashboard、Workflow、Tree、Import、Export。

真正应该复用的不是代码，而是 **Business Pattern**。Pattern 代表一种成熟的业务解决方案，Compiler 负责实例化 Pattern。

---

## Compiler Instead of Generator

| | Generator | Compiler |
|---|-----------|----------|
| 输入 | Template | Business Model |
| 输出 | Code | Executable Software |
| 理解的对象 | 文本 | 业务 |

二者最大的区别：Compiler 理解业务，Generator 理解文本。

---

## AI is Part of the Compiler

Software Compiler 并不是替代 AI，而是把 AI 放在正确的位置。

AI 可以：

- 补全 Domain
- 推断字段
- 推荐 Pattern
- 自动建立关联
- 自动生成 Workflow
- 自动优化 UI
- 自动生成 Agent

但最终的软件仍然来自 Compiler Pipeline。这样 AI 可以不断进步，而 Compiler 保持稳定。

---

## One Source of Truth

企业业务只能有一份定义，所有内容全部来自 Business IR。

以 Customer 为例，一份定义即可自动生成：数据库、API、权限、页面、菜单、Workflow、Agent——无需重复定义。

---

## Evolution

Software Compiler 并不是替代程序员，而是改变程序员的工作。

过去，程序员主要写 CRUD；未来，程序员主要设计 Business。程序员越来越像 Compiler Engineer，越来越少像 Template Writer。

---

## Vision

未来的软件开发：

```mermaid
flowchart LR
    A[Business] --> B[Business Compiler] --> C[Enterprise Software]
```

而不是：

```mermaid
flowchart LR
    A[Business] --> B[Millions of Lines of Code]
```

---

## Our Mission

Software Compiler 希望建立企业软件的共同语言。

未来，CRM、ERP、MES、OA、WMS，甚至 AI Agent，都能够建立在同一个 Business IR 之上。软件开发，最终回归业务本身。
