# The Software Compiler Manifesto

> Business is the source.
>
> Software is the compiled artifact.

---

## 我们相信（We Believe）

软件行业长期存在一个默认假设：**软件是程序员一行行写出来的。**

几十年来，几乎所有开发流程都围绕代码建立：

```mermaid
flowchart LR
    A[Business] --> B[Requirements] --> C[Programmer] --> D[Code] --> E[Software]
```

我们认为，这是工业时代的软件生产方式，不是 AI 时代的软件生产方式。

---

## AI 并没有改变软件

AI 改变的是**代码**。

今天，GPT、Claude、Cursor 已经能够生成大量高质量代码。代码正在商品化——当代码越来越容易获得，真正稀缺的变成了**业务**。

---

## 企业真正购买的是什么？

企业购买的是 CRM，不是 PHP；购买的是 ERP，不是 Java；购买的是 MES，不是 Vue。

企业真正购买的是**业务能力**。代码只是实现手段。因此，Business 才是真正的软件。

---

## 软件真正的源代码

我们提出：**Business is Source Code.**

例如，下面这段业务结构就是源代码：

```mermaid
flowchart TD
    Customer --> Contacts --> Orders --> Invoices
```

而 Controller、Migration、API、Table——只是 Compiler 的输出。

---

## 为什么需要 Compiler？

业务天然具有结构。例如 `Customer hasMany Contact`，这不是一句 Prompt，而是一个稳定的语义。

Compiler 应该理解**语义**，而不是处理**字符串**。

---

## Pattern 才是真正的复用

过去几十年，程序员一直在复用代码——BaseController、BaseRepository、Utils、Helper。

实际上，真正重复的不是代码，而是业务：CRUD、审批、主从、树、Dashboard……

因此，**Pattern 应该成为第一公民**。

---

## Business IR

Business 不能直接生成代码，必须经过 Business IR。

原因在于：Business 承载领域知识，Target 承载技术知识，这两者不能混在一起。

```mermaid
flowchart LR
    A[Business] --> B[Business IR] --> C[Target IR] --> D[Code]
```

这是整个 Compiler 的核心。

---

## AI 应该在哪里？

今天很多系统的做法是：Prompt → AI → Project。

Software Compiler 不是这条路。我们认为，AI 应该存在于 **Compiler Pipeline** 之中：

```mermaid
flowchart TD
    DSL --> Parser --> BIR[Business IR]
    BIR --> AI[AI Enhance] --> Validation
    Validation --> TIR[Target IR] --> Renderer
```

AI 参与每一个 Pass，而不是直接生成最终项目。

---

## Business 永远稳定

Laravel 可能变化，Vue 可能变化，Flutter 可能变化，Agent 可能变化——但 Customer、Order、Invoice 不会变化。

因此，Business 必须保持独立。

---

## Software Compiler 是什么

Software Compiler 不是 Low-Code，不是 No-Code，不是 Scaffold，不是 Template，也不是 AI Code Generator。

它是一种新的软件生产方式。

---

## 我们希望改变什么？

今天，程序员花费大量时间维护 CRUD、权限、菜单、接口、表单。

未来，这些都应该由 Compiler 完成。程序员负责设计 Business。

---

## Compiler Engineering

未来的软件工程，将越来越接近 Compiler Engineering。企业软件最终都会拥有自己的 Business Compiler。

---

## 我们相信未来的软件开发应该是

**应该是：**

```mermaid
flowchart LR
    A[Business] --> B[Business Language] --> C[Business IR] --> D[Compiler] --> E[Software]
```

**而不是：**

```mermaid
flowchart LR
    A[Business] --> B[Millions of Lines of Code]
```

---

## 最后

Software Compiler 不是一个工具，不是一个框架，不是一个生成器。它是一种新的软件工程思想。

我们相信，未来的软件将越来越少被**编写**，越来越多被**编译**。Business 将成为新的 Programming Language。
