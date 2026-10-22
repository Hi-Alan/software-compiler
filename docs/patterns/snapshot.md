# Snapshot Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-20
> **Authority:** yes（`snapshot` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/snapshot.yaml`](../../patterns/registry/snapshot.yaml)  
> Scope: Business Pattern / data（交易时点固化）/ proposed Level 3

## 应用场景

`snapshot` 表达「在约定生命周期状态达成时，把指定业务字段**固化为交易时点副本**，之后不随主数据改价/改址/改条款而漂移」。典型说法是「订单确认后行单价锁定」「发票行税率不随后续商品改税而变」（DL-05、MD-12、SA-12、SX-12；Quote-to-Cash 蓝本）；亦可锁定成交瞬间的**技术参数**、**服务条款**等大块内容。

它适合以下场景：

- 单据行需要保留成交时的单价、税率、折扣等，目录价事后变更不得回写历史单；
- 收货地址、配送意图等「成交瞬间」字段需与主数据地址簿解耦；
- 购买后保留当时技术规格、服务条款正文，商品侧事后改版不得改写已成单；
- 冻结时机可钉在宿主 lifecycle 的某一状态（如 `confirmed`）。

它不适合：

- 头表 `amount_total = Σ line.*`——那是 Expression × [`master-detail`](master-detail.md)（见 [inventory 划界](../../corpus/inventory.md)）；
- 谁在何时改了字段——那是 [`audit-log`](audit-log.md)；
- 库存/预算多桶余额——那是 [`ledger`](ledger.md)；
- 单据派生与溯源链——那是 `document-flow`（`preserve` 是拷贝进新单，不是本 Pattern 的冻结语义）；
- 业务单号分配——那是 [`sequence`](sequence.md)；
- 审批提交后冻编辑面——那是 [`approval`](approval.md) 的 `freeze_on_submit`（UI/可写面），不是业务字段副本；
- 用可变 `Product` 行当「共享快照」省空间——那会漂移，不是 snapshot。

**易混句：** snapshot = **交易时点业务字段副本**（标量可 inline，大块可制品引用）；不是审计，不是账本，不是头表汇总。

## BIR 包络 vs 运行时（§1.5）

对齐 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。哪些字段、何时冻结、哪些走制品引用，是产品结构；具体数值与制品正文是运行时。

| 进 BIR（不变包络） | 永远是运行时 |
|--------------------|--------------|
| `on_state`（lifecycle_pin）；可选 `scope`；`fields`（inline）与/或 `artifacts`（proposal） | 冻结后的标量值；制品正文 / blob；`content_hash`；「是否已达成冻结」 |
| 「该宿主启用 snapshot」能力 | 制品表/对象存储、hash 算法、压缩、GC |

本版**不做**租户 overlay 改冻结字段集（与 sequence 的 mask overlay 不同）：改「确认时锁哪些字段」= 改 BIR 再编译（或另开产品版本）。`config_posture` 双姿态对 snapshot 无额外 recommend/overlay 语义。

**反模式：** 把某次订单的成交单价或整份条款正文写进 BIR；为每个租户 fork model 只为增减一个冻结字段；用活链 `Product.tos_id` 冒充共享快照。

## 业务需求

一个可移植的快照模式至少需要确定：

- 哪个宿主 Entity 声明 snapshot；
- 相对哪个实体（宿主自身或主从子实体）冻结哪些内容；
- 标量走 inline，还是大块走不可变制品引用；
- 在哪个 lifecycle 状态达成时固化；
- 固化后普通 `update` 是否禁止改写（含引用字段）；行集是否封闭（`line_set`）；
- inline 取值是「固化字段当前值」还是「从目录价/汇率拉取」（`captures` proposal；省略 captures 冻当时值）；制品 `capture` 为 proposal；
- 重复大块如何去重而不破坏「旧单不漂移」；
- 与 audit-log / ledger / Expression / document-flow 如何划界。

## 解决方案

### 两档冻结形态

| 形态 | 适用 | 冻结结果 |
|------|------|----------|
| **inline** | 标量 / 小结构（单价、税率、短地址字段） | 值落在 `scope` 实体字段上，冻结后禁普通 update |
| **artifact**（proposal） | 大块 / 可共享载荷（技术参数 JSON、服务条款 Markdown/PDF） | 行上只存**不可变制品引用**（hash 或 artifact id），正文在制品库按 hash 共享 |

第三形态 **`captures`（proposal）**是 inline 的「拉取」变体：成交瞬间从主数据拉取标量写入行字段再冻（汇率/税率用例），见参数决议。

### Quote-to-Cash 蓝本（inline）

Pattern 声明挂在业务 Entity 上。`SalesOrder` 是参数蓝本（挂在头、作用域落到行）：

```yaml
- name: SalesOrder
  fields:
    - name: state
      type: enum
      values: [draft, pending_approval, confirmed, cancelled]
  relations:
    - { name: lines, type: collection, target: OrderLine, strength: master_detail }
  patterns:
    - name: crud
    - name: master-detail
      params: { child: OrderLine, cascade_delete: true }
    - name: lifecycle
      params:
        field: state
        states: [draft, pending_approval, confirmed, cancelled]
        # … transitions …
    - name: snapshot
      params:
        fields: [unit_price]
        on_state: { kind: state, name: confirmed }
        scope: OrderLine
```

同文件中 `OrderLine.unit_price` 为行上已有字段；进入 `confirmed` 时固化其**当前值**，不自动从 `Product` 价目表拉取。

### 规格 / 条款蓝本（inline + artifact）

```yaml
- name: snapshot
  params:
    on_state: { kind: state, name: confirmed }
    scope: OrderLine
    fields: [unit_price]                    # inline
    artifacts:                              # proposal：大块载荷
      - target_field: tech_spec_ref         # 行上存引用
        capture: Product.tech_parameters    # 成交瞬间捕获源
      - target_field: terms_ref
        capture: Product.service_terms
```

`capture` 在 `on_state.name` 达成时读取源内容，写入不可变制品，再把引用写入 `target_field`。之后主数据再改 → 新成交得新 hash；旧行仍指旧制品。

Expand 产生数据族 Capability IR 候选：

- 校验 `fields` / `captures` / `artifacts` 至少其一非空；`fields` 相对 `scope` 存在；`captures[].target_field` / `artifacts[].target_field` 在作用域实体上存在；
- 校验 `captures[].from` / `artifacts[].capture` 路径沿 relation 边静态可解析（不可解析 → `PAT-003`）；
- 校验宿主有 [`lifecycle`](lifecycle.md) 且 `on_state.name` ∈ `states`；
- 若有 `scope`：校验与宿主存在 `master_detail` 关系到该子实体；`line_set` 投影行集封闭意图；
- 多实例字段交集诊断（见参数决议，`PAT-CONFLICT-001`）；
- 投影 snapshot 定义（inline 字段集、captures、artifacts、触发状态、作用域、line_set）；
- 在进入 `on_state.name` 的变迁成功后挂「固化当前值 / 拉取标量 / 捕获制品 + 之后禁止普通 update」意图；**固化与状态变迁 MUST 原子执行**（含 scope 全部行）——BIR 不表达事务（正确），该义务作为 Target MUST 契约投影（`freeze_behaviors: [snapshot_atomic]`），否则出现「状态已 confirmed 但行未冻」中间态；
- **不**把冻结数值或条款正文写入 BIR；**不**生成账本桶、审计行或头表 Σ。

## 大块载荷与去重

两件事不要混成一个参数：

| 问题 | 本质 | 落点 |
|------|------|------|
| 购买后要锁技术参数、服务条款 | 与锁单价同构：交易时点不可漂移 | 仍是本 Pattern（`artifacts`） |
| 很多行/很多单内容相同，怕库膨胀 | 存储共享，不能破坏「旧单不随主数据改」 | Target 运行时；Pattern 只钉不变量 |

### 运行时模型（不进 BIR 行值）

```text
SnapshotArtifact { content_hash, kind, body_or_blob_ref, created_at }
OrderLine.tech_spec_ref → artifact_id | content_hash
OrderLine.terms_ref     → artifact_id | content_hash
```

- 相同 `content_hash` → 多行/多单**共享同一制品**（去重）。
- **制品创建后不可变**；共享存储 MUST NOT 变成「改一处、旧单全变」。
- Product 改条款 → 新 hash、新制品；仅新成交单指向新引用。

```text
Product.terms（可变）
    → on_state 捕获
    → SnapshotArtifact（按 hash 去重）
    → OrderLine A / B 的 terms_ref（可共享同一 hash）
```

### 分层

| 层 | 规定 |
|----|------|
| BIR / Pattern | 哪些 `fields` inline；哪些 `artifacts`；`on_state`（lifecycle_pin）/ `scope`；冻结后禁改引用与 inline 值 |
| Target | 制品表/对象存储、hash 算法、压缩、GC（无引用可删）、是否物理 COW |
| 禁止 | 用可变 `Product` 行当「共享快照」；把整份条款正文写进 BIR；为去重而省略 snapshot |

**业务侧一句：** 单价等标量 → `fields`；技术参数 / 服务条款 → `artifacts` + 行上 `*_ref`；去重交给 content-hash，别在业务模型里「省掉快照」。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `on_state` | lifecycle_pin `{ kind: state, name: <symbol> }` | **是** | — | 宿主 lifecycle 进入该状态时固化（Q2C：`{ kind: state, name: confirmed }`） |
| `fields` | Field name[] | 条件 | — | **inline** 冻结字段（相对 `scope`）；与 `artifacts` / `captures` **至少其一**非空 |
| `captures` | object[] | 条件 | — | **proposal，标量拉取形态**：`[{ target_field, from }]`——在 `on_state` 达成时从 `from`（如 `Product.list_price` / 汇率表）**拉取**写入 `target_field` 再冻结（汇率/税率「按哪天」用例；与 `artifacts.capture` 同构的标量版）。省略时 inline 默认冻结**当时已有值** |
| `artifacts` | object[] | 条件 | — | **proposal**：大块载荷捕获列表；与 `fields` / `captures` **至少其一**非空 |
| `scope` | Entity name | 否 | 宿主自身 | 主从子实体名；须与宿主有 `master_detail` 关系 |
| `line_set` | enum | 否 | `frozen` | **proposal，行集封闭**：`frozen`（进入 `on_state` 后 scope 内**禁止新增/删除行**——Odoo 销售单确认即锁行集，是「锁价」之外的另一半冻结语义）\| `open`（只冻字段值，行集仍可增删）。仅当声明了 `scope` 时有意义 |

#### `artifacts[]` 项（proposal）

| 子字段 | 类型 | 必填 | 语义 |
|--------|------|------|------|
| `target_field` | Field name | **是** | 作用域实体上存放制品引用的字段 |
| `capture` | path / field ref | **是** | 成交瞬间捕获源（如 `Product.tech_parameters`）；写入不可变制品后再绑引用。路径 MUST 沿 relation 边静态可解析（scope→…→源实体），不可解析 → `PAT-003` |

#### `captures[]` 项（proposal）

| 子字段 | 类型 | 必填 | 语义 |
|--------|------|------|------|
| `target_field` | Field name | **是** | 作用域实体上承接拉取值的字段 |
| `from` | path / field ref | **是** | 拉取源（如 `Product.list_price`、`ExchangeRate.rate`）；路径静态可解析要求同 artifacts（`PAT-003`） |

`fields` / `captures` / `artifacts` 皆空 → `PAT-002`。`on_state` 省略 → `PAT-002`。inline 字段、`target_field` 在作用域实体上不存在 → `PAT-002`。宿主无 lifecycle，或 `on_state.name` ∉ `states` → `PAT-003`。`scope` 非宿主的 master-detail 子实体 → `PAT-003`。

**多实例字段交集诊断（静态可判）：** 同一宿主多个 snapshot 实例的 `fields` ∪ `captures[].target_field` ∪ `artifacts[].target_field` 交集非空 → `PAT-CONFLICT-001`（拒绝；「后冻覆盖谁」无定义语义——同一字段确需多触发点时拆字段或合并实例）。

### `on_state` 校验

| 条件 | 结果 |
|------|------|
| 宿主声明 lifecycle，且 `on_state.name` ∈ `states` | 合法 |
| 无 lifecycle | `PAT-003` |
| 状态名不在 `states` | `PAT-003` |

本版要求显式 `on_state`（lifecycle_pin，无「创建即冻」默认）；创建时锁定另议，见尚未确定。

## 与 lifecycle / master-detail 的结合

| | `lifecycle` | `master-detail` | `snapshot` |
|---|---|---|---|
| 管什么 | 状态集、变迁、动作 | 头行属主强度、级联 | 哪些字段/制品、在何状态冻结 |
| 不管什么 | 拷贝/锁价/制品语义 | 成交价是否漂移 | 状态机拓扑、行结构本身 |

**本版决议：**

1. 冻结挂点由 **snapshot 的 `on_state.name`** 声明；lifecycle 只提供状态词汇与变迁成功语义。
2. 行级字段通过 **`scope: ChildEntity`** 声明；子实体本身不必再挂一份 snapshot（Q2C：声明在 `SalesOrder`）。
3. 一旦进入 `on_state.name` 并完成固化，所列 inline 字段与制品引用字段不得经普通 `crud.update` 改写；更正路径（作废重开、管理员纠错）属 Target / Escape。

## 划界

| 对方 | snapshot 是 | 对方是 |
|------|-------------|--------|
| Expression × master-detail | 行字段交易时点副本 | 头表 `Σ line.*` 派生合计 |
| [`audit-log`](audit-log.md) | 业务值 / 制品绑定冻结 | 谁何时改了什么；可记「绑了哪个 hash」，正文不在审计行 |
| [`ledger`](ledger.md) | 拷贝字段或制品引用，非持续余额 | 流水 → 多桶余额真相源 |
| `document-flow` | 单内字段/引用在状态点锁定 | A→B 派生 + 溯源。**顺序钉死（编译期 Composition 规则）：** `preserve` 拷贝的是**当时值**——A 已冻结则拷贝源即冻结值（含同一 `*_ref` hash，仍非活链）；B 自身的 snapshot 按 B 的 `on_state` **独立执行**，两者可并存。不存在「先 preserve 再按 B 重取」的第二语义 |
| [`sequence`](sequence.md) | 锁业务字段 | 按掩码发业务号 |
| [`approval`](approval.md) `freeze_on_submit` | 字段值 / 制品引用副本语义 | 提交后冻可编辑面，不是「成交副本」机制。**先后约束：** submit 在前、`on_state`（confirmed）在后时，中间态的字段改动只留 audit，不进快照（快照只认 `on_state` 达成瞬间的值） |
| [`field-security`](field-security.md) | 交易时点副本 | 正交：冻结后的敏感价格字段读权仍受 FLS 约束（冻结不改变字段轴授权） |
| versioning / G14 | 成交单绑定**当时制品** | 目录侧条款有效版本 / effective dating；不是「永远跟最新版」 |

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| DL 单据行冗余单价/税率 | DL-05 | 商品改价不影响历史单据；元模型应显式声明 |
| Medusa 结账锁行价 | MD-12 | 下单瞬间锁定 |
| Saleor 订单成交价/地址 | SA-12 | 后续目录改价不影响已成单 |
| ShopeX 行价锁定 | SX-12 | 电商第三证 |
| SF Controlled by Parent | SF-25 | **不是** snapshot（权限随父）；勿混引用 |
| 规格/条款大块 + 去重 | （设计决议） | inline vs artifact；content-hash 共享不可变制品 |

## 模式总结

### POEA 六元组

| 要素 | `snapshot` 候选定义 |
|---|---|
| Name | `snapshot` |
| Intent | 在 lifecycle 指定状态达成时，固化作用域上指定业务字段的交易时点副本（inline / 标量拉取 / 不可变制品引用），可选行集封闭 |
| Params | `on_state`（lifecycle_pin）必填；`fields` / `captures` / `artifacts` 至少其一；`scope`、`line_set` 可选 |
| Requires | 宿主 Entity；lifecycle 含 `on_state.name`；字段 / `target_field` 在作用域存在；capture 路径可解析；有 `scope` 时须 master-detail 子实体；多实例字段交集 → 拒绝 |
| Expansion | 投影 snapshot 定义；状态达成后固化当前值 / 拉取标量 / 捕获制品并禁止普通 update；固化与变迁原子执行（Target MUST 契约） |
| Invariants | 不把冻结值/正文写入 BIR；制品按 hash 不可变共享；不实现 Σ/账本/审计；冻结后禁普通 update；`line_set: frozen` 时禁增删行 |

### 与其它 Pattern

- **lifecycle / master-detail：** 见上文结合专节。
- **audit-log：** 可记录「何时冻结 / 绑了哪个 hash」；不替代副本或制品正文。
- **ledger / Expression / document-flow / sequence / approval / versioning：** 见划界表。

## 非示例

### 1. 把头表 Σ 当成 snapshot

```yaml
# 错误：用 snapshot 表达 grand_total == sum(lines.line_total)
- snapshot: { fields: [grand_total], on_state: { kind: state, name: confirmed } }
```

**正确方向：** Constraint / Expression × master-detail（SF-13、OD-09a）。

### 2. 把 snapshot 当 audit-log

指望 snapshot 回答「谁改过单价」→ 应使用 [`audit-log`](audit-log.md)。

### 3. 无 lifecycle 却写 `on_state`

```yaml
patterns:
  - snapshot:
      fields: [unit_price]
      on_state: { kind: state, name: confirmed }   # 宿主无 lifecycle → PAT-003
```

### 4. `scope` 不是 master-detail 子实体

```yaml
# 错误：scope 指向 lookup 目标或无关实体
- snapshot: { fields: [list_price], on_state: { kind: state, name: confirmed }, scope: Product }
```

**正确方向：** 在行实体上保留单价字段，`scope: OrderLine`；目录价变更不回写已确认行。

### 5. 把「自动拉取目录价」当 inline 默认语义

```text
# inline 默认：固化 OrderLine.unit_price 当时已有值，不自动从 Product 拉取
```

**正确方向：** 需要「成交瞬间从主数据拉取」（汇率/税率/目录价）时用 **`captures`（proposal）** 显式声明 `{ target_field, from }`；未声明 captures 的 inline 字段冻当时值。拉取与「当时值」是两种显式形态，不得隐式混用。

### 6. 把冻结值或条款正文写进 BIR

某次订单的 `unit_price: 99.00` 或整份 ToS 不是产品模型参数 → 运行时（值或制品）。

### 7. 用活链冒充共享快照

```yaml
# 错误：行上只挂 Product.service_terms 的可变引用，指望省空间又当快照
OrderLine.terms_live → Product.service_terms
```

**正确方向：** `artifacts` → 不可变制品 + `terms_ref`；同 hash 多行共享。

### 8. 为去重而在每行深拷贝同一 ToS 正文

语义正确但浪费；应 `artifacts` + content-hash，而不是省略 snapshot 或改用活链。

## 尚未确定的语义

- 创建时即冻（无 lifecycle / `on_create`）是否作为第二触发形态；
- `captures` 的正式 schema 细节（多源优先级、拉取失败行为——拉取源缺失时报错还是留空）；
- **frozen 与 live 双列并存形态**（SF CPQ quoted line 双列：冻结成交价 + 保留 live 目录价对照；电商「改价监控」需求）——本版 inline 是原位冻结、无 live 字段，双列形态点名为设计决议待 RFC；
- 小结构地址/税组：继续扁平 `fields` 列表，或另引入字段组打包语法；
- 冻结后管理员纠错与作废重开的 Target 契约；
- 同一宿主多个 snapshot 实例（不同 `scope` / 状态）的组合测试矩阵（字段交集已定拒绝诊断）；
- 制品 hash 算法、压缩、无引用 GC、物理 COW——**纯 Target**，本 Pattern 只要求不可变 + 可按内容共享。

（已收编：标量拉取升 `captures` proposal；与 document-flow 的 preserve 顺序已在划界表钉死。）

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `fields` / `captures` / `scope` / `on_state`（lifecycle_pin）/ `line_set` / artifacts 形状；冻结值 ∈ 运行时 |
| 核心 params | 触发态与冻结字段集；inline / captures / artifact 三形态 |
| proposed / unspecified | captures schema 细节；on_create；frozen/live 双列；line_set 默认值复核 |
| Requires | `on_state.name` ∈ 宿主 lifecycle.states；scope 若有须 master-detail；capture 路径可解析；多实例交集拒绝 |
| Expansion | 进入状态时冻结副作用意图；固化原子性 Target MUST 契约 |
| Invariants | ≠ Σ 聚合、≠ audit-log、≠ 活链；line_set frozen 禁增删行 |
| Composition | 钉 lifecycle；行 scope ↔ master-detail；document-flow preserve 顺序钉死；approval 先后约束 |
| render_touches | `fields: [snapshot_frozen, snapshot_artifact_ref]`；`freeze_behaviors: [snapshot_atomic]` |

**写 schema 候选枚举：** `on_state: lifecycle_pin`（`name` ∈ states）；`line_set ∈ {frozen, open}`（默认 frozen）；artifact 捕获模式枚举以 YAML 为准。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| BIR vs 运行时 | [BM-SPEC §1.5](../../theory/BM-SPEC.md) |
| 单据行价格冗余 | [`corpus/systems/dolibarr.md`](../../corpus/systems/dolibarr.md) DL-05 |
| 结账锁行价 | [`corpus/systems/medusa.md`](../../corpus/systems/medusa.md) MD-12 |
| 订单成交价 | [`corpus/systems/saleor.md`](../../corpus/systems/saleor.md) SA-12 |
| 与 Expression / ledger 划界 | [`corpus/inventory.md`](../../corpus/inventory.md)；[`corpus/systems/ledger-odoo-erpnext.md`](../../corpus/systems/ledger-odoo-erpnext.md) |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) SalesOrder（inline）；规格/条款见上文 artifact 蓝本 |
| Conformance 挂点 | [`conformance/level-3/quote-to-cash/manifest.yaml`](../../conformance/level-3/quote-to-cash/manifest.yaml) `pattern.snapshot.unit_price` |
| 与 lifecycle 交互 | [`docs/patterns/lifecycle.md`](lifecycle.md) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。Q2C model **不**扩 `artifacts`。
