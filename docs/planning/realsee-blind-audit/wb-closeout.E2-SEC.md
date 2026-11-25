# closeout E2-SEC（30 Policy + 授权用法 + 状态门禁）

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** no（WorkBuddy 交回的原文；批次未冻结）

## 1. census（realsee @ f7b6552 实跑，未改动数据源）
133 Models｜123 migrations｜30 Policies｜117 Requests｜75 Controllers｜api.php 742 行｜44 Enum —— diff 0（census.E2-SEC.jsonl 首行 anchor）。
census.E2-SEC.jsonl 97 行 = 1 anchor + 1 total + 30 policy + 29 model + 11 request + 25 route。

## 2. 点数与权重（§10.1 口径）
291 点｜permission 222｜rule 29｜action 25｜state 8｜relation 7。
status：ok 276｜blocked 15。权重合计 575；分母内（ok）545；blocked 单列 30。
说明：30 个策略声明 214 个能力，另有 8 个只写判定未声明能力的死配置；按 §5 逐能力登记，故高于批次预估 ~100，未合并。

## 3. §4 词汇隔离自检（实跑）
$ grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' requirements.E2-SEC.jsonl
（无输出，exit=1）
另查 intent/assertion 中 Policy/Enum/Bouncer/FormRequest 等框架词：零命中。

## 4. 结构自检（实跑）
rows 291｜badjson 0｜ids_unique True｜fields_ok True｜weight_ok True。
weight 按 kind 机械取值（permission/rule/state/action=2，relation=1）；291/291 与 §10.1 表一致。

## 5. blocked 清单（15 条，均并列两处行号）
请求授权阻断 10（其中 3 条仅部分入口恒拒绝）：销货单创建/编辑、发货单创建、收货单创建、付款单创建/编辑、收款单创建/编辑、收款明细创建/编辑。
入口手写门禁与声明条件不同 4：销货单报价、销货单可装箱、订货单代理商审批、付款单提交送审。
结算价权限名不一致 1：订货单查看结算价（策略能力 vs 旧字符串权限）。

## 6. 硬覆盖
#8 审批运行时门禁：已覆盖（状态门禁 + 25 条状态/审批/授权动作）；「步骤路由」未覆盖，原因：realsee 无多级审批步骤模型或步骤路由，只有单据状态字段与单步审批动作。
#9 lifecycle 状态守卫：已覆盖（52 个带条件能力 + 8 个状态 + 13 条横切规则）；realsee 无独立字段级规则表，等价物是能力上的状态条件。

## 7. 落点
data/requirements.E2-SEC.jsonl（291 行）｜data/census.E2-SEC.jsonl（97 行）｜本文件。未改代码/模板/规范/registry，未 commit。
