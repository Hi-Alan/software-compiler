# Saleor 语料清点

- **样本定位**：开源 GraphQL commerce（Python / Django）。以 **Channel** 为价格、可售、库存与支付上下文的一等切片；**Checkout 与 Cart 合一**；结账完成时做库存 allocation，履约可拆多 Fulfillment。代表「渠道驱动 + 声明式 GraphQL API」的电商平台样本。
- **考察范围**：Channel、Product/Variant、Checkout→Order、Stock Allocation / Reservation、Fulfillment、权限（checkout ID 可见性）、退货与库存回补；不深挖 App 插件实现细节。
- **主要证据**：[Checkout overview](https://docs.saleor.io/developer/checkout/overview)、[Checkout lifecycle](https://docs.saleor.io/developer/checkout/lifecycle)、[Stock allocation](https://docs.saleor.io/developer/stock/stock-allocation)、[Order overview](https://docs.saleor.io/developer/order/overview)、[Order fulfillment](https://docs.saleor.io/developer/order/order-fulfillment)。

引用前缀：`SA-xx`。

## 1. 结构层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SA-01 | 核心对象：Product / ProductVariant / Checkout(+Lines) / Order / Fulfillment / Warehouse / Stock / Channel / Transaction | Kernel | Entity 清单（commerce BM 参考规模） | 成熟 headless commerce 核心实体量级锚点 |
| SA-02 | Channel：币种与配置上下文；决定可售商品、支付网关、配送方式、折扣、仓分配策略；Checkout 创建时绑定且不可改 | Pattern | sales-channel / multi-company（候选） | 与 MD-03 **双证**；「创建时钉死上下文」是强不变量 |
| SA-03 | ProductVariant；`trackInventory` 开关控制是否走库存账 | Pattern | master-detail；ledger 参数 | 与 MD-02/15 同构 |
| SA-04 | Checkout Line / Order Line：按 variant 分行，带数量与金额 | Pattern | master-detail | |
| SA-05 | Warehouse ↔ Channel 关联；Stock = Variant@Warehouse 数量 | Pattern | ledger 切片键（仓 × SKU） | 与 MD-04、SX-02 同构 |
| SA-06 | **无独立 Cart 实体**：Cart 与 Checkout 同一对象，共享折扣/税/运费估算能力 | Kernel（建模指南） | 实体边界选择，非新 Pattern | 证明「购物车」不是普适实体；BM 指南应允许合一或分立 |
| SA-07 | Collection Point（自提点）与 Shipping Method 同属 Delivery Methods | Pattern | lookup + lifecycle 配送选项 | 本地仓自提约束 allocation 仅本仓（见 SA-14） |
| SA-08 | 订单归属 Channel；草稿单可由员工代客下单 | Pattern | ownership + rbac（staff） | |

## 2. 库存与结账（数据 / 流程交界）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SA-10 | Stock + Allocation：结账完成时对 trackInventory 的行创建 allocation；多仓不足则拆多条 allocation | Pattern | ledger（reserved/allocated）；fulfillment-routing 近亲 | 与 MD-11、OD-ST reserve **同构**；文档术语 allocation ≈ 软占用 |
| SA-11 | Reservation：结账过程中可保留库存；完成前他单可能抢光 → InsufficientStock | Pattern | ledger `reserve` + 竞态不变量 | Checkout lifecycle 文档明确竞争条件 |
| SA-12 | 订单记录成交价、地址、配送意图；后续目录改价不影响已成单 | Pattern | snapshot | |
| SA-13 | 折扣 / Voucher / Channel 级促销在 Checkout 上计算后落入订单 | Pattern / Escape | pricing-stack（候选） | 与 MD-13/14 同缺口 |
| SA-14 | Channel allocation strategy：`PRIORITIZE_SORTING_ORDER`（按仓排序）或 `PRIORITIZE_HIGH_STOCK`（最多库存仓优先）；不足则跨仓继续分 | Pattern / Expression | fulfillment-routing（候选）；策略枚举可作参数 | **分仓策略参数化的清晰生产样本**；本地自提禁止跨仓 |
| SA-15 | `trackInventory=false`：不创建 allocation、履约不改库存 | Pattern | ledger 参数 | 与 MD-15 同构 |
| SA-16 | 未完成 Checkout 按规则自动删除（匿名/有邮箱不同 TTL） | Gap / Pattern | 时间触发清理（近 G4）；或 soft-delete/TTL 参数 | 与购物车过期、OMS 预占 TTL 同形 |

## 3. 流程层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SA-20 | Order 状态：unconfirmed / unfulfilled / partially fulfilled / fulfilled / returned / cancelled 等 | Pattern | lifecycle | Channel 设置可自动确认新单、允许未支付成单 |
| SA-21 | Checkout Completion → 创建 Order（可处理支付与库存保留） | Pattern | document-flow | 与 MD-21 同构；可从旧 Order 再开 Checkout（再买一单） |
| SA-22 | 一 Order 多 Fulfillment：按行与仓拆分发运；履约时减库存并释放 allocation | Pattern | document-flow 一对多；近 order-split | 与 SX-22 拆单同形但粒度在履约层 |
| SA-23 | 取消履约可恢复库存与 allocation；退货需人工审后再决定是否回库（设计如此） | Pattern | ledger `reverse` / `unreserve`；lifecycle 守卫 | 质检后再入可用——与 SX-10 良/次品分流同问题域 |
| SA-24 | Transaction：支付状态对象，与 Order 生命周期部分解耦 | Escape + Pattern | Capability（网关）；lifecycle（交易状态） | 与 MD-25 同构 |
| SA-25 | Channel/Shop 级开关：自动确认订单、允许未支付订单、履约是否需审批、未支付可否履约 | Pattern | lifecycle / approval 参数 | 履约审批近 approval 轻量形态 |
| SA-26 | 游客结账：完成后按邮箱关联已有用户；事后注册可认领历史单 | Pattern | ownership 认领/合并变体 | 与 PD-09 合并弱相关；身份绑定规则可声明 |

## 4. 权限层

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| SA-30 | Checkout 以 UUID 标识：知 ID 即可改公开字段；用户身份、支付交易、私有 metadata 需 owner 或 staff 权限 | Pattern / Gap | ownership + 能力分级；「持密即可访问」是安全模型变体 | 与传统 session-owner 不同，记入权限组合讨论 |
| SA-31 | Staff/App 权限位：`MANAGE_CHECKOUTS`、`HANDLE_PAYMENTS` 等动作级 | Pattern | rbac（可扩展动作词汇） | 与 PD-34、OD-30 同构 |
| SA-32 | 报表/后台查询须尊重对象权限（惯例） | Pattern | dashboard × 权限不变量 | 与 PD-35 同精神 |

## 5. 小结（供 inventory 汇总）

- **归类计数（约）**：Kernel 2 / Pattern 20 / Expression 1 / Escape 2 / Gap 2。
- **最有价值的正面证据**：SA-02（Channel 钉死上下文）、SA-06（Cart=Checkout 建模指南）、SA-10/14（allocation + 策略枚举）、SA-22（一单多履约）。
- **独有贡献**：持 Checkout ID 的公开/私有字段分级（SA-30）；allocation strategy 封闭枚举（SA-14）。
- **对收敛命题**：强化 `ledger`、`sales-channel`、`document-flow`；`order-split` 在履约层已有近亲，完整父单拆子单见 ShopeX。
