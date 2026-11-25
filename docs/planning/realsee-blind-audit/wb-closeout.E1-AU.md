# closeout E1-AU（AutoCodeRule/AutoCodeExpr + 单据号使用点）

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** no（WorkBuddy 交回的原文；本头部由 lead 为通过文档校验而加，正文未改；批次未冻结）

## 1. census（realsee @ f7b6552 实跑）
133 Models ｜ 123 migrations ｜ 30 Policies ｜ 117 `*Request.php` ｜ 75 Controllers ｜ `routes/api.php` 742 行 ｜ 44 `Enum*` 文件 —— 与 §5 锚点一致，diff 0（census 首行 `type=anchor` 记 expected/actual）。
命令：`ls app/Models/*.php|wc -l`、`ls database/migrations/*.php|wc -l`、`ls app/Policies`、`find app -name '*Request.php'`、`ls app/Http/Controllers/**/*.php`、`wc -l routes/api.php`、`find app -name 'Enum*.php'`（44 含 `EnumOptionPickController.php`）。
`census.E1-AU.jsonl` 35 行 = 1 anchor + 1 total + 13 model + 2 policy + 4 request + 14 route。

## 2. 点数
63 点，权重合计 90（权重 0 仅 2 条纯界面管道点，按 §3 记 infra 不计分母）。
kind：action 21 ｜ field 17 ｜ rule 14 ｜ constraint 6 ｜ permission 3 ｜ entity 2。status：ok 38 ｜ blocked 25。
权重口径：按 PLAN §3 六类锚点机械取值——校验键/结构约束/字段=1；Policy 方法/状态字段/路由动作/行为规则=2；infra=0，无自定。

## 3. §4 词汇隔离自检（实跑）
```
$ grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' docs/planning/realsee-blind-audit/data/requirements.E1-AU.jsonl
（无输出，exit=1）
```

## 4. 结构自检（实跑）
`rows 63 ids_unique True fields_ok True`（十字段齐全、id 唯一、每行合法 JSON）。

## 5. blocked 清单（25 条，均并列两处，未择一）
长度双口径 003(name 20/255)、004(full_name 120/255)｜归属公司 005(新建覆盖/修改可改)｜废弃列 009(part_autoinc 被校验但列注释且不可赋值)｜有效标志 014(1-2/0-1/初始0)｜发货单 PO 031(注入属性/表无列)｜停用规则 032(有列无过滤)｜多规则 033(无唯一约束+取首条)｜定位键 034(查 `_`/列默认空串且不可赋值)｜重置 035(查不存在列且无入口)｜下拉 036、042(路由有/控制器无/服务未接)｜规则新增 038(控制器要权限/请求类授权恒否)｜序号增改 044、046(普通请求取已校验数据)｜序号删除 047(标记删除/唯一键不区分)｜权限 049(删除不检查、无策略文件)、050(仅清单检查)｜取号时点 056(收款单两处)、057(发货单两处含死方法)｜销货单号 058(派生/提交值/不设号)｜公司编码 060(全局唯一/按公司计数)｜前缀解析 061(截两位/字符集裁剪)｜单号唯一 062(查询查重/无约束)｜原子性 063(无事务/同事务)。

## 6. 硬覆盖
PLAN §4 第 1 项「自动单号」已覆盖：REQ-AU-023～035（定位/回退/常量/初始按年规则/首值递增/拼接/变量/租户编码/停用/多规则/重置）、051～058（询价、报价、订货、复制、付款、收款、发货、销货 8 个使用点）、060～063（唯一性与原子性）。无未覆盖硬项。
