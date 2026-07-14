我建议不要继续写普通的文档，而是把整个开源项目提升到接近 LLVM、Vue、Laravel 这些成熟项目的文档体系。

对于 **Software Compiler**，我认为应该有这样一套文档：

```
SoftwareCompiler/
│
├── README.md                    项目首页（5分钟了解）
├── INTRO.md                     为什么要做 Software Compiler
├── ARCHITECTURE.md              总体架构
├── PHILOSOPHY.md                设计哲学
├── ROADMAP.md                   路线图
├── FAQ.md                       常见问题
├── CONTRIBUTING.md              贡献指南
├── LICENSE
│
├── docs/
│
├── compiler/
├── patterns/
├── templates/
├── examples/
```

其中最重要的是 **ARCHITECTURE.md**，它决定别人是否真正理解你的体系。

---

# ARCHITECTURE.md

# Software Compiler Architecture

## Overview

Software Compiler 并不是代码生成器（Code Generator）。

它是一套真正意义上的 Compiler。

整体流程：

```
Business Knowledge
        │
        ▼
 Domain Model
        │
        ▼
 Business DSL
        │
        ▼
Business AST
        │
        ▼
 Business IR
        │
        ▼
 Compiler Passes
        │
        ▼
 Target IR
        │
        ▼
 Template Renderer
        │
        ▼
 Deployable Software
```

整个编译过程始终围绕**业务语义**展开，而不是围绕代码展开。

---

# Compiler Pipeline

## 第一层

Domain Model

描述：

```
Customer

Contact

Order

Invoice

Product
```

这一层完全不知道 Laravel。

不知道 Vue。

不知道数据库。

只有：

> 企业世界。

---

## 第二层

Business DSL

例如：

```yaml
entity: Customer

fields:

- name
- phone
- address

patterns:

- crud
```

DSL 只是：

业务语言。

---

## 第三层

Parser

DSL

↓

AST

例如：

```
EntityNode

FieldNode

PatternNode
```

这里与编程语言 Compiler 完全一致。

---

## 第四层

Business IR

这是整个系统最重要的一层。

例如：

```
Entity

Field

Relation

Permission

Menu

Workflow

Dashboard

Approval
```

Business IR：

完全独立于任何语言。

它描述的是：

企业软件。

而不是：

PHP。

---

## Compiler Pass

所有转换：

全部采用 Pass。

例如：

```
Normalize Pass

↓

Validation Pass

↓

Relation Pass

↓

Permission Pass

↓

Workflow Pass

↓

Menu Pass

↓

API Pass

↓

Target Builder
```

每一个 Pass：

输入：

Business IR

输出：

Business IR

或者：

Target IR

非常类似 LLVM。

---

## Target IR

为什么需要第二层 IR？

因为：

Business IR：

```
Customer

```

无法表达：

Laravel Controller

也无法表达：

Vue Component。

所以：

Target IR：

```
BackendIR

FrontendIR

WorkflowIR

AgentIR

```

例如：

Backend：

```
Controller

Route

Policy

Migration

```

Frontend：

```
ListPage

FormPage

Menu

Dialog

```

Agent：

```
Tool

Memory

Workflow

Prompt

```

---

## Renderer

Renderer：

只负责：

Target IR

↓

Code

例如：

```
Laravel Renderer

Vue Renderer

Flutter Renderer

React Renderer

Spring Renderer
```

Renderer：

绝不能修改业务。

只负责：

输出代码。

---

# Dual IR

整个 Compiler 最大特点：

```
Business
        │
        ▼
Business IR          ← 技术无关（实体 / 字段 / 关系 / pattern）
        │
        ▼
Target IR            ← 可移植语义（schema / resource / endpoint / page）
        │
        ▼
Target-specific Renderer + templates
        │
        ▼
Code
```

不是：

```
Business
        │
        ▼
Template
        │
        ▼
Code
```

也不是「每 Target 一份互不兼容的 codegen 配置直接当 IR」。

双 IR 意味着：

- **Business IR** 永远保持业务语义稳定，不含 ORM / 框架 DSL。
- **Target IR** 是可移植中间层；框架词法（Eloquent、`apiResource`、Validation 字符串、TDesign 控件）**只存在于 Renderer / templates**。
- 扩展新 Target：实现 Renderer + 注册 + templates；仅当语义不足时扩展 TIR 形状。
- Business 稳定；Renderer 可以增加。

> MVP 现状与目标：见 [MVP.md](MVP.md)、[docs/mvp/ir-mvp.md](docs/mvp/ir-mvp.md)。

---

# Compiler Pass

每个 Pass：

```
Input

↓

Transform

↓

Output
```

例如：

Permission Pass：

输入：

```
Customer
```

输出：

```
Customer

Permissions

Create

Edit

Delete

View
```

Menu Pass：

输入：

```
Entity
```

输出：

```
Sidebar

Menu

Icon

Order
```

Workflow Pass：

自动补全：

审批。

---

# Backend

Backend Renderer：

输出：

```
Laravel

Migration

Model

Controller

Policy

Route

Service

Repository
```

---

# Frontend

输出：

```
Vue

List

Form

Search

Dialog

Table
```

---

# Agent

未来：

AI Agent：

也是一种 Renderer。

输出：

```
Prompt

Tool

Workflow

Memory
```

Agent：

并不是外挂。

而是：

Business 的另一种运行方式。

---

# 为什么这样设计？

如果没有 Compiler：

```
业务

↓

程序员

↓

代码
```

如果有 Compiler：

```
业务

↓

Compiler

↓

软件
```

Programmer：

越来越像：

Compiler Engineer。

而不是：

CRUD Engineer。

---

## 下一篇：PHILOSOPHY.md

相比 ARCHITECTURE，我认为 **PHILOSOPHY.md** 更重要，它回答的不是“怎么实现”，而是“为什么必须这样设计”。

这份文档会系统阐述：

* 为什么 Software Compiler 不是 Low-Code。
* 为什么它不是 AI Code Generator。
* 为什么需要双 IR（Business IR + Target IR）。
* 为什么 Pattern 是企业软件开发的核心抽象。
* 为什么 AI 在这个体系中是 Compiler 的增强器，而不是直接替代 Compiler。

这将成为整个项目最核心的思想文档，也是吸引开发者和投资人理解项目价值的关键。
