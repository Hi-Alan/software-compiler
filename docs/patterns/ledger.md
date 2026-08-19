# Ledger Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/ledger.yaml`](../../patterns/registry/ledger.yaml)  
> RFC: [`RFC-0003`](../rfcs/RFC-0003-ledger-multi-bucket-balance.md)（`draft`）  
> Scope: Business Pattern / data（流水 → 多桶余额）/ proposed Level 3

## 应用场景

`ledger` 表达「以**不可变硬事件流**为真相源，物化**多桶余额**；硬事件改 `on_hand`，软事件改承诺桶，派生桶由代数维护」。典型说法是「库存是 movement 流，不是单数量字段」「销售确认占 reserved、发货才减 on_hand」（OD-ST / EN-ST；MD-10/11、SA-10/14、SX-10）。

它适合以下场景：

- 库存：在库 / 预留 / 采购在途承诺 / 可用量；
- 仓间调拨双分录、盘点校正、制造入出库；
- 电商结账预占与履约扣减（软→硬同一事务语义由 Target 保证）；
- Intent 层与预算冻结/占用同形（**第三证前不升行业特化**）。

它不适合：

- 头表 `amount_total = Σ line.*`——那是 Expression × [`master-detail`](master-detail.md)；
- 成交单价/条款固化——那是 [`snapshot`](snapshot.md)；
- 谁在何时改了字段——那是 [`audit-log`](audit-log.md)；
- 单据 A→B 派生与溯源——那是 [`document-flow`](document-flow.md)（可触发过账，不可替代数量账）；
- 业务单号——那是 [`sequence`](sequence.md)；
- 会计复式借贷平衡、AVCO/FIFO 估值——本版 **defer**（行业库 / `ledger-valuation`）。

**易混句：** ledger = **流水 → 多桶业务余额真相源**；不是审计，不是快照，不是头表汇总。

## BIR 包络 vs 运行时（§1.5）

对齐 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。哪些桶、切片键、事件→桶矩阵、过账序，是产品结构；具体数量与过账时刻是运行时。

| 进 BIR（不变包络） | 永远是运行时 |
|--------------------|--------------|
| `buckets`；`balance_key`；`soft_events_in_journal`；`allow_negative_on_hand`；`posting_order`；可选 `event_matrix` | 流水行数量、`posting_datetime`、当前桶余额 |
| 「该宿主启用 ledger」能力 | Repost 算法、锁粒度、物化策略（G15 Target 侧） |

本版**不做**租户 overlay 改桶集合或事件矩阵：改「有哪些桶 / 事件」= 改 BIR 再编译。

**反模式：** 把某次 `on_hand: 42` 写进 BIR；用 audit-log 行当库存真相；把 `in_transit` 塞进 canonical 最小桶。

## 业务需求

一个可移植的账本模式至少需要确定：

- 余额按什么键切片（`balance_key`）；
- 最小桶集与可选扩展桶；
- 硬事件与软事件词汇，以及「事件 → 桶增量」矩阵；
- 软事件是否进入同一 Journal；
- 负库存是否允许；
- 硬流水排序键；倒签漂移谁负责重算；
- 与 Expression / snapshot / audit-log / document-flow 如何划界。

## 解决方案

### 硬软分离 + 派生桶

```text
soft events  → reserved / inbound / …     (默认不进硬流水)
hard events  → HardJournal (append-only) → on_hand
derived      → available (= on_hand − reserved …)
```

默认 `soft_events_in_journal: false`（贴近 EN-ST Bin + SLE）。`true` 允许 Odoo 式统一意图流，但 **I3** 不变：软事件不得单独改 `on_hand`。

### Canonical 桶

| 桶 ID | 语义 | 派生？ | 本版 |
|-------|------|--------|------|
| `on_hand` | 物理在库 | 否 | 最小集 |
| `reserved` | 已占用未出库 | 否 | 最小集 |
| `inbound` | 已订未入等承诺 | 否 | 最小集 |
| `available` | 可再分配 | **是** | 最小集 |
| `requested` / `planned` / `defective` | 请购 / 计划 / 次品 | 否 | 可选扩展（须声明） |
| `in_transit` | 库位间在途 | — | **否**；location 切片的 `on_hand` |

### 库存切片蓝本

Pattern 挂在余额宿主上（informative；**不**改 Q2C）：

```yaml
- name: StockBalance
  fields:
    - { name: item, type: reference, target: Product }
    - { name: location, type: reference, target: Location }
    - { name: on_hand, type: decimal }
    - { name: reserved, type: decimal }
    - { name: inbound, type: decimal }
    - { name: available, type: decimal }
  patterns:
    - name: crud
    - name: ledger
      params:
        balance_key: [item, location]
        buckets: [on_hand, reserved, inbound, available]
        soft_events_in_journal: false
        allow_negative_on_hand: false
        posting_order: by_posting_datetime
```

### 事件词汇与端到端路径

**硬事件（必须进硬流水）：** `receive`, `issue`, `transfer`, `adjust`, `produce`, `consume`, `reverse_hard`。

**软事件：** `reserve`, `unreserve`, `commit_inbound`, `release_inbound`；可选 `indent`, `plan`, `reserve_mfg`。

**销售出库：**

```text
SO 确认     → reserve(+q)           [软]
DN / done   → issue(−q on_hand)
            → unreserve(−q)         [硬+软]
```

**采购入库：**

```text
PO 提交     → commit_inbound(+q)
PR / done   → receive(+q on_hand)
            → release_inbound(−q)
```

**调拨：** `transfer` → 源 `on_hand −q`、目标 `on_hand +q`（双分录，I4）。

完整增量矩阵见 registry [`default_event_matrix`](../../patterns/registry/ledger.yaml) 与语料 [ledger-odoo-erpnext.md §4](../../corpus/systems/ledger-odoo-erpnext.md)。

### G15：过账序 vs Repost

| 层 | 规定 |
|----|------|
| BIR / Pattern | `posting_order`（默认 `by_posting_datetime`）；I1 可按序重放校验；漂移可检测 |
| Target / Escape | Repost / 倒签重算算法（EN-ST-07） |

详见 [RFC-0003 §6.6](../rfcs/RFC-0003-ledger-multi-bucket-balance.md)。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|------|------|------|--------|------|
| `balance_key` | Field name[] | **是** | — | 余额切片键 |
| `buckets` | bucket id[] | 否 | `[on_hand, reserved, inbound, available]` | 须覆盖最小集；扩展须显式列出 |
| `soft_events_in_journal` | bool | 否 | **`false`** | 软事件是否进硬流水 |
| `allow_negative_on_hand` | bool | 否 | **`false`** | `false` 禁止负在库；`true` → Unspecified |
| `posting_order` | enum | 否 | `by_posting_datetime` | 硬流水序（G15 BIR 侧） |
| `event_matrix` | map | 否 | Pattern 默认矩阵 | 覆盖/扩展事件→桶向量 |

缺 `balance_key`、桶集漏最小项、矩阵缺向量 → `PAT-002`。宿主不满足 requires → `PAT-003`。I1–I5 失败 → `PAT-INV-001`。

## 与 lifecycle / document-flow / master-detail 的结合

| | `lifecycle` | `document-flow` | `master-detail` | `ledger` |
|---|---|---|---|---|
| 管什么 | 状态与变迁 | A→B 派生 + 溯源 | 头行结构 | 事件→桶、余额真相 |
| 不管什么 | 桶增量代数 | 数量账 | 是否预留/在库 | 单据拓扑本身 |

**本版决议：**

1. 过账 / 预占 **MAY** 钉在 lifecycle 进入某状态（语法仍 open，见尚未确定）。
2. 收发货单可用 document-flow 派生；数量真相仍是 ledger 过账，不是 `preserve`。
3. 单据行持数量**意图**；余额行按 `balance_key` 切片——行结构 ≠ 账本。

## 划界

| 对方 | ledger 是 | 对方是 |
|------|-----------|--------|
| Expression × master-detail | 无限流水 → 多桶 | 封闭主从 `Σ` |
| [`snapshot`](snapshot.md) | 持续余额 | 交易时点字段/制品副本 |
| [`audit-log`](audit-log.md) | 业务余额真相源 | 审计轨迹 |
| [`document-flow`](document-flow.md) | 数量账 | 单据派生链 |
| [`sequence`](sequence.md) | 桶与过账 | 业务号掩码 |
| time-series-aggregate | 事务分桶 | 统计窗口 / 乱序迟到 |

## 实现方案对照

| 方案 | 证据 | 启示 |
|------|------|------|
| Odoo quant + move assign/done | OD-ST-02/03/04 | 软硬写入点分离；available 派生 |
| ERPNext SLE + Bin | EN-ST-01/02/03 | 软不写 SLE；多桶物化最清晰 |
| ERPNext Projected / 倒签 | EN-ST-06/07 | 派生公式 informative；Repost → Target（G15） |
| Medusa reservation | MD-10/11 | 电商软事件 + 仓切片 |
| Saleor allocation | SA-10/14 | allocation ≈ reserve |
| ShopeX 五桶 | SX-10 | `defective` 为扩展桶，不抬最小集 |

## 模式总结

### POEA 六元组

| 要素 | `ledger` 候选定义 |
|------|-------------------|
| Name | `ledger` |
| Intent | 硬流水真相源 → 多桶余额；硬改 on_hand，软改承诺桶；派生代数维护 |
| Params | `balance_key` 必填；`buckets` / `soft_events_in_journal` / `allow_negative_on_hand` / `posting_order` / 可选 `event_matrix` |
| Requires | 宿主 Entity；非空 balance_key；桶集覆盖最小集；事件有增量向量 |
| Expansion | 投影 HardJournal + balance 桶；登记事件矩阵；过账/软承诺动作；禁未知事件 |
| Invariants | I1–I5；不实现 Σ/snapshot/audit/document-flow；in_transit 非 canonical |

### 与其它 Pattern

- **lifecycle / document-flow / master-detail：** 见上文结合专节。
- **snapshot / audit-log / Expression：** 见划界表。

## 非示例

### 1. 把头表 Σ 当成 ledger

```yaml
# 错误：用 ledger 表达 grand_total == sum(lines.line_total)
- ledger: { balance_key: [id], buckets: [on_hand] }
```

**正确方向：** Expression × master-detail。

### 2. 用 audit-log 当余额源

指望审计行合计 = 库存 → 应使用本 Pattern 硬流水 + I1。

### 3. 软事件改 on_hand

```text
# 错误：reserve 直接写 on_hand −q
```

→ `PAT-INV-001`（I3）。

### 4. transfer 单边

```text
# 错误：只减源仓，不加目标仓
```

→ `PAT-INV-001`（I4）。

### 5. 把 `in_transit` 塞进最小桶

本版要求用 location 上的 `on_hand` 切片，而非 canonical `in_transit`。

### 6. 把具体余额写进 BIR

某次 `on_hand: 100` 不是产品模型参数 → 运行时。

### 7. 把 Repost 算法写进 Pattern 不变量

倒签重算属 Target/Escape（RFC-0003 / G15）；Pattern 只锁 `posting_order` 与可检测性。

## 尚未确定的语义

- **估值 / 批次估价**（`ledger-valuation`）；
- **预算同构**行业特化（待第三证）；
- **TTL 预占**与 lifecycle / G4 超时协作；
- `allow_negative_on_hand: true` 的完整 Target 契约；
- **projected** 派生公式是否升 MUST；
- lot/serial 工作流细节（lot 可进 `balance_key` 切片）；
- 会计复式行业库；
- lifecycle `on_state` 钉过账的正式参数语法；
- Repost 算法——**纯 Target**（G15）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。POEA 正文已列为数据族（非「未入库」）。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | balance_key、桶集、事件→增量矩阵、posting_order；余额数值 ∈ 运行时 |
| 核心 params | 见参数决议 / RFC-0003 |
| proposed / unspecified | 预算特化；TTL 预占；projected MUST |
| Requires | 非空 balance_key；桶覆盖最小集；事件有向量 |
| Expansion | HardJournal + 桶字段 + 过账/软承诺动作 |
| Invariants | I1–I5；≠ Σ / snapshot / audit / document-flow |
| Composition | 可钉 lifecycle；Repost ∈ Target（G15） |
| render_touches | `fields: [ledger_journal, ledger_balance, ledger_post]` |

**写 schema 候选枚举：** canonical 桶名（YAML/RFC）；硬/软事件集；`posting_order` 枚举候选。

## 追溯与实现状态

| 内容 | 当前来源 |
|------|----------|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| RFC | [`RFC-0003`](../rfcs/RFC-0003-ledger-multi-bucket-balance.md) |
| G15 开放裁决 | [`appendix-b`](../../spec/appendix-b-open-decisions.md) G15 |
| BIR vs 运行时 | [BM-SPEC §1.5](../../theory/BM-SPEC.md) |
| ERP 对照主证据 | [`corpus/systems/ledger-odoo-erpnext.md`](../../corpus/systems/ledger-odoo-erpnext.md) |
| 电商加固 | Medusa MD-10/11、Saleor SA-10/14、ShopeX SX-10；[`ecommerce-patterns.md`](../../corpus/ecommerce-patterns.md) |
| 频次与划界 | [`corpus/inventory.md`](../../corpus/inventory.md) |
| Registry | [`patterns/registry/ledger.yaml`](../../patterns/registry/ledger.yaml) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。Q2C model **不**改形状。
