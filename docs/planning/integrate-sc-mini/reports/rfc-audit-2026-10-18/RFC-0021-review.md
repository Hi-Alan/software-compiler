---
audit: rfc-audit-2026-10-18
rfc: RFC-0021
title: "RFC-0021: Accumulating Effect（声明式跨记录累计）"
status_in_index: draft（docs/rfcs/README.md:35）
verdict: pass-with-gaps
scores: {D1: 2, D2: 4, D3: 2, D4: 2, D5: 4, D6: 3}
blocking_gaps: [GAP-0021-01, GAP-0021-02]
corpus_checked: [corpus/systems/shopex-oms.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/infor-epicor.md, corpus/systems/workday.md, corpus/systems/ledger-odoo-erpnext.md]
spec_checked: [spec/05-actions-and-capabilities.md#2.2, spec/02-kernel.md#2.6, docs/patterns/ledger.md, docs/patterns/lifecycle.md, docs/patterns/document-flow.md, docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md, docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md, docs/rfcs/RFC-0020-action-contract.md, docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md, docs/examples/led-erp-full/capability-matrix.md, docs/examples/led-erp-full/out-of-model-registry.yaml, docs/planning/integrate-sc-mini/DECISION-JOURNAL.md, docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md]
cross_cutting_claims:
  - with: docs/patterns/ledger.md
    topic: 「事件 → 累计量」的归属（部分派生量跟踪）
    this_rfc_says: §6（:180-186）允许对 integer/decimal/money/quantity 字段 accumulate；§9E（:240）拒绝以 ledger on_transition 承载
    other_says: 「部分派生量跟踪（SO 行已开票量、qty_to_invoice、源行剩余量）归本 Pattern 数量账」（ledger.md:191）；document-flow.md:27/210 双侧同判
    kind: boundary-overlap
  - with: RFC-0003
    topic: 不可变事件→余额 的一份定义（I1 真相源）
    this_rfc_says: 原地 UPDATE 增量、无事件流水与余额恒等式（§4 :137-147、§5.1 :157-164）
    other_says: balance == Σ journal delta（I1，RFC-0003:133）；Repost 归 Target（RFC-0003:139-147）
    kind: duplicate-definition
  - with: spec/05-actions-and-capabilities.md
    topic: "`effects` 一词的两义"
    this_rfc_says: §12（:305）拟向 spec/05「effect 词汇新增 accumulate 变体」（Action.effects = 副作用调用）
    other_says: spec/05:70,76 已定义 ServiceCapability.effects = EffectTag（`database_write` 是其中一个 tag，副作用类别标注）
    kind: terminology-drift
  - with: RFC-0013
    topic: 「挂到 transition」的挂载语法
    this_rfc_says: 经 actions enrichment（name+entity 命中派生 transition）挂载（§3.1 :81-90、§3.3 :129-131）
    other_says: "lifecycle 符号引用 MUST 用钉子形状 `on: {kind, name, entity?}` 且「新 Pattern…MUST NOT 私造参数语法」（RFC-0013 §6.2 :171-190；ledger.md:150 已按此形状声明 on_transition）"
    kind: boundary-overlap
  - with: RFC-0020
    topic: CAP-005 语义修订触碰 accepted RFC 的诊断口径
    this_rfc_says: §7（:203）MUST 修订 CAP-005 为「无可识别变体即报」
    other_says: effects = `[]{service, mode}`、idempotency 推迟（RFC-0020:106,109）；落点台账示 0020「accepted 未吸收」（README.md:70）
    kind: ordering-conflict
  - with: RFC-0021-decision-brief.md（伴随文档）
    topic: 目标行解析是否施加租户 scope 的事实状态
    this_rfc_says: §2「待查证」（:65）
    other_says: 「此项已查清，与 RFC §2 的待查证相反——结论：不施加，存在越权写」（decision-brief:185-198）
    kind: duplicate-definition
  - with: RFC-0002
    topic: 跨记录系统写与写作用域（WSB）/字段安全的接缝
    this_rfc_says: 仅裁决 Q8 分区 scope（§14 :353）；权限横切全文未提
    other_says: WSB MUST 只能收紧、不得伪装记录级 deny（RFC-0002 §6.4 :144-146）
    kind: boundary-overlap
owner_escalations:
  - 「op 仅 {add}、不做退款/负数」为 owner 已裁（DECISION-JOURNAL D-27 :950-986，Q3 见 :973；D-31 :1029-1042 只补裁 Q2 重放、不涉 op，不重开）。风险仅提示：冲销语义在 ledger 侧已有词汇（reverse_hard + reversal_link，ledger.md:104,177）而在累计侧无落点，同一业务动作两套机制一有一无，项目大概率滑向手写服务形成第二真值；请 owner 确认过渡期是否强制登记 out-of-model-registry。
  - GAP-0021-01（accumulate 与 ledger 数量账划界条款写进哪份文件：RFC-0021 §12 修订表，还是 ledger.md:191 / document-flow.md:210 的划界表）涉及修订他份 draft 的边界，非本审可自决。
  - effects 挂 transition 的语法与 RFC-0013 钉子形状是否收口为同一词汇（见 front matter cross_cutting_claims 第 4 条），涉及 RFC-0013/RFC-0020 两份 draft/accepted 的术语统一，交汇总轮裁决。
evidence_confidence: high
verified: {by: verify-g13, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 31, corrected: 8, verdict_changed: false}
---
# RFC-0021 审查报告（rfc-audit-2026-10-18）

## 1. 一句话结论

RC-02 型「头表标量金额事件时累加」这条主干路径设计成立、可投产（声明形状干净、事务/并发/诊断口径明确）；但该机制与 ledger「事件→桶」的适用范围边界未划（同一累计语义两处认领），且行级扇出累计（已发货/已开票与行对账）在声明层完全写不出来——按现稿投产，ERP 对账场景仍要靠手写服务，形成第二真值。裁定 **pass-with-gaps**，2 个 blocking gap 都可在 RFC 修订中闭掉，不需推翻 owner 已裁事项（D-27/D-31 已避让）。

六维定位：D1=2（头表累计顺、行级/上限/冲销三路堵死，:96-100 单目标单字段形状）；D2=4（RC-02 声明 9 行（含 `actions`/`name`/`entity`/`effects` 外壳，:81-89）、判别式 union 无平铺歧义，:79-90/:238）；D3=2（本轮唯一可用扩展途径——宿主 computed 字段作 value 来源——RFC 未声明落点，:242 拒绝 CEL 后未给替代；op 闭集外全部等下版）；D4=2（与 ledger.md:191、spec/05:70-76、决策简报 §8 三处口径分裂）；D5=4（作者面纯业务词，示意产物已标注，:280-292；唯 transition_hooks 台账行名未收口）；D6=3（诊断码完备 :197-206，但 money/quantity 口径、重放保护失效条件、越权审计三处静默）。

## 2. 常用需求走一遍

**场景 A：收款确认累加订货已收（RC-02，`shared/acceptance/led-erp-otc.yaml:61`）。** 按 §3.1（:81-90）写：

```yaml
actions:
  - name: complete
    entity: Receipt
    effects:
      - accumulate:
          target: { entity: SalesOrder, field: received_cents }
          via: sales_order
          op: add
          value: { field: amount_cents }
```

顺畅。实体样例核验：`received_cents: integer`（examples/led-erp-full/business.ir.yaml:233）、`Receipt.sales_order: reference → SalesOrder`（business.ir.yaml:425）、lifecycle pending→completed（business.ir.yaml:439-442），声明全部可解析。唯一前置风险 RFC 自己已写明：F9（:50）称 transition 路径不执行 effects、§4 据此设硬约束（:145-147）；但实测 HEAD 上 `templates/laravel/overlays/controller.php.jet:169` 已在 `transition()` 内调用 `ActionController::applyEffects`（92fce5c 落地），F9 已过时、该前置风险消解——属进度事实，不算表达力缺口。

**场景 B：发货确认按行回写「订货行已发货量」（行项对账）。** 样例里 DeliveryOrder 有 lines + `pending→shipped` 变迁（business.ir.yaml:340-343,366），SalesOrder 侧有 `delivery_orders` collection（:243）——真实需求存在。要表达「ship 时逐发货行把 qty 累加到各自来源订货行」，需要 ① 遍历宿主子行集合 ② 每行经自身 reference 寻址不同目标行。§3.1 字段表（:96-100）中 `via` 是宿身上**单个** reference、`value.field` 是宿身上**单个**字段，一次声明只能命中一行、增量一个值；发货行数运行时才定，N 行写不出 N 条声明。绕道 computed Σ 聚合也不通：头合计是「主从封闭集」（RFC-0003:30 明拒 Expression 主从 Σ 承载无限流水），且「已发货量」必须事件时点推送。→ **GAP-0021-02（blocking）**。corpus 同型需求大量存在：SA-22 一单多履约按行拆发（saleor.md:40）、SX-24/25 售后换货/退货按行分流（shopex-oms.md:39-40）、ledger.md:191 直接把「SO 行已开票量」列为需求。

**场景 C：信用额度「占用→超额阻止→取消释放」。** capability-matrix.md:47 承认授信额度是真实域（Track A 手写 TenantCredit）。占用 = `add` 到 `credit_used`，可写（同场景 A 形状）；超额自动阻止需「读目标行当前值 + 本次增量再判断」——Q4 已裁本轮只原子增量、读-判-写后续（§13 :324-325），且 lifecycle 守卫 MUST 为纯 Expression「无跨记录查询」（docs/patterns/lifecycle.md:175），RFC-0020 precondition 闭集谓词读的是宿主字段（RFC-0020 §6 :243-257）——三条常见声明路都到不了目标行累计值，RFC 未给将来的词汇预留落点 → **GAP-0021-03（major，不重开 Q4，指缺预留）**。取消释放需 `sub`，Q3 已裁推迟 → 记入 owner_escalations（冲销风险）而非重开。

## 3. 个性化需求走一遍

**P1：SX-25 退货入库按质检分流正品/次品两桶（shopex-oms.md:40）。** 需要条件分支 + 多桶增量向量。accumulate 一条声明只写一个字段一个增量，无分支、无派生桶代数（available = on_hand − reserved 之类）。正确落点是 ledger 扩展桶（RFC-0003:107「须在 buckets 声明」+ 事件→桶矩阵 :127），但 ledger 全链 `proposal-draft`/Unspecified（docs/patterns/ledger.md:3）、CapIR 侧零消费（RFC-0021 F14 :55）。结论：此类个性化机制**能**被本仓库模型接住，但接住它的是相邻 RFC-0003 而不是 RFC-0021 的扩展面——RFC-0021 自身扩展面（union 变体 + op 闭集）只容纳同类标量增量 → D3=2 的直接依据。

**P2：EN-ST-05 采购收货时 `ordered_qty` 随收货递减（corpus/systems/ledger-odoo-erpnext.md:94,180：`commit_inbound`/`release_inbound` 闭环）。** 软承诺桶 = 跨单据增量对账，需要切片键（Bin 按 item+warehouse，:177）与反向事件。accumulate 无 `balance_key` 概念（目标行只能经单一 reference 寻址，:98）、无 sub；硬凑（每 item 一行承诺记录 + 单 reference）会绕过 ledger 的 I1 恒等式造出一个无流水真相源的伪桶 → 印证 **GAP-0021-01**：RFC 必须正面写「何种累计用 accumulate、何种必须用 ledger（等它落地）」，否则 ledger 落地之日就是同一语义双写之时。

**正例（扩展面能接住的）：** 阶梯返点——增量 = 行小计 × 率。§9G（:242）拒 CEL 后，唯一声明层路径是「宿主挂 computed 字段（返点额）、value 引用它」。这条逃生路径语义上通（computed 模式存在，capability-matrix.md:21 C9），但 RFC 通篇未声明 computed 可作 value 来源、未规定读取时点（effect 在状态更新后执行，§11 示意产物 :284-291 读的是已 update 的 `$locked`，computed 是否已重算未明确）→ **GAP-0021-08（minor）**。

## 4. 缺口清单

### GAP-0021-01 | blocking | 「事件→累计量」与 ledger 的划界缺失（二义真值）

- 业务场景：SO 行已发货量/已开票量与行项对账、承诺桶累计——同一「事件改变累计量」语义存在两个认领者。
- 现状为何不行：ledger.md:191 与 document-flow.md:27/210 已把「部分派生量跟踪」划给 ledger 数量账；本 RFC §6（:180-186）类型闭集含 `quantity` 却无「何时禁用 accumulate」条款；§9E（:240）只拒绝 ledger 作 RC-02 载体，未立正面划界；对账重算/漂移修复无对应物（对照 RFC-0003 I1 :133 与 G15 划界 :139-147——accumulate 原地改值、无流水真相源，无法验证「累计 = Σ 事件」）；OPEN-QUESTIONS.md 全文无本边界登记（grep `ledger|accumulate|累计` 零命中）。
- 收敛方向（内核：一份定义，改数据/划界表优先）：RFC §12 修订表新增「适用范围」节——accumulate 限单据头/行的标量对账字段，禁止写已声明 ledger 宿主的桶字段；同步修订 ledger.md:191 / document-flow.md:210 划界表互指；冲突诊断预留 PAT-CONFLICT-001（RFC-0003:161 已留码位）。
- 影响文件：RFC-0021、docs/patterns/ledger.md、docs/patterns/document-flow.md、RFC-0003。

### GAP-0021-02 | blocking | 行级扇出累计无法表达

- 业务场景：发货确认→逐订货行回写已发货量（与 RC-02 并列的本域高频场景，订单-行对账闭环）。
- 现状为何不行：`via` 为宿身上**单个** reference、`value.field` 为宿身上**单个**字段（§3.1 :96-100），一次声明只命中一个目标行、一个增量；发货行数运行时才定，N 行写不出 N 条声明；§10（:256-261）无迭代/扇出预留。样例实体齐备却无声明可写（business.ir.yaml:243 delivery_orders、:340-343 lines、:366 ship）。语料同型：SA-22 一单多履约按行拆发（saleor.md:40）、SX-24/25 售后按行分流（shopex-oms.md:39-40）、EP-04/EN-ST-05 承诺-实收核销对。
- 收敛方向（内核：代码是产物——先登记声明面，不在实现里私做）：本轮不扩语言（RC-02 不需要，YAGNI），但 MUST 在 §13/OPEN-QUESTIONS 显式登记「collection 扇出累计」为已知未表达场景并给候选形状（行级 via + value over collection）；禁止默许滑向手写服务——§9D 逃生舱（:239）现仅「登记非本轮」且无落点细则。
- 影响文件：RFC-0021、OPEN-QUESTIONS.md；corpus 补强 SA-22/SX-25。

### GAP-0021-03 | major | 累计上限触发阻止/升级审批无落点

- 业务场景：信用额度占用后防超额、项目预算消耗超限自动阻止或升级审批（capability-matrix.md:47 授信额度为真实域，Track A 手写 TenantCredit）。
- 现状为何不行：占用 `add` 可写；「读目标行当前值 + 增量再判断」三路全堵——Q4 只原子增量（§13 :324-325、decision-brief:101-118）、lifecycle 守卫 MUST 纯 Expression「无跨记录查询」（lifecycle.md:175）、precondition 闭集谓词读宿主（RFC-0020 §6 :243-257）。RFC 未预留可引用「目标字段当前值」的声明形状（路径表达式有先例：OD-08 odoo.md:18、EN-03 erpnext.md:13）。
- 收敛方向：登记词汇预留（不动本轮裁决）——guard/precondition 引用 accumulate 目标字段的限定路径，或 `limit` 参数下沉数据库原子约束；优先声明层数据，勿在编译器加读-判特例。
- 影响文件：RFC-0021、spec/02-kernel.md、docs/patterns/lifecycle.md。

### GAP-0021-04 | major | 冲销/红字释放缺过渡落点（不重开裁决，只补缺失登记）

- 业务场景：收款撤销、退款释放占用、取消 Receipt 后修正 `received_cents`（红字）。
- 现状为何不行：op={add}、无 reverse 词汇（§10 :258-260；Q3 为 owner 已裁推迟⇒不重开）；但 ledger 侧同业务已有 `reverse_hard`/`reversal_link`（ledger.md:104,177）⇒同一业务动作两套机制一禁一有，项目大概率手写服务形成第二真值；decision-brief:70-72 另指出 create 重试经 accumulate 会把「数据重复」升级为「金额错误」。
- 收敛方向：补落点而非改裁决——冲销类规则过渡期 MUST 登记 `out-of-model-registry.yaml`（机制现成：capability-matrix.md:64；条目 OTC-receipt-ledger（out-of-model-registry.yaml:57-61）即先例）并入权重分母，避免静默手写。
- 影响文件：out-of-model-registry.yaml、capability-matrix.md、RFC-0021 §13。

### GAP-0021-05 | major | 跨记录系统写与权限横切（WSB/字段安全/审计）接缝未声明

- 业务场景：目标字段受 field-security 或 WSB 约束时，effect 代写的权限归属与可审计性。
- 现状为何不行：全文唯一权限约束是 Q8 分区 scope（§14 :353）；与 RFC-0002 WSB「MUST 只能收紧、不得伪装记录级 deny」（:144-146）及 field-security `writable_by` 的交互零着墨；语料教训 OD-36（odoo.md:51）：绕过权限的系统写必须计入可审计逃逸，否则权限可审计性失效。
- 收敛方向：§12 spec 修订表补一行交互规则（纯声明数据）：accumulate 属系统写、不受发起者写面约束但 MUST 进 audit-log 意图投影；「引用字段跨租户校验缺失」按 decision-brief:204 独立登记。
- 影响文件：RFC-0021、spec/02-kernel.md、RFC-0002 落点、audit-log pattern 文档。

### GAP-0021-06 | minor | money/quantity 入相容闭集但口径（币种/UoM）无规则

- 业务场景：多币种收款累加、多计量单位数量累加。
- 现状为何不行：§6（:180-186）相容闭集含 `money`/`quantity`，而多币种/单位折算本轮明确不做（:258；ledger.md:284 UoM 亦 Unspecified）⇒同名异口径类型进 `add` 后由 DB 静默决定，违背「无消费方字段不落地」纪律（RFC-0020:170）。
- 收敛方向：本轮相容闭集收窄为 {integer, decimal}；或给 money 加币种相同断言、quantity 加同单位断言（CAP-019 文案扩展）——均为声明层收窄。**若走断言路径需先定诊断号**：币种/单位校验目前只能落 KERN-009，而该码注册语义只写「字段类型闭集 / reference target」（`internal/diagnostic/codes.go:63`），实际有 35 处用它报 `.unit`/`.currency`/`.scale` 错（`internal/bir/field_types.go:190-472`，:163 注释自陈「Every failure reuses KERN-009」）——一码多义，累计的单位/币种错会被读成字段类型错，宜先收口或另立号。
- 影响文件：RFC-0021 §6、codes.go/code-mapping.md。

### GAP-0021-07 | minor | 重放保护断言无条件成立

- 业务场景：lifecycle 加纠正/重开边后的累计正确性。
- 现状为何不行：§5.2（:168-171）把状态机重放保护写成普适属性，实际仅当变迁目标态无重入边时成立（本轮 completed 为终态故安全）；一旦引入 amend/correction 类边（EN-22 erpnext.md:28、WD-04 workday.md:14），同边二次 transition 合法即二次累加且无诊断。
- 收敛方向：补条件 MUST（声明该保护依赖「目标态不可回退」），或 Expand 期检查回边给 info 诊断。
- 影响文件：RFC-0021 §5.2、docs/patterns/lifecycle.md。

### GAP-0021-08 | minor | computed 字段作 value 来源未声明、求值时点未明确

- 业务场景：阶梯返点（增量 = 行小计 × 率）——§9G（:242）拒 CEL 后唯一声明层路径。
- 现状为何不行：§3.1 :100 仅「宿主字段（数值）」；effect 在状态更新后执行（§11 示意 :284-291 读已 update 的 `$locked`），computed 物化列是否已重算未规定；BIR 0.3 禁 money/decimal 上 computed（capability-matrix.md:54）使金额类源只剩 integer 列。
- 收敛方向：声明层写明 value 允许 computed 物化列及其求值时序；不支持则给诊断而非实现自选。
- 影响文件：RFC-0021 §3/§6、spec/02-kernel.md。

### GAP-0021-09 | minor | 窄槽台账收口与 `effects` 撞名

- 现状为何不行：落点选在声明层（hook 词未进 BIR，方向正确，未违「双 IR 纯净」），但 Closes 对象 capability-matrix.md:41 行名「transition_hooks（窄槽）」关闭后无收口动作（§8 影响面 :212-227 不含该文件）；且 spec/05:70,76 已另有 `effects: EffectTag*`（ServiceCapability 副作用类别标注，含 `database_write`），§12（:305）拟向同文件加第三义。
- 收敛方向：修订派发时一并——matrix 行改指 `actions.effects.accumulate`；spec/05 内两义异名或加明确条款。纯词汇表手术，不动编译逻辑。
- 影响文件：capability-matrix.md、spec/05-actions-and-capabilities.md。

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：与 **RFC-0003 / docs/patterns/ledger.md** 共享「事件改变累计量」语义，本 RFC 走原地增量、对方走不可变流水物化（I1），两侧对部分派生量跟踪的认领重叠（GAP-0021-01）；与 **RFC-0020** 兼容声明成立（effects 判别式并列、不动 service 变体），但 CAP-005 语义修订与 spec/05 派发时序构成 ordering 问题；与 **RFC-0013** 并存两种「引用 transition」语法（enrichment vs lifecycle_pin）；与 **RFC-0002** 的 WSB/写作用域接缝未着墨（GAP-0021-05）；与 **spec/05** 存在 `effects` 术语撞名；与伴随文档 **decision-brief** 的口径漂移一处（Q8「待查证」vs「已查清」，建议 RFC §2 随实现批勘误）。owner 已裁事项（D-27/D-31 的 Q1-Q8 全部答复、本轮不实现、status 保持 draft）本报告未重开，冲销/命令宿主两项风险走 owner_escalations。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g13 · 基线提交 4fbfcf5 · 复核条目 31（front matter 10 / 缺口 9 / 抽样 12）· 报告表内 24 行（同类合并）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | FM-1 ledger 数量账归属 | 重叠 | 成立 | ledger.md:191「部分派生量跟踪…归本 Pattern 数量账」；document-flow.md:27,210 双侧同判 | 无改动 |
| 2 | FM-2 RFC-0003 I1/Repost | 重复定义 | 成立 | RFC-0003:133「balance.on_hand == Σ hard_journal.delta_on_hand」；:139-147「序进 Pattern，算法进 Target」 | 无改动 |
| 3 | FM-3 `effects` 两义 | 术语漂移 | 成立 | spec/05:70 `effects: EffectTag*`；:76 `EffectTag ::= … database_write` | 无改动 |
| 4 | FM-4 lifecycle 钉子形状 | 边界重叠 | 成立 | RFC-0013 §6.2 :171-190（`:190` MUST NOT 私造参数语法）；ledger.md:150 `on_transition` 已按此声明 | 无改动 |
| 5 | FM-5 CAP-005 修订 vs RFC-0020 | 时序冲突 | 成立 | RFC:203 修订行；RFC-0020:106,109；README.md:70「0020 accepted 未吸收」 | 无改动 |
| 6 | FM-6 Q8 事实状态相反 | 重复定义 | 成立 | brief:185「此项已查清…结论：不施加」vs RFC:65「待查证」 | 无改动 |
| 7 | FM-7 WSB 接缝 | 边界重叠 | 成立 | RFC-0002:144-146「WSB MUST 只能收紧」；RFC:353 仅裁分区 scope | 无改动 |
| 8 | ESC-1 op 已裁出处 | D-27 与 D-31 并列引 | 部分成立 | D-27:973 裁 Q3 只 add；D-31:1029-1042 只补裁 Q2 重放，不涉 op | 已改引用（去掉 D-31 对 op 的挂靠） |
| 9 | ESC-2 划界归属非本审可决 | 需 owner | 成立 | ledger.md:191、document-flow.md:210 属他份 draft 正文 | 无改动 |
| 10 | ESC-3「GAP 见 §5 第 4 条」 | 指向报告 §5 | 不成立 | 本报告 §5 为无编号单段；所指实为 front matter `cross_cutting_claims` 第 4 条（RFC-0013） | 已改指向 |
| 11 | GAP-0021-01 划界缺失 blocking | blocking | 成立 | RFC:180-186 类型闭集无禁用条款；OPEN-QUESTIONS 对 `ledger/accumulate/累计` grep -Ec = 0；RFC-0003:161 已留 PAT-CONFLICT-001 | 无改动 |
| 12 | GAP-0021-02 行级扇出 blocking | blocking | 成立 | RFC:96-100 字段表 `via`/`value.field` 均单值；:256-261 明确不做清单无扇出预留 | 已改行号（原 :260-261） |
| 13 | GAP-0021-03 上限阻止 major | major | 成立 | lifecycle.md:175「守卫 MUST 为纯 Expression（无跨记录查询）」；RFC-0020 §6 :243-257 谓词读宿主字段 | 无改动 |
| 14 | GAP-0021-04 冲销过渡落点 major | major | 部分成立 | 机制成立，但 OTC-receipt-ledger 条目在 out-of-model-registry.yaml:57-61，不在 capability-matrix.md:57-61（该处为响应信封/computed 范围） | 已改引用 |
| 15 | GAP-0021-05 权限横切 major | major | 成立 | RFC:353 为全文唯一权限条款；RFC-0002:144-146；OD-36 odoo.md:51 | 无改动 |
| 16 | GAP-0021-06 口径 minor | minor | 成立 | RFC:180-186 含 money/quantity；ledger.md:284 UoM Unspecified；RFC-0020:170；KERN-009 注册语义（codes.go:63）未覆盖 field_types.go 的 35 处 unit/currency/scale 报错 | 已补注（KERN-009 一码多义） |
| 17 | GAP-0021-07 重放保护 minor | minor | 成立 | RFC:168-171 把 `case_allowed` 写成普适属性；workday.md:14 WD-04 Correction/Rescind | 无改动 |
| 18 | GAP-0021-08 computed 来源 minor | minor | 成立 | capability-matrix.md:21 C9、:54 禁 money/decimal 上 computed；RFC:242 拒 CEL | 无改动 |
| 19 | GAP-0021-09 窄槽收口 minor | minor | 成立 | capability-matrix.md:41 仍名 `transition_hooks`；RFC §8 :212-227 不含该文件 | 无改动 |
| 20 | §1 D2「RC-02 声明 7 行」 | 7 行 | 不成立 | 声明实为 9 行（RFC:81-89；样例 business.ir.yaml:507-515 同形） | 已改论断（9 行） |
| 21 | §2A business.ir 行号 232/424/441 | 指向字段与变迁 | 不成立 | 实为 :233 received_cents、:425 sales_order、:442 complete（92e22fc 在 :154 插 1 行，其后整体 +1） | 已改行号 |
| 22 | §2A「该声明是死声明」 | 当前不执行 effects | 不成立（基线过期） | `templates/laravel/overlays/controller.php.jet:169` 已调 `ActionController::applyEffects`（92fce5c）；F9 待勘误 | 已改论断 |
| 23 | §2B §3 语料抽样 | 同型需求大量 | 成立 | saleor.md:40 SA-22；shopex-oms.md:39-40 SX-24/25；odoo.md:35-37；erpnext.md:26,28,29；medusa.md:28,44 | 无改动 |
| 24 | §2C 引证抽样 | 三路全堵 | 成立 | capability-matrix.md:47；RFC:324-325 Q4；RFC-0020:243-257 | 无改动 |

本节小结：成立 18 / 部分成立 2 / 不成立 4；verdict 保持 **pass-with-gaps**，理由：两处 blocking（划界缺失、行级扇出不可表达）证据经复核均未被推翻，也不受实现批已落地影响。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
