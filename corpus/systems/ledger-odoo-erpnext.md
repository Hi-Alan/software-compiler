# ledger 对照清点：Odoo stock.move ↔ ERPNext Stock Ledger / Bin

> **Status:** Informative（Pattern 入库材料，非规范）  
> **目的：** 将领域观察候选 `ledger` 升到「≥2 独立系统同构证据」  
> **样本：** Odoo Inventory（`stock.move` / `stock.quant`）· ERPNext（`Stock Ledger Entry` + `Bin`）  
> **规范落点：** [RFC-0003](../../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md)（`draft`）· [`docs/patterns/ledger.md`](../../docs/patterns/ledger.md) · [`patterns/registry/ledger.yaml`](../../patterns/registry/ledger.yaml) · [inventory.md §2](../inventory.md) · [erp-crm-patterns.md](../erp-crm-patterns.md) · [theory/POEA.md](../../theory/POEA.md) · [appendix-b G15](../../spec/appendix-b-open-decisions.md)
> **非目标：** 估价（valuation_rate）、批次/序列细节、会计分录——可后续作行业扩展

引用格式：Odoo 侧 `OD-ST-xx`，ERPNext 侧 `EN-ST-xx`。

**主要证据来源：**

- Odoo：[`stock.move`](https://github.com/odoo/odoo/blob/18.0/addons/stock/models/stock_move.py)、[`stock.quant`](https://github.com/odoo/odoo/blob/17.0/addons/stock/models/stock_quant.py)、[stock.move 架构说明](https://www.dasolo.ai/blog/odoo-data-api-5/odoo-stock-move-model-guide-160)
- ERPNext：[`stock_ledger_entry.py`](https://github.com/frappe/erpnext/blob/develop/erpnext/stock/doctype/stock_ledger_entry/stock_ledger_entry.py)、[Projected Quantity 文档](https://docs.frappe.io/erpnext/projected-quantity)、Bin / Stock Reservation 相关源码与讨论

---

## 1. 架构对照（先认清：不是同一层同名）

| 维度 | Odoo | ERPNext |
|------|------|---------|
| **物理真相源** | `stock.quant.quantity`（由 move done 变更；无独立 SLE 表） | **`Stock Ledger Entry`**（append-only；`actual_qty` 增量 + `qty_after_transaction`） |
| **预留 / 承诺** | 同在 quant：`reserved_quantity`；由 move **assign** 写入 | **`Bin`** 软桶：`reserved_qty` / `ordered_qty` / `indented_qty` / `planned_qty`…；多数**不写 SLE** |
| **意图载体** | `stock.move`（需求量 + 源/目标库位 + 状态机） | 业务单据（SO/PO/DN/PR/Stock Entry…）直接更新 Bin / 过账 SLE |
| **可用量** | `available = quantity − reserved_quantity`（quant 计算字段） | 无单一同名字段；常用 `actual − reserved*`；另有 **Projected Qty** 公式 |
| **在途** | 常是真实库位上的 quant（Transit location） | 常是 Transit Warehouse 上的 `actual_qty`（仍是硬账） |
| **估值** | 另层（AVCO/FIFO 等） | SLE 上 `stock_value_difference` / `valuation_rate`（本清点降级） |

**对 Pattern 的关键推论：**

1. **硬账（on_hand）** 与 **软承诺（reserved / ordered / …）** 必须在六元组里分开建模。
2. ERPNext 证明：软事件可以**不进入**物理流水；Odoo 证明：软硬可共用一条 move 生命周期，但写入点不同（assign vs done）。
3. 「事件→桶」矩阵必须同时覆盖 **硬事件** 与 **软事件**，否则只覆盖半个 `ledger`。

---

## 2. 规范桶本体（Canonical buckets）

建议 Pattern 参数里声明桶集合；下列为库存最小公约数 + ERPNext 扩展。

| 桶 ID | 语义 | Odoo 落点 | ERPNext 落点 | 派生？ |
|-------|------|-----------|--------------|--------|
| `on_hand` | 物理在库 | `quant.quantity` | `Bin.actual_qty` ← Σ SLE.`actual_qty` | 否（硬） |
| `reserved` | 已占用、未出库 | `quant.reserved_quantity` | `Bin.reserved_qty`（销售）+ 生产/分包等 reserved_* | 否（软） |
| `available` | 可再分配 | `quantity − reserved` | ≈ `actual − Σ reserved_*` | **是** |
| `inbound` | 已订未入（采购在途承诺） | 开着的 incoming moves 汇总（非 quant 字段） | `Bin.ordered_qty` | 否（软） |
| `requested` | 已请购未转单 | （弱／可无） | `Bin.indented_qty`（Material Request） | 否（软） |
| `planned` | 计划产出未完工 | （制造扩展） | `Bin.planned_qty` | 否（软） |
| `in_transit` | 库位间在途物理量 | Transit location 的 `on_hand` | Transit WH 的 `on_hand` | 常并入 `on_hand`（按库位切片） |
| `projected` | 预计未来可用 | `virtual_available` 一类 | 见公式 | **是** |

**ERPNext Projected（官方文档公式）：**

```text
projected = actual
          + planned + requested(indented) + ordered
          − reserved − reserved_production − reserved_subcontract − reserved_production_plan
```

**Odoo 侧对应思想：** `on_hand − reserved + incoming_open − outgoing_open`（字段名因版本而异，机制同构）。

**预算同构映射（供 Pattern Intent 复用，非本清点主证据）：**

| 库存桶 | 预算桶 |
|--------|--------|
| `on_hand` | 已拨付总额 |
| `reserved` | 冻结 / 占用 |
| `available` | 可用余额 |
| `inbound` | 追加未到账（可选） |

---

## 3. 事件目录（统一事件词汇）

### 3.1 硬事件（必须改 `on_hand`，应进不可变流水）

| 事件 ID | 含义 | Odoo 触发 | ERPNext 触发 |
|---------|------|-----------|--------------|
| `receive` | 入库（供应商→仓） | move done：src=Supplier, dest=Stock | Purchase Receipt / 采购发票（库存）提交 → SLE+ |
| `issue` | 出库（仓→客户） | move done：src=Stock, dest=Customer | Delivery Note / 销售发票（库存）→ SLE− |
| `transfer` | 仓→仓（双分录） | move done：两内部库位 | Stock Entry (Material Transfer) → 双 SLE |
| `adjust` | 盘点校正 | Inventory adjustment → move done | Stock Reconciliation → SLE（目标余额差） |
| `produce` | 完工入库 | 制造入库 move done | Manufacture Stock Entry → SLE+ |
| `consume` | 领料出库 | 制造耗料 move done | Manufacture / 领料 SE → SLE− |
| `reverse_hard` | 取消/冲销硬过账 | cancel done move / 回滚 | cancel 单据 → 反向 SLE（或 is_cancelled） |

### 3.2 软事件（不改 `on_hand`，改承诺桶）

| 事件 ID | 含义 | Odoo 触发 | ERPNext 触发 |
|---------|------|-----------|--------------|
| `reserve` | 占用在库 | `_action_assign` → ↑`reserved_quantity` | SO 提交（及 Stock Reservation）→ ↑`reserved_qty` |
| `unreserve` | 释放占用 | `_do_unreserve` / cancel | SO 取消 / DN 履约冲减 reserved |
| `commit_inbound` | 采购承诺 | confirm 收货类 move（需求存在；不等同 quant 桶） | PO 提交 → ↑`ordered_qty` |
| `release_inbound` | 取消采购承诺 | cancel 相关 move | PO 取消 / 收货冲减 ordered |
| `indent` | 请购 | （弱） | Material Request 提交 → ↑`indented_qty` |
| `plan` | 计划产出 | （制造） | Work Order 相关 → ↑`planned_qty` |
| `reserve_mfg` | 生产占用原料 | （制造预留） | WO 提交 → ↑`reserved_qty_for_production` |

---

## 4. 「事件 → 桶」矩阵（入库核心）

符号：`+q` / `−q` = 该事件对桶的增量；`0` = 不变；`=` 派生重算。

### 4.1 硬事件矩阵

| 事件 | on_hand (源仓) | on_hand (目标仓) | reserved | inbound | available | 流水？ |
|------|----------------|------------------|----------|---------|-----------|--------|
| `receive` q | 0 | **+q** | 0 | **−q**（若冲采购承诺） | = | **必须** |
| `issue` q | **−q** | 0（或客户虚拟仓 +q） | **−q**（履约释放） | 0 | = | **必须** |
| `transfer` q | **−q** | **+q** | 0* | 0 | = | **必须**（双分录） |
| `adjust` Δ | **+Δ** | — | 0 | 0 | = | **必须** |
| `produce` q | 0 | **+q** | 0 | 0 / −planned | = | **必须** |
| `consume` q | **−q** | 0 | −reserved_mfg | 0 | = | **必须** |
| `reverse_hard` | 取反原分录 | 取反 | 按策略 | 按策略 | = | **必须** |

\* transfer 若带预留，先 `unreserve` 再硬移，或版本相关；规范应要求**交互规则显式**。

### 4.2 软事件矩阵

| 事件 | on_hand | reserved | inbound | requested | planned | available | 进硬流水？ |
|------|---------|----------|---------|-----------|---------|-----------|------------|
| `reserve` q | 0 | **+q** | 0 | 0 | 0 | = | **否**（Odoo/ERPNext 均不应单独冒充 SLE） |
| `unreserve` q | 0 | **−q** | 0 | 0 | 0 | = | 否 |
| `commit_inbound` q | 0 | 0 | **+q** | 0 | 0 | projected↑ | 否 |
| `release_inbound` q | 0 | 0 | **−q** | 0 | 0 | = | 否 |
| `indent` q | 0 | 0 | 0 | **+q** | 0 | projected↑ | 否 |
| `plan` q | 0 | 0 | 0 | 0 | **+q** | projected↑ | 否 |
| `reserve_mfg` q | 0 | **+q**（生产桶） | 0 | 0 | 0 | = | 否 |

### 4.3 端到端场景（对照两条产品路径）

**销售出库（双侧同构）：**

```text
SO 确认/提交     → reserve(+q)           [软]
拣货/assign      → reserve 落地到库位     [Odoo 显式；ERPNext 可 SRE]
DN / move done   → issue(−q on_hand)
                 → unreserve(−q)         [硬+软同一事务语义]
```

**采购入库：**

```text
PO 提交          → commit_inbound(+q)    [ERPNext 显式 Bin；Odoo≈确认 incoming move]
PR / move done   → receive(+q on_hand)
                 → release_inbound(−q)
```

**内部调拨：**

```text
transfer         → on_hand_src −q ; on_hand_dst +q
                 （Odoo: 一 move 两 location；ERPNext: 两 SLE）
```

---

## 5. 系统分列证据卡

### 5.1 Odoo（`OD-ST-*`）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| OD-ST-01 | `stock.move` 状态机：draft → waiting/confirmed → partially_available/assigned → done/cancel | Pattern × lifecycle 交互 | move 意图生命周期 | 意图生命周期 ≠ 账本本身 |
| OD-ST-02 | `_action_assign` → ↑`quant.reserved_quantity`；未 done 不改 `quantity` | Pattern | 软事件 `reserve` | 硬软写入点分离 |
| OD-ST-03 | `_action_done` → 源 quant− / 目标 quant+ | Pattern | 硬事件（receive/issue/transfer…） | 物理账变更唯一点 |
| OD-ST-04 | `available_quantity = quantity − reserved_quantity` | Expression / 派生桶 | `available` | 不变量 I2 |
| OD-ST-05 | 供应商/客户/盘点为虚拟库位；统一 location→location | Pattern 参数 | 库位类型 | receive/issue 统一模型 |
| OD-ST-06 | 开着的 moves 构成 forecast（incoming/outgoing） | Pattern / 派生 | `inbound` 弱形态 | 与 Bin.ordered 同构但未物化为 quant 字段 |

### 5.2 ERPNext（`EN-ST-*`）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| EN-ST-01 | SLE：`actual_qty` + `qty_after_transaction`；append-only | Pattern | 硬流水 | 取消靠冲销或 `is_cancelled` |
| EN-ST-02 | Bin 物化多桶：actual / reserved / ordered / indented / planned / … | Pattern | 余额投影 | 软硬分表的最清晰样本 |
| EN-ST-03 | SO 提交 ↑`reserved_qty`，**不写 SLE** | Pattern | 软事件 `reserve` | **软硬分离铁证** |
| EN-ST-04 | DN 提交：SLE− 且 reserved− | Pattern | `issue` + `unreserve` | 与 Odoo done 同构 |
| EN-ST-05 | PO ↑`ordered_qty`；PR：SLE+ 且 ordered− | Pattern | `commit_inbound` / `receive` | inbound 桶完整闭环 |
| EN-ST-06 | Projected Qty 公式（见 §2） | Expression / 派生 | `projected` | 派生不变量 |
| EN-ST-07 | 并发/倒签可导致 `qty_after_transaction` 漂移，需 Repost | Gap / Escape 边界 | posting 序 | Expansion 须声明重算策略或划 Escape |

---

## 6. 六元组草案（可进 RFC）

```yaml
name: ledger
intent: >
  以不可变事件流为真相源，物化多桶余额；
  硬事件改 on_hand，软事件改承诺桶；派生桶由代数维护。
params:
  buckets: [on_hand, reserved, inbound, available]  # 可扩展 requested/planned
  balance_key: [item, location]                      # 可加 lot/company
  soft_events_in_journal: true|false                 # Odoo式合并 vs ERPNext式分离均可
  allow_negative_on_hand: false                      # 默认
  posting_order: by_posting_datetime                 # EN-ST-07
requires:
  - 流水实体（journal）与余额实体（balance）或单实体双投影
  - 每个事件类型登记「桶增量向量」
expansion:
  - 注入 journal CRUD/过账动作、balance 只读字段
  - 注入校验：未知事件类型禁止改桶
  - 可选：与 lifecycle/document-flow 交互（validate 时过账）
invariants:
  - I1: balance.on_hand == Σ hard_journal.delta_on_hand（按 balance_key）
  - I2: available == on_hand - reserved (- 其它硬占用桶)
  - I3: 软事件不得单独改变 on_hand
  - I4: transfer 必须双分录守恒（Σ on_hand 全局不变；虚拟仓策略需参数化）
  - I5: 禁止未登记 event_type 写入
```

**正交性（相对既有 Pattern）：**

| 既有 | 为何不够 |
|------|----------|
| Expression Σ | 封闭主从集合，非无限流水 |
| `snapshot` | 拷贝字段，非持续余额 |
| `audit-log` | 审计轨迹，非业务余额真相源 |
| `document-flow` | 单据派生链；ledger 是数量账，可组合不可替代 |

---

## 7. 开放裁决（RFC-0003 已关闭边界；细节见 Pattern `unspecified`）

1. **软事件是否进同一 Journal？** → 参数 `soft_events_in_journal`，**默认 `false`**（RFC-0003）。
2. **`in_transit` 独立桶还是 location 切片的 `on_hand`？** → **后者**（RFC-0003）。
3. **负库存 / 倒签重算** → `allow_negative_on_hand` 默认 false；`posting_order` ∈ Pattern；**Repost ∈ Target/Escape**（G15 / RFC-0003 §6.6）。
4. **估值、批次** → 本 RFC 范围外；`ledger-valuation` 扩展（defer）。
5. **预算 ledger** → Intent 可复用；待第三证（defer）。

---

## 8. 证据强度结论

| 命题 | 结论 |
|------|------|
| 「库存是流水→余额」 | **双系统定论**（OD-ST-03 + EN-ST-01） |
| 「多桶 + 软硬分离」 | **定论**（EN-ST-02/03 最清晰；OD-ST-02/04 同构） |
| 「事件→桶可枚举矩阵」 | **可入库**（§4 足够写 Expansion） |
| 与预算冻结/占用同形 | **类比成立**，待预算系统第三证 |

→ **`ledger` 从「领域观察」升为「convergent」**；正式草案见 [RFC-0003](../../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) + [`docs/patterns/ledger.md`](../../docs/patterns/ledger.md)。下一步：RFC review/accept 与是否列入 Level 3 conformance MUST。

---

## 9. 追溯

| 文档 | 关系 |
|------|------|
| [inventory.md](../inventory.md) | 候选表证据强度升级入口；G15 / RFC-0003 回链 |
| [erp-crm-patterns.md](../erp-crm-patterns.md) | ERP/CRM 纳入优先级 |
| [docs/patterns/ledger.md](../../docs/patterns/ledger.md) | Pattern Spec proposal-draft |
| [RFC-0003](../../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) | 六元组与开放裁决 |
| [theory/POEA.md](../../theory/POEA.md) §3.5 | 数据族指针 |
| [spec/03-patterns.md](../../spec/03-patterns.md) §3.3 | inventory 摘要 |
| [odoo.md](odoo.md) / [erpnext.md](erpnext.md) | 原系统清点（本文件为库存专项加深） |
