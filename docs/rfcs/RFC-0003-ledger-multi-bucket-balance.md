# RFC-0003: Ledger — Multi-Bucket Balance from Immutable Events

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-07-25 |
| **Closes** | [appendix-b G15](../../spec/appendix-b-open-decisions.md)（过账序 / 倒签重算边界） |
| **Related** | [corpus/systems/ledger-odoo-erpnext.md](../../corpus/systems/ledger-odoo-erpnext.md)；[`ledger`](../patterns/ledger.md)；[`snapshot`](../patterns/snapshot.md)；[`audit-log`](../patterns/audit-log.md)；[`document-flow`](../patterns/document-flow.md) |
| **Spec impact** | [03-patterns.md](../../spec/03-patterns.md)；[appendix-b](../../spec/appendix-b-open-decisions.md) G15；[POEA §3.5](../../theory/POEA.md) |
| **Conformance** | Level 3（候选；本 RFC `accepted` 前 Unspecified） |
| **Reference** | OD-ST-* / EN-ST-*；MD-10/11、SA-10/14、SX-10 |

---

## 1. Summary

将 **`ledger`** 升格为数据族 Pattern（`proposal-draft`）：以不可变（硬）事件流为真相源，物化多桶余额；硬事件改 `on_hand`，软事件改承诺桶，派生桶由代数维护。

本 RFC 锁定：Pattern（非 Kernel）落点、canonical 最小桶、默认 `soft_events_in_journal: false`、`in_transit` 用 location 切片、G15（过账序进参数 / Repost 归 Target·Escape）、估值与预算暂 defer。

配套工件：[`docs/patterns/ledger.md`](../patterns/ledger.md)、[`patterns/registry/ledger.yaml`](../../patterns/registry/ledger.yaml)。

---

## 2. Motivation

库存、预占、在途承诺等业务需要「流水 → 多桶余额」，而不是：

- 单一可变数量字段（无法表达 reserved / inbound）；
- Expression 主从 `Σ`（封闭集合，非无限流水）；
- [`snapshot`](../patterns/snapshot.md)（交易时点字段副本，非持续余额）；
- [`audit-log`](../patterns/audit-log.md)（审计轨迹，非业务余额真相源）；
- [`document-flow`](../patterns/document-flow.md)（单据派生链，可组合不可替代数量账）。

若不入库，各 Target 会对「软硬写入点」「事件→桶矩阵」「过账序」各自发明一套，conformance 无法对齐。语料专项对照已把机制升到 **convergent**；电商三角（Medusa / Saleor / ShopeX）加固软事件与多桶，不改变族边界。

---

## 3. Corpus Evidence

| 证据 | 强度 | 用途 |
|------|------|------|
| OD-ST-01…06（Odoo `stock.move` / `stock.quant`） | convergent（专项） | 软硬写入点分离；`available = on_hand − reserved` |
| EN-ST-01…07（ERPNext SLE + Bin） | convergent（专项） | 硬流水 append-only；软桶不写 SLE；Projected；**EN-ST-07 倒签/Repost → G15** |
| MD-10/11、SA-10/14、SX-10 | convergent（电商加固） | reservation / allocation / 五桶（含 `defective` 扩展）；不抬高最小桶集 |
| [ledger-odoo-erpnext.md](../../corpus/systems/ledger-odoo-erpnext.md) §2–§6 | informative 草案 | 桶表、事件目录、事件→桶矩阵、六元组 |

**不得声称语料完备。** 预算同构、会计复式、估值/批次均未达本 RFC 入库门槛。

---

## 4. Alternatives

### A. 单一 `ledger` Pattern + 事件→桶矩阵（推荐）

硬/软事件共享 `balance_key` 与派生代数；软事件是否写入同一 Journal 由参数控制（默认分离）。

| 优点 | 缺点 |
|------|------|
| 与 OD/EN 同构；正交于 snapshot/audit-log/Expression | 参数面需纪律；G15 边界要写死 |
| 电商扩展桶可声明而不膨胀核 | 预算第三证前只能 Intent 复用 |

### B. 仅用 Expression 聚合表达余额

**否决**：流水无限、跨单据、软承诺非主从封闭集（inventory 划界已否）。

### C. Kernel 原生「账本类型」/ 内建余额字段

**否决**：桶集合、事件词汇、过账序、负库存策略均为域参数；塞进 Kernel 违反 POEA「表达力进 Pattern」。

### D. 拆成 `hard-ledger` + `soft-commitment` 两 Pattern

| 优点 | 缺点 |
|------|------|
| 命名显式 | 共享 `balance_key` / `available` 派生；组合税高；产品心智仍是一套账 |

**否决** 作为默认；软硬分离用参数与不变量 I3 表达即可。

**推荐 A。**

---

## 5. Pattern vs Kernel

- **可**用六元组（intent / params / requires / expansion / invariants / composition）表达 → **Pattern**。
- **不**引入 Kernel 新类型或「余额」内建字段语义。
- Money / 估值 / 批次若未来需要，另开 `ledger-valuation` 或 Kernel 类型 RFC，**不**并入本 RFC。

---

## 6. Proposed Design

> 拟写入 [`ledger`](../patterns/ledger.md) / registry 与 [03-patterns.md](../../spec/03-patterns.md) inventory。**在本 RFC `accepted` 之前仍为 Unspecified / proposal-draft。**

### 6.1 Intent（normative draft）

以不可变硬事件流为真相源，物化多桶余额；硬事件改 `on_hand`，软事件改承诺桶；派生桶由代数维护。不是 Expression Σ、不是 snapshot、不是 audit-log、不是 document-flow。

### 6.2 Canonical buckets

| 桶 ID | 语义 | 派生？ | 本版 |
|-------|------|--------|------|
| `on_hand` | 物理在库（硬） | 否 | **最小集必选** |
| `reserved` | 已占用、未出库（软） | 否 | **最小集** |
| `inbound` | 已订未入等承诺（软） | 否 | **最小集** |
| `available` | 可再分配 | **是**（默认 `on_hand − reserved`） | **最小集** |
| `requested` / `planned` / `defective` | 请购 / 计划产出 / 次品 | 否 | **可选扩展**（须在 `buckets` 声明） |
| `in_transit` | 库位间在途 | — | **不**独立桶；用 `balance_key` 含 location 的 `on_hand` 切片 |
| `projected` | 预计未来可用 | 是 | **可选派生**；公式见语料；本版不锁死全公式 |

### 6.3 Params（defaults locked）

| 参数 | 默认 | 语义 |
|------|------|------|
| `buckets` | `[on_hand, reserved, inbound, available]` | 声明桶集合；扩展桶须显式列出 |
| `balance_key` | **必填**（如 `[item, location]`） | 余额切片键；可加 lot/company（lot 进切片 ≠ 估值 RFC） |
| `soft_events_in_journal` | **`false`** | `false`：HardJournal + 软承诺桶（EN 心智）；`true`：允许统一意图流（Odoo 心智），I3 仍成立 |
| `allow_negative_on_hand` | **`false`** | `false`：展开/过账校验禁止负 `on_hand`；`true` → 行为 Unspecified / Target |
| `posting_order` | `by_posting_datetime` | 硬流水排序键（G15 的 BIR 侧）；见 §6.6 |

### 6.4 Event vocabulary（minimal）

**硬事件**（必须改 `on_hand`，必须进硬流水）：`receive`, `issue`, `transfer`, `adjust`, `produce`, `consume`, `reverse_hard`。

**软事件**（不得单独改 `on_hand`）：`reserve`, `unreserve`, `commit_inbound`, `release_inbound`；可选 `indent`, `plan`, `reserve_mfg`。

事件→桶增量矩阵以语料 §4 与 Pattern Spec 为准；Expand MUST 登记「事件类型 → 桶增量向量」；未知 `event_type` 禁止改桶（I5）。

### 6.5 Invariants

| ID | 陈述 |
|----|------|
| I1 | `balance.on_hand == Σ hard_journal.delta_on_hand`（按 `balance_key`） |
| I2 | `available == on_hand − reserved`（减去其它已声明硬占用桶，若有） |
| I3 | 软事件不得单独改变 `on_hand` |
| I4 | `transfer` 必须双分录守恒（全局 `Σ on_hand` 在无虚拟仓净出入时不变；虚拟仓策略参数化） |
| I5 | 禁止未登记 `event_type` 写入桶 |

### 6.6 G15 — posting order / reverse-date / repost（closes boundary）

| 层 | 规定 |
|----|------|
| BIR / Pattern | `posting_order` 参数；硬流水按该序可重放校验 I1；漂移 MUST 可检测（诊断或 Target 钩子） |
| Target / Escape | **Repost / 倒签重算算法**（EN-ST-07） |
| 禁止 | 把具体重算实现写进 Pattern 不变量当唯一合法算法 |

本 RFC **关闭**「G15 是否进 Pattern」的二义性：**序进 Pattern，算法进 Target**。appendix-b G15 登记为「由 RFC-0003 划界；accept 前仍 Unspecified」。

### 6.7 Requires / Expansion（summary）

- Requires：宿主 Entity；非空 `balance_key`；每个声明的硬/软事件类型有桶增量向量；`buckets` 含最小集（或显式超集）。
- Expansion：注入 journal（硬流水）与 balance（桶字段，派生只读）投影；过账 / 软承诺动作词汇；未知事件禁写；可选与 lifecycle **`on_transition` 钉子**钉过账（交互，非本 RFC 锁死语法）。旧名 `on_state` 只保留在 [`snapshot`](../patterns/snapshot.md) 的 `lifecycle_pin`（`kind: state`）语境；ledger 的过账钉子一律用 `on_transition`（D-47 / D-13）。

**过账钉子的寻址与载荷（D-47 / D-13）：**

- 钉子寻址 lifecycle 变迁的 **`(from, action)`**，见 [spec/level-2-profile.md §5](../../spec/level-2-profile.md) `L2-LIFE-001`；本 RFC 不新增第二套寻址。
- `events[]` 是 **`ledger` Pattern 的参数**（该变迁触发的硬 / 软事件名），**不是** Kernel 钉子语法；本 RFC 不为 Kernel 定义 `events[]` 形状。

### 6.8 Diagnostics（draft）

| Code | Condition |
|------|-----------|
| `PAT-002` | 缺 `balance_key` / 非法 buckets / 空事件矩阵 |
| `PAT-003` | requires 不满足（无宿主等） |
| `PAT-INV-001` | I1–I5 展开后校验失败（含软事件改 `on_hand`、transfer 单边） |
| `PAT-CONFLICT-001` | 与宣称互斥的构造冲突（本版无强制互斥对；预留） |

---

## 7. Open Decisions — Closed vs Deferred

| 议题 | 本 RFC |
|------|--------|
| Soft vs hard journal | **关闭**：参数 + 默认 `false` |
| `in_transit` | **关闭**：location 切片，非独立桶 |
| 负库存 | **关闭默认**：`allow_negative_on_hand: false`；`true` defer |
| G15 | **关闭边界**：序进 Pattern，Repost → Target |
| 估值 / 批次估价 | **defer** → 未来 `ledger-valuation` |
| 预算同构 | **defer**（Intent 可复用；待第三证） |
| TTL 预占 | **defer**（lifecycle 超时协作；电商 P0 参数后续） |
| 会计复式 | **defer** → 行业库 / 另 RFC |

---

## 8. Spec Impact

| 文件 | 变更 |
|------|------|
| [spec/03-patterns.md](../../spec/03-patterns.md) | inventory `ledger` 行 → 链 pattern / registry / 本 RFC |
| [spec/appendix-b-open-decisions.md](../../spec/appendix-b-open-decisions.md) | 登记 G15；RFC 列 → 本 RFC `draft` |
| [docs/patterns/ledger.md](../patterns/ledger.md) | 新建 proposal-draft |
| [patterns/registry/ledger.yaml](../../patterns/registry/ledger.yaml) | 新建 |
| [theory/POEA.md](../../theory/POEA.md) §3.5 | 「待 RFC」→ RFC-0003 draft |
| [corpus/inventory.md](../../corpus/inventory.md) / erp-crm / ecommerce | 指针更新 |
| 语料 [ledger-odoo-erpnext.md](../../corpus/systems/ledger-odoo-erpnext.md) | 规范落点回链 |

**不修改 Kernel。** 不接入编译器 Expand。

---

## 9. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无 |
| Level 2 | 无（本 Pattern 不升 L2 MUST） |
| Level 3 | 本 RFC accept 后：候选 MUST 语义以 Pattern Spec 为准；Expand 可执行性仍待落地 |

挂点草案（informative）：`pattern.ledger.hard_journal`, `pattern.ledger.soft_reserve`, `pattern.ledger.transfer_conservation`。

---

## 10. Migration

| 来源 | 策略 |
|------|------|
| 无 ledger 的既有 BIR（含 Q2C） | **零修改**；本草案不改 Q2C 形状 |
| 手写「单数量库存字段」 | 迁移时改为 `ledger` + `balance_key` + 事件矩阵 |
| Target 私有 SLE/Bin | 可保留实现；产品模型对齐事件词汇与 I1–I5 |

BIR 版本：引入本语义建议 MINOR；无相关 Pattern 的模型零 diff。

---

## 11. Test Plan

| Case | expect |
|------|--------|
| `reserve` 后 `on_hand` 不变、`reserved` +q、`available` 降 | I2/I3 |
| `issue`：硬流水 −q 且 `unreserve` | I1；软硬同事务语义由 Target |
| `transfer` 单边分录 | `PAT-INV-001`（I4） |
| 未知 `event_type` 写桶 | `PAT-INV-001`（I5） |
| `allow_negative_on_hand: false` 且过账后 `on_hand < 0` | 拒绝 / `PAT-INV-001` |
| `soft_events_in_journal: false` 时 soft 不进硬流水 | 与 EN-ST-03 同构 |
| 倒签导致 `qty_after` 漂移 | Target 可检测；Repost **非** Pattern 必选算法 |

Golden：库存切片 BIR 片段（见 Pattern Spec 示例）；**不**依赖 Q2C。

---

## 12. Decision Request

请审查方确认：

1. **采纳 Alternative A**（单一 `ledger` Pattern + 事件矩阵 + 上表默认）；
2. **G15 划界**：`posting_order` ∈ Pattern；Repost ∈ Target/Escape；
3. 本 RFC `draft → review`；accept 后将 §6 提升为 03-patterns / ledger Spec 的规范性引用。

**推荐意见：** Accept A。与语料六元组草案一致，且与 snapshot / audit-log / document-flow 划界已在邻接 Spec 中预留。
