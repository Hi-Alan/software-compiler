# Software Compiler — Business Operation Compilation 计划 v1.1

## 1. 项目目标

Software Compiler 需要解决一个核心问题：

> 简单业务可以通过 Pattern + Business Model 自动生成，但中等复杂业务无法仅依靠结构化模型直接生成。

例如：

```text
客户下单
    ↓
检查客户信用
    ↓
检查库存
    ↓
计算价格
    ↓
超过额度？
    ├── 否 → 确认订单
    │
    └── 是 → 提交审批
                 ↓
              审批通过？
              ├── 否 → 取消订单
              └── 是 → 确认订单
```

这种业务逻辑不应该直接由 AI 生成大量业务代码。

Software Compiler 应采用：

```text
业务意图
    ↓
Action
    ↓
Business Operation Planning
    ↓
Workflow
    ↓
Verification
    ↓
Business IR
    ↓
Target IR
    ↓
Generator
```

核心原则：

> **AI 负责规划，Compiler 负责验证，Generator 负责实现。**

---

# 2. 核心术语体系

必须首先建立稳定的术语边界。

```text
Domain
    ↓
Entity
    ↓
Action
    ↓
Business Operation
    ↓
Workflow
    ↓
Business IR
    ↓
Target IR
```

同时存在正交的授权体系：

```text
Subject
    ↓
Role / Permission
    ↓
Authorization Policy
    ↓
是否允许执行 Action / Operation
```

---

# 3. Action：业务动作

Action 表示：

> **业务参与者希望发生什么事情。**

例如：

```text
CreateCustomer
ConfirmOrder
CancelOrder
ApproveOrder
ReserveInventory
IssueInvoice
```

Action 是业务语义层概念。

它可以来自：

* 用户操作
* API 请求
* Workflow
* Event
* Agent
* AI Planner

例如：

```yaml
action:
  id: ConfirmSalesOrder
  target: Order
```

Action 不负责描述具体实现。

---

# 4. Business Operation：业务操作

Business Operation 表示：

> **系统可以确定性执行的一项业务操作。**

例如：

```text
customer.create
customer.check_credit

order.create
order.confirm
order.cancel

inventory.check
inventory.reserve
inventory.release

receivable.create

approval.request
approval.approve
approval.reject
```

Business Operation 是 Planner 可以组合的基本业务原语。

---

# 5. Action 与 Business Operation 的关系

二者不能设计成一对一关系。

一个 Action 可以：

```text
Action
  ↓
Operation
```

也可以：

```text
Action
  ↓
Operation A
  ↓
Operation B
  ↓
Operation C
```

例如：

```text
Action:
    ConfirmSalesOrder
```

可能被规划成：

```text
customer.check_credit
        ↓
inventory.check
        ↓
inventory.reserve
        ↓
order.confirm
        ↓
receivable.create
```

因此：

> **Action 表达“业务上要做什么”，Business Operation 表达“系统可以做什么”。**

---

# 6. Permission：权限

Permission 不属于 Business Operation 的定义本身。

Permission 解决：

> **谁有资格执行某个 Action / Operation。**

例如：

```yaml
policy:
  subject: SalesManager
  operation: order.confirm

  condition:
    - order.amount <= 100000
```

因此：

```text
Business Operation
    = 系统能做什么

Permission
    = 谁可以做

Policy
    = 在什么条件下可以做
```

`Capability` 不再作为业务操作的正式名称。

如果系统需要使用 `Capability`，优先将其限定为：

```text
Authorization Capability
```

即授权体系中的能力概念。

---

# 7. Business Operation Specification

每一个 Business Operation 必须具有机器可理解的契约。

至少包括：

```text
Identity
Input
Output
Precondition
Postcondition
Effects
Failure
Transaction Semantics
Idempotency
Compensation
Authorization Reference
```

示例：

```yaml
operation:
  id: inventory.reserve
  version: 1

  input:
    product_id: ProductId
    quantity: Quantity

  output:
    reservation_id: ReservationId

  requires:
    - product.exists
    - quantity > 0
    - inventory.available(product_id) >= quantity

  ensures:
    - reservation.exists(reservation_id)

  effects:
    - write: inventory

  failure:
    - INSUFFICIENT_INVENTORY

  idempotent: true

  compensation:
    operation: inventory.release
```

---

# 8. Business Operation Registry

建立统一的 Business Operation Registry：

```text
Business Operation Registry

├── customer
│   ├── create
│   ├── update
│   └── check_credit
│
├── contact
│   ├── create
│   └── attach
│
├── order
│   ├── create
│   ├── confirm
│   └── cancel
│
├── inventory
│   ├── check
│   ├── reserve
│   └── release
│
├── receivable
│   └── create
│
└── approval
    ├── request
    ├── approve
    └── reject
```

Registry 同时承担：

1. Operation 发现
2. Operation Schema 管理
3. Version 管理
4. Planner 搜索
5. Validator 查询
6. Compiler 引用
7. 文档生成

---

# 9. Business Operation 类型系统

必须支持业务类型，而不仅是基础数据类型。

例如：

```text
Customer
Contact
Order
Product
Money
Quantity
Invoice
Payment
```

进一步支持业务状态类型：

```text
Order<Draft>
Order<Confirmed>
Order<Shipped>
Order<Cancelled>
```

例如：

```text
Order<Draft>
    ↓
order.confirm
    ↓
Order<Confirmed>
```

这样：

```text
ship(Order<Draft>)
```

可以在 Compile Time 直接判定为非法。

目标是：

> **尽可能将业务错误从运行时提前到编译期。**

---

# 10. Workflow IR

Business Operation 解决“单个操作”，Workflow 解决“多个操作如何组合”。

第一版 Workflow IR 只支持受控的业务控制结构：

```text
Sequence
Condition
Branch
Parallel
Loop
Retry
Approval
Wait
Transaction
Compensation
Event
```

示例：

```yaml
workflow:
  id: confirm_sales_order

  steps:

    - operation: customer.check_credit

    - condition:
        when: credit.available >= order.total

        then:
          - operation: order.confirm

        else:
          - operation: approval.request

          - approval:
              operation: approval.wait

          - condition:
              when: approval.status == approved

              then:
                - operation: order.confirm

              else:
                - operation: order.cancel
```

---

# 11. 不允许第一阶段出现“任意 DAG”

第一版明确禁止：

```text
任意 Operation
    +
任意控制流
    +
任意副作用
```

否则系统会迅速演化成通用 Workflow Engine，验证复杂度急剧上升。

第一阶段只允许经过定义的控制结构：

```text
Sequence
Condition
Approval
Transaction
Compensation
```

后续再逐步增加：

```text
Parallel
Retry
Loop
Event
Wait
```

---

# 12. Workflow Verification

这是本计划的核心技术。

不能简单依赖 AI 判断：

> “这个 Workflow 看起来是对的。”

必须建立 Deterministic Verifier。

验证分层：

### Level 1 — Schema Validation

```text
Operation 是否存在
参数是否完整
类型是否正确
Workflow 结构是否合法
```

### Level 2 — Type Validation

```text
Operation A.output
        ↓
Operation B.input
```

检查类型兼容。

### Level 3 — State Validation

检查业务状态迁移：

```text
Draft → Confirmed → Shipped
```

禁止：

```text
Draft → Shipped
```

### Level 4 — Precondition Validation

检查 Operation 的前置条件。

例如：

```text
inventory.reserve
```

要求：

```text
inventory.available >= quantity
```

### Level 5 — Postcondition Validation

检查 Operation 执行后是否满足后续操作要求。

### Level 6 — Effect Validation

分析：

```text
read
write
create
delete
external_call
event
```

发现数据依赖、写冲突以及非法副作用。

### Level 7 — Transaction Validation

判断多个 Operation 是否具有一致的事务边界。

### Level 8 — Compensation Validation

如果操作无法通过事务回滚：

```text
operation A
    ↓
operation B
    ↓
operation C
```

C 失败后，检查是否存在合法的 Compensation。

### Level 9 — Invariant Validation

检查领域不变量：

```text
Order.total >= 0

Receivable.amount == Order.total

ReservedInventory <= Inventory.total
```

---

# 13. AI Planner

Verifier 成熟之后，再加入 AI Planner。

输入：

```text
Business Intent
```

例如：

> “客户下单超过信用额度时需要老板审批。”

Planner 搜索 Registry：

```text
customer.check_credit
order.create
approval.request
approval.wait
order.confirm
order.cancel
```

产生：

```text
Candidate Workflow
```

然后：

```text
AI Planner
    ↓
Candidate Workflow
    ↓
Deterministic Verifier
```

验证通过才能进入后续编译阶段。

---

# 14. AI 的职责边界

必须明确：

```text
AI
    = 搜索、规划、组合、修复
```

而：

```text
Compiler
    = 解析、检查、验证、拒绝非法方案
```

因此：

```text
Plan
 ↓
Verify
 ↓
失败 → Repair
 ↓
Verify
 ↓
通过
```

而不是：

```text
AI
 ↓
直接生成业务代码
 ↓
上线
```

这是整个体系的架构底线。

---

# 15. Planner 的搜索空间

Planner 不能自由创造新的 Business Operation。

它只能：

```text
选择已有 Operation
+
绑定参数
+
组合控制结构
```

如果发现：

```text
业务目标需要一个 Registry 中不存在的操作
```

产生：

```text
Operation Gap
```

例如：

```text
Operation Gap:
    customer.calculate_credit_score
```

然后由开发者新增 Business Operation。

这保证系统的业务语义持续沉淀，而不是全部隐藏在 AI Prompt 中。

---

# 16. Workflow → Business IR

Verified Workflow 不直接生成代码。

首先编译为 Business IR：

```text
Action
    ↓
Verified Workflow
    ↓
Business IR
```

例如：

```text
ConfirmSalesOrder
```

最终形成：

```yaml
business_process:
  id: confirm_sales_order

  steps:
    - check_customer_credit
    - check_inventory
    - reserve_inventory
    - confirm_order
    - create_receivable
```

之后保持原有双 IR 架构：

```text
Business IR
    ↓
Target IR
    ↓
Generator
```

---

# 17. 完整架构

最终形成：

```text
                 Business Model
                       │
                       ▼
                Business Intent
                       │
                       ▼
                     Action
                       │
                       ▼
              ┌─────────────────┐
              │   AI Planner    │
              └────────┬────────┘
                       │
                       ▼
             Candidate Workflow
                       │
                       ▼
              ┌─────────────────┐
              │ Deterministic   │
              │ Verifier        │
              └────────┬────────┘
                       │
                  verified
                       │
                       ▼
               Workflow IR
                       │
                       ▼
                 Business IR
                       │
                       ▼
                  Target IR
                       │
             ┌─────────┼─────────┐
             ▼         ▼         ▼
          Backend      UI       Agent
             │         │         │
             └─────────┼─────────┘
                       ▼
                   Generator
```

授权体系保持正交：

```text
Subject
   ↓
Role / Permission
   ↓
Authorization Policy
   ↓
Action / Business Operation
```

---

# 18. 与 Pattern 的关系

最终 Software Compiler 中几个核心概念的职责应该明确：

```text
Business Model
    → 业务是什么

Pattern
    → 软件结构怎么组织

Action
    → 业务上希望发生什么

Business Operation
    → 系统具体能够执行什么

Workflow
    → 多个业务操作如何组合

Rule
    → 某种情况下应该怎样

Invariant
    → 哪些业务事实必须始终成立

Permission / Policy
    → 谁在什么条件下可以执行

Template
    → 最终技术实现如何生成
```

这是后续整个 Compiler 设计的重要概念边界。

---

# 19. 实施路线

## Phase 1 — Business Operation Specification

完成：

```text
Business Operation Schema
Input / Output
Precondition
Postcondition
Effects
Failure
Transaction
Idempotency
Compensation
```

目标：

> 建立第一个真正可以被 Compiler 理解的业务操作原语。

---

## Phase 2 — Business Operation Registry

完成：

```text
Registry
Loader
Version
Dependency
Schema Validation
```

目标：

> 建立可发现、可复用的业务操作库。

---

## Phase 3 — Workflow IR

首先实现：

```text
Sequence
Condition
Branch
Approval
Transaction
Compensation
```

目标：

> 能够人工编排中等复杂业务。

---

## Phase 4 — Deterministic Verifier

依次实现：

```text
Schema Checker
Type Checker
State Checker
Precondition Checker
Postcondition Checker
Effect Checker
Transaction Checker
Compensation Checker
Invariant Checker
```

目标：

> 让人工编排的 Workflow 能够被可靠验证。

---

## Phase 5 — Workflow → Business IR

实现：

```text
Verified Workflow
        ↓
Business IR
```

目标：

> 将业务编排正式接入现有双 IR 编译体系。

---

## Phase 6 — 真实业务案例

使用 CRM 逐步验证：

```text
Customer Create

Customer + Contact

Customer Credit Check

Sales Order

Sales Order + Credit Approval

Sales Order + Inventory Reservation

Sales Order + Receivable
```

目标：

> 证明 Business Operation + Workflow 可以覆盖真实中等复杂业务。

---

## Phase 7 — AI Planner

最后加入：

```text
Business Intent
    ↓
Action
    ↓
Operation Search
    ↓
Workflow Planning
    ↓
Verification
```

目标：

> 让 AI 从“代码生成器”变成“业务流程规划器”。

---

# 20. MVP 明确不做

第一阶段不做：

```text
通用 Workflow Engine

任意 DAG

任意代码合成

无限循环规划

自动修改 Business Operation

复杂形式化证明

复杂分布式事务

复杂 BPMN 兼容

复杂 Agent Workflow
```

先证明最核心的链路：

```text
Business Intent
    ↓
Action
    ↓
Business Operation
    ↓
Workflow
    ↓
Verify
    ↓
Business IR
    ↓
Target IR
    ↓
Generated Application
```

---

# 21. 第一阶段开发任务

建议按以下顺序进入工程：

```text
01. Business Operation Specification v0.1

02. Business Operation YAML Schema

03. Business Operation Registry

04. Operation Loader

05. Operation Contract Validator

06. Business Type System

07. Workflow IR v0.1

08. Workflow Parser / AST

09. Workflow Type Checker

10. Workflow State Checker

11. Workflow Precondition Checker

12. Workflow Postcondition Checker

13. Workflow Effect Checker

14. Workflow Transaction Checker

15. Workflow Compensation Checker

16. Workflow → Business IR Compiler

17. CRM Complex Business Cases

18. AI Planner
```

其中 **01～16 应尽量在没有 AI Planner 的情况下完成**。

---

# 22. 最终目标

Software Compiler 最终希望把：

> “请帮我实现一个超过信用额度需要审批的订单流程。”

转换为：

```text
Business Intent
      ↓
Action: ConfirmSalesOrder
      ↓
Planner
      ↓
Business Operations
      ↓
Workflow
      ↓
Deterministic Verification
      ↓
Business IR
      ↓
Target IR
      ↓
Laravel + Vue + MySQL
```

同时保留完整追溯链：

```text
Generated Code
      ↓
Target IR
      ↓
Business IR
      ↓
Verified Workflow
      ↓
Business Operation
      ↓
Action
      ↓
Business Intent
```

最终实现：

> **业务意图可表达、业务操作可复用、业务流程可组合、组合结果可验证、最终实现可编译。**

这使 Software Compiler 不再只是一个“根据模型生成 CRUD 代码”的工具，而开始具备真正的 **Business Logic Compilation（业务逻辑编译）** 能力。
