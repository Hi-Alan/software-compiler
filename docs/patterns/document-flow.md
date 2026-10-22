# Document-Flow Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-25
> **Authority:** yes（`document-flow` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/document-flow.yaml`](../../patterns/registry/document-flow.yaml)  
> Scope: Business Pattern / data（单据派生 + 溯源）/ proposed Level 3  
> 族别说明：POEA 六族归 **data**（与 sequence / snapshot 同族）；旧 registry `category: flow` 已弃用，见 [schema-prep-open-questions.md](schema-prep-open-questions.md) T1/T2。

## 应用场景

`document-flow` 表达「从源单据 **A 派生目标单据 B**，拷贝约定字段/行，并在 B 上保留指向 A 的**溯源引用**」。典型说法是「报价转订单」「订单生成发票」（DL-03、Odoo SO→发票；Quote-to-Cash 蓝本）。扇出封闭、偏同步派生、BIR 上可静态分析——不是自由编排，也不是领域事件总线（见 [DDD-vs-SoftwareCompiler §8](../../theory/DDD-vs-SoftwareCompiler.md)）。

它适合以下场景：

- 商业单据链上同构头行结构的一对一派生（报价→订单→发票）；
- 派生时拷贝客户、明细行等到新单，并留下 `source_*` 溯源字段；
- 派生动作名固定、可在 BIR 上枚举（如 `convert` / `generate`）。

它不适合：

- 自由图含循环的跨实体编排——那是 `workflow` 危险区；
- 「发生了什么、谁反应」的开放副作用——那是 G2 / Declared Service（近 Domain Event）；
- 单内字段在状态点锁定——那是 [`snapshot`](snapshot.md)（`preserve` 是拷贝进新单，不是冻结语义）；
- 业务单号分配——那是 [`sequence`](sequence.md)；
- 审批提交后冻编辑面——那是 [`approval`](approval.md)；
- 本版：**一对多**拆履约（Order→多 Fulfillment）、售后换货双流、扩展字段沿链传播（IN-04）、CRM lead→deal（G8 近亲）——见尚未确定；
- 本版：**多对一合并派生**（多张 SO 合并成一张 Invoice）——被「一对一」边显式排除（Odoo/Dolibarr 有此需求，属多源边矩阵，见尚未确定）；
- **部分派生 / 已派生量跟踪**（按量开票 qty_to_invoice、从源行扣除已派生数量）——数量账归 [`ledger`](ledger.md)（`issue`/`receive` 增量即「从源行扣减」的表达），`preserve` 不做 deduct，也不发明 `derived_qty`。

**易混句：** document-flow = **A→B 派生 + 溯源**；不是 snapshot，不是 workflow，不是 Domain Event。

## BIR 包络 vs 运行时（§1.5）

对齐 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。哪些实体之间可转单、拷贝哪些字段、动作叫什么、溯源字段名，是产品结构；具体哪张 Quote 转成哪张 Order、行上数值，是运行时。

| 进 BIR（不变包络） | 永远是运行时 |
|--------------------|--------------|
| `from`；`action`；`preserve`；可选 `trace_field`；隐式 `to` = 宿主 | 源/目标实例 id；拷贝后的字段值与子行内容；「是否已转换」 |
| 「该宿主启用 document-flow」及 `from → to` 边 | 事务边界、并发、UI 向导步骤 |

本版**不做**租户 overlay 改转单边或 `preserve` 集（与 sequence 的 mask overlay 不同）：改「报价能否转订单、拷哪些字段」= 改 BIR 再编译（或另开产品版本）。`config_posture` 双姿态对 document-flow 无额外 recommend/overlay 语义。

**反模式：** 把某次转换的实例 id / 行金额写进 BIR；为每个租户 fork model 只为增减一个 `preserve` 字段；把 Pattern 挂在**源**实体并用显式 `target:`（与 Q2C / conformance 冲突——本版挂在**目标**宿主）。

## 业务需求

一个可移植的单据派生模式至少需要确定：

- 哪个宿主 Entity 是派生**目标**（`to`）；
- 源 Entity 是谁（`from`）；
- 派生动作名（`action`）——能力词汇，不是源单 lifecycle transition；
- 从源拷贝进新单的字段/关系名列表（`preserve`）；
- 宿主上哪个字段指向源（`trace_field`，可推断）；
- `preserve` 含行集合时，双方是否具备可承接的 master-detail 子实体；
- 与 snapshot / lifecycle / sequence / workflow / G2 如何划界。

## 解决方案

### 挂点：目标宿主，`to` 隐式

Pattern 实例声明在**目标**实体上；`to` 恒等于宿主，Expand 投影 `from → to` 边。

| 角色 | Q2C |
|------|-----|
| 源 `from` | `Quote` / `SalesOrder` |
| 目标宿主 `to` | `SalesOrder` / `Invoice` |
| 动作 `action` | `convert` / `generate` |
| 溯源字段 | `source_quote` / `source_order` |

### Quote-to-Cash 蓝本（一对一双跳）

```yaml
- name: SalesOrder
  fields:
    - { name: customer, type: reference, target: Customer, required: true }
    - { name: source_quote, type: reference, target: Quote, label: 来源报价 }
  relations:
    - { name: lines, type: collection, target: OrderLine, strength: master_detail }
  patterns:
    - name: master-detail
      params: { child: OrderLine, cascade_delete: true }
    - name: document-flow
      params:
        from: Quote
        action: convert
        preserve: [customer, lines]
        # trace_field 省略 → 推断唯一 reference→Quote 字段 source_quote

- name: Invoice
  fields:
    - { name: customer, type: reference, target: Customer, required: true }
    - { name: source_order, type: reference, target: SalesOrder, label: 来源订单 }
  relations:
    - { name: lines, type: collection, target: InvoiceLine, strength: master_detail }
  patterns:
    - name: master-detail
      params: { child: InvoiceLine, cascade_delete: true }
    - name: document-flow
      params:
        from: SalesOrder
        action: generate
        preserve: [customer, lines]
```

```text
Quote ──convert + preserve──► SalesOrder
         ◄── source_quote ──
SalesOrder ──generate + preserve──► Invoice
             ◄── source_order ──
```

Expand 产生流程族 Capability IR 候选：

- 校验 `from` 存在；`preserve` 非空；各项在源上可解析（字段或关系）；
- 校验宿主能承接 `preserve`（本版**仅同名字段**；`lines` 要求双方 master-detail 子集合）；
- 校验 `source_gate`（若声明）可在 `from` 的 lifecycle `states` 解析；投影 `allow_rederive` 唯一性意图（`once` 时）；
- 解析 `trace_field`：显式指定，或宿主上恰好一个 `reference → from`；
- 投影 `document_flow` 边：`from`、`to`（宿主）、`action`、`preserve`、`trace_field`；
- 挂派生动作意图：执行 `action` 时创建宿主实例、按 `preserve` 拷贝、写入溯源字段；
- **不**把具体实例 id / 行值写入 BIR；**不**实现自由 workflow 图或开放事件总线。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `from` | Entity name | **是** | — | 源单据实体 |
| `action` | action name | **是** | — | 派生动作名（document-flow 能力词汇，**不是**源 lifecycle transition） |
| `preserve` | name[] | **是** | — | 从源拷贝进新单的字段或关系名；至少一项 |
| `trace_field` | Field name | 否 | 推断 | 宿主上指向 `from` 的 reference 字段；省略则要求恰好一个 |
| `allow_rederive` | `once` \| `many` | 否 | `once` | 同一源实例可派生目标实例的次数上限（见下） |
| `source_gate` | lifecycle_pin | 否 | — | 源单状态门控：`from` 的 lifecycle state 名（RFC-0013 §6.2 形状，`entity` 缺省 = `from`） |

隐式：`to` = 宿主 Entity。

| 条件 | 诊断 |
|------|------|
| 缺 `from` / `action` / 空 `preserve` | `PAT-002` |
| `preserve` 项在源上不存在，或宿主无法承接 | `PAT-002` |
| `from` 实体不存在 | `PAT-003` |
| 省略 `trace_field` 且宿主上 0 个或多个 `reference → from` | `PAT-002` |
| 显式 `trace_field` 不是指向 `from` 的 reference | `PAT-002` |
| `preserve` 含行集合名但任一方无对应 master-detail | `PAT-003` |
| `source_gate.name` 无法在 `from` 的 lifecycle `states` 解析（RFC-0013 §6.2，kind: state） | `PAT-003` |

### `allow_rederive`（重复派生防护）

「同一 Quote 能否 convert 两次」是**产品结构**，不是运行时策略：

- `once`（默认）：同一源实例沿本边至多派生**一个**目标实例；重复执行 `action` → 运行时拒绝（Odoo 报价一对一锁定、ERPNext 转单后源单状态变更防重复的同形）。Expand 投影唯一性约束意图（`trace_field` 在目标侧至多一个非空引用指向同一源实例）。
- `many`：允许多次派生（如 SO→Invoice 多次部分开票的**结构前提**；数量拆分本身见划界——归 ledger，不在 `preserve`）。

### `source_gate`（源单状态门控）

仅当源单处于 `source_gate.name` 指定的 lifecycle state 时 `action` 可执行（ERPNext 仅 submitted 可转、Odoo 仅 won quote 可转的同形）。门控是**纯引用**（RFC-0013 §6.2）：不携带条件——复杂条件走宿主 Expression / lifecycle guard。省略 = 无状态门控。

### `action` 与 lifecycle

| | 含义 |
|---|---|
| document-flow `action` | 在目标侧触发的**派生能力**名（Q2C：`convert`、`generate`） |
| lifecycle `transitions[].action` | 源/目标单**状态机**上的变迁名（Quote 的 `mark_won` 等） |

二者词汇可碰巧同名，但本版**不要求** `action` ∈ 源 lifecycle transitions。源单「仅某状态可转」门控由 `source_gate` 表达（见上）。

### `preserve` 的映射词汇（三档，本版收死第一档）

| 档 | 状态 | 语义 |
|---|------|------|
| `same_name` | **本版唯一 MUST** | `preserve` 项须在源上可解析，且宿主有**同名字段**承接；否则 `PAT-002` |
| `rename_1to1` | Unspecified（提案） | 显式 1:1 字段名对（无表达式）；语法另议 |
| expression mapping | **禁止** | 任何带表达式/变换的字段映射 = Escape / Declared Service |

「同名或约定映射」的旧措辞已废弃：开放的「约定映射」是隐藏的映射引擎入口，会破坏 Expand 确定性与「宿主可承接」的可机械化校验。

### 派生实例的目标侧校验

派生实例进入宿主 lifecycle 的 **initial state**（宿主无 lifecycle 则无状态入口）；目标侧必填字段的完整校验属**运行时**（Expand 不静态保证派生实例满足宿主全部约束——如 `date_due` 缺省策略由 Target / 运行时补全）。

### `preserve` 与 `lines`

- 标量/引用字段：从源头拷到目标头（本版**仅**同名字段，见映射词汇三档；Q2C 同名 `customer`）。
- 关系名如 `lines`：拷贝源 master-detail 子行到目标子实体（结构 + **当时值**）；不是 snapshot 的 `on_state` 冻结。
- 若行上已有 snapshot 制品引用，`preserve` 可拷贝同一 `*_ref`（同 hash）——仍不是活链。与 snapshot 的先后顺序**已钉死**（编译期 Composition 规则，见下节决议）。

## 与 lifecycle / master-detail / snapshot 的结合

| | `lifecycle` | `master-detail` | `snapshot` | `document-flow` |
|---|---|---|---|---|
| 管什么 | 状态集、变迁 | 头行属主、级联 | 单内字段/制品何时冻 | A→B 派生 + 溯源 |
| 不管什么 | 跨实体派生图 | 转单语义 | 跨单拷贝 | 状态机拓扑、行结构本身 |

**本版决议：**

1. Pattern 挂在**目标**；lifecycle 不嵌入转单逻辑。
2. `preserve: [lines, …]` 要求源与目标均能经 master-detail 承接子行；子实体不必再挂一份 document-flow。
3. snapshot 管「成交后不漂移」；document-flow 管「从哪张单来、拷了什么」。可组合，**顺序钉死（编译期 Composition 规则）：** `preserve` 拷贝的是**当时值**——源已冻结则拷贝源即冻结值（含同一 `*_ref` hash）；目标单自身的 snapshot 按其 `on_state` **独立执行**，两者可并存。不存在「先 preserve 再按目标重取」的第二语义（见 [snapshot.md 划界表](snapshot.md)对称条目）。
4. **与 [`sequence`](sequence.md) 的取号时机：** 目标单挂 sequence 时，取号遵循目标自己的 `allocate_on`——`allocate_on: create` 则在 derive 创建目标单的瞬间取号（derive ≙ 目标的 create）；`allocate_on: {action}` 则等目标自己的该变迁。号段计数器按目标宿主维度独立，不跟随源单（见 [sequence.md](sequence.md) 交叉说明）。

## 划界

| 对方 | document-flow 是 | 对方是 |
|------|------------------|--------|
| `workflow` | 封闭 `from→to` 边 + 命名 `action` | 自由图 / 循环编排（危险区） |
| G2 / Domain Event | 同步派生 + 溯源边可静态分析 | 开放「事件→反应」副作用 |
| [`snapshot`](snapshot.md) | 跨单拷贝进新实例 | 单内状态点锁定字段/制品 |
| [`sequence`](sequence.md) | 派生链与溯源 | 各单自有编号掩码 |
| [`approval`](approval.md) | 单据派生 | 人审路由 / `freeze_on_submit` |
| G8 lead→deal | 商业单据同构派生（本版） | CRM 实体转化近亲（另议） |
| order-split / 一对多履约 | 本版一对一 | 一父多子拆单（未纳入） |
| 多对一合并开票 | 本版一对一（显式排除） | 多源→单目标合并（多源边矩阵，另议） |
| [`ledger`](ledger.md) | 单据与行拷贝 | 数量/金额多桶余额；**部分派生量跟踪（源行 derived/剩余量）归 ledger 数量账**，不在 `preserve`（双侧划界，见 ledger.md 对称条目） |

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| Dolibarr proposal→order→invoice + element 溯源 | DL-03 | 高频 ERP 模式；元模型应显式声明边与溯源 |
| Odoo SO→发票 | OD-06 邻近 | 同形商业链 |
| Medusa Cart→Order | MD-21 | 电商 Checkout 同形；本版不扩参 |
| Saleor Checkout→Order | SA-21 | 第三证同形 |
| ShopeX 入仓派生履约 | SX-21 | OMS 同形；一对多履约另议 |
| DDD Domain Event / Saga | theory §8 | 划界：封闭派生 ≠ 事件总线 ≠ 长编排 |

## 模式总结

### POEA 六元组

| 要素 | `document-flow` 候选定义 |
|---|---|
| Name | `document-flow` |
| Intent | 从源实体派生宿主实体实例，按 `preserve` 拷贝字段/行，并写入溯源引用 |
| Params | `from`、`action`、`preserve` 必填；`trace_field` 可选（可推断）；`allow_rederive`（默认 once）；`source_gate`（可选，RFC-0013 §6.2 state 钉子）；`to` = 宿主 |
| Requires | 宿主 Entity；`from` 存在；`preserve` 可解析且宿主**同名**承接；溯源 reference 可唯一确定；`source_gate` 可在 `from` lifecycle 解析 |
| Expansion | 投影 `from→to` 边与派生动作；执行时创建目标、拷贝、写溯源；派生实例进入宿主 lifecycle initial state，完整校验运行时 |
| Invariants | 不把实例值写入 BIR；不实现自由 workflow / 开放事件；一对一本版；溯源字段指向 `from`；映射仅 same_name（expression 禁止）；`allow_rederive: once` 时同源至多一个目标 |

### 与其它 Pattern

- **lifecycle / master-detail / snapshot：** 见上文结合专节。
- **sequence：** 派生单据各挂自己的 sequence；溯源链不是编号器。
- **audit-log：** 可记录「何时由哪张源单派生」；不替代溯源字段。
- **workflow / G2 / G8 / ledger：** 见划界表。

## 非示例

### 1. 把 Pattern 挂在源实体并写 `target:`

```yaml
# 错误：与 Q2C / conformance 冲突
- name: Quote
  patterns:
    - document-flow:
        target: SalesOrder
        action: convert
        preserve: [customer, lines]
```

**正确方向：** 声明在 `SalesOrder` 上，`from: Quote`（`to` = 宿主）。

### 2. 用 lifecycle transition 冒充转单

```yaml
# 错误：以为 mark_won 就是 document-flow
lifecycle:
  transitions:
    - { from: sent, to: won, action: mark_won }  # 只改状态，不创建 SalesOrder
```

**正确方向：** 目标上 `document-flow` + `action: convert`；源状态门控用 `source_gate`（若需要）。

### 3. 无溯源字段且无法推断

```yaml
# 错误：SalesOrder 上没有 reference→Quote，又未给 trace_field
- document-flow: { from: Quote, action: convert, preserve: [customer] }
```

→ `PAT-002`。先声明 `source_quote`（或显式 `trace_field`）。

### 4. `preserve` 指向源上不存在的名

```yaml
- document-flow:
    from: Quote
    action: convert
    preserve: [customer, warehouse]  # Quote 无 warehouse → PAT-002
```

### 5. 把一对多履约当本版必填

```yaml
# 本版不规定：一 Order 派生多个 Fulfillment 的扇出参数
- document-flow: { from: SalesOrder, action: split_fulfill, cardinality: one_to_many }
```

**正确方向：** 一对一蓝本；1:N 见尚未确定 / 语料 SA-22、SX-22。

### 6. 把具体转换实例写进 BIR

某次 `quote_id: Q-100 → order_id: SO-200` 不是产品模型参数 → 运行时。

### 7. 用 document-flow 当 snapshot

指望转单后目录改价不回写**已确认订单行**→ 在订单上用 [`snapshot`](snapshot.md)；`preserve` 只负责派生时拷贝。

## 尚未确定的语义

- **一对多扇出**（Order→多 Fulfillment / 拆仓发运）；
- **多对一合并派生**（多张 SO 合并一张 Invoice；依赖多源边矩阵）；
- **售后类型词汇**与换入/换出双流（MD-22、SX-24）；
- **IN-04** 扩展字段沿单据链自动传播；
- **G8** lead→deal 是否并入本 Pattern 或近亲；
- **行级丢弃/过滤**（section/note 行、0 量行不进目标单；Odoo 开票可按行勾选）；
- **目标上下文值重算**（税、币种、折扣分摊按目标重算而非纯拷贝）；
- **源单转换后状态自动推进**（convert 隐含源单 `mark_won` 的联动语义）；
- `preserve` 跨实体字段映射：本版收死 `same_name`；`rename_1to1`（1:1 字段名对，无表达式）为提案、语法另议；expression mapping **禁止**（Escape）；
- 同一宿主多条 document-flow 边（多源）的组合测试矩阵；
- 派生失败回滚与部分行拷贝——**纯 Target / G2 事务语义**。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。**族别：`data`（已对齐）。**

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `from` / `action` / `preserve` / `trace_field` / `allow_rederive` / `source_gate`；实例 id 与拷贝值 ∈ 运行时 |
| 核心 params | `from`、`action`、`preserve` 必填面；`trace_field` 可推断；`allow_rederive` 默认 once；`source_gate` 可选 |
| proposed / unspecified | 1:N 扇出；多对一合并；行级过滤；目标上下文重算；rename_1to1 映射 |
| Requires | from 可解析；preserve 行集合时双方 master-detail 可承接；宿主同名承接；source_gate 可解析 |
| Expansion | 投影 derive 动作 + 溯源字段 + 边 |
| Invariants | 挂**目标**宿主；≠ workflow / snapshot / sequence |
| Composition | 与 snapshot/lifecycle/sequence 划界；无租户 overlay 改边 |
| render_touches | `fields: [document_flow_edge, document_flow_trace]` |

**写 schema 候选枚举：** `category: data`；`action: action_name`（能力词汇，≠ 源 transition 必同名）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| G8 开放裁决 | [`spec/appendix-b-open-decisions.md`](../../spec/appendix-b-open-decisions.md) G8 |
| BIR vs 运行时 | [BM-SPEC §1.5](../../theory/BM-SPEC.md) |
| 单据链 + 溯源 | [`corpus/systems/dolibarr.md`](../../corpus/systems/dolibarr.md) DL-03 |
| 与 Event / workflow 划界 | [`theory/DDD-vs-SoftwareCompiler.md`](../../theory/DDD-vs-SoftwareCompiler.md) §8 |
| 电商同形 | Medusa MD-21、Saleor SA-21、ShopeX SX-21 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) |
| Conformance 挂点 | [`conformance/level-3/quote-to-cash/manifest.yaml`](../../conformance/level-3/quote-to-cash/manifest.yaml) `pattern.document_flow.*` |
| 频次与候选 | [`corpus/inventory.md`](../../corpus/inventory.md) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。Q2C model **不**改形状。
