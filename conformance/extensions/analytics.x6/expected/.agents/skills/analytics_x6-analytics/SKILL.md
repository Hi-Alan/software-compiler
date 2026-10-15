---
name: analytics_x6-analytics
description: 为 analytics_x6 编写 analysis.yaml 分析查询（统计、分布、排行、时间窗口对比）。写 spec 前先按 subject 读 catalog.json，只引用其中列出的字段与闭集取值；不要写 SQL。
---

# analytics_x6 分析查询（analysis.yaml）

## 这份 skill 是什么

`analysis.yaml` 是**会话级查询 spec**：由 `scc analytics` 在编译期编译成
`sql/*.sql`、`analytics.json`（下游消费契约）和 `catalog.json`。编译器**不执行**
查询，也不发射 UI 事件；执行是部署侧运行时的事，不是写 spec 时的步骤。

## 字段与词汇的权威来源是 catalog.json（按 subject 取）

本文件**故意不列字段表**：字段可见性随调用主体（subject）而变，而这份 skill 每个
应用只有一份。请读取编译产物 `catalog.json`：

- `fields` —— **当前 subject 可读**的字段（实体 / 字段 / 类型 / 引用目标 / 枚举 / 授权依据）。
  **未列出的实体或字段一律不可用**，不要按猜测写名字。
- `spec_vocabulary` —— 下方「闭集词汇」的权威取值；两者同源，冲突时以 `catalog.json` 为准。
- `metrics` —— 该应用自身的 reporting 指标投影，用来对齐看板口径
  （**不是** analysis.yaml 的键名）。

顺序：**先按 subject 读 `catalog.json`，再写 spec。**

## 禁止

- 不要写、不要执行 SQL，也不要假设数据库的表名或列名。
- 不要引用 `catalog.json` 中未列出的实体或字段。
- 不要编造闭集外的取值（agg / period / filter op / order 等）。
- 不要从界面（UI）反推可用字段；可用字段只以 `catalog.json` 为准。

## 闭集词汇（与 `catalog.json` 的 `spec_vocabulary` 同源）

- version: `0.1`
- agg: `avg` `count` `count_distinct` `max` `median` `min` `sum`
- period: `all` `day` `month` `week` `year`
- range_kind: "" `calendar` `rolling`
- bucket: `day` `month` `quarter` `week` `year`
- filter_op: `equals` `greater_than` `is_empty` `is_false` `is_not_empty` `is_true` `less_than` `not_equals` `one_of`
- order: `value_asc` `value_desc` `key_asc` `key_desc`
- compare_kind: `previous` `year_ago`
- require_link_kind: `within_days_before_close`
- numeric_field_types: `bigint` `decimal` `integer` `money` `quantity`
- temporal_field_types: `date` `datetime`
- system_date_fields: `created_at` `updated_at`
- max_via_depth: 4

## analysis.yaml 结构（摘要）

- 顶层键只有 `version` / `app` / `queries`；`app` 必须是 `analytics_x6`。
- query 键：`id`、`entity`（必填）；`label`、`date_field`、`window`、`dimensions`、
  `measures`、`requires`、`order`、`limit`、`compare`（可选）。
- 取值一律来自上表闭集；实体名与字段名一律来自 `catalog.json`。
