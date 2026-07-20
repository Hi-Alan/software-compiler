# Medusa 语料清点

- **样本定位**：开源 headless 电商框架（TypeScript / Node）。业务能力拆成可替换的 Commerce Modules（Product、Pricing、Inventory、Cart、Order、Payment、Fulfillment、Promotion、Sales Channel 等），流程由 Workflows 编排。代表「模块边界清晰的交易引擎」路线，是电商域结构层与库存预占机制的主样本之一。
- **考察范围**：商品与变体、价目/促销、多仓库存与 reservation、Cart→Order、履约、退换货（return/exchange/claim）、Sales Channel；不深挖支付网关实现与 storefront UI。
- **主要证据**：[Architecture](https://docs.medusajs.com/learn/introduction/architecture)、[Commerce Modules 索引](https://docs.medusajs.com/resources/commerce-modules)、[Inventory / Reservations](https://docs.medusajs.com/user-guide/inventory/reservations)、[`reserveInventoryStep`](https://docs.medusajs.com/resources/references/medusa-workflows/steps/reserveInventoryStep)、[Pricing ↔ ProductVariant links](https://docs.medusajs.com/resources/commerce-modules/pricing/links-to-other-modules)、[Admin：创建商品/变体](https://docs.medusajs.com/user-guide/products/create)、[Order `createExchange`](https://docs.medusajs.com/resources/references/order/createExchange)。

引用前缀：`MD-xx`。

## 1. 结构层（实体 / 字段 / 关系）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| MD-01 | 领域按独立 Module 切分：各模块自有数据模型与服务接口，经 Link / Workflow 组合 | Kernel（观察） | 模块化边界 / 扩展机制（近 G1/OD-11） | 与元模型驱动不同：边界在包与接口，不在统一 `ir.model`；对 BM「多模块叠加」讨论有参照价值 |
| MD-02 | Product → Options → Variants；库存与价格挂在 Variant（或 Inventory Item）而非 Product 头 | Pattern | master-detail + lookup | 变体笛卡尔积由选项生成；与 Saleor 同构（SA-03） |
| MD-03 | Sales Channel：商品在指定渠道上架后，前台仅可购该渠道内商品 | Pattern | sales-channel（候选；近 multi-company 维度） | 与 SA-02 Channel **双证** |
| MD-04 | Stock Location：库存按库位/仓地点切片；Variant 可启用 Managed Inventory | Pattern | multi-company / org-scope 的仓维度；ledger 切片键 | 与 SA warehouse、SX 多仓同构 |
| MD-05 | Product Category 层级；Collections 非树聚合 | Pattern | tree（类目）+ lookup/集合（collection） | |
| MD-06 | Cart / Order 头行结构：line items 带 qty、单价、调整项 | Pattern | master-detail | 与 OD-06 / SA-04 同构 |
| MD-07 | Inventory Kit：一 Variant 可映射多 Inventory Item（组合/套装发货） | Pattern / Gap | master-detail 扩展或物料 BOM 近亲 | 与 SX-05「销售物料由基础物料组成」同形；是否升格待正交性 |
| MD-08 | Region / Currency：价格与税上下文按区域 | Kernel + Pattern | Money 复合类型；lookup（币种/区域） | 强化 BIR 需 Money 的证据 |
| MD-09 | Customer / Customer Group；地址簿 | Pattern | crud + ownership | 顾客侧主体 |

## 2. 库存与计价（数据族加压）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| MD-10 | Inventory Item 在 Location 上维护数量；可用量需考虑已预占 | Pattern | ledger（on_hand / reserved / available） | 与 OD-ST / EN-ST / SX-10 同构；**ledger 电商侧证据** |
| MD-11 | 下单时自动创建 Reservation（`reserveInventoryStep`）；履约后移除预占；可手工预占（线下单） | Pattern | ledger 软事件 `reserve` / `unreserve` | Admin 文档明确：预占防止处理中被二次售出；allow_backorder 为参数 |
| MD-12 | 结账时行价锁定进订单（不随后续改价漂移） | Pattern | snapshot | 与 SA-12、报价行锁价同构 |
| MD-13 | Pricing Module：PriceSet 挂 Variant；规则价、价目表、数量阶梯（min/max cart quantity） | Pattern / Expression | pricing-stack（候选）+ Expression（数量区间） | 价格与 Product 模块解耦（Link）；阶梯价是可分析条件的好样本 |
| MD-14 | Promotion Module：折扣/活动，可关联 Cart / Order | Pattern / Escape | pricing-stack 参数；复杂规则 → Escape | 与计价栈合并论证，勿单独造「促销引擎」Pattern |
| MD-15 | track inventory 可关：不管理库存的 Variant 恒视为有货 | Pattern | ledger 参数（tracking=off） | 与 SA `trackInventory` 同构 |

## 3. 流程层（状态 / 单据链 / 逆向）

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| MD-20 | Order 全生命周期（下单→支付→履约→完成/取消）由状态与 Workflow 推进 | Pattern | lifecycle | 状态细节随版本演进；机制为状态机 |
| MD-21 | Cart → 完成结账 → Order；支付、预占、履约分步 Workflow | Pattern | document-flow（候选） | 与 SA Checkout complete、ERP 报价→订单同形 |
| MD-22 | Order 变更类型封闭：return / exchange / claim / edit / transfer | Pattern | lifecycle + document-flow；售后类型词汇 | `createExchange` 含换出商品、difference_due、关联 return |
| MD-23 | Exchange：可附带 return；差额 `difference_due`（商户欠顾客 / 顾客补差 / 零） | Pattern + Expression | document-flow 参数；金额符号语义 → Expression/Kernel Money | 与 SX-24 换入/换出双流近亲 |
| MD-24 | Fulfillment Module：发运与第三方物流 Provider 分离 | Escape（Provider）+ Pattern（履约单） | Declared Service（承运商）；履约实体 → lifecycle / master-detail | Provider 接口是 Escape 正道样本 |
| MD-25 | Payment Module Provider（Stripe 等）：授权/捕获/退款 | Escape | Declared Service / Capability | 业务侧只需交易状态挂钩；实现外置 |
| MD-26 | Workflow 可含补偿步骤（预占失败/支付失败回滚） | Gap / Escape | 事务与补偿语义（近 G2） | 不宜入库为业务 Pattern；记入编排/事务 Gap |

## 4. 权限与协作

| 编号 | 机制/需求 | 归类 | BM 映射 | 备注 |
|------|----------|------|---------|------|
| MD-30 | Admin 角色权限 vs Storefront 顾客仅能操作自己的 Cart/Order | Pattern | rbac + ownership（identity=external） | 与 OD-35 portal 同构 |
| MD-31 | Notification Module：订单事件通知，可接 SendGrid 等 | Pattern + Escape | notification；投递渠道 → Escape | |
| MD-32 | 自定义 Module / API Routes：租户扩展业务实体与逻辑 | Gap / Escape | 运行时/代码扩展（G1 邻域） | headless 的扩展主路径是代码模块，非 Salesforce 式声明字段 |

## 5. 小结（供 inventory 汇总）

- **归类计数（约）**：Kernel 2 / Pattern 18 / Expression 2 / Escape 4 / Gap 2。
- **最有价值的正面证据**：MD-10/11（reservation 作为 ledger 软事件）、MD-03（Sales Channel）、MD-13（PriceSet 与商品解耦）、MD-22（封闭的订单变更类型）。
- **对收敛命题**：未逼出大量新 Pattern；加压在 `ledger` 参数、`pricing-stack`、`sales-channel`、`document-flow`。
- **与 OMS 对照**：Medusa 偏交易引擎与库存意图；拆单/审单/平台拉单等见 [shopex-oms.md](shopex-oms.md)。
