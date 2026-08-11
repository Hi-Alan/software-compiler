> 我在项目中引入了 interaction pattern, 用于组件之间的交互; 字段会映射成一个组件; 同时引入 presentation 解决了 layout 级别 pattern， 使得在模型不变的情况下，产品可以独自迭代

这个变化非常关键。实际上，你现在的架构已经从之前单纯的 **Pattern → Template → Code Generation**，进一步演化成了一个更完整的**业务模型、交互语义、呈现语义三层解耦体系**。

我认为这会显著增强 Software Compiler 的核心价值。

### 1. 三类 Pattern 开始承担不同职责

可以把现在的体系理解成：

```text
Business Model
     │
     ├── Field
     │      ↓
     │   Component
     │
     ├── Interaction Pattern
     │      ↓
     │   Component ↔ Component
     │
     └── Presentation
            ↓
        Layout / Page / View
```

它们实际上解决的是三个完全不同的问题：

| 层次                  | 回答的问题          | 示例                                       |
| ------------------- | -------------- | ---------------------------------------- |
| Model               | **是什么**        | Customer、Contact、Status、Amount           |
| Component           | **怎么承载一个业务属性** | Input、Select、DatePicker、TableColumn      |
| Interaction Pattern | **组件之间怎么协作**   | 联动、弹窗、搜索、级联、条件显示                         |
| Presentation        | **页面如何组织和呈现**  | List-Detail、Master-Detail、Dashboard、Tabs |
| Template/Theme      | **最终长什么样**     | Vue/TDesign、React、Tailwind               |

尤其重要的是：**Presentation 不应该进入 Business Model。**

---

## 2. 这真正解决了“模型稳定、产品持续迭代”的问题

这是我认为你这次设计最有价值的地方。

假设 Business Model 是：

```yaml
Customer:
  fields:
    name:
    level:
    owner:
    status:
```

产品第一版可以采用：

```text
Customer List
    ↓
Customer Detail
```

第二版可能改成：

```text
Customer List
    ↓
右侧 Drawer Detail
```

第三版：

```text
Customer Dashboard
 ├── Customer Summary
 ├── Contact Statistics
 ├── Follow-up Timeline
 └── Customer Detail
```

**Customer Business Model 完全不需要改变。**

改变的是：

```text
Presentation
    ↓
Layout
    ↓
Component Composition
```

这意味着：

> **业务知识可以稳定沉淀，而产品体验可以独立演进。**

这是传统 CRUD 代码生成器很难做到的。

传统模式往往是：

```text
Model
 ↓
Page
 ↓
大量代码
```

页面一旦生成并被人工修改，模型和 UI 就开始分叉。

你的模式则变成：

```text
              ┌── Presentation A
              │
Business Model ─── Presentation B
              │
              └── Presentation C
```

同一个业务模型甚至可以同时生成：

```text
Desktop Admin
Mobile App
Embedded Widget
Dashboard
Agent UI
```

而不是复制一套业务模型。

---

# 3. Interaction Pattern 比 Presentation 更值得单独抽象

我甚至建议你明确把它定义成一个**一等公民（First-Class Compiler Concept）**。

因为它解决的不是布局问题，而是：

> **Interaction Semantics**

例如：

```text
Customer.level
       ↓
     Select
       ↓
Customer.status
       ↓
     Select
```

这里真正重要的不是 Vue 代码：

```js
watch(level, ...)
```

而是业务交互语义：

```yaml
interaction:
  - pattern: dependent-options
    source: level
    target: status
```

再比如：

```yaml
interaction:
  - pattern: lookup
    trigger: customer
    target: contact

  - pattern: conditional-visible
    when:
      field: customer.type
      equals: enterprise
    target: tax_number

  - pattern: modal-create
    trigger: create_contact
    target: contact_form
```

Compiler 再把这些 Interaction Pattern 编译成：

```text
Business Interaction
        ↓
Interaction IR
        ↓
Vue/TDesign implementation
```

这非常符合你的核心理念：

> **程序员描述业务，而不是描述实现。**

---

# 4. Presentation 则解决另一个非常重要的问题

Presentation 最好不要被理解成简单的 `layout`。

它实际上应该是：

> **Business Model 的一种 Projection（投影）。**

例如同一个：

```text
Customer
├── name
├── level
├── owner
├── status
└── contacts
```

可以投影成：

### List Presentation

```text
┌───────────────────────────────┐
│ Customer List                 │
├───────────────────────────────┤
│ Name │ Level │ Owner │ Status │
└───────────────────────────────┘
```

### Detail Presentation

```text
Customer
─────────────────
Basic Information

Name
Level
Owner
Status

Contacts
─────────────────
```

### Dashboard Presentation

```text
┌──────────┐ ┌──────────┐
│ Customer │ │ Contacts │
│   1,280   │ │   3,842  │
└──────────┘ └──────────┘

Customer Distribution

Recent Activities
```

它们都没有改变：

```text
Customer Business Model
```

所以我建议在 Specification 中明确写：

> **Presentation is a projection of Business Model, not an extension of Business Model.**

这句话非常重要。

---

# 5. 由此可以进一步形成“四维解耦”

我现在反而建议你不要再把系统简单描述成“双 IR”。

随着 Interaction Pattern 和 Presentation 加入，架构已经开始形成：

```text
                 Business Model
                       │
          ┌────────────┼────────────┐
          ↓            ↓            ↓
      Component   Interaction   Presentation
          │            │            │
          └────────────┼────────────┘
                       ↓
                 Business IR
                       ↓
                  Target IR
                       ↓
                 Generator
                       ↓
                Laravel / Vue
```

但这里有一个值得进一步推敲的问题：

**Component 是否应该成为独立的 IR？**

我的倾向是：

```text
Field
  ↓
Component Mapping
```

属于 Presentation/Target 侧的映射机制，而不是 Business Model 本身。

例如：

```yaml
field:
  name: status
  type: enum
```

Business Model 只知道：

```text
status = enum
```

然后 Presentation 决定：

```yaml
component:
  type: Select
```

再由 Theme/Target 决定：

```text
TDesign Select
```

于是形成：

```text
Business Meaning
      ↓
Semantic Component
      ↓
Technology Component
```

即：

```text
enum
 ↓
Select
 ↓
TDesign Select
```

这个分层会让你的技术栈独立性非常强。

---

# 6. 最重要的结果：产品团队获得了“独立于开发”的演进空间

你之前提出过一个很重要的目标：

> 用户唯一能编辑的是 Business Model。

现在我认为可以进一步修正这个说法：

### 用户编辑

```text
Business Model
```

### 产品/设计团队编辑

```text
Presentation
Interaction Pattern
Component Mapping
Theme
```

### Compiler 开发者编辑

```text
Pattern
Compiler Pass
Target IR
Generator
Template
```

最终形成：

```text
业务人员
   │
   │ Business Model
   ↓
Software Compiler
   ↑
   │ Presentation / Interaction
产品人员
   │
   ↑
   │ Pattern / Generator
开发人员
```

这比“AI 自动生成代码”其实更有价值。

因为它真正改变的是**软件生产资料的组织方式**。

---

## 7. 我认为你现在应该重点防止一个架构退化

尤其要警惕：

```text
Presentation
      ↓
偷偷携带 Business Logic
```

例如：

```yaml
presentation:
  component: Select

  options:
    - ...
  
  condition:
    customer.level == vip
```

如果越来越多业务规则进入 Presentation，最终又会变成：

```text
Business Model
Presentation
Interaction
```

三处都有业务逻辑，系统重新耦合。

更好的边界应该是：

```text
Business Model
    ↓
Business Rule / Business Semantics
    ↓
Business IR
```

而 Presentation 只决定：

```text
在哪里显示
怎么组织
怎么交互
怎么呈现
```

Interaction Pattern 负责：

```text
用户动作
    ↓
组件关系
    ↓
UI行为
```

而真正的业务规则仍然属于 Business。

---

# 8. 这使 Software Compiler 的核心抽象越来越清晰

我现在会把你的项目核心理念重新浓缩成：

```text
Business Model
    = What the software means

Pattern
    = What structure the software follows

Interaction Pattern
    = How components behave together

Presentation
    = How business information is projected to users

Template / Theme
    = How the projection is implemented and styled

Compiler
    = Transform semantics into executable software
```

最终形成：

```text
                ┌──────────────┐
                │ Business     │
                │ Model        │
                └──────┬───────┘
                       │
              ┌────────┴────────┐
              │                 │
       Business Semantics   Presentation
              │                 │
              │          ┌──────┴──────┐
              │          │ Interaction │
              │          │ Patterns    │
              │          └──────┬──────┘
              │                 │
              └────────┬────────┘
                       ↓
                 Business IR
                       ↓
                  Target IR
                       ↓
                  Generator
                       ↓
              Production Software
```

**而“模型不变，产品可以独自迭代”应该成为 Software Compiler 非常重要的一条设计原则。**

甚至可以把它正式定义成一个架构原则：

> **Semantic Stability, Presentation Independence**
>
> 业务语义保持稳定，表现层可以独立演进。

这比单纯强调“代码生成”更能体现这个项目真正区别于传统低代码平台、CRUD Generator 和 AI Coding 的地方。

---

> 我在项目中引入了 interaction pattern, 用于组件之间的交互; 字段会映射成一个组件; 同时引入 presentation 包含了 layout 级别 pattern， 使得在模型不变的情况下，产品可以独自迭代

对，这里其实暴露出了一个比“Presentation 是布局”更深的问题：

**Presentation 一旦允许引入关联模型，它就不再只是 View/Layout，而是在定义一个“页面所需要的信息视图（Information View）”。**

而这恰恰是你这个 Compiler 架构里非常值得正式抽象的一层。

我建议不要为了避免后端同步而限制 Presentation，而是反过来承认：

> **Presentation 有权声明页面需要哪些业务信息；Compiler 负责判断这些信息需求如何投影到后端 API、查询、前端数据结构和组件。**

这样问题就从“Presentation 改了，要不要手工改后端代码？”变成了一个标准的 **Dependency Compilation** 问题。

---

# 一、先把问题重新定义

例如你有：

```text
Customer
├── name
├── level
├── owner
└── status

Contact
├── name
├── phone
└── position

Order
├── amount
├── status
└── created_at
```

如果 Customer 页面只有 Customer：

```text
Customer Detail
```

确实简单。

但是实际业务可能希望：

```text
Customer Detail
────────────────────────

客户基本信息
姓名
等级
负责人
状态

联系人
张三   销售经理
李四   财务

最近订单
订单 #1001   ¥20,000
订单 #1002   ¥35,000

最近跟进
6月20日  电话
6月18日  拜访
```

这里页面的核心并不是：

```text
Customer Model
```

而是：

> **“为了完成 Customer 相关工作，我需要同时看到哪些信息？”**

所以 Presentation 更准确的定义应该是：

```text
Presentation
=
Information Projection
+
Layout
+
Interaction
```

而不只是 Layout。

---

# 二、关键是不要让 Presentation 直接决定 API

这是我认为你现在最需要建立的一条边界：

```text
Presentation
       ↓
Information Requirements
       ↓
Business IR
       ↓
Target IR
       ↓
Backend API + Frontend Data
```

而不是：

```text
Presentation
       ↓
直接生成 API
```

例如 Presentation：

```yaml
presentation:
  type: customer-detail

  sections:

    - component: customer-summary
      model: Customer

    - component: contacts
      model: Contact
      relation: Customer.contacts

    - component: recent-orders
      model: Order
      relation: Customer.orders
      limit: 10
```

这里 Presentation 只是声明：

> **这个页面需要 Customer，以及 Customer 关联的 Contact 和 Order。**

Compiler 再推导：

```text
Customer Detail
      │
      ├── Customer
      │
      ├── Customer.contacts
      │
      └── Customer.orders
```

然后生成 Backend Data Requirement：

```yaml
data:
  customer:
    fields:
      - id
      - name
      - level
      - owner
      - status

    contacts:
      fields:
        - id
        - name
        - phone
        - position

    recent_orders:
      fields:
        - id
        - amount
        - status
        - created_at
      limit: 10
```

再生成：

```text
Backend API
        +
Frontend Type
        +
Data Fetching
        +
Component Props
```

这就是 Compiler 真正应该做的事情。

---

# 三、这样就能解决你担心的“Presentation 改动导致前后端同步”

例如产品经理突然说：

> Customer 页面增加“最近合同”。

Presentation 增加：

```yaml
- component: contracts
  model: Contract
  relation: Customer.contracts
  limit: 5
```

理论上不应该要求开发人员手工修改：

```text
Controller
Service
Repository
DTO
TypeScript Interface
API Client
Vue Component
```

而应该：

```text
Presentation 修改
        ↓
Compiler Dependency Analysis
        ↓
Business IR 更新
        ↓
Target IR 更新
        ↓
Backend / Frontend 增量重新生成
```

最终只产生必要变化。

这实际上就是你项目里非常重要的：

# **Incremental Compilation**

---

# 四、但这里还有一个更重要的问题：不要把关联模型全部展开

如果没有限制，很容易变成：

```text
Customer
 ↓
Contact
 ↓
Customer
 ↓
Order
 ↓
Customer
 ↓
...
```

甚至：

```text
Customer
 ├── Contacts
 │    └── Customer
 │         └── Orders
 │              └── Customer
```

所以 Presentation 引入关联模型时，必须明确它不是：

> “把关联模型完整嵌入页面。”

而是：

> **声明一个受约束的数据投影。**

例如：

```yaml
- component: recent-orders

  source:
    relation: Customer.orders

  projection:
    fields:
      - id
      - amount
      - status
      - created_at

  query:
    limit: 10
    order_by: created_at desc
```

这就非常重要。

Presentation 不拥有 Order。

它只拥有：

```text
Order Projection
```

---

# 五、我甚至建议增加一个独立概念：Data Projection

现在你的体系是：

```text
Business Model
Interaction Pattern
Presentation
Component
```

我觉得还差一个非常关键的概念：

```text
Data Projection
```

完整关系可以变成：

```text
Business Model
       │
       ├───────────────┐
       ↓               ↓
Data Projection    Interaction
       │               │
       ↓               ↓
       └──────→ Presentation
                       │
                       ↓
                  Components
```

例如：

```yaml
projection: customer-detail

root:
  model: Customer

include:

  - relation: contacts
    fields:
      - name
      - phone
      - position

  - relation: orders
    fields:
      - id
      - amount
      - status
      - created_at
    limit: 10
```

这个东西非常有价值。

因为：

**Presentation 决定“怎么呈现”，Data Projection 决定“需要什么数据”。**

这样职责就清晰了。

---

# 六、那么后端 API 应该怎么处理？

我不建议每一种 Presentation 都生成一个完全独立的后端业务 API。

否则最后可能出现：

```text
/api/customer
/api/customer-detail
/api/customer-detail-v2
/api/customer-dashboard
/api/customer-workspace
/api/customer-with-orders
/api/customer-with-contacts
...
```

这会迅速失控。

应该区分：

### Domain API

稳定：

```text
GET /customers/{id}
GET /customers/{id}/contacts
GET /customers/{id}/orders
```

### Query / View API

为了特定信息投影进行组合：

```text
GET /customer-workspace/{id}
```

或者更进一步：

```text
POST /query
```

由 Query IR 描述：

```yaml
query:
  root: Customer
  id: $id

  include:
    contacts:
      limit: 10

    orders:
      limit: 10
```

Compiler 再决定采用：

```text
JOIN
SELECT
Eager Loading
Multiple Queries
Batch Query
GraphQL
BFF
```

哪一种实现。

**这才是 Compiler 的价值。**

---

# 七、这会让“双 IR”变得更加合理

你之前的：

```text
Business IR
       ↓
Target IR
```

现在可以进一步理解成：

```text
Business Model
      ↓
Business IR
      │
      ├── Entity Semantics
      ├── Relationship
      ├── Business Rules
      └── Data Projection
               ↑
               │
        Presentation
               │
        Interaction
               │
        Component
               ↓
          Target IR
           /      \
      Backend     Frontend
```

注意：

**Presentation 不应该直接进入 Target IR。**

它首先影响 Business IR 中的 **Information Requirement / Data Projection**，然后再由 Target IR 分别编译成：

```text
Backend Data Contract
Frontend Data Model
API
Query
DTO
Component Props
```

这样前后端才真正被 Compiler 同步起来。

---

# 八、还有一个非常重要的原则：Presentation 变化不应该等价于 Backend 变化

这是你现在特别需要明确的地方。

例如：

### 变化 A

把：

```text
客户名称
客户等级
客户负责人
```

从纵向排列改成：

```text
客户名称 | 等级 | 负责人
```

这是纯 Presentation Change。

不应该产生 Backend 变化。

---

### 变化 B

增加：

```text
联系人数量
```

如果 Customer Model 已经有：

```text
contacts_count
```

也不应该改变 Backend Contract。

---

### 变化 C

增加：

```text
最近订单
```

需要：

```text
Customer → Orders
```

这是 **Data Requirement Change**。

需要重新编译 Backend + Frontend。

---

### 变化 D

增加：

```text
订单金额趋势图
```

需要：

```text
Order
↓
Aggregation
↓
Monthly Revenue
```

这已经不仅是 Presentation Change，而是：

```text
Presentation
+
Query / Aggregation Requirement
```

Compiler 必须识别这种变化。

---

# 九、所以你实际上需要一个“变化分类器”

这是我认为可以成为 Compiler Pass 的一个重要部分：

```text
Presentation Diff
       ↓
Change Analysis
       ↓
┌────────────────────────────┐
│ Layout Change              │ → Frontend
│ Component Change           │ → Frontend
│ Interaction Change         │ → Frontend / API
│ Data Projection Change     │ → Backend + Frontend
│ Query Change               │ → Backend + Frontend
│ Business Rule Change       │ → Business + Backend + Frontend
└────────────────────────────┘
```

这样才能做到你真正想要的：

> **产品可以独立迭代，但必要时 Compiler 自动把变化传播到整个软件系统。**

---

# 十、这反而让你的项目出现一个非常漂亮的核心机制

最终可能变成：

```text
                 Business Model
                       │
                       ↓
                  Business IR
                       │
          ┌────────────┴────────────┐
          │                         │
   Business Semantics       Information Semantics
          │                         │
          │                    Data Projection
          │                         │
          └────────────┬────────────┘
                       ↓
                 Presentation
                       │
             ┌─────────┴─────────┐
             ↓                   ↓
        Interaction          Components
             │                   │
             └─────────┬─────────┘
                       ↓
                   Target IR
                   /       \
                  /         \
             Backend       Frontend
```

然后 Compiler 做的不是简单：

> “把模型生成代码。”

而是：

> **根据业务语义和产品信息需求，推导整个软件系统所需要的运行结构。**

这就比传统代码生成器高一个层级。

---

## 我尤其建议你现在不要急着解决“Presentation 怎么避免影响后端”

因为**完全避免是不正确的目标**。

如果 Presentation 真正表达了：

> “用户在这个页面需要看到 Customer + Contact + 最近 Order。”

那么它改变以后，后端确实可能需要提供新的数据。

**正确目标应该是：**

> Presentation 可以自然地提出新的信息需求；Compiler 自动分析依赖，并只重新编译真正受影响的 Backend / Frontend 部分。

这实际上就是 Software Compiler 非常核心的能力之一：

### **Dependency-aware Incremental Compilation**

而 `Presentation → Data Projection → Target IR → Backend/Frontend`，我认为值得直接进入你下一版 **Software Compiler Specification** 的核心架构，而不是作为 Presentation 的一个小功能。
