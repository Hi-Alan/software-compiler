# closeout E1-AU（AutoCodeRule/AutoCodeExpr + 单据号使用点）

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** no（WorkBuddy 交回的原文，含一次按 EXTRACT-STANDARD §10.1 的订正；本头部由 lead 加；2026-11-24 机械复核通过，10% 独立复判未做，因此尚未达到 EXTRACT-STANDARD §8 的全部冻结条件）

## 1. census（realsee @ f7b6552 实跑，本次未动）
133 Models ｜ 123 migrations ｜ 30 Policies ｜ 117 `*Request.php` ｜ 75 Controllers ｜ `routes/api.php` 742 行 ｜ 44 `Enum*` 文件 —— 与 §5 锚点一致，diff 0（`census.E1-AU.jsonl` 首行 `type=anchor`）。
`census.E1-AU.jsonl` 35 行 = 1 anchor + 1 total + 13 model + 2 policy + 4 request + 14 route。

## 2. 点数与权重（§10.1 口径）
63 点 ｜ action 21 ｜ field 17 ｜ rule 14 ｜ constraint 6 ｜ permission 3 ｜ entity 2。
status：ok 55 ｜ blocked 8。权重合计 101；分母内（ok）90；blocked 单列 11。
weight 一律由 kind 机械取值（entity/field/constraint=1，rule/action/permission=2），脚本核对 63/63 与 §10.1 表一致。

## 3. §4 词汇隔离自检（实跑）
```
$ grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' docs/planning/realsee-blind-audit/data/requirements.E1-AU.jsonl
（无输出，exit=1）
```

## 4. 结构自检（实跑）
`rows 63 ids_same True fields_ok True weight_ok True`：63 行、每行合法 JSON、id 集合与订正前完全相同、十字段齐全、weight 与 §10.1 表逐条一致。

## 5. blocked 清单（8 条，均为同一规则两处实现且业务结果不同）
003(name 校验 255/列宽 20)、004(full_name 校验 255/列宽 120)、005(新建强制归属公司/修改可改)、014(枚举 1-2/校验 0-1/入库改写 2/初始 0)、038(控制器要权限/请求类授权恒否)、058(派生并查重/采用提交值/不设号)、061(判前缀截两位/按字符集裁剪)、063(询价单无事务/付款单同事务)。

## 6. 本次订正
权重改动 7 条：014(2→1)；036、037、039、042、043、045(0→2，均为列表/详情/下拉只读路由)。
blocked→ok 17 条：009、031、032、033、034、035、036、042、044、046、047、049、050、056、057、060、062；逐条回到 source 行号核对后，把 assertion 改写成代码实际表现出的单一事实（校验了不落库、有列无过滤、缺唯一约束、无调用方的死代码、缺权限检查、写入不存在的列、删除标记不受唯一键豁免、公司表无分组列故计数键恒为 0 等）。
