---
audit: rfc-audit-2026-10-18
check: anti-contradiction-final
date: 2026-10-18
scope: 26 份逐件审查 + CONFLICTS-{types,permission,actions}.md + INDEX.md + OWNER-DECISIONS.md
topics_total: 15
consistent: 4
adjudicated: 8
leaked: 3
authority_order: Level Profile → spec/ 正文 → 被 Profile 显式纳入的 accepted RFC（spec/README.md:32-38）
evidence_basis: 每项结论均回 docs/rfcs/、spec/、patterns/registry/、docs/patterns/ 原文复跑行号，未只读报告
---

# 独立反矛盾终检（CONCLUSION-CHECK）

## 1. 口径、三态定义与复算基线

- 口径来源：`BRIEF.md` §2 四条内核（`:24-29`）与 §6 反矛盾条款（`:101-107`）；权威顺序取 `spec/README.md:32-41`（含 `:40-41`「accepted 未被当前 Profile 纳入 ⇒ MUST NOT 据此增加现行符合性要求」）与 `docs/rfcs/README.md:42`（同一条 MUST 最终以 `spec/` 为唯一现行落点）。三态定义（本文件自定、全程一致）：**一致** ＝ 涉及该主题的所有报告结论互不矛盾且与簇账、决策册同向；**不一致但已裁定** ＝ 报告间有判读分叉，但簇账已按权威顺序写明让步方，或缺失已被唯一 D-xx 归口并给出推荐方向（含「明确移交 owner 且给出推荐」）；**漏网** ＝ 文件间给出互斥口径且无采信说明，或簇账中的 needs_owner／verified 条目在合并轮丢失归口（既无 D-xx、也不在 INDEX 主题面）。
- 合并完整性复算（全部通过）：三簇冲突项 112、已核实 89、判不成立 7、needs_owner 41（16/12/13；逐行解析状态列恰得 41 条，与 `INDEX.md:210` 相符）；`OWNER-DECISIONS.md` 引用的 86 个 CONF-ID 全部在簇账中存在，无凭空编号。
- 反向检查（簇账 → 决策册）：41 条 needs_owner 中有 **2 条未被任何 D-xx 引用**（`CONF-P-7`、`CONF-P-13`），另有 1 条 verified 条目未被引用（`CONF-T-12`）⇒ 构成 §3 的三项漏网。

## 2. 主题矩阵与逐项取证

判定速览（理由与行号见下）：

| # | 主题 | 判定 |
|---|---|---|
| 1 | `delete_behavior` 取值空间 | 不一致但已裁定（状态标签分叉待加注） |
| 2 | 数值存储刻度 decimal vs bigint | 不一致但已裁定 |
| 3 | `date`/`datetime` 比较序语义 | 一致 |
| 4 | `via`／ViaChain 词义与登记权 | **漏网** |
| 5 | 权限 deny／例外／收回／到期 | 一致 |
| 6 | 共享 × 组织范围叠加顺序 | 不一致但已裁定 |
| 7 | 生命周期钉子命名与形状 | **漏网** |
| 8 | 端点 `path` 本体 | 不一致但已裁定 |
| 9 | 呈现层载体是否违反 BIR 禁令 | 不一致但已裁定 |
| 10 | `CAP-*`／`ACT-*` 号位 | 不一致但已裁定（一处口径待加注） |
| 11 | 累计效应与账本桶划界 | 不一致但已裁定 |
| 12 | ownership 归属环三份真值 | 不一致但已裁定 |
| 13 | accepted 未吸收是否构成现行法律 | 一致 |
| 14 | Profile 外 RFC 的投产含义 | 一致 |
| 15 | `current_user` 封闭属性集归谁（终检新增） | **漏网** |

**1 — `delete_behavior` 取值空间。**
- 报告：`RFC-0005-review.md:130`（GAP-0005-1 blocking「取值空间四处真值不一致」）、`:135`；`RFC-0010-review.md:113`；`RFC-0013-review.md`（on_delete 归消费边）。
- 原文：`spec/02-kernel.md:176,200,201,300` 定四值含 `reparent` 且码为 `KERN-REL-001`；`RFC-0005:165,188-195,232` 三值；`RFC-0010:118-120` 含 `orphan` 并引未注册的 `KERN-REL-02`（全仓仅 `RFC-0010:119` 一处命中）；`RFC-0013:110,113,209` 同集合异序、`orphan≡set_null`。
- 归口：`CONFLICTS-actions.md:42`（A-7 已裁定）、`CONFLICTS-permission.md:44`（P-14 需 owner）、`:80,:133`（KERN-REL-02 并入收口批）、`OWNER-DECISIONS.md:25-32`（D-01 收 17 份）、`:223`（采信 0005 三值＝滞后面）。
- 判定：**已裁定**（rank 2 四值胜，`orphan`＋`KERN-REL-02` 作废）；同现象在两簇分别标 已裁定／需 owner，须加一行采信说明（见 §5-4）。

**2 — 数值存储刻度。**
- 报告：`RFC-0015-review.md`、`RFC-0017-review.md:110-123`（GAP-0017-1…3）、`RFC-0023-review.md`。
- 原文：`spec/level-2-profile.md:121-131`（L2-FTS-001a：BIR 0.4 起 `bigint`，计最小货币单位或标准刻度）、`:179-182`（物理列由 target 声明）；`spec/02-kernel.md:81-85`（0.3 的 decimal 基座，`money`/`quantity` 行未给列类型）；`RFC-0017:26-28,224-234,396-400`；实现侧 `internal/render/v2/context_fragments.go:208-210` 与 `templates/laravel/overlays/numeric_input.php.jet:12`。
- 归口：`CONFLICTS-types.md:23`（T-2 驳回「三份互斥」定性：四份规范文本同一口径）、`:24-25`（T-3、T-4→D-02）；`OWNER-DECISIONS.md:34-39`（D-02）。
- 判定：**已裁定**——两份 rank 2 文本（Profile 与 02-kernel）互染，权威顺序同层无法定向，已由 D-02 唯一归口并给推荐 A。

**3 — `date`/`datetime` 比较序语义。**
- 报告：`RFC-0023-review.md:51,114,138`；`RFC-0022-review.md`。
- 原文：`RFC-0023:355-376,423-427`（含自相矛盾的 `12.5 cs` 例形）；`spec/level-2-profile.md:165-177` 只裁存储格式闭集与半开区间，未裁 CEL 类型环境；`RFC-0022:315`（owner 2026-10-15 已裁 Q2＝A 仅有序标量）、`:330`（字序方案不采纳）、`:346`。
- 归口：`CONFLICTS-types.md:26`（T-5 escalate）；`OWNER-DECISIONS.md:39-43`（D-03，推荐 B＝把既有裁决落成 CEL 有序标量）。
- 判定：**一致**——两份报告、簇账、决策册同向，且 D-03 未重开 owner 既有裁决，只是执行它。

**4 — `via`／ViaChain 词义。**
- 报告：`RFC-0022-review.md:166`（GAP-0022-3「一词四义」）、`RFC-0021-review.md:30`、`RFC-0006-review.md:58`、`RFC-0013-review.md`。
- 原文：`docs/patterns/org-scope.md:96`（Field name）、`docs/patterns/sharing.md:64`＋`RFC-0009:115`（Entity name）、`patterns/registry/reporting.yaml:214-219`（`via: type: string`）、`RFC-0022:42,64,84,96,193,198`（ViaChain）、**`RFC-0021:96-100,181`（宿主上的 reference 字段＝第五义）**；`spec/00-conventions.md:45-49,51-66`（§3.2 十二核心术语，无 `via`、无同名词条）。
- 归口：`CONFLICTS-types.md:36`（T-15 已登第五义并写明「补进 0022 四义清单」）、`:180`；`CONFLICTS-permission.md:43`（P-13 需 owner）、`:113,:115`（仍写四义）；`INDEX.md:133,:185`（仍写四义）；`OWNER-DECISIONS.md:142-146`（D-19 来源仅 P-21/T-36/T-37，不含 P-13/T-15）。
- 判定：**漏网**（义数口径三处未收敛 + 词表登记权无 D 归口）。

**5 — 权限 deny／例外／收回／到期。**
- 报告：`RFC-0001-review.md`、`RFC-0009-review.md`、`RFC-0012-review.md`、`RFC-0023-review.md`（同族定级）。
- 原文：`spec/level-2-profile.md:15,101`（monotone OR；deny/except/revoke forbidden）；`RFC-0001:134,146,175-177,183,209`（§6.5 整体 Unspecified＋`PAT-PERM-001`）；`patterns/registry/ownership.yaml:76`；`docs/patterns/sharing.md:14`。
- 归口：`CONFLICTS-permission.md:34`（P-4 需 owner，列于 `:149` 的 12 条 needs_owner 枚举）；`OWNER-DECISIONS.md:65-71`（D-07 唯一归口）。
- 判定：**一致**——各报告均判 blocking 且同引 Profile `:101`，上移 owner 的理由一致（是否扩容属排期，非判读分歧）。

**6 — 共享 × 组织范围叠加顺序。**
- 报告：`RFC-0009-review.md:121`（「无冲突，partition 与 sharing 正交（multi-company.md L170）」）↔ `RFC-0006-review.md:32-36,57,99-100,141`；`RFC-0001-review.md:103,116,123`；`RFC-0012-review.md:105,110,118`。
- 原文：`docs/patterns/multi-company.md:84`（无 `∧ allowed`）↔ 同文件 `:165-166`（有 `∧ allowed`）；`RFC-0006:153-159,162-164`（复刻无 `∧` 版）；`docs/patterns/multi-company.md:89,:170`；`spec/level-2-profile.md:93-96,100-101`。
- 归口：`CONFLICTS-permission.md:41`（P-11 已裁定：错侧为无 `∧` 版，公式唯一落点 spec §3.2.1）、`:49`（P-19 已裁定：采 0006）、`:83-84,:98,:125`；`OWNER-DECISIONS.md:58`（D-06 第四合取槽另议）。
- 判定：**已裁定**；同文件两版公式并存、裁决未回写属 INDEX 主题 T7／D-01 范畴，不构成审计互矛盾。

**7 — 生命周期钉子命名与形状。**
- 报告：`RFC-0003-review.md:53`（按 RFC 写，注明「交互，非本 RFC 锁死语法」）、`RFC-0013-review.md:81-88`（`kind: transition` 恒不可解析）、`RFC-0004-review.md`。
- 原文：`RFC-0013:171-176,178-190`（`lifecycle_pin ::= {kind,name,entity?}`；`:185` ledger＝`on_transition`；`:190` 私造语法禁止）；`RFC-0003:152` 写作 lifecycle `on_state`；`docs/patterns/ledger.md:150,164,190`＋`patterns/registry/ledger.yaml:81,130-141,199-201,364`；`patterns/registry/snapshot.yaml:404,412` 与 `docs/patterns/snapshot.md:36,167` 已用 `on_state:{kind: state, name}`；`spec/03-patterns.md` 全文无钉子条款；`patterns/registry/lifecycle.yaml:29-51`（变迁无 `name`）。
- 归口：`CONFLICTS-types.md:33`（T-12，自述「两例本轮各报告均未发现」）、`:168`（应登未登）；`CONFLICTS-permission.md:46`（P-16 载荷）、`CONFLICTS-actions.md`（A-22）；`OWNER-DECISIONS.md:104-108`（D-13 来源＝P-16/T-42/A-22/P-15）。
- 判定：**漏网**——`CONF-T-12` 在 `OWNER-DECISIONS.md`／`INDEX.md`／另两簇全文 0 命中，钉子主题的合并账目缺一份证据。

**8 — 端点 `path` 本体。**
- 报告：`RFC-0016-review.md`、`RFC-0019-review.md`、`RFC-0020-review.md:33-35,149`。
- 原文：`RFC-0016:206-207`（唯一可由调用方观测的物理寻址符）↔ `:532,565`（目标无关的逻辑路径），`:609,617-619`（F2 对 `invoices`／`/invoices` 判反），`:651`（自认需 Kernel 决策），文件头 `:5` `accepted` ↔ `:245,:662` 自称 `draft`；`spec/03-pattern-composition.md:69,78-85,160,309`（身份键已用 `(resource,path)`，但无归一化 MUST）。
- 归口：`CONFLICTS-actions.md:45-47`（A-10 需 owner／A-11 已裁定／A-12）；`OWNER-DECISIONS.md:98-103`（D-12，推荐 A）。
- 判定：**已裁定**（唯一归口）；注意 A-10 自身所引 `:244` 实测为 `:245`（§5-6）。

**9 — 呈现层载体是否违反 BIR 禁令。**
- 报告：`RFC-0010-review.md`、`RFC-0011-review.md`（其 GAP-0011-4 主张「绕开 Expand」）。
- 原文：`spec/03-patterns.md:271,273,275,277`（默认 PS MUST 经 normalized BIR 一致点，不得绕开 Expand 直读 registry；优先级链三级）；`theory/PRESENTATION.md:67-73`（`:69` BIR 行列组合／强调／布局／组件名）；`spec/02-kernel.md:279`（Enrichment 不写入 BIR 源文本）。
- 归口：`CONFLICTS-actions.md:39`（A-4 已裁定：rank 2 正文赢 rank 5，GAP-0011-4 不予采纳）、`:69`（A-34 明确另层，需 owner）、`:138,:164`；`OWNER-DECISIONS.md:161`（D-21）。
- 判定：**已裁定**——簇账公开驳回了某份报告的收敛方向，且给了正文行号与不采纳理由，属正确处置而非互矛盾。

**10 — `CAP-*`／`ACT-*` 号位。**
- 报告：`RFC-0019-review.md:23-25,70,179`、`RFC-0020-review.md:33-35`、`RFC-0004-review.md:44,165`、`RFC-0021-decision-brief-review.md:34`。
- 原文：`spec/05:151-159`（CAP-001/002/KIND-001/003/PROJ-001、ACT-001/002；**CAP-004…006 在 `spec/` 零命中**）、`:138`、`:3`（Future Level 3）、`:230`（降级诊断条件级 MUST）；`spec/06:94-102`（`:101` 指定 05 为唯一登记点）；`internal/diagnostic/codes.go:443-444,448,483-488`；`internal/pass/contract.go:210-212`。
- 归口：`CONFLICTS-actions.md:48-49`（A-13 需 owner／A-14 已裁定：分配权移交 owner＋`code-mapping.md`）、`:181`（A-40 已裁定：CAP-006 以 §14 为准）、`:135,:151`；`OWNER-DECISIONS.md:72-78`（D-08）。
- 判定：**已裁定**；`RFC-0004-review.md:44,165` 把 accepted RFC-0020 的重定义读作现行，与 A-13「号位语义以 spec/05 为准」不同侧，需加注（§5-5）。

**11 — 累计效应与账本桶划界。**
- 报告：`RFC-0003-review.md:25`（仅列 §5 关系项，未进 blocking）↔ `RFC-0021-review.md:14`（blocking）；`RFC-0021-decision-brief-review.md:77`。
- 原文：`RFC-0021:161-164`（lowering MUST 原子增量、不可重放）、`:180-186`、`:240`（§9 方案 E 否决 ledger 承载）；`RFC-0003:133`（I1 恒等式）、`:143-147`（序进 Pattern、算法进 Target）、`:161`（`PAT-CONFLICT-001` 预留）；`docs/patterns/ledger.md:191`（「部分派生量跟踪归本 Pattern 数量账」）；`docs/patterns/document-flow.md:27,210`。
- 归口：`CONFLICTS-types.md:35`（T-14 verified，依 BRIEF §6 采 0021 的 blocking 定级）、`:62`（T-41 escalate）、`:127,:149-150,:157`；`CONFLICTS-actions.md:180,:195`（A-39/A-40）；`OWNER-DECISIONS.md:123-131`（D-16，推荐 A）。
- 判定：**已裁定**——定级分叉已被显式采信说明收口，两份 draft 的真相源之问唯一归口 D-16。

**12 — ownership 归属环三份真值。**
- 报告：`RFC-0020-review.md:12`（未裁、A/B 二选一、RB-02 实测 422）↔ `RFC-0020-revision-ownership-ring-review.md:63,109,133,144,149`（已裁 A、`b18c741` 落地 403、本体零回写）。
- 原文：`RFC-0020:477`（ring 1 合取含 ownership，403）↔ `:481`（ring 5 结构化守卫含 terminal/ownership，422）、`:104`、F2:39；`RFC-0020-revision-ownership-ring.md:3,7-8,51-58`；`patterns/registry/ownership.yaml:36-44`（允许 `target: Group`）↔ `:78-79`（`excluded: group_or_queue_owner`）；`git show b18c741 --stat` 实测只改模板／`internal/render/v2/actiongate.go`／conformance 场景（`500_ring5`→`500_ring1`）＋新增报告，**未含任一 `docs/rfcs/` 或 `spec/` 文件**；`templates/laravel.v2/**` 已由 `37c2d2b` 更名。
- 归口：`CONFLICTS-actions.md:60`（A-25）、`:178`（A-37 已裁定）、`:127`（A-38 组属主需 owner）、`:148,:160`（状态漂移的显式处置）；`OWNER-DECISIONS.md:197-203`（D-28 R2）＋`:51-62`（残项转 D-01／D-05）。
- 判定：**已裁定**——本批处理「同一现象两份读法」的示范：另立编号承接、不改写他人报告与 §1 原文，并把过期路径与残落点分别登记。

**13 — accepted 未吸收是否构成现行法律。**
- 报告：`RFC-0022-review.md:84,154-157`（GAP-0022-1 blocking）；`RFC-0019-review.md:5,48`；`RFC-0020-review.md:149`（GAP-0020-6 minor）；`ADR-0001-review.md`。
- 原文：`spec/README.md:34-41`；`docs/rfcs/README.md:42,44-49`（「双源，待收口／accepted 未吸收／Profile 外」三档）、`:60-73` 台账、`:86-96` 伴随文档须勘误回正文；`spec/07-conformance.md:41,49-50`。
- 归口：`CONFLICTS-permission.md:33`（P-3 已裁定）、`CONFLICTS-types.md:52`（T-31）；`OWNER-DECISIONS.md:51-62`（D-05，含第四档「伴随文档无状态」，影响 11 份）。
- 判定：**一致**——blocking 与 minor 分属两个侧面（0022＝能力在正文无落点因而写不出来；0020＝纯文档口径过期），不构成同现象双定级。

**14 — Profile 外 RFC 的投产含义。**
- 报告：`RFC-0019-review.md:48`、`RFC-0022-review.md:84`、`RFC-0009-review.md`、`RFC-0017-review.md`。
- 原文：`spec/level-2-profile.md:15,18-21`；`spec/README.md:40-41`；`docs/rfcs/README.md:48`；`spec/05:3`；`spec/07-conformance.md:41`。
- 归口：`CONFLICTS-permission.md:33`（P-3 已裁定：Profile 外自称 Level 2 不成立）；`OWNER-DECISIONS.md:51-62`（D-05 方案 A/B 的对外口径三句）。
- 判定：**一致**——所有报告同引 `spec/README.md:40-41`，无人把 Profile 外 RFC 读作现行法律。

**15 — `current_user` 封闭属性集归谁（终检新增主题）。**
- 报告：`RFC-0001-review.md`、`RFC-0009-review.md`、`RFC-0012-review.md`（P-7 影响面恰为这三份）。
- 原文：`spec/level-2-profile.md:103`（生成的 Target 经 `CurrentSubject` adapter 只取 `{id, roles}`，rank 1）；`RFC-0012:148-158`（初始五属性 `id/org/orgs/managed_orgs/roles`，`:158` 扩展 MUST 经版本演进）、`:243`（完整清单让渡给 Expression／时态 RFC）；`docs/patterns/org-scope.md:101`（`managed_orgs_attr` 默认 `current_user.managed_orgs`，Target MUST 声明）；`spec/04-expressions.md:132,183-191`（后者为 Example（Informative）且自标「Unspecified：具体语法待 Level 2 RFC」）。
- 归口：`CONFLICTS-permission.md:37`（P-7 需 owner）；`OWNER-DECISIONS.md` 全文 `CONF-P-7` 与 `current_user` 均 0 命中；`INDEX.md` 主题面与 Top-16 无此项。
- 判定：**漏网**（needs_owner 条目在合并轮丢失，且其归口对象 D-07 的来源列只收了同簇 P-4/P-9/P-10/P-23）。

## 3. 漏网三项：应归入的 CONFLICTS 文件与编号区间、权威顺序结论

- **#4 `via`／ViaChain**
  - 归口建议：新行落 `CONFLICTS-permission.md`（词表登记权族现有 `CONF-P-1…P-25`，新号自 **`CONF-P-26`** 起），把 `:43`（P-13 落点三选）与 `:113`、`:115` 两处「四义」并案；本文件不改动那份文件。
  - 连带勘误：`INDEX.md:133`、`INDEX.md:185`、`RFC-0022-review.md:166` 应按 `CONFLICTS-types.md:36` 改为五义，并补 `RFC-0021:96-100,181` 行号。
  - 谁赢：rank 1 无（Profile 不含 `via`）；rank 2 的 `spec/00-conventions.md:51-66` §3.2 是术语表唯一登记点且现无 `via` 词条 ⇒ **登记权归 `spec/00-conventions.md` §3.2**，`RFC-0013`（draft）与 `RFC-0022`（accepted 未被 Profile 纳入）只能引用、不得自立；P-13 标 需 owner 属过度上移，owner 只需定批次。
- **#7 生命周期钉子命名**
  - 归口建议：`CONFLICTS-actions.md`（钉子／动作侧现有 `CONF-A-1…A-40`，新号 **`CONF-A-41`**），并在 `OWNER-DECISIONS.md:113`（D-13 来源行）补引；T-12 的账本桶字段半边另补进 `OWNER-DECISIONS.md:37`（D-02 来源行）。
  - 谁赢：名称之问现行链无法律——`RFC-0013` 为 draft、`spec/` 正文无钉子词汇、`patterns/registry/*` 与 `docs/patterns/*` 属 rank 4/5 ⇒ 随 D-13 一并交 owner（补归口，不新增裁定）。桶字段类型之问可判：`spec/level-2-profile.md:126-131` 与 `spec/02-kernel.md:83` 均要求量字段与 `units` 表挂钩 ⇒ `docs/patterns/ledger.md:87-90` 的 `type: decimal` 为错侧，改数据／加注级，不需 owner。
- **#15 `current_user` 封闭属性集**
  - 归口建议：并入 `OWNER-DECISIONS.md:65`（D-07，与 P-7 报告集完全相同）或新开 **D-30**；`CONFLICTS-permission.md:37` 的状态列改写为「已裁定（方向）＋需 owner（批次）」两段式，与 `CONFLICTS-actions.md:48` 的写法对齐；`INDEX.md` 主题面补一行。
  - 谁赢：**rank 1 `spec/level-2-profile.md:103` 的 `{id, roles}` 胜** ⇒ `RFC-0012:148-158` 五属性非现行法律（draft，且 `spec/README.md:40-41` 禁止扩展现行义务）；`docs/patterns/org-scope.md:101` 属伴随文档，须按 `docs/rfcs/README.md:86-96` 勘误回正文；只有「扩展属性写进 `spec/04-expressions.md` 还是 Profile」留给 owner。
  - 账目影响：`OWNER-DECISIONS.md:224` 已明确「以权限簇 §1 状态列为准（12 条）」，该 12 条含 P-7；而 `CONFLICTS-permission.md:149` 的 §4 文字枚举本就漏 P-7、改含 P-15，合并轮又照 §4 漏收 ⇒ `OWNER-DECISIONS.md:21` 的「41 条 needs_owner → 29 条决策项」实际只覆盖 39 条，须补注一句，否则第三方按 41 逐条核对必然对不上。

## 4. 六份报告 front matter 与正文自洽抽验（含全批复算）

抽样 `RFC-0003 / 0013 / 0016 / 0017 / 0021 / 0023`（覆盖三簇与四种 verdict），并把同一检查扩到 26 份：

- `blocking_gaps` 与正文缺口清单逐条对应：0003＝2/2（`:99-100`）、0013＝2/2、0016＝3/3、0017＝3/3（`:109-123`）、0021＝2/2、0023＝2/2（`:112-114`）；扩到 26 份后无一份虚报或漏报（形似不符的 `RFC-0005:46`、`RFC-0009:103`、`RFC-0021DB:77` 等经复核均为正文引用他档 GAP-ID，不构成漂移）。
- verdict 与 blocking 数无冲突：`pass` 零份，凡有 blocking 者落在 `pass-with-gaps`／`not-expressive`／`conflicts` 三档，无「无 blocking 却判 conflicts」。
- 汇总面完全可复算：26 份、verdict `0/15/7/4`、blocking 合计 67、六维和 68/86/65/46/89/73＝427、均分 2.62/3.31/2.50/1.77/3.42/2.81 ⇒ 与 `INDEX.md` 概览表逐位相同；26 份均含 `BRIEF.md:107` 要求的结尾 reviewer-isolated 注记。
- 抽验出的不自洽（口径级，非结论翻转）：
  1. **verdict 边界无判据**：`RFC-0013`（2 条 blocking）判 `conflicts`，`RFC-0016`（3 条 blocking，且 `CONF-A-10` 证实冲突就在同一 accepted 件内部）判 `pass-with-gaps`；`BRIEF.md:72` 只列四个取值不给分界 ⇒ 第三方无法判断这是口径差还是结论差。
  2. **D4 与缺口清单的张力**：`RFC-0014` 的 blocking 是「会签写不出来」（主维度 D1，符合 `BRIEF.md:105` 一现象一主维度），但其第 4 条 claim 为 `duplicate-definition`（notification 封闭收件人集 vs 开放 finder 词表），D4 仍记 3 分；依 `BRIEF.md:55`「分数是定位工具，不是结论」降为提示项。
  3. **GAP-ID 命名不统一**：`GAP-RFC-0013-N` 违 `BRIEF.md:94` 的 `GAP-<RFC编号>-<序号>` 约定，`INDEX.md:76` 已自认，程序化汇总需先归一。
  4. **长度下限未达**：`RFC-0002-review.md` 113 行、`RFC-0016-review.md` 112 行 < `BRIEF.md:89` 的 120 行（`INDEX.md:239` 已自认）。
  5. **`evidence_confidence` 全为 high**（`INDEX.md:241`）⇒ 该列零区分度，第三方无法据以排复核优先级。

## 5. 结论与须先行修正的行级项

**总判定：这批审计可以交给第三方逐份确认（结论层无互相推翻、行号可复跑、汇总数可复算），但不能直接据以做投产放行——须先补一轮「归口补登＋口径加注」。**
15 项主题中：一致 4（#3、#5、#13、#14）、已按权威顺序裁定或唯一归口 8（#1、#2、#6、#8、#9、#10、#11、#12）、漏网 3（#4、#7、#15）。四处「驳回他人定性」（`CONF-T-2`、`CONF-A-5`、`CONF-P-24`、`CONF-P-25`）都给了原文行号与不采纳理由；`CONF-A-37`／`D-28` 对状态漂移的处置是全批范式。真正的风险集中在合并轮的分流：41 条 needs_owner 漏收 2 条、1 条 verified 证据未入钉子决策项。

第三方入场前必须改的坐标（本文件只列位置，不动那些文件）：

1. `INDEX.md:133`、`INDEX.md:185`：`via` 四义 → 五义，补 `docs/rfcs/RFC-0021-accumulating-effect.md:96-100,181`。
2. `CONFLICTS-permission.md:113`、`:115`：同上，并与 `CONFLICTS-types.md:36`（T-15）交叉引用；`INDEX.md:137` 的 P-13 证据行同步。
3. `OWNER-DECISIONS.md:21`：合并账目补注「41 条中 `CONF-P-7`、`CONF-P-13` 未落任何 D-xx」；`CONF-P-13` 的落点问题按 `spec/00-conventions.md:51-66` 可在文档层先行裁定。
4. `CONFLICTS-permission.md:44`（P-14 需 owner）↔ `CONFLICTS-actions.md:42`（A-7 已裁定）：在 `OWNER-DECISIONS.md:223-225` 采信表加一行，写明「取值之问已裁（spec 四值），收口节奏之问归 D-01」。
5. `CONFLICTS-actions.md:48`（A-13）与 `RFC-0004-review.md:44,165`：加注「号位语义以 `spec/05:151-159` 为准，accepted 但未被 Profile 纳入的 RFC-0020 §10 不构成现行法律（`spec/README.md:40-41`、`spec/05:3`）」。
6. 行号勘误补两条：`CONFLICTS-actions.md:45`（A-10）所引 `RFC-0016:244` 实测为 `:245`；`RFC-0023-review.md:138` 的第二处引证 `level-2-profile.md:166-179` 未随 `CONFLICTS-types.md:122`／`:167` 的勘误同步（两条约束实占 `:165-177`）。
7. `BRIEF.md:72`：为四个 verdict 补分界判据（尤其「有 blocking」时 `conflicts` 与 `pass-with-gaps` 之别），否则 §4-1 的张力在下一批复现。
8. `INDEX.md:205-212`（待第三方确认清单）：把 §3 三项漏网与本节第 4、5 条加注列为入场前置条件。

## 6. 复核轮校准（2026-10-18 第三方核实，使本文 §4 的复算基线失效）

26 份报告逐份经第三方回查源文件后，`blocking_gaps` 有三处变化，故本文 §4 的两条复算断言**不再代表现行状态**（保留原文以存证，不回改）：

| 项 | §4 原记 | 复核后 | 依据 |
|---|---|---|---|
| blocking 合计 | 67 | **63** | 0013 −1、0015 −2、0016 −1 |
| RFC-0013 blocking | 2（`:152` 记 2/2） | **1** | `GAP-RFC-0013-1` blocking→minor：`kind:transition` 可解析（`internal/pattern/ledger.go:117-121`、`lifecycle.yaml:41`） |
| RFC-0015 blocking | 2（`:152` 未列） | **0** | `GAP-0015-1/-2` →major/minor：版本门已在 `spec/level-2-profile.md:122-131` 按 0.3 decimal / 0.4 bigint 定死 |
| RFC-0016 blocking | 3（`:152` 记 3/3） | **2** | `GAP-0016-2` →major：`internal/pattern/attachment.go:89-118` 已改宿主 Entity＋子路径，`PAT-INV-001` 不再复现 |
| 六维和 / D1 均分 | 427 / 2.62 | **428 / 2.65** | 0013 的 D1 由 3 改 4（同上依据） |

连带失效的两条结论：
- §4 的「`blocking_gaps` 与正文缺口清单逐条对应…无一份虚报或漏报」仍成立（每份内部仍自洽），但其中 0013=2/2、0016=3/3 的**数值**已变，需按上表读。
- §4 的「verdict 与 blocking 数无冲突」仍成立；但 `INDEX.md §2 ①`「每份至少 1 条 blocking」这一**档位判据已被 RFC-0015 打破**（blocking 清空而 verdict 仍 `pass-with-gaps`），该处已改写为「每份都仍有未收口的 blocking 或 major 缺口」。

复核轮新增的缺陷类型（本批审计自身的局限，供下一批沿用）：
1. **现行实现状态取样滞后**：至少 5 份把起草期实测写成现行事实（attachment 伪资源名、`/api/` 前缀、`/invoices/:id/edit` 分格、v1 旧 golden 的 `to_base`、95 项基线 422→403、transition 不执行 effects）。判据：凡"实测/当前/已落地"必须给出 HEAD 的 file:line 与命令。
2. **前提整体虚构**：引用对方**明确拒绝**的字段形状立论（RFC-0008 报告引 RFC-0019 的 `entity`），整条缺口作废。
3. **虚构节号**：`§2.7`、`BRIEF §3.3` 均不存在，且与"N 义/N 处"枚举错误同源（计数来自不完整枚举）。
4. **裸行号归属**：`<文件名> 的 :NNN` 一类写法会让行号被误读为被审文件的行号（实测 195 处中仅 42% 真属修订件自身），应统一写「文件名:行号」。

**§5 旧坐标的读法**：§5-1／§5-2 里要求改的 `INDEX.md:133`、`INDEX.md:185` 是**旧 207 行版坐标**（那两处已按五义改毕），现行位置是 `:136`（T4 证据 1）与 `:190`（Top 16 榜第 3 行）；`INDEX.md:143` 已就此加注。本文 §5 原文按存证原则不改写。本轮同时把本文内 4 处指向空行/错条目的坐标重锚（`:53` → `OWNER-DECISIONS.md:34-39`、`:95` → `:161`〔D-21，原 `:154` 已落到 D-20 上方空行〕、`:141` → `:113`、`:172` → `:223-225`）。

<!-- 本文件为跨份终检产出：只陈述行号与口径差，不代裁、不改写他人报告；对已裁事项一律标注出处而不重开。 -->
