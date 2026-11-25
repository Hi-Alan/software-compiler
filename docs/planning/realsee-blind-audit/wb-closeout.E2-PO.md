# WB closeout E2-PO（PurchaseOrder 及入库）

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** no（WorkBuddy 交回的原文；批次未冻结）

## 1. census（realsee @ f7b6552 实跑）
133 Models ｜ 123 migrations ｜ 30 Policies ｜ 117 `*Request.php` ｜ 75 Controllers ｜ `routes/api.php` 742 行 ｜ 44 `Enum*` 文件 —— 与 §5 锚点逐项相等，diff 0（`census.E2-PO.jsonl` 首行 `type=anchor`）。
census 84 行 = 1 anchor + 1 total + 10 model + 2 policy + 9 request + 61 route；路由行含主站/小程序/无登录三处重复注册，重复行记 `na_reason`、不重复计点（只用首个挂载计点）。
请求类校验键覆盖：StorePurchaseOrderRequest 36/36 ｜ StorePurchaseOrderDetailRequest 13/13 ｜ UpdatePurchaseOrderRequest 34/35（余 1 为 `id`，即路由主键）。

## 2. 点数与权重（§10.1 口径）
203 点 ｜ field 77 ｜ rule 31 ｜ action 28 ｜ permission 27 ｜ relation 16 ｜ constraint 10 ｜ entity 6 ｜ state 6 ｜ presentation 2（权重 0）。
status：ok 200 ｜ blocked 3。权重合计 293；分母内（ok）288；blocked 单列 5。
weight 由 kind 机械取值（entity/field/relation/constraint=1；rule/action/state/permission=2；presentation=0），脚本逐条核对 203/203。
偏离 §6 的「~120 点」：主表 60 列逐列登记 + 两个 Policy 27 个能力逐条 + 61 条路由行，约为估算 1.7 倍；未用合并压分母。

## 3. §4 词汇隔离自检（实跑）
```
$ cd docs/planning/realsee-blind-audit/data
$ grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' requirements.E2-PO.jsonl
（无输出，exit=1）
```

## 4. 结构自检（实跑 python3）
`rows 203 unique_ids True ten_fields True weight_ok True` —— 每行合法 JSON、id 唯一、十字段齐全、weight 与 §10.1 表逐条一致。

## 5. blocked（3 条：同一规则两处实现、业务结果不同）
037 送货单介质：校验要求必填（`StorePurchaseOrderRequest.php:64`）vs 接口为空即回填纸质（`PurchaseOrderController.php:250-252`）。
109 是否收完：等值判定（`DeliveryReceiptService.php:438`）vs 大于等于判定（`PurchaseOrderService.php:1216`）。
114 金额可见性：编辑入口清空（`PurchaseOrderController.php:375-384`）vs 详情入口照常返回（`PurchaseOrderController.php:515-519`）。

## 6. 硬覆盖（PLAN §4 十项）
按派发单映射（AU→1；PD→2/3/5；PT→4；SO→6/7/10；SEC→8/9），本批不承担任何一项，故 10 项均「未覆盖」，原因 = 归属其它批次。
其中 4（多租户）、8（审批门禁）、9（状态与守卫）在 PO 代码里确有实现，已按普通点登记（REQ-PO-009、154、158、175–201），判定与终裁仍归 PT/SEC；合并时请排除 PO 的两个 Policy，避免双计。

## 7. 未登记与边界（明写）
未登记字段：lost_amount、order_qty、logistics_quantity、lost_quantity、standard_weight/volume、packing_quantity、original_variant_id、ulid、invalid_descr —— 原因 = 无写入点或无业务差别，census 与对应点内已注明。
发货/装箱、销货单、收款单、付款单属 E2-SO，本批只取到货单及其累计关系；未读禁读路径，未跑 scc，未 commit。
3 条 blocked 未择一，未写 amendments。
