---
audit: rfc-audit-2026-10-18
rfc: ADR-0001
title: "ADR-0001: sc-mini → software-compiler 整合底座决策"
status_in_index: accepted
verdict: pass-with-gaps
scores: {D1: 3, D2: 3, D3: 4, D4: 2, D5: 3, D6: 4}
blocking_gaps: [GAP-ADR0001-1, GAP-ADR0001-2]
corpus_checked: [corpus/systems/erpnext.md, corpus/systems/workday.md, corpus/systems/shopex-oms.md, corpus/systems/infor-epicor.md]
spec_checked: [spec/01-scope-and-model.md#2.4, spec/02-kernel.md#2.4, spec/03-pattern-composition.md#3.4, spec/03-pattern-composition.md#7, spec/08-versioning-and-evolution.md#4.2, spec/08-versioning-and-evolution.md#4.3, spec/appendix-b-open-decisions.md#G1, docs/rfcs/README.md#规范落点台账]
cross_cutting_claims:
  - with: RFC-0016
    topic: 「约定归 target」分层判据的出处
    this_rfc_says: ADR `:1368`、`:1552` 两处引用「§8.6 的判据」，但 ADR 全文无 §8.6 节
    other_says: RFC-0016 `:517` 才有 §8.6（路径形态归 target），判据正文在 `:576-595` §8.7（owner 裁决）
    kind: boundary-overlap
  - with: RFC-0017
    topic: money 的存储口径
    this_rfc_says: ADR `:1116` 「`money` 类型使用 `int` 存储，以分为单位」
    other_says: RFC-0017 `:299` 「不是所有 money 都以分为单位，而是以该币种的最小货币单位为单位」；spec/02-kernel.md `:82` 已按 RFC-0017 修订
    kind: duplicate-definition
  - with: RFC-0017
    topic: §13 条目号 D-mig-7
    this_rfc_says: ADR `:1157` 已是「D-mig-7 D4：provenance 分层承载」
    other_says: RFC-0017 `:635` 「本 RFC 提议按同格式新增 D-mig-7」
    kind: duplicate-definition
  - with: RFC-0017
    topic: 引用 ADR 的锚点行号
    this_rfc_says: ADR 的「Q15/Q16 与 v1 等价清单的关系」在 `:1562-1567`，D-mig-5 起于 `:1112`
    other_says: RFC-0017 `:624` 写 `:1548-1553`，`:632` 写 D-mig-5「`:1104`」
    kind: duplicate-definition
  - with: RFC-0020
    topic: crud 默认动词集与 catalog 实体收敛
    this_rfc_says: ADR `:593` 「默认 5 个全开；catalog 实体只开 list」
    other_says: RFC-0020 `:202`「catalog 实体默认同样 5 个全开（owner 2026-10-09 审阅裁决）」；`00-decisions.md:127` 已改写
    kind: duplicate-definition
  - with: RFC-0018
    topic: §14 Q5（跨实体同名 range）是否仍开放
    this_rfc_says: ADR `:1282` Q5 仍列为待决、`:448` 「待 RFC 决定」
    other_says: RFC-0018 `:8` Closes 明写「§14 Q5」，状态 accepted（docs/rfcs/README.md `:32`）
    kind: ordering-conflict
  - with: RFC-0022
    topic: §14 Q9（命名切片落点）是否仍开放
    this_rfc_says: ADR `:1286`/`:631` 「待 RFC 决定」，列三个候选
    other_says: RFC-0022 `:95` F28 落点已定（search 编译期 `slices`），并否决另两个候选
    kind: ordering-conflict
  - with: gap.md
    topic: GAP-002（软删除）状态与读侧表达位
    this_rfc_says: "ADR `:1463` 「GAP-002 保持 open，含 #1 trait 缺失 + #2 表达位 + 读侧过滤」"
    other_says: gap.md `:182-185` 「✅ 已关闭（2026-10-18，代码复核）：三段链路齐全」，三段为 trait + migration，未含读侧表达位
    kind: duplicate-definition
  - with: docs/planning/integrate-sc-mini/DECISION-JOURNAL.md
    topic: 诊断码分配的所有权
    this_rfc_says: ADR `:1009-1013` 诊断码唯一映射由 S2a 维护，「分配权仍在 S2a」，其他任务不自行分配
    other_says: DECISION-JOURNAL D-37 `:1138/:1141`（owner 径改 `code-mapping.md` 的 `PRES-048` 标签）与 D-44 `:1272-1279`（owner 指定 `PRES-023`、`PRES-070`、`PRES-071/072/073`）
    kind: boundary-overlap
  - with: docs/rfcs/RFC-0011
    topic: 实现真相的权威来源排序
    this_rfc_says: ADR `:14-16` 效力边界自述「ADR 记录是什么」，`:11` 声明不修改 spec 正文
    other_says: RFC-0011 `:19`「实现真相仍以 ADR-0001 / 00-decisions.md 为准」，而 docs/rfcs/README.md `:42` 与 spec/08 `:98` 规定同一条 MUST 最终以 spec/ 为唯一现行法律
    kind: ordering-conflict
  - with: patterns/registry/field-security.yaml
    topic: 字段安全维度与 Data Projection 授权输入
    this_rfc_says: ADR `:1541-1543` 只把 `ReadableBy` 与 `Mask` 两轴落到 DP，`:973` 的「未迁移能力显式 pending」登记义务未列 field-security 其余维度
    other_says: field-security.yaml `:66`/`:73`/`:214`、`:253` 已含 `readable_by`/`writable_by`/`when`/`profiles`；docs/patterns/field-security.md `:7` 记这些维度「仍未投影」
    kind: boundary-overlap
  - with: RFC-0021
    topic: 条目短码命名空间
    this_rfc_says: ADR §13 用 `D-mig-N`，同时 §0 来源表 `:8` 引入人审裁决短码 D1–D9
    other_says: RFC-0021 `:61` 只能写成「ADR D5」并附 `:1171-1194` 才能定位
    kind: terminology-drift
owner_escalations:
  - 「owner 已裁『查询参数级或 endpoint 级即可』（ADR `:1445`），不推翻该裁定。风险：该表达位在 spec/、patterns/registry/、templates/ 全无落点（全仓 grep `with_trashed`/`withTrashed` 仅命中 ADR 与本审计目录的报告），且 gap.md `:182` 已记 GAP-002 关闭，请裁定它登记在哪个闭集词条与由谁落地。」
  - 「owner 已裁 Q17 = A + C（ADR `:1537`），不推翻。风险：逐字段 × 角色口径下，字段分组／安全域授权（EN-31 `:38`、WD-30 `:42`）无表达位，而 field-security.yaml `:253` 已有 `profiles` 分组模板词汇，请裁定分组轴归 field-security 还是新 Pattern。」
  - 「owner 已裁『文档让路给代码，碰到该 ADR 时再改』（DECISION-JOURNAL D-37 `:1139`，`:1141` ⛔ 不改 ADR 正文），不推翻。风险：ADR 是 6 份 accepted RFC（RFC-0017/0018/0019/0020/0022/0023；另 RFC-0011/0021 两份 draft 亦引用，`grep -l "ADR-0001" docs/rfcs/RFC-*.md` 实测）的引用出处，悬空锚点、号冲突、双状态会在『碰到』之前先被引用，请裁定是否补一条『ADR 只留决策、法律迁 spec（spec/08 `:98`）』的收口令。」
  - 「owner 已裁 D-pres-10 管线顺序『登记不裁』（DECISION-JOURNAL D-25 `:1377`，⛔ 不改文档、⛔ 不改实现），不推翻。风险：ADR `:774-788` 正文仍写『PS 不再作为 Lower 之后的 overlay』，与现状相反且未就地标 pending，新会话会读作 MUST，请裁定是否加标注。」
  - 「owner 已批准 `annotate` 不迁移（ADR `:732-740`）与 `method`/`path` 覆盖不迁移（`:597/:602`），不推翻。风险：同一逻辑端点的跨形态表达（REST 与 rpc 两形）在底座里只剩 once 手写区，请裁定是否需要声明位。」
  - 「底座决策全文零语料证据（ADR 内 `corpus`/`语料` 命中数为 0，`:10` 自认非 appendix-b 单号），而 appendix-b 的 P0/P1 空洞 G1（`:19`，strong/8 systems）、G14（`:32`）、G13 与 G2（spec/01 `:63-69`）从未进入 ADR 范围或 §14。请裁定父级决策是否需要补范围声明与语料锚点。」
evidence_confidence: high
verified: {by: verify-g15, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 30, corrected: 13, verdict_changed: false}
---
## 1. 一句话结论

底座决策可以作为「吸收 vs 重设计」的范围记录投产使用，但**不能继续充当现行法律**：高频路径（CRUD、金额、报表、动作契约）确有默认表达位且失败可见性成体系（`:336`、`:480`、`:1091`），然而它正文里并存着已被后续 accepted RFC 推翻的口径（money 存储、catalog 默认动词、Q5/Q9 状态），同一文档对同一条目给出两套状态（Q15 `:1324` ✅ vs `:1416` ⏳；Q17 `:1294` ✅ vs `:1534` ⏳），并且作为 6 份 accepted RFC（另 2 份 draft）的引用出处存在悬空锚点与条目号冲突——新会话只读 ADR 会取到被推翻的真值。

## 2. 常用需求走一遍

三个场景都按底座自身词汇书写，**均为示意**，不代表真实语法。

**场景 A｜单价是金额，前端要显示币种**（OMS/ERP 高频；`corpus/systems/erpnext.md` 金额列同型）

```yaml
# BIR（示意）
fields:
  - {name: unit_price, type: money}
# PS（示意）
table: {columns: [unit_price]}
```

顺畅度：**顺畅**。底座把卫星常量键规则裁成闭集且写明「无条件输出、不进入授权分拣」（`:345-362`），并规定「声明后仍输出 = 缺陷，必须发诊断」（`:336`），链路可验证。卡点：`:1116` 的「int 存储、以分为单位」已被 RFC-0017 `:299` 与 spec/02 `:82` 取代，按 ADR 写会得错存储与错换算——**见 GAP-ADR0001-2**。

**场景 B｜成本价仅财务可见，其他人看末位掩码**（`erpnext.md` EN-31 同型的逐字段版）

```yaml
patterns:
  field_security:
    fields:
      - {field: cost, readable_by: [finance], mask: {default: "***"}}
```

顺畅度：**单字段顺畅**。A + C 的落点与 `Mask.Default` 暂定 `***` 都在（`:1537-1543`、`:5`），`AuthTrimmed` 的记账规则在 `:325-333`（含 2026-10-05 澄清「编译期不可见者=被裁集，运行时受限者=受限全集」）。不顺：同一规则要覆盖 8–12 个成本字段 × 3 个角色时，底座只给了逐字段轴，`profiles` 分组形态未进 Q17 落点、ADR 的未迁移登记也未列它（HEAD 只以 `field-security:profile` 记为 pending，不产出分组轴）——**见 GAP-ADR0001-4**（§3 展开）。

**场景 C｜首页 stat-card 的数字与列表列口径必须一致**（`00-decisions.md` 报表域高频）

```yaml
patterns:
  reporting:
    metrics:    [{name: order_amount, agg: sum, field: total, date_field: created_at, unit: currency}]
    ranges:     [{name: last_30d}]
    breakdowns: [{metric: order_amount, by: status}]
```

顺畅度：**结构顺畅、状态不洁**。闭集 `agg`（`:421-428`）、breakdown 只引用同宿主 metric/dimension（`:464-472`）、被聚合字段若被裁掉报诊断（`:480`）、跨宿主同名 range 必须一致否则诊断（`:448`）都是有效约束。一处真别扭：`:1282` 仍把 Q5 列为待决而 RFC-0018 `:8` 已 Closes 它（GAP-2）。另有一处**起草期实测已过期、不再构成别扭**：ADR `:458` 写「现产物分页与 CapIR 分页能力无关（硬编码 20/上限 100）」，但 HEAD 的 L3 请求投影已消费 `DefaultPageSize`/`MaxPageSize`（`internal/projection/requests.go:59-65`，声明值优先、缺省回落 20/100），`Paginated`/`PerContextPageSizeOverrides` 亦已落成机器可读 pending（`internal/lower/lower.go:414-418`）——**见 GAP-ADR0001-7**（已据此降级）。

## 3. 个性化需求走一遍

**机制 1｜字段分组授权 / 安全域**：`corpus/systems/erpnext.md:38` EN-31（Permission Level：字段分组编号 0–9，每组按角色配读写）与 `corpus/systems/workday.md:42` WD-30（Security Domain：把可保护事项分组后批量 view/modify）——两个独立系统同型，语料自身就点名「field-security 参数应容纳字段组形态」。

判定：**受控扩展点存在，但底座没接**。`patterns/registry/field-security.yaml:253` 的 `profiles` 就是可复用安全模板，`:73` 已有 `writable_by`、`:214` 已有 `when`；`docs/patterns/field-security.md:7` 明确这些维度「仍未投影」。底座的 Q17 落点只登记 `ReadableBy` + `Mask`（`:1541-1543`），而 `:973` 规定「未迁移能力显式 pending」是**登记义务**——`profiles`/`writable_by`/`when` 未出现在该登记里，也未出现在 §13 的甲/乙/丙三张表（`:1242` 甲、`:1244-1255` 乙、`:1257` 丙）与 37 键清单（`:1261`）。HEAD 的 lower 已把 `readable_by`/`writable_by`/`mask`/`when` 投影到 `tir.Field`（`internal/lower/fields.go:215-228`、`authz.go:112-128`），但**分组轴仍缺**：`profile` 只登记为 pending（`internal/lower/lower.go:437-439` 的 `field-security:profile`），不产出任何分组授权形状。结果：生产只能逐字段 × 角色枚举，样板随字段数线性膨胀。

**机制 2｜库存五桶 + 质检分流入库**：`corpus/systems/shopex-oms.md:24` SX-10（实际/可用/锁定/在途/**次品**，次品桶是退货质检后的显式扩展）与 `:40` SX-25（按良/不良质检分别入正品/次品桶）。

判定：**这是底座做对的一类**。桶集合是 registry 数据：`patterns/registry/ledger.yaml:24-29` 声明 `buckets` 为 `bucket_id_list`，`:156` 给默认集，`:111-128` 用不变式约束「每个声明桶必须有非零增量向量」，扩展新桶＝改数据，符合内核 4（代码是产物）。但底座对该域**既无裁决也无登记**：ADR `:10` 自认「非 appendix-b 单号」，全文零语料命中，G15（多桶余额，`docs/rfcs/README.md:17` 状态 draft）从未被列进底座范围表，因此「canonical buckets 扩展」在 §13 的甲/乙/丙三张表里没有行——扩展点可用，但底座决策对它保持沉默。

## 4. 缺口清单

| GAP | 严重度 | 业务场景 | 现状为何不行（行号） | 四条内核下的收敛方向 | 影响的 spec/pattern/registry 文件 |
|---|---|---|---|---|---|
| GAP-ADR0001-1 | blocking | 客服/财务查已软删除的历史订单与归档主数据 | 底座裁了意图（`:1430` 记「withTrashed 无任何表达位」、`:1437` 判定表达位属 BIR 输入契约变更、`:1445` owner 定查询参数级/endpoint 级、`:1463` 要求 GAP-002 保持 open 含表达位），但 spec/、`patterns/registry/`、`templates/` 无任何对应词条（全仓 grep 仅命中 ADR 与本审计目录报告），同时 gap.md `:182-185` 已记「✅ 已关闭」——同一需求两份真值 | 改词汇表：在 search Pattern 的 L3 请求限定闭集里新增一个「含已删记录」取值，由 DP L1/L2 消费、按角色门控，不在 `lower` 加分支；状态口径收口到 gap.md | `patterns/registry/search.yaml`、`spec/03-pattern-composition.md`、`docs/RFC-0XXX-data-projection-interface.md`、`gap.md` |
| GAP-ADR0001-2 | blocking | 任何新会话/新成员只读 ADR 落地报表或字段类型 | 已被取代的口径仍以正文形式并存：`:1116` money 以分为单位（vs RFC-0017 `:299`、spec/02 `:82`）、`:593` catalog 只开 list（vs RFC-0020 `:202`、`00-decisions.md:127`）、`:1282` Q5 与 `:1286` Q9 仍列待决（vs RFC-0018 `:8`、RFC-0022 `:95` 已 accepted）、`:1140` 两个参数尚未定（RFC-0017 已定最小货币单位 `:299` 与 `bigint` 位宽 `:16`/`:381`）；同文档同条目双状态：`:1324` ✅ vs `:1416` ⏳、`:1294` ✅ vs `:1534` ⏳；`:1567` 要求的「本轮两项需并列登记」在 gap.md 与 `00-decisions.md` 均无对应条目 | 收口为「ADR 只留决策 + 指向现行法律」：MUST 迁 `spec/`，正文状态列改为引用 `docs/rfcs/README.md` 台账（spec/08 `:98` 的既定法律，非新裁定）；纯文档/数据层修改，不触碰编译逻辑 | `spec/08-versioning-and-evolution.md#4.2`、`docs/rfcs/README.md`、`spec/02-kernel.md`、`00-decisions.md` |
| GAP-ADR0001-3 | major | 下游 RFC 按 ADR 行号取证（RFC-0017/0021/0022/0023 均如此引用） | 悬空锚点：`:1368`、`:1552` 引用「§8.6 的判据」而 ADR 无该节，判据正文在 RFC-0016 `:517/:576-595`，RFC-0017 `:130/:843` 已把「ADR-0001 §8.6」当作分层判据出处传播；条目号冲突：RFC-0017 `:635` 提议新增 D-mig-7，而 `:1157` 已是 D-mig-7；行号错位：RFC-0017 `:624` 指 `:1548-1553`（实为 `:1562-1567`）、`:632` 指 D-mig-5 `:1104`（实为 `:1112`）；`:1376` 保留「PHP 5.3+ 四舍六入五成双」，被自身 `:1379-1388` 实测推翻；仓库自身已就锚点漂移发出警告（`OPEN-QUESTIONS.md:32` 「引用已漂移（正文行号勿盲信）」） | 一份定义：判据唯一归属写回 RFC-0016/target 词汇表条目，ADR 侧只留结论；条目号冲突与行号错位属文档数据修正，零编译改动 | `docs/rfcs/RFC-0016`、`docs/rfcs/RFC-0017`、`ADR-0001` 自身锚点 |
| GAP-ADR0001-4 | major | 财务字段组、PII 字段组、HR 安全域批量授权（EN-31、WD-30） | Q17 落点只两轴（`:1541-1543`），分组形态的既有词汇 `profiles` 未进底座的 pending 登记（`:973` 登记义务；`field-security.yaml:253` 的 `profiles` 无对应行），§13 甲/乙/丙三张表（`:1242` 甲、`:1244-1255` 乙、`:1257` 丙）与 37 键清单（`:1261`）亦无该轴；HEAD 虽已把 `readable_by`/`writable_by`/`mask`/`when` 落到 `tir.Field`（`internal/lower/fields.go:215-228`、`authz.go:112-128`），但 `profile` 只登记为 pending（`internal/lower/lower.go:437-439`），不产出分组授权形状 | 改 registry 词条：由 field-security Pattern 的 `profiles`/组轴承载，授权分拣仍在 DP L1 消费；扩 Pattern 参数而非在 lower 加特例 | `patterns/registry/field-security.yaml`、`docs/patterns/field-security.md`、`spec/03-pattern-composition.md#3.4` |
| GAP-ADR0001-5 | major | 审批中金额字段只允许财务改写、其余角色只读 | 「按状态」与「按角色」两轴叠加时无落点：`:691` 的判据按「算不算业务错误 / 按状态 / 按角色 / 按业务操作」分派**单轴**——状态走 lifecycle `field_rules`（`:694`）、角色走 field-security `writable_by`（`:695`），同时生效时的**合取代数未定**（spec/03 `:122-123` 把 `field_rules` ∧ WSB 交「须经 RFC 裁决」，`:344` 之后列为 P1/P2 路线图）；`:669` 的 `binding: <BIR constraint>` 与 `:697-700` 的 PS `advisory: true` + `when` 是另两个候选，判据只区分「是否业务错误」，不解决双轴叠加 | 先定唯一落点（声明层一条规则 + 一处合并代数），把双轴合取代数写成 spec 条款；不在编译器里补 if | `spec/03-pattern-composition.md#7`、`theory/INTERACTION.md`、`docs/rfcs/RFC-0011` |
| GAP-ADR0001-6 | major | HCM 调薪按生效日分段（WD-02/03/04 `:12-14`）、制造运行时扩展字段随单据流动（IN-03/04 `:15-16`） | 底座全文零语料证据（`corpus`/`语料` 命中 0），`:10` 自认非 appendix-b 单号；appendix-b 的 G1（`:19` P0/strong/8 systems）、G14（`:32`）与 spec/01 `:63-69` 的 Unspecified 四域从未进入 §14 待决表（`:1276-1294`）；同时 `:1035` 把字段供给固定为「由前半段 Kernel 规范化」、`:655` 把视图种类固定为闭集 `list|form|detail|dashboard`（相对 v1 是扩张，但看板/向导等形态仍无扩展点）、`:593` 把动词封为当前 5 个——底座词汇把「当前值/当前字段集」当默认公理 | 范围声明而非扩张实现：在 §14 增补「未覆盖域 + 归属 RFC」行，把时态/自定义字段/跨记录副作用显式指向 G1/G13/G14/G2 的 owner；口径层只做登记 | `spec/appendix-b-open-decisions.md`、`spec/01-scope-and-model.md#2.4`、`docs/rfcs/README.md` |
| GAP-ADR0001-7 | minor | 租户自定义页大小、审计/预占等 CapIR 已声明但产物无行为的能力 | ADR 把未迁移能力笼统记为散文计数：`:973`（21 个未被消费的 Pattern）、`:1261`（37 个未被 lower 消费的 CapIR 顶层键，逐项列在正文）、`:1149`（`Validatable` 保留为「已声明但当前无消费点的扩展点」）；`:458` 的「现产物页大小硬编码 20/上限 100」已被 HEAD 推翻（`internal/projection/requests.go:59-65` 消费 `DefaultPageSize`/`MaxPageSize`，声明值优先）。机制层已改数据：pending 登记在 `internal/lower/lower.go:414-418`、`:437-439`，经 `:166-167` 写入 `tir.Backend.Pending`（`internal/tir/tir.go:93-99`，排序去重并被 v2 golden 锁定），并由 `internal/lower/zero_consumption_test.go:124-139` 钉住——ADR 未指向该台账，读者只能从散文计数猜现状 | 文档打磨：ADR §13 三张表改为引用 `tir.Backend.Pending` 的登记键（如 `pagination:host_caps`、`field-security:profile`）与消费点，不再维护散文计数；符合内核 4，零编译改动 | `patterns/registry/*.yaml`、`spec/07-conformance.md`、`docs/planning/integrate-sc-mini/tasks/T12a-conformance-target-layers.md` |
| GAP-ADR0001-8 | minor | 跨会话引用底座条目（评审、任务派工） | 标识符命名空间重叠：`V1` 三义——可见性模型（`:308`）、分页 envelope 键裁决项（`:458`、`:1281`）、v1/v2 管线名（`:1112`）；§13 的 `D-mig-N` 与来源表 `:8` 的人审裁决短码 D1–D9 同前缀（RFC-0021 `:61` 因此只能写「ADR D5」再附行号）；§14 的 Q 号与 `OPEN-QUESTIONS.md` 的 Q1–Q4（`:119-210`）不同源，仓库已在 `:35` 发「勿混号」警告；DECISION-JOURNAL 内 D-25 号复用（`:844` Model O 与 `:1377` PS overlay） | 改词汇表：ADR 条目使用单一前缀（`ADR-0001#D-mig-N`），把 S3-0 的 V/D/Q 短码留在原文件 | `S3-0-decisions.md`、`OPEN-QUESTIONS.md`、`DECISION-JOURNAL.md` |
| GAP-ADR0001-9 | minor | 换一个 target（非 Laravel）时读底座决策 | 决策正文内嵌宿主产物示例且未标 informative：`:380` Laravel 产物路径、`:549` `toArray` 与 SRA `visibleFields`，与 `:1039`「不含物理表名/列名/框架词法」及 RFC-0016 `:576-595` 的分层判据在读感上冲突（RFC-0019 `:164-176` 给出正确放置：实现绑定只写在 target 的 `overlays/registry.yaml` 段） | 示例降级为 informative 或迁至 target 侧文档；上游决策文本只留语义键 | `templates/*/overlays/registry.yaml`、`docs/rfcs/RFC-0019` |

## 5. 与相邻 RFC 的关系

本节只陈述 front matter 已登记的交叠，**不作裁决**：

- **RFC-0016 / RFC-0019**：ADR `:1368/:1552` 引的「§8.6」实际在 RFC-0016 `:517/:576-595`（`boundary-overlap`）；RFC-0019 `:164-176` 是同一判据的正确落点示范。
- **RFC-0017**：money 存储口径（`duplicate-definition`）、D-mig-7 条目号（`duplicate-definition`）、引用行号错位（`duplicate-definition`）、以及 `:1376` 已被 ADR 自身 `:1379-1388` 与 RFC-0017 `:337` 记为错误的断言仍在正文。
- **RFC-0020**：catalog 默认动词集（`duplicate-definition`，`00-decisions.md:127` 已改写而 ADR `:593` 未改）；`ACT-*` 保留口径两侧一致（ADR `:641` ↔ RFC-0020 `:458`）。
- **RFC-0018 / RFC-0022**：§14 Q5（`:1282`）与 Q9（`:1286`）在 ADR 仍列为待决，对应 RFC 已 accepted 并在 `docs/rfcs/README.md:32/:36` 登记 Closes（`ordering-conflict`）。
- **gap.md**：GAP-002 的 open/closed 两份真值（`duplicate-definition`），ADR `:1567` 要求的 v1→v2 并列登记无对应条目。
- **DECISION-JOURNAL**：诊断码分配所有权（`boundary-overlap`，D-37 `:1138/:1141` 与 D-44 `:1272-1279` 由 owner 直接指定号位）；「文档让路给代码」「登记不裁」两条裁定限定了本报告的修改边界，故以上均以风险登记而非改动主张提出。
- **RFC-0011 / docs/rfcs/README.md**：实现真相来源的排序（`ordering-conflict`，RFC-0011 `:19` 指向 ADR，README `:42` 指向 spec/）。
- **patterns/registry/field-security.yaml**：FLS 维度与 DP 授权输入的边界（`boundary-overlap`）。
- **RFC-0021**：条目短码命名空间（`terminology-drift`）。

一致项一并登记，以免跨份口径漂移：ADR 对 RFC-0015 `:22/:23` 的描述、`:1171-1194` 的 D5 三项义务（RFC-0021 `:61` 引用准确）、`:661-675`/`:669`/`:677-685`（RFC-0022 `:99/:100` 引用准确）、`:1315-1316` 与 `:1135`（RFC-0023 `:506-507` 引用准确）、以及 ADR `:7` 对 spec/08 §4.3 状态流的引用，均可复核为相符。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g15 · 基线提交 4fbfcf5 · 复核条目 30（front matter 18 / 缺口 9 / verdict 1 / 正文抽样 2）；另全量映射短式行号引用 192 处（107 个唯一行号），跨文件引用抽读原文 33 处。

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | cc#1 悬空 §8.6 | ADR 引「§8.6」而全文无该节，判据在 RFC-0016 | 成立 | ADR 仅 `:1368`/`:1552` 出现「8.6」，`^## ` 无 §8.6；RFC-0016 `:517` 为 §8.6、`:576` 起为 §8.7 判据表 | 无改动 |
| 2 | cc#2 money 口径 | `:1116` 以分为单位 vs RFC-0017 `:299`、spec/02 `:82` | 成立 | ADR `:1116`「int 存储，以分为单位」；RFC-0017 `:299`「以该币种的最小货币单位为单位」；spec/02 `:82` 注「BIR 0.4 起由 RFC-0017 修订」 | 无改动 |
| 3 | cc#3 D-mig-7 号冲突 | ADR `:1157` 已是 D-mig-7，RFC-0017 `:635` 再提议新增 | 成立 | ADR `:1157` 标题即「D-mig-7 D4：provenance 分层承载」；RFC-0017 `:635`「本 RFC 提议按同格式新增 D-mig-7」 | 无改动 |
| 4 | cc#4 引用行号错位 | RFC-0017 `:624` 指 `:1548-1553`、`:632` 指 D-mig-5 `:1104` | 成立 | ADR `:1562` 为「Q15/Q16 与「v1 等价清单」的关系」、`:1112` 为 D-mig-5 标题；RFC-0017 `:624`/`:632` 原文如述 | 无改动 |
| 5 | cc#5 catalog 动词集 | ADR `:593` vs RFC-0020 `:202`、00-decisions `:127` | 成立 | 三处原文一致；00-decisions `:127` 已写「catalog（lookup 宿主）同样默认 5 全开（Q1 裁决，2026-10-09）」 | 无改动 |
| 6 | cc#6 §14 Q5 | ADR `:1282`/`:448` 仍待决 vs RFC-0018 `:8` Closes | 成立 | RFC-0018 `:8` Closes 明写「§14 Q5（跨实体同名 range）」；README `:32` 登记 RFC-0018 accepted | 无改动 |
| 7 | cc#7 §14 Q9 | ADR `:1286`/`:631` 仍待决 vs RFC-0022 `:95` | 成立 | RFC-0022 `:95` F28「命名切片落点 = search Pattern 编译期 `slices`」，并否决 lifecycle 派生与实体级 `scopes:` | 无改动 |
| 8 | cc#8 GAP-002 双状态 | ADR `:1463` open vs gap.md `:182-185` 已关闭 | 成立 | gap.md `:182`「✅ 已关闭（2026-10-18，代码复核）」，`:183-185` 为 lower 载体/trait/migration 三段，无读侧表达位 | 无改动 |
| 9 | cc#9 诊断码所有权 | ADR `:1009-1013` vs D-37 `:1138`/`:1141`、D-44 `:1272-1279` | 成立 | ADR `:1013`「分配权仍在 S2a」；D-37 `:1138` 改 `PRES-048` 标签、`:1141` 落地；D-44 `:1272` 标题 | 无改动 |
| 10 | cc#10 真相来源排序 | RFC-0011 `:19` 指向 ADR vs README `:42`/spec/08 `:98` | 成立 | RFC-0011 `:19`「实现真相仍以 ADR-0001 / 00-decisions.md 为准」；README `:42`「同一条 MUST 最终以 `spec/` 为唯一现行法律」 | 无改动 |
| 11 | cc#11 字段安全维度行号 | 「field-security.yaml `:60-74`、`:253` 已含 writable_by/when/profiles」 | 部分成立 | `:60-74` 只有 profile 描述/`readable_by`(`:66`)/`writable_by`(`:73`)；`when` 在 `:214`，`profiles` 在 `:253` | 已改行号 |
| 12 | cc#12 条目短码命名空间 | ADR §13 `D-mig-N` 与 `:8` 的 D1–D9 同前缀 | 成立 | ADR `:8` 来源表含「人审裁决 D1–D9 / V1–V7」；RFC-0021 `:61` 只能写「ADR D5」并附 `:1171-1194` | 无改动 |
| 13 | E1 with_trashed 落点 | 全仓 grep 仅命中 ADR 自身 | 部分成立 | spec/、registry、templates 零命中成立，但 OWNER-DECISIONS.md `:172` 亦含该词（本审计目录内） | 已改措辞 |
| 14 | E2 分组授权归属 | Q17=A+C 已裁，`profiles` 轴落点待裁 | 成立 | ADR `:1537` A+C；erpnext `:38` EN-31、workday `:42` WD-30 同型；field-security.yaml `:253` profiles | 无改动 |
| 15 | E3 引用面「7 份」 | ADR 是 7 份 accepted RFC 的引用出处 | 部分成立 | `grep -l ADR-0001 docs/rfcs/RFC-*.md` 命中 8 个号（0011/0017/0018/0019/0020/0021/0022/0023），其中 Status 为 accepted 的只有 6 份（0011/0021 为 draft） | 已改论断（`§1` 与 E3 两处） |
| 16 | E4 D-pres-10 管线顺序 | D-25 `:1377` 登记不裁，ADR `:774-788` 仍写 MUST 且未标 pending | 成立 | DECISION-JOURNAL `:1377`「登记不裁…⛔ 不改文档、⛔ 不改实现」；ADR `:784`「PS 不再作为 Lower 之后的 overlay」 | 无改动 |
| 17 | E5 annotate / method-path | ADR `:732-740`、`:597`/`:602` | 成立 | `:732` D-pres-7 标题、`:740`「唯一一条纯删除」；`:597` 不迁移行、`:602` 后果 | 无改动 |
| 18 | E6 零语料 + 空洞域 | ADR 内 corpus/语料 命中 0；G1 `:19`、G14 `:32`、G13/G2 见 spec/01 `:63-69` | 成立 | `grep -c` 两词均 0；appendix-b `:19` G1（P0/strong/8 systems）、`:32` G14；spec/01 `:65-68` 四域 | 无改动 |
| 19 | GAP-1 blocking | 表达位全无 + gap.md 已关闭 → 双真值 | 成立 | 全仓 grep `with_trashed`/`withTrashed` 只命中 ADR 与本审计目录报告；`patterns/registry/`、`spec/`、`templates/` 零命中；gap.md `:182` 已关闭 | 无改动（仅补 grep 范围） |
| 20 | GAP-2 blocking | 多处被取代口径并存 + 同条目双状态 | 部分成立 | `:1116`/`:593`/`:1282`/`:1286` 逐条成立；`:1324` ✅ vs `:1416` ⏳、`:1294` ✅ vs `:1534` ⏳；`:1567` 两项并列登记在 gap.md 与 00-decisions 均无条目（实测 0 命中） | 已改精度 |
| 21 | GAP-3 major | 悬空锚点 + 条目号冲突 + 行号错位 + 自身推翻的断言仍在 | 成立 | RFC-0017 `:130`/`:843` 引「ADR-0001 §8.6」；ADR `:1376`「PHP 5.3+ 四舍六入五成双」被 `:1379-1388` 实测推翻；OPEN-QUESTIONS `:32` 已警告漂移 | 无改动 |
| 22 | GAP-4 major | profiles 未进登记、DP L1 只消费 readable_by | 部分成立 | 分组轴确实缺（lower.go `:437-439` 只登记 `field-security:profile`）；但 `writable_by`/`mask`/`when` 已落到 `tir.Field`（lower/fields.go `:215-250`、authz.go `:112-128`），非「只消费 readable_by」 | 已改论断 |
| 23 | GAP-5 major | 三个候选落点且无优先级 | 部分成立 | ADR `:691-700` 已有判据按「是否业务错误 + 单轴作用域」分派（状态→`:694`、角色→`:695`），不是「无优先级」；真正未定的是双轴叠加的合取代数（spec/03 `:122-123`） | 已改论断 |
| 24 | GAP-6 major | 举 `:655` 为「把视图种类封为当前语义」 | 部分成立 | ADR `:655` 是把视图种类由 `{list,form}` **扩为**四种（相对 v1 是扩张）；`:593` 五动词、`:1035` 字段供给两条成立 | 已改论断 |
| 25 | GAP-7 major | 未迁移能力只以散文承载，T0 无法消费 | 部分成立 | HEAD 已改数据：lower.go `:414-418`/`:437-439` 登记 → `:166-167` → `tir.Backend.Pending`（`:93-99`，排序去重并被 golden 锁定），zero_consumption_test `:124-139` 钉住；`:458`「硬编码 20/100」被 projection/requests.go `:59-65` 推翻 | 已改严重度（major→minor）并改论断 |
| 26 | GAP-8 minor | V1 三义 + D 短码 + Q 号 + D-25 号复用 | 成立 | ADR `:308`/`:458`/`:1281`/`:1112`；OPEN-QUESTIONS `:35`「勿混号」、Q1–Q4 在 `:119-210`；DECISION-JOURNAL `:844` 与 `:1377` 同为 D-25 | 无改动 |
| 27 | GAP-9 minor | 决策正文内嵌宿主产物示例 | 成立 | ADR `:380` Laravel 路径、`:549` `toArray`+`visibleFields`、`:1039` 硬约束；RFC-0019 `:164-176` 为实现绑定的正确放置 | 无改动 |
| 28 | 正文 场景 B | 「`AuthTrimmed` 记账」在 `:1537-1543` | 部分成立 | `:1537-1543` 只有 A+C 裁决与 `Mask.Default` 表；AuthTrimmed 规则在 `:325-333`（含 2026-10-05 澄清） | 已改行号 |
| 29 | 正文 场景 C | 现产物硬编码 20/100，底座未指向 registry 词条 | 部分成立 | projection/requests.go `:59-65` 已消费 `DefaultPageSize`/`MaxPageSize`（声明优先、缺省 20/100）；search.yaml `:88` 有 `max_page_size`；`:458` 属起草期实测 | 已改论断 |
| 30 | verdict / scores | pass-with-gaps、D4=2 | 成立 | 两处 blocking 均可复现：GAP-1 无表达位、GAP-2 双状态双真值；D4 的 ≥2 真值有 money/catalog/Q5/Q9 四处实证 | 无改动 |

本节小结：成立 20 / 部分成立 10 / 不成立 0；verdict 保持 **pass-with-gaps**，理由：两处 blocking 经双手段复核均未被证伪，GAP-7 的降级不改变 blocking 集，D4=2 仍由四处重复定义支撑。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
