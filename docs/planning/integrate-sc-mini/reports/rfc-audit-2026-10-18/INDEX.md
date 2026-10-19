# rfc-audit-2026-10-18 · 总索引（INDEX）

> 汇总轮，只读：本文件只做定位、计数与主题归纳，**未修改**任何 RFC、spec、registry、pattern、corpus 或他人报告。
> 覆盖 **26 份**产出（`RFC-0001…0023`、`ADR-0001` 共 24 份本体报告 + 两份伴随文档报告 `RFC-0020-revision-ownership-ring-review.md`、`RFC-0021-decision-brief-review.md`）+ 3 份簇内冲突核实报告；全部数字**逐份实际读取** front matter（`verdict / scores / blocking_gaps / status_in_index / evidence_confidence`）与 §4 缺口清单原文，未采信任何转述。两份伴随文档对应 `docs/rfcs/` 下 `RFC-0020-revision-ownership-ring.md`、`RFC-0021-decision-brief.md`（`docs/rfcs/README.md:88` 定为「伴随文档」，Index 本体不单列），至此审计覆盖 `docs/rfcs/` 全部 26 份 RFC 文件（含 ADR-0001）。
> 状态列速记：`双源`=「双源，待收口」、`未吸收`=「accepted 未吸收」、`Profile外`=「accepted 但当前 Level Profile 未纳入」，定义见 `docs/rfcs/README.md:46-49`，逐 RFC 落点见同文件 `:54-73`。

## 0. 怎么读这批审计

**口径一句话**：每份报告只回答一个问题——该 RFC 定义的表达能力能否**灵活且完整**地描述现实企业需求（常用需求写得快、个性化需求扩得开）；核心产物是表达力缺口清单，不是代码评审、不是实现进度、不是排版校对（`BRIEF.md:9-18`）。

**六维定义一句话**（`BRIEF.md:44-53`，各 1–5 分且必须给证据行号；分数只是定位工具，结论以各报告 §4 缺口清单为准，`BRIEF.md:55`）：

| 维度 | 一句话含义 | 本批 26 份平均分 |
|---|---|---|
| D1 常用需求覆盖 | 语料该域高频需求是否都有默认路径、默认参数即可用 | 2.65 |
| D2 表达简洁度 | 典型场景是否 ≤5 行声明、无重复样板 | 3.31 |
| D3 个性化扩展力 | 是否存在受控扩展点且有唯一落点 | 2.50 |
| D4 一份定义 | 同一语义是否出现第二份真值（RFC/spec/registry/相邻 RFC） | **1.77（最低）** |
| D5 双 IR 纯净 / 技术泄漏 | 上游模型是否零框架词法、零存储/路由细节 | 3.42（最高） |
| D6 失败可见性 | 无法表达/冲突/降级是否有确定诊断，还是「实现自己决定」 | 2.81 |

**verdict 四档含义**（名称取自 `BRIEF.md:72`，档位语义按本批实际用法固化）：
- `pass`：六维无明显缺口，可直接作投产依据——**本批 0 份**。
- `pass-with-gaps`：默认路径可写、产物可跑，但存在须先收口的 blocking／major 缺口——**15 份**。
- `not-expressive`：该域高频需求在**声明层写不出来**或没有唯一落点，退路只剩手写或编译逻辑特例——**7 份**。
- `conflicts`：与更高权威（Level Profile／`spec/` 正文）或相邻 RFC 存在**同一条 MUST 的两份真值**，读哪份得到不同结论——**4 份**。

严重度定义：blocking＝无法表达或语义二义真值；major＝能表达但样板／泄漏明显；minor＝打磨项（`BRIEF.md:106`）。

**权威顺序**（`spec/README.md:32-36` 与 `docs/rfcs/README.md:42`）：**Level Profile → `spec/` 正文 → 被 Profile 显式纳入的 accepted RFC** → schema／conformance 伴随物 → theory／appendix／corpus 等 Informative。

- 推论一：`accepted` 仅表示设计决策被接受，**未被当前 Profile 纳入时 MUST NOT 据此增加现行符合性要求**（`spec/README.md:40-41`）。
- 推论二：同一条 MUST 最终以 `spec/` 为唯一现行法律（`docs/rfcs/README.md:42`），故「双源」「未吸收」都是可判定的状态而非观点。
- 因此本批大量「RFC 已写、spec 无法律」的结论**不是审查者偏好，而是这条顺序的直接后果**；三份簇台账的唯一裁具也是它（`CONFLICTS-actions.md:22`、`CONFLICTS-permission.md:18`、`CONFLICTS-types.md:9`）。

> **行号校准注（补记 2026-10-18 第二轮）**：`CONFLICTS-actions.md` 因 front matter 加 `round2_reports_added` 与 §5／§6／§8 补记，正文行号整体后移（§1–§4 段 +5、§7 段 +15）。本索引内所有对 `CONFLICTS-actions.md` 的行号引用**已按补记后 207 行版本重标**；§1 冲突表 `:34-71`、CONF-A-1 `:36`、CONF-A-10 `:45`、CONF-A-13 `:48`、CONF-A-16 `:51`、CONF-A-31 `:66`、CONF-A-32 `:67`、§6 漂移段 `:129-152`、§7 判定 `:154-168`、§8 补记 `:170-207`（CONF-A-37 `:178`）。
>
> **行号校准注（终检归口 2026-10-18 第三轮，实测勘误）**：上注整体**偏小 1 行**（第二轮重标时把 front matter 的 `revised:` 一行漏计）。本轮逐行实测后的正确坐标为：§1 冲突表 `:37-72`、CONF-A-1 `:37`、CONF-A-10 `:46`、CONF-A-13 `:49`、CONF-A-16 `:52`、CONF-A-31 `:67`、CONF-A-32 `:68`、§5 owner 清单 `:111-128`、§6 漂移段 `:130-153`、§7 判定 `:155-169`、§8 补记 `:171-206`（CONF-A-37 `:179`…CONF-A-40 `:182`）、§9 终检归口 `:208-242`（CONF-A-41 `:218`）。文件现 **242 行**。本索引 §5 与本轮补记涉及的 T4／T7 引用已按此版本重标；本文件其它小节（§4 榜、§5 前置条件里的历史坐标）沿用第二轮的偏小编号，读者按**＋1 行**换算即可，不再逐处改写（改写会与他簇报告对同一行的转引产生两套坐标）。`CONFLICTS-permission.md` **现 225 行**（§5 终检归口整节 `:154-224`；**归口第二轮在该节内追加 §5.6 `:199-222` 与本簇第 27 行 CONF-P-27 `:214`**，本注原记「193 行／§5 `:154-193`」作废——该轮补记在本索引前一次读取之后落盘，§5 与 §3 T4、§4 榜第 3 行已同步为新坐标）、`CONFLICTS-types.md` 现 217 行（§6 终检归口 `:189-217`，该簇本轮零新增编号 ⇒ 坐标仍有效）；`CONFLICTS-actions.md` 242 行未变；三文件的 §1–§4 段行号未因这两轮补记而移动。

**四条内核**（`BRIEF.md:22-29`，只在僵持时作判据）：业务优先于技术；一份定义（出现第二份真值默认判错）；双 IR 互不污染；代码是产物不是设计核心。落到建议上即：**改数据／模板／词汇表／registry 优先，新增编译逻辑最后**；凡建议「在编译器加 if」必须论证为何无法用声明层表达（`BRIEF.md:29`）。

## 1. 总览表

| RFC | 标题（简） | 索引状态 | verdict | D1–D6 | blocking | 产出文件 | 证据置信 |
|---|---|---|---|---|---|---|---|
| RFC-0001 | Permission Composition Algebra | accepted·双源（README:54） | conflicts | 2·3·2·1·4·2 | 3 | `RFC-0001-review.md` | high |
| RFC-0002 | Propagation / Controlled-by-Parent / WSB | accepted·双源（README:55，落点 Profile 外） | pass-with-gaps | 3·3·3·2·4·3 | 1 | `RFC-0002-review.md` | high |
| RFC-0003 | Ledger 多桶余额 | draft | pass-with-gaps | 3·3·3·2·4·3 | 2 | `RFC-0003-review.md` | high |
| RFC-0004 | Workflow–BIR Boundary | draft | conflicts | 2·3·2·1·4·1 | 3 | `RFC-0004-review.md` | high |
| RFC-0005 | Relation Ownership Strength | accepted·双源（README:19,58） | pass-with-gaps | 4·4·3·2·4·4 | 1 | `RFC-0005-review.md` | high |
| RFC-0006 | Multi-Company / Multi-Tenant | draft | not-expressive | 2·3·2·1·4·2 | 6 | `RFC-0006-review.md` | high |
| RFC-0007 | i18n / L10n 拆分落点 | accepted·双源（D-35，§11 裁定，阶段 B 未派） | pass-with-gaps | 3·3·3·2·4·3 | 1 | `RFC-0007-review.md` | high |
| RFC-0008 | Entity Inheritance（Kernel `extends`） | draft | not-expressive | 2·3·2·2·2·2 | 4 | `RFC-0008-review.md` | high |
| RFC-0009 | Instance-Level Sharing | accepted·Profile外（README:62） | not-expressive | 2·3·3·2·3·2 | 3 | `RFC-0009-review.md` | high |
| RFC-0010 | Lookup Expansion（X5）/ PS Wiring（X6） | draft（X5）·scope-bounded（X6）（README:24） | pass-with-gaps | 3·4·3·2·3·3 | 2 | `RFC-0010-review.md` | high |
| RFC-0011 | Pattern-Level Presentation Defaults | draft（proposal-grade，README:25） | not-expressive | 2·3·3·2·2·2 | 4 | `RFC-0011-review.md` | high |
| RFC-0012 | Permission Predicate Subset | draft | not-expressive | 2·4·2·2·4·3 | 2 | `RFC-0012-review.md` | high |
| RFC-0013 | Unified Cross-Pattern Vocabulary | draft | conflicts | 4·2·2·1·4·3 | 1 | `RFC-0013-review.md` | high |
| RFC-0014 | UserFinder Registry | draft | pass-with-gaps | 3·4·4·3·4·3 | 1 | `RFC-0014-review.md` | high |
| RFC-0015 | Field Type System | accepted·双源（README:65，quantity 由 0017 修订） | pass-with-gaps | 3·3·2·2·2·3 | 0 | `RFC-0015-review.md` | high |
| RFC-0016 | Endpoint Identity Key | accepted·双源（README:66） | pass-with-gaps | 3·3·2·2·2·3 | 2 | `RFC-0016-review.md` | high |
| RFC-0017 | Unit Table & Numeric Rounding | accepted·双源（README:67） | not-expressive | 2·2·2·1·3·3 | 3 | `RFC-0017-review.md` | high |
| RFC-0018 | Reporting Pattern（Metrics/Ranges/Dims/Breakdowns） | accepted（落点 registry+实现，README:68） | pass-with-gaps | 2·3·2·2·4·4 | 4 | `RFC-0018-review.md` | high |
| RFC-0019 | Declared Service & export | accepted·未吸收（README:69） | not-expressive | 3·4·2·1·5·2 | 4 | `RFC-0019-review.md` | high |
| RFC-0020 | Canonical Action Contract | accepted·未吸收（README:70） | pass-with-gaps | 4·3·4·2·4·4 | 2 | `RFC-0020-review.md` | high |
| RFC-0020R | 修订提案：ownership 的环归属（**伴随文档**） | 未单列·伴随文档（README:88,93）；本体 0020=accepted·未吸收 | conflicts | 2·4·2·1·3·3 | 2 | `RFC-0020-revision-ownership-ring-review.md` | high |
| RFC-0021 | Accumulating Effect | draft（README:35） | pass-with-gaps | 2·4·2·2·4·3 | 2 | `RFC-0021-review.md` | high |
| RFC-0021DB | 决策材料：8 个开放问题的选项与影响（**伴随文档**） | 无生命周期状态·伴随文档（README:88-92）；对象 0021=draft | pass-with-gaps | 2·4·2·2·3·2 | 2 | `RFC-0021-decision-brief-review.md` | high |
| RFC-0022 | Remaining BIR Concepts（Scopes/ViaChain/序关系） | accepted·未吸收（README:72） | pass-with-gaps | 3·4·2·2·4·3 | 4 | `RFC-0022-review.md` | high |
| RFC-0023 | BIR Temporal Types（date/datetime） | accepted·双源（README:73） | pass-with-gaps | 3·4·2·2·2·3 | 2 | `RFC-0023-review.md` | high |
| ADR-0001 | sc-mini → software-compiler 整合底座决策 | accepted | pass-with-gaps | 3·3·4·2·3·4 | 2 | `ADR-0001-review.md` | high |

**汇总（逐项复核 front matter 后相加；补记 2026-10-18 第二轮）**

- verdict 计数：`pass` **0** ｜ `pass-with-gaps` **15** ｜ `not-expressive` **7** ｜ `conflicts` **4** ＝ 26 份。
- 六维平均分（26 份，总合 428）：D1 2.65 ／ D2 3.31 ／ D3 2.50 ／ **D4 1.77** ／ D5 3.42 ／ D6 2.81。
- **blocking 缺口总数 63**（第一轮 59 ＋ 两份伴随文档各 2；分布：0001:3、0002:1、0003:2、0004:3、0005:1、0006:6、0007:1、0008:4、0009:3、0010:2、0011:4、0012:2、0013:1、0014:1、0015:0、0016:2、0017:3、0018:4、0019:4、0020:2、0020R:2、0021:2、0021DB:2、0022:4、0023:2、ADR-0001:2）。
  > **复核轮重算（2026-10-18 第三方核实）**：原记 67 条；三份报告的 blocking 经回查被证伪或降级 ⇒ 0013 `GAP-RFC-0013-1` blocking→minor（`kind:transition` 可解析）、0015 `GAP-0015-1/-2` →major/minor（版本门已在 level-2-profile:122-131 定死）、0016 `GAP-0016-2` →major（attachment 伪资源名已移除）。D1 均分随之 2.62→2.65（0013 3→4）。verdict 分布 0/15/7/4 未变。
- GAP-ID 命名在本批内**不统一**（`GAP-00NN-K`／`GAP-00NN-KK`／`GAP-RFC-00NN-K`／`GAP-ADR0001-K`，补记两份再增 `GAP-00NNR-K`／`GAP-00NNDB-KK` 两种），跨份引用时以「报告文件名 + GAP-ID」二元组为键。

## 2. 投产判定

**① 现在就可用于生产：0 份**
- 判据：verdict=`pass` 且 blocking=0。
- 实测：复核轮后 **25 份至少 1 条 blocking**（最少的 0002／0005／0007／0014 各 1 条）；唯一例外是 **RFC-0015**（blocking 清空：两条原 blocking 经复核降为 major／minor），但它仍留有多条 major 缺口、verdict 仍为 `pass-with-gaps` ⇒ 该档依旧为空，判据相应改写为「每份都仍有未收口的 blocking 或 major 缺口」，而不是原先的「每份都有 blocking」。这不是苛刻，是 63 条 blocking 的分布事实（补记两份伴随文档各 2 条 blocking）。
- 若把准入放宽为「blocking 仅为改文本／改指针级、不动语义」，最接近该档的是三份：RFC-0005（`RFC-0005-review.md:130`）、RFC-0007（`RFC-0007-review.md:104`）、ADR-0001（`ADR-0001-review.md:140`，纯文档收口）。

**② 带缺口可用：15 份**——0002·0003·0005·0007·0010·0014·0015·0016·0018·0020·0021·0021DB·0022·0023·ADR-0001
- 判据：该域默认路径（语料高频场景的最短声明）可写、已交付产物可跑，但存在「二义真值」或「扩面无落点」缺口，投产前须按 §4 榜收口。
- 附条件：其中 draft 身份的 0003／0010（X5）／0014／0021 **不能作符合性声称依据**（`spec/README.md:40-41`）；本档的 0020／0022 与 ③ 档的 0019 虽为 accepted，但状态是「未吸收」（`docs/rfcs/README.md:69,70,72`），同样不得用于声称。**伴随文档 0021DB（RFC-0021 决策材料）无自身生命周期状态**（README:88-92），其结论只作 owner 裁决输入、不产符合性声称；其 verdict=pass-with-gaps 系对**材料本身**的评价（材料工程裁决可用、表达力裁决有 blocking 缺维），不代表其对象 RFC-0021 已达该档。

**③ 无法表达该域需求：7 份**——0006·0008·0009·0011·0012·0017·0019
- 判据：语料点名的该域高频机制在声明层**零落点**，退路只剩手写或落到编译逻辑特例。
- 代表条目：多公司最终可见公式漏 `∧ allowed`（`RFC-0006-review.md:96`）、PatternOverride 无语法（`RFC-0008-review.md:109`）、按组共享（`RFC-0009-review.md:92`）、多 Pattern 横向合并无冲突规则（`RFC-0011-review.md:98`）、field×字面量谓词整类写不出（`RFC-0012-review.md:109`）、物料级换算因子（`RFC-0017-review.md:110`）、服务契约字段集与实现绑定（`RFC-0019-review.md:161-162`）。

**④ 与他人真值冲突：4 份**——0001·0004·0013·0020R
- 判据：同一条 MUST 在 Level Profile／`spec/` 正文／相邻 RFC 至少两处并存且口径不同，按权威顺序读会得到不同结论。
- 四例：默认基线（`RFC-0001-review.md:114` vs `spec/level-2-profile.md:99-101`；CONF-P-1 见 `CONFLICTS-permission.md:31`）、会签四套口径（`RFC-0004-review.md:139`；CONF-A-1 见 `CONFLICTS-actions.md:36`）、`kind:transition` 钉子解析目标不存在（`RFC-0013-review.md:103`）、**ownership 环归属三份互斥真值（补记：本体 §11:477/481 vs 修订件 :51-58 vs 已落地实现/conformance `b18c741`；`RFC-0020-revision-ownership-ring-review.md`，CONF-A-37 见 `CONFLICTS-actions.md:178`）**。

**卡住的三条主线**（投产判定的真实瓶颈，每条都有簇台账的裁定支持）：

1. **权限合成与默认真值**：`CONFLICTS-permission.md:136-153` 判「权限体系当前不可投产」——Profile 内只有 `ownership`+`rbac` 一条窄路径（`spec/level-2-profile.md:15`），而它自带默认基线双真值；后果是**同一份 BIR 交给两个实现会出现不同可见集**（`CONFLICTS-permission.md:141`）。
2. **数值／类型的唯一刻度与「三律有法无执行」**：`CONFLICTS-types.md:171-181` 判「可用一半、卡三条」——类型闭集过窄且无受控扩展点、`to_base` 被校验却零消费、quantity／money 落 `TypeString` 使数量谓词静默退化（`internal/pass/expand.go:149-157` 的 default 分支、`internal/expression/expression.go:22-26` 只有 bool／int／string）。
3. **动作·能力声明层与事件半边**：`CONFLICTS-actions.md:155-169`——`usable_in`「声明了但不含 action_effect」半边在 Go 侧无活码且实现明文把校验委托掉（`internal/pass/contract.go:210-212`）、端点身份键第二分量本体未收口（CONF-A-10，`CONFLICTS-actions.md:45`）、`docs/rfcs/RFC-0020-action-contract.md:653-659` 整体推迟事件半边，使「声明有效、产物为空」成为常态。**补记 2026-10-18 第二轮加第四条主线（跨主线共性）**：**「修订件／决策材料只活在自己那一份文档里，从不回写它要改的那条法律」**——0020R 的 ownership 环归属三份互斥（本体未回写，CONF-A-37）、0021DB 的 CAP-006 收窄只进 §14 未进 §7（CONF-A-40）、决策材料把「能力边界」整维排除在外（CONF-A-39），同属 §3 新增主题 T7／T8。

## 3. 系统性主题

跨 RFC 反复出现的模式（第一轮 6 类；**补记 2026-10-18 第二轮增至 8 类，新增 T7／T8**）。每条给出现象、至少三例行号证据、四条内核下的收口方式。**终检归口补记 2026-10-18（第三轮）不新增主题类**：`CONCLUSION-CHECK.md §2` 判定的三项漏网（#4 `via`、#7 钉子、#15 `current_user`）经取证全部落在既有 **T4「词表多义：同一词多处真值、且无人登记」** 之内，故只在 T4 下补证据 6／7 并改写其收口句，不开 T9（开新类即与 T4 构成同一现象两套归类）。

**T1 「accepted 未吸收」⇒ `spec/` 正文没有现行法律**
- 现象：RFC 已 accepted、实现已产出，但 `spec/` 对应章节仍是 Unspecified 或旧口径；按权威顺序，投产方**无法声称符合性**，同时出现「registry 跑在 spec 前」的第三种真值。
- 证据 1：`docs/rfcs/README.md:47`（该标记的定义）与 `:69`（0019）/`:70`（0020）/`:72`（0022）——三条 accepted 全部停在同一状态。
- 证据 2：`RFC-0019-review.md:161`（GAP-0019-1：`spec/05:60-73` 原文未改，RFC §9:357-362 未登记字段删除，而已落地 `internal/capir/service.go:15-22` 同样缺字段）。
- 证据 3：`RFC-0020-review.md:149`（GAP-0020-6：`spec/02:222/226` 仍写 kind 闭集无 precondition、`spec/05:158-159` 仍是旧 ACT-001/002、`appendix-b:20` G2 仍 pending，而 `patterns/registry/crud.yaml:22-37` 已先行写入 RFC 语义；§14 修订批**无派发期限**）。
- 证据 4：`RFC-0022-review.md:156`（GAP-0022-1：`spec/02-kernel.md:229` 仍 Unspecified、`patterns/registry/search.yaml` 无 slices 段、`reporting.yaml:216-217` 仍是 `via: type: string`）。
- 收口（一份定义）：一次**限期**阶段 B 吸收批——`RFC-0017` 的「不顺手做」纪律只管范围、不管悬置时长，须补时限条款；法律只写进 `spec/`，RFC §6 整段改指针；期间在 `README.md:47` 加一句「未吸收期间该 RFC 仅对文档读者有效」。零编译改动。

**T2 「双源，待收口」⇒ 同一条 MUST 两处并存**
- 现象：`spec/` 已吸收摘要或正文，RFC §6 仍保留完整 MUST 且尚未标 `implemented`；两份文本一旦漂移，读者与 conformance 侧各读一处。
- 证据 1：`docs/rfcs/README.md:46`（定义），`:54,55,58,60,65,66,67,73`——**8 条** accepted RFC 自认双源，且台账自己承认「尚未启动任何一轮收口」（`CONFLICTS-permission.md:141`）。
- 证据 2：`RFC-0005-review.md:130`（GAP-0005-1：`delete_behavior` 取值空间四处真值，须以 `spec/02-kernel.md` §2.5.1 为唯一法律）。
- 证据 3：`RFC-0023-review.md:124`（GAP-0023-7：`README:44,46,73` 之外，`RFC-0015:183` 仍称 date/datetime 为 0.4 候选 Unspecified、`RFC-0019:48` 同、`spec/01:66` 与 `spec/02-kernel.md:85` 并存、`spec/07:131` 同、`appendix-a:35-47` 缺 `kernel.field.date/datetime` 两行）。
- 证据 4：`RFC-0016-review.md:84`（GAP-0016-1：path 归一 MUST 未写入 `spec/03-pattern-composition.md` §3.2）。
- 收口：收口令已在仓库里、**不需要新裁定**——`docs/rfcs/README.md:42` 与 `spec/08-versioning-and-evolution.md` §4.2 就是「迁 spec、RFC 改指针」的依据（CONF-A-32 已裁定，`CONFLICTS-actions.md:67`，其取证注在 `:144`）；属纯文本批，按 8 条双源一次做完。**补记第二轮加一条同族依据**：`docs/rfcs/README.md:88,96` 已规定伴随文档「裁决通过后以勘误节形式落回正文」，但 0020R 未执行（`grep 勘误 docs/rfcs/RFC-0020-action-contract.md` 零命中）⇒ 收口令同样现成，见 §3 T7／CONF-A-37。

**T3 「Profile 外」⇒ 能力已批准但符合性无法声称**
- 现象：accepted 但 0.3.0-rc.1 Profile 未纳入，于是「该写在哪、能声称什么」出现结构性空洞；部分报告把它误读成已交付能力，另一部分把它当作可直接投产的窄路径。
- 证据 1：`docs/rfcs/README.md:48`（定义）与 `:62`（0009 落点 `spec/03-patterns.md`，未纳入 0.3.0-rc.1 Profile）、`:55`（0002 落点 §3.2.2 亦明标 Profile 外）。
- 证据 2：`spec/README.md:40-41`——`accepted` 未被当前 Profile 纳入时 MUST NOT 据此增加现行符合性要求（本批判定的宪章句）。
- 证据 3：`CONFLICTS-permission.md:33`（CONF-P-3：四份 RFC 自称 Level 2 MUST，Profile 却排除该域）与 `:140`（`sharing`/org-scope 的现行符合性；Profile 内只有 `spec/level-2-profile.md:15` 的 `ownership`+`rbac` 单调 OR grant）。
- 证据 4：`CONFLICTS-actions.md:143`——本簇明确「只承认 `spec/07-conformance.md:50`（Level 3 整级 Unspecified）为裁定依据」，章内散落的 Unspecified 行不作依据；`RFC-0009-review.md:92-97` 三条 blocking 全部落在这条空洞里。
- 收口：owner 二选一并写成一条——要么升 Profile（版本演进决策，连带补 Level 2/3 检查项与诊断码），要么在 `spec/` 侧显式声明「本能力不属当前 Level」并在台账加「不得据此声称符合」；审查者不得用 RFC 文本冒充现行法律。

**T4 词表多义：同一词四处真值、且无人登记**
- 现象：一个参数名、诊断码位或短码在 Pattern 参数空间、RFC 词汇、registry、ADR 里各写一套，语义与类型都不同；大量「冲突」实为**用词碰撞冒充规则冲突**，登记一次即可消解。
- 证据 1：`RFC-0022-review.md:166`（GAP-0022-3：`via` **五义**——① `docs/patterns/org-scope.md:96` 单值 Field name、② `docs/patterns/sharing.md:64`／`RFC-0009:115` 分享表实体名、③ `patterns/registry/reporting.yaml:216-219` 的 `via: type: string` 与本 RFC `string|string[]` 的链（即该 RFC 的 N4 形状之争）、④ export `scope.range/set` 邻近命名（F24/F25）、⑤ **第五义＝`docs/rfcs/RFC-0021-accumulating-effect.md:96-100,181`「宿主上的 `reference` 字段，`target == target.entity`」**；F27:89 只登记了 `scope` 过载，**未登记 `via`**）。**终检归口 2026-10-18 补记**：该报告原文写「四义」，义数按 `CONFLICTS-types.md:36`（CONF-T-15：把 accumulate 的宿主单 reference 补进 GAP-0022-3 的四义清单）与 `CONFLICTS-permission.md §5.1`（CONF-P-26）统一为**五义**，第五义行号本轮亲自复读。⚠️ 本批原有两份成员不同的「四义」清单——`GAP-0022-3` 的第四义是 export `scope.range/set` 邻近命名，`CONFLICTS-permission.md:116` 则把 `reporting.yaml` 的 `via: type: string` 与本 RFC 的 ViaChain 分列两义而不及 export——**本轮只锁定「五」这一计数与逐义行号可核，不重排成员**（成员分歧属登记粒度，且「在 §3.2 逐 Pattern 列出各自 `via`」这一收敛动作对两种切分同样成立）。正文侧同形用法另有 `spec/03-patterns.md:176-181`（Field name）与 `:350`（Entity name），而 `spec/00-conventions.md:51-66` 的 §3.2 十二术语表**无 `via` 词条**）。
- 证据 2：`RFC-0010-review.md:101`（GAP-0010-2：`on_delete` 四套口径并存 + RFC-0010:119 使用未注册诊断码 `KERN-REL-02`，正式码为 `KERN-REL-001`，见 `spec/02-kernel.md:300`；本簇补登见 `CONFLICTS-permission.md:133`）。
- 证据 3：`RFC-0020-review.md:150`（GAP-0020-7：Constraint `on:` 裸名列表 vs `RFC-0013:171-190` 钉子形状 `{kind,name,entity?}`，而 RFC-0013:190 自己写「MUST NOT 私造参数语法」）。
- 证据 4：`RFC-0007-review.md:104`（GAP-0007-01：应用级 `locales:` 三处口径、`spec/` 正文无该节）；`ADR-0001-review.md:146`（GAP-ADR0001-8：`V1` 三义、`D-mig-N` 与人审短码 D1–D9 同前缀、§14 的 Q 号与 `OPEN-QUESTIONS.md` 不同源且已发「勿混号」警告）。
- 证据 5：`CONFLICTS-permission.md:44`（CONF-P-13：`RFC-0013`／`RFC-0022`／`spec/00-conventions.md` §3.2 三方争夺登记权；取证见 `:114-116`；**终检归口新增 `CONF-P-26`（`CONFLICTS-permission.md §5.1`，该文件 `:164`）把「登记权归谁」按 `spec/README.md:32-41` 第 2 级裁归 §3.2，P-13 只剩批次之问**）。
- 证据 6（终检归口 2026-10-18 新增，漏网 #15）：`current_user` 的属性集同样「四处各有其数、无人登记」——`spec/level-2-profile.md:103`（rank 1：生成的 Target 只经 `CurrentSubject` adapter 取 `{id, roles}`）↔ `RFC-0012:146-158`（draft：初始五属性 `id/org/orgs/managed_orgs/roles`，`:158` 扩展 MUST 经版本演进、`:243` 又把完整清单让渡给 Expression/时态 RFC）↔ `docs/patterns/org-scope.md:101,119`（rank 4/5：`managed_orgs_attr` 默认路径 `current_user.managed_orgs` 且 Target MUST 声明）↔ `spec/03-patterns.md:348`、`spec/04-expressions.md:190`（rank 2 正文示例亦用 `managed_orgs`，其中 04 的块 `:183-185` 自标 Example（Informative）＋「Unspecified：具体语法待 Level 2 RFC」，03 的无自标）。归口见 `CONFLICTS-permission.md §5.2`（CONF-P-7 两段式）与 `OWNER-DECISIONS.md` D-07。
- 证据 7（终检归口 2026-10-18 新增，漏网 #7）：钉子名同样无登记方——`RFC-0013:168-190` 锁形状（`:179` 纯引用、`:185` ledger 用 `on_transition`、`:190`「MUST NOT 私造参数语法」）↔ `RFC-0003:152` 仍写 `on_state`（自注「交互，非本 RFC 锁死语法」）↔ `docs/patterns/schema-prep-open-questions.md:194`（D12 非规范，已锁 `on_transition{…, events[]}` 并关闭旧 Unspecified）；`spec/03-patterns.md`（388 行）与 `spec/level-2-profile.md` **均无钉子条款**（本轮 grep 实测）⇒ 现行链上无法律，归口见 `CONFLICTS-actions.md §9`（CONF-A-41）与 `OWNER-DECISIONS.md` D-13。
- 收口（一份定义）：登记权**只给 `spec/00-conventions.md` §3.2**——逐 Pattern 列出各自的 `via`/`scope`/`on`，写清「不同参数空间下的独立同名」；诊断码位以 `internal/diagnostic/codes.go` + `spec/05` §5 为唯一注册源。**终检归口 2026-10-18：这一行不再是建议——`CONF-P-26` 已按权威顺序第 2 级（`spec/00-conventions.md:45-49` §3.1 给登记流程、`:51-66` §3.2 为十二核心术语表且现无 `via`）裁归 §3.2，`RFC-0013`（draft）与 `RFC-0022`（accepted 未被 Profile 纳入，`spec/README.md:40-41`）只引用不自立；owner 在 D-19 里只剩「进哪一批」的批次之问。** **终检归口第二轮（`CONFLICTS-permission.md §5.6`，新行 `CONF-P-27` 在 `:214`）：五义已从「计数锁定」推进到「逐口径归位」**——①关系跳转＝ViaChain（`RFC-0022:42,64-70,183-209,224-225`）②reporting 切分轴（`patterns/registry/reporting.yaml:214-223`）③org-scope 作用域来源（`docs/patterns/org-scope.md:96`＋`org-scope.yaml:36,147,212-213,248`）④传播父级／挂点（`RFC-0002:152,241,254-255`）⑤宿主 reference（`RFC-0021:96-100,181`），并附**排伪结论**：`spec/02-kernel.md`、`spec/03-pattern-composition.md`、`RFC-0005`、`RFC-0010` 四件 grep `via` **0 命中**、`patterns/registry/lookup.yaml:53,63,228` 系英文介词 ⇒ 任何把上述文件计入「via 口径」的清单都是虚增。**该轮同时把 `RFC-0022-review.md:166`（GAP-0022-3「一词四义」）定性为「审查者口径漂移」**（实例见本簇 `:216-219` 的漂移点名；义数以五为准，该报告「F27 只登 `scope`、未登 `via`」的实质缺口不受影响，且该行属单份报告、本批禁改）⇒ 本条证据 1 的两份四义成员清单仍并列不互相替换。**随本注校正**：本文件 §0 第三轮行号校准注所记「`CONFLICTS-permission.md` 现 193 行／§5 `:154-193`」已由该轮补记推翻，现为 **225 行／§5 `:154-224`**（§5 与 §4 榜第 3 行已同步）；`CONCLUSION-CHECK §5-1/2` 与权限簇 §5.3 转引的 `INDEX.md:133`、`INDEX.md:185` 是**旧 207 行版坐标**，在本文件当前版读作 `:136` 与 `:190`，历史原文一律不改写。**这是本榜成本最低、杠杆最高的一档：**改词汇表文本，不动任何裁决**。

**T5 事件半边整体推迟，但「声明有效、产物为空」已经发生**
- 现象：Outbox／异步／重试／审计／ActionRule 已被 owner 推迟（本批一律不重开），但**已裁「做」的 sync 半边**与依赖事件源的声明形状正在空转；读者据文档以为能力已具备，作者按文档写完声明后产物为空。
- 证据 1：`docs/rfcs/RFC-0020-action-contract.md:653-659`（裁决 8 原文：本轮 actions 产生零 Domain Event，ActionRule 无事件源可订阅，事件半边留待后续 RFC）。
- 证据 2：`RFC-0020-review.md:147`（GAP-0020-4：五类需求 EN-24/EP-11、OD-25/PD-24/SF-31/IN-11、OD-26/PD-25/IN-14、WD-25/SN-25/SX-31、SN-30 未逐项登记去向；且 §13 案例 1 承诺的 transition sync effect 在 v2 **不执行**——transition 路径不跑 effects，见 `RFC-0021` F9:50、:145-151，T2 存在假绿风险）。
- 证据 3：`RFC-0023-review.md:122`（GAP-0023-6：业务时间戳自动赋值无处写——`docs/patterns/lifecycle.md:31` 指回 ActionRule，而 `spec/05-actions-and-capabilities.md:229` 形状 Unspecified、`spec/appendix-b-open-decisions.md:20` G2 pending；且 D5 明令 MUST NOT 自动填充占位日期，规则正确但没给替代路径）。
- 证据 4：`RFC-0021-review.md:94`（GAP-0021-01：同一「事件改变累计量」被 `docs/patterns/ledger.md:191`、`document-flow.md:27/210` 与本 RFC §6:180-186 三方认领，无划界条款；`OPEN-QUESTIONS.md` 全文零命中）。
- 收口（失败可见性 + 一份定义）：不改裁定；在路线图执行记录**逐项**登记悬空需求作事件半边 RFC 输入；补齐 transition 执行 effects 并以 RC-02 类正例钉住；把「本轮无消费方 / 零消费字段 ⇒ 不进模型」这条 RFC-0019 自订纪律（`docs/rfcs/RFC-0019-declared-service-export.md:119,121`，转引见 `RFC-0019-review.md:170`）升为通用条款，禁止死声明留存。

**T6 横切修订件与本体并存 + 落地报告成为第三口径**
- 现象：修订件（0017 修订 0015 的 quantity、0022 裁决 0023 的比较序、0007 的拆分落点）与本体的原文都未回填；交付／批次报告复述的码语义与 RFC 码表不一致，形成「读者须同时读三份才得唯一口径」的局面，且下游 RFC 已开始把报告当出处引用。
- 证据 1：`docs/rfcs/README.md:65`（0015 双源且「quantity 由 0017 修订」）与 `:31`——一条 MUST 的现行责任人在两行间切换，读者需两份都读。
- 证据 2：`RFC-0023-review.md:114`（GAP-0023-2：本 RFC §6.7:359-376 把「闭集 layout + 半开区间」写成 MUST 并已进 `spec/level-2-profile.md:165-179`，而 `RFC-0022:315,330` 于 2026-10-15 裁定不采纳字典序；两个后端 target 已按前者实装（`templates/gin/target.yaml:203-210`、`templates/laravel/target.yaml:249-256`）——CONF-T-5 判 escalate，见 `CONFLICTS-types.md:26`）。
- 证据 3：`RFC-0018-review.md:114`（GAP-0018-4：label／filter schema／`PAT-RPT-003`／`PAT-RPT-028` 四处 RFC↔registry 漂移）。
- 证据 4：`RFC-0019-review.md:171`（GAP-0019-10：`reports/S5-B.md:36-39` 复述的 CAP-011/013/014/020/021 语义与 `RFC-0019:306-315`、`internal/diagnostic/codes.go:472-489`、conformance manifest 是「三致的另一套」，后续批次照报告实现会错配）。
- 证据 5：`ADR-0001-review.md:140`（GAP-ADR0001-2：ADR 正文至少 7 处已被 accepted RFC／owner 裁决／代码事实取代，同文档同条目双状态 `:1324` vs `:1416`、`:1294` vs `:1534`）与 `:141`（GAP-ADR0001-3：悬空锚点「§8.6」被 RFC-0017:130/843 当作分层判据出处**继续传播**）。
- 收口（一份定义 + 业务优先）：修订件只留「本体 + 一行修订注记」，本体为唯一现行法律（`spec/08` §4.2）；报告与交付文档降级为 informative 并加「以 spec 为准」的自述；漂移条目一次性对齐，禁止第三份口径继续被下游引用（CONF-T-6 `CONFLICTS-types.md:27` 的四处节号即属此类加注批）。

**T7 修订件已裁并落地，却从未回写它要改的那条法律**（补记 2026-10-18 第二轮）
- 现象：伴随文档（修订件／决策材料）按 `docs/rfcs/README.md:86-96` 的规则本应在裁决后「以勘误节形式落回正文」，实际是**代码与 conformance 已按新方案落地、本体文本原封不动**，于是同一条 MUST 出现三份互斥真值（本体旧文本／修订件主张／已落地实现）。这与 T6 的区别是：T6 是「修订未回填」，T7 是「已裁且已落地、但连勘误节都没写」，因此危害更高——读者据本体得到的结论与运行时行为直接相反。
- 证据 1：`docs/rfcs/RFC-0020-action-contract.md:104`（§4.1 guards 仍把 `terminal_state_deny`/`ownership_deny` 并列）、`:477`（§11 环表把 ownership 交叠判 **403**）、`:481`（同表把结构化守卫含 ownership 判 **422**）——同一条 ownership 在本体内部本就双落点。
- 证据 2：`docs/rfcs/RFC-0020-revision-ownership-ring.md:3`（状态仍「提案（待 owner 裁决）」）、`:7-8`（承诺「裁决落定后以勘误节形式回写本体」）、`:51-58`（方案 A 全文）；`grep 勘误 docs/rfcs/RFC-0020-action-contract.md` = **0 命中**，`:622-630` 的 §14 修订表 7 行无一行为环归属。
- 证据 3：`git show b18c741 --stat` 显示落地提交只动 4 个文件（`action_controller.php.jet`、`actiongate.go`、conformance 场景 `git mv` 为 `500_ring1_authorization_denied_ownership.yaml`、`RB-ring-A-report.md`），**未触碰 `docs/rfcs/` 与 `spec/`**；已落地场景头部注释自证「ownership-ring decision A ⇒ 403」。
- 证据 4：`docs/rfcs/README.md:70`（0020 台账行仍只写「accepted 未吸收」，无环归属已裁注记）与 `:88,96`（同文件一边把两份伴随文档点名为伴随文档、一边规定「裁决通过后以勘误节形式落回正文」，规则在但未被执行）。
- 与既有报告的关系（非矛盾声明）：第一轮 `RFC-0020-review.md:12`、`CONFLICTS-actions.md` CONF-A-25、`OWNER-DECISIONS.md` D-28 记录的均为**裁决之前**的 A/B 待定态（RB-02 写 422），新报告记录的是**裁决之后未回写**态——两条各自成立，本索引按时间轴并存并在 §2 ④ 档登记 CONF-A-37。
- 收口（一份定义 + 改文本优先，零编译改动）：owner 已裁方案 A ⇒ 只需一次纯文本批：本体 §11:477/481 合并为一条析取无关的单一落点（ring1 403）、§4.1:104 的 guard 清单同步、§14 增一行修订注记、`README.md:70` 台账加「环归属已于 b18c741 收口」；修订件状态由「提案」改「已采纳·已回写」。**根因条款**：给伴随文档加一条「裁决落地提交 MUST 同批改 `docs/rfcs/` 本体，否则视为未落地」的流程 MUST，写进 `docs/rfcs/README.md` 伴随文档节。

**T8 决策材料用「测试翻绿」替代「能力边界」**（补记 2026-10-18 第二轮）
- 现象：决策材料的验收目标是**某个回归场景由红转绿**，而不是**该能力在声明层能表达什么、不能表达什么**；于是 owner 拿到的材料里既有目标错置，又整维缺失能力边界（落点、诊断、registry/扇出/行级语义），据此裁决会结构性漏判。
- 证据 1：`docs/rfcs/RFC-0021-decision-brief.md:18-19`——把决策目标写成「让 RC-02 从红翻绿」；`:5` 自称服务「owner 一次裁决」。回归翻绿是实现验收事件，不是表达能力判据（`BRIEF.md:9-18` 的核心产物定义）。
- 证据 2：`grep` 该文件 `ledger`／`服务`／`Expression`／`registry`／`扇出`／`行级`／`逐行`／`collection` 八个词 **全部 0 命中**——即与 `docs/patterns/ledger.md:191`（同机制的第二认领者）、`RFC-0019` Declared Service 替代路径、`patterns/registry/crud.yaml:101` 的落点面在材料里**不可见**。
- 证据 3：`docs/rfcs/RFC-0021-accumulating-effect.md:201`（§7 用 CAP-006 覆盖「既非 command 又非 transition」）与 `:346`（§14:346 Q1 已把 CAP-006 触发条件**收窄**为「command 落 accumulate」）——同一诊断码两口径；而决策材料 `:185` 称 Q1/Q8「已查清」，但本体 `:65` 的 Q8 仍标「待查证」，材料比本体超前一格（CONF-A-40）。
- 证据 4：材料 `:52,71,73,86-98` 的选项表只列行为结果不列声明落点；`docs/rfcs/README.md:96` 要求裁决回写本体，但材料的「已登记」8 处（`:77,97,133,167,177,204,217,220`）登记的是**问题与选项**，无一是**能力边界条目**——故边界既没进决策项也没进台账。
- 诚实修正（不推翻结论）：`RFC-0021-decision-brief-review.md` 称本体 §9 被拒方案「D／E／G 零字复述」；实测材料 `:87` **确有**一处复述 G（「§9 拒绝方案 G……理由为过度设计」），故应为 D／E 零字、G 一处——该处口径已登记进 `CONFLICTS-actions.md` §6「审查者口径漂移」第二轮。GAP-0021DB-01 的成立性不受影响（ledger／服务边界在材料中确实不可见）。
- 收口（业务优先 + 失败可见性，零编译改动）：给「决策材料」这一文档类别在 `docs/rfcs/README.md` 伴随文档节加**时序与完备性双闸门**——(a) 材料 MUST NOT 以「某场景翻绿」为目标，目标一律写成「能力边界二选一」；(b) 选项表 MUST 含「声明落点／诊断码／registry 改动」三列，缺一不得提交 owner；(c) 材料引用的每个 Q 号 MUST 与本体状态一致，不允许「已查清」先于本体；(d) 材料末尾 MUST 追加「已知不可表达清单」，逐条给场景、语料出处、候选落点与登记动作，并把被捆绑的推迟理由拆开（本例：`sub` 的「退款符号语义」与「释放/回退语义」是两条独立待裁项，`:93` 合成一条是 GAP-0021DB-02 的直接成因）。四条全部是改文本＋改台账，不动已裁（D-27/D-31 不重开）。

## 4. 缺口优先级榜（Top 16／共 63 条 blocking）

排序规则：**影响面**（跨 RFC 数、是否阻断投产判定、是否已渗入运行口径）× **修复成本**（改文本 < 改数据/registry < 词汇表 < 新增编译逻辑）。落点一律「数据/模板/词汇表/registry 优先，改编译逻辑最后」。

**补记 2026-10-18 第二轮的重排决定**：既有 **1–15 位一律不动**。理由两条——(a) 两份新报告的证据没有抬高任何既列条目的影响面或改变其成本档（GAP-0020R-1 属改文本、单条 MUST，影响面不及跨 RFC 默认基线 GAP-0001-2 与四套取值空间 GAP-0005-1）；(b) 若挤占中段位次，本索引 §2 的第一轮投产判定与 §4 榜会产生两套排序口径，违背「不得与既有报告结论矛盾」。第二轮只**新增第 16 位**（下），其余 3 条新 blocking 进榜末附注。

| # | GAP-ID（报告行号） | 一句话业务场景 | 涉及 RFC | 建议落点（成本） |
|---|---|---|---|---|
| 1 | GAP-0001-2（`RFC-0001-review.md:114`；CONF-P-1） | 同一份 BIR 交两个 Target：内部字典表希望认证用户全可读，工单表希望默认私有 | 0001·0006·0009 | owner 选唯一默认基线 ⇒ `spec/level-2-profile.md:99-101` 与 `RFC-0001` §6.2 择一改指针（改文本） |
| 2 | GAP-0005-1（`RFC-0005-review.md:130`） | 删客户是拒、级联还是置空——四份文档给出四套合法取值空间 | 0005·0010·0013 | `spec/02-kernel.md` §2.5.1 为唯一 MUST，`orphan` 收编为历史别名，RFC-0005 §6.0/§6.2 改引用（改文本） |
| 3 | GAP-0022-3（`RFC-0022-review.md:166`；CONF-P-13 与新增 **CONF-P-26** `CONFLICTS-permission.md:164`、CONF-T-15 `CONFLICTS-types.md:36`） | 同一份 YAML 里五个 `via` 语义不同（终检归口：义数由四改五，第五义＝`docs/rfcs/RFC-0021-accumulating-effect.md:96-100,181` 的宿主单 reference），作者按直觉写会静默跑偏 | 0022·0006·0010·0018·0019（GAP-0022-3 自述影响面；CONF-P-26 另计 0009·0013·0021，两份清单不互相替换） | `spec/00-conventions.md` §3.2 建同音异义条目逐项登记（改词汇表，成本最低）；**登记权已由 CONF-P-26 按权威顺序裁归 §3.2，owner 只剩批次（D-19）** |
| 4 | GAP-0013-1（`RFC-0013-review.md:103`；**终检归口新增 CONF-A-41 `CONFLICTS-actions.md:218`，承接 CONF-T-12 `CONFLICTS-types.md:33`**） | 过账/审批钉在「提交」变迁上——钉子解析目标 `transitions[].name` 不存在 | 0013·0007·0020·0004·0022（＋CONF-A-41 计 0003·0021） | `patterns/registry/lifecycle.yaml` 补变迁名字段（registry 数据），或 RFC-0013 改解析域；owner 二选一。**⚠️ 复核轮已降为 minor**：`lifecycle.yaml:41` 有 `action`、`internal/pattern/ledger.go:117-121` 按 `view.actions[name]` 解析 ⇒「恒不可解析」不成立；榜位保留以存证 |
| 5 | GAP-0015-1（`RFC-0015-review.md:106`；CONF-T-1） | 任何 BIR 0.4 文档落 money/quantity 时要一个物理列唯一真值 | 0015·0017·0023·ADR-0001 | 版本门控注记 + `spec/02-kernel.md:81-85` 单点定形（改文本）；台账 `README:31/65` 同步。**⚠️ 复核轮已降为 major**：`spec/level-2-profile.md:122-131` 已按 0.3 decimal／0.4 bigint 定死，「三处互斥」不成立；榜位保留以存证 |
| 6 | GAP-0017-2（`RFC-0017-review.md:117`；CONF-T-3 `CONFLICTS-types.md:24`） | 同一 quantity 列，主列刻度 RFC/profile/产物三份互斥（产物按字段自身单位存） | 0017·0015·0023·0018 | 改模板与数据：主列＝该单位 `10^scale`，`to_base` 只服务换算表达式；订正 `RFC-0017:425-427` 还原算式 |
| 7 | GAP-0022-1（`RFC-0022-review.md:154`；同 GAP-0019-1/GAP-0020-6） | 符合性检查员按权威顺序验收「严格前于/后于」——正文里没有这条法律 | 0022·0019·0020·0007 | 限期阶段 B 吸收批（改文本/流程，零编译改动） |
| 8 | GAP-0019-3（`RFC-0019-review.md:163`；CONF-A-13 `CONFLICTS-actions.md:48`） | 声明的服务在当前 Target 无实现/只有骨架——未替换骨架编译零诊断，运行期才抛 LogicException | 0019·0020·0002 | `internal/diagnostic/codes.go` 补 `CAP-PROJ-001` 号位与 severity、CAP-002 与 RFC-0020 重复名分列（诊断词表收口，不新增校验语义） |
| 9 | GAP-0020-2（`RFC-0020-review.md:145`） | 批量审核/发货/改派的部分成功：逐行判定、整单拒绝还是部分成功，文档零规定 | 0020·0004·0006 | `spec/05` §11 补一段集合宿主判定语义并写死二选一（改文本，须先于任何批量场景入 acceptance） |
| 10 | GAP-0016-1（`RFC-0016-review.md:84`；CONF-A-10 `CONFLICTS-actions.md:45`） | 同一 list 端点被两个 Pattern 以不同 path 写成同一身份键，端点撞键 | 0016·0010·0011·0020 | owner 先裁 `path` 本体（物理寻址 vs 逻辑路径），再把归一 MUST 写入 `spec/03-pattern-composition.md` §3.2（改文本） |
| 11 | GAP-0020-1（`RFC-0020-review.md:144`；CONF-A-31 `CONFLICTS-actions.md:66`） | 作废/强制关单/Rescind：同一动作要从多个非终态进终态 | 0020·0004·0013 | `patterns/registry/lifecycle.yaml:82-83` 放宽 `from` 为非空状态列表（registry 数据），Normalize 展开为 `transition.cases[]` |
| 12 | GAP-0019-1（`RFC-0019-review.md:161`；CONF-A-16 `CONFLICTS-actions.md:51`） | 支付/短信网关调用必须声明幂等键与异步形态，供审计与能力清单机械枚举 | 0019·0020·ADR-0001 | `spec/05` §2.2 定一份字段集（改文本）；确要删除的字段逐条给裁决理由并进 §9 |
| 13 | GAP-0006-1（`RFC-0006-review.md:96`） | 集团采购经理问「B 公司这张单我可见吗」需要一条确定的求值式 | 0006·0001·0009 | `docs/patterns/multi-company.md:84` 与 `:165-166` 统一为一条含 `∧ allowed` 的公式（改文本）；CONF-P-19 支持 0006 而非 0009 的「无冲突」判断 |
| 14 | GAP-0022-2（`RFC-0022-review.md:160`） | 按 Territory 沿 Link 裁剪单据可见性（EN-32/SF-22/SN-06）——一个链 + 一个谓词 | 0022·0012·0010·0006 | 显式声明 ViaChain 仅用于 reporting，并把非 reporting 跨关系需求指向 `spec/04-expressions.md:75-76` 的 `reachable()`（改文本/词汇），同批补可达性算法条款 |
| 15 | GAP-0021-01（`RFC-0021-review.md:94`） | 已发货量/已开票量与行项对账：同一「事件改变累计量」有两个认领者 | 0021·0003·0018 | 划界表互指：`docs/patterns/ledger.md:191`、`document-flow.md:27/210` 与本 RFC 适用范围节各改一句（改文本），冲突诊断复用已留码位 `PAT-CONFLICT-001`（`RFC-0003:161`） |
| 16 | **GAP-0020R-1**（补记第二轮；`RFC-0020-revision-ownership-ring-review.md` §4，CONF-A-37 `CONFLICTS-actions.md:178`） | 实施方按本体写「ownership 交叠 ⇒ 422」，现网与 conformance 实际返 403——同一动作两种错误响应，客户端重试策略无法确定 | 0020·0020R·0006·0012·ADR-0001 | owner **已裁方案 A**（`b18c741` 已落地），只欠纯文本回写：本体 §11:477/481 合并为单一落点、§4.1:104 guard 清单同步、§14 加修订注记、`README.md:70` 台账加已收口一句（改文本，成本榜内最低档之一） |

**进榜理由（第 16 位而非 1–15 位）**：修复成本落在最低档（纯文本、零编译改动、裁定已存在故无 owner 等待），且是唯一「文档与已落地运行口径直接相反」的条目——这使它高于榜末附注里的全部同类文本项；但影响面仅覆盖一条 MUST（ownership 的环归属），跨 RFC 数少于 1–15 位，且其收口可与第 7 位 GAP-0022-1 的**限期阶段 B 吸收批**同批执行，不额外开批，故列 16 而不挤占中段。

**未进 Top 16 但同为 blocking 的高成本项**（须单独排批次，勿并入文本收口批）：GAP-RFC-0002-1（`RFC-0002-review.md:92`，传导豁免挂点）、GAP-0003-1/2（`:99-100`，锁账期间与桶角色抽象）、GAP-0004-1/2/3（`:138-140`，会签/超时升级/跨记录编排）、GAP-0006-2…6（`:99-115`）、GAP-0007-01（`:103`）、GAP-0008-1…4（`:113-116`，继承覆写语法与 Kernel MUST 越界）、GAP-0009-1…3（`:91-97`，Profile 外 sharing）、GAP-0010-1/2（`:99-100`）、GAP-0011-1…4（`:97-100`）、GAP-0012-1/2（`:108-109`）、GAP-RFC-0013-2（`:103`）、GAP-0014-01（`:100`）、GAP-0015-2（`:106`，复核轮降 minor）、GAP-0016-2（`:84`，复核轮降 major）/3（`:85`）、GAP-0017-1/3（`:109,123`，`to_base` 零消费需编译消费点）、GAP-0018-1…4（`:111-114`）、GAP-0019-2/4（`:162,164`，once 语法二选一）、GAP-0021-02（`:101`）、GAP-0022-4（`:172`）、GAP-0023-1/2（`:112,114`）、GAP-ADR0001-1（`:139`）。
**补记第二轮新增的另 3 条 blocking**（未进榜的理由随注）：GAP-0020R-2（组属主／多属主在声明层可写、运行层零实现且**零诊断**，`patterns/registry/ownership.yaml:36-44` 允许 `Group` 却 `:78-79` 排除 `group_or_queue_owner`，`spec/level-2-profile.md:94-96` 只给单一属主析取式；成本档为**改 registry 数据 + 补诊断**，需 owner 先裁 target 与 excluded 的自相矛盾，见 D-06/D-07 与 CONF-A-38）、GAP-0021DB-01（决策材料缺「能力边界／替代落点」整维且无缺项理由——本体 §9 已拒方案 D/E 在材料内不可见，落点是给材料补一节边界选项＋把 accumulate↔ledger 划界列为独立待裁项；属**文档类别条款**而非某条 RFC 语义，故不占本榜成本档，见 CONF-A-39 与 §3 T8）、GAP-0021DB-02（Q1/Q3 的业务证据只有 RC-02 一条场景：`:93` 把 `sub` 与「退款/负数」绑成同一决策、`:71` 判 command 宿主「此场景不成立」、`:52` 以「收益为零」否定整维 ⇒ 额度释放/预占回退/取消冲减与创建即预占/定时计提/批量累加两类高频需求在拍板后不可表达且**未登记为推迟项**；收口 = 材料追加「已知不可表达清单」并把 `sub` 的推迟理由拆成「释放/回退语义」与「退款符号语义」两条，纯改文本＋台账登记，与 §3 T8 同题，见 CONF-A-39）。

## 5. 待第三方确认清单

- **`CONFLICTS-permission.md`（终检归口第二轮补记后 225 行）**：冲突表 25 项在 `:32-56`（CONF-P-1…P-25），逐项回原文取证记录在 `:58-117`（9 份报告），口径漂移 9 条在 `:118-134`，本簇生产可用性判定与三条硬卡点在 `:136-153`，**「补记 · 终检归口 2026-10-18」整节现跨 `:154-224`**（新行 CONF-P-26 在 `:164`，CONF-P-7 的两段式与归口去向在 `:166-178`，义数并案在 `:180-182`，逐 rank 采信在 `:184-191`，计数核对在 `:193-197`；§2.9 的「四义」已在 `:114,:116` 就地并案为五义，§4 末的 `needs_owner` 枚举勘误在 `:152`）。**本轮新增 §5.6（`:199-222`，本簇第 27 行 `CONF-P-27` 在 `:214`、计数影响在 `:222`）**：`via` 五义**逐口径归位**（①关系跳转＝ViaChain ②reporting 切分轴 ③org-scope 作用域来源 ④`RFC-0002:152,241,254-255` 传播父级 ⑤`RFC-0021:96-100,181` 宿主 reference）＋排伪结论（`spec/02-kernel.md`、`spec/03-pattern-composition.md`、`RFC-0005`、`RFC-0010` 四件 grep `via` **0 命中**，`lookup.yaml:53,63,228` 系英文介词 ⇒ 不入义数），登记权仍唯一落 `spec/00-conventions.md` §3.2 ⇒ 状态**已裁定**。**CONF-P-7 的最终状态本簇已定为 `escalate`（＝§1 状态列的「需 owner」，`needs_owner ⊂ verified` ⇒ 计数不变）**，依据 `spec/level-2-profile.md:103`（只授 `{id, roles}`）与 `RFC-0012:158`「扩展属性 MUST 经规范版本演进添加（MINOR）」／`:243` 的让渡 ⇒ **扩属性必须走 Profile MINOR 演进**，A／B 选项与代价在 `:177`，去向 D-07。**审查者口径漂移实例（本轮补进）**：`CONFLICTS-permission.md:216-219` 的「漂移点名」把 **`RFC-0022-review.md:166`（GAP-0022-3「一词四义」）判为审查者口径漂移**——该报告漏计第五义，与本簇 §6.1（`CONFLICTS-types.md:196-198`）同判；⇒ 本簇口径漂移由 9 条增至 **10 条**（新增行在 `:217`），但该报告「F27 只登 `scope`、未登 `via`」的实质缺口不因义数而失效，且该行属单份报告、本批禁改。计数口径：**已裁定 13（§1 的 11 ＋ P-26 ＋ P-27）＋ 需 owner 12（P-2/4/7/9/10/12/13/14/16/18/21/23）＋ 不成立 2 ＝ 27**（front matter `:1-21`，`needs_owner ⊂ verified` ⇒ verified **25**）。
- **`CONFLICTS-types.md`（终检归口补记后 217 行）**：冲突表 47 项在 `:18-68`（CONF-T-1…T-47），71 条 claims 逐条取证在 `:70-159`，口径漂移 8 条在 `:160-169`，本簇判定在 `:171-181`，**计数核对与类型分布/影响面/取证面在 `:182-187`**（verified 29／rejected 2／escalate 16；boundary-overlap 19、duplicate-definition 15、terminology-drift 8、ordering-conflict 5），**「补记 · 终检归口 2026-10-18」整节在 `:189-217`**（CONF-T-15 的义数并案在 `:194-199`，CONF-T-12 的两半边归口去向在 `:201-211`，计数不变声明在 `:213-216`）。**本轮本簇零新增编号、零状态变更 ⇒ 47／29／2／16 不变。**
- **`CONFLICTS-actions.md`（终检归口补记后 242 行）**：冲突表 36 项在 `:37-72`（CONF-A-1…A-36，本行区间为终检归口轮实测勘误，原记 `:34-71`），逐份核查账目在 `:74-91`，行号不可直读处的补注在 `:92-104`，三条判为不成立的原委在 `:105-109`，**「需 owner 的十二条：为何审查者不能自决」在 `:111-128`（补记句在 `:126`、第 13 条 CONF-A-38 在 `:128`）**，口径漂移第一轮 14 条在 `:130-145`（第二轮 4 条在 `:149-152`，另 `:153` 为跨簇移交注记），本簇判定与收敛顺序在 `:155-169`，**「补记 2026-10-18 第二轮」整节在 `:171-206`**（新增冲突表 4 项 CONF-A-37…40 在 `:179-182`，两份报告逐份账目 `:184-189`，逐条取证补注 `:191-196`，跨簇移交 `:198-202`，与既有报告口径对齐 `:204-206`），**「补记 · 终检归口 2026-10-18」整节在 `:208-242`**（新行 CONF-A-41 在 `:218`，逐 rank 采信在 `:220-226`，与他簇分工及**一条定性驳回**在 `:228-233`，计数核对在 `:235-240`）。计数：**第一轮**已裁定 21 ＋ 需 owner 12 ＝ verified 33，另 rejected 3，合计 36；**并入第二轮后** totals 40、verified 37、needs_owner 13；**并入终检归口轮后** totals 40→**41**、verified 37→**38**（已裁定 24 ＋ 需 owner 14）、rejected 仍 3；claims 69、escalations 37 **不再增加**（CONF-A-41 不来自新报告的 claim，而来自 `CONCLUSION-CHECK §2` 主题表与类型簇 CONF-T-12 的跨簇缺口，见 `:238`）。
- **三簇合计（终检归口第二轮补记后）**：冲突项 **115**（27+47+41）、已核实 **92**（25+29+38）、判不成立 **7**（2+2+3）、**需 owner 拍板 42**（12+16+14）。**归口状态：`CONCLUSION-CHECK §2` 的 3 项漏网全部已归口，落成 4 条新／改归口行**——`CONF-P-26`（已裁定）、`CONF-P-27`（已裁定，本轮新增）、`CONF-P-7`（escalate＝需 owner，已落 D-07）、`CONF-A-41`（需 owner，已落 D-13，`CONF-T-12` 名称半边随之归口、桶字段半边以证据级落 D-02）⇒ **剩余待 owner 42 条，全部有 D 项归口、无一悬空**（其中「载荷之问：变迁补 `name`／`events[]`」是 D-13 里唯一仍须 owner 二选一的新成本项）。**增量台账**：第一轮 108／85／7／40 → 第二轮（`CONFLICTS-actions.md §8`）112／89／7／41 → 终检归口轮（`§5`＋`§6`＋`§9`）114／91／7／42 → **归口第二轮（`CONFLICTS-permission.md §5.6`）115／92／7／42**；末次增量 ＋1 冲突、＋1 verified、需 owner **不变**（新行 CONF-P-27 判已裁定，不占 owner 名额）。⚠️ 该轮 `CONFLICTS-types.md §6.3` 与 `CONFLICTS-actions.md §9.4` 的合计行曾写 **114／91**（先于 §5.6 落笔）；**2026-10-18 复核轮已按三簇条目表重算并同步为 115／92**，清点规则见 `OWNER-DECISIONS.md` 末「附：计数口径」。
- **`OWNER-DECISIONS.md`**（同目录）：由另一 agent 并行生成的 owner 决策清单，本索引**不复制其条目、不代其排序**；第三方请一并逐份确认。本批可供其对齐的既有事实：需 owner 条目合计 **42** 条（见上，终检归口第二轮后仍 42），其中 `CONFLICTS-permission.md:149` 点名 **CONF-P-4（deny／例外／收回／到期的排期与归属）** 为最需 owner 决策的一条，`CONFLICTS-actions.md:111-128` 逐条说明审查者不能自决的理由（第 13 条 CONF-A-38 在 `:128`、第 14 条 CONF-A-41 在 `CONFLICTS-actions.md:218`），`CONFLICTS-types.md:180` 建议 16 条 escalate 交 owner 一次拍板。该清单第一轮并入两份新报告的 escalation（D-01/D-05/D-06/D-07/D-16/D-27/D-28 注记 + 新增 D-29）；**终检归口轮把三项漏网全部落进既有 D 项，未新开 D-30**：CONF-P-7→**D-07**（来源列实测已含 `**(R3)** CONF-P-7`）、CONF-P-13 与 CONF-P-26→**D-19**、CONF-A-41 与 CONF-T-12 名称半边→**D-13**（来源列实测已含 `**(R3)** CONF-A-41`）、CONF-T-12 桶字段半边→**D-02**（证据级补引）；**归口第二轮新增的 CONF-P-27（`via` 五义逐口径归位，已裁定）同归 D-19**，仍不新开条目 ⇒ 决策项 **29**、raw_items **131**（42 needs_owner ＋ 89 owner_escalations；P-27 判已裁定，两侧都不新增）、blocking_count **21**、§3 Top 5 位次不变（D-01 17｜D-05 11｜D-19 **10**｜D-07 7｜D-08 7；该表前两轮把 D-19 记作 11 与其所列 10 个成员自相矛盾，本轮按成员实测校正，与本文件「合并账目」段的 D-19 **6→10** 一致）。其 front matter 的 raw_items／merged_items／blocking_count 与本索引的 67 条 blocking、42 条需 owner 项属**不同计数口径**（前者按 owner 决策条目归并去重，后者按冲突项/缺口条目计数），不可互相校验为相等。
- **第三方入场前置条件（终检归口 2026-10-18，依 `CONCLUSION-CHECK.md §5-8`）**：本索引 §5 上述三项漏网的**归口补登已完成**（CONF-P-26、CONF-A-41、CONF-P-7 两段式，及 T-12/T-15 的口径并案），另有 `CONCLUSION-CHECK §5` 各条的处置状态如下——① §5-1 与 §5-2 的 `INDEX.md:133`、`CONFLICTS-permission.md:113/:115` 已完成；② §5-1 与 §5-3 中要求改 `RFC-0022-review.md:166`、§5-6 中要求改 `RFC-0023-review.md:138`、§5-7 要求改 `BRIEF.md:72` 三项**未执行**，因单份审查报告与任务书在本批「只允许修改 CONFLICTS-*.md／INDEX.md／OWNER-DECISIONS.md」的范围之外 ⇒ 读者以簇账与本索引口径为准；③ §5-4（`CONF-P-14` ↔ `CONF-A-7` 的采信行）与 §5-5（`CONF-A-13` 与 `RFC-0004-review.md:44,165` 的加注）**未属本次三项漏网，留作第三方入场时同批处理**，位置已在 `CONCLUSION-CHECK §5` 列明，本索引不代裁；④ §5-6 的 `CONFLICTS-actions.md:45`（`RFC-0016:244`→`:245`）属他簇行级勘误，本轮只登记不代改。
- 跨簇同源项已声明不重复代裁：`CONFLICTS-types.md:169` 第 8 条（T-42/T-45 与权限簇 CONF-P-16、CONF-P-4 同源）；`CONFLICTS-actions.md:23`（front matter 的 `cross_cluster_refs`：CONF-P-2/P-3、CONF-T-1/T-28 同向；补记轮再加 CONF-T-14/T-41/T-44、CONF-P-4，去向逐条列在 `:197-201`）。第三方若一次裁一批，请先按该注记合并同条款，避免收到两套结论。

## 6. 审计自身的局限

**L1 审查者之间存在已发现、但未被完全消除的口径差**
- 三份簇台账各自列了「口径漂移」：`CONFLICTS-permission.md:118-134`（9 条）、`CONFLICTS-types.md:160-169`（8 条）、`CONFLICTS-actions.md:130-145`（第一轮 14 条）＋ `:149-152`（**补记第二轮 4 条**：状态过期、一处证据稍过头、对象不同不构成漂移、新增行号漂移），共 **35** 条；另有 `:153` 一条跨簇移交注记不计入。台账只「建议加注」，未改写他人报告。
- 同一现象定级不同是实测事实：`delete_behavior` 被 0005 记 blocking、0013 却写「此轴无缺口」（`CONFLICTS-permission.md:120`）；比较序被 0023 记 blocking、0022 只列 §5 交叠（`CONFLICTS-types.md:165`）；「三处互斥」的定性在 0015／0017 被核实为同口径（`CONFLICTS-types.md:162`）。
- 补记第二轮带来的**新类型口径差不是判读分歧而是状态过期**：ownership 环归属在第一轮三份材料里读作「未裁 A/B」，第二轮读作「已裁 A 并落地」；该差已由 `CONFLICTS-actions.md:204-206`（§8.5）用 `b18c741` 的 `--stat` 事实收口，不改写 §1 CONF-A-25（详见 §3 T7 与 `CONFLICTS-actions.md:147-153`）。
- 结论：本索引的 **blocking 总数 63 是「按各自报告口径」的计数**（复核轮由 67 重算），不是去重后的唯一缺口数。`CONFLICTS-permission.md:127-128` 已建议三份报告互引同一 GAP 编号以免重复计数，该建议**尚未执行**；补记两份的 4 条 blocking 中，GAP-0020R-1 与 GAP-0021DB-02 各自与既有 CONF-A-25／CONF-T-41 部分同源，去重后唯一缺口数应小于 63。

**L2 语料外的需求域未被审**
- 证据基座只有 12 份 `corpus/systems/*.md` 清点（被引频次：servicenow 34、odoo 32、erpnext 31、workday 29、infor-epicor 28、salesforce 25…）；`BRIEF.md:36` 只要求每份主动补查 ≥2 个 RFC 未引用的系统。
- 因此「无法表达该域需求」**只对已被清点的机制成立**。制造 MES 深水区、医疗／合规级留痕、硬件／IoT、多租户 SaaS 计费、外部会计准绳（GAAP/IFRS 合并细则）等未被清点域，本批**无权声称**可表达或不可表达。
- **补记第二轮的范围限制**：`RFC-0021-decision-brief-review.md` 的六维评的是**决策材料这一文档类别**（材料工程／完备性），不是 accumulate 能力对语料的覆盖度；`RFC-0020-revision-ownership-ring-review.md` 只覆盖 ownership 一条环归属修订，未重跑该 RFC 全篇语料清点。两份报告的 D1=2 均是「材料／修订件覆盖面」意义上的低分，不得据此调低 0020／0021 本体的语料结论。

**L3 未验证实现层行为，结论停在文档层与产物静态核对**
- 三份报告的运行口径均为读码所得：跨引擎周／季分组键是否真的不同，`RFC-0023-review.md:116` 自标「倾向／推断（未做跨引擎实测）」；时区与显示格式的归属只有文本证据（CONF-T-20 `CONFLICTS-types.md:41`、CONF-T-21 `:42`）。
- 依据落在工作树之外：`RFC-0023-review.md:132`（GAP-0023-11）自证大量类型语义依据在只读外部仓 `SC/internal/bir/field_types.go`，不在本工作树，已在 `DECISION-JOURNAL.md:151` 标注未独立复验；`RFC-0018`/`RFC-0023` 引用的 `SC/internal/pass/window_bounds_test.go` 同样不可复验（`RFC-0023-review.md:126`）。
- **补记第二轮的同一条款适用处**：GAP-0020R-2 的执行缺位由报告系于 `internal/tir/endpoint.go:259-263`、`internal/lower/lower.go:512-540`（KERN-017 探针清单）与闸门模板的标量比较，本索引与 `CONFLICTS-actions.md:193` 均**只在文档／registry／conformance 层复核**，未复跑代码；采信其 `evidence_confidence: high` 的文档级部分。文档侧独立成立依据为三点：`patterns/registry/ownership.yaml:78-79` 的 `excluded: group_or_queue_owner`、13 个场景无一含组属主、本体 §11:477 无析取槽。
- 推论：凡报告写「实装如此／产物如此」，第三方应视为**读码所得、非跑测所得**；本索引未运行任何编译或 acceptance。

**L4 已裁事项一律未重开，结构性风险被系统性低估**
- `BRIEF.md:39` 禁止重开 owner 裁定，审查者只能写进 `owner_escalations` 并标注「不推翻裁定，只提风险」；`RFC-0020-review.md:139` 明示「已裁事项一律不重开，只登记裁定之后仍存在的缺口」。
- 后果：catalog 默认、`returns`/idempotency 推迟、裁决 8（事件半边）、D-31、D-expr 等若其**方向本身**有表达力风险，本批只能以登记形式存在，无法给出「该裁定应当改」的结论。
- 补记第二轮同样遵守此条：ownership 环归属**已按 `b18c741` 裁 A 落地**，本索引与台账只登记「本体未回写」这一裁定之后的缺口（CONF-A-37），不重开 A/B 之问；RFC-0021 的 Q1 收窄（§14:346，owner 2026-10-15 补裁）被采信为现行口径，本批只裁「§7:201 未随动」而非「该收窄是否得当」。

**L5 格式与置信度维度的合规偏差使复核无法排序**
- 长度：`RFC-0002-review.md`（113 行）与 `RFC-0016-review.md`（112 行）低于 `BRIEF.md:89` 规定的 120–200 行区间；其余 **24 份**在区间内（最长 `RFC-0022-review.md` 199 行；补记两份分别 153／140 行，均在区间内）。
- 行号：`RFC-0004-review.md` 对被审文件的引用有 ±2 漂移、`RFC-0019-review.md:70` 的 CAP-PROJ-001 表述需精确化（`CONFLICTS-actions.md:130-153` 逐条复核登记，另有 `CONFLICTS-types.md:165` 的四处勘误级偏移）。补记两份各有一处需加注：`RFC-0021-decision-brief-review.md` 称本体 §9 被拒方案「D/E/G 零字复述」，实测材料 `:87` 复述 G 一次（校正见 `CONFLICTS-actions.md:149` 与 §8.1 CONF-A-39 行注）；同一报告与被审材料 `RFC-0021-decision-brief.md:41` 均引 `internal/diagnostic/codes.go:357` 作 CAP-006 文案出处，实测现树该条目在 **`:448`**（`:350-360` 是 Status 注释与 PRES-033/034）⇒ 依据语义成立、行号指向旧基线（`CONFLICTS-actions.md:151` 与 `:195`）；`RFC-0020-revision-ownership-ring-review.md` 的执行缺位证据链含实现层行号，见 L3。
- 区分度：**26 份**的 `evidence_confidence` **一律为 high**，26 份均含结尾 reviewer-isolated 注记 ⇒ 置信度这一列没有信息量，第三方无法据以排优先级，只能按本索引 §4 榜与 §5 的 42 条 owner 项自行排程。
- 计数口径：三簇各自声明了 `needs_owner ⊂ verified`（`CONFLICTS-actions.md:29`、`CONFLICTS-permission.md:24`），但类型簇用 `verified／escalate／rejected` 词表（`CONFLICTS-types.md:182-187`、`:213-216`）；本索引 §5 的 **115／92／7／42** 是**按各簇自身口径相加**的结果，跨簇合并时须先按 L1 的重复项做减法。

<!-- summary-round: 本索引只做汇总与定位，未新增任何裁定；跨份冲突的裁定权在 OWNER-DECISIONS 与 owner，数字口径以各报告 front matter 为键 -->
<!-- summary-round-2: 补记 2026-10-18 第二轮（两份伴随文档报告）后，本索引仍不代裁——新增的 CONF-A-37…40 四条裁定由 CONFLICTS-actions.md §8 承接，本文件只同步计数（26 行／67 blocking／112-89-7-41）、新增主题 T7／T8、榜位第 16 位与 L1–L5 局限注记；对 CONFLICTS-actions.md 的行号引用已按补记后 207 行版本重标（见 §0 行号校准注） -->
<!-- summary-round-3: 终检归口 2026-10-18 第三轮——CONCLUSION-CHECK.md §2 判定的 3 项漏网全部补登归口（CONF-P-26 已裁定、CONF-P-7 两段式并入 D-07、CONF-A-41 需 owner 并入 D-13，T-12/T-15 口径并案），本文件只做同步：T4 的「四义」改为「五义」并并列两份成员清单、§4 榜第 3／4 行加新编号、§5 三条簇账目与三簇合计改为 114-91-7-42（复核轮重算后统一为 115-92-7-42，见末尾 summary-round-4）、新增「第三方入场前置条件」逐条登记 CONCLUSION-CHECK §5 的处置状态（含两项因超出本批可改文件范围而未执行、两项留第三方同批处理），未新增主题类、未代裁、未修改 CONCLUSION-CHECK 与任何单份报告；计数与行号坐标以三份簇台账的「补记 · 终检归口」节为唯一出处 -->

<!-- summary-round-4: 2026-10-18 复核轮（verify-g3）——三簇条目表逐行重算得 115／92／7／42（types 47＝29+16+2、permission 27＝13+12+2、actions 41＝24+14+3），已同步本文件 L5 计数行与 §5 三簇合计；清点规则与本文件被引处见 `OWNER-DECISIONS.md` 末「附：计数口径」 -->
<!-- verified-aggregates: verify-g3 2026-10-18 -->
