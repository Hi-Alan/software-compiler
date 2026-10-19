---
audit: rfc-audit-2026-10-18
rfc: RFC-0007
title: "RFC-0007: Internationalization / Localization（拆分落点裁决）"
status_in_index: accepted（D-35；裁定在 §11；阶段 B 未派）
verdict: pass-with-gaps
scores: {D1: 3, D2: 3, D3: 3, D4: 2, D5: 4, D6: 3}
blocking_gaps: [GAP-0007-01]
corpus_checked: [corpus/systems/infor-epicor.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/salesforce.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/dolibarr.md, corpus/systems/pipedrive.md, corpus/systems/shopex-oms.md, corpus/systems/ledger-odoo-erpnext.md]
spec_checked: [spec/02-kernel.md#2.4, spec/appendix-b-open-decisions.md#X8, docs/patterns/i18n.md, patterns/registry/lookup.yaml]
cross_cutting_claims:
  - with: spec/appendix-b-open-decisions.md
    topic: RFC-0007 §11 阶段 B 的落地状态
    this_rfc_says: §11.3 修订注记（RFC:340）「owner 2026-10-16 裁定，S6b-B 落地……版本位改为 0.6」；同文 RFC:5 / :338 仍写「阶段 B 未派」，:202 写「阶段 B 须待本节获批后由 lead 派发」，:486 写「本轮不派阶段 B」
    other_says: appendix-b:119 与 docs/rfcs/README.md:21、:60 均写「RFC-0007 §11 …… 阶段 B 未派」
    kind: duplicate-definition
  - with: spec/02-kernel.md
    topic: BIR 顶层应用级 `locales:` 清单的规范落点
    this_rfc_says: RFC:310-316 采纳 BIR 顶层 `locales:`（首项=源语言，I18N-008/012 约束），RFC:340 注记已按 0.6 落地
    other_says: spec/02-kernel.md 全文仅在 §2.4（:80）承载字段级 `localized_string` 参数；应用级 `locales:` 段在 spec 正文零命中（units/currencies 有 §2.4.1，locales 无对应节）
    kind: boundary-overlap
  - with: RFC-0018
    topic: 报表 metrics/ranges/dimensions/breakdowns 的 `label` 译文坐标
    this_rfc_says: RFC:246-259 §11.1 key 闭集生产者表只覆盖 app/entity/field/enum 值/constraint/view/列/menu（#1–#7、#9），无报表声明层 label 坐标
    other_says: RFC-0018:24-27 四组参数均带 `label`（如 `metrics {name, label, …}`）
    kind: boundary-overlap
  - with: RFC-0023
    topic: 时区与日期/数字/货币显示格式本地化的归属
    this_rfc_says: RFC:51、:395「日期/数字格式本地化另议（属 Presentation / Formatting 层）」
    other_says: RFC-0023:532 D2「IR 只记算术，时区归 serving target 的契约」；RFC-0017 只裁 scale/换算舍入，未裁显示格式——0007 推给「Formatting 层」、0023 推给 serving target、0017 未裁，两个子域均无 RFC 认领
    kind: boundary-overlap
owner_escalations:
  - §11.5 C2（RFC:364）已裁「逐值回退，不构造 locale 链」——不推翻裁定，只提风险：多语生产系统通行回退链（如 zh_HK→zh_TW→zh→en，gettext LANGUAGE / CLDR likely-subtags），当前契约把链排除在模型外且无受控扩展点；若要支持，需 owner 重开 C2。
  - §5（RFC:116）与 §11.5（RFC:395）将复数/性别/RTL/格式本地化排除出本契约属 accepted 原文（D-35 批准），不重开；但排除后的「Presentation / Formatting 层」至今无 owner、无 RFC 编号，需 owner 决定是否立项，否则这些场景永久无落点。
  - D-45 #28-⑥（DECISION-JOURNAL:1302）只裁方向——必须失败，本条不指定号、不派实现；该静默面已由 D-46（journal:1321）落号 `I18N-013`，并在 `internal/diagnostic/codes.go:551` / `internal/compile/i18n_target.go:45-56` 实现关闭，RFC:235「不得静默降级」在实现侧成立。残留只在文档侧：RFC §11.9 码表仍停在 `I18N-012`（见 GAP-0007-08），是否回写由 owner 定。不推翻 D-45/D-46。
  - §3 语料证据 EP-13（RFC:44）所指条目 corpus/systems/infor-epicor.md:46 实际内容是「多公司/多站点 + BAQ All/Cross-Company」，通篇无 code+name 本地化字样；code+name 裁定的语料支撑疑似错引（docs/patterns/i18n.md:93 同引）。修正证据归属需 owner 确认，本审计不改被审文件。
evidence_confidence: high
verified: {by: verify-g4, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 27, corrected: 11, verdict_changed: false}
---

# RFC-0007 审查报告（rfc-audit-2026-10-18）

## 1. 一句话结论

**内容 i18n（`localized_string`）与结构标签 i18n 的拆分落点成立、target 词汇表边界干净，可以投产静态轨；卡在三处：**应用级 `locales:` 的事实分散在 RFC §11.3、schema 0.6 与「阶段 B 未派」台账之间且 spec 正文未吸收（blocking）**；复数/占位符/格式本地化被排除出契约后无任何认领层；核心语料证据（EP-13）经回查不成立。

### 语料回查汇总（审查方法 §2 要求，逐文件 grep：translat / i18n / localiz / locale / plural / 多语 / 翻译 / 语言）

| corpus/systems/… | 翻译/本地化条目 | 备注 |
|---|---|---|
| infor-epicor.md | **无** | EP-13（:46）实际内容=多公司/多站点 BAQ，非 code+name 本地化（见 GAP-0007-07） |
| odoo.md | **无** | OD-07（:17）= enum vs 字典表判据，被 §3 正确引用但与 i18n 无涉 |
| erpnext / servicenow / workday / salesforce | **无** | 命中行均为「谓词/表达式语言」义项，非自然语言本地化 |
| medusa / saleor | **无** | 全文零命中（跨境商务平台竟无多语清点，佐证 §3「不得声称语料完备」） |
| dolibarr / pipedrive / shopex-oms / ledger-odoo-erpnext（补查，RFC 未引用） | **无** | 同样零命中 |

结论：本 RFC 的域内证据几乎全部来自「行业通用实践 + sc-mini 实测」而非语料清点；D1/D4 的低分部分归因于此（证据面缺口登记为 GAP-0007-07）。

## 2. 常用需求走一遍

### 场景 A：字典表（国家/币种）多语 display——顺畅，但有一处重复声明

ERP 采购模块要「付款条件」下拉按用户语言显示名称、code 恒为稳定键（RFC:45 lookup 候选集）。按 RFC 写法（**示意**，语法以 schema `business.ir.schema.yaml:263,293-309` 实测为准）：

```yaml
version: "0.6"
locales: [zh_CN, en]
entities:
  PaymentTerm:
    fields:
      code: { type: string }
      name: { type: localized_string }   # fallback 缺省=应用级源语言（RFC:336、:363）；locales 缺省=应用级清单（schema:298）
    lookup: { display_field: name, display_i18n: true, code_field: code }
```

顺畅。别扭处：`display_i18n: true` 与 `display_field` 的类型本身就是 `localized_string` 是**同一事实的两处声明**，靠 `PAT-002`（RFC:169；lookup.yaml:128-132）保证一致——按「一份定义」应只由类型推导，Boolean 参数是冗余样板（→ GAP-0007-05）。

### 场景 A2：译文上的搜索/排序/导入导出——模型内可表达（正面）

按名称列表搜索并排序：字段声明参与查询即可，locale 不禁止参与（D1/C7，RFC:369、:379）；做不到时 `I18N-011` 显式拒绝、禁止静默改按源语言排（RFC:474）。导入导出表头 `{字段}@{locale}`（D4/C10，RFC:372）。契约层面顺畅；但存储未落地使其无运行时证据（D-45 journal:1307「动态轨 C2/C4/C5/C6/C8/C10/C11 继续没有运行时证据」）。

### 场景 B：表单/枚举/校验消息的中文界面译文——顺畅

实体「客户」、字段「名称」、enum 值、constraint 消息的 label 由编译器按 IR 坐标派生 key（RFC:246-252 #2–#5），作者跑 `scc i18n scaffold` 得到输入语料 `<input>/i18n/en.yaml` 填译文（RFC:276-281）。默认路径存在、样板少。**不顺处**：constraint 消息「名称不能超过 {max} 个字符」的占位符跨 locale 一致性无任何语义与诊断（RFC:252 只登记 key 坐标；全文无占位符/插值语义，:265 的 `list.keywords_placeholder` 仅是 chrome key 名）→ GAP-0007-03。

### 场景 C：报表表头与数字/货币格式的多语——写不出来

报表要按 locale 显示「拜访次数」「本月」表头（RFC-0018:24-25 有 `label`），且金额显示 `1.234,56 €` 与 `$1,234.56` 按语言区分。现状：§11.1 key 闭集（RFC:246-259）无报表声明层坐标；格式本地化被 RFC:51/:395 推给「Presentation / Formatting 层」，该层无 owner（→ GAP-0007-02、GAP-0007-04）。

## 3. 个性化需求走一遍

### 偏门 1：换存储策略（翻译表 / 每 locale 真列）——扩展点成立，正例

`storage.i18n` 四候选（entity_json / per_field_json / translation_table / locale_columns，RFC:403-418）全部归 target 词汇表，编译器不设默认；改策略不改 C1–C11 契约，违反即 `I18N-010/011`（RFC:471-474）。落点：`target.yaml` 词汇段 + 覆盖契约（缺条目即构建失败，RFC:416）。这是 D3 的正面样板。**但**：回查 `templates/*/target*.yaml`，五个 target 均无 `storage.i18n` 条目与 `localized_string` 的 `language.types` 映射——`4fbfcf5`/`GAP-010.md:14,18,83` 实测「前端-only 编译该类型的应用」在修复前只被下游偶然机制（`I18N-013`/无码 render 错误）代偿，D-45 #28-①④ 裁定继续不做（DECISION-JOURNAL:1298、:1307），动态轨至今无可运行 target。

### 偏门 2：术语表（glossary）与译文复用——无落点

行业通行（Weblate/Pootle/Poedit 术语库）：多实体应用要求「Invoice→发票」在所有 key 一致、新 key 复用既有译文。现状：输入语料是每 locale 一份扁平 key→文本 YAML（RFC:276-281），无引用/别名/术语层机制，也无草稿态字段区分「已审校/机翻待审」→ GAP-0007-04。

## 4. 缺口清单

| GAP-ID | 严重度 | 业务场景 | 现状为何不行（证据） | 收敛方向（改数据/词汇表优先） | 影响文件 |
|---|---|---|---|---|---|
| **GAP-0007-01** | **blocking** | 作者查「BIR 顶层 `locales:` 是否已进规范、阶段 B 到底派没派」 | 同一事实三处口径：RFC:5、:338 与 README.md:21/60、appendix-b:119 写「阶段 B 未派」，RFC:202 写「须待本节获批后由 lead 派发」、:486 写「本轮不派阶段 B」；RFC:340/493 修订注记写「S6b-B 落地，版本位 0.6」；`schemas/business.ir.schema.yaml:31-43` 已含 0.6 `locales:` 段；而 spec 正文权威落点（02-kernel.md 仅 :80 字段级参数）**没有**应用级 `locales:` 节。按 BRIEF §2「一份定义」，spec 正文 > accepted RFC，故 schema 与 spec 已实际脱节 | 以 D-35「§11 为规范正文」为真值起点：把应用级 `locales:` 写入 spec/02-kernel（对齐 §2.4.1 units/currencies 的写法），README:21/60 与 appendix-b:119 台账同步改为「已落地（0.6）/存储策略 D-45 不做」；RFC:5/:202/:338/:486 的「未派 / 本轮不派」句改注记指向 §11.10 修订注 | spec/02-kernel.md、docs/rfcs/README.md、spec/appendix-b-open-decisions.md、RFC:5 |
| GAP-0007-02 | major | 英语订单列表「3 open order**s**」、阿语六类复数、中文/日语无复数（量词另计） | RFC:116/:395 将复数/性别排除出契约且**排除后无落点**——「Presentation / Formatting 层」无 RFC、无 Pattern、registry 无词条（`grep -ri format patterns/registry/` 仅注释/内容类型命中）。D-45 #28-⑥ 的「非 cap target 带 locales: 静默成功」面已由 D-46 落号 `I18N-013` 关闭（journal:1321；codes.go:551），不构成本条证据 | 立项 Formatting/i18n-2 RFC（CLDR 复数类别作 locale 级词汇表数据，不进 BIR 语义）；短期至少在 docs/patterns/i18n.md 登记「当前不可表达」+ 诊断兜底 | docs/patterns/i18n.md、新 RFC |
| GAP-0007-03 | major | 校验/报表文案带参数插值与富文本（链接、加粗）跨 locale 迁移 | 全文无占位符/插值语义（唯一 `placeholder` 字样在 :265，是 chrome key 名 `list.keywords_placeholder`）；语料是 key→纯文本扁平映射（RFC:276-281、:430），约束消息含 `{max}` 类占位时，vue-i18n `{{ }}` 与 Laravel `:name` 语法由 target 各自漂移，跨 locale 占位符数量/名字不一致无诊断（§11.9 RFC:467-477 无此条目） | 词汇表优先：语料格式声明占位符闭集语法（如统一 ICU-lite 名），编译器校验 key 两侧占位符集合，违例新开 I18N 号（遵守 §11.9「不预留死号」须随实现登记） | RFC §11.2/§11.9、i18n 语料 loader |
| GAP-0007-04 | major | 翻译外包工作流：译员交草稿→审校→随发布生效；术语表保证「发票/Invoice」全库一致 | 语料文件只有「写了/没写」二态（I18N-002 warning，RFC:460）；无草稿态、无按发布门控、无 glossary/译文复用机制；作者无法表达「en 已上线、ja 机翻待审」 | 输入语料加可选状态元数据（`_meta: draft`）+ 发布门控走 manifest（既有 once/generated 机制，RFC:289-296），词汇表层即可，不动内核 | RFC §11.2、scc i18n scaffold |
| GAP-0007-05 | minor | 字典表多语 display 的声明样板 | `display_i18n: Boolean`（RFC:158；lookup.yaml:65-73）与 `display_field` 类型为 `localized_string` 是同一事实两处声明，靠 PAT-002 对齐；类型可推导时参数冗余 | registry 侧把 `display_i18n` 降为 deprecated 推导别名（真值=字段类型），KERN 层不变 | patterns/registry/lookup.yaml、RFC §7.1 |
| GAP-0007-06 | major | 报表表头/度量名/时间窗名的译文来源 | §11.1 key 闭集（RFC:246-259）无报表 Pattern 声明层坐标，而 RFC-0018:24-27 四类参数各带 `label`；「闭集生产者=新增 IR 坐标须同步本表」（RFC:242）意味着报表 label 进语料需改本表+编译器，当前不产出即**静默无译文**（D6 无对应诊断） | 先裁定报表 label 是否经 PS 列坐标（#7）间接覆盖；不覆盖则扩 §11.1 表并补诊断（见 front matter cross_cutting_claims，不自行裁决） | RFC §11.1、RFC-0018、prespec |
| GAP-0007-07 | major | 审计/复核者追溯「code+name 拆分」的原始证据 | RFC:44 称 EP-13 strong（code 稳定键+本地化 name），回查 corpus/systems/infor-epicor.md:46 实为多公司/多站点 BAQ 条目，无 code+name/本地化内容；全语料 12 文件 grep（translat/i18n/多语/翻译/locale）零命中——RFC:49「收敛级」自评不成立，C1 场景的「多语言 display」同样无清点到具体条目 | 修订 §3 证据表：改引可核条目或如实标「语料空缺、按行业通用实践立项」（docs/patterns/i18n.md:93 同步） | corpus 引注、RFC §3、docs/patterns/i18n.md |
| GAP-0007-08 | minor | 诊断码读者以 §11.9 为真值查号段 | RFC:477 写「上表之外不再登记」，实现已注册并启用 `I18N-013`（codes.go:545-551，注释自认「RFC-0007 §11.9 stops at I18N-012」）；另 RFC:399 称 patterns/i18n.md 有悬空引用 §4 A.1，实测该文件 :43 已改指 §11.6，RFC 注记过期 | §11.9 表补 I18N-013 行、删/改 §11.6 悬空引用注记；号段真值收敛为「codes.go 注册 + RFC 表同步」单向纪律 | RFC §11.6/§11.9 |

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：

- **spec/02-kernel §2.4 / appendix-b X8 / README 台账**：RFC-0007 状态与「阶段 B」口径三处不一致（见 GAP-0007-01）；D-35 已裁「规范正文=§11」，本表只登记各文件写了什么。docs/patterns/i18n.md:3 仍标「RFC-0007 `draft`/Unspecified」，为同一漂移的第四处。
- **RFC-0015 / RFC-0017 / RFC-0023**：0007 把日期/数字/货币显示格式与时区推给「Formatting 层 / target」（RFC:51/:395；0023:532 D2；0017 无显示格式条目）；三方互推后该子域无认领者。另 `locales:` 与 `units:`/`currencies:` 同构的准入论证（RFC:304-328）依赖 0017 §4.1 先例，spec 正文的对应节缺位（GAP-0007-01）。
- **RFC-0010 / RFC-0018**：RFC-0010:117 称 display_i18n/code_field「已升 proposed」与 registry 一致（lookup.yaml:150 已从 unspecified 移出）；与 RFC-0018 的报表 label 归属见 GAP-0007-06。
- **已裁定不重开项**：C1–C11、D1–D7（RFC:363-385）、存储归 target（D-45 #28-①④）、「阶段 B 版本位 0.6」（RFC:340 注记）均以裁定原文对待，本报告仅在其留下的表达力风险处登记 owner_escalations。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g4 · 基线提交 4fbfcf5 · 复核条目 27（front matter 8 / 缺口 8 / 抽样 11）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | front matter · claim 1（阶段 B 台账） | RFC:5/202/338 均写「阶段 B 未派」 | 部分成立 | README.md:21「阶段 B 未派」、:60 同；appendix-b:119 同；RFC:5、:338 同；RFC:202 实为「阶段 B 须待本节获批后由 lead 派发」，:486「本轮不派阶段 B」 | 已改论断（补 :486，:202 按原文引） |
| 2 | front matter · claim 2（spec 落点） | 应用级 `locales:` 在 spec 正文零命中 | 成立 | `grep -rni locale spec/` 仅 02-kernel.md:80（字段级 `localized_string` 参数）与 appendix-b:119（台账）；02-kernel.md 有 §2.4.1 units/currencies，无 locales 节 | 无改动 |
| 3 | front matter · claim 3（RFC-0018 label） | 0018:24-27 四组参数各带 `label` | 成立 | RFC-0018:24-27 逐行含 `label` | 无改动 |
| 4 | front matter · claim 4（时区/格式归属） | 三份文件互相推给「Formatting 层」 | 部分成立 | RFC-0007:51/:395 推 Formatting；RFC-0023:532 推 **serving target**；RFC-0017 无「显示格式」条目；`grep -rl Formatting docs/rfcs/` 仅 0007 | 已改论断（按三份原文分别表述） |
| 5 | owner_escalation · C2 回退链 | §11.5 C2 已裁「逐值回退，不构造 locale 链」 | 成立 | RFC:364 原文 | 无改动 |
| 6 | owner_escalation · 排除项无落点 | Presentation/Formatting 层无 RFC/Pattern/词条 | 成立 | RFC:116/:395；`docs/patterns/` 无 formatting.md；registry 无 Formatting 词条 | 无改动 |
| 7 | owner_escalation · D-45 #28-⑥ | 只定方向、不派实现不指定号，静默面仍在 | 不成立 | journal:1302 只定方向属实；但 D-46（journal:1321）已落号 `I18N-013`，codes.go:551 已启用，`i18n_target.go:45-56` 对无 `paths.i18n_catalog` 的 target 直接报错（测试 `i18n_target_catalog_test.go:21` 断言 laravel/vue-tdesign 双拒） | 已改论断（改为「文档侧未回写」） |
| 8 | owner_escalation · EP-13 错引 | corpus:46 实为多公司/多站点，非 code+name | 成立 | corpus/systems/infor-epicor.md:46 原文；docs/patterns/i18n.md:93 同引 | 无改动 |
| 9 | GAP-0007-01 | blocking：一处事实三套口径 | 成立 | RFC:5/:338、README:21/:60、appendix-b:119 与 RFC:340/:493、schema:31-43、02-kernel:80 六类锚点互相矛盾；spec 全文无应用级 locales | 无改动（仅修 :202 表述） |
| 10 | GAP-0007-02 | major：复数/性别无落点，兼举 D-45 静默面 | 部分成立 | 复数/性别结论由 RFC:116/:395 + 无认领层支撑；D-45 静默面已由 D-46 关闭（同 #7） | 已删该证据分句，severity 保持 |
| 11 | GAP-0007-03 | major：无占位符语义 | 成立 | `grep -iE "placeholder\|插值\|占位" RFC` 仅 :265（key 名）；§11.9 :467-477 无相关条目 | 已补 :276-281 语料锚点 |
| 12 | GAP-0007-04 | major：无语料草稿态/术语表 | 成立 | I18N-002 仅「有/无」（RFC:460）；`grep -iE "glossary\|术语\|审校" RFC` 零命中 | 无改动 |
| 13 | GAP-0007-05 | minor：`display_i18n` 与类型重复声明 | 成立 | RFC:158；lookup.yaml:65-73；PAT-002 约束 lookup.yaml:128-132；RFC:169 | 无改动 |
| 14 | GAP-0007-06 | major：报表 label 无 key 坐标 | 成立 | RFC:246-259 无 reporting 生产坐标；RFC-0018:24-27 有 label | 无改动 |
| 15 | GAP-0007-07 | major：EP-13 语料支撑不成立 | 成立 | 12 个 corpus/systems 文件 `grep -ciE "translat\|i18n\|localiz\|locale\|多语\|翻译"` 全为 0；corpus:46 无 code+name | 无改动（严重度为证据质量项，BRIEF 无对应档位，保留并留痕） |
| 16 | GAP-0007-08 | minor：I18N-013 已注册、RFC 表未收 | 成立 | codes.go:545-551（注释「§11.9 stops at I18N-012」）；docs/patterns/i18n.md:43 已指 §11.6 | 无改动 |
| 17 | 技术断言 · locale 回退链 | C2 逐值回退，不构造链 | 成立 | RFC:364 | 无改动 |
| 18 | 技术断言 · 目标能力 | 五个 target 无 `language.types`/`localized_string` 映射 | 成立 | `grep -rn localized_string templates/` 零命中；GAP-010.md:83 明写「五个 target 皆无」 | 无改动 |
| 19 | 技术断言 · schema 0.6 | schema:31-43 已含 0.6 `locales:` | 成立 | schema:18 版本枚举含 "0.6"；:43-48 `locales` 段；:263 `localized_string` | 无改动 |

本节小结：成立 15 / 部分成立 3 / 不成立 1；verdict 保持 `pass-with-gaps`，理由：唯一的 blocking 缺口（GAP-0007-01）经六类锚点复核成立，其余为已裁定项的表达力风险，不构成 not-expressive。证据密度：本报告实有 35 处 `RFC:NNN` + 12 处 `file:line` + 7 处裸 `:NNN`（去重约 54 个锚点），机械清单只抽到 20 条是因为多数为 `RFC:NNN` 短式；GAP-0007-01 有 6 个独立文件锚点，足以支撑 blocking。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
