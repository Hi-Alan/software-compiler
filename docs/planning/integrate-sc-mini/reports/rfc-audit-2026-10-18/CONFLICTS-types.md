---
cluster: 类型·数值·时间·账本·报表
reports_reviewed: [RFC-0007-review.md, RFC-0015-review.md, RFC-0017-review.md, RFC-0023-review.md, RFC-0003-review.md, RFC-0018-review.md, RFC-0021-review.md, RFC-0022-review.md（仅作对侧取证，不裁决）]
claims_checked: 71（cross_cutting_claims 47 ＋ owner_escalations 24；逐条见 §2）
conflicts_total: 47
verified: 29
rejected: 2
needs_owner: 16
authority_order: Level Profile → spec/ 正文 → 被 Profile 纳入的 accepted RFC（spec/README.md:30-41、docs/rfcs/README.md:42）
---

# 类型·数值·时间·账本·报表簇 · 跨份冲突核实（第三方，2026-10-18）

裁定工具只用仓库现行权威顺序，不新增规则；Profile 未纳入的 accepted RFC 不得增加现行符合性要求（`spec/README.md:40-41`）。
draft RFC（0003/0013/0021）与该顺序无交集，凡只能靠 draft 互证的条目一律 escalate。
本报告所有行号均为本次亲自读取，未采信他人报告中的记忆；未编辑任何 RFC、spec、registry、pattern 或他人报告。

## 1. 冲突表

| ID | 主题 | 涉及文件与行号 | 各方口径（一句原话） | 类型 | 四条内核下的收敛方向 | 状态 | 影响 RFC |
|---|---|---|---|---|---|---|---|
| CONF-T-1 | money/quantity 物理列与修订范围 | `docs/rfcs/RFC-0015-field-type-system.md:21-24,118`；`spec/level-2-profile.md:122-123,126-131`；`docs/rfcs/RFC-0017-unit-conversion.md:8,295-299,398-399`；`docs/rfcs/README.md:31,65` | 0015：「`money` → `<name> decimal(19, scale)`」；0017：「修订范围不止 quantity」 | duplicate-definition | 改文档：RFC-0015 表加 BIR 0.4 修订注记（沿 `spec/08` §4.2 收口为指针），台账 `README:31/65` 改为「quantity 与 money 的 scale/存储均由 0017 修订」 | verified | 0015, 0017 |
| CONF-T-2 | 「存储刻度三份真值互斥」的定性 | `docs/rfcs/RFC-0017-unit-conversion.md:28,226`；`spec/02-kernel.md:117`；`spec/level-2-profile.md:127-128`；`schemas/business.ir.schema.yaml:59-62` | 0017：「存储口径存在三份互斥真值（RFC 说标准刻度、profile 说标准刻度、产物按字段自身单位存）」 | duplicate-definition | 不成立：四份**规范文本**同一口径（标准单位的最小刻度）；`02-kernel.md:82-83` 是列类型留空而非第四种答案。真问题只有 CONF-T-3 一条 | rejected | 0015, 0017 |
| CONF-T-3 | 刻度唯一异质真值在产物侧 | `internal/render/v2/context_fragments.go:208-210`；`templates/laravel/overlays/numeric_input.php.jet:12`；`docs/rfcs/RFC-0017-unit-conversion.md:231-234,425-427,429` | 产物原话：「The lowering passes 10^Scale. Unit conversion metadata is independent.」 | duplicate-definition | 改数据/模板：主列 = 该单位自身 10^scale，`to_base` 只服务换算表达式；同批订正 RFC `:425-427` 自相矛盾的还原算式（1250÷12≠12） | verified | 0017, 0015 |
| CONF-T-4 | 物理列类型由谁声明 | `docs/rfcs/RFC-0015-field-type-system.md:21-24`；`docs/rfcs/RFC-0017-unit-conversion.md:398-399,523`；`docs/rfcs/RFC-0023-bir-temporal-types.md:47`；`spec/02-kernel.md:85` | 0023：「**物理列类型由 target 声明**（D4）」 | boundary-overlap | 权威顺序裁不了：Profile 同时容纳两种写法（`02-kernel.md:81` decimal 定死 vs `:85` 交 target）。需 owner 定唯一原则，此后每种新类型不再各自选边 | escalate | 0015, 0017, 0023 |
| CONF-T-5 | date/datetime 比较序语义两份真值 | `docs/rfcs/RFC-0023-bir-temporal-types.md:359-361,375-376,573`；`spec/level-2-profile.md:165-179`；`docs/rfcs/RFC-0022-remaining-bir-concepts.md:315,330,346,501`；`templates/gin/target.yaml:204-210`；`templates/laravel/target.yaml:249-256` | 0022：「2026-10-15 已裁决：Q2 = A（仅有序标量）……字序方案不采纳」；target 注释引 0023 §6.7 反证 `date: string` | ordering-conflict | 依权威顺序：Profile 只裁**存储格式与半开区间**，未裁 CEL 类型环境；owner 后裁的 Q2=A 指向相反运行时行为且两个后端已实装 ⇒ 须 owner 择一并指定批次 | escalate | 0023, 0022 |
| CONF-T-6 | 舍入声明位节号 | `docs/rfcs/RFC-0017-unit-conversion.md:366,368,542,544,659,694,802`；`spec/02-kernel.md:133,211`；`docs/planning/integrate-sc-mini/reports/RFC-0017-batch1-spec.md:22` | RFC 四处要求「新增 **§2.6 数值舍入**」，而 `:211` 的 §2.6 是「约束 `Constraint`」 | terminology-drift | 改文档：RFC 四处改指 §2.4.1/§2.4.2；批次 1 报告已自记「编号偏离」，属未回填 | verified | 0017 |
| CONF-T-7 | 舍入模式粒度 | `spec/02-kernel.md:137-139,152-155`；`docs/rfcs/RFC-0017-unit-conversion.md:306-311,810-811`；`schemas/target.manifest.schema.yaml`（仅 rounding+scale_mode） | 0017：「owner『舍入归 target』裁决并未要求『一个 target 只有一个模式』」 | boundary-overlap | 数据层即可：BIR 增**可选** `rounding`，缺省继承 target。但这是对已裁事项的扩面，需 owner 确认「归 target」是否排斥字段/币种级覆盖 | escalate | 0017 |
| CONF-T-8 | `standard` 不代选 vs 强制最小成员 | `docs/rfcs/RFC-0017-unit-conversion.md:241-245,434-436`；`spec/02-kernel.md:124,128`；`schemas/business.ir.schema.yaml:78-81` | Kernel：「`to_base` 为 1 的成员 MUST 恰好是 `standard`」＋「编译器 MUST NOT 代选」 | terminology-drift | 口径统一：`:128` 的「不代选」实为「不替你挑业务量纲」，结构上已只剩最小成员一种合法；改一句注记即可，非规则冲突 | verified | 0017 |
| CONF-T-9 | 聚合侧量纲责任真空 | `docs/rfcs/RFC-0017-unit-conversion.md:467-474,832`；`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:78,87`；`patterns/registry/reporting.yaml:144-148`；`schemas/business.ir.schema.yaml:59`；`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:87` | 0018：「`unit` 是结果呈现标签：与 RFC-0017 的单位表无耦合……不一致不校验（YAGNI）」 | boundary-overlap | 一处收口：`metric.unit` 改为引用 `units` 成员的受控词汇（registry 词条级），并规定 quantity 聚合按标准刻度、结果按 target rounding 收窄 | verified | 0017, 0018, 0003 |
| CONF-T-10 | `bucket` 同词二义 + reporting↔ledger 互不相识 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:196`；`patterns/registry/ledger.yaml:24-31,365,341-358`；`patterns/registry/reporting.yaml:224-230,481-487` | 0018：「余额/流水作为度量（如『本月入库净额』）的口径无处声明」 | terminology-drift | 词汇表：registry 两处 interactions 互加一行（ledger×multi-company 已有先例 `ledger.yaml:348-352`）；`bucket` 在 `spec/00-conventions.md` §3.2 登记同音异义 | verified | 0018, 0003, 0017 |
| CONF-T-11 | 账本真值三分（参数/不变量/诊断/桶/向量语法） | `docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:113-119,131-137,157-161`；`docs/patterns/ledger.md:36,147-150,177`；`patterns/registry/ledger.yaml:3,24-31,61-93,103-107,209-274,299-310,420-423,433` | registry 自称「Design locked by docs/rfcs/RFC-0003」（`:3`），内容却含 RFC 没有的 3 参数＋I6＋PAT-001＋projected 空缺 | duplicate-definition | 一份定义：schema-prep D11–D15 增量回填 RFC §6，或 RFC 收口为指向 registry 的指针；向量值文法只在 registry 定为规范性 | verified | 0003 |
| CONF-T-12 | 账本蓝本类型与钉子词汇 vs Kernel 类型体系 | `docs/patterns/ledger.md:87-90,150,191`；`patterns/registry/ledger.yaml:487-490,81`；`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:152`；`docs/rfcs/RFC-0015-field-type-system.md:141`；`docs/rfcs/RFC-0017-unit-conversion.md:481-485` | RFC-0003:152 写「与 lifecycle `on_state` 钉过账」，pattern/registry 已按 RFC-0013 §6.2 锁名为 `on_transition` | terminology-drift | 改数据：蓝本桶字段改 `quantity`（或显式登记与 units 表的交互 defer）；`on_state` 一处改指 `on_transition`。两例本轮各报告均未发现。**终检归口结论（2026-10-18 第三轮；本行状态维持 `verified`、不重开编号，详见 §6.2）**：① **现行真值取 `spec/03-patterns.md:62`**（lifecycle 参数 `transitions: {from,to,action}+`，**无 `name`**；同文件 `:206` 记 Level 2 Core 已 Specified 的即 `field/states/initial/transitions`），`docs/patterns/lifecycle.md:99` 与之同口径 ⇒ `RFC-0013:178` 所列三个解析域中今日只有 `states` 与 `transitions[].action` 存在，`transitions[].name` 不存在，`kind: transition` 的钉子**只能对 action 解析**；`RFC-0013` 为 draft（`docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md:5`）、`RFC-0003` 同为 draft，依 `spec/README.md:40-41` 二者均不得增加现行 MUST，`patterns/registry/*`、`docs/patterns/*` 属 rank 4/5，只作既成事实与成本证据。② **名称之问可在文档层判、属改文本级**：`RFC-0003:152` 自注「交互，非本 RFC 锁死语法」⇒ 它是未随 D12 回写的旧名，不是与 `RFC-0013:185` 对立的第二份真值，采 `on_transition`（内核「一份定义」：同一枚钉子不得有两个名字）。③ **是否给变迁补 `name`、钉子可否携带 `events[]` 载荷**（`RFC-0013:179` 纯引用 ↔ `patterns/registry/ledger.yaml:81-82`，且 D12 已把 `events[]` 落地）＝扩 Kernel 词汇／触及已闭合的 L2 Core 参数集 ⇒ 本簇不代裁，由动作簇 `CONF-A-41`（需 owner）与权限簇 `CONF-P-15/P-16` 归 `OWNER-DECISIONS.md` **D-13**，选项 **A**（`(from,action)` 寻址＋纯引用，代价：改 `ledger.yaml` 现有 events 形状）／**B**（给变迁加 `name`＋允许载荷，代价：动 `spec/03-patterns.md:62` 与 Profile 版本演进）；依 §3 第 8 条「跨簇同源项不重复裁决」，本行只登记不重计。④ **桶字段半边为加注级**：`docs/patterns/ledger.md:80` 与 `patterns/registry/ledger.yaml:480` 自标 informative，`spec/02-kernel.md:83` 定 `decimal` 为 Specified，`RFC-0017:481-485` 明许无单位字段保持 `decimal` ⇒ 不判任何一份为「错侧」，缺陷只是未登记与 `units` 表的交互，归 `OWNER-DECISIONS.md` **D-02** 来源列补引。 | verified | 0003, 0015, 0017 |
| CONF-T-13 | 汇率时点 / 金额桶归属交接 | `spec/02-kernel.md:131`；`corpus/erp-crm-patterns.md:80`；`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:87,173` | Kernel：「业务模型 SHOULD 同时记录本币金额并按当时汇率计算（快照 / ledger 机制）」 | ordering-conflict | 权威顺序只能证明 spec 正文赢，但赢的一句把责任交给尚未 accept 的 draft；ledger-valuation 是否承接该 SHOULD 需跨 RFC 仲裁 | escalate | 0003, 0017 |
| CONF-T-14 | 同一累计语义双认领 + 定级不同 | `docs/rfcs/RFC-0021-accumulating-effect.md:180-186,240`；`docs/patterns/ledger.md:191,202`；`docs/patterns/document-flow.md:27,210`；`docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md`（`accumulate\|累计` grep 0 命中） | 0021：「同一『事件改变累计量』语义存在两个认领者」；0003 仅列为 §5 关系项，未进 blocking | boundary-overlap | 依 BRIEF §6「blocking = 语义有二义真值」⇒ 采 0021 的 blocking 定级；收敛为划界表互指（accumulate 限标量对账字段，禁写已声明 ledger 桶），码位用已预留 `PAT-CONFLICT-001`（`RFC-0003:161`） | verified | 0021, 0003 |
| CONF-T-15 | `effects` 两义 / `via` 第五义 | `spec/05-actions-and-capabilities.md:70,76`；`docs/rfcs/RFC-0021-accumulating-effect.md:305`；`docs/rfcs/RFC-0022-remaining-bir-concepts.md:225`；`docs/rfcs/RFC-0021-accumulating-effect.md:98` | spec/05：`effects: EffectTag*`（`database_write` 是 tag）；0021 拟向同文件加第三义 | terminology-drift | 纯词汇表手术：同文件内两义异名；`via` 条目补登 accumulate 的第 5 义（宿主单 reference），补进 0022 GAP-0022-3 的四义清单 | verified | 0021, 0022, 0020 |
| CONF-T-16 | RFC 编号争用 | `patterns/registry/validation.yaml:19`；`patterns/registry/attachment.yaml:17`；`docs/rfcs/README.md:29,31,75-78` | registry 写 `rfc: docs/rfcs/RFC-0017-validation-pattern.md`，该文件不存在（`ls` 已证） | duplicate-definition | 改数据：两条 `rfc:` 改指真实落点或标 `none`；`README:75-78` 的消歧条款只覆盖 0023，需扩到 0015/0017 两处 | verified | 0015, 0017 |
| CONF-T-17 | `integer`/`percent` 规范状态 | `docs/rfcs/RFC-0015-field-type-system.md:104,132`；`spec/02-kernel.md:77,86,88-89`；`spec/level-2-profile.md:20` | RFC-0015：「0.3 是 0.2 的超集。`string`/`integer`/…不受影响」，Kernel 仍把 `integer` 标 **Unspecified** | terminology-drift | 改文档：`:132` 的「不受影响」是兼容性陈述而非状态声明，加一句「状态见 §2.4」；不动 Kernel 闭集 | verified | 0015 |
| CONF-T-18 | 「已入库示例缺 `currency` 与 KERN-009 矛盾」 | `examples/quote-to-cash/business.model.yaml:1-6,135,155`；`docs/rfcs/RFC-0015-field-type-system.md:122`；`examples/procurement/business.ir.yaml:100` | 0015：「已入库的 business.model.yaml:135,155 写了 `type: money` 而没有 currency——与负例直接矛盾」 | duplicate-definition | 不成立：该文件 `:2` 自述「编译器不加载」、`:6` 声明 `version: "0.2"`（money 尚未入闭集），不触发 KERN-009。可编译样本 `procurement:100` 反而四处齐填 `currency`；0015 的 GAP-0015-2/5 以此为据需换证据 | rejected | 0015 |
| CONF-T-19 | 时间粒度闭集不对称 + 半开区间双声明 + 周起点无主 | `docs/rfcs/RFC-0023-bir-temporal-types.md:37,501,537`；`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:150,154,196,208`；`internal/pattern/reporting.go:119,121,257,485`；`templates/laravel/target.yaml:138-140`；`templates/gin/target.yaml:157-159` | 0023：「不重定义该闭集，只解除其可达性」，却同批解禁 bucket | boundary-overlap | 改数据：`reportPeriods` 增 `quarter` 与 bucket 对称；半开区间规则两份文本择一改指；周起点/周编号升为声明（现两引擎用 `%Y-%W`/`%Y-%u`，均非 ISO） | verified | 0023, 0018 |
| CONF-T-20 | 时区归属三处不闭合 | `docs/rfcs/RFC-0023-bir-temporal-types.md:532`；`patterns/registry/sequence.yaml:406-415`；`templates/laravel-cap/skeleton/config/app.php:68`；`examples/crm/scenarios/metrics.yaml:10-12`（5 个 `templates/*/target.yaml` 全文 `timezone` 0 命中，已实测） | 0023：「IR 只记算术，时区归 serving target 的契约」；sequence：`timezone_attribution` 「unpinned this version」 | boundary-overlap | D2 交给 target，但 target 词汇表无槽，真实决策在 skeleton 常量 ⇒ owner 二选一：要求 target 声明时区槽并配缺失诊断，或把「平台只服务 UTC」写进 spec | escalate | 0023, 0007 |
| CONF-T-21 | 显示格式·复数·货币格式子域三推无主 | `docs/rfcs/RFC-0007-i18n-localization.md:51,116,395`；`docs/rfcs/RFC-0023-bir-temporal-types.md:359-360,447`；`spec/level-2-profile.md:21`；`templates/vue/overlays/fields/date/form_item.vue.jet:2` | 0007：「日期/数字格式本地化另议（属 Presentation / Formatting 层）」 | boundary-overlap | 立项与否属 owner（Presentation Spec 已被 Profile 排除，`level-2-profile.md:21`）；短期最小动作：在 `docs/patterns/i18n.md` 登记「当前不可表达」＋widget registry 增可覆盖的 display-format 词条 | escalate | 0007, 0023, 0017 |
| CONF-T-22 | duration 作为字段类型的落点 | `docs/rfcs/RFC-0023-bir-temporal-types.md:38,539`；`docs/rfcs/RFC-0017-unit-conversion.md:832`；`spec/02-kernel.md:98-114`；`corpus/systems/servicenow.md:12`（SN-02 列 Duration 为字段类型）；`templates/laravel/target.yaml:151-165`；`internal/analytics/types.go:81-83` | 0023：「`duration`/`link_days` 推迟到后续独立批次（D9）」 | boundary-overlap | D-04/D-19 已裁不重开；但裁的是分析轨词汇，未答字段类型。owner 若判「永久不入 Kernel」须写明「以 quantity + 时间量纲表达」，同时 units 表要补时间量纲——否则 target 注释里的 1..3650 已自行长成事实语义 | escalate | 0023, 0017 |
| CONF-T-23 | RFC-0007 落地状态与应用级 `locales:` 落点 | `docs/rfcs/RFC-0007-i18n-localization.md:5,202,338,340,493`；`docs/rfcs/README.md:21,60`；`spec/appendix-b-open-decisions.md:46,119`；`docs/patterns/i18n.md:3`；`schemas/business.ir.schema.yaml:31-35,43`；`spec/02-kernel.md`（应用级 `locales:` 全文 0 命中，仅 `:80` 字段级参数） | README/appendix-b 写「§11 阶段 B 未派」，RFC `:340` 写「owner 2026-10-16 裁定，S6b-B 落地……版本位 0.6」 | duplicate-definition | 台账陈旧（D-43 `:1260` 已派 S6b 阶段 B）：四处状态句改为「已落地 0.6」；第二半是真缺口——schema（权威第 4 级）已先行而 spec 正文（第 2 级）无该段，违反 `business.ir.schema.yaml:27-29` 自引的 spec/08 §3.2；按 units/currencies 先例在 `02-kernel.md` 补应用级 `locales:` 节 | verified | 0007 |
| CONF-T-24 | 报表 label 的译文坐标三方错位 | `docs/rfcs/RFC-0007-i18n-localization.md:242,246-259`；`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:24-27,62`；`patterns/registry/reporting.yaml:110-249`（四个子 schema 无 `label` 属性，全文件该词仅 `:148` 一处散文用法） | 0007：§11.1 key 生产者闭集 #1–#7、#9 无报表声明层；0018：`metrics/ranges/dimensions/breakdowns` 四组参数均带 `label` | boundary-overlap | 先裁报表 label 是否经 PS 列坐标（#7）间接覆盖；不覆盖则扩 §11.1 表并补诊断。此条与 0018 自身 GAP-4 是同一缺陷的两面，汇总时合并计数以免重复 | verified | 0007, 0018 |
| CONF-T-25 | 非 cap target 带 `locales:` 静默成功 | `docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:1302`；`docs/rfcs/RFC-0007-i18n-localization.md:235` | D-45 #28-⑥：「方向是必须构建失败……本条不指定号，因此不派实现」 | ordering-conflict | 不推翻 D-45；但 RFC `:235` 的原则句与已知静默面并存 ⇒ owner 决定是补号还是把 `:235` 加例外句，二者必居其一 | escalate | 0007, 0023 |
| CONF-T-26 | 语料错引两则 | `docs/rfcs/RFC-0007-i18n-localization.md:44`；`corpus/systems/infor-epicor.md:46`；`docs/patterns/i18n.md:93`；`docs/rfcs/RFC-0017-unit-conversion.md:109`；`corpus/systems/servicenow.md:12` | 0007：「EP-13 strong（code 稳定键＋本地化 name）」；0017：「ServiceNow 有独立的 *Unit of Measure 表*」 | terminology-drift | 两条均证实引文不成立：EP-13 原文是多公司/多站点 BAQ，无本地化字样；SN-02 只列 Reference/Choice/Journal/Duration/Currency/Date-Time，`unit of measure` grep 0 命中。收敛＝改引可核条目或如实标「语料空缺、按行业通用实践立项」；另 erpnext/odoo 两文件 UoM grep 亦 0 命中 | verified | 0007, 0017 |
| CONF-T-27 | 期间截止 / 锁账 / effective dating 第二轴 | `docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:141-145,165-177`；`docs/patterns/ledger.md:36,37`；`docs/rfcs/RFC-0023-bir-temporal-types.md:486-495`；`spec/appendix-b-open-decisions.md:163-169`；`docs/patterns/audit-log.md:100`；`corpus/systems/workday.md:12-14` | 0003：「锁粒度→Target」（一句带过）；0023：「G14 本体保持 pending」 | boundary-overlap | 三处文件都把「账期封账/倒签截止/生效段」推给下一层，且 `posting_datetime` 单时点无双日期词汇（`ledger.md:36`）。G14/G15 已裁不重开；是否补 defer 行或新增声明位属 owner 扩参权限 | escalate | 0003, 0023 |
| CONF-T-28 | 同一类型在 spec 内两处状态相反（本簇新发现） | `spec/appendix-a-traceability.md:41`；`spec/02-kernel.md:82`；`spec/README.md:38` | appendix-a：`kernel.field.money` = **unspecified / pending**；§2.4：money = **Specified**（0.3.0 + RFC-0015，0.4 起由 0017 修订） | duplicate-definition | 权威顺序可裁：appendix 属 Informative（`spec/README.md:38`）⇒ §2.4 赢。动作＝appendix-a 改行，并补 `decimal`/`quantity`/`address`/`date`/`datetime`/`localized_string` 六个缺失行（现仅有 string/enum/reference）；7 份报告均未登记此条 | verified | 0015, 0017, 0023, 0007 |
| CONF-T-29 | RFC-0015 的 v1 边界句未吸收 RFC-0023 | `docs/rfcs/RFC-0015-field-type-system.md:104,183`（全文 grep `0023` 0 命中）；`docs/rfcs/RFC-0023-bir-temporal-types.md:10`；`spec/02-kernel.md:85` | 0015：「不含 `date`/`datetime`/`percent`/`journal`｜同为 §2.4 Unspecified，列 0.4 候选」；0023：「提升 RFC-0015 §9:183 的 date/datetime 一半」 | duplicate-definition | 改文档：`:104`/`:183` 两行加 0.5 修订注记并指向 RFC-0023（与 `README:65` 的 quantity 注记同批）；Kernel 与 Profile 不动 | verified | 0015, 0023 |
| CONF-T-30 | `EXPR-PROJ-001` 的 severity 两档 | `spec/04-expressions.md:156`；`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:279-280`；`patterns/registry/reporting.yaml:49-50,162,291-293`；`docs/planning/integrate-sc-mini/code-mapping.md:303` | spec 正文：「`EXPR-PROJ-001` \| **info** \| 投影降级：规则无法全层投影」；RFC：「编译期显式 **error**，禁止静默、禁止 fallback」 | duplicate-definition | 顺序上 spec/04（第 2 级）赢，但赢成 info 会在 S7a 前重新引入静默降级，与 owner 2026-10-05 裁决相反 ⇒ 只能 owner 择一（改 spec/04 该行，或撤回 RFC 覆盖）；差异已由 `code-mapping:303` 登记在案 | escalate | 0018 |
| CONF-T-31 | reporting 的 Conformance Level 归属 | `spec/07-conformance.md:41,49-50`；`spec/level-2-profile.md`（grep `reporting\|PAT-RPT\|分析族` 0 命中）；`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:10`；`patterns/registry/reporting.yaml:18` | RFC 表头：「Conformance \| Level 2」；spec/07：「Level 3：+数据/分析族……**Unspecified in this version**」 | ordering-conflict | 权威顺序可裁：Profile 沉默 + spec/07 把本族放 Level 3 ⇒ 依 `spec/README.md:40-41`，未被 Profile 纳入的 accepted RFC 不得增加 Level 2 要求。改 RFC 表头为「Level 3 候选」，registry 的 `level-2-proposed` 措辞本就自洽，保留 | verified | 0018 |
| CONF-T-32 | PAT-RPT-028 阻断对象与 diagnostics 前言 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:314`；`patterns/registry/reporting.yaml:283-284,455-460,311-317` | RFC：「被字段授权裁掉 → error 诊断，阻断**该视图**的投影」；registry：PAT-RPT-028 的对象写成 metric，且前言称「本 block lists the codes this pattern's **Expand** raises」 | duplicate-definition | 台账判 0018「非 spec 正文」（`README:68`）⇒ registry 为唯一落点：RFC §10 改指针，阻断对象择一（建议诊断对象 = metric、后果 = 视图不投影，一句话写明）；前言与 RFC §10 的 DP 投影层检查互斥，改「由 Expand 与 DP 分别提出」 | verified | 0018 |
| CONF-T-33 | `metric.filter` 条目形状只有散文 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:79-81,85`；`patterns/registry/reporting.yaml:149-155`；对照同文件 `:255-264`（请求侧 filter_def 有条目 schema） | RFC 给 `{field: level, op: equals, values: [vip]}` 三元组；registry 的 metric filter 仅散文列举操作子，无 property 定义 | duplicate-definition | 改数据：把 RFC 已裁的 `{field, op, values}` 条目 schema 补进 registry（与 filter_def 同形但词表不同，见 CONF-T-34）；纯补登，不新增规则 | verified | 0018 |
| CONF-T-34 | 操作子词汇三套并存且共用一个诊断码 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:85`；`patterns/registry/reporting.yaml:153-155,261-264,369-374`；`patterns/registry/search.yaml:61-69`；`schemas/business.ir.schema.yaml:397`；`spec/02-kernel.md:211` | metric.filter 长名九 op（`equals/not_equals/…`，`ref_is_sentinel` 有意排除）；请求侧 `filter_def` 短名 `[eq,neq,gt,lt,gte,lte,in]`；search 缺省含 `contains` 家族；Kernel 约束十 op 含 `ref_is_sentinel`——违规同报 `PAT-RPT-011` | terminology-drift | 词汇表手术：三套词各留一处规范文本＋一行互指映射；`PAT-RPT-011` 明文其覆盖域或按域拆号；同音异义登记处与权限簇 CONF-P-13 合并到 `spec/00-conventions.md §3.2`，避免另立第四处 | verified | 0018, 0020 |
| CONF-T-35 | 跨公司/跨分区合并报表归属单向登记 | `patterns/registry/multi-company.yaml:217-220,250`；`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md`（grep `company\|partition\|公司` 0 命中）；`patterns/registry/reporting.yaml:481-487` | multi-company：「Consolidated reporting belongs to the report family—demarcation registered here」；reporting 侧既无 `cross_partition` 字样也不回指对方 | boundary-overlap | 改数据：reporting 的 related_patterns/interactions 补一行回指（先例 `ledger.yaml:348-352`），与 CONF-T-10 同批；实质合并语义仍归 multi-company 的 unpinned topic，本簇不扩权 | verified | 0018, 0003, 0006 |
| CONF-T-36 | 报表表达力出口指向闭集外的机制 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:263,282`；`spec/05-actions-and-capabilities.md:15`；`docs/planning/integrate-sc-mini/00-decision-rfc0018-0019-review-2026-10-05.md:44`；`docs/rfcs/RFC-0021-accumulating-effect.md:55`（F16） | RFC：「对聚合输出的条件属分析轨（S7a）**或 Declared Service**」；spec 正文：「Declared Service **MUST NOT** 出现在 Expression 中」＋决策 2「`usable_in` 单元素闭集 `{action_effect}`，闭集外编译错误」 | boundary-overlap | 权威顺序可裁（spec/05 第 2 级）：RFC 两处「或 Declared Service」删除或加「（S7a 前不可用）」注记，HAVING 需求只留 CEL 轨一条出口；spec 不动 | verified | 0018, 0021 |
| CONF-T-37 | `via` 单向规则与 Expression 轨聚合的接缝未标 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:203,277`；`spec/04-expressions.md:51,57,124` | RFC：「collection 方向 fan out，行会被复制、聚合会翻倍，**不可表达**」；spec/04：`c.map(x, x.amount).sum()` 已定，「仅当 master_detail 边（RFC-0005）」 | boundary-overlap | 两句分处报表 via 链与表达式轨，不矛盾但读者会误读为全局禁止（且 `metric.expression` 的 scope 在 `:277` 未定）⇒ 改文档：`:203` 加一句指针指向 spec/04 §3 的门控聚合 | verified | 0018, 0015 |
| CONF-T-38 | reporting 全域边界条款缺失 | `docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:263,279-281`；`spec/07-conformance.md:50`；`patterns/registry/reporting.yaml:18` | 0018 自己的 escalation：「RFC-0018 未着一字边界条款，导致交叉表/财年/层级汇总三项生产 BI 刚需无处路由」 | boundary-overlap | 边界与批次属扩范围决策，且本族在 Profile 外（CONF-T-31）⇒ 权威顺序无法裁；owner 定「reporting 承担报表全域」还是「仅运营统计面 + S7a 承担其余」 | escalate | 0018 |
| CONF-T-39 | money 卫星列与 mask/storage 的交互未定义 | `docs/rfcs/RFC-0015-field-type-system.md:22-23`（`_currency char(3)` 卫星列）；`docs/patterns/field-security.md:199-202,249-250,7` | 0015 全文无 field-security 交互条款；field-security 示例直接对 `type: money` 字段配 `readable_by`/`mask`，且 `:7` 自陈「`mask`/`storage` 等维度**仍未投影**」 | boundary-overlap | 改文档：在 0015 §4 或 field-security 的交互行登记唯一口径（卫星列随主列降级/隐藏/加密），先例见 `docs/patterns/ledger.md` 与 registry 的 interactions 行；不新增规则 | verified | 0015 |
| CONF-T-40 | 字段类型词条无准入契约 | `docs/rfcs/RFC-0015-field-type-system.md:36`；`docs/rfcs/RFC-0007-i18n-localization.md:61,145`；`docs/rfcs/RFC-0023-bir-temporal-types.md:32-45`；`spec/02-kernel.md:77-89` | 0015：「本 RFC 走**第一类类型**路线：直接在 BIR Kernel `FieldType` 中声明」；0007：`FieldType += localized_string`；0023 再增两型——三次扩法都无准入次序或注册契约 | boundary-overlap | 现行顺序不回答「谁有权扩 Kernel 语法」，而自设准入契约又违反「不得自创新规则」⇒ escalate：owner 定类型词条的唯一落点，之后 percent/journal/integer 才可按同一契约排批 | escalate | 0015, 0007, 0023 |
| CONF-T-41 | 累计侧无事件恒等式，与 I1/Repost 划界不兼容 | `docs/rfcs/RFC-0021-accumulating-effect.md:161-164`；`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:133,143-147`；`patterns/registry/ledger.yaml:78-80` | 0021：「lowering MUST 编译成原子增量 `UPDATE ... SET received_cents = received_cents + :delta`」；0003：I1「`balance.on_hand == Σ hard_journal.delta_on_hand`」＋「序进 Pattern，算法进 Target」 | duplicate-definition | 同一「累计量」两套真相源（原地增量不可重放 vs 流水恒等式可重放）；两 RFC 均 draft、Profile 外 ⇒ 顺序无法裁，owner 定「跨记录累计是否 MUST 可重放」，与 CONF-T-14 同批划界 | escalate | 0021, 0003 |
| CONF-T-42 | `effects` 挂载形状 vs lifecycle 钉子「纯引用」形状 | `docs/rfcs/RFC-0021-accumulating-effect.md:81-90,129-131`；`docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md:78,190,296`；`docs/patterns/ledger.md:190`；`patterns/registry/ledger.yaml:81-93,130-141`；`docs/rfcs/README.md:27,35` | 0013：「新 Pattern 引用 lifecycle 符号 MUST 使用本形状，**MUST NOT 私造参数语法**」（`on: {kind, name, entity?}`）；0021 用 `actions: {name, entity}` enrichment 命中派生 transition 挂载 | boundary-overlap | 与权限簇 CONF-P-16（钉子纯引用 vs 携带载荷）同源，本簇不重复裁决；0013/0021 皆 draft ⇒ 权威顺序无交集，交 owner 与 CONF-P-16 一并定形状归属，之后 ledger.yaml 与 0021 同批改指针 | escalate | 0021, 0013, 0003 |
| CONF-T-43 | CAP-005 语义修订触碰「accepted 未吸收」的 RFC-0020 | `docs/rfcs/RFC-0021-accumulating-effect.md:203,307`；`docs/rfcs/RFC-0020-action-contract.md:106,109`；`docs/rfcs/README.md:70` | 0021：「MUST 修订 CAP-005 为『effects 为空**或**其中条目无可识别变体』」；0020：effects 形状 `[]{service, mode}`、idempotency 推迟；台账标 0020「**accepted 未吸收**」 | ordering-conflict | draft 改 accepted 的码语义而 spec/05 正文与码表未变 ⇒ 顺序既不允许 0021 自领修订，也不宜维持会误判合法声明的现状；owner 决定该修订是否与 0020 阶段 B 同批派发 | escalate | 0021, 0020 |
| CONF-T-44 | 同一事实的两份状态：「待查证」vs「已查清」 | `docs/rfcs/RFC-0021-accumulating-effect.md:14-15,65,288,332,353`；`docs/rfcs/RFC-0021-decision-brief.md:185-191`；`docs/rfcs/README.md:88` | RFC §2：「目标行解析……是否自动施加 tenant 全局 scope——**待查证**」；brief：「此项**已查清**，与 RFC §2 的『待查证』相反——结论：不施加，存在越权写」 | duplicate-definition | 同族两份非规范文档状态互斥，而 RFC §14 Q8（`:353`）已裁「MUST 加分区 scope」⇒ 纯勘误：§2 该行改指针；实然（v1/v2 不加）与应然（MUST 加）分别在 brief 与 §14，本身不冲突 | verified | 0021 |
| CONF-T-45 | 跨记录系统写与 WSB / 字段安全的接缝缺失 | `docs/rfcs/RFC-0021-accumulating-effect.md:353`；`docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md:144-146`；`docs/rfcs/README.md:16` | 0002（accepted）：「WSB MUST **只能收紧**；MUST NOT 作为记录级 deny 剥夺他人已有的 read」；0021 全文未提权限横切，只裁 Q8 分区 scope | boundary-overlap | 补一行划界互指（accumulate 写目标行时 WSB/字段安全是否适用），登记在 pattern/registry 侧；实质裁决移交权限簇报告，本簇不代裁 | verified | 0021, 0002 |
| CONF-T-46 | 冲销词汇两侧不对称 | `docs/patterns/ledger.md:104,108,177`；`docs/rfcs/RFC-0021-accumulating-effect.md:88,239-242`；`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:950,1029-1040` | ledger：「`reverse_hard` 分录 MUST 带 `reversal_link` 回链」；0021：`op` 本轮闭集 **{add}**，方案 D「不改语言、要求手写服务」仅登记为逃生舱 | boundary-overlap | 同一业务动作（冲销/红字）账本侧有词汇、累计侧无落点；D-27/D-31 已裁不重开，剩余唯一开放点是「过渡期是否 MUST 登记 out-of-model-registry」⇒ owner 定 | escalate | 0021, 0003 |
| CONF-T-47 | RFC-0017 §5 仍标「提议，尚未写入 spec/」 | `docs/rfcs/RFC-0017-unit-conversion.md:507-510`；`spec/02-kernel.md:91-158`；`docs/planning/integrate-sc-mini/reports/RFC-0017-batch1-spec.md:22`；`docs/rfcs/README.md:67` | RFC §5 前言：「以下为提议，尚未写入 `spec/`。本 RFC 转 `accepted` 后由实施批次落」；台账与 Kernel 显示 §2.4.1–2.4.2 已落地、RFC 已 accepted | duplicate-definition | 改文档：前言改「已落地，见 `spec/02-kernel.md` §2.4.1–2.4.2（批次 1）」并删提议语，与 CONF-T-6 的节号订正同批；纯文本回填，无规则变更 | verified | 0017 |

## 2. 逐条取证记录（每条 cross_cutting_claims / owner_escalations 一行）

`C*` = cross_cutting_claims，`E*` = owner_escalations；「证实」= 所引原文与行号逐一复现；「不成立」= 读了指定段落而引文/矛盾不存在。

### RFC-0007（C×4 + E×4）
- C7.1 阶段 B 落地状态：证实 → CONF-T-23。读 `RFC-0007:5,202,338` vs `:340,493`、`docs/rfcs/README.md:21,60`、`spec/appendix-b-open-decisions.md:46,119`；另发现第四处陈旧 `docs/patterns/i18n.md:3`（仍标 draft），比报告多一处。
- C7.2 应用级 `locales:` 无 spec 落点：证实 → CONF-T-23。`grep locales spec/02-kernel.md` 仅 `:80` 字段级参数；`schemas/business.ir.schema.yaml:31-35,43` 已有 0.6 段与 `locales` 键。
- C7.3 报表 label 无译文坐标：证实 → CONF-T-24。`RFC-0018:24-27` 四组参数均带 `label`；`RFC-0007:242,246-259` 生产者表无报表项。
- C7.4 显示格式归属互推：证实 → CONF-T-21。`RFC-0007:51,116,395` vs `RFC-0023:532`、`RFC-0017` 只裁 scale/换算舍入。
- E7.1 C2 逐值回退风险：证实（`RFC-0007:364` 原文「逐值回退，不构造 locale 链」）。单一裁定、无反向真值 ⇒ 不入冲突表，仅 owner 风险。
- E7.2 Presentation/Formatting 无 owner：证实 → CONF-T-21（`spec/level-2-profile.md:21` 明文出范围）。
- E7.3 D-45 #28-⑥ vs 原则句：证实 → CONF-T-25（`DECISION-JOURNAL:1302`、`RFC-0007:235` 逐字对上）。
- E7.4 EP-13 错引：引文不成立 → CONF-T-26（`corpus/systems/infor-epicor.md:46` 原文为多公司/多站点 BAQ，无本地化字样；`docs/patterns/i18n.md:93` 同引）。

### RFC-0015（C×8 + E×4）
- C15.1 money/quantity 存储与 scale 缺省：部分成立 → CONF-T-1（成立）／CONF-T-2（「互斥」定性不成立）／CONF-T-3（产物侧异质成立）。读 `RFC-0015:21-24,118`、`RFC-0017:27,280,398-399`。
- C15.2 FieldType 参数表唯一真值：证实 → CONF-T-1 + CONF-T-28。`RFC-0015:19-24` 整表复述；`spec/02-kernel.md:81-84` 为现行文本；`README:46,65` 自认「双源，待收口」。
- C15.3 物理列声明权：证实 → CONF-T-4（escalate）。`RFC-0023:47` 与 `02-kernel.md:85` 逐字对上。
- C15.4 台账低估 0017 修订范围：证实 → CONF-T-1。`README:31,65` vs `RFC-0017:295-299,398`。
- C15.5 `integer` 规范状态：证实 → CONF-T-17。`RFC-0015:132,104` vs `02-kernel.md:88-89`。
- C15.6 RFC 编号争用：证实 → CONF-T-16。`patterns/registry/validation.yaml:19`、`attachment.yaml:17` 所指两文件均不存在（`ls` 复核）。
- C15.7 复合类型 × mask/storage 交互：证实 → CONF-T-39。`docs/patterns/field-security.md:199-202,249-250,7`；0015 全文无该交互条款。
- C15.8 第一类类型路线与 0007 同法、无准入契约：证实 → CONF-T-40。`RFC-0015:36`、`RFC-0007:61,145`。
- E15.1 收口时点需 owner 排期：证实（`README:46,65`）→ CONF-T-1 的排期面，不另立冲突。
- E15.2 物理列声明权原则统一：证实 → CONF-T-4。
- E15.3 台账事实修正：证实 → CONF-T-1。
- E15.4 汇率/久期不重开只提风险：证实 → CONF-T-13 / CONF-T-22（`RFC-0017:493`、`RFC-0023:38,539`）。

### RFC-0017（C×7 + E×3）
- C17.1 刻度三份互斥：定性**不成立** → CONF-T-2；四份规范文本同口径（`RFC-0017:28,226`、`02-kernel.md:117`、`level-2-profile.md:127-128`、`business.ir.schema.yaml:59-62`）。
- C17.1b 产物按字段自身单位 ×10^scale：证实 → CONF-T-3（`context_fragments.go:208-210`、`numeric_input.php.jet:12` 原话逐字）。
- C17.2 §2.6 节号 + money/quantity 列类型空缺：证实 → CONF-T-6 + CONF-T-28（`02-kernel.md:133,211`；`RFC-0017:366,542,659,694,523`）。
- C17.3 被修订方 RFC-0015 未改：证实 → CONF-T-1（`RFC-0015:22-23,118` 仍 `decimal(19, scale)`/`decimal(19,2)`）。
- C17.4 聚合侧量纲：证实 → CONF-T-9（`RFC-0017:467-474` vs `RFC-0018:78,87`、`reporting.yaml:144-148`）。
- C17.5 桶增量量纲：证实 → CONF-T-9（`RFC-0017:190-192` vs `RFC-0003:87,127`）。
- C17.6 物理列声明权：证实 → CONF-T-4。
- C17.7 SN-02「独立 UoM 表」：引文**不成立** → CONF-T-26（`corpus/systems/servicenow.md:12` 无该字样；erpnext/odoo 亦 0 命中）。
- E17.1 舍入 target 级单值：证实 → CONF-T-7（`02-kernel.md:137-139`；`RFC-0017:306-311`）。
- E17.2 `standard` 不代选 vs `to_base==1`：证实 → CONF-T-8；报告引 `02-kernel.md:125` 实为 `:124`（行号偏一）。
- E17.3 `to_base` 零消费可否留台账：证实 → CONF-T-3 与 §4 卡点二（`grep -rn to_base templates/` 0 命中；`RFC-0017-batch2-impl.md:429,431,441`）。

### RFC-0023（C×7 + E×4）
- C23.1 比较序两份真值：证实并**加重** → CONF-T-5（两后端 `cel_types` 明写 `date: string`/`datetime: string` 并注「引 RFC-0023 §6.7」：`templates/gin/target.yaml:204-210`、`templates/laravel/target.yaml:249-256`）。
- C23.2 粒度闭集与半开区间：证实 → CONF-T-19（`reporting.go:119` `reportPeriods` 无 `quarter`、`:121` bucket 有；`RFC-0018:154,196,208`）。
- C23.3 0015 v1 边界句未吸收：证实 → CONF-T-29（`RFC-0015:104,183`，全文 grep `0023` 0 命中）。
- C23.4 显示格式本地化归属：证实 → CONF-T-21。
- C23.5 duration / 时间量纲落点：证实 → CONF-T-22（`RFC-0017:832`、`02-kernel.md:98-114` 无时间量纲）。
- C23.6 时区与账期 unpinned：证实 → CONF-T-20 / CONF-T-27（`patterns/registry/sequence.yaml:406-415` 两 topic 原文「unpinned this version」）。
- C23.7 effective dating 第二轴：证实 → CONF-T-27（`docs/patterns/audit-log.md:100`、`corpus/systems/workday.md:12-14` WD-02/03/04）。
- E23.1 D-04/D-19 只裁分析轨词汇：证实 → CONF-T-22（`DECISION-JOURNAL:58,73`；`templates/laravel/target.yaml:151-165`；`internal/analytics/types.go:81-83`）。
- E23.2 D2 UTC 无声明槽：证实 → CONF-T-20（5 个 `templates/*/target.yaml` `timezone` 0 命中；`laravel-cap/skeleton/config/app.php:68`；`examples/crm/scenarios/metrics.yaml:10-12`）。
- E23.3 G14 pending 下 `effective_on` 合法零诊断：证实 → CONF-T-27（`spec/appendix-b-open-decisions.md:163-169`）。
- E23.4 先后归属需 owner：证实 → CONF-T-5；报告引 `level-2-profile.md:167-174`，实读该两条约束占 `:165-179`（行号偏二，结论不变）。

### RFC-0003（C×5 + E×3）
- C3.1 registry「locked by RFC-0003」vs 参数/不变量/码表三处增量：证实 → CONF-T-11（`RFC-0003:113-119,131-137,157-161` ↔ `ledger.yaml:3,61-93,299-310,433`）。
- C3.2 `projected` 桶是否存在：证实 → CONF-T-11 同族（`RFC-0003:109` ↔ `docs/patterns/ledger.md:69-76,287` ↔ `ledger.yaml:28-31,420-423`）。
- C3.3 跨记录累计落点：证实 → CONF-T-14（`docs/patterns/ledger.md:191` 原话「归本 Pattern 数量账」；`RFC-0021:240` 方案 E 否决；`document-flow.md:27,210` 双侧同判）。
- C3.4 汇率时点归属：证实 → CONF-T-13（`02-kernel.md:131`、`corpus/erp-crm-patterns.md:80` 逐字）。
- C3.5 桶字段类型口径：证实 → CONF-T-12（`docs/patterns/ledger.md:87-90`、`ledger.yaml:487-490` 仍 `type: decimal` ↔ `RFC-0015:141`、`RFC-0017:481-485`）。
- E3.1 锁账/结账截止无落点：证实 → CONF-T-27（`RFC-0003:165-177` defer 表无该行；`docs/patterns/ledger.md:37` 一句带过）。
- E3.2 in_transit 切片成本：证实；单一裁决 + 语料风险提示，无反向真值 ⇒ 不入表（`RFC-0003:108,170`、`corpus/systems/shopex-oms.md:24` SX-10 五桶含「在途」、`docs/patterns/ledger.md:193`）。
- E3.3 汇率责任交接需跨 RFC 仲裁：证实 → CONF-T-13。

### RFC-0018（C×9 + E×3）
- C18.1 `EXPR-PROJ-001` severity 两档：证实 → CONF-T-30（`spec/04-expressions.md:156` = info；`RFC-0018:279` = error；`reporting.yaml:49-50,162,291-293` = error；`code-mapping.md:303` 明文「spec 04 的 info 档被 RFC 覆盖」）。
- C18.2 registry 形状四处（label 属性／filter 条目／PAT-RPT-028 对象／Expand 前言）：证实 → CONF-T-24 / T-33 / T-32（`reporting.yaml:110-249` 无 `label`，该词仅 `:148`；`:149-155` 散文；`:283-284,455-460`；`:311-317`）。
- C18.3 `bucket` 二义 + 互不相识：证实 → CONF-T-10（`ledger.yaml:24-31,365,341-358`、`reporting.yaml:224-230,481-487`）。
- C18.4 `unit`/`dimension` 词汇：证实 → CONF-T-9（`RFC-0017:194-195`、`business.ir.schema.yaml:59`、`RFC-0018:78,87`）。
- C18.5 谓词三套词汇 + PAT-RPT-011 一号两词汇：证实 → CONF-T-34（`RFC-0018:85` 长名九 op；`reporting.yaml:261-264` 短名；`search.yaml:61-69` 含 contains 家族；`business.ir.schema.yaml:397` 十 op 含 `ref_is_sentinel`）。
- C18.6 Conformance Level 归属：证实 → CONF-T-31（`spec/07-conformance.md:41,49-50`；`level-2-profile.md` 全文 `reporting|PAT-RPT|分析族` 0 命中）。
- C18.7 表达力出口指向 Service：证实 → CONF-T-36（`RFC-0018:263,282` vs `spec/05:15` + 决策记录 `:44`）。
- C18.8 跨公司合并报表归属：证实 → CONF-T-35（`multi-company.yaml:217-220,250`；`RFC-0018` 全文 `company|partition|公司` 0 命中）。
- C18.9 collection 聚合与 via 单向：证实但**非互斥** → CONF-T-37（`spec/04:51,57,124` 已定 master_detail 门控聚合；`RFC-0018:203` 只裁报表 via 链）。
- E18.1 全域边界条款缺失：证实 → CONF-T-38（escalate）。
- E18.2 `EXPR-PROJ-001` 唯一落点：证实 → CONF-T-30。
- E18.3 RFC↔registry 收口方向与 label/PAT-RPT-028 拍板：证实 → CONF-T-24 / T-32 / T-33。

### RFC-0021（C×7 + E×3）
- C21.1 「事件→累计量」归属：证实 → CONF-T-14（`RFC-0021:180-186` 允许 integer/decimal/money/quantity；`docs/patterns/ledger.md:191`）。
- C21.2 真相源与恒等式：证实 → CONF-T-41（`RFC-0021:161-164` 原子增量 vs `RFC-0003:133,143-147` I1+Repost 划界）。
- C21.3 `effects` 两义：证实 → CONF-T-15（`spec/05:70,76`；`RFC-0021:305` 修订表）。
- C21.4 挂载语法 vs 钉子形状：证实 → CONF-T-42（`RFC-0013:78,190,296`「MUST NOT 私造参数语法」；`RFC-0021:81-90`；`ledger.yaml:81-93,130-141`）。
- C21.5 CAP-005 修订触碰 accepted：证实 → CONF-T-43（`RFC-0021:203,307`；`RFC-0020:106,109`；`README:70`）。
- C21.6 待查证 vs 已查清：证实 → CONF-T-44（`RFC-0021:65` 与 `decision-brief:185` 原话逐字；`README:88` 定义 brief 为决策材料）。
- C21.7 WSB 接缝：证实 → CONF-T-45（`RFC-0002:144-146`；`RFC-0021:353` 只裁分区 scope）。
- E21.1 冲销词汇两侧不对称：证实 → CONF-T-46（`docs/patterns/ledger.md:104,108,177`；`DECISION-JOURNAL:950,1029-1040`）。
- E21.2 划界条款落点：证实 → CONF-T-14 的落点问题（不另立冲突，需 owner/汇总轮指定文件）。
- E21.3 effects/钉子术语统一交汇总轮：证实 → CONF-T-15 / T-42。

## 3. 审查者口径漂移（建议加注，不改写他人报告）

1. **「互斥」用词膨胀**（0015 §4 GAP-1「三处口径互斥」／0017 §1「三份互斥真值」）：核实后所引规范文本彼此**同口径**（CONF-T-2/T-29 同源）。建议各加一行注记：「版本门控下的两句真话，非互斥；实际缺陷是缺修订注记与产物异质」。
2. **同一现象的定级差**（0021 判 blocking ／ 0003 只列 §5 关系）：按 BRIEF §6「二义真值即 blocking」⇒ 采 0021。建议 0003 加注「该交叠按汇总轮裁定升 blocking」。
3. **0017 对 profile 陈旧行的判断已被批次 2 部分修复**：`RFC-0017-batch2-impl.md:431`（B10）记 profile 的 decimal 行已更新并新增 L2-FTS-001a。建议 0017 加注「B10 已修，现行 profile 与 RFC 同口径」。
4. **0023 与 0022 都称比较序「未实测」但定级不同**：0023 GAP-2 blocking、0022 仅列 §5 交叠。所引行号均真，差异在是否把「target 已按 RFC-0023 实装」算既成事实。建议 0022 加注「C5 现为变更请求而非待办」。
5. **0018 的 Level 2 口径与其自身 GAP-4**：0018 把 `label` 缺失记为本方缺口，0007 把同一缺失记为跨方冲突（CONF-T-24）；汇总时合并计数免双重扣分。另 0018 表头「Conformance Level 2」与 CONF-T-31 的 Profile-外判定相左，建议加注而非改写结论。
6. **行号偏移四处（勘误级）**：0017 引 `02-kernel.md:125`→`:124`；0017 引 `expression.go:31-40`→`:22-26`；0023 引 `level-2-profile.md:167-174`→`:165-179`；0015 引 `RFC-0017:280`（scale 缺省）与 `:295-299` 为同义两处，宜统一。
7. **两条本簇应登未登的真值冲突**：CONF-T-12 的 `on_state`/`on_transition`、CONF-T-28 的 `appendix-a kernel.field.money=unspecified`。建议分别加注到 0003 与 0015/0017/0023 的 §5。
8. **跨簇同源项不重复裁决**：CONF-T-42/T-45 与权限簇 CONF-P-16、CONF-P-4 同源（钉子形状、WSB 收紧）。本簇只登记不代裁，建议两份汇总文件互加指针，避免 owner 收到两套结论。

## 4. 本簇生产可用性判定

**结论：可用一半，投产卡在三条上。**

- **可直接投产**：`date`/`datetime` 本体（Profile `L2-FTS-007` 已纳入、`02-kernel.md:85`、两后端列臂、两前端四件套、bucket 可达）；`currencies` 表与多币种精度（JPY/KWD 已被 golden 锁住）；账本库存切片的默认路径（流水→多桶→软硬分离→调拨/盘点/冲销）；RC-02 型头表标量累计的声明形状。
- **卡点一（类型闭集过窄且无受控扩展点）**：`decimal(19,s)`/`bigint` 之争可版本门控收口，但 `integer`/`percent` 状态未定、时刻/年月/时长无类型、phone/email/富文本全塌成 `string`，且类型词条无准入契约（CONF-T-40）⇒ 每个新类型都要改 Kernel 语法（`RFC-0015:36`、`RFC-0007:61`、`RFC-0023:32-45`）。这是能力面问题，不是文字问题。
- **卡点二（数值三律有法无执行）**：`to_base` 被校验却零消费（换算写不出来）、quantity/money 落 `TypeString`（`internal/pass/expand.go:149-157`、`internal/expression/expression.go:22-26`）使数量谓词静默退化、聚合侧无量纲责任方（CONF-T-9）⇒ 声明层能写、产物不做、且无诊断，是本簇风险最高的一类。
- **卡点三（时间/账本/报表的跨层责任真空）**：比较序两份真值已进运行口径（CONF-T-5）、时区无声明位（CONF-T-20）、显示格式子域三推无主（CONF-T-21）、账期与锁账三处让渡（CONF-T-27）、报表整族在 Profile 外且其诊断 severity 两档（CONF-T-30/31）。这批都需 owner 或新 RFC，非本簇审查权限。

**处置顺序建议**：先收 12 条纯文本/数据级 verified（CONF-T-1/3/6/23/28/29/44/47/32/33/36/37），再排 registry 词条级（T-9/10/12/14/15/16/17/19/24/34/35/39），最后把 16 条 escalate 交 owner 一次拍板；T-2/T-18 两条定性应从缺口清单降为勘误项，不再占用修复排期。

## 5. 计数核对

- 冲突表 47 行：verified 29（T-1,3,6,8,9,10,11,12,14,15,16,17,19,23,24,26,28,29,31,32,33,34,35,36,37,39,44,45,47）／rejected 2（T-2,18）／escalate 16（T-4,5,7,13,20,21,22,25,27,30,38,40,41,42,43,46）＝47。
- 类型分布：boundary-overlap 19、duplicate-definition 15、terminology-drift 8、ordering-conflict 5 ＝47。
- 影响面（按行计，共 90 次提及）：0017 17、0015 13、0018 13、0023 11、0003 11、0021 9、0007 8、0020 3、0022 2、0013/0002/0006 各 1。
- 取证面：71 条 claims 全部回原文复现；其中「引文不成立」2 条（C17.7、E7.4）、「定性不成立」2 条（C15.1 的互斥表述、CONF-T-18 的示例矛盾）、「非互斥但需指针」2 条（C18.9、E3.2）。

## 6. 补记 · 终检归口 2026-10-18（本簇零新增编号，只补口径与归口去向）

**触发**：`CONCLUSION-CHECK.md §2` 主题表判 3 项漏网，其中 **#4（`via` 词义与登记权）** 与 **#7（生命周期钉子命名与形状）** 各有一半证据本就在本簇（`CONF-T-15` 第五义、`CONF-T-12` 钉子词汇＋账本桶字段）。
**结论：两项指控均成立，但漏点不在本簇的登记面，而在跨簇口径同步与合并轮取数**——故本节**不新开 `CONF-T-48/49`**（新开即同一现象两份真值，违本文件 `:14` 的「只用现行权威顺序、不新增规则」与 §3 第 8 条「跨簇同源项不重复裁决」），只做口径并案与去向登记。本轮同样只读，未编辑任何 RFC、spec、registry、pattern 或他人报告（含 `CONCLUSION-CHECK.md`）。

### 6.1 `CONF-T-15` 的义数口径并案（漏网 #4 的本簇半边）

- 本行原文要求「`via` 条目补登 accumulate 的第 5 义（宿主单 reference），补进 0022 GAP-0022-3 的四义清单」——**该「补进」此前无人执行**，权限簇 `CONFLICTS-permission.md:114,:116` 与 `INDEX.md` 仍写四义，构成 `CONCLUSION-CHECK §5-1/2` 点名的跨报告矛盾。现已并案：**义数＝五义**，落点 `CONFLICTS-permission.md §5.1`（新行 `CONF-P-26`，第五义取证为 `docs/rfcs/RFC-0021-accumulating-effect.md:96-100,181`）＋`INDEX.md §3 T4`／`§4 榜第 3 行`。
- **成员不重排**：本批原有两份「四义」清单成员不同（`GAP-0022-3` 取 export `scope.range/set` 为一义；权限簇 §2.9 取 `reporting.yaml:216-219` 的 `via: type: string` 与 ViaChain 为两义）。本轮只锁定**计数＝五**（各补 accumulate 宿主单 reference 一义）与逐义行号可核，成员分歧属 §3.2 登记粒度，两份清单并列于 `INDEX.md §3 T4 证据 1`，详见 `CONFLICTS-permission.md §5.3`。
- **登记权之问**按权威顺序第 2 级裁归 `spec/00-conventions.md` §3.2（该表 `:51-66` 现无 `via` 词条、§3.1 `:45-49` 只给登记流程不给任一 RFC 自领权）——与本行「纯词汇表手术」的收敛方向同侧，不新增规则。
- **未执行的一处**：`RFC-0022-review.md:166`（GAP-0022-3 原文「一词四义」）属单份审查报告，本批禁止修改 ⇒ 第三方读到该行仍以 `CONF-T-15`／`CONF-P-26` 的五义为准；该报告「F27 只登 `scope`、未登 `via`」的缺口结论不因义数变化而失效。

### 6.2 `CONF-T-12` 的归口去向（漏网 #7 的本簇半边）

`CONF-T-12` 自述「两例本轮各报告均未发现」，但在 `OWNER-DECISIONS.md`／`INDEX.md`／另两簇全文 0 命中——**它是一条已判 `verified` 却无归口的证据**。两个半边分别归口：

| 半边 | 本簇判定 | 归口去向 | 状态变化 |
|---|---|---|---|
| 钉子词汇：`RFC-0003:152` 的 `on_state` vs RFC-0013 §6.2／registry 已锁的 `on_transition` | 「一处改指 `on_transition`」（本行原文） | 动作簇新增 `CONF-A-41`（`CONFLICTS-actions.md §9.1`）→ `OWNER-DECISIONS.md` **D-13** 的来源列补引（与 CONF-P-15/P-16/CONF-A-22/CONF-T-42 同题，一次承接） | 本行仍 `verified`，不改 |
| 账本桶字段类型：蓝本 `type: decimal` vs 应挂 `units` 表 | 「改数据：蓝本桶字段改 `quantity`（**或显式登记与 `units` 表的交互 defer**）」（本行原文，两个可选动作） | `OWNER-DECISIONS.md` **D-02** 的来源列补引（证据级，不新开 owner 事项） | 本行仍 `verified`，不改 |

**一处定性驳回（与 `CONFLICTS-actions.md §9.3` 同判）**：`CONCLUSION-CHECK §3-#7` 称 `docs/patterns/ledger.md:87-90` 的 `type: decimal` 为「错侧」，本簇按 rank 2 正文不采纳该定性——`spec/02-kernel.md:83` 明载 `decimal` 为 **Specified**（`0.3.0 + RFC-0015`）；`docs/rfcs/RFC-0017-unit-conversion.md:481-485` 更写「`decimal` 不查 `units` 表……若该字段实际无单位（如百分比、系数），**应保持 `decimal`**」；`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:86` 声明「**不**引入 Kernel 新类型」；而该蓝本双处自标 informative（`docs/patterns/ledger.md:80`「informative；**不**改 Q2C」、`patterns/registry/ledger.yaml:480`「Informative inventory host fragment. Not part of quote-to-cash model」）。⇒ 按权威顺序它**不构成错侧**，缺陷只是「未登记与 `units` 表的关系」，正落在本行原有两个可选动作之内，属加注／改数据级。**据此不判任何一份文档错侧，也不为此升 owner。**
**一条新证据（补强本行，不改结论）**：`docs/patterns/schema-prep-open-questions.md:194`（D12「过账钉子锁形状」，该文件 `:1-3` 自标 Working notes 非规范）已把钉子锁成 `on_transition: {kind: transition, name, entity?, events[]}` 并关闭原 `lifecycle_on_state_post_syntax` Unspecified；`docs/patterns/README.md:82` 记 ledger 可执行集含「`on_transition` 钉子 ＋ events 词汇（PAT-002/003）」⇒ `RFC-0003:152` 的 `on_state` 读作**一处未随 D12 回写的旧名**，而非与 RFC-0013 对峙的第二份真值；这也让 §3 第 7 条「本簇应登未登」的建议落点从「加注」升为「有归口行」。

### 6.3 计数不变（本节零新增行、零状态变更）

- 冲突表仍 **47** 行：verified **29**／rejected **2**／escalate **16**（`needs_owner` 取 escalate 的 16，词表与本簇 §1 一致）；类型分布、影响面、取证面三行同 §5 不变。
- 三簇合计（含本轮补记）：冲突 **115**（27＋47＋41）、已核实 **92**（25＋29＋38）、不成立 **7**（2＋2＋3）、需 owner **42**（12＋16＋14）——逐簇行号与增量见 `INDEX.md §5`。

<!-- conflict-review-isolated: 本文件只做类型·数值·时间·账本·报表簇的跨份核实与裁定，未修改任何 RFC / spec / registry / pattern / 他人报告；§6 为 2026-10-18 终检归口补记，零新增 CONF-T 编号，只做口径并案与归口去向；§6.3 的三簇合计已由复核轮改为重算值 115／92 -->

<!-- verified-aggregates: verify-g3 2026-10-18 -->
