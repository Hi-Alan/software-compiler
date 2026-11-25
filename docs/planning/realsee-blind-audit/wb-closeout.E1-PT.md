# E1-PT 抽取交回

> **Doc-status:** snapshot
> **As-of:** 2026-11-24
> **Authority:** no（WorkBuddy 交回的原文；批次未冻结）

## Census（realsee f7b6552）
全局锚点差 0：133 Models｜123 migrations｜30 Policies｜117 Request｜75 Controllers｜api.php 742 行｜44 Enum。
`census.E1-PT.jsonl` 98 行：model 10（2 na）｜policy 5（4 文件 + 1 无文件）｜request 12（2 na）｜route 63｜enum 1｜anchor 7。
na：PartnerLevelPrice 无路由；Customer 仅 create-tenant；两份 PartnerLevelPrice 请求无路由；TenantCredit 无权限规则文件。

## 点数与权重
255 条：field 77｜action 63｜rule 54｜permission 25｜relation 13｜constraint 12｜entity 8｜presentation 3。
权重 394；进分母 381；blocked 10 条单列，权重 13。
点数高于批次表估算 ~120：按 §5 逐路由动作、逐字段机械计数，后台/移动端/免登录三套路由面分别登记。

## §4 自检（实跑）
命令：`grep -nE 'CapIR|BIR|presentation\.x6|document_flow|master-detail|audit-log|field_rules|usable_in|PRES-[0-9]|KERN-[0-9]|RFC-00|column_types|cel_types' requirements.E1-PT.jsonl`
输出：零命中（exit 1）。
intent/assertion 另查 Eloquent/BelongsTo/FormRequest/Bouncer/migration/Route::/blade/TDesign/Policy：0 命中。

## 结构自检（python3 实跑）
255 行合法 JSON；id 唯一 255/255；十字段齐全；weight 与 §10.1 表一致；错误 0。

## Blocked（10 条，权重 13，不进分母）
REQ-PT-011/012/013：伙伴名称/全称/备注校验 255 与列宽 20/120/250 不一致。
REQ-PT-024/025/026：租户名称/全称/备注校验 255 与列宽 20/120/250 不一致。
REQ-PT-076：联系人有效标志默认值，实体 1 与数据表 0 不一致。
REQ-PT-109：伙伴类型判定，筛选读多值数组，单条判断读不存在的单数字段。
REQ-PT-135：授信修改执行新增查重，自身被当重复；实体另有修改查重未被调用。
REQ-PT-137：授信金额保存按原值、列表显示除以 100，两处单位不一致。

## 硬覆盖与异常
PLAN §4 硬项 4（tenant_id 分区）覆盖：REQ-PT-009/046/056/077/110/111/143/150；本批其余硬项不适用。
已登记非 blocked 异常：两处下拉控制器无方法（160/203/210）；partner-bank/tenant-credit 路由不在登录组（204-215）；partner-bank 下拉按不存在的 serial 排序（143/191）；联系人创建引用未定义的 CREATE 能力（162/237）。
未覆盖硬项：无。
数据文件：`data/requirements.E1-PT.jsonl`、`data/census.E1-PT.jsonl`。
