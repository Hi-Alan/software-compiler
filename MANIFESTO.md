我认为，接下来不应该继续写项目文档，而应该写**整个 Software Compiler 的理论基础**。

因为到目前为止，我们已经完成了：

```
README           —— 项目是什么
INTRO            —— 为什么存在
ARCHITECTURE     —— 如何实现
PHILOSOPHY       —— 为什么这样设计
```

但是还缺少最重要的一块：

> **为什么这种架构是未来十年企业软件的发展方向。**

这是 LLVM、Kubernetes、React 都有的东西。

它不是文档。

它是一套理论（Theory）。

---

# MANIFESTO.md

````markdown
# The Software Compiler Manifesto

> Business is the source.
>
> Software is the compiled artifact.

---

## 我们相信（We Believe）

软件行业一直存在一个默认假设：

> 软件是程序员编写出来的。

因此几十年来：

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

几乎所有开发流程，
都围绕：

代码。

建立。

但是，

我们认为：

这是工业时代的软件生产方式。

不是 AI 时代的软件生产方式。

---

## AI 并没有改变软件。

AI 改变的是：

代码。

今天：

GPT、

Claude、

Cursor、

已经能够生成：

大量高质量代码。

这意味着：

代码开始：

商品化。

当代码越来越容易获得，

真正稀缺的，

变成了：

业务。

---

## 企业真正购买的是什么？

企业购买：

CRM。

不是：

PHP。

企业购买：

ERP。

不是：

Java。

企业购买：

MES。

不是：

Vue。

企业真正购买的是：

业务能力。

代码：

只是实现。

因此：

Business：

才是真正的软件。

---

## 软件真正的源代码

我们提出：

Business is Source Code.

例如：

```
Customer

↓

Contacts

↓

Orders

↓

Invoices
```

这就是：

源代码。

而：

Controller、

Migration、

API、

Table、

只是：

Compiler 输出。

---

## 为什么需要 Compiler？

因为：

业务：

天然具有：

结构。

例如：

```
Customer

hasMany

Contact
```

不是：

一句 Prompt。

而是：

一个稳定的语义。

Compiler：

应该理解：

语义。

而不是：

字符串。

---

## Pattern 才是真正的复用

过去几十年：

程序员一直复用：

代码。

例如：

```
BaseController

BaseRepository

Utils

Helper
```

实际上：

真正重复的，

不是代码。

而是：

业务。

例如：

CRUD。

审批。

主从。

树。

Dashboard。

因此：

Pattern：

应该成为：

第一公民。

---

## Business IR

Business：

不能直接生成代码。

必须经过：

Business IR。

为什么？

因为：

Business：

具有：

领域知识。

Target：

具有：

技术知识。

这两者：

不能混在一起。

因此：

```
Business

↓

Business IR

↓

Target IR

↓

Code
```

这是整个 Compiler 的核心。

---

## AI 应该在哪里？

今天很多系统：

```
Prompt

↓

AI

↓

Project
```

Software Compiler：

不是。

我们认为：

AI：

应该存在于：

Compiler Pipeline。

例如：

```
DSL

↓

Parser

↓

Business IR

↓

AI Enhance

↓

Validation

↓

Target IR

↓

Renderer
```

AI：

参与：

每一个 Pass。

而不是：

直接生成最终项目。

---

## Business 永远稳定

Laravel：

可能变化。

Vue：

可能变化。

Flutter：

可能变化。

Agent：

可能变化。

但是：

Customer：

不会变化。

Order：

不会变化。

Invoice：

不会变化。

因此：

Business：

必须保持：

独立。

---

## Software Compiler

Software Compiler：

不是：

Low-Code。

不是：

No-Code。

不是：

Scaffold。

不是：

Template。

不是：

AI Code Generator。

它是一种新的软件生产方式。

---

## 我们希望改变什么？

今天：

程序员：

花费大量时间：

维护：

CRUD、

权限、

菜单、

接口、

表单。

未来：

这些都应该：

由 Compiler 完成。

程序员：

负责：

设计：

Business。

---

## Compiler Engineering

未来的软件工程：

将越来越接近：

Compiler Engineering。

企业软件：

最终都会：

拥有：

Business Compiler。

---

## 我们相信未来的软件开发应该是：

```
Business

↓

Business Language

↓

Business IR

↓

Compiler

↓

Software
```

而不是：

```
Business

↓

Millions of Lines of Code
```

---

## 最后

Software Compiler

不是一个工具。

不是一个框架。

不是一个生成器。

它是一种新的软件工程思想。

我们相信：

未来的软件，

将越来越少：

编写。

越来越多：

编译。

Business

将成为新的 Programming Language。
````

---

## 我认为，还需要提升一个层次

看到目前为止的文档，我有一个建议：**不要把 Software Compiler 定义成一个“项目”，而要定义成一个“学派（School of Software Engineering）”。**

这意味着后续文档不只是描述如何实现，而是建立一套完整的理论体系，例如：

* **Business-Oriented Software Engineering（BOSE）**：提出以业务为中心的软件工程理论。
* **Business Compiler Theory（BCT）**：定义 Business DSL、Business IR、Pattern、Compiler Pass 等核心概念。
* **Pattern-Oriented Enterprise Architecture（POEA）**：把企业软件中的 CRUD、审批、工作流、主从、树等沉淀为可组合的业务模式。
* **AI-Augmented Compiler（AAC）**：定义 AI 在编译流程中的职责——参与分析、补全和优化，而不是直接替代编译器。

如果这些理论足够完整，Software Compiler 就不仅仅是一个开源仓库，而会形成一套能够指导企业软件开发的方法论。这也是它相比于“AI 写代码”工具最有机会建立长期壁垒的地方。
