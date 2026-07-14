我认为，**PHILOSOPHY.md** 不应该只是介绍设计理念，而应该像 Rust 的 *The Rust Philosophy*、Unix Philosophy、LLVM Design 那样，成为整个项目的"宣言（Manifesto）"。

对于 **Software Compiler**，我建议把它定位为：

> **AI 时代企业软件开发的设计哲学。**

---

# PHILOSOPHY.md

````markdown
# Software Compiler Philosophy

> Software is no longer written.
>
> Software is compiled from business.

---

# Introduction

过去几十年，软件开发的核心工作一直是：

**编写代码。**

于是形成了整个行业：

```
Business
    ↓
Requirements
    ↓
Programmer
    ↓
Code
    ↓
Software
```

程序员负责：

- 理解需求
- 设计数据库
- 编写 API
- 编写页面
- 编写权限
- 编写工作流

代码成为软件唯一的表达方式。

---

AI 的出现改变了这一切。

今天，大模型已经能够稳定生成大量代码。

代码开始逐渐成为一种中间产物，而不再是最终目标。

Software Compiler 正是建立在这一变化之上。

---

# The Problem

真正复杂的，从来不是代码。

真正复杂的是：

企业如何运作。

例如：

- 一个客户可以拥有多个联系人；
- 合同审批需要经过三级审批；
- 发票只能由财务确认；
- 销售经理只能查看自己的客户；
- 超过一定金额必须升级审批。

这些都属于：

**Business Knowledge。**

而不是：

Programming Knowledge。

---

# Business is the Source Code

Software Compiler 提出一个新的观点：

> 企业业务，就是软件真正的源代码。

程序员不应该重复实现这些业务。

Compiler 应该负责：

把业务编译成为软件。

因此：

```
Business
    ↓
Compiler
    ↓
Software
```

而不是：

```
Business
    ↓
Programmer
    ↓
Code
```

---

# Code is an Artifact

代码仍然重要。

但是：

它只是：

Compiler 的输出。

而不是：

设计的核心。

因此：

Laravel、

Vue、

Flutter、

Spring、

Go、

都只是：

Target。

而不是：

Architecture。

---

# Business before Technology

企业不会因为：

Laravel 升级。

而改变自己的业务。

企业不会因为：

Vue 升级。

而改变自己的审批流程。

因此：

业务必须独立于技术。

Software Compiler 永远坚持：

Business First。

---

# Dual IR

很多代码生成器：

```
Template

↓

Code
```

看起来简单。

实际上：

模板越来越复杂。

最终：

模板变成：

另一种程序。

Software Compiler 使用：

```
Business IR

↓

Target IR

↓

Renderer

↓

Code
```

Business IR：

保持业务语义。

Target IR：

表达技术细节。

两者互不污染。

---

# Pattern is More Important than Code

绝大部分企业软件都在重复：

- CRUD
- Master Detail
- Approval
- Dashboard
- Workflow
- Tree
- Import
- Export

真正应该复用的：

不是代码。

而是：

Business Pattern。

Pattern：

代表一种成熟的业务解决方案。

Compiler：

负责实例化 Pattern。

---

# Compiler Instead of Generator

Generator：

通常：

输入：

```
Template
```

输出：

```
Code
```

Compiler：

输入：

```
Business Model
```

输出：

```
Executable Software
```

二者最大的区别：

Compiler：

理解业务。

Generator：

理解文本。

---

# AI is Part of the Compiler

Software Compiler 并不是：

替代 AI。

而是：

把 AI 放在正确的位置。

AI 可以：

- 补全 Domain
- 推断字段
- 推荐 Pattern
- 自动建立关联
- 自动生成 Workflow
- 自动优化 UI
- 自动生成 Agent

但是：

最终的软件：

仍然来自：

Compiler Pipeline。

这样：

AI：

可以不断进步。

Compiler：

保持稳定。

---

# One Source of Truth

企业业务：

只能有一份定义。

所有内容：

全部来自：

Business IR。

例如：

Customer：

自动生成：

- 数据库
- API
- 权限
- 页面
- 菜单
- Workflow
- Agent

无需重复定义。

---

# Evolution

Software Compiler 并不是替代程序员。

而是：

改变程序员的工作。

过去：

程序员主要写：

CRUD。

未来：

程序员主要设计：

Business。

程序员：

越来越像：

Compiler Engineer。

越来越少：

Template Writer。

---

# Vision

未来的软件开发：

```
Business

↓

Business Compiler

↓

Enterprise Software
```

而不是：

```
Business

↓

Millions of Lines of Code
```

---

# Our Mission

Software Compiler 希望建立：

企业软件共同语言。

未来：

CRM、

ERP、

MES、

OA、

WMS、

甚至 AI Agent，

都能够建立在同一个 Business IR 之上。

软件开发，

最终回归：

业务本身。
````

---

## 我建议增加一篇比 README 更重要的文档：**MANIFESTO.md**

实际上，我认为 **Software Compiler** 真正的"灵魂"不是 README，而是一份宣言。

像下面这些项目，都有一篇能够奠定思想高度的文档：

* Linux → 《UNIX Philosophy》
* Rust → 《The Rust Book》《Fearless Concurrency》
* React → 《Thinking in React》
* Rails → 《Convention over Configuration》
* Kubernetes → 《Declarative Infrastructure》

Software Compiler 也应该有一篇对应的宣言，例如：

> **The Software Compiler Manifesto**

它不讲 API、不讲架构，而是回答三个根本问题：

1. **为什么 AI 时代需要 Software Compiler，而不仅仅是更强的代码生成模型？**
2. **为什么企业软件的真正源代码应该是 Business，而不是 Code？**
3. **未来十年的企业软件开发范式将如何从“Programming”演进到“Business Compilation”？**

如果这篇宣言写得足够有说服力，它会成为整个项目最具传播力、也最能吸引开发者、架构师和投资人的核心文档。事实上，我认为它的重要性甚至高于 README。
