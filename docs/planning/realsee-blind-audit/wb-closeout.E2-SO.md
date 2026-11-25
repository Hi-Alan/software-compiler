# closeout E2-SO（Quotation → SalesOrder → DeliveryOrder(Box/Sku) → Receipt(Detail)）

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** no（WorkBuddy 交回的原文；批次未冻结）

## 1. census（realsee @ f7b6552 实跑）
133 Models ｜ 123 migrations ｜ 30 Policies ｜ 117 `*Request.php` ｜ 75 Controllers ｜ `routes/api.php` 742 行 ｜ 44 `Enum*` 文件 —— 与 §5 锚点一致，diff 0（`census.E2-SO.jsonl` 首行 `type=anchor`）。
`census.E2-SO.jsonl` 94 行 = 1 anchor + 1 total + 8 model + 5 policy + 16 request + 63 route。
同一动作多处路由（482/483 与 628/629 等）按一个动作计，`route_lines` 并列；无实现方法的 `options`/`confirmReceive` 也逐个登记。
`doc/product-model.d2`、`doc/tbl-define.d2`、`doc/需求.md` 只含产品域，无本批实体，未提供交叉校验。

## 2. 点数与权重（§10.1 口径）
278 点 ｜ field 101 ｜ action 63 ｜ rule 37 ｜ permission 25 ｜ state 18 ｜ relation 16 ｜ constraint 10 ｜ entity 8。
status：ok 266 ｜ blocked 12。权重合计 421；分母内（ok）402；blocked 单列 19。
weight 一律由 kind 机械取值（entity/field/relation/constraint=1；rule/action/state/permission=2），脚本核对 278/278 与 §10.1 表一致。

## 3. §4 词汇隔离自检（实跑）
```
$ grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' requirements.E2-SO.jsonl
（无输出，exit=1）
```
intent/assertion 另查 Eloquent/BelongsTo/hasMany/FormRequest/blade/TDesign/Controller/Policy/enum/JSON 等框架词，命中 0。

## 4. 结构自检（实跑）
`rows 278 ids_unique True fields_exact_set True weight_ok True`：每行合法 JSON、id 连续唯一、十字段齐全、weight 逐条一致。

## 5. blocked 清单（12 条，均并列两处，不择一）
004/018/036/062：表名 `m_DeliveryOrderSku`(:12) vs `c_delivery_order_sku`(:232)；报价默认类型 1(:161) vs 列表/审批只认 11(:55、Policy:195)；送货单类型 `in:1,2`(StoreQuotation:62) vs 任意整数(StoreSalesOrder:62)；装箱箱型小数列(:269-272) vs 配件箱体整数列(:243)。
092/190：收款单状态三处口径（建表:80 / 模型:52 / 文案:177）；删除销货单权限（Policy:190-192）vs 入口执行查看权限（Controller:348）。
209：确认到款门禁（ReceiptPolicy:114-116 状态待确认）vs（ReceiptDetailPolicy:102-104 支付人非空），入口用前者（ReceiptDetailController:236）。
210–214：五个新建/更新请求入口授权恒否 vs 业务入口按能力判定（销货单、发货单、到货单、收款单、收款明细各一处）。

## 6. 硬覆盖（PLAN §4）
6 已覆盖：Box/Sku 实体、字段、关系、装箱汇总/整箱尾箱/回滚规则、7 个 Box 路由 + 6 个 Sku 路由。
7 已覆盖：ReceiptDetail 实体、6 个字段点、收款确认/驳回/余额/幂等规则、7 个路由。
10 已覆盖：customer/distributor/purchaser/supplier/project/shop 六角色各有字段点与关系点，规则明确互不替代。
1/2/3/4/5/8/9 属 E1-AU/E1-PD/E1-PT/E2-SEC，本批未覆盖（非本批范围）。
## 7. 未覆盖硬项
无。边界：DeliveryAddress、PackingBox、CommonOrder 的独立路由与实体不属 E2-SO 范围，未登记；CommonOrder 只作为报价单创建规则的上游被引用。
