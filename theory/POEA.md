# Pattern-Oriented Enterprise Architecture (POEA)
## 模式导向企业架构

> GoF 让设计模式成为程序员的共同语言，但它们只存在于书里和头脑里。
> POEA 的主张是：业务模式必须成为编译器能执行的语言构造。

POEA 是学派的资产层理论。[BOSE](BOSE.md) 说业务是源代码，[BCT](BCT.md) 说业务经 IR 编译成软件，POEA 回答：**业务表达如何做到既简洁又完整——靠模式，而不是靠把每个细节写一遍。**

---

## 1. 核心观察：企业软件的重复发生在业务层

过去几十年，复用的努力集中在代码层：BaseController、Utils、组件库、微服务。但代码层复用的收益早已边际递减，因为**真正的重复不在代码里，而在业务里**：

- 每个系统都有 CRUD——客户、订单、商品，形不同而构造同。
- 每个系统都有审批——请假、报销、合同，级数不同而语义同。
- 每个系统都有主从——订单与明细、合同与条款。
- 每个系统都有树——组织架构、类目、地区。
- 每个系统都有权限——「只能看自己的」「主管能看下属的」。

一个做了二十年企业软件的架构师，头脑里就装着这套模式库——POEA 要做的是把它从头脑里取出来，变成形式化、可执行、可积累的资产。这是学派相对「AI 写代码」工具最深的壁垒：模型能力人人可得，**经过验证的业务模式资产库不是**。

---

## 2. Pattern 的形式化定义

一个 Pattern 是六元组：

```
Pattern = (Name, Intent, Params, Requires, Expansion, Invariants)
```

| 成分 | 含义 | 以 approval（审批）为例 |
|------|------|------------------------|
| Name | 全局唯一标识 | `approval` |
| Intent | 面向人的意图描述，供选型与 AI 推荐 | 「实体的变更需经过一或多级人工确认」 |
| Params | 参数签名（类型化、有缺省值） | 级数、各级审批角色、金额阈值路由 |
| Requires | 前置条件：对宿主实体/其他 Pattern 的要求 | 宿主须有 lifecycle（状态字段）；与 `crud` 组合时接管 update 权限 |
| Expansion | 确定性的 IR → IR 展开（一个 Expand Pass，见 [BCT §2.2](BCT.md)） | 注入状态机、审批记录实体、提交/通过/驳回动作、待办查询 |
| Invariants | 展开后必须成立、可机械验证的性质 | 任何状态变迁都有审批记录；非审批人无法触发变迁 |

与 Fowler《Analysis Patterns》的区别正在 Expansion 与 Invariants 两项：文档式模式止于 Intent，POEA 的模式是**可执行的编译单元**，且自带正确性契约。

**Pattern 与代码复用的本质区别**：BaseController 复用的是实现，升级会破坏所有子类；Pattern 复用的是语义，Expansion 的实现可以整体替换、优化、升级，已写好的 Business Model 一字不改，重新编译即获得改进。这就是「Pattern 是一等公民」的实际含义——它在源语言层，不在实现层。

---

## 3. 模式分类学（Taxonomy）

按业务语义分为六族。此分类学是开放的，但每个新模式入库须证明不可由既有模式组合表达（正交性要求）：

### 3.1 结构族（Structural）
实体间的静态关系形态。
- **crud** — 实体的基本生命周期与访问（MVP 已实现）
- **master-detail** — 主从聚合：订单/明细，从属实体无独立生命周期
- **tree** — 自引用层级：组织、类目；含子树查询、移动、层级约束
- **lookup** — 字典/枚举表：低频变更的引用数据
- **polymorphic** — 多态关联：评论/附件可挂在多种实体上

### 3.2 流程族（Behavioral）
实体随时间的演化规则。
- **lifecycle** — 状态机：状态集合、变迁、守卫条件
- **approval** — 审批：多级、会签/或签、金额路由、代理（**安全入库区**；参数蓝本见 WD-20~25）
- **bpf / 封闭步骤模板**（观察候选，未入库）— 封闭步骤词汇 + 线性/有界分支 + 条件路由；approval 与自由编排之间的**安全中间层**（WD-20 BPF）。Level 3 设计输入，见 [corpus/inventory.md §6](../corpus/inventory.md)
- **workflow（自由编排）** — **图（节点/边/循环）不进 BIR**，不与 `approval` 同级入库（SN-31 / IN-13 / SF-32）。人审业务用 `approval`；伴随副作用用 ActionRule（`actions:`）+ Capability；引擎产品与拓扑属 Target（可选 `realized_by: workflow_runtime`）。合入校验与纪律见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)

### 3.3 权限族（Access）
谁能对什么做什么。
- **ownership** — 数据归属：「销售只能看自己的客户」
- **org-scope** — 组织范围：「经理能看本部门的」，通常与 tree(组织) 组合；写侧 WSB 见 [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`）
- **rbac** — 角色-操作矩阵
- **field-security** — 字段级可见/可编辑（如成本价仅财务可见）
- **sharing** — 实例级扁平例外授权（G10）
- **stakeholder** — 实例具名岗位（含可选 L2-D 推导）；SRA L2 为实现蓝本之一
- **permission-propagation** — 沿关联岗位传导（SRA L3-P）；与 master-detail `controlled_by_parent` 互斥

SRA（干系人关系型授权）是**问题结构 / Target 蓝本**，不是本族中的单独 Pattern 名。纪律见 [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`）。

### 3.4 协作族（Collaboration）
- **assignment** — 分配与转移（客户转交、工单派发）
- **comment** / **notification** / **audit-log** — 跟进、提醒、操作留痕；notification（订阅槽 + 事件→收件人规则；权限前置）已有 registry + [`docs/patterns/notification.md`](../docs/patterns/notification.md) `proposal-draft`

### 3.5 数据族（Data）
- **import-export** — 批量导入导出、模板、错误报告
- **snapshot** — 交易时点数据固化（订单里的价格不随商品改价而变）
- **sequence** — 编号掩码 + 按期重置；默认 create，可选绑 lifecycle action（registry / docs 已有 `proposal-draft`）
- **document-flow** — 一对一单据派生 + 溯源（G8 近亲；**不是**自由 workflow；registry / docs 已有 `proposal-draft`）
- **ledger** — 流水 → 多桶余额物化（库存/预算）；与 snapshot、audit-log 正交。状态 **convergent**；已有 registry + [`docs/patterns/ledger.md`](../docs/patterns/ledger.md) `proposal-draft` + [RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) `draft`（**勿再写「未入库」**）；语料 [ledger-odoo-erpnext.md](../corpus/systems/ledger-odoo-erpnext.md)；电商侧加固见 Medusa reservation / Saleor allocation / ShopeX 五桶
- **soft-delete** / **versioning** — 可恢复删除、修订历史（观察/收敛中，尚无独立 registry）

**观察候选（尚无 registry；频次见 [corpus/inventory.md §2](../corpus/inventory.md)；ERP/CRM 景观见 [corpus/erp-crm-patterns.md](../corpus/erp-crm-patterns.md)；电商/OMS 景观见 [corpus/ecommerce-patterns.md](../corpus/ecommerce-patterns.md)）：**
- **time-series-aggregate** — 观测流水 → 滑动窗口与极值物化；与 ledger 同形不同机制

### 3.6 分析族（Analytical）
- **dashboard** — 指标卡与图表
- **report** — 多维查询、汇总、下钻

**收敛假设**（[README §3](README.md) 命题 3）：这份清单约 20–30 项即可覆盖典型企业信息系统结构化需求的绝大部分。这是可证伪的经验命题：若在真实项目采样中模式集合持续发散，POEA 需要修订。

**与 Interaction Pattern 的边界：** UI 交互壳（list-page、wizard、drawer 等）**不是** POEA 业务 Pattern，不得并入上表六族。它们属于呈现侧的 [Interaction Pattern](INTERACTION.md)，挂在 Presentation Spec 上展开。`dashboard` / `report` 仍是**业务/分析语义**（本库）；其页面壳可由交互 Pattern 承载，二者组合、分库。

---

## 4. 组合代数（Composition）

单个模式价值有限，模式的力量来自组合。一个真实的客户实体可能是：

```yaml
Customer:
  patterns:
    - crud
    - ownership          # 归属销售
    - org-scope          # 经理可见本部门
    - assignment         # 可转交
    - lifecycle: {states: [潜在, 跟进中, 成交, 流失]}
    - audit-log
```

组合必须有代数规则，否则退化为不可预测的模板堆叠：

1. **展开有序**：结构族 → 流程族 → 权限族 → 协作/数据/分析族。排序原则是依赖方向——权限守卫的是流程产生的动作，流程约束的是结构定义的实体。
2. **交互显式化**：两个模式对同一 IR 构造都有主张时（approval 要冻结编辑，crud 提供编辑），必须存在显式的交互规则（approval 在审批中状态下收窄 crud 的 update 权限），禁止依赖展开顺序的隐式覆盖。
3. **冲突即错误**：无交互规则可解的主张冲突是编译错误，报给用户选择，而非静默取舍。
4. **不变量合取**：组合后的实体必须同时满足所有成员模式的 Invariants，Validate Pass（[BCT §2.2](BCT.md)）逐条检查。

组合代数是 POEA 最难也最关键的部分——MDA 与 Low-Code 都没有解决「可组合的业务构件」，前者没有模式层，后者的组件组合靠运行时黑盒。POEA 把组合放在编译期，冲突在编译时暴露而非运行时。

---

## 5. Pattern 的生命周期与生态

模式资产的积累机制：

```mermaid
flowchart LR
    A["发现<br/>多个项目出现同构业务"] --> B["沉淀<br/>写出六元组定义"]
    B --> C["验证<br/>Invariants + 真实项目回归"]
    C --> D["入库<br/>进入 Pattern Registry"]
    D --> E["演进<br/>参数扩展 / Expansion 优化"]
    E -->|"版本化，旧模型可重编译"| D
```

- **分层生态**：核心库（学派维护，正交、稳定）→ 行业库（制造、贸易、医疗的领域模式）→ 企业私有库（本企业的独特打法，这正是企业自己的竞争力沉淀）。
- **AI 的角色**：从既有系统与需求文档中**发现**候选模式、为建模者**推荐**模式与参数（见 [AAC](AAC.md)）；但模式入库必须经过人工审计与不变量验证——模式库是学派的信任根，不能被未经验证的生成物污染。

---

## 6. 与既有模式运动的关系

| 运动 | 层次 | 形态 | POEA 的继承与超越 |
|------|------|------|------------------|
| GoF 设计模式 | 代码结构 | 文档 + 人脑 | 继承「模式作为共同语言」；超越：从代码层上移到业务层 |
| Fowler 分析模式 | 业务分析 | 文档 | 继承其业务层视角；超越：从文档变为可执行编译单元 |
| PoEAA | 实现架构 | 文档 + 框架内化 | PoEAA 的模式（Repository、Unit of Work）属于 Renderer/Target 层的实现细节，POEA 的模式属于源语言层 |
| 企业低代码组件 | UI/流程 | 私有运行时黑盒 | 超越：开放文本、编译期展开、可 diff 可审计 |
| Interaction Pattern（本学派呈现侧） | UI 交互壳 | 可执行模式（见 [INTERACTION](INTERACTION.md)） | **分库**：不进入 POEA 业务六族；业务 Pattern 与交互 Pattern 组合使用 |
