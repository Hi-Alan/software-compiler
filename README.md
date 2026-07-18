# Software Compiler

> Compile Business into Software.

Software Compiler 是一个面向 AI 时代的软件编译器。

它不是 Low-Code，也不是代码生成器，而是将**业务模型**编译成为企业软件。

最终目标：

```

Business Model
↓
Business DSL
↓
Business IR
↓
Compiler
↓
Backend / Frontend / Workflow / AI Agent
↓

Deployable Enterprise Software

```

---

# Why

今天的大模型已经可以写代码。

真正困难的不再是：

> 如何写 CRUD。

而是：

> 如何把企业业务准确描述出来。

现实中的企业项目包含：

- 组织结构
- 权限体系
- 数据关系
- 工作流
- 审批
- 消息通知
- AI Agent
- UI
- API
- 数据一致性
- 多租户

这些都不是一句 Prompt 能够稳定生成的。

Software Compiler 希望解决：

> 软件开发不是生成代码，而是编译业务。

---

# Core Idea

Software Compiler 把企业软件拆成多个层次。

```

Business
↓

Domain Model

↓

Business Pattern

↓

Business IR  (+ Presentation Spec — 信息架构 / 呈现语义)
↓

Compiler Pass

↓

Target IR

↓

Renderer

↓

Laravel
Vue
Flutter
Agent
...

```

业务语义描述一次；产品呈现可由独立的 [Presentation Spec](theory/PRESENTATION.md) 组织（与 BIR 并列，不污染业务模型）。代码由 Compiler 生成。

MVP 仍用 BIR 上的 `list_columns` / `form_fields`；PS 样例见 [`examples/crm/presentation.yaml`](examples/crm/presentation.yaml)（compile 接线见 spec appendix-b X6）。

---

# MVP

当前 MVP 仅验证 Compiler 思路。

目录结构：

```

compiler/
domain/
patterns/
templates/
generator/
examples/

```

目前支持：

- Domain Definition
- CRUD Pattern
- List Page
- Form Page
- Laravel Backend
- Vue Frontend

示例：

```

examples/crm/

```

编译后：

```

output/

backend/

frontend/

```

---

# Project Structure

```

SoftwareCompiler/

README.md

ProjectBook.md

compiler/

domain/

patterns/

templates/

generator/

examples/

tests/

docs/

```

---

# Design Philosophy

Software Compiler 坚持几个原则。

## Business First

业务优先，而不是代码优先。

---

## Convention over Configuration

90% 企业软件应该遵循统一规范。

Compiler 自动补全。

---

## Reusable Business Patterns

大量企业系统都只是：

- CRUD
- Master Detail
- Approval
- Workflow
- Tree
- Dashboard

这些应该成为标准 Pattern。

---

## Dual IR

Compiler 使用双 IR。

```

Business IR  (+ Presentation Spec → Frontend overlay)
↓

Target IR

↓

Code

```

Business IR 保持业务语义；Presentation Spec 组织可移植呈现（见 [theory/PRESENTATION.md](theory/PRESENTATION.md)）。

Target IR 面向具体技术栈。

因此：

可以支持多个 Backend / Frontend。

---

# Example

CRM：

```

Customer

Contact

Opportunity

Order

Invoice

```

Business DSL：

```yaml
entity: Customer

fields:
  name: string
  phone: string
  level: enum

patterns:
  - crud