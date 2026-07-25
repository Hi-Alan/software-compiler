# 电商 / 自营电商领域 Pattern 景观

> **Status:** Informative（领域综述，非规范）  
> **依据：** 本仓库电商语料（[Medusa](systems/medusa.md) / [Saleor](systems/saleor.md) / [ShopeX OMS](systems/shopex-oms.md)）为主；辅以既有 ERP 库存对照（[ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md)）、[quote-to-cash](../examples/quote-to-cash/) 与业界 OMS / composable commerce 实践叙述。  
> **规范落点：** 已入库分类学见 [theory/POEA.md](../theory/POEA.md)；跨系统频次见 [inventory.md §2](inventory.md)；ERP/CRM 对照见 [erp-crm-patterns.md](erp-crm-patterns.md)；正式 Pattern 规范见 [spec/03-patterns.md](../spec/03-patterns.md)。

本文回答：在电商 / 自营履约域里，哪些常见机制**可能**纳入 POEA Pattern，哪些应留在 Expression / Kernel / Escape，以及入库优先级。

---

## 1. 判据：避免把领域名词都叫 Pattern

| 宜作 Pattern | 不宜作 Pattern |
|--------------|----------------|
| 跨实体重复的**业务机制**（可写清六元组） | 领域对象本身（SKU、Cart、Shipment）→ Business Model 内容 |
| 有明确 Expansion / Invariants | 「促销引擎」「智能分仓」整模块名 |
| 与既有 Pattern 正交（不可仅由组合表达） | 支付网关、物流轨迹、风控模型 → **Capability / Escape** |
| 在 ≥2 独立系统有同构证据（入库前） | 仅渠道差异（淘宝 vs 私域店面） |

**领域模块 ≠ Pattern。** Pattern 是模块里反复出现的机制骨架。电商相对 B2B ERP 的差异，多半是 **lifecycle 状态词汇与 ledger 软事件时机**，不是新族。

---

## 2. 已收敛：电商侧几乎都会出现（POEA 已收录或定论级）

置信度最高；多数已在 [POEA §3](../theory/POEA.md) 分类学中。与 ERP/CRM 的差异多在**参数与状态语义**，机制同一套。

| Pattern | 电商典型 | 证据 |
|---------|----------|------|
| `crud` | 商品 / 客户 / 地址 / 仓库 | MD / SA / SX 全体 |
| `master-detail` | 订单头行、履约单头行、退货单头行 | MD-06、SA-04、SX-04 |
| `lookup` | 币种、退货原因、运费模板 | 双侧惯例 |
| `tree` | 类目、组织 / 仓网 | MD-05、SX-30 |
| `lifecycle` | 订单 / 履约 / 售后状态机 | MD-20、SA-20、SX-20 |
| `snapshot` | 下单锁价、促销后行价 | MD-12、SA-12、SX-12 |
| `ownership` / `rbac` / `field-security` | 顾客看自己的单；成本价仅内部 | MD-30、SA-30、SX-31 |
| `audit-log` / `notification` | 状态变更、发货通知 | SX-32；MD/SA 通知模块 |
| `document-flow`（候选） | Checkout→Order；Order→Fulfillment；正向→逆向 | MD-21、SA-21、SX-21 |
| `sequence`（候选） | 订单号 / 发票号 | 电商定论级需求 |
| `multi-company` / 多站点（候选） | Channel / Region / Store + 多仓 | SA-02、MD-03、SX-02 |
| `ledger`（候选；[RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) `draft`） | on_hand / reserved / available / inbound / defective | MD-10、SA-10、SX-10；与 OD-ST/EN-ST **同机制** |

频次与证据编号见各系统清点与 [inventory.md §2](inventory.md)。

---

## 3. 语料已点名、尚未正式入库的强候选

| 候选 | 为何像 Pattern | 证据强度 | 偏前台 / OMS |
|------|----------------|----------|--------------|
| TTL / 时限预占（并入 `ledger`） | 软占用 + 超时或履约后释放；防超卖 | **三方收敛**（MD-11、SA-11；SX 锁定/预占） | 双侧 |
| `order-split`（单据拆分） | 父单→多子单；数量守恒；促销按比例分摊 | SX-22 强；SA 一单多 fulfillment 近亲 | **OMS 核心** |
| `pricing-stack`（促销/计价栈） | 价目表 → 活动 → 券 → 积分 → 运费/税；行上分摊 | MD-13、SA-13；与 ERP 定价栈同缺口 | **前台核心** |
| `sales-channel`（渠道切片） | 同 SKU 在不同 channel 上价格/可售/库存策略不同 | SA-02、MD-03 **双证** | 前台 / 中台 |
| `fulfillment-routing`（分仓路由） | 按仓存、地址、品类选仓或拆履约 | SA-14 策略枚举；SX-23 智能调度 | **OMS** |
| 售后类型封闭词汇（return / refund / exchange / reship） | 逆向单类型可枚举，换货=换入+换出 | SX-24、MD-22、SA 履约/退货 | 双侧 |
| `activity`（跟进） | 客服 / 异常单「下一步行动」 | OMS 弱于 CRM；非主战场 | 偏服务 |

**划界：**

- 头表 `amount_total = Σ line.*` 继续归 Expression × master-detail，**不**升格为 `ledger` 或「自动汇总」。
- Checkout 与 Cart 是否分实体是**建模选择**（Saleor 合一、Medusa 分立），不是新 Pattern。
- Saga / 补偿编排（支付失败释放库存）属 Target 事务语义或 Escape，勿入库为业务 Pattern。

---

## 4. 域内常见、需拆开看的机制

### 4.1 交易前台更突出

| 机制 | 建议归宿 | 说明 |
|------|----------|------|
| Product → Options → Variants | `master-detail` + `lookup` | 库存挂 Variant；不必新造 `product-variant` |
| 价目表 / 数量阶梯价 | `pricing-stack` 或 Expression + lookup | Medusa PriceSet / Price List |
| 优惠券核销库存 | 小 `ledger` 或 Declared Function | 有限量时像库存桶 |
| 游客结账 → 注册后认领 | `ownership` 身份变体（近 OD-35） | Saleor guest checkout 自动关联 |
| 地址簿 + 收货地址快照 | `crud` + `snapshot` | |
| 税务按辖区计算 | Declared Function；结果进 snapshot | |
| 拼团 / 秒杀高并发 | 实现层（锁/队列）；业务上仍是 lifecycle + ledger.reserve | |

### 4.2 自营履约（OMS / WMS）更突出

| 机制 | 建议归宿 | 说明 |
|------|----------|------|
| 多桶库存（实物/可用/锁定/在途/次品） | → `ledger` | ShopeX 五桶与 OD-ST/EN-ST 同构 |
| 预分仓 / 重新分仓 | `fulfillment-routing` 或 Declared Service | 地址变更触发重路由是交互规则 |
| 拆单（仓/品类/冷链/超重） | → `order-split` | 促销分摊是拆单不变量的一部分 |
| 合单 / 憋单 / 拦截发货 | Escape 或 bpf 参数 | 规则重、分析性差 |
| 赠品 / 主赠关系 | Expression + 行类型；或 pricing-stack 参数 | |
| 预售（定金/尾款/库存另池） | lifecycle 多阶段 + ledger 专用桶 | 勿笼统叫「预售 Pattern」 |
| 与 WMS / TMS 异步下发 | Target 集成契约 | OMS 持意图、WMS 持物理 |
| 物流轨迹、清关、预约配送 | Escape / Declared Service | |

### 4.3 电商 ↔ ERP / CRM 交界

| 机制 | 建议归宿 |
|------|----------|
| Quote-to-Cash（B2B）↔ Checkout-to-Cash（B2C） | 同一 `document-flow` 拓扑，入口单据不同 |
| 财务库存 vs 物理库存 vs 前台 ATP | 多套 ledger 视图或集成契约，不是三个 Pattern |
| 平台订单拉取 / 库存回写 | 主数据与集成治理，非业务 Pattern |
| 基础物料 vs 销售物料（组合） | Kernel 关系 + master-detail；SX-05 | 

---

## 5. 纳入优先级（可执行摘要）

| 优先级 | 项 | 动作 |
|--------|-----|------|
| **P0** | `ledger` 电商软事件参数（结账预占、履约扣减、退货分良/次品、TTL 释放） | 核心六元组已在 [RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md) / [`ledger.md`](../docs/patterns/ledger.md)；TTL 等仍见 Pattern `unspecified`；MD/SA/SX 为第三～五证 |
| **P1** | `document-flow` 覆盖 Checkout→Order→Fulfillment / RMA；`order-split` 正交性证明 | 写候选六元组草案 |
| **P1** | `pricing-stack`（与 [erp-crm-patterns](erp-crm-patterns.md) P2 定价栈合并论证） | 先正交性，避免「促销引擎」黑盒入库 |
| **P2** | `sales-channel`、售后类型封闭词汇、`fulfillment-routing` | 组合 / Capability 先行 |
| **暂缓** | 秒杀削峰、推荐、搜索、任意 BI、支付 Saga 补偿编排 | 不符合判据或属 Escape |

权限组合代数仍单列：[RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md)。

---

## 6. 结论

1. 电商 / 自营履约的「常见 Pattern」**大部分已在 POEA 六族**；域差异主要是参数（预占时机、多仓分配策略、逆向单类型），不是新族。
2. 真正还缺、又值得纳入的，集中在：**ledger 电商事件参数、单据链（含拆单）、促销计价栈、渠道切片**。
3. **Medusa + Saleor + ShopeX** 构成「headless 交易引擎 × GraphQL commerce × 国内全渠道 OMS」三角；与既有 ERP 库存对照互补——前两者证明前台预占与渠道，后者证明拆单/售后/五桶库存。

---

## 7. 追溯

| 来源 | 用途 |
|------|------|
| [systems/medusa.md](systems/medusa.md) | headless 模块化交易引擎 |
| [systems/saleor.md](systems/saleor.md) | Channel + Checkout 合一 + allocation |
| [systems/shopex-oms.md](systems/shopex-oms.md) | 国内自营 / 全渠道 OMS |
| [systems/ledger-odoo-erpnext.md](systems/ledger-odoo-erpnext.md) | ledger 主证据（ERP 库存） |
| [erp-crm-patterns.md](erp-crm-patterns.md) | 定价栈 / document-flow 双侧对照 |
| [inventory.md](inventory.md) | 频次表、候选表、Gap |
| [theory/POEA.md](../theory/POEA.md) | 分类学与六元组 |
| Medusa / Saleor 官方文档；ShopeX OMS README | 旁证锚点 |
