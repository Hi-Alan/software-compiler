# Software Compiler Architecture

## Overview

Software Compiler 并不是代码生成器（Code Generator），而是一套真正意义上的 Compiler。

整体流程：

```mermaid
flowchart TD
    BK[Business Knowledge] --> DM[Domain Model]
    DM --> DSL[Business DSL]
    DSL --> AST[Business AST]
    AST --> BIR[Business IR]
    BIR --> Passes[Compiler Passes]
    Passes --> TIR[Target IR]
    TIR --> Renderer[Template Renderer]
    Renderer --> SW[Deployable Software]
```

整个编译过程始终围绕**业务语义**展开，而不是围绕代码展开。

---

## Compiler Pipeline

### 第一层：Domain Model

描述企业世界的核心概念：

| 实体 | |
|------|---|
| Customer | Contact |
| Order | Invoice |
| Product | |

这一层完全不知道 Laravel、Vue 或数据库——只有企业世界本身。

### 第二层：Business DSL

DSL 是业务语言，例如：

```yaml
entity: Customer

fields:
  - name
  - phone
  - address

patterns:
  - crud
```

### 第三层：Parser

DSL 经 Parser 转换为 AST，节点类型包括 `EntityNode`、`FieldNode`、`PatternNode` 等。这一层与编程语言 Compiler 的处理方式一致。

### 第四层：Business IR

这是整个系统最重要的一层，描述企业软件本身，完全独立于任何编程语言：

| 概念 | |
|------|---|
| Entity | Field |
| Relation | Permission |
| Menu | Workflow |
| Dashboard | Approval |

---

## Compiler Pass

所有转换均采用 Pass 机制：

```mermaid
flowchart TD
    N[Normalize Pass] --> V[Validation Pass]
    V --> R[Relation Pass]
    R --> P[Permission Pass]
    P --> W[Workflow Pass]
    W --> M[Menu Pass]
    M --> A[API Pass]
    A --> TB[Target Builder]
```

每个 Pass 的输入是 Business IR，输出是 Business IR 或 Target IR。设计与 LLVM 类似。

**示例：**

| Pass | 输入 | 输出 |
|------|------|------|
| Permission Pass | `Customer` | `Customer` + Create / Edit / Delete / View 权限 |
| Menu Pass | `Entity` | Sidebar、Menu、Icon、Order |
| Workflow Pass | — | 自动补全审批流程 |

---

## Target IR

### 为什么需要第二层 IR？

Business IR 中的 `Customer` 无法直接表达 Laravel Controller 或 Vue Component，因此需要 Target IR 作为技术层的中间表示：

| 子 IR | 包含内容 |
|-------|---------|
| BackendIR | Controller、Route、Policy、Migration |
| FrontendIR | ListPage、FormPage、Menu、Dialog |
| WorkflowIR | — |
| AgentIR | Tool、Memory、Workflow、Prompt |

---

## Renderer

Renderer 只负责将 Target IR 输出为代码，**绝不能修改业务**。

支持的 Renderer 包括：Laravel、Vue、Flutter、React、Spring 等。

---

## Dual IR

整个 Compiler 的最大特点是双 IR 架构：

```mermaid
flowchart TD
    B[Business] --> BIR[Business IR<br/>技术无关：实体 / 字段 / 关系 / pattern]
    BIR --> TIR[Target IR<br/>可移植语义：schema / resource / endpoint / page]
    TIR --> R[Target-specific Renderer + templates]
    R --> C[Code]
```

**对比两种错误做法：**

| 做法 | 问题 |
|------|------|
| Business → Template → Code | 模板最终会变成另一种程序 |
| 每 Target 一份互不兼容的 codegen 配置直接当 IR | 业务语义与技术细节耦合 |

**双 IR 的含义：**

- **Business IR** 永远保持业务语义稳定，不含 ORM / 框架 DSL
- **Target IR** 是可移植中间层；框架词法（Eloquent、`apiResource`、Validation 字符串、TDesign 控件）**只存在于 Renderer / templates**
- 扩展新 Target：实现 Renderer + 注册 + templates；仅当语义不足时扩展 TIR 形状
- Business 稳定；Renderer 可以增加

> MVP 现状与目标：见 [MVP.md](MVP.md)、[docs/mvp/ir-mvp.md](docs/mvp/ir-mvp.md)。

---

## Backend

Backend Renderer 输出 Laravel 项目结构：Migration、Model、Controller、Policy、Route、Service、Repository。

---

## Frontend

Frontend Renderer 输出 Vue 项目结构：List、Form、Search、Dialog、Table。

---

## Agent

未来，AI Agent 也是一种 Renderer，输出 Prompt、Tool、Workflow、Memory。

Agent 并不是外挂，而是 Business 的另一种运行方式。

---

## 为什么这样设计？

| | 没有 Compiler | 有 Compiler |
|---|--------------|------------|
| 链路 | 业务 → 程序员 → 代码 | 业务 → Compiler → 软件 |
| 程序员角色 | CRUD Engineer | Compiler Engineer |
