# ERP / CRM 领域 Pattern 景观

> **Status:** Informative（领域综述，非规范）  
> **依据：** 本仓库 ERP/CRM 语料（Odoo / Dolibarr / ERPNext / Pipedrive / Salesforce）为主；辅以 Fowler《Analysis Patterns》、业界 ERP 实践叙述。  
> **规范落点：** 已入库分类学见 [theory/POEA.md](../theory/POEA.md)；跨系统频次与候选表见 [inventory.md §2](inventory.md)；正式 Pattern 规范见 [spec/03-patterns.md](../spec/03-patterns.md)。  
> **相关：** 电商 / 自营 OMS 域见 [ecommerce-patterns.md](ecommerce-patterns.md)。

本文回答：在 ERP / CRM 域里，哪些常见机制**可能**纳入 POEA Pattern，哪些应留在 Expression / Kernel / Escape，以及入库优先级。

---

## 1. 判据：避免把领域名词都叫 Pattern

| 宜作 Pattern | 不宜作 Pattern |
|--------------|----------------|
| 跨实体重复的**业务机制**（可写清六元组） | 领域对象本身（Customer、Invoice）→ Business Model 内容 |
| 有明确 Expansion / Invariants | 头表 `Σ` 行 → **Expression × master-detail** |
| 与既有 Pattern 正交（不可仅由组合表达） | 任意集成 / 对账 / 排程算法 → **Capability / Escape** |
| 在 ≥2 独立系统有同构证据（入库前） | 仅模块名（「销售模块」「库存模块」） |

**领域模块 ≠ Pattern。** Pattern 是模块里反复出现的机制骨架。

---

## 2. 已收敛：双侧几乎都会出现（POEA 已收录或定论级）

置信度最高；多数已在 [POEA §3](../theory/POEA.md) 分类学中。CRM 与 ERP 的差异多在**参数与状态语义**，机制同一套。

| Pattern | ERP 典型 | CRM 典型 |
|---------|----------|----------|
| `crud` | 任意主数据 / 单据 | 客户 / 商机 |
| `master-detail` | 订单头行、发票头行 | Deal 产品行 |
| `lookup` | 付款条件、币种、单位 | 来源、行业 |
| `tree` | 组织、类目、BOM 树（结构） | 账号层级、可见性组树 |
| `lifecycle` | draft → validate → done | pipeline / stage + won / lost |
| `approval` | 采购金额阈值审批 | 折扣 / 合同审批 |
| `ownership` / `org-scope` / `rbac` / `field-security` | 公司隔离、成本价字段 | 销售只看自己的；报表继承可见性 |
| `assignment` / `comment` / `notification` / `audit-log` | 工单派发、单据消息 | Activity、跟进流 |
| `snapshot` | 行上锁单价 / 税率 | 报价行价格固化 |
| `import-export` / `soft-delete` / `dashboard`·`report` | 主数据导入、归档 | 批量导入、Insights |

频次与证据编号见 [inventory.md §2](inventory.md)。

---

## 3. 语料已点名、尚未正式入库的强候选

| 候选 | 为何像 Pattern | 证据强度 | 偏 ERP / CRM |
|------|----------------|----------|--------------|
| `sequence`（编号器） | 掩码、按期重置；常与 lifecycle 的 validate 交互 | **定论级** | 双侧 |
| `document-flow`（单据转换） | A→B 派生 + 溯源（报价→订单→发票） | 强收敛 | **ERP 核心**；CRM 有 lead→deal 近亲（G8） |
| `multi-company` | 记录归属公司/站点；定义共享 vs 数据跨界 | **定论级** | **ERP 更重**；CRM 亦有多事业部 |
| `activity` | 「下一步行动」调度（call / meeting / task） | CRM 三方收敛 | **CRM 核心** |
| `mixin`（可复用字段组） | 多实体注入同一组字段 / 能力 | 收敛 | 双侧 |
| `ledger`（账本 / 分桶） | 流水 → on_hand / available / reserved… | **convergent**（[ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md)）；[RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) `draft` + [ledger.md](../docs/patterns/ledger.md) | **ERP 核心**（库存；预算同构待第三证） |
| `polymorphic` | 附件 / 评论挂任意实体 | 已收敛升级 | 双侧 |
| `sharing`（实例级例外共享） | 单条记录例外授权（G10） | 双证 | CRM / 平台更常见 |
| `sla-escalation` | 时限 + 升级链 | ITSM 强；ERP 有阈值告警近似 | 偏服务，ERP 弱 |

`time-series-aggregate`（时序滑动窗口）更偏 IoT / MES，**不是 ERP/CRM 主战场**；登记见 [inventory.md](inventory.md)，本文不展开。

**划界：** 头表 `amount_total = Σ line.*`（OD-09a、DL-08、SF-13）继续归 Expression × master-detail，**不**升格为 `ledger` 或「自动汇总」。

---

## 4. 域内常见、需拆开看的机制

### 4.1 ERP 侧更突出

| 机制 | 建议归宿 | 说明 |
|------|----------|------|
| 库存账本 / 分桶数量 | → `ledger` | 业界共识：库存是 movement 流，不是单数量字段；与已记候选对齐 |
| 会计分录 / 复式记账 | `ledger` 变体或行业库 `accounting-entry` | Fowler Account + Entry + Transaction；比库存更严（借贷平衡） |
| 预留 / 承诺 / 占用（reservation） | `ledger` 参数或子 Pattern | 销售占库存、预算冻结；须「事件类型 → 桶增量」矩阵 |
| 定价 / 价目表 / 折扣栈 | 候选或 Expression + lookup 组合 | 高频但形态杂；先正交性证明再入库 |
| 信用额度检查 | approval 守卫 / Declared Function | 「下单前查额度」常是契约化能力，未必独立 Pattern |
| BOM / 工艺路线 | `tree` + `master-detail` 组合，或制造行业库 | 结构可复用既有 Pattern；勿急造 `bom` |
| MRP / 排程 | Escape / Declared Service | 算法重，不适合可分析 Pattern 核 |
| 收付核销 / 对账 | 候选或 Service | 有 Pattern 味，但一致性与外部银行接口常溢出 |
| 多币种 / 汇率时点 | Kernel 类型（Money）+ snapshot | 类型在 Kernel；「按哪天汇率」可进 snapshot / ledger 参数 |
| UoM 换算 | lookup + Declared Function | 字典 + 纯函数，未必独立 Pattern |

### 4.2 CRM 侧更突出

| 机制 | 建议归宿 | 说明 |
|------|----------|------|
| Pipeline / Stage | `lifecycle` 参数（多实例、阶段属性） | 语料已有；不必新 Pattern |
| Lead → Opportunity 转化 | `document-flow` 近亲或 G8 | 与单据链同形：派生 + 溯源 + 字段迁移 |
| Party（人/组织超类型）+ 多角色 | Gap G3 / 倾向 Pattern(role) | Fowler Party；客户兼供应商是定论级现象 |
| 带角色的参与人 | G5：中间实体 + 指南 | 弱 Pattern，先指南 |
| 实体合并去重 | G9：弱；可能是 crud 扩展动作 | 收敛弱 |
| 腐烂提醒 / 超期 | G4 时间触发，或 notification 参数 | 与 sla 相邻但更轻 |
| 预测金额（stage × probability） | Expression + lifecycle 状态属性 | 不算新 Pattern |

### 4.3 ERP ↔ CRM 交界（集成，不完全是业务 Pattern）

| 机制 | 建议归宿 |
|------|----------|
| 主数据所有权 / 单写者 | 治理规则或 Target 集成契约，不是业务 Pattern |
| golden record / MDM | 平台 / 集成层；BM 内用 ownership + multi-company 表达「谁管这份数据」 |

---

## 5. 纳入优先级（可执行摘要）

| 优先级 | 项 | 动作 |
|--------|-----|------|
| **P0** | `sequence` · `document-flow` · `multi-company` · **`ledger`（[RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) `draft`）** | 强语料；RFC + Pattern Spec 已起草，待 review/accept |
| **P1** | `activity` · `sharing` · `mixin` · G3 多角色 | 机制清晰 |
| **P2** | 定价栈 · 信用检查 · 核销对账 · UoM · Party 完整模型 · 会计复式 | 可先用组合 / Expression / Capability；会计复式可作为 `ledger` 行业特化 |
| **暂缓** | MRP / 排程 · 任意 BI · 主数据同步协议 · 「自动汇总」笼统说法 | 不符合判据或属 Escape |

权限组合代数已单列：[RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md)。

---

## 6. 结论

1. ERP/CRM 的「常见 Pattern」**大部分已在 POEA 六族**；双侧差异主要是参数，不是新族。
2. 真正还缺、又值得纳入的，集中在：**编号器、单据链、多公司、账本分桶、CRM 跟进活动、实例共享、多角色 Party**。
3. **`ledger` 库存对照已完成**（[systems/ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md)）：事件→桶矩阵与六元组已进 [RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) / [`docs/patterns/ledger.md`](../docs/patterns/ledger.md)；预算第三证与估值扩展另议。

---

## 7. 追溯

| 来源 | 用途 |
|------|------|
| [systems/odoo.md](systems/odoo.md) 等五份 ERP/CRM 清点 | 主证据 |
| [inventory.md](inventory.md) | 频次表、候选表、Gap |
| [theory/POEA.md](../theory/POEA.md) | 分类学与六元组 |
| Fowler *Analysis Patterns*（Party、Inventory and Accounting） | 分析模式谱系对照 |
| 业界 ERP 组件叙述（库存 = movement ledger 等） | 旁证；**主证据已升格为** [systems/ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md) |
