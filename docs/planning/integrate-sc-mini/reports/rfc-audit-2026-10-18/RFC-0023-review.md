---
audit: rfc-audit-2026-10-18
rfc: RFC-0023
title: "RFC-0023: BIR Temporal Types (`date` / `datetime`)"
status_in_index: accepted
verdict: pass-with-gaps
scores: {D1: 3, D2: 4, D3: 2, D4: 2, D5: 2, D6: 3}
blocking_gaps: [GAP-0023-1, GAP-0023-2]
corpus_checked: [corpus/systems/workday.md, corpus/systems/ledger-odoo-erpnext.md, corpus/systems/servicenow.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/infor-epicor.md, corpus/systems/dolibarr.md, corpus/systems/salesforce.md, corpus/systems/medusa.md]
spec_checked: [spec/02-kernel.md#2.4-2.4.1, spec/level-2-profile.md#1, spec/level-2-profile.md#8-L2-FTS-007, spec/appendix-b-open-decisions.md#5-G14, spec/appendix-b-open-decisions.md#5b-G15, spec/01-scope-and-model.md#2.4, spec/07-conformance.md, spec/appendix-a-traceability.md#2, spec/05-actions-and-capabilities.md, spec/06-processing-and-diagnostics.md]
cross_cutting_claims:
  - with: RFC-0022
    topic: date/datetime 比较的序语义由谁保证
    this_rfc_says: "「存储格式闭集……目的是防止未来载荷注入异形格式而破坏序」（`docs/rfcs/RFC-0023-bir-temporal-types.md:359-361`）；§12 U2「未做端到端验证」（`:573`）"
    other_says: "「2026-10-15 已裁决：Q2 = A（仅有序标量）」、「字序方案（选项 B）不采纳」（`docs/rfcs/RFC-0022-remaining-bir-concepts.md:315,330`；落地项 C5 `:346`）"
    kind: ordering-conflict
  - with: RFC-0018
    topic: 时间粒度的闭集与半开区间规则
    this_rfc_says: "D7 同批解禁 bucket（`docs/rfcs/RFC-0023-bir-temporal-types.md:37,537`）；「比较一律半开区间」（`:375-376`）"
    other_says: "ranges `period: day|week|month|year|all`、bucket `day|week|month|quarter|year`、「窗口半开 `[from, to)`」（`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:25,154,196,208`）"
    kind: boundary-overlap
  - with: RFC-0015
    topic: v1 边界与物理列声明权
    this_rfc_says: "提升 RFC-0015 §9:183 的 date/datetime 一半；「物理列类型由 target 声明（D4）」（`docs/rfcs/RFC-0023-bir-temporal-types.md:10,47,479`）"
    other_says: "`docs/rfcs/RFC-0015-field-type-system.md:183` 仍写「不含 `date`/`datetime`……同为 §2.4 Unspecified，列 0.4 候选」，全文无一处指向 RFC-0023"
    kind: duplicate-definition
  - with: RFC-0007
    topic: 日期显示格式本地化的归属
    this_rfc_says: "只规定存储 layout 与控件类型，未谈显示格式（`docs/rfcs/RFC-0023-bir-temporal-types.md:359-360,447`）"
    other_says: "「日期/数字格式本地化另议（属 Presentation / Formatting 层）」（`docs/rfcs/RFC-0007-i18n-localization.md:51,116`），而 Presentation Spec 出 Level 2 范围（`spec/level-2-profile.md:21`）"
    kind: boundary-overlap
  - with: RFC-0017
    topic: duration / 时间量纲的落点
    this_rfc_says: "「`duration`（`date_diff_days`）/ `link_days` 推迟到后续独立批次（D9）」（`docs/rfcs/RFC-0023-bir-temporal-types.md:38,539`）"
    other_says: "「复合量纲（速度 = 距离/时间）……本 RFC 未讨论，建议后续 RFC」（`docs/rfcs/RFC-0017-unit-conversion.md:832`）；`units` 表未预置时间量纲（量纲名由作者声明，`spec/02-kernel.md:95-114`）"
    kind: boundary-overlap
  - with: patterns/registry/sequence.yaml
    topic: 时区归属与账期（会计年度/年月）粒度
    this_rfc_says: "D2「IR 只记算术，时区归 serving target 的契约」（`docs/rfcs/RFC-0023-bir-temporal-types.md:532`）"
    other_says: "`sequence.yaml:394` 的 `unspecified` 段收录 `fiscal_year_reset`（`:406`）与 `timezone_attribution`（`:411`）；后者明写「unpinned this version」（`:415`），前者只写候选形态未写「unpinned」"
    kind: boundary-overlap
  - with: docs/patterns/audit-log.md
    topic: 双时态的第二根轴（生效时间）
    this_rfc_says: "G14 仅在字段类型层部分收口，effective dating / 双时态 / correction-rescind 未裁决（`docs/rfcs/RFC-0023-bir-temporal-types.md:486-495`）"
    other_says: "「Workday（WD-03）把时间拆成两根轴；本 Pattern 只覆盖其中一根」（`docs/patterns/audit-log.md:100`）"
    kind: boundary-overlap
owner_escalations:
  - "不推翻 D-04/D-19「duration 全部另批」（`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:58,73`），只提风险：另批的范围是**分析轨词汇**（link/date_diff），未回答 duration 是否作为**字段类型**存在。而实现已把跨度语义写进 target 注释与 Go 常量（`templates/laravel/target.yaml:151-165`、`internal/analytics/types.go:81-83` 的 1..3650 业务上界）。若 owner 认为 duration 永久不入 Kernel，须写明「以 quantity + 时间量纲表达」，否则该词汇会自行长成为事实语义。"
  - "不推翻 D2 的 UTC 裁决（`docs/rfcs/RFC-0023-bir-temporal-types.md:532`），只提风险：该裁决把时区交给「serving target 的契约」，但 5 个 target 词汇表**没有任何 timezone 槽**，真实决策由 skeleton 常量做出（`templates/laravel-cap/skeleton/config/app.php:68` = `UTC`；`examples/crm/scenarios/metrics.yaml:10-12` 依赖 `APP_TIMEZONE`）。请裁定：要么要求 target 声明时区槽并配缺失诊断，要么承认「平台只服务 UTC」并把这句写进 spec。"
  - "不推翻「G14 本体保持 pending」（`spec/appendix-b-open-decisions.md:163-169`），只提风险：本 RFC 落地后 `effective_on: {type: date}` 是**合法且零诊断**的声明，读者容易把「有时态类型」读成「有生效段能力」，而平台无非重叠、无 as-of 查询（`corpus/systems/workday.md:12-14`）。是否补一条文档护栏或 warning 需要 owner 定形态。"
  - "GAP-0023-2 的两份真值需 owner/汇总轮裁决先后：RFC-0023 §6.7 与 `spec/level-2-profile.md:167-177` 是 2026-10-13 的 accepted 文本，RFC-0022 的 Q2=A 是 2026-10-15 的 owner 裁决，两者对「比较靠不靠字典序」口径不同，且两个后端 target 已按前者实现（`templates/gin/target.yaml:203-210`、`templates/laravel/target.yaml:249-256`）。本审查不裁决谁对。"
evidence_confidence: high
verified: {by: verify-g14, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 31, corrected: 9, verdict_changed: false}
---
# RFC-0023 生产表达力审查

## 1. 一句话结论

`date` / `datetime` **本体**可用且已全链贯通——Kernel 表 `spec/02-kernel.md:85`、闭集与版本门控 `internal/bir/validate.go:14-30,56-58`、schema `schemas/business.ir.schema.yaml:263`、3 个后端的列臂（`templates/gin/target.yaml:92-93`、`templates/laravel/target.yaml:52-53,73-74`）、2 个前端的四件套控件（`templates/vue/overlays/registry.yaml:45-88`）、bucket 可达性（`internal/pattern/reporting.go:115-121`）——CRM/ERP 主路径**可投产**。

卡住投产的是时态域的另外两半：**类型闭集只有两个值**（时刻、年月 / 账期、时长在模型内无处安放，而时长语义已散落到 target 注释与 Go 常量）；以及**比较序语义存在两份真值**（本 RFC 的「规范 layout ⇒ 字典序即时间序」已被两个后端 target 采纳为运行口径，RFC-0022 却已裁定不采纳字典序）。

| 维度 | 分 | 主要证据（文件:行号） |
|---|---|---|
| D1 常用需求覆盖 | 3 | 顺：`conformance/extensions/analytics.x6/input/business.ir.yaml:53,84` + `internal/pattern/reporting.go:121`。塞：时刻 / 年月 / 时长无类型（`docs/rfcs/RFC-0023:32-45,539`）、季度窗口缺（`internal/pattern/reporting.go:119`）、跨字段日期校验与自动落日期无落点（`internal/conformance/closedset_v2_test.go:191`、`spec/05-actions-and-capabilities.md:229`） |
| D2 表达简洁度 | 4 | 类型无参数、一行声明即触达分析轨（`:36,535`）；已知代价「两套前端控件 + 两套 SQL 映射」（`:548-549`），窗口 / 分桶侧还要重复点 `field`（`docs/rfcs/RFC-0018:141-152,187-196`） |
| D3 个性化扩展力 | 2 | Kernel 类型闭集自认「不是用户可扩的 extension slot」（`:179-181`）；类型无任何参数位（精度 / 时区 / 日历口径都无处声明，`:36`），个性化时态需求只能等下一版 RFC |
| D4 一份定义 | 2 | 台账自认「双源，待收口」（`docs/rfcs/README.md:44,46,73`）；残留真值清单见 GAP-0023-7；比较序两份口径见 GAP-0023-2 |
| D5 双 IR 纯净 | 2 | Go layout token 进规范（`spec/level-2-profile.md:168` ↔ `internal/analytics/window.go:122-123`）、dialect 名进 Kernel 表（`spec/02-kernel.md:85`）、时长跨度语义在 target 注释（`templates/laravel/target.yaml:151-165`） |
| D6 失败可见性 | 3 | 好：`PROC-001` 门控（`:334` + `spec/06-processing-and-diagnostics.md:106`）、承载面未生效的自认（`:372-374`）、零回归被证伪后的 Errata（`:407-416`）、闭集覆盖注册（`internal/conformance/closedset_v2_test.go:199-215`）。差：时区、周起点、生效段误用、粒度混用比较**均无诊断**，静默由 skeleton / 实现决定 |

## 2. 常用需求走一遍

**场景 A｜「拜访日的本月趋势 + 按天分桶」**（该域最高频）——顺畅，且已是 conformance 事实：

```yaml
# 示意（真实落地样本见 conformance/extensions/analytics.x6/input/business.ir.yaml:53）
- { name: visited_on, type: date, label: 拜访日期 }
patterns:
  - reporting:
      ranges: [{ name: this_month, period: month }]
      dimensions: [{ name: visit_day, field: visited_on, bucket: day }]
```

一行声明即触达 `temporalFieldTypes`（`internal/pattern/reporting.go:115`）与 bucket 闭集（`:121`）；无参数、无样板，这是本 RFC 最强的一面（D2 给 4 的依据）。

**场景 B｜「按季度对账 / 账期 2026-01」**——**写不出来，只能变形**：

```yaml
# 示意：季度窗口
ranges: [{ name: this_q, period: quarter }]        # ✗ PAT-RPT-024：period 闭集无 quarter
ranges: [{ name: this_q, kind: rolling, window_days: 90, offset: -1 }]  # ✗ rolling 不接受 offset
- { name: accounting_period, type: year_month }     # ✗ 无年月类型，只能 date(月初) 或 string "2026-01"
```

现状证据：`internal/pattern/reporting.go:119` 的 `reportPeriods` = `day|week|month|year|all`，而同一文件 `:121` 的 `reportBuckets` 含 `quarter`——**能按季度分桶，不能按季度开窗**；`RFC-0018:25` 抄的就是这个闭集，RFC-0023 D7 同批解禁 bucket（`:37,537`）却没有核对窗口侧的粒度对称性。账期字段（财务域通用实践：会计期间、发票期）只能建模成 `date` 恒存月初或退回 `string`，等于把 §2.3 想消灭的「业务日期建模成字符串」溢出面**在新类型旁边重新开了一道口子**。

**场景 C｜「客户当地时区的截止时刻 18:00」**——**可存不可表达**：`datetime` 无时区分量，且 §6.7 要求 1 明令 MUST 拒绝带 `T`/`Z`/偏移的 ISO 串（`:359-360`、`spec/level-2-profile.md:167-173`）；D2 把时区推给 target 契约（`:532`），但 target 侧无声明位（见 owner_escalation 2）。结果是跨国业务只能自己换算后存 UTC，历史偏移与夏令二义时刻无法还原，「同一 `datetime` 在 +08 与 UTC 两个公司实体里不是同一件事」这条业务事实在模型里不可见。

补充：无时区的**业务日历日**语义其实是对的（`date` = 当地日历日，不参与瞬时比较），但 RFC 只从反面描述它（禁止带偏移，`:359-360`），未正面命名这一常见语义，读者容易把 `date` 当成「UTC 零点的 datetime」而错误地参与瞬时比较（RFC-0023 自己的 `date`↔`datetime` 混列漏行反例正是这种误用，`:349-353`）。

## 3. 个性化需求走一遍

**（1）SLA 时限（真实清点：`corpus/systems/servicenow.md:44` SN-33）**——「适用条件 + 时限 + 启动/暂停/停止条件 + 分级升级」。本 RFC 提供不了：时限是**时长**，而 `duration` 被 D9 推迟且**没有类型层归属**（`:38,539`）；RFC-0017 的 `units` 表也未预置时间量纲（量纲名由作者声明，`spec/02-kernel.md:95-114`；`docs/rfcs/RFC-0017-unit-conversion.md:832` 自认复合量纲未讨论）。仓库里唯一近似机制是分析轨的 `require.link` 日跨度，其语义（`[outer - days, outer]` 上界排除、1..3650 上界）目前写在 **target 注释**（`templates/laravel/target.yaml:151-165`）与 **Go 常量**（`internal/analytics/types.go:81-83`）里，只在 reporting require 面可用。受控扩展点的结论：Kernel 类型闭集**不是用户可扩 slot**（本 RFC `:179-181` 自认），所以个性化时态需求只能等下一版 RFC——D3 给 2 的直接依据。

**（2）双时态 / 倒签（真实清点：`corpus/systems/workday.md:13` WD-03 + `corpus/systems/ledger-odoo-erpnext.md:182,198` EN-ST-07）**——核查结论：**本 RFC 明确不承载，且边界写得诚实**（§4 方案 B 的论证 `:132-137`、§10.3 表 `:486-495`、`spec/appendix-b-open-decisions.md:163-169`）。但值得登记的是：Pattern 侧已经在消费时间轴而 Kernel 未给它声明位——ledger 草案把 `posting_datetime` 当注入列（`docs/patterns/ledger.md:36,147`，G15 见 `spec/appendix-b-open-decisions.md:175-186`），audit-log 自认只覆盖 transaction 一根轴（`docs/patterns/audit-log.md:100`），lifecycle 的「确认时落 `confirmation_date`」被指回 ActionRule 而 ActionRule 在本版本 Unspecified（`docs/patterns/lifecycle.md:31` vs `spec/05-actions-and-capabilities.md:229`）。即：**生效段与自动业务时间戳都没有落点**，本 RFC 是唯一合法的时态声明位却明说不管，域内出现一段真空。

**（3）年月 + 时间触发（真实清点：`corpus/systems/odoo.md:37-38` OD-26 / OD-27、`corpus/systems/infor-epicor.md:26` IN-14、`corpus/systems/erpnext.md:17` EN-07 + `:47` EN-41）**——「单据编号前缀含日期 + 按年重置」「合同到期监控」「scheduler 催款提醒」共同要求**年月粒度 + 日历边界 + 定时**三件套。本 RFC 只给了 `date`，年月既不是类型也不在窗口闭集（GAP-0023-4）；时区/账期口径在别处已被正式登记为未定：`patterns/registry/sequence.yaml:394` 的 `unspecified` 段收录 `fiscal_year_reset`（`:406`）与 `timezone_attribution`（`:411`），后者明写「unpinned this version」（`:415`），时间触发归 G4（`corpus/systems/odoo.md:37` 自标 Gap）。结论：这些偏门需求**都有 registry 的「已登记未裁决」痕迹，但没有一条与本 RFC 建立接缝声明**——本 RFC 既未认领也未把落点指出去。

## 4. 缺口清单

**GAP-0023-1** ｜ blocking ｜ 时态类型闭集只有 `date`/`datetime`：时刻（营业时段、每日催款点）、年月（账期/发票期）、时长（SLA 时限、工期、合同期）三类高频事实在模型内无类型。｜ 现状不行：`docs/rfcs/RFC-0023-bir-temporal-types.md:32-45` 的类型表只有两行，`:38,539`（D9）把 duration 推迟且未指定其目标层，全文无 time / year-month / duration 的讨论或否决理由；退路只有 `string`，与 §2.3（`:79-84`）自己立的目标相反。｜ 收敛方向（改词汇表优先）：先补一条「本域已识别但未裁决的时态基元」清单（时刻 / 年月 / 时长 / 区间）写进 RFC §12 与 `spec/appendix-b` G14 剩余项，把 duration 的目标层（新类型 vs `quantity`+时间量纲）钉死；不建议在编译器加分支。｜ 影响：`spec/02-kernel.md#2.4`、`schemas/business.ir.schema.yaml:263`、`spec/appendix-b-open-decisions.md#5`。

**GAP-0023-2** ｜ blocking ｜ 比较序语义有两份真值：作者写 `starts_on < ends_on`（粒度混用、跨类型比较）时，谁保证正确——存储 layout 还是 CEL 类型环境。｜ 现状不行：本 RFC `:359-376` 把「闭集 layout + 半开区间」写成 MUST 并已进 `spec/level-2-profile.md:165-177`；两个后端 target 据此把 date/datetime 强制成字符串比较并注明理由（`templates/gin/target.yaml:203-210`、`templates/laravel/target.yaml:249-256`，运行时类型环境只有 `bool|int|string`，`internal/expression/expression.go:20-24`）；而 `docs/rfcs/RFC-0022-remaining-bir-concepts.md:315,330` 已于 2026-10-15 裁定不采纳字典序（C5 待实施）。本 RFC §12 U2（`:573`）仍把该问题标为未验证、未回填。｜ 收敛方向：改数据/词汇表——确定唯一口径后，把另一份文本改为指向它（RFC §6.7 与 L2-FTS-007 择一改指），不要在编译器里同时保留两套保证。｜ 影响：`spec/level-2-profile.md#8`、`templates/{gin,laravel}/target.yaml` 的 `action.cel_types`。

**GAP-0023-3** ｜ major ｜ 周/季度粒度的**业务口径无主**：同一句 `bucket: week` 在不同引擎给出不同分组键。｜ 现状不行：`templates/gin/target.yaml:157-159` 与 `templates/laravel/target.yaml:138-140` 的 `week` 臂各自并列两个方言——sqlite `strftime('%Y-%W')`、mysql `DATE_FORMAT('%Y-%u')`（两套编号口径，且都不是 ISO `%G-%V`），RFC-0018:208 把周界/季界整体推给 target，RFC-0023 D7（`:537`）同批解禁 bucket 却未声明周起点/周编号；而窗口锚的「本周一 00:00」硬编码在编译器 Go 注释与实现（`internal/lower/reporting.go:103-110`）、场景断言依赖 PHP `'monday this week'`（`examples/crm/scenarios/metrics.yaml:3-5`）。倾向/推断（未做跨引擎实测）：跨年那一周的键在两引擎可不同。｜ 收敛方向：把「周起点 / 周编号口径」升为一条应用级或 target 级**声明**（数据/词汇表），而非 dialect 拼写的副产品。｜ 影响：`spec/level-2-profile.md#8`、`templates/*/target.yaml` 的 `storage.buckets`。

**GAP-0023-4** ｜ major ｜ 季度账期窗口缺失（场景 B）：`period` 无 `quarter`，`bucket` 有。｜ 现状不行：`internal/pattern/reporting.go:119` vs `:121`，诊断面 `PAT-RPT-024`（`:256-258`）只会拒；`offset` 对 rolling 非法（`docs/rfcs/RFC-0018:152`）。｜ 收敛方向：扩 `reportPeriods` 闭集（改数据/registry 词条，编译器已具备 `shiftBound` 的分步算术 `internal/analytics/window.go:103-114`，加 `quarter` 一步），并与 RFC-0018 的 period 定义收敛到一处。｜ 影响：`spec/level-2-profile.md#8`、RFC-0018 §5.1。

**GAP-0023-5** ｜ major ｜ 跨字段日期校验（「发货日不得早于下单日」「不得早于某日」）没有作者可读的落点。｜ 现状不行：校验约束闭集只有 `required|string|enum|integer|unique|exists|conditional_required|numeric`（`internal/conformance/closedset_v2_test.go:191`），无日期种类；序关系由 RFC-0022 认领且明列为后续代码任务（`:342-346` C1/C2/C5）。RFC-0023 §10/§12 只字未指向该落点，读 RFC 的人无法知道该去哪写。｜ 收敛方向：本 RFC 的 §10 加一节「与序关系/校验的接缝」，指向 RFC-0022 与 `spec/03-patterns` 的 validation 面（文档/词汇层，非新增编译逻辑）。｜ 影响：`docs/rfcs/RFC-0022`、`patterns/registry/validation.yaml`。

**GAP-0023-6** ｜ major ｜ 时间戳自动维护与审计留痕的接缝未声明：`created_at`/`updated_at` 与业务日期字段互不改变（D6，`:536`），但「业务时间戳由变迁自动写入」无处可写。｜ 现状不行：lifecycle 把该意图指回 ActionRule（`docs/patterns/lifecycle.md:31`），而 ActionRule 形状 Unspecified（`spec/05-actions-and-capabilities.md:229`，G2 pending `spec/appendix-b-open-decisions.md:20`）；BIR `Field` 无 `default`、CEL 字面量只有 bool/int/string（RFC 自证 `:366`），且 D5 明令 MUST NOT 自动填充占位日期（`:554-556`）——规则正确，但没给替代路径。｜ 收敛方向：在 §12 登记「业务时间戳自动赋值依赖 G2 的 ActionRule」这一显式依赖，避免域内把它当已具备能力。｜ 影响：`spec/05-actions-and-capabilities.md`、`docs/patterns/audit-log.md`。

**GAP-0023-7** ｜ major ｜ 一份定义未收口，且残留多份旧口径（本域「双源，待收口」）。｜ 现状不行（行号清单）：台账自认 `docs/rfcs/README.md:44,46,73`；`docs/rfcs/RFC-0015-field-type-system.md:183` 仍称 date/datetime 为 Unspecified 0.4 候选且全篇不提 RFC-0023；`docs/rfcs/RFC-0019-declared-service-export.md:48` 仍写「date/datetime 为 0.4 候选 Unspecified」；`spec/01-scope-and-model.md:66` 整体宣称「时态 / effective dating 数据模型（G14）」Unspecified，与 `spec/02-kernel.md:85` 的类型已 Specified 并存（缺一句限定）；`spec/07-conformance.md:131` 同；`spec/appendix-a-traceability.md:35-47` 无 `kernel.field.date` / `kernel.field.datetime` 行，只有 `:47` 的 effective_dating；本 RFC 自身的 §2.1（`:58-60`）、§2.3（`:81-91`）、§6.1 Before（`:202`）描述的是**已被自己提议文本替换掉**的 spec 现状。｜ 收敛方向：RFC 转 `implemented` 后按 `docs/rfcs/README.md:44` 把 §6 的完整 MUST 改为指向 `spec/`；补 appendix-a 两行；给 scope §2.4 与 RFC-0015/0019 各加一句修订注记。｜ 影响：`spec/appendix-a-traceability.md`、`spec/01-scope-and-model.md`、`docs/rfcs/README.md`。

**GAP-0023-8** ｜ major ｜ **日历算术边界无任何规范句**：「每月 31 日出账」遇到 2 月、月末 +1 月、跨闰年 2/29、含闰秒的历史时刻、`TIMESTAMP` 的 2038 墙。｜ 现状不行：唯一表述藏在 Go 注释里（`internal/lower/reporting.go:112-116`：month 不是 30 天，`monthStart + 1 month` 不能写成 +30 days）；跨短月的正确性只由对 sc-mini 单测的引用背书（`docs/rfcs/RFC-0018:154`，路径 `SC/internal/pass/window_bounds_test.go` 不在本工作树，不可复验）；亚秒 / 闰秒取舍全文未提；MySQL `TIMESTAMP` 2038 上界只作为实测记录出现（`docs/rfcs/RFC-0023:458-459`），未升为「MUST NOT 以 `TIMESTAMP` 承载业务时刻」这类约束（`internal/bir/validate.go:14-30` 与 §6.7 都无此句）。｜ 收敛方向：把「按历法步进而非天数」「月末落到该月末端」「亚秒 / 闰秒如何取舍」写进 `spec/level-2-profile.md#8` 的时态规则（改文本，不改编译逻辑）。｜ 影响：`spec/level-2-profile.md#8`、`internal/lower/reporting.go`、`docs/rfcs/RFC-0018`。

**GAP-0023-9** ｜ minor ｜ 宿主语言词法进入上游规范：`2006-01-02` / `2006-01-02 15:04:05` 是 Go 的参考 layout（`internal/analytics/window.go:122-123`），却被写成跨 target 的存储规范（`docs/rfcs/RFC-0023:359`、`spec/level-2-profile.md:168`），而 MySQL/PHP 侧的等价拼写要各自翻译（`templates/gin/target.yaml:87-91` 已出现「同 stamp layout」的解释性注释）。Kernel 表里也直接出现 dialect 名（`spec/02-kernel.md:85` 的「SQLite = `TEXT`」）。｜ 收敛方向：改用与宿主无关的写法描述格式（「ISO-8601 扩展式纯日期，无 `T`/偏移；日期后单空格接 `HH:MM:SS`」），把 Go token 留在实现层。｜ 影响：`spec/level-2-profile.md#8`、`spec/02-kernel.md#2.4`。

**GAP-0023-10** ｜ minor ｜ 日期显示格式本地化无权威落点（与 RFC-0007 互为「另议」）：`docs/rfcs/RFC-0007-i18n-localization.md:51,116` 推给 Presentation/Formatting，而 Presentation Spec 出 Level 2（`spec/level-2-profile.md:21`）；前端把 `format="YYYY-MM-DD" value-type="YYYY-MM-DD"` 写死在模板（`templates/vue/overlays/fields/date/form_item.vue.jet:2`）。中文 `yyyy年M月d日` / 欧洲 `dd.MM.yyyy` 场景只能改模板。｜ 收敛方向：改数据（widget registry 增加可覆盖的 display-format 词条），不在编译器加分支。｜ 影响：`templates/vue/overlays/registry.yaml`、`docs/rfcs/RFC-0007`。

**GAP-0023-11** ｜ minor ｜ 证据可复现性与路径漂移：本 RFC 的类型语义权威依据大量落在只读外部仓 `SC/internal/bir/field_types.go:41-42`（`:108,131-149,531-533,595`），而该目录不在本工作树，已在台账标注未独立复验（`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:151`）；`§7 Errata:404` 与 `§9.1:467-469` 引的 `templates/*.v2/target.v2.yaml` 现已是 `templates/{gin,laravel,vue}/target.yaml`（date 臂在 `templates/gin/target.yaml:92-93`、`templates/laravel/target.yaml:52-53,73-74`、`templates/vue/overlays/registry.yaml:45-88`）。D-01 判据①还记录 `datetime` 端到端真实消费为 0（`DECISION-JOURNAL.md:154-159`）。｜ 收敛方向：按 `docs/rfcs/README.md:44` 让 RFC 指向 spec 与本仓文件，外部仓依据降级为 informative。｜ 影响：`docs/rfcs/RFC-0023`、`docs/rfcs/README.md`。

## 5. 与相邻 RFC 的关系

只陈述 front matter 登记的交叠，**不裁决谁对**：

- **RFC-0022**：date/datetime 比较的序语义存在先后两份口径——本 RFC `:359-376`（2026-10-13）已进 `spec/level-2-profile.md:165-177`，RFC-0022 `:315,330`（2026-10-15 裁 Q2=A、拒字典序）的落地项 C5 `:346` 尚未实施，而两个后端 target 已按前者实现（`templates/gin/target.yaml:203-210`、`templates/laravel/target.yaml:249-256`）。见 GAP-0023-2 与 owner_escalation 4。另 RFC-0022 C2 的有序类型门（`date|datetime|integer|decimal`，`:343`）与 §6.7 的半开区间规则覆盖同一意图（粒度混用），两处声明并存。
- **RFC-0018**：共享 bucket / period 粒度闭集与「半开区间」这一条规则的两次声明（`docs/rfcs/RFC-0018:25,154,196,208` vs `docs/rfcs/RFC-0023:375-376`）；本 RFC 声明不重定义闭集（`:501-502`）却在同批解禁 bucket，两侧粒度口径不对称（GAP-0023-3 / 4）。
- **RFC-0015**：本 RFC 提升其 §9:183 的一半（`:10,479`），被提升方文本未回指，仍在描述 Unspecified 现状；另物理列声明权（RFC-0015 固定 `decimal(19,s)` vs 本 RFC D4 交 target）为边界重叠，已由 RFC-0015 审查份登记。
- **RFC-0007**：互为「日期显示格式另议」（GAP-0023-10）；两者共用 `PROC-001` 版本门控与 BIR 0.5 / 0.6 位（`docs/rfcs/RFC-0007:340` 记 0.5 已被本 RFC 占用，`internal/bir/validate.go:56-61` 已落到代码）。
- **RFC-0017**：`units` 表是 duration 唯一现存的候选落点，但 RFC-0017 `:832` 自认复合量纲未讨论、`spec/02-kernel.md:95-114` 未预置时间量纲（GAP-0023-1、owner_escalation 1）。
- **spec/02-kernel.md §2.4 / level-2-profile §1 §8 / appendix-a / 01-scope §2.4 / 07-conformance**：§6.1 提议文本已逐字落进 `spec/02-kernel.md:85`（≡ RFC `:208`），即台账所谓「双源，待收口」（`docs/rfcs/README.md:44,73`）；`spec/01-scope-and-model.md:66` 与 `spec/07-conformance.md:131` 的「时态模型 Unspecified」未加限定语；`spec/appendix-a-traceability.md:35-47` 缺两类型行（GAP-0023-7）。
- **docs/patterns/{audit-log,lifecycle,snapshot}.md 与 patterns/registry/sequence.yaml**：共享「时间戳 / 时间轴 / 年月」这批词但各指一层——transaction 轴（`audit-log.md:100,198`）、变迁落值被指回 ActionRule（`lifecycle.md:31`）、制品 `created_at`（`snapshot.md:137`）、编号年月与时区（`sequence.yaml:406-415`）；本 RFC 未与其中任何一处建立接缝声明（GAP-0023-5 / 6）。
- **编号争用消歧**：本报告只引用 `docs/rfcs/RFC-0023-bir-temporal-types.md`；已归档的 sc-mini pipeline 架构审查稿同号但与本域无关，未作为证据或依据引用（消歧先例见 `docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:64` D-10）。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g14 · 基线提交 4fbfcf5 · 复核条目 31（front matter 11 / 缺口 11 / 抽样 9）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | ccc#1 比较序两份真值 | RFC:359-361/573 vs RFC-0022:315,330/346 | 成立 | `RFC-0023…md:359-361` 闭集防破序；`:573` U2 未验证；`RFC-0022…md:315`「Q2 = A」、`:330`「字序方案（选项 B）不采纳」、`:346` C5 | 无改动 |
| 2 | ccc#2 与 RFC-0018 粒度/半开区间 | 0023:375-376 vs 0018:25,154,196,208 | 成立 | `RFC-0018…md:25` period/bucket 闭集；`:154`「窗口半开 `[from, to)`」；`:196` bucket 五值；`:208` 周界季界归 target | 无改动 |
| 3 | ccc#3 提升 RFC-0015 §9 | 0015:183 仍 Unspecified、全文不提 0023 | 成立 | `RFC-0015…md:183`「不含 date/datetime…列 0.4 候选」；`grep -n 0023 RFC-0015…md` 零命中 | 无改动 |
| 4 | ccc#4 与 RFC-0007 显示格式 | 0007:51,116 推给 Presentation；profile:21 出 L2 | 成立 | `RFC-0007…md:51`「日期/数字格式本地化另议」；`:116` 同；`level-2-profile.md:21`「Presentation Spec…out of scope」 | 无改动 |
| 5 | ccc#5 duration 落点与 units | 「units 表未含时间量纲」 | 部分成立 | `spec/02-kernel.md:95` 明写 units 是应用级顶层声明、量纲名由作者取（`:98-105` 语法），故「未含」应读作「未预置」；RFC-0017:832 复合量纲未讨论属实 | 已改论断（未含→未预置，3 处；行号 98-114→95-114） |
| 6 | ccc#6 sequence 两条 unpinned | 「两个 topic 明写 unpinned」 | 部分成立 | `patterns/registry/sequence.yaml:394` 才是 `unspecified:` 段头，`:406` fiscal_year_reset、`:411` timezone_attribution 均在其下；仅 `:415` 出现「unpinned this version」，fiscal_year_reset（`:407-410`）未写该词 | 已改论断（2 处） |
| 7 | ccc#7 双时态第二根轴 | RFC:486-495 未裁决；audit-log:100 只覆盖一根 | 成立 | `RFC-0023…md:486-495` §10.3 三条 ❌；`docs/patterns/audit-log.md:100`「只覆盖其中一根」 | 无改动 |
| 8 | esc1 duration 另批的范围 | D-04/D-19；laravel:151-165；types.go:81-83 | 成立 | `DECISION-JOURNAL.md:58` D-04、`:73` D-19；`templates/laravel/target.yaml:151-165` link 语义；`internal/analytics/types.go:81-83` MaxRequireLinkDays=3650 | 无改动 |
| 9 | esc2 时区无槽 | 5 个 target 无 timezone 槽 | 成立 | `grep -in "timezone\|tz" templates/*/target.yaml` 零命中（5/5）；`templates/laravel-cap/skeleton/config/app.php:68` `'timezone' => 'UTC'`；`examples/crm/scenarios/metrics.yaml:10-12` APP_TIMEZONE | 无改动 |
| 10 | esc3 G14 文档护栏 | appendix-b:163-169；workday:12-14 | 成立 | `spec/appendix-b-open-decisions.md:163-169`「本条保持 pending」；`corpus/systems/workday.md:12-14` WD-02/03/04 | 无改动 |
| 11 | esc4 双源先后需 owner | profile:167-174 vs 0022:315,330；两后端已按前者 | 部分成立 | 结论成立；spec 侧规则块实为 `spec/level-2-profile.md:165-177`（:165「Temporal storage and comparison MUST obey」到 :177）；两 target 引文实 | 已改行号（167-174→167-177） |
| 12 | GAP-0023-1 · blocking 类型闭集只有两值 | RFC:32-45 两行；:38,539 D9 | 成立 | `RFC-0023…md:43-45` 类型表仅 date/datetime 两行；`:38`「duration…推迟」；`:539` D9；`spec/02-kernel.md:85` 现为 Specified 两值 | 无改动 |
| 13 | GAP-0023-2 · blocking 序语义两份真值 | profile:166-179；gin:203-210；laravel:249-256 | 部分成立 | 结论成立；规则块实际是 `spec/level-2-profile.md:165-177`；`templates/gin/target.yaml:203-210` cel_types date/datetime=string、`templates/laravel/target.yaml:249-256` 同；`internal/expression/expression.go:22-26` 只有 bool/int/string | 已改行号（166-179→165-177） |
| 14 | GAP-0023-3 · major 周口径 | 「gin:157-159 用 SQLite 对 laravel:138-140 用 MySQL」 | 部分成立 | 行号属实但框架错：两文件 `week` 臂**各自并列 sqlite 与 mysql 两方言**（`gin:157-159`、`laravel:138-140` 同形 `%Y-%W` / `%Y-%u`），不存在「gin=SQLite、laravel=MySQL」的分工；「两套编号口径、均非 ISO」成立 | 已改论断 |
| 15 | GAP-0023-4 · major quarter 窗口 | reporting.go:119 vs 121；PAT-RPT-024:256-258 | 成立 | `internal/pattern/reporting.go:119` 无 quarter、`:121` 有；`:256-258` PAT-RPT-024；RFC-0018:152 offset 仅 calendar | 无改动 |
| 16 | GAP-0023-5 · major 跨字段校验 | closedset:191 八值；RFC-0022:342-346 | 成立 | `internal/conformance/closedset_v2_test.go:191` 逐字八值；`patterns/registry/validation.yaml` 存在且 :40 用 CEL；RFC-0022:342-346 C1/C2/C5 | 无改动 |
| 17 | GAP-0023-6 · major 自动时间戳 | lifecycle:31；spec/05:229；appendix-b:20 | 成立 | `docs/patterns/lifecycle.md:31`「那是 actions:（ActionRule…）」；`spec/05-actions-and-capabilities.md:229` ActionRule Unspecified；`appendix-b:20` G2 pending；RFC:554-556 MUST NOT 填充 | 无改动 |
| 18 | GAP-0023-7 · major 双源残留 | README:44,46,73；RFC-0015:183；RFC-0019:48；scope:66；07:131；appendix-a:35-47 | 成立 | 六处逐行命中；`spec/01-scope-and-model.md:66`「时态 / effective dating 数据模型（G14）」；`spec/07-conformance.md:131`；`appendix-a-traceability.md:47` 仅 effective_dating | 无改动 |
| 19 | GAP-0023-8 · major 日历边界 | lower/reporting.go:112-116；RFC-0018:154；RFC-0023:458-459 | 成立 | `internal/lower/reporting.go:112-114`「a month is not thirty days」；RFC-0018:154 引 `SC/internal/pass/window_bounds_test.go`；RFC:458 TIMESTAMP 2038 | 无改动 |
| 20 | GAP-0023-9 · minor Go layout 入规范 | window.go:122-123；profile:168；kernel:85 | 成立 | `internal/analytics/window.go:122-123` `LayoutDate`/`LayoutDateTime`；`spec/level-2-profile.md:168` 逐字 `2006-01-02`；`spec/02-kernel.md:85`「SQLite = TEXT」 | 无改动 |
| 21 | GAP-0023-10 · minor 显示格式 | RFC-0007:51,116；profile:21；date/form_item:2 | 成立 | `templates/vue/overlays/fields/date/form_item.vue.jet:2` `format="YYYY-MM-DD" value-type="YYYY-MM-DD"`；其余两处见 #4 | 无改动 |
| 22 | GAP-0023-11 · minor 路径漂移 | RFC:404、467-469；gin:92-93 等 | 成立 | `RFC-0023…md:404` 引 `templates/laravel.v2/target.v2.yaml:169-181`；`:467-469` 三行同用 `.v2`；现行 `templates/gin/target.yaml:92-93` date/datetime TEXT | 无改动 |
| 23 | 场景 A date+bucket 顺畅 | business.ir.yaml:53；reporting.go:115/121 | 成立 | `conformance/extensions/analytics.x6/input/business.ir.yaml:53` `type: date`；`:84` `closed_on: date`；reporting.go:115 temporalFieldTypes、:121 reportBuckets | 无改动 |
| 24 | 场景 B 季度/账期写不出 | reporting.go:119 vs 121；RFC-0018:152 | 成立 | 同 #15；`reportBuckets` 含 quarter 而 `reportPeriods` 不含 | 无改动 |
| 25 | 场景 C 时区不可表达 | RFC:359-360；profile:167-173；:532 | 成立 | 要求 1 的 MUST 拒绝在 `spec/level-2-profile.md:167-173`（不含要求 2 的 :174-177）；RFC:532 D2 | 已改行号（167-174→167-173，1 处） |
| 26 | 偏门 1 SLA 时限 | servicenow:44；RFC:38,539；laravel:151-165；types.go:81-83 | 成立 | `corpus/systems/servicenow.md:44` SN-33 逐字「适用条件 + 时限 + 启动/暂停/停止」；其余同 #8 | 无改动 |
| 27 | 偏门 2 双时态 Pattern 侧 | appendix-b:175-189（G15）；ledger:36,147；audit-log:100；lifecycle:31 | 部分成立 | G15 正文实为 `spec/appendix-b-open-decisions.md:173-186`（:187-189 为分隔线/空行）；ledger.md:36/147、audit-log.md:100、lifecycle.md:31 均实 | 已改行号（175-189→175-186） |
| 28 | 偏门 3 年月 + 时间触发 | 「erpnext.md:41 EN-41」「odoo.md:37 OD-26/OD-27」；sequence 两条明写 unpinned | 部分成立 | EN-41 确实存在但不在 :41——`corpus/systems/erpnext.md:47`「hooks.py…scheduler_events…时间触发器（G4）第三个样本」（`:41` 是 EN-33 后的空行）；「编号前缀含日期+按年重置」实为 `:17` EN-07；OD-27 在 `odoo.md:38`（:37 为 OD-26）；sequence 见 #6 | 已改行号（41→47，并补 EN-07/17；37→37-38）+ 已改论断（unpinned） |
| 29 | 场景/§5 的 profile 区间抽样 | 166-179、167-174 | 部分成立 | `spec/level-2-profile.md:165` 起句、`:167-173` 要求 1、`:174-177` 要求 2；原区间把 :178 空行与 :179 起的 `physical column type`（D4，非 §6.7）算入 | 已改行号（→165-177 / 167-173） |
| 30 | 版本门误判专查 | 有无把 0023 规则当 0015/0017 既有条款 | 成立（无误判） | `RFC-0007…md:340` 明记「0.5 已被 RFC-0023 占用」；RFC-0015/0017 全文无 date/datetime 承载条款；BIR 0.5 门控与 D8 口径一致 | 无改动 |

| 31 | 新查（lead 提示）：`KERN-009` 一码多义 | 原报告未涉及 | 成立（码注册义与用法不一致） | `internal/diagnostic/codes.go:63` 注册义只有「field type outside the closed type set / target on non-reference」；`internal/bir/field_types.go` 全文 38 次出现、35 处 `add("KERN-009", …)` 调用，其中 190-242 有 10 处报 units/currencies 的 standard/members/unit/to_base/scale，318-328 又报 currency/unit/scale 与类型不互斥——注册义不覆盖这些条件；RFC-0023 T3（`:441`）正把「`date` 携带 currency/unit/scale」判给 `KERN-009` | 已加说明（见下），不改判定 |

本节小结：成立 23 / 部分成立 8 / 不成立 0；verdict 保持 pass-with-gaps，理由：两条 blocking（类型闭集只两值、比较序两份真值）均由 spec 正文与两份 RFC 的并存原文坐实，本轮只修引文与「未预置/未含」的措辞，未推翻任何缺口。跨版本门未发现误判：0015/0017 未被当作 0023 规则的既有条款，反向亦无。

**KERN-009 专项（lead 提示复验）：** 该码当前是「一个码承担多义」——注册表 `internal/diagnostic/codes.go:63` 只声明类型闭集/reference target 两义，而单位与币种校验（`internal/bir/field_types.go:190-242`，10 处调用）及类型参数互斥（`:318-328`，3 处）全部复用它。RFC-0023 只在 T3（`:441`）触及该码，故不改变本报告的 D6 给分；但若实现批次按 T3 验收，读者会以为 `KERN-009` 只报闭集溢出，实际它同时报 units 表语义错——建议在 `spec/06` 的码表或 T3 备注中补一句「KERN-009 亦承载类型参数的语义校验」。同批实测到两处行漂移：RFC-0023 §6.6 引「早退分支 `internal/bir/field_types.go:258-274`、版本检查 `:275`」，现早退在 `:316-331`、复合版本门在 `:332-336`，而该节要求新增的 temporal 门控已落在 `:306-315`（`PROC-001`）；T3 引「`:259-273` 已覆盖」现指向 currencies 表校验块，非 date 参数早退。T3 的待确认项亦可答：早退分支只查 currency/unit/scale，`required` 不被拒。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
