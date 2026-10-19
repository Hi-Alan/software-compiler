---
audit: rfc-audit-2026-10-18
rfc: RFC-0021
title: RFC-0021 决策材料 —— 8 个开放问题的选项与影响
status_in_index: 无生命周期状态（伴随文档，docs/rfcs/README.md:88-92 明写「不声明 draft→accepted 状态」）；其对象 RFC-0021 = draft（docs/rfcs/README.md:35）
verdict: pass-with-gaps
scores: {D1: 2, D2: 4, D3: 2, D4: 2, D5: 3, D6: 2}
blocking_gaps: [GAP-0021DB-01, GAP-0021DB-02]
corpus_checked: [corpus/systems/shopex-oms.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/erpnext.md, corpus/systems/odoo.md, corpus/systems/workday.md, corpus/systems/ledger-odoo-erpnext.md]
spec_checked: [spec/05-actions-and-capabilities.md#70, spec/06-processing-and-diagnostics.md#5.3, docs/patterns/ledger.md#G15, docs/rfcs/RFC-0021-accumulating-effect.md#7, docs/rfcs/RFC-0021-accumulating-effect.md#13, docs/rfcs/RFC-0021-accumulating-effect.md#14, docs/rfcs/README.md, docs/planning/integrate-sc-mini/DECISION-JOURNAL.md#D-27, docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md, docs/examples/led-erp-full/capability-matrix.md#64, internal/diagnostic/codes.go, templates/laravel/overlays/controller.php.jet, templates/laravel/overlays/action_controller.php.jet]
cross_cutting_claims:
  - with: docs/rfcs/RFC-0021-accumulating-effect.md
    topic: CAP-006 挂载闭集（accumulate 可否落 command）
    this_rfc_says: 「若 accumulate 只允许落 transition，则挂载面校验需收窄，落 command 要报 CAP-006」（:41、:47）
    other_says: §7 违规表只写「落在既非 command 又非派生 transition 的 action 上 → CAP-006（复用）」（:201），收窄仅出现在追加的 §14（:346）
    kind: duplicate-definition
  - with: docs/rfcs/RFC-0021-accumulating-effect.md
    topic: Q8 目标行分区 scope 的事实状态
    this_rfc_says: 「此项已查清，与 RFC §2 的待查证相反——结论：不施加，存在越权写」（:185-198）
    other_says: §2 待查证（:65）
    kind: duplicate-definition
  - with: docs/patterns/ledger.md
    topic: 「部分派生量跟踪（SO 行已开票量/已发货量）」归属
    this_rfc_says: 全篇零提及（`ledger`/`扇出`/`行级`/`collection`/`逐行` grep 计数均为 0）
    other_says: 「部分派生量跟踪…归本 Pattern 数量账」（ledger.md:191）
    kind: boundary-overlap
  - with: docs/patterns/ledger.md | RFC-0003
    topic: 「重放」一词
    this_rfc_says: 重放＝客户端超时重试（:56-77），并据此判「Q2 自动消解」（:25）
    other_says: 重放＝余额按序重放校验、Repost 归 Target（ledger.md:134-135 G15；ledger-odoo-erpnext.md:182 EN-ST-07）
    kind: terminology-drift
  - with: spec/05-actions-and-capabilities.md | spec/06-processing-and-diagnostics.md
    topic: 挂载闭集/算子闭集的权威落点
    this_rfc_says: 以 `internal/diagnostic/codes.go:357`（基线）CAP-006 文案与 CAP-019 为闭集依据（:41、:92）
    other_says: "CAP-* 命名空间登记章节为 spec/05（spec/06:94-102 §5.3）；spec/05:70 的 `effects: EffectTag*` 另是一义，且 `accumulate` 在 spec/ 正文零命中"
    kind: ordering-conflict
  - with: docs/rfcs/README.md
    topic: 伴随文档的适用对象
    this_rfc_says: 「供 owner 一次阅读裁决 RFC-0021 §13 的 8 个开放问题」（:5）——对象是 draft RFC 的未决问题
    other_says: 「对**已定稿 RFC** 的修订提案与决策材料」（:88）
    kind: terminology-drift
owner_escalations:
  - Q1「只开 transition」为 owner 已裁（DECISION-JOURNAL D-27，:950-985），本报告不重开。只提风险：语料显示大量累计触发点在创建/更新/定时/批量而非变迁（medusa.md:28 MD-11 下单即预占、odoo.md:36 OD-25「声明式副作用动作」已列为重要 Gap、odoo.md:37 OD-26 ir.cron、shopex-oms.md:42 SX-27 批量审核/发货）；材料未把这些触发形态登记为待裁决需求 ⇒ 拍板后该半边需求在项目里无归属，请 owner 定是否单列开放问题。
  - Q3「只 {add}」为 owner 已裁（D-27/D-31），不重开。只提判据风险：材料 :93 把 `sub` 直接等同「退款语义」，而额度释放/预占回退/单据取消冲减是与金额正负无关的纯减法（erpnext.md:26 EN-20 三态含 Cancelled、erpnext.md:28 EN-22 Amend、medusa.md:28 MD-11、medusa.md:44 MD-26 补偿回滚、ledger-odoo-erpnext.md:124,126 `unreserve`/`release_inbound` 均为 −q）；同一理由被用于两类不同业务语义，请 owner 确认减法是否与退款解耦单独裁决。
  - 时序风险（不推翻裁定）：材料落盘 2026-10-11 02:54（`c3efce4`）→ lead 暂定 Q1/Q8 05:38（`8c52022`）→ 实现「RC-02 转绿」07:38（`92fce5c`）→ owner 正式裁决 2026-10-15（`38990aa`/D-27）。8 个「开放选项」在成为代码事实之后才被追认，材料未标注这一窗口；请 owner 定是否给决策材料加「裁决前不开工」闸门。
  - CONF-T-41/42/43/46（CONFLICTS-types.md:62-67）与 CONF-T-44（:65）已由汇总轮定级或 escalate，本报告不重裁，只补决策材料侧新证据：CAP-006 §7 未随 §14 收窄、spec/ 正文零收录、`引用字段跨租户校验缺失` 的登记建议（:204）未落地。
evidence_confidence: high
verified: {by: verify-g13, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 25, corrected: 5, verdict_changed: false}
---
# RFC-0021 决策材料 审查报告（rfc-audit-2026-10-18）

> 审查对象是**决策材料**（`docs/rfcs/RFC-0021-decision-brief.md`，224 行），不是 RFC-0021 规范正文。
> 审计问题按 BRIEF §1 换算为：这份材料是否把决策**推向可投产的表达能力**——即选项空间是否覆盖该域
> 现实需求、判据是否以业务表达力与四条内核为据、与本体是否一份口径、拍板后还剩哪些写不出来的场景。

## 1. 一句话结论

材料的**工程裁决质量高、表达力裁决质量低**：Q8 查清越权写、Q6 逼出「不改样例验收不翻绿」，8 问均有 `文件:行号`，owner 据此一次裁完（D-27/D-31）——这部分站得住。但材料把决策目标定义成「RC-02 从红翻绿」（:18-19），于是 8 个问题全部是「如何低风险地实现这一条」，**累计能力的边界从未成为决策项**：ledger 事件、Declared Service、Expression/computed 聚合、v1 `transition_hooks` 过渡四类替代落点在材料中零出现（grep 计数 `ledger`=0、`服务`=0、`Expression`=0、`registry`=0），也没有任何缺项理由；行级扇出、减法释放、累计上限、非变迁触发四类高频生产需求因此既未被选、也未被登记（材料 8 处「登记」全部指向 op/锁/溢出/command 前置：:77,:97,:133,:167,:177,:204,:217,:220）。裁定 **pass-with-gaps**，2 个 blocking 都在材料侧可修（补选项维度 + 补登记），不需推翻 owner 已裁事项。

六维定位（与 `RFC-0021-review.md:60` 分数不同**系对象不同**——那份评规范正文，本份评决策材料，不构成审查者口径漂移）：D1=2（选项只覆盖 RC-02 一条路径，:18-19）；D2=4（8 问 × 5 行结构、事实/选项/影响面/建议分离，:9；扣分：§0 :28-32 与 §9 :210-220 近乎逐字重复）；D3=2（无任何受控扩展点讨论，未把 `capability-matrix.md:64` 的「无法表达即迁 out-of-model-registry」纪律用作落点）；D4=2（CAP-006 收窄口径分裂 :41 vs RFC-0021-accumulating-effect.md:201；Q8 事实两份各写一套 :185 vs RFC-0021-accumulating-effect.md:65；「重放」一词两义 :56-77 vs ledger.md:134）；D5=3（决策内容直接写宿主形状：`whereKey()->where(...)` :201、「VM 需携带分区列」:204、「header/body + 表或缓存」:68、BIGINT 列类型 :172）；D6=2（「此场景不成立」:71、「不应由 RFC-0021 承担」:72、「不会出事」:73 三处结论无诊断、无登记、无条件）。

## 2. 常用需求走一遍

**场景 A：收款确认累加订货已收（RC-02，`shared/acceptance/led-erp-otc.yaml:47-61`）。** 按材料 Q1/Q3/Q8 的建议写法（示意，形状取自 RFC §3.1）：

```yaml
actions:
  - { name: complete, entity: Receipt, effects: [ { accumulate:
      { target: { entity: SalesOrder, field: received_cents },
        via: sales_order, op: add, value: { field: amount_cents } } } ] }
```

顺畅——材料的贡献正在这条主干：Q6 逼出「必须同批改真样例」（:150-158，验证成立：验收加载 `examples/led-erp-full/acceptance/AcceptanceOtcTest.php:16`）、Q8 逼出分区 scope（:181-206，已落进 `templates/laravel/overlays/action_controller.php.jet:172-184`）。

**场景 B：收款单作废/更正后回退 `received_cents`。** 按材料拍板结果**写不出来**。样例里 Receipt 生命周期只有 `pending→completed`（`examples/led-erp-full/business.ir.yaml:439-442`），连取消边都没有；即便加上，`op` 闭集仅 `{add}`（:81-99），材料把减法需求一次性归入「退款/负数＝业务决策」（:93），而释放/回退不涉及退款口径。语料反证：erpnext.md:26（EN-20 Draft→Submitted→**Cancelled** 三态是最小公约数）、:28（EN-22 Cancel 后 Amend）、medusa.md:44（MD-26 预占/支付失败补偿回滚）、ledger-odoo-erpnext.md:124,126（`unreserve`/`release_inbound` 都是 −q）。→ GAP-0021DB-02。

**场景 C：发货确认逐行回写订货行已发货量。** 同样**写不出来**，而材料从未把它列为决策项：Q1 只问宿主、Q3 只问算子、Q4 只问锁——「增量来源与被写行的形状」（单值 vs 逐行）这一维根本不在 8 问里。语料：saleor.md:40（SA-22 一单多履约按行拆发）、shopex-oms.md:39-40（SX-24/25 售后按行分流）、docs/patterns/ledger.md:191 直接点名「SO 行已开票量」。已落地代码印证形状确实锁死：effect 线缆只携带单目标（`model/target_field/via_column/value_column`，另加 `partition_column`/`host_partition_column` 两个安全列；`templates/laravel/overlays/action_controller.php.jet:88-95`）。→ 同现象已由 `RFC-0021-review.md:101` GAP-0021-02 判 blocking，本份不重复定级，只登记**材料侧缺陷：该维从未成为决策项，也无缺项理由**。

## 3. 个性化需求走一遍

**P1：信用额度/预占的「占用→超额阻止→取消释放」闭环（shopex-oms.md:25 SX-11「下单/审单环节锁定或预占，防止超卖」）。** 三段需求：占用＝`add`（可写）；超额阻止＝读目标行当前值＋本次增量再判断；释放＝`sub`。材料对第二段的处理是把它降维成并发问题——Q4 的标题是「是否需要对目标行 `lockForUpdate`」（:101-118），业务规则「超额度就拦住/升级审批」从未作为需求出现，而语料里这类规则是声明式的常态：odoo.md:35（OD-24 金额阈值路由审批）、erpnext.md:29（EN-23 条件 `grand_total > 100000`）、ledger-odoo-erpnext.md:62-70（预算「冻结/占用/可用余额」与库存桶同构映射，:242「类比成立」）。落点上，本仓库现成的出口（`Declared Service`/`computed`/out-of-model registry）材料一处未提（grep 计数 0），因此这条偏门机制在拍板后**既不能表达，也没有被指出去哪**。

**P2：非变迁触发的累计——创建即预占 / 定时计提 / 批量导入后累加（medusa.md:28 MD-11、odoo.md:36 OD-25、odoo.md:37 OD-26、shopex-oms.md:42 SX-27）。** 材料 Q1 的选项是二选一（只开 transition / 同时开 command）；Q2 的「若不做的真实业务场景」一节才把「批量导入收款后累加」判为「本轮默认不开 command，此场景不成立」（:71）——循环论证：因决定不开所以场景不成立，所以不必开。OD-25 在语料里已被标为「BM 四层均无着落，是重要 Gap」，正是这一维的缺口证据。可考虑的真实第三选项（材料未列）：本轮只开 transition，但把「触发源形状」登记为开放问题并给候选形状、同时把该期需求强制进 out-of-model registry（机制现成：`docs/examples/led-erp-full/capability-matrix.md:64`）。**正例**：Q8 的「附带建议：把引用字段跨租户校验缺失作为独立缺口登记」（:204）本是一次正确的扩展点意识，但它没有落地——`grep 引用字段跨租户|跨租户校验|同租户 docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md docs/planning/integrate-sc-mini/DECISION-JOURNAL.md` 零命中。

## 4. 缺口清单

### GAP-0021DB-01 | blocking | 决策材料缺「能力边界／替代落点」整维，且无缺项理由

- 业务场景：ERP 对账域里「同一累计语义走哪条机制」是真实决策——头表标量对账字段用 accumulate，账本桶/可重放余额用 ledger（ledger-odoo-erpnext.md:41-51 桶本体、:231「预算 ledger…defer」、:242「与预算冻结/占用同形」）。
- 现状为何不行：材料 :5 自称「供 owner 一次阅读裁决」，但 8 问全部在 accumulate 框架内部；RFC §9 已拒绝的替代方案 D（手写 Declared Service）、E（ledger `on_transition`）、G（CEL/算术值来源）（RFC-0021-accumulating-effect.md:239、:240、:242）在材料里**零字复述**，owner 读材料无从知道这些路存在过、更无从检验拒绝理由是否成立；ledger 边界在材料内不可见（`ledger` 计数 0）。
- 收敛方向（内核二「一份定义」优先改数据/划界表）：材料补一节「边界选项与不列为决策项的理由」，把 RFC §9 D/E/G 的拒绝理由逐条转成 owner 可判的对照；同时把「何种累计必须走 ledger、何种可用 accumulate」的划界表列为独立待裁项（与 `RFC-0021-review.md:94` GAP-0021-01 同一收敛动作，落点 ledger.md:191 / document-flow.md:210 / RFC §12 修订表，复用已留码位 `PAT-CONFLICT-001`，`RFC-0003:161`）。
- 影响文件：`docs/rfcs/RFC-0021-decision-brief.md`、`docs/rfcs/RFC-0021-accumulating-effect.md` §9/§12、`docs/patterns/ledger.md`、`docs/patterns/document-flow.md`。

### GAP-0021DB-02 | blocking | Q1/Q3 的业务证据只有 RC-02 一条，减法与触发源两类需求被误判为「不成立／不阻塞」

- 业务场景：①额度释放、预占回退、单据取消冲减（`unreserve` −q、`release_inbound` −q、Cancelled 三态）；②创建即预占、定时计提、批量导入后累加。
- 现状为何不行：:93 把 `sub` 与「退款/负数」绑成同一业务决策（ADR D5 的推迟理由只适用于退款口径）；:71 把 command 宿主的真实场景判为「此场景不成立」；:52 以「收益为零」否定整个宿主维度。结论：拍板后这两类场景不可表达，且**材料未把它们登记为推迟项**（8 处「登记」无一指向它们）。
- 收敛方向：不改已裁结论，只补台账——在材料 §9 之后追加「已知不可表达清单」，逐条给场景、语料出处、候选落点（ledger 桶 / Declared Service / 下版 op）与 registry 登记动作；`sub` 的推迟理由改写为「释放/回退语义」与「退款符号语义」两条独立待裁项。
- 影响文件：`docs/rfcs/RFC-0021-decision-brief.md`、`docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md`、`docs/examples/led-erp-full/out-of-model-registry.yaml`、`docs/rfcs/RFC-0021-accumulating-effect.md` §13。

### GAP-0021DB-03 | major | 「累计上限触发阻止/升级」被降维成目标行锁问题

- 业务场景：防超卖/防超额收款/预算消耗超限自动阻止或升级审批（SX-11 shopex-oms.md:25、OD-24 odoo.md:35、EN-23 erpnext.md:29、预算映射 ledger-odoo-erpnext.md:62-70）。
- 现状为何不行：Q4 只问「要不要 `lockForUpdate`」（:101-118），建议 A 的理由是并发与 YAGNI；业务规则「读目标行当前累计值再判断」在材料中不作为需求出现，因而也没有「本轮不表达、将来落在 guard/precondition 词汇」的登记。
- 收敛方向（声明层优先）：材料新增一维——「守卫如何引用累计目标字段当前值」，候选为限定路径（先例 OD-08 odoo.md:18、EN-03 erpnext.md:13）或 `limit` 参数下沉数据库原子约束；禁止在编译器加读-判特例。与 `RFC-0021-review.md:108` GAP-0021-03 同一现象，本条只登记材料侧缺维。
- 影响文件：`docs/rfcs/RFC-0021-decision-brief.md`、`docs/rfcs/RFC-0021-accumulating-effect.md` §13、`spec/02-kernel.md`、`docs/patterns/lifecycle.md`。

### GAP-0021DB-04 | major | 「transition 宿主不会出事」作为无条件安全断言呈现

- 业务场景：lifecycle 引入纠正/重开边（EN-22 Amend、WD-04 Correction/Rescind，workday.md:14）后，同一变迁可合法重入 ⇒ 二次累加。
- 现状为何不行：:25 与 :73 把状态机 `case_allowed` 保护写成普适属性并据此判「Q2 自动消解」，未写明该保护只在「目标态不可重入」时成立；本轮成立仅因样例 Receipt 无取消边（business.ir.yaml:439-442）。安全默认因此建立在未标注的前提上，且无条件性诊断。
- 收敛方向：把「重放保护依赖目标态不可回退」写成材料 Q2 的显式前置条款（纯文本），并把该条件登记为 Expand 期 info 诊断需求。同现象见 `RFC-0021-review.md:136` GAP-0021-07，不重复定级。
- 影响文件：`docs/rfcs/RFC-0021-decision-brief.md`、`docs/rfcs/RFC-0021-accumulating-effect.md` §5.2、`docs/patterns/lifecycle.md`。

### GAP-0021DB-05 | major | 闭集与登记动作的权威落点停在码表/模板，未回填 spec；材料自己的登记建议未落地

- 业务场景：语言规则的可见性——作者/实现者要能在规范里查到「accumulate 只能挂 transition」「op 只有 add」，否则跨 target 实现口径漂移。
- 现状为何不行：:41 以 `internal/diagnostic/codes.go:357` 的 CAP-006 文案作挂载闭集依据、:92 以 CAP-019 作算子闭集依据；8 问影响面除 Q5（:133 提及 `spec/02-kernel.md`）与 Q2（:75 选 B 提「需修订 `spec/05`」）外，其余 6 问只列代码/模板文件；而 `spec/06:94-102` §5.3 指定 CAP-* 的登记章节是 spec/05，`grep accumulate spec/*.md` 至今零命中。材料 :204 建议的「引用字段跨租户校验缺失」独立登记亦零命中（OPEN-QUESTIONS/DECISION-JOURNAL）。附带后果：RFC §7 违规表（:201）未随 §14 收窄，同一 CAP-006 现在两义。
- 收敛方向（内核二/内核四）：材料每问的「影响面」增加一列「规范落点」，把闭集结论写成 spec/05+spec/02 修订派发项；CAP-006 文案是诊断说明不是语言法律。
- 影响文件：`spec/05-actions-and-capabilities.md`、`spec/02-kernel.md`、`docs/rfcs/RFC-0021-accumulating-effect.md` §7/§12、`internal/diagnostic/code-mapping.md`、`docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md`。

### GAP-0021DB-06 | minor | 「重放」一词两义未辨，导致 Q2 的「自动消解」只消解了一半

- 业务场景：客户端重试（投递重放）与累计量-流水对账（余额重放/Repost）是两个独立生产问题。
- 现状为何不行：:56-77 全程用「重放」指重试，而仓库既有词汇里重放＝「I1 可按序重放校验；漂移可检测」，Repost 归 Target（`docs/patterns/ledger.md:134-135` G15；`corpus/systems/ledger-odoo-erpnext.md:182` EN-ST-07）；材料据此宣布 Q2 消解（:25），原地累计量「与事件不一致时如何检测/修正」这一半从未出现。
- 收敛方向：材料术语区分「投递重试」与「余额重放」；后者登记到 ledger 侧（与 CONF-T-41 同批，不在此裁决）。
- 影响文件：`docs/rfcs/RFC-0021-decision-brief.md`、`docs/patterns/ledger.md`、`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md`。

### GAP-0021DB-07 | minor | 判据中混入编译/存储成本与宿主形状；证据基线过期未标

- 业务场景：owner 依据材料判读「为什么不做」时，需要知道被拒的是业务表达力还是工程成本。
- 现状为何不行：以成本作决定性理由的条目——Q1「实现面最小」（:47）、Q3「扩 op 闭集＋类型检查＋模板分支＋新负例」（:93）、Q7「属为极不可能事件扩语言，收益极低」＋「BIGINT 下几乎不可能溢出」（:173,172，金额溢出边界交给宿主列类型）；宿主词法直接充当决策内容（:201 Eloquent 调用链、:204 VM 携带分区列、:68 header/body＋表或缓存）。另：材料行号锁 `07188d8`（:224），但 `templates/laravel.v2|laravel-cap.v2` 已被 `37c2d2b` 重命名、`.workbuddy/memory/MEMORY.md` 已压缩至 83 行，:12/:125（MEMORY.md 指针）与 :41（codes.go:357 现为 PRES-033，非 CAP-006）在 HEAD 不可定位；:190 的行号本身仍可定位（RB-02-diagnosis.md:295 尚在），但其所指文件 `templates/laravel.v2/overlays/controller.php.jet` 已随 `37c2d2b` 失效。:42「transition 当前完全不执行 effects」已被 `templates/laravel/overlays/controller.php.jet:169` 的 `applyEffects` 推翻——基线本身核实无误（`git show 07188d8:...controller.php.jet` 对 `effect` 零命中），缺的是「已过期」标记。
- 收敛方向：每条「建议」区分业务理由/成本理由两栏，成本理由不得单独成立（内核一、四）；材料头部加「基线提交＋失效日期」，事实变更处改指针不重写。
- 影响文件：`docs/rfcs/RFC-0021-decision-brief.md`、`spec/02-kernel.md`（金额上限/整数语义应属声明层）。

## 5. 与相邻 RFC 的关系

只陈述 front matter 登记的交叠，不裁决：与 **RFC-0021-accumulating-effect.md** 有两处口径分裂——CAP-006 是否排除 command（材料 :41/:47 vs RFC-0021-accumulating-effect.md §7:201，收窄只见于 §14:346）、Q8 事实状态（材料 :185「已查清」vs RFC-0021-accumulating-effect.md:65「待查证」；汇总轮 `CONFLICTS-types.md:65` CONF-T-44 已判纯勘误，本份不重开）。与 **docs/patterns/ledger.md / RFC-0003** 共享「事件改变累计量」与「重放」两个词，材料侧表现为该边界从未成为决策项（GAP-0021DB-01/06）。与 **spec/05 + spec/06 §5.3** 是权威落点交叠：闭集结论停在码表文案，spec/ 零收录（GAP-0021DB-05；`effects` 撞名已由 `CONFLICTS-types.md:36` CONF-T-15 登记）。与 **docs/rfcs/README.md:88** 存在伴随文档定位差（README 说伴随文档附于「已定稿 RFC」，本材料附的是 draft RFC 的未决清单）。owner 已裁事项（D-27/D-31 的 Q1–Q8、本轮不实现、status 保持 draft）本报告一律未重开，触发源与减法语义、裁决时序三项风险走 `owner_escalations`。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g13 · 基线提交 4fbfcf5 · 复核条目 25（front matter 10 / 缺口 7 / 抽样 8）· 报告表内 24 行（同类合并）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | FM-1 CAP-006 挂载闭集口径 | 重复定义 | 成立 | brief:41、:47；RFC-0021-accumulating-effect.md:201（§7）、:346（§14） | 无改动 |
| 2 | FM-2 Q8 事实状态 | 重复定义 | 成立 | brief:185「已查清…不施加」vs RFC:65「待查证」 | 无改动 |
| 3 | FM-3 ledger 归属零提及 | 边界重叠 | 成立 | 材料内 `ledger`/`扇出`/`行级`/`collection`/`逐行` grep -c 全为 0；ledger.md:191 原文 | 无改动 |
| 4 | FM-4 「重放」两义 | 术语漂移 | 成立 | brief:56-77（重试）、:25（据此判消解）；ledger.md:134-135、ledger-odoo-erpnext.md:182 | 无改动 |
| 5 | FM-5 权威落点 | 时序冲突 | 成立 | `git show 07188d8:codes.go` :357 = CAP-006；spec/06:94-102；spec/05:70；`grep accumulate spec/*.md` = 0 | 无改动 |
| 6 | FM-6 伴随文档适用对象 | 术语漂移 | 成立 | README.md:88「对**已定稿 RFC** 的…决策材料」；本材料对象为 draft | 无改动 |
| 7 | ESC-1 Q1 触发形态 | 需 owner | 成立 | medusa.md:28 MD-11；odoo.md:36 OD-25、:37 OD-26；shopex-oms.md:42 SX-27 | 无改动 |
| 8 | ESC-2 `sub` 等同退款 | 需 owner | 成立 | brief:93 原文；erpnext.md:26,28；medusa.md:44；ledger-odoo-erpnext.md:124,126 均为 −q | 无改动 |
| 9 | ESC-3 裁决时序 | 需 owner | 成立 | c3efce4 10-11 02:54 → 8c52022 05:38 → 92fce5c 07:38 → 38990aa 10-15 03:16 | 无改动 |
| 10 | ESC-4 CONF 批次引用 | 不重裁 | 成立 | CONFLICTS-types.md:36（T-15）、:62-67（T-41/42/43/46）、:65（T-44） | 无改动 |
| 11 | GAP-0021DB-01 缺边界整维 blocking | blocking | 成立 | 材料 `ledger`/`服务`/`Expression`/`registry` grep -c 均为 0；RFC:239-242 三条被拒方案材料零复述 | 无改动 |
| 12 | GAP-0021DB-02 减法/触发源误判 blocking | blocking | 成立 | brief:93（sub=退款）、:71（此场景不成立）、:52（收益为零）；8 处登记无一指向 | 无改动 |
| 13 | GAP-0021DB-03 上限降维为锁问题 major | major | 成立 | brief:101-118 只问 lockForUpdate；odoo.md:35、erpnext.md:29、ledger-odoo-erpnext.md:62-70,242 | 无改动 |
| 14 | GAP-0021DB-04 无条件安全断言 major | major | 成立 | brief:25、:73；business.ir.yaml:439-442 确无取消边 | 无改动 |
| 15 | GAP-0021DB-05 影响面未列 spec | major | 部分成立 | 「除 Q5 外全部只列代码/模板」不成立：Q2 :75 亦写「需修订 `spec/05`」 | 已改论断（改为除 Q5、Q2 外 6 问） |
| 16 | GAP-0021DB-06 重放两义 minor | minor | 成立 | brief:56-77、:25；ledger.md:134-135 G15 | 无改动 |
| 17 | GAP-0021DB-07 基线过期未标 minor | minor | 部分成立 | :190 的行号 RB-02-diagnosis.md:295 仍可定位，仅其文件指针 `templates/laravel.v2/…` 失效；:41/:12/:125 确不可定位 | 已改论断（区分行号与文件指针） |
| 18 | §1 目标=RC-02 翻绿、边界未入选项 | 核心论断 | 成立 | brief:18-19「验收目标只有一条硬要求」；8 问选项均为 accumulate 内部 A/B | 无改动 |
| 19 | §1 四类替代落点零出现 | 四词计数 0 | 成立 | 逐词 grep -c：ledger=0、服务=0、Expression=0、registry=0；`transition_hooks`=0、`computed`=0 | 无改动 |
| 20 | §1 8 处「登记」指向 | 全部指向 op/锁/溢出/command | 成立 | 逐行核对 brief:77,97,133,167,177,204,217,220，与原文一致 | 无改动 |
| 21 | §2A Q6/Q8 贡献 | 证据成立 | 成立 | AcceptanceOtcTest.php:16 确加载真样例；action_controller.php.jet:173-184 为分区谓词 | 无改动 |
| 22 | §2C effect 线缆形状 | 单目标单值 | 部分成立 | :88-95 另携带 `partition_column`/`host_partition_column`，但目标行与增量仍各一 | 已改论断（补齐字段） |
| 23 | §3 P2 `:71` 归属 Q1 | 材料 Q1 判此场景不成立 | 不成立 | :71 位于 §2 Q2 的「若不做的真实业务场景」，Q1 选项（:46-48）无此判断 | 已改归属 |
| 24 | §1/§5 短式 `RFC:201`/`RFC:65` | 指 RFC 本体 | 内容成立、写法易越界 | 二值均属 361 行本体（§7 违规表、§2 待查证），非 224 行材料 | 已改写法（补全文件名） |

本节小结：成立 20 / 部分成立 3 / 不成立 1；verdict 保持 **pass-with-gaps**，理由：两个 blocking 的支柱论断（目标=RC-02 翻绿、能力边界未入选项、减法/触发源未登记）经原文逐条与 grep 双证成立，未被证伪。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
