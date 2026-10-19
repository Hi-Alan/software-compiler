---
audit: rfc-audit-2026-10-18
rfc: RFC-0015
title: "RFC-0015: Field Type System (decimal / money / quantity / address)"
status_in_index: accepted
verdict: pass-with-gaps
scores: {D1: 3, D2: 3, D3: 2, D4: 2, D5: 2, D6: 3}
blocking_gaps: []
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/odoo.md, corpus/systems/dolibarr.md, corpus/systems/pipedrive.md, corpus/systems/servicenow.md, corpus/systems/erpnext.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/shopex-oms.md, corpus/systems/workday.md, corpus/systems/infor-epicor.md]
spec_checked: [spec/02-kernel.md#2.4, spec/level-2-profile.md#8, spec/appendix-b-open-decisions.md, spec/07-conformance.md]
cross_cutting_claims:
  - with: RFC-0017
    topic: money/quantity 的物理存储与 scale 缺省
    this_rfc_says: "`money` → `<name> decimal(19, scale)` + `_currency char(3)`，`scale` 缺省 2（`docs/rfcs/RFC-0015-field-type-system.md:22-23`）"
    other_says: "RFC-0017:27,398-399,280 合并口径：`money`/`quantity` 物理存储改为 `Type: \"bigint\"`，scale 缺省取币种/单位表（原文分述 money 与 quantity）"
    kind: duplicate-definition
  - with: spec/02-kernel.md
    topic: FieldType 参数表的唯一真值
    this_rfc_says: "RFC §1 类型表整份复述参数与物理列（`docs/rfcs/RFC-0015-field-type-system.md:19-24`）"
    other_says: "spec §2.4 表为现行法律且已含 0.4 修订（`spec/02-kernel.md:81-84`）；台账自认「双源，待收口」（`docs/rfcs/README.md:46,65`）"
    kind: duplicate-definition
  - with: RFC-0023
    topic: 物理列类型声明权归属（kernel 定死 vs target 声明）
    this_rfc_says: "decimal(19,s)/char(3)/varchar(16) 由 Kernel 类型定义固定（`docs/rfcs/RFC-0015-field-type-system.md:21-24`）"
    other_says: "「**物理列类型由 target 声明**（D4）」（`docs/rfcs/RFC-0023-bir-temporal-types.md:47`；`spec/02-kernel.md:85`）"
    kind: boundary-overlap
  - with: docs/rfcs/README.md
    topic: RFC-0017 的修订范围
    this_rfc_says: "台账记「quantity 由 0017 修订」（`docs/rfcs/README.md:31,65`；任务书同此口径）"
    other_says: "RFC-0017 同时改 `money` 存储与 scale 缺省（`docs/rfcs/RFC-0017-unit-conversion.md:295-299,398`），修订范围不止 quantity"
    kind: terminology-drift
  - with: spec/02-kernel.md
    topic: '`integer` 状态的表述差异（非硬冲突）'
    this_rfc_says: "「0.3 是 0.2 的超集。`string`/`integer`/…不受影响」（`docs/rfcs/RFC-0015-field-type-system.md:132`，未声称 Specified）"
    other_says: "§2.4 表中 `integer`/`boolean` 仍标 **Unspecified**（`spec/02-kernel.md:88-89`）；profile §1 把 integer 列为 0.4 候选（`spec/level-2-profile.md:20`）"
    kind: terminology-drift
  - with: patterns/registry/validation.yaml
    topic: RFC 编号归属（字段校验域）
    this_rfc_says: "本 RFC 是 docs/rfcs 索引内的 RFC-0015（`docs/rfcs/README.md:29`）"
    other_says: "`patterns/registry/validation.yaml:19` 指向 `docs/rfcs/RFC-0017-validation-pattern.md`、`patterns/registry/attachment.yaml:17` 指向 `docs/rfcs/RFC-0015-attachment-pattern.md`——两文件均不存在，且单号与 field-type-system/unit-conversion 争用"
    kind: duplicate-definition
  - with: docs/patterns/field-security.md
    topic: 复合类型与 mask/storage 的交互
    this_rfc_says: "RFC 未着一字说明 mask/加密/导出对卫星列的适用（全文无 field-security 交互条款）"
    other_says: "示例直接对 `type: money` 字段配 readable_by/mask（`docs/patterns/field-security.md:199-201,369-378`），未定义 `_currency` 卫星列行为"
    kind: boundary-overlap
  - with: RFC-0007
    topic: Kernel FieldType 语法扩张路线
    this_rfc_says: "「本 RFC 走**第一类类型**路线：直接在 BIR Kernel `FieldType` 中声明」（`docs/rfcs/RFC-0015-field-type-system.md:36`）"
    other_says: "`FieldType += localized_string` 同样直接扩法（`docs/rfcs/RFC-0007-i18n-localization.md:61,145`）；两 RFC 均未定义类型词条的准入次序或注册契约"
    kind: boundary-overlap
owner_escalations:
  - "收口时点：RFC-0015 无 §6 规范草案节，§1/§4 以表格复述 spec 内容（GAP-0015-1）；spec/08 §4.2 的 implemented 门槛要求 RFC MUST NOT 再作与 spec 并列的第二份现行法律、Normative Text SHOULD 改 Informative 指针，但台账仍标「双源，待收口」（docs/rfcs/README.md:46,65）。收口批是否派、由谁收，需 owner 排期，审查方不自决。"
  - "物理列声明权原则统一：本 RFC+RFC-0017 走「kernel/profile 定死存储」，RFC-0023 走「target 声明」。两条路线并存会让后续每种新类型都要重选边，需 owner 定唯一原则。"
  - "台账事实修正：README:31「仅修订 quantity 分支」与 RFC-0017 实际修订范围（含 money）不符；台账属决策记录，改动需 owner 确认。"
  - "不推翻裁定，只提风险：RFC-0017:493 汇率不进编译器、RFC-0023 D9 duration 推迟均为已裁定项；但裁定未给「快照汇率/时间跨度」留声明落点，相关场景将长期落在 string+旁路（见 GAP-0015-7）。"
evidence_confidence: high
verified: {by: verify-g8, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 30, corrected: 10, verdict_changed: false}
---

# RFC-0015 审查报告

## 1. 一句话结论

四个类型对 quote-to-cash 主路径（金额/数量/地址定稿级需求）够用，但：**类型词表停在六方交集的极小子集**（percent、phone/email、text、set、daterange、geolocation 均无落点，且被引用的 DL-07/SF-02/SN-02/PD-06 证据本身就列了这些类型）；**RFC 与 spec/profile 双源未收口**（profile 已按版本定死：0.3 `decimal`、0.4 `bigint`，RFC §1 仍停在 0.3 且未标注 0.4；README 台账还漏记 money 被 0017 修订）；**字段类型没有受控扩展点**，每个新类型都要改 Kernel 语法。双源收口与台账修正（GAP-0015-1）非阻断但应先做，其余按 0.4/0.5 批次排。

## 2. 常用需求走一遍

（以下 DSL 为**示意**，语法以 `spec/02-kernel.md` §2.3/§2.4 为准。）

**场景 A：采购单行「单价（组织币种）」** — `examples/procurement/business.ir.yaml:100` 实际写法：

```yaml
- { name: unit_price, type: money, currency: CNY, scale: 2, required: true, label: 单价 }
```

顺畅。别扭在 `currency` 必填且逐字段重复——Salesforce 的现实是组织级常量（SF-02，`corpus/systems/salesforce.md:12`），RFC 无「应用级缺省币种」，同文档每个 money 字段重复 4 个参数（→ GAP-0015-5）。另注：`examples/quote-to-cash/business.model.yaml:135,155` 写了 `type: money` 而**没有 currency**，但该文件是 BIR 0.2 的 BM 语义参考、文件头注明「编译器不加载」，0.2 文档本就会被 `PROC-001` 版本门拒绝，**不构成对 KERN-009 的反例**，只说明参考文档未随 0.3 更新。

**场景 B：报价单「总额 = Σ 行小计」** — 想要：

```yaml
- { name: amount_total, type: money, currency: CNY, computed: "sum(lines.price_subtotal)" }
```

写不出来：v1 对 4 新类型禁止 `computed`（`docs/rfcs/RFC-0015-field-type-system.md:69,133,181`，`EXPR-TYPE-001`）。而「金额自动累计」恰是本域第一高频需求——OD-09a 明说「聚合必须进 Expression，否则主从模式残废」（`corpus/systems/odoo.md:20`），DL-07 的 `total` 自动计算是证据原文（`corpus/systems/dolibarr.md:17`）。现状只能逃逸到 declared function 或等 RFC-0021（draft）。→ GAP-0015-4。

**场景 C：客户「地址 + 手机号」** —

```yaml
- { name: address, type: address, required: true }        # 顺畅：6 子字段，仅 line1 继承 required（:119）
- { name: phone,   type: string }                          # 别扭：无 Phone 语义
```

手机号校验要再挂 `validation` pattern 的 `format_pattern`（`patterns/registry/validation.yaml:297-302` 已有 E.164 示例），脱敏再挂 field-security `mask`（`docs/patterns/field-security.md:93-96`）。三层能拼出来，但 RFC-0015 没有任何「业务语义 string 类型 → 类型/校验/脱敏路由表」的协调说明，SF-02 把 Phone/Email 列为标准类型（`corpus/systems/salesforce.md:12`）。→ GAP-0015-7。

## 3. 个性化需求走一遍

**偏门机制 1：Dolibarr 多币种五字段组（DL-07，`corpus/systems/dolibarr.md:17`）** — 每张单据表带 `multicurrency_code / _tx / _total_ht / _tva / _ttc`（金额+币种+时点汇率+不含税+税额+含税）。按本 RFC：`money` 的币种是字段常量（`docs/rfcs/RFC-0015-field-type-system.md:180`），逐行币种要走「decimal + enum 基元组合」（`:134`），但组合后**金额与币种的成对不变量**（同填同空）无法声明——`cross_field_dependency` 规则在未吸收的 validation pattern 里（`patterns/registry/validation.yaml:108-109`，`normative_status: level-2-proposed`），且通用复合类型（备选 A）被明文拒绝「超出 0.3 增量范围」（`:79-81`）。结论：**五字段组的逐行币种与成对不变量无受控落点**（固定币种 + 独立字段的静态拆法可表达，故非整体不可表达），同语义将再次「几十张表复制粘贴」——这正是 DL-07 归类为 Gap 的原始问题，本 RFC 只解掉了其中「组织币种固定」的一半。汇率快照字段按裁定不进编译器（RFC-0017:493），落点缺位是裁定的已知代价，登记风险不重开。

**偏门机制 2：Pipedrive 16 种自定义字段类型（PD-06，`corpus/systems/pipedrive.md:16`）** — 其中 `set`（多选枚举）、`daterange`（区间复合）。`enum` 仅 `values: String+`（`spec/02-kernel.md:78`），无多选形态；多选的现实落点是把取值升格为 lookup 实体 + collection 关系（判据见 OD-07「终端用户是否运行时维护取值」，`corpus/systems/odoo.md:17`）——能走通但把「编译期封闭词表 + 多选」这类需求逼上重路径；`daterange`/duration 已由 RFC-0023 D9 裁定推迟（`docs/rfcs/RFC-0023-bir-temporal-types.md:38`），当前无落点。ServiceNow 的 `Journal`（字段即评论流，`corpus/systems/servicenow.md:12`）现实落点是子实体 + master-detail，「作为字段类型」无落点。结论：**受控扩展点在 Pattern 侧（lookup/sequence/validation），类型词表侧为零**——D3 的分水岭。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（证据） | 收敛方向（改数据/词汇表优先） | 影响文件 |
|----|--------|----------|----------------------|-------------------------------|----------|
| GAP-0015-1 | major | BIR 0.3/0.4 文档落 money/quantity 时按哪份文档取值 | 口径本身不缺：profile 已按版本定死——0.3 `decimal(19, scale)`、0.4 `bigint`（`level-2-profile.md:122-123,126-131`，RFC-0017:398-399）。缺的是单一真值：RFC §1 表仍只写 0.3 的 `decimal(19, scale)`（`RFC-0015:21-23`）且未标注 0017 的 0.4 修订；README:31 只登记「quantity 分支」被修订，漏记 money | RFC 收口为指针（spec/08 §4.2 的 implemented 门槛），台账修正修订范围 | `docs/rfcs/RFC-0015`、`docs/rfcs/README.md`、`spec/level-2-profile.md` |
| GAP-0015-2 | minor | 报价单/发票 `grand_total` 是含税还是不含税 | money 类型不承载税语义（`spec/02-kernel.md:82` 仅 currency+scale）；DL-07 的行业做法是用 HT/TVA/TTC 三个独立字段拆分（`dolibarr.md:17`），本 RFC 的类型系统**可表达**该拆法，故非阻断；缺口只在单字段命名无规范提示，`quote-to-cash/business.model.yaml:155`（BIR 0.2 BM 参考，编译器不加载）即一例 | spec §2.4 补一句建模惯例（含税/不含税须在字段语义或拆字段上显式），不加类型参数 | `spec/02-kernel.md §2.4`、`spec/level-2-profile.md §8` |
| GAP-0015-3 | major | 税率/折扣率/完成度百分比 | `percent` Unspecified（`spec/02-kernel.md:86`）、RFC §9 排除（`:183`），SF-02 列标准类型；现实只剩 decimal + validation range_check 0–100 旁路（pattern 未吸收） | 0.4 批次把 percent 升 Specified（RFC-0015 §5:104 仅列为 0.4 候选；RFC-0023:308 明言 percent 保持不动，无主 RFC） | `spec/02-kernel.md`、新 RFC |
| GAP-0015-4 | major | 单据金额自动累计（Σ 行） | 4 新类型禁 `computed`（`:69,133,181`）；CEL 把 money 当 string（RFC-0017:452-457）。OD-09a/DL-07 定论级需求无默认路径 | 优先走声明层：接 RFC-0021 accumulating-effect（draft）或 Expression 聚合门控到 master-detail，别加编译特例 | `spec/04-expressions.md`、RFC-0021 |
| GAP-0015-5 | major | 组织级缺省币种 / 逐行币种 | BIR 0.3 示例须逐字段重复（procurement 四处 `currency: CNY`）；「每行可变」被 §9:180 推给基元组合但无成对不变量落点（SA-02 Channel 币种、MD-08 区域价格是真实场景，`saleor.md:14`、`medusa.md:20`） | currencies 表（RFC-0017）增应用级 default 币种位；成对不变量由 validation pattern 吸收 | `spec/02-kernel.md §2.4.1`、`patterns/registry/validation.yaml` |
| GAP-0015-6 | major | 业务方要一个「工单号+校验+展示色」类的新类型 | 唯一路线是改 Kernel 语法（`:36`「第一类类型路线」），备选 A 拒收（`:81`），无词条契约；对照 RFC-0019 有 declared service、RFC-0014 有 finder registry，字段类型域零扩展点 | 定义「字段类型词条」准入契约（参数空间/卫星展开/降级规则模板化），新类型进 registry 草案而非逐个改 Kernel | `spec/02-kernel.md §2.4`、`docs/patterns/` |
| GAP-0015-7 | major | phone/email/URL/富文本/JSON 配置/geolocation | 全部塌缩为 `string`（`spec/02-kernel.md:77`）：EN-02 Text/Attach/Code、SF-02 Phone/Email/Geolocation、PD-06 phone/daterange 均有语料无落点；校验/脱敏散在两个未吸收 pattern，RFC 无路由表协调 | 在 spec §2.4 挂「string 语义子类型 → 内置校验/脱敏/投影」路由表（改文档即可，不动 Kernel） | `spec/02-kernel.md`、`docs/patterns/field-security.md`、validation/attachment registry |
| GAP-0015-8 | major | 换 target（SQLite/Mongo）时 money 如何落 | 上游表直接写 DDL：`decimal(19, scale)`/`char(3)`/`varchar(16)`（`:21-24`），并混入 `lower.go`、`isComposite()`、`PageField.Type`、`list.vue.jet`（`:62-65`、`:185`）；与 RFC-0023「物理列类型由 target 声明」（`RFC-0023:47`）原则相抵 | 上游只留语义约束（「整数化存储，单位为最小刻度」，RFC-0017:299 已是正确口径），列类型挪进 target 词汇表 | `spec/02-kernel.md §2.4`、target manifest schema |
| GAP-0015-9 | minor | 国别地址差异（邮编必填/region 语义） | 6 子字段为规范常量、required 只落 line1（`:119`、`level-2-profile.md:124,143-146`），无 per-country 必填表达；geolocation 无成员 | 留备选 A；先在校验 pattern 给 address 子字段规则示例 | `spec/02-kernel.md §2.4` |
| GAP-0015-10 | minor | 复合单位 `kg/m2`、`USD/CNY` | 单位码 `^[A-Za-z0-9]{1,16}$`（`:23`、`spec/02-kernel.md:108`）拒绝 `/`；量纲成员同样受限 | 放宽词法或加 display 别名位（数据层改动） | `spec/02-kernel.md §2.4.1` |
| GAP-0015-11 | minor | 溢出、投影降级、mask×卫星列 | 超出 decimal(19,s) 的截断行为无规定；target 缺 DECIMAL/CHAR 时无降级矩阵；field-security 对 `_currency` 列是否随行 mask 未定义（`field-security.md:199,369-378`）；§8 自认渲染 preflight「无自动化覆盖」（`RFC-0015:160`） | spec §2.4 补投影降级矩阵 + 诊断码，golden 补 mask 交互断言 | `spec/02-kernel.md`、`spec/06-processing-and-diagnostics.md` |

## 5. 与相邻 RFC 的关系

只陈述 front matter 登记的交叠，不裁决：与 **RFC-0017** 的 money/quantity 存储与 scale 缺省是 0.4 修订，RFC-0015 §1 未标注该版本门，属双源未收口（GAP-0015-1 主体）；与 **RFC-0023** 在「物理列类型由谁声明」上原则相反；与 **README 台账** 的「仅 quantity 被修订」口径不符（实际含 money）；与 **spec/02-kernel** 在 `integer` 状态上表述不同（RFC §7:132 称「不受影响」，spec:88-89 仍标 Unspecified；二者可并存，非硬冲突）；**validation.yaml:19 / attachment.yaml:17** 以不存在文件占用 RFC-0015/0017 单号，属编号争用（README:75-78 的消歧条款未覆盖这两处）；与 **RFC-0007** 同为 FieldType 直接扩法但无共同准入契约；与 **field-security** 的 money mask 示例缺复合类型交互规则。已裁定项（汇率不进编译器 RFC-0017:493、duration 推迟 RFC-0023 D9、`computed` 禁用的 CEL 根源）不在重开之列，相关代价已以 owner_escalations 与 GAP-0015-3/4/7 形式登记。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g8 · 基线提交 4fbfcf5 · 复核条目 30（front matter 12 / 缺口 11 / 抽样 7）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim 1 · money/quantity 存储 | 成立 | 成立 | RFC-0015:22-23 `decimal(19, scale)`；RFC-0017:398-399 `bigint`、:280 money scale 取币种表 | 无改动 |
| 2 | claim 2 · FieldType 唯一真值 | 成立 | 成立 | spec/02-kernel.md:81-84 已含 0.4 注记；README.md:46,65「双源，待收口」 | 无改动 |
| 3 | claim 3 · 物理列声明权 | 成立 | 成立 | RFC-0023:47「物理列类型由 target 声明（D4）」；spec/02-kernel.md:85 同原则（date 行） | 无改动 |
| 4 | claim 4 · README 修订范围 | 成立 | 成立 | README.md:31 只写「quantity 分支」；RFC-0017:295-299,398 同时改 money | 无改动 |
| 5 | claim 5 · integer 状态 | 漂移 | 部分成立 | RFC-0015:132 只说「不受影响」，未称 Specified；profile:20 列 0.4 候选；二者可并存 | 已改论断（topic 收窄，补 profile:20） |
| 6 | claim 6 · 编号争用 | 成立 | 成立 | validation.yaml:19、attachment.yaml:17 指向不存在的 RFC；`ls docs/rfcs` 无对应文件 | 无改动 |
| 7 | claim 7 · field-security 交互 | 成立 | 成立 | `grep -nE "field-security\|mask\|加密" RFC-0015` → 0；field-security.md:199-201 直接对 money 配 mask | 无改动 |
| 8 | claim 8 · RFC-0007 扩法 | 成立 | 成立 | RFC-0007:61,145 `FieldType += localized_string` | 无改动 |
| 9 | escalation 1 · 收口时点 | 成立 | 部分成立 | spec/08 §4.2 规则 1 以 `implemented` 为门槛、规则 2 是 SHOULD；RFC-0015 仍为 accepted | 已改论断（删「按 §4.2 应改」） |
| 10 | escalation 2 · 声明权原则 | 成立 | 成立 | RFC-0023:47 与 RFC-0015:21-24 两条路线并存 | 无改动 |
| 11 | escalation 3 · 台账事实 | 成立 | 成立 | README.md:31 vs RFC-0017:295-299 | 无改动 |
| 12 | escalation 4 · 已裁定项 | 成立 | 成立 | RFC-0017:493 汇率不进编译器；RFC-0023:38 D9 duration 推迟 | 无改动 |
| 13 | GAP-0015-1 · 原 blocking | blocking | 部分成立 | profile:122-123,126-131 已按版本定死（0.3 decimal / 0.4 bigint），无「互斥」；缺的是 RFC §1 未标注 0.4 + README 漏记 money | 已改严重度 blocking→major，改写证据 |
| 14 | GAP-0015-2 · 原 blocking | blocking | 不成立 | money 只定义 currency+scale（spec:82）；DL-07 用 HT/TVA/TTC 三字段拆分（dolibarr.md:17），类型系统可表达；`grep -rnE "含税\|tax_included" spec/ docs/patterns/` → 0，无 target 二义解读 | 已改严重度 blocking→minor，改写为建模惯例 |
| 15 | GAP-0015-3 · percent | major | 部分成立 | spec:86 Unspecified、RFC-0015:183 排除均实；但「已排期」无据：RFC-0023:308 明言 percent 保持不动，无主 RFC | 已改论断，严重度不变 |
| 16 | GAP-0015-4 · computed | major | 成立 | RFC-0015:69,133,181；RFC-0017:452-457 CEL 把 money 当 string | 无改动 |
| 17 | GAP-0015-5 · 缺省币种 | major | 部分成立 | procurement 四处 `currency: CNY`（grep -c=4）实；但 business.model.yaml 是 v0.2「编译器不加载」的 BM 参考，不构成 KERN-009 反例 | 已删伪反例，严重度不变 |
| 18 | GAP-0015-6 · 类型扩展点 | major | 成立 | RFC-0015:36 第一类类型；:81 备选 A 不进本批；类型域无 registry 词条 | 无改动 |
| 19 | GAP-0015-7 · string 塌缩 | major | 成立 | spec:77；EN-02 erpnext.md:12、SF-02 salesforce.md:12、PD-06 pipedrive.md:16 | 无改动 |
| 20 | GAP-0015-8 · 换 target | major | 成立 | RFC-0015:21-24 写 DDL、:62-65 lower.go/PageField.Type、:185 list.vue.jet；RFC-0023:47 相反 | 无改动 |
| 21 | GAP-0015-9 · 地址国别 | minor | 成立 | RFC-0015:119；profile:124,143-146 required 只落 line1 | 无改动 |
| 22 | GAP-0015-10 · 复合单位 | minor | 成立 | RFC-0015:23；spec:108 `^[A-Za-z0-9]{1,16}$` 拒 `/` | 无改动 |
| 23 | GAP-0015-11 · 降级/mask | minor | 成立 | field-security.md:199,369-378；RFC-0015:160 自认 preflight 无自动化覆盖 | 无改动 |
| 24 | 抽样 · procurement:100 | 成立 | 成立 | 原文 `unit_price, type: money, currency: CNY...` | 无改动 |
| 25 | 抽样 · 逐字段样板 | 成立 | 成立 | procurement money 字段 4 处，均带 `currency: CNY` | 无改动 |
| 26 | 抽样 · 禁 computed | 成立 | 成立 | RFC-0015:69,133,181 三处一致 | 无改动 |
| 27 | 抽样 · E.164 校验 | 成立 | 成立 | validation.yaml:297-302 实有 `phone_e164_format` | 无改动 |
| 28 | 抽样 · CEL string | 成立 | 成立 | RFC-0017:452-457 原文 | 无改动 |
| 29 | 抽样 · README 消歧 | 成立 | 成立 | README.md:75-78 仅覆盖 RFC-0023 标题误用，未覆盖 validation/attachment 两处 | 无改动 |
| 30 | 抽样 · DL-07 五字段组 | 整体无受控落点 | 部分成立 | 五个标量字段各有落点（enum/decimal/money），固定币种的 HT/TVA/TTC 静态拆法可表达；不可表达的是逐行币种与成对不变量（RFC-0015:180、:134） | 已改论断（收窄到逐行币种+不变量） |

本节小结：成立 23 / 部分成立 6 / 不成立 1；verdict 保持 **pass-with-gaps**，理由：两条原 blocking 均被版本门/可表达性举证证伪，降级后仍有 7 条 major 表达力缺口。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
