---
cluster: 动作·端点·外部能力·流程·呈现·底座决策
reports_reviewed:
  - RFC-0004-review.md
  - RFC-0014-review.md
  - RFC-0016-review.md
  - RFC-0019-review.md
  - RFC-0020-review.md
  - RFC-0010-review.md
  - RFC-0011-review.md
  - ADR-0001-review.md
round2_reports_added:                       # 补记 2026-10-18 第二轮（本轮 26 份审计中的两份新增报告）
  - RFC-0020-revision-ownership-ring-review.md
  - RFC-0021-decision-brief-review.md
conflicts_total: 41                         # 36（第一轮） + 4（补记 37/38/39/40） + 1（终检归口 41，见 §9）
verified: 38                                # 24（已裁定：21+3） + 14（需 owner：12+1+1）
rejected: 3
needs_owner: 14                             # §1 的 12 ＋ §8 的 CONF-A-38 ＋ §9 的 CONF-A-41（与 A-22/P-15/P-16/T-12 同题，合并轮按 D-13 一次承接）
revised: 2026-10-18 终检归口补记（`CONCLUSION-CHECK.md §2` 判定的漏网项 #7「生命周期钉子命名与形状」落本簇，新增 CONF-A-41；不重排 §1／§8）
claims_reviewed: 69                         # 53（第一轮） + 16（0020R 10 条 + 0021DB 6 条）
owner_escalations_reviewed: 37              # 30 + 7（0020R 3 条 + 0021DB 4 条）
audit: rfc-audit-2026-10-18
adjudication_authority: "spec/README.md:30-41 权威顺序（Level Profile → spec/ 正文 → 被 Profile 显式纳入的 accepted RFC → schema/conformance 伴随物 → Informative）；spec/README.md:40-41 与 docs/rfcs/README.md:42 的「accepted 未纳入不得增加符合性要求」；docs/rfcs/README.md:60-72 落点台账"
cross_cluster_refs: "CONF-P-2/P-3（权限簇同向）、CONF-T-1/T-28（类型簇同向，money 不重裁）；补记轮再引 CONF-T-14/T-41/T-44（accumulate/ledger 划界与 Q8 事实漂移已属类型簇）、CONF-P-4（deny/例外/收回/到期排期与归属 已属权限簇）"
---

# 冲突台账 · 动作·端点·外部能力·流程·呈现·底座决策簇（CONFLICTS-actions）

口径定义：**已裁定** = 逐条回原文核实行号，且按 spec/README.md:32-38 权威顺序能在文档层裁定；**需 owner** = 冲突已证实，但按同一顺序无法裁定（两份都在 Profile 外、或需规范落笔批次、或涉及号位分配权）；**不成立** = 读到对方原文后判定不构成同一事实的两份真值。计数口径与权限簇一致：**needs_owner ⊂ verified**。**第一轮 8 份报告**：已裁定 21 ＋ 需 owner 12 ＝ verified 33，另有 rejected 3，合计 36。**补记第二轮（2026-10-18，两份伴随文档报告）**新增 4 条已核实冲突（§8 CONF-A-37…40：已裁定 3 ＋ 需 owner 1），并入后本簇 totals 36→**40**、verified 33→**37**、needs_owner 12→**13**（已裁定 24 ＋ 需 owner 13 ＝ 37，rejected 仍 3）。状态列用 `已裁定 / 需 owner / 不成立`，与类型簇的 `verified / escalate / rejected` 一一对应，供汇总轮直接合并。**补记第三轮（2026-10-18 终检归口，§9）**只追加 1 条冲突行 CONF-A-41（需 owner），并入后本簇 totals 40→**41**、verified 37→**38**、needs_owner 13→**14**、rejected 仍 3；该行与既有 CONF-A-22／权限簇 CONF-P-15/P-16／类型簇 CONF-T-12 **同题**，合并轮按 `OWNER-DECISIONS.md` D-13 一次承接，不新增决策项。

八份报告共登记 `cross_cutting_claims` 53 条、`owner_escalations` 30 条；本台账逐条回原文取证后，48 条成立（合并归入 36 个冲突项，多条共享同一裁定）、5 条不成立。本轮只读、只汇总、只裁定：未修改任何 RFC、spec、registry、pattern、conformance 与他人报告。**补记第二轮**另读两份伴随文档报告（`RFC-0020-revision-ownership-ring-review.md`、`RFC-0021-decision-brief-review.md`），共 16 条 `cross_cutting_claims` + 7 条 `owner_escalations`，逐条回原文取证后成立 13 条（归入新增 4 个冲突项）、被既有 CONF 吸收 3 条、跨簇移交 8 条（权限簇 / 类型簇，本文件不重裁），见 §8 与 §8.4。同样只读、只取证、只登记，不改任何被审文件与他人报告。

## 1. 冲突表

| ID | 主题 | 涉及文件与行号 | 各方口径（一句原话） | 类型 | 四条内核下的收敛方向 | 状态 | 影响 RFC |
|---|---|---|---|---|---|---|---|
| CONF-A-1 | 会签／quorum 的唯一落点与 approver 扩展通道 | `docs/rfcs/RFC-0004-workflow-bir-boundary.md:23,47-49,98`；`docs/rfcs/RFC-0014-user-finder-registry.md:96,138`；`patterns/registry/approval.yaml:291-294,361-363,441-442`；`docs/patterns/approval.md:152,216-232,292-314,320`；`theory/POEA.md:63`；`spec/07-conformance.md:50`；`spec/03-patterns.md:342` | RFC-0014:138「`cardinality: many` 的消费点 MUST 支持多候选人聚合（会签/或签 `quorum`）」／approval.yaml:361「Each step has exactly ONE approver… No parallel sign-off (会签)」 | duplicate-definition | 权威链上唯一现行法律是 spec/07:50（Level 3 整级 Unspecified）＋ spec/03:342 的单 approver legacy 形状 ⇒ 今日无落点；POEA.md:63 把会签写进「安全入库区」是 rank 5 材料越位，应改写；registry 机器稿与 docs/patterns 各写一套 quorum 候选，违反一份定义 ⇒ 候选只留 approval.md 一处并由 registry 指向它。同一行的第二叉：RFC-0014:96 主张 org_relative 只走 finder 单通道，approval.md:320 仍留 `kind: org_relative` 第三分支候选 ⇒ 与 quorum 同批收敛。是否升为 Level 3 候选属版本演进 ⇒ owner | 需 owner | 0004, 0014 |
| CONF-A-2 | RFC-0004 的 ActionRule 落点被裁决 8 抽空 | `RFC-0004:20,130`；`docs/rfcs/RFC-0020-action-contract.md:655-659`；`docs/planning/integrate-sc-mini/00-decision-rfc0020-review-2026-10-09.md` | RFC-0004:20「复用 ActionRule（`actions:`）+ Capability Registry（选 A）」／RFC-0020:657「本轮 actions 产生零 Domain Event，ActionRule 无事件源可订阅」 | ordering-conflict | 采后出且经 owner 裁决的 RFC-0020：RFC-0004 §2 选 A 的落点前提失效，`:130` 的 Pass 归属未决一并登记；收敛不是加编译分支，而是把「事件半边 RFC 的输入优先级」写进 RFC-0004 的待决表（内核第二、四条） | 已裁定 | 0004, 0020 |
| CONF-A-3 | bpf／approval 中间层的规范状态 | `RFC-0004:23,101`；`spec/07-conformance.md:30-31,50,66` | spec/07:66「- approval（BPF 中间层参数）」 | terminology-drift | 读了 spec/07:30-31（不得声称符合未定义能力）与 :50 ⇒ :66 只是 Level 3 候选清单里的 informative 条目，与 RFC-0004「不入库 bpf」同为「当前无落点」，两句不矛盾；建议给 :66 加「候选，非当前规范」限定语，避免再次被读成义务 | 不成立 | 0004 |
| CONF-A-4 | 默认呈现的物理载体 | `RFC-0011:56-71`；`theory/PRESENTATION.md:67-70`；`spec/03-patterns.md:273`；`spec/02-kernel.md:279` | PRESENTATION.md:69 BIR 行禁止「列组合、强调、布局、组件名」／spec/03:273「默认 PS **必须**经 normalized BIR 一致点，不得绕开 Expand 直接读 registry」 | boundary-overlap | rank 2 正文赢 rank 5：spec/03:273 即现行法律 ⇒ PRESENTATION.md §2 表加修订注（把禁令限定为「BIR 源文本」，与 spec/02:279 同口径）；RFC-0011-review 的 GAP-0011-4 提出「绕开 Expand」与正文相悖，本簇不采纳 | 已裁定 | 0011, 0010 |
| CONF-A-5 | 呈现优先级链两级 vs 三级 | `docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md:152`；`docs/rfcs/RFC-0011-presentation-spec-wiring.md:104-112`；`spec/03-patterns.md:275` | spec/03:275「**优先级链：** `user PS > pattern presentation_defaults > BIR hints`（与 RFC-0010 §6.3 接力）」 | boundary-overlap | 正文已同时收纳两稿并显式标为接力 ⇒ 两级是三级链的子集，两份报告互指不成立；真缺口是横向多 Pattern 同键合并无规则（GAP-0011-1），spec/03-pattern-composition.md:309,311-324 的 PAT-CONFLICT-001 只覆盖 endpoint 身份格 ⇒ 归缺口清单，不归冲突 | 不成立 | 0010, 0011 |
| CONF-A-6 | 页面 layout 归属同文两读 | `RFC-0011:37,278`；`RFC-0011:237`；`spec/03-patterns.md:277`；`theory/INTERACTION.md:637-649` | spec/03:277「页面级 layout…归 PS 管辖，与 Interaction Pattern 正交（详见 RFC-0011 §5）」 | terminology-drift | 正文把 RFC-0011 §5 当细则源，而 §5.5 判给「原子壳的容器族」⇒ 引用源与正文对立；采 spec/03:277，RFC-0011 §5.5 出勘误注，INTERACTION.md（rank 5）随动。纯文本收敛，零编译改动 | 已裁定 | 0011 |
| CONF-A-7 | `on_delete` 封闭集与 KERN-REL-02 | `RFC-0010:118-120`；`docs/rfcs/RFC-0005-relation-ownership-strength.md:165,232`；`spec/02-kernel.md:177,194-197,300`；`docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md:110,113,220`；`internal/diagnostic/codes.go:67`；`patterns/registry/lookup.yaml:29-31` | RFC-0010:118「on_delete ∈ {restrict, set_null, cascade, orphan}」，:119「违反触发 KERN-REL-02」 | duplicate-definition | rank 2 正文定四值闭集（restrict、set_null、cascade、reparent）且 lookup 边合法空间只有 restrict、set_null；:300 与 codes.go:67 只有 KERN-REL-001 ⇒ RFC-0010 §6.1 的 orphan 与 KERN-REL-02 双双作废；RFC-0013 §6.0 的 orphan≡set_null 归一可作收口稿，改文档不加校验分支 | 已裁定 | 0010, 0005, 0013 |
| CONF-A-8 | lookup 参数状态与 Expand 职责 | `RFC-0010:117,121,111-121`；`patterns/registry/lookup.yaml:65-82,84-92,226-228`；`docs/patterns/lookup.md:235` | lookup.yaml:228「optional_candidate_filter_predicate (now core via filter param, tier-1)」 | terminology-drift | registry 是已实施的 rank 4 事实 ⇒ RFC-0010 的「已升 proposed／SN-06 未来项」滞后，加注即可；Expand 职责上 spec/02:194-197 已把强度缺省定为 Kernel 规则，与 lookup.md:235「由 Kernel 统一处理」同侧 ⇒ RFC-0010 写进 Pattern Expand 的那半边作废 | 已裁定 | 0010 |
| CONF-A-9 | Enrichment 形状含 `discriminator` | `RFC-0010:129-134`；`spec/02-kernel.md:279,281` | spec/02:281「`Enrichment ::= { tables, fk_columns, display_fields, sentinels? }`」 | duplicate-definition | 正文闭集无 `discriminator` ⇒ 新位必须走 spec/02 修订（draft RFC 不能自领 Kernel 形状）；同批把 RFC-0010 的载体表述对齐 :279「不写入规范定义的 BIR 源文本」，消除 Enrichment 的两份定义 | 已裁定 | 0010 |
| CONF-A-10 | `path` 的本体：物理寻址符 vs 逻辑路径 | `docs/rfcs/RFC-0016-endpoint-identity-key.md:5,206-207,244,517,532,565,609,617-619,651,662`；`docs/rfcs/README.md:60-72` | RFC-0016:206-207「**`path` 是端点唯一可由调用方观测到的物理寻址符**」；:532「`Path` 语义是目标无关的**逻辑路径**」 | duplicate-definition | 同一 accepted RFC 内两种本体对 `invoices` 与 `/invoices` 判反（F2 实证 :609,617-619），且正文 :244,662 自称 draft 与文件头 :5 accepted 矛盾；rank 2 的 spec/03-pattern-composition.md:78-85 只给拼写示例、无归一化 MUST ⇒ 权威链无候选可胜，采哪种读法即决定是否新增 Kernel 条款（:651 自认需 Kernel 决策）→ owner | 需 owner | 0016, 0020, 0019 |
| CONF-A-11 | path/method 的真值源在 CapIR 还是 kind 派生 | `RFC-0016:259,264-271`；`spec/03-pattern-composition.md:69`；`RFC-0020:139,147-152,160-163`；`spec/05-actions-and-capabilities.md:79`；`spec/02-kernel.md:279` | RFC-0020:139「`label/position/dialog/overlay/method/path` 全部不进 BIR」 | boundary-overlap | 「不进 BIR」与「CapIR 携带 path」不是同一层（内核第三条 + spec/05:79 + spec/02:279 只禁上游泄漏）⇒ 裁定点是 rank 2 的 spec/03:69 已把 (resource, path) 定为身份键，path 必须在合并前存在；RFC-0020 §4.3 的 kind 派生只能作为 CapIR 填充方式，不得写成 path 的真值源，§4.4 派生兼容表述加注随动 | 已裁定 | 0016, 0020 |
| CONF-A-12 | export 投影产物是否参与 merge 身份格 | `RFC-0019-declared-service-export.md:276`；`spec/03-pattern-composition.md:160,166,309`；`RFC-0016` 全文（无投影侧条款） | RFC-0019:276「L4 **不为 service 生成路由**…export 路由由 import-export 投影」 | boundary-overlap | spec/03:166「每类 identity key 在合并结果中唯一」只约束 Pattern fragment 分格，投影新增 endpoint 是否同格无正文条款，:309 又把交互规则推给「未来经 RFC 裁决」⇒ 正文自留空白，补条款属规范落笔，与 CONF-A-10 同批交 owner | 需 owner | 0016, 0019 |
| CONF-A-13 | `CAP-*`／`ACT-*` 号位三分叉与死委托链 | `spec/05:138,153-159`；`spec/06-processing-and-diagnostics.md:94-102`；`RFC-0020:414,417-418,435-436,445,497-499`；`RFC-0019:136-137,349-350`；`internal/diagnostic/codes.go:443-444,483-488`；`internal/pass/contract.go:205-213` | spec/05:154「`CAP-002` \| error \| `usable_in` 不含当前环节」／codes.go:444 Meaning "two declared actions share one (entity, name)" | duplicate-definition | rank 2（spec/05 §5，且 spec/06:101 指定 05 为 `CAP-*`/`ACT-*` 唯一登记点）⇒ 号位语义以 spec/05 为准，RFC-0020 §10 未派发回正文即另定一套，构成第二份真值；可实测后果是 usable_in 半边无活码：contract.go:210-212 把「declared but usable_in lacks action_effect」委托给「CAP-002 / CAP-PROJ-001 链」，而 codes.go 的 CAP-002 已装另一语义、CAP-PROJ-001 无注册条目（仅 :483 注释）。重排号位属分配权 → owner | 需 owner | 0019, 0020, 0004 |
| CONF-A-14 | 诊断码分配权 | `docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md:1009,1013`；`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:1138,1141`（D-37）；同文件 `:1272-1279`（D-44） | ADR-0001:1013「其他任务不自行分配（…但**分配权仍在 S2a**）」 | ordering-conflict | owner 已直接改 `code-mapping.md` 并指定 PRES-048／PRES-023／PRES-070-073 ⇒ 程序权威已转移；ADR 属规划文档、不在 spec/README:34-38 权威链内 ⇒ ADR §11 该段加过期注，单点改指「owner 裁决 + code-mapping.md」。文本级，无编译改动 | 已裁定 | ADR-0001, 0011, 0020 |
| CONF-A-15 | ServiceCap 主存放 | `RFC-0019:99-105`；`docs/planning/integrate-sc-mini/00-decisions.md:75`；`RFC-0020:160-163` | 00-decisions.md:75「CapIR 新增 `ServiceCap`（放在 `EntityCapabilities.Services`）」 | ordering-conflict | RFC-0019 accepted 且明文「细化」该条，00-decisions 在权威链外，RFC-0020:160-163 亦声明 EntityCapabilities.Services 不新增 ⇒ 采应用级顶层 `Services`；00-decisions:75 加过期注并指向 RFC-0019 §3，禁止第三处复述 | 已裁定 | 0019, 0020 |
| CONF-A-16 | ServiceCap 契约字段集三口径 | `spec/05:60-73`；`RFC-0019:99`；`internal/capir/service.go:15-22`；`spec/05:3`；`spec/07-conformance.md:50` | spec/05:60-73 定义 params/returns/pure/async/idempotent/effects/usable_in/errors ／ RFC-0019:99 七元组 name/title/description/usable_in/inputs/outputs/errors | duplicate-definition | 同一概念三套字段口径违反一份定义；但 spec/05:3 表头「Future Level 3; no current Profile capability MUST」＋ spec/07:50 ⇒ 正文对当前 Level 无 MUST 力，RFC-0019 又挂「accepted 未吸收」⇒ 链上两候选都不生效；Profile 纳入与否审查者无权决定 → owner | 需 owner | 0019 |
| CONF-A-17 | `usable_in` 取值词汇与 CAP-021 判级 | `RFC-0019:129-134,136-137`；`spec/05:75,198`；`RFC-0020:497-499`；`internal/diagnostic/codes.go:488` | RFC-0019:129「本轮 `usable_in` 闭集 = `{action_effect}`」／spec/05:75「`UseSite ::= expression \| validation \| workflow_step \| entity_action \| agent_tool \| ...`」 | duplicate-definition | 最硬后果是同一写法一边合法一边 error：spec/05 的示例取值 :198 按 RFC-0019:131-134 判 CAP-021（codes.go:488 已实施）；RFC-0020:497-499 只裁「单值」未裁词表 ⇒ 需 owner 定 spec/05 §2.2 收为闭集还是保留开放 UseSite，并同步 CAP-021 与 CAP-002 的分工（与 CONF-A-13 同批） | 需 owner | 0019, 0020 |
| CONF-A-18 | `once` 语法的现行法律 | `RFC-0019:167-179,192-193,214`；`docs/planning/integrate-sc-mini/00-decision-rfc0018-0019-review-2026-10-05.md:45`；`templates/laravel/overlays/registry.yaml:35`；`docs/planning/integrate-sc-mini/reports/S5-B.md:101` | RFC-0019:214 拒绝表「引入第二种 once 语义，两种声明可互相矛盾」／registry.yaml:35 落地条目式 `once: true` + abi 通配 | duplicate-definition | owner 认可顶层 `once:` + 单层通配，交付事实却是 RFC 明文拒绝的条目式，且全库无 `app/Services/*.php` 通配命中；「代码是产物」在此不能反推设计（改任一侧都是契约变更）⇒ 通配是否作废须 owner，本簇不重开 2026-10-05 裁决 | 需 owner | 0019 |
| CONF-A-19 | export `scope.range.field` 合法集 | `RFC-0019:255-256`；`patterns/registry/import-export.yaml:72`；`internal/diagnostic/codes.go:488` | import-export.yaml:72「the field MUST be a host date/datetime field **or a managed timestamp**」 | duplicate-definition | RFC 的窄规则与 codes.go 的 CAP-019「scope.range.field not temporal」同侧 ⇒ registry 多出的 managed timestamp 是第二份真值，按内核第二条默认判错；收口优先改 registry 数据（删该分支或引用单一词表），确需该值则走 RFC-0019 勘误，不放宽校验分支 | 已裁定 | 0019 |
| CONF-A-20 | 出站重试／超时落哪一层 | `RFC-0019:74-75`；`patterns/registry/webhook.yaml:51-60,104-157,159-197`；`RFC-0020:610-613,653-659` | webhook.yaml:104-157 定义 delivery_strategy（max_retries、backoff、timeout_seconds）与 DLQ retention | boundary-overlap | 读三处原文后判定载体不同：webhook 是事件出站投递（Level 3 候选，spec/07:50）、`errors[].retryable` 是动作效果可重试性、RFC-0020:610-613 明标本轮无自动重试 ⇒ 非同一事实的两份真值；真缺口（action effect 无 timeout/重试声明位）留在 GAP 清单，不作冲突 | 不成立 | 0019, 0020 |
| CONF-A-21 | 「解析到人」词表与基数拼写 | `RFC-0014:138,166`；`docs/patterns/notification.md:113-126`；`docs/patterns/assignment.md:114-124`；`internal/pattern/approval.go:226-238` | notification.md:113-126 给出封闭收件人来源集（watchers、creator、owner、assignee、stakeholder:{code}、field:{name}）／assignment.md:120 `multiplicity` 取 single、multi | duplicate-definition | 「解析到人」两套词汇（开放 finder 词表 vs 封闭 recipients）＋基数两套词形（`cardinality: many` vs `multiplicity: multi`）违反一份定义 ⇒ 单一落点取 finder 词条登记，recipients 的 `field:{name}`／`role:*` 改为其引用；词形统一随 spec/03 §3.1 落笔批次定。现状硬编码两分支只作一次性封口，不新增策略分支（内核第四条） | 已裁定 | 0014 |
| CONF-A-22 | spec/03 §3.1 落点撞车与 `on:` 形状 | `RFC-0014:109,163`；`RFC-0013:78,171-190,221,222`；`spec/03-patterns.md:82`；`RFC-0020:246-247,290`；`spec/02-kernel.md:226` | RFC-0013:78「统一形状 `on: {kind: state\|transition\|action, name, entity?}`（采纳）」／RFC-0020:247「`on: [approve]` # 动作名」 | duplicate-definition | 两稿承诺在同一条正文新建同一节，而现 §3.1 标题是「实例良构性」（spec/03:82）⇒ 落笔批次撞车；`on:` 两形状互斥且 RFC-0013 §6.2 明令 MUST NOT 私造参数语法；两者均 draft／未纳入，正文无 `on` 条款 ⇒ 链上无现行法律，owner 排一批次统一节名与形状 | 需 owner | 0013, 0014, 0020 |
| CONF-A-23 | `precondition` kind 与 appendix-b G2 两份状态 | `RFC-0020:8,246,425-426`；`spec/02-kernel.md:222,226`；`spec/appendix-b-open-decisions.md:20,133`；`docs/rfcs/README.md:60-72` | spec/02:226「`precondition` / `postcondition` 待 Level 3」 | duplicate-definition | rank 2 闭集（required、unique、validation、invariant…）不含 precondition ⇒ RFC-0020 §6 的新增 kind 目前只是文档级事实，其头表自称收口 G2 而 appendix-b:20 仍 pending ＝ 同一状态两处相反真值；收敛 = 单批把 kind 与 `on` 写入 spec/02 §2.6，RFC 侧转 informative（spec/08 §4.2）。越位判定可裁，派发批次须 owner | 已裁定 | 0020, 0019 |
| CONF-A-24 | transition 上的 sync effect 是死声明 | `RFC-0020:559-565,589`；`docs/rfcs/RFC-0021-accumulating-effect.md:50,145-151`；`templates/laravel.v2/overlays/controller.php.jet:126-165`；`spec/05:129-134` | RFC-0021:50「v2 **transition** 路径…全程不执行任何 effects」 | ordering-conflict | spec/05:129-134 的 sync 语义 + RFC-0020 accepted ⇒ 声明侧合法、实现侧不执行 = 死声明；按内核第四条修既有模板/pass 分支（一次性），不给 transition 造特例词表；RFC-0020 §13 案例 1 与 GAP-0020-1 同批闭合 | 已裁定 | 0020, 0021 |
| CONF-A-25 | ownership 在六环中的归属（403 vs 422） | `RFC-0020:477,481`；`docs/rfcs/RFC-0020-revision-ownership-ring.md:14-26,51-74`；`templates/laravel.v2/overlays/action_controller.php.jet:196-201`；`docs/planning/integrate-sc-mini/reports/RB-02-diagnosis.md` | 修订件:26「同一条 §11 表格内，ownership 既属 403 的授权环，又属 422 的守卫环」 | duplicate-definition | 单一事实两处真值且实现已选一支（RB-02 实测 422）；HTTP 码是产品可观测语义（内核第一条），方案 A/B 在 RFC 文本内各自自洽 ⇒ 权威链无法判读，采 A 或 B 都会钉死负例 ⇒ owner；修订件 §7 已声明裁决前 RB-02 无法闭合 | 需 owner | 0020 |
| CONF-A-26 | 授权组合代数（∩ vs 单调 OR） | `RFC-0020:102`；`docs/rfcs/RFC-0001-*.md:62-72,114`；`spec/level-2-profile.md:15,18,93-101` | level-2-profile.md:100-101「Grant composition is monotone OR; deny, except, and revoke constructs are forbidden」 | duplicate-definition | rank 1 已给 effective = lifecycle_allows AND rbac_object_allows AND (ownership_grant OR rbac_wide_grant) ⇒ RFC-0020:102 的「rbac ∩ ownership」丢掉 `OR rbac_wide_grant` 逃生支，须改写为 Profile 形状；`∩ field-security` 落在 Profile:18 的 Level 2 排除清单之外，无现行力（是否升第四槽与 CONF-P-2 同问，权限簇已 escalate，本簇不重裁） | 已裁定 | 0020, 0001 |
| CONF-A-27 | 动作显示名的 i18n 落点 | `RFC-0020:139-140,391-393`；`docs/rfcs/RFC-0007-i18n-localization.md:257` | RFC-0007:257「`<viewID>.actions.<id>.label` **不产出**（D7：无稳定坐标则不造 key，不预留号位）」 | boundary-overlap | RFC-0020 把 label 判给 PS、RFC-0007 又拒绝为 PS 动作坐标产 key ⇒ 动作显示名当前无 i18n 落点（互推空白，非两份真值）；按内核第四条落点应是 PS 词汇 + 模板切片的数据改动，S6a 批次须同时给出动作 label 的稳定坐标；方向可裁，排期归 owner | 已裁定 | 0020, 0007 |
| CONF-A-28 | ADR 保留被后继 RFC 取代的口径 | `ADR-0001:1116,347-359,593,1157,120`；`docs/rfcs/RFC-0017-unit-conversion.md:298-300,635`；`spec/02-kernel.md:82`；`RFC-0020:202-204`；`00-decisions.md:26,127` | ADR-0001:1116「**`money` 类型使用 `int` 存储，以分为单位**」；:593「默认 5 个全开；catalog 实体只开 list」 | duplicate-definition | rank 2 正文赢规划文档：money 以该币种最小货币单位存（spec/02:82 已按 RFC-0017 修订，与 CONF-T-1/T-28 同向，不重裁）、catalog 实体 5 动词全开（RFC-0020:202 有 owner 2026-10-09 裁决且 00-decisions:127 已改）、D-mig-7 号位已由 RFC-0017:635 认领 ⇒ ADR 三处出过期注；ADR:120 与 00-decisions:26 的 D-expr 是同一决策两份文本，择一保留、另一改指针 | 已裁定 | ADR-0001, 0017, 0020 |
| CONF-A-29 | ADR 悬空引用与待决清单过期 | `ADR-0001:557,1368,1552,1282,1286,631,1463`；`RFC-0016:517,576-595`；`docs/rfcs/RFC-0018-*.md:8`；`docs/rfcs/RFC-0022-*.md:95`；`gap.md:180-185,514` | ADR-0001:1463「GAP-002 保持 open，**含 #1 trait 缺失 + #2 表达位 + 读侧过滤**」／gap.md:182「✅ **已关闭**（2026-10-18，代码复核）」 | ordering-conflict | ADR 两处引用「§8.6 的判据」而 ADR 全文无 §8.6（§8 起于 :557），判据正文在 RFC-0016 §8.7:576-595 ⇒ 悬空锚点；Q5 已由 RFC-0018（accepted）收口、Q9 已由 RFC-0022 落点定、GAP-002 已由 gap.md 关闭 ⇒ 待决清单三处过期。全部加注／改指针，零编译改动 | 已裁定 | ADR-0001, 0016, 0018, 0022 |
| CONF-A-30 | 交互参数形态与 PRES／PAT 码域并存 | `RFC-0011:161-167,251`；`patterns/registry/crud.yaml:126-131`；`patterns/interaction/conditional-reveal.yaml:5-6,51,84-95`；`theory/INTERACTION.md:164`；`DECISION-JOURNAL.md:1141` | conditional-reveal.yaml:5「See docs/patterns/INTERACTION.md §9.1 for the complete taxonomy」（该文件不存在，`ls docs/patterns/` 已证） | duplicate-definition | 同一绑定语义两套形态（`binding: <BIR constraint>` vs `interaction_params.condition` 字符串）⇒ 采 RFC-0011 形状、registry 侧改数据；owner 已在 D-37:1141 明写「本轮不改 conditional-reveal.yaml」，故只登记滞后，不重开；悬空指针与码域并存（PAT-004/005/006 vs PRES-013/024/015）须随 S6a 批次 1 归一 | 已裁定 | 0011, 0007 |
| CONF-A-31 | 多源态同名动作被封死 vs 按动作名派生路由与动作词表 | `patterns/registry/lifecycle.yaml:82`；`RFC-0020:150,466-469,492-493`；`RFC-0016:467`；`RFC-0013:178`；`docs/patterns/approval.md:292-314` | lifecycle.yaml:82「same action name may appear on multiple edges only when 'from' is identical and guards are complementary (until guard RFC: PAT-CONFLICT)」 | boundary-overlap | 路由只按 action 名派生（RFC-0020:150）而 registry 封死多源态同名 ⇒ 「一个业务动作多个入口」（draft 与 pending 同走 `submit`）无合法表达，禁令又自称等一份尚未起草的 guard RFC；另一半是词表真值源分歧（RFC-0016:467 从全部 endpoint 的 actions 汇入 vs RFC-0013:178 以宿主 lifecycle 词汇表为解析域）⇒ 收敛优先改数据（放开边唯一性 + 以 guard 作并集判据，词表单点取 lifecycle），不新增编译分支。guard RFC 缺位与新语义须 owner 排期 → owner | 需 owner | 0020, 0016, 0013, 0014 |
| CONF-A-32 | 实现真相的权威来源排序 | `ADR-0001:11,14-16`；`docs/rfcs/RFC-0011-presentation-spec-wiring.md:19`；`docs/rfcs/README.md:42`；`spec/08-versioning-and-evolution.md:98` | RFC-0011:19「**实现真相仍以 ADR-0001 / 00-decisions.md 为准**」 | ordering-conflict | rank 2 侧已有唯一表述：`docs/rfcs/README.md:42` 与 spec/08:98 规定同一条 MUST 最终以 `spec/` 为现行法律，ADR:11 亦自述「不修改 spec/ 正文」⇒ RFC-0011 的让渡句作废，改为「历史决策出处看 ADR，现行法律看 spec/」。纯加注，零编译改动 | 已裁定 | 0011, ADR-0001 |
| CONF-A-33 | 条目短码命名空间混用 | `ADR-0001:8,1112,1157`；`docs/rfcs/RFC-0021-accumulating-effect.md:61`；`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:1378`（D-27 引用形式） | RFC-0021:61 只能写成「ADR D5」并附 `:1171-1194` 行号区间才能定位条目 | terminology-drift | 同文件内两套短码（§13 的 `D-mig-N` 与来源表的 人审裁决 D1–D9）⇒ 引用方必须靠行号消歧，违反一份定义；改文本即可（ADR 给 人审短码加 `V/D-human-` 前缀或在 §0 建映射表），不涉编译 | 已裁定 | ADR-0001, 0021 |
| CONF-A-34 | PS 是否为「Lower 之后的 overlay」 | `ADR-0001:774-788`（决策句在 :784）；`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md:1377`（D-25 登记不裁）；`docs/planning/integrate-sc-mini/00-decisions.md:175-181`；`internal/compile/compile.go:348`；`spec/03-patterns.md:273` | ADR:784「**PS 不再作为 Lower 之后的 overlay。**」／D-25:1377「owner 裁『登记不裁』⇒ ⛔ 不改文档、⛔ 不改实现」 | ordering-conflict | 决策与实现相反且 owner 已就地冻结改动 ⇒ 审查者既不能改文档也不能改实现；但 spec/03-patterns.md:273 的单向投影链只约束 registry→Expand→merge，未裁 L4 wire 的位置，故权威链给不出第三答案 → owner（D-25 已写明重开条件与 golden 影响面）。与 CONF-A-4 不同层：A-4 裁的是默认值载体，本条裁的是 pass 顺序 | 需 owner | ADR-0001, 0011 |
| CONF-A-35 | ADR 的 pending 登记义务漏登 field-security 维度 | `ADR-0001:973,1541-1543`；`patterns/registry/field-security.yaml:60-74,253-255`；`docs/patterns/field-security.md:7`；`spec/level-2-profile.md:18` | field-security.md:7「`writable_by`/`mask`/`exportable`/`searchable`/`storage`/`when`/`profiles` 维度仍未投影」 | boundary-overlap | ADR:973 自设「未迁移能力显式 pending」为登记义务，而 :1541-1543 只落 `ReadableBy`＋`Mask` 两轴 ⇒ 其余六轴处于「registry 可声明、文档说未投影、ADR 未登记 pending」的三不管态；且 Profile:18 把 field-security 整体排除在 Level 2 之外 ⇒ 现行义务本不成立，缺的是登记。裁定为 ADR 补 pending 行（改文本）；分组轴（`profiles`）归谁仍与权限簇同问 | 已裁定 | ADR-0001, 0002 |
| CONF-A-36 | approval 的两项让渡没有接收方 | `patterns/registry/approval.yaml:435-436,437-438`；`spec/03-patterns.md:222`；`docs/patterns/pattern-review-2026-08-25.md:148`；`docs/patterns/approval.md:385`；`docs/patterns/stakeholder.md:180`；`docs/rfcs/RFC-0014:166` | approval.yaml:436「reserved for future integration with timing pattern」（`patterns/registry/` 下无 timing／sla 词条，实测目录清单 28 个文件） | ordering-conflict | 「步超时升级」推给不存在的 timing Pattern，「委派/代理」推给 assignment 扩展，而 assignment／notification 侧只声明 proposed 共用词表（RFC-0014:166）⇒ 两项高频审批语义两头无落点；spec/03:222 的 `sla-escalation` 仍是 Unspecified 候选且已从 registry 移除（pattern-review:148）。收口须先在 registry 建词条或改让渡指向，属跨 Pattern 归属裁决 → owner | 需 owner | 0004, 0014 |

## 2. 逐份报告核查账目

`claims` 列为该报告 front matter 的 `cross_cutting_claims` 条数；「成立」= 回原文核实行号且确为同一事实的两份真值或同一空白的互指；「不成立」列给出对应 CONF 编号。

| 报告 | claims | 成立 | 不成立 | escalations | 主要归入的 CONF 编号 |
|---|---|---|---|---|---|
| RFC-0004-review.md | 6 | 5 | 1（CONF-A-3：spec/07:66 是候选注，非反证） | 4 | A-1、A-2、A-13、A-36 |
| RFC-0014-review.md | 5 | 5 | 0 | 3 | A-1、A-21、A-22、A-36 |
| RFC-0016-review.md | 5 | 5 | 0 | 3 | A-10、A-11、A-12、A-31 |
| RFC-0019-review.md | 7 | 5 | 2（同归 CONF-A-20） | 4 | A-13、A-15、A-16、A-17、A-18、A-19 |
| RFC-0020-review.md | 7 | 7 | 0 | 3 | A-22、A-23、A-24、A-25、A-26、A-27 |
| RFC-0010-review.md | 6 | 5 | 1（CONF-A-5：两级是三级链子集） | 3 | A-4、A-7、A-8、A-9 |
| RFC-0011-review.md | 5 | 4 | 1（CONF-A-5 反向同判） | 4 | A-4、A-6、A-30、A-32 |
| ADR-0001-review.md | 12 | 12 | 0 | 6 | A-14、A-28、A-29、A-32、A-33、A-34、A-35 |
| 合计 | 53 | 48 | 5 | 30 | 36 个冲突项 |

30 条 `owner_escalations` 的处置：**12 条已被本轮裁定吸收**（其答案就在 rank 1／2 文本里，见 CONF-A-2/4/6/7/8/9/14/15/19/27/32/35）；**18 条仍开放并归入 12 条需 owner 冲突项**（CONF-A-1/10/12/13/16/17/18/22/25/31/34/36）。其中 RFC-0010-review 的「多跳展示列归属」与 RFC-0011-review 的「角色／多端呈现轴缺位」不是两份真值之争，而是正文空白，按 BRIEF §6 留在各自缺口清单，不计入冲突项。

## 3. 取证补注（行号不可从表面直读处）

- 权威链实测取自 `spec/README.md:30-41`，RFC 状态与落点台账取自 `docs/rfcs/README.md:26-40,60-72`：本簇 8 份报告涉及的 accepted 件为 0016／0019／0020，draft 件为 0004／0014／0013，0010 为「draft（X5）／scope-bounded（X6）」；台账对 0016 记「双源，待收口」、对 0019/0020 记「accepted 未吸收」。这三条决定了 CONF-A-10/13/16/17 无法在文档层裁定。
- `spec/05-actions-and-capabilities.md:3` 的文件级状态声明（「Future Level 3; no current Profile capability MUST」）在 CONF-A-13/16/17 中是关键：spec/05 正文虽是 Normative 章节，但对当前 Level 不产生符合性义务，故与 RFC-0019/0020 的冲突不能靠「正文赢」直接了断。
- `spec/06-processing-and-diagnostics.md:94-102` 的命名空间表把 `CAP-*`／`ACT-*` 指向 `05-actions-and-capabilities.md`（:101），据此认定 spec/05 §5 是这两族的唯一码位登记点——这是 CONF-A-13 判 RFC-0020 侧越位的依据，而非审查者自创规则。
- CONF-A-13 的「无活码」结论有三处交叉证据：`internal/diagnostic/codes.go:443-444`（CAP-001/002 实际语义）、`:483`（CAP-PROJ-001 只出现在注释里）、`internal/pass/contract.go:210-212`（明文「intentionally not re-implemented here」并委托给该链）。`CAP-PROJ-001` 在 `spec/05:157` 已登记（info）、`conformance/level-3/quote-to-cash/manifest.yaml:168` 有期望，缺的只是 Go 侧条目——这点必须与「spec 未注册」区分开。另 `spec/05:230` 把「Projection Degradation 诊断」写成条件级 MUST（「一旦引入 Capability」），因此该缺项不是永远无力的 Level 3 远景，而是 capability 入 Profile 当天的硬阻塞。
- `docs/rfcs/RFC-0005-relation-ownership-strength.md:186-195` 的载体门控表（lookup 只允许 restrict、set_null，违反报 `KERN-REL-001`）与 `spec/02-kernel.md:194-197,300` 同形，故 CONF-A-7 的错侧只有 RFC-0010；RFC-0005 的 `:165` 三值枚举是**缺 `reparent` 的滞后面**，不是相反口径。
- CONF-A-19 依赖 `internal/diagnostic/codes.go:488` 的 CAP-019 释义（"scope.range.field not temporal"）确认实现与 RFC-0019 同侧，否则 registry 的 managed timestamp 有可能是已裁事实。
- CONF-A-26 的裁定只用 `spec/level-2-profile.md:93-101` 与 `:15,18` 两处；:18 把 field-security、org-scope、sharing、permission propagation 明列 Level 2 之外，因此「field-security 写面」作为 AND 项无现行力。这与权限簇 CONF-P-2（是否新增第四槽）不是同一问题，故未重裁。
- CONF-A-31 的禁令原文在 `patterns/registry/lifecycle.yaml` 的 `requires` 段第 8 行位置（文件 :82），句尾自带 "until guard RFC: PAT-CONFLICT"，即 registry 自己承认等待一份尚未起草的 RFC；`spec/03-pattern-composition.md:309` 同向印证「必须使用未来经 RFC 裁决的显式交互规则」。
- CONF-A-4/CONF-A-6 只依 `spec/03-patterns.md:273,275,277` 三行；同文件 :271 的键集（default_list_columns、default_form_fields、default_emphasis、default_groups）与 RFC-0011 §3.5 允许集合一致，说明冲突集中在「载体与 layout 归属」，不在键名。
- CONF-A-30 的悬空指针经 `ls docs/patterns/` 复核：目录内无 `INTERACTION.md`；`conditional-reveal.yaml:6` 的 kind 枚举注释为 reveal/hide/editable，与 RFC-0011 的 disable/reveal/hide/require/confirm 五值闭集不同。

## 4. 三条判为不成立的原委

- CONF-A-3：`spec/07-conformance.md:66` 出现在 Level 3 候选清单内，而 :50 已声明 Level 3 整级 Unspecified、:30-31 禁止声称符合未定义能力；因此它不构成对 RFC-0004「不入库 bpf」的反证，只是同一空白的另一种排版。建议加限定语而非裁定。
- CONF-A-5：`spec/03-patterns.md:275` 已把两级表述写成三级链并注明与 RFC-0010 §6.3 接力，故 0010 与 0011 两份报告的互指是子集关系而非二义真值；真正的空白（横向多 Pattern 同键合并）不属于冲突，应留在缺口清单里由 owner 排规范补条款。
- CONF-A-20：三份文本描述的是不同事实面（事件投递策略 / 动作效果可重试性 / 本轮无自动重试），把它们并列成「重试有两份真值」是用词膨胀。建议两份报告改述为「action effect 侧缺声明位」。

## 5. 需 owner 的十二条：为何审查者不能自决

1. CONF-A-1 会签落点：现行链上唯一答案是无落点（spec/07:50）；升不升 Level 3 候选属规范版本演进，且要同时改写 registry、pattern 文档与 POEA 三份材料。
2. CONF-A-10 path 本体：accepted RFC 内两种读法互斥且实现已按其中一种产出（F2），选哪种即决定是否新增 Kernel 归一化条款——RFC :651 自认需 Kernel 决策。
3. CONF-A-12 投影端点入格：正文自留空白（spec/03-pattern-composition.md:309），补条款是规范落笔权限。
4. CONF-A-13 码位分叉：号位重排由 owner 独占（见 CONF-A-14），审查者只能证实「usable_in 半边无活码」这一后果。
5. CONF-A-16 ServiceCap 字段集：spec/05 无当前 MUST 力、RFC 未吸收，两条候选都不生效；Profile 纳入与否不在审查权限内（spec/README:40-41）。
6. CONF-A-17 usable_in 词表：涉及把 spec/05 示例取值判为编译错误的合法性，且要与 CAP-021／CAP-002 分工一起定。
7. CONF-A-18 once 语法：已交付事实与 owner 2026-10-05 认可相反，判任一侧作废都是契约变更；本簇不重开裁决，只登记二义。
8. CONF-A-22 §3.1 落笔撞车 + `on:` 形状：两份 draft 承诺新建同一节，形状互斥，且现行正文无 `on` 条款可援引。
9. CONF-A-25 ownership 环归属：HTTP 语义的产品可观测后果已由 RB-02 实测固化，A/B 皆自洽，只有 owner 能承担钉死负例的代价。
10. CONF-A-31 多源态同名动作：放开边唯一性依赖尚未起草的 guard RFC；不放开则该域「一个动作多入口」永久无法表达。
11. CONF-A-34 PS 在管线中的位置：owner 已裁「登记不裁」并冻结文档与实现两侧（D-25:1377），审查者无权单方面把 ADR:784 判为作废或判为实现违约。
12. CONF-A-36 approval 两项让渡：接收方（timing Pattern、assignment 委派扩展）在 registry 里都还不存在，归属与新建词条的责任方只能由 owner 指定。

**补记 2026-10-18 第二轮（需 owner 由 12 条增至 13 条）**

13. CONF-A-38 ownership 组/集合属主（`target: Group`）：`ownership.yaml:36-44` 允许并给了 Group 谓词、`:78-79` 又 `excluded: group_or_queue_owner` 自相矛盾，本体 §11/§4.1 无析取槽、13 个 conformance 场景无一含组属主 ⇒ 「声明得出、跑不通、零诊断」。方向（把未执行 target 纳入 declared-but-unexecuted 探针 + 谓词形状归 RFC-0013:201）可判，但组主体开槽触及权限簇 CONF-P-2/P-4（第四合取槽、deny/到期排期，已 escalate），且入 spec/05 属阶段 B 吸收批 → 归一与批次派发只能 owner。

## 6. 审查者口径漂移（建议加注，不改写他人报告）

- `RFC-0004-review.md:33` 与被审文件的行号引用存在 ±2 漂移：`docs/rfcs/RFC-0004-workflow-bir-boundary.md` 实测 131 行（`wc -l`），报告引的 `:135` 越界，对应论断实在 `:132`；`:120/:129` 实在 `:122/:130`。结论不受影响，建议加「行号按 131 行版校准」。
- `RFC-0004-review.md:14` 引 `patterns/registry/approval.yaml:441-442` 正确，但正文把 `:435-438` 当作「委派/超时」同一条目：实测 `:435-436` 是 step_timeout_and_escalation、`:437-438` 才是 delegation_and_substitution。
- `RFC-0016-review.md:18` 引 RFC-0016 `:207`，实在 `:206-207`（跨行句）；同报告引 `spec/03-pattern-composition.md:162`，实在 `:160`。其余行号复核一致。
- `RFC-0010-review.md:39` 引 `theory/PRESENTATION.md:222`，实在 `:223`（`kind: list | form` 行）；引 `schemas/presentation.spec.schema.yaml:85,104,484-509` 均属实，但 `includes:` 键本身在 `:182`，`:484-509` 是其 `include_entry` 属性段。
- `RFC-0019-review.md:70` 的 D6 表述「降级链终点 CAP-PROJ-001 未注册」需精确化：该码在 `spec/05:157` 已登记（info）、`conformance/level-3/quote-to-cash/manifest.yaml:168` 有期望，缺的是 `internal/diagnostic/codes.go` 的条目（仅在 `:483` 注释出现）。结论（无活码可抛）不变，判据层级从「规范未注册」降为「实现未注册」，与 CONF-A-13 的定级方式相关。
- `RFC-0019-review.md`（范围项）引 RFC-0019 `:257-258` 表述 range.field，实在 `:255-256`。
- `RFC-0014-review.md:23` 的 `this_rfc_says: §6.2 L158-161` 属 RFC-0014 自身小节（联合形状），而 `with:` 字段填 `spec/03-patterns.md`，两处不同源；建议加注「对照的是 spec §6 示例 :342 的 legacy 形状」，以免汇总轮误读为 spec 行号。
- `RFC-0011-review.md` 的 owner_escalation 问「§3.1 默认经 normalized BIR 是 owner 已裁还是草案主张」：该问题已可关闭——`spec/03-patterns.md:273` 是 Normative 正文，非草案主张；相应地其 GAP-0011-4 的「绕开 Expand」收敛方向与正文冲突，本簇不予采纳（见 CONF-A-4）。
- `RFC-0010-review.md` 与 `RFC-0011-review.md` 互指优先级链越界：两份都应以 `spec/03-patterns.md:275` 为准（见 CONF-A-5），建议各加一行「两级/三级之争由正文收纳，非冲突」。
- `RFC-0020-review.md:34` 与 `RFC-0004-review.md:34` 引 `spec/05:158-159`／`:159` 的 ACT-001/002 行号复核一致，本簇予以确认，供跨簇对齐引用。
- `ADR-0001-review.md:28-29` 自证的 RFC-0017 行号漂移（相对 ADR 现状 `:1562-1567`／`:1112`）经本簇复核成立，无需再校。
- 与本簇结论**不一致**的一处：`RFC-0010-review.md:13-14` 把 RFC-0005:165 也列为「多套真值」的一方。复核后 RFC-0005 的 lookup 合法空间（restrict、set_null）与 `spec/02-kernel.md:194-197`、`patterns/registry/lookup.yaml:29-31` 同向，只是枚举缺 `reparent` 半边 ⇒ 它是**滞后面**而非**错侧**；建议该报告区分两类口径，否则 CONF-A-7 的裁定会被读成「RFC-0005 也要改校验」。
- 与 `RFC-0019-review.md` 的投产结论一致但层级需分清：该报告同时引 `spec/05 §7`（:225-229 五行 Unspecified，capability 族全部 Level 3）与 `spec/07:50`（Level 3 整级 Unspecified）作依据，本簇按 spec/README:34-38 只承认后者为裁定依据，前者是章节自述。
- `ADR-0001-review.md` 的 6 条 escalation 中有 2 条本轮已可回答：「ADR 是 7 份 accepted RFC 的引用出处，是否补一条收口令」→ CONF-A-32 已裁定（README:42 与 spec/08:98 就是该条收口令，只需引用）；「GAP-002 读侧表达位登记在哪」→ 仍开放（与 CONF-A-29 的过期清单同批，但表达位本身需 owner 指定闭集词条）。其余 4 条维持原 escalation，不与本簇冲突。

**补记 2026-10-18 第二轮 · 口径漂移（两份伴随文档报告 vs 本簇 §1 原文，不改 §1，仅登记）**

- **状态过期（非判读分歧）**：本簇 §1 CONF-A-25（`:57`）与被引 `RFC-0020-review.md:12`、`OWNER-DECISIONS.md:187-190` 均把 ownership 环归属读作「未裁决、A/B 二选一、RB-02 实测 422、引 `templates/laravel.v2/overlays/action_controller.php.jet:196-201`」。第二轮 `RFC-0020-revision-ownership-ring-review.md` 读作「已裁 A、`b18c741` 落地 403、唯本体未回写」。`git show b18c741 --stat` 实测：改实现/conformance/report 三层、场景 500_ring5→500_ring1、message 明写「owner 裁决采纳方案 A」；且 `templates/laravel.v2/**` 已由 `37c2d2b` 更名（CONF-A-25 所引路径已过期）。⇒ 本簇不据此改写 CONF-A-25，另立 CONF-A-37 承接「已裁未回写」，并把 §1 CONF-A-25 的「需 owner」注记为「方向层已由 b18c741 满足、残落点转 A-37」。
- **一处证据稍过头（已在 CONF-A-39 行内校正）**：`RFC-0021-decision-brief-review.md` §4 GAP-0021DB-01 称材料对 RFC §9 拒绝方案「D/E/G 零字复述」；实测 `:87` 复述了 G（CEL），D/E 确为零。⇒ 边界两项（Declared Service／ledger 承载）缺失成立、blocking 结论不变，仅 G 的措辞需从「零字复述」降为「一句带过」。
- **对象不同、不构成漂移**：`RFC-0021-decision-brief-review.md` 六维（D1 2/D2 4/D3 2/D4 2/D5 3/D6 2）与 `RFC-0021-review.md:60`（D1 2/D2 4/D3 2/D4 2/D5 4/D6 3）分数不同**系对象不同**（前者评决策材料、后者评规范正文），两份报告各自 front matter 已声明，不登记为审查者互斥。
- **新增行号漂移（CONF-A-40 附带）**：`RFC-0021-decision-brief.md:41` 与 `RFC-0021-decision-brief-review.md:34/:118` 均以 `internal/diagnostic/codes.go:357` 作 CAP-006 文案出处（报告注明「基线」）；实测当前工作树该条目在 **`:448`**（`{Code: "CAP-006", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "effects are claimed for an action that is neither a declared command n…`），`:350-360` 区段是 Status 注释与 PRES-033/034。⇒ 挂载闭集依据本身成立（文案语义与 §14:346 一致），只是引用行号指向旧基线；建议两份材料加注「按现树 :448 校准」，与 §6 第一轮对 `RFC-0004-review.md` 的 ±2 漂移处置方式一致（只加注、不改他人报告）。
- **跨簇未重裁**：第二轮报告引用的 CONF-A-26（∩ vs 单调 OR）、CONF-T-44（Q8 已查清 vs 待查证）、CONF-T-41/T-15（重放/effects 撞名）、CONF-P-4（deny/例外/到期排期）均已由对应簇裁定或 escalate，本文件按 BRIEF §6 不重开，只在 §8.4 登记去向。

## 7. 本簇生产可用性判定

**动作／集成（0004·0014·0016·0019·0020）**：单实体 CRUD × search 的结构动词与派生路由可用（`spec/03-pattern-composition.md:69-85` 的合并代数已落地）；**不宜作为投产依据**，卡在：

1. **能力声明层三份字段口径 + 校验链断裂**（CONF-A-13/16/17/19/20/23）：usable_in 的「声明了但不含 action_effect」半边在 Go 侧无活码，实现自己注释掉了委托（`contract.go:210-212`）——即内核第二条禁止的「静默退化为实现自己决定」。
2. **端点身份键的第二分量本体未收口**（CONF-A-10/11/12/31）：path 的两种读法决定 F2 类拼写是否撞键，嵌套子资源与投影端点在现键下无合法表达，动作名唯一性禁令又切断多源态动作。
3. **授权判定环与组合代数在 Profile 之下有两份真值**（CONF-A-25/26）：越权返回 403 还是 422 未定，且 RFC 的合取式与 `level-2-profile.md:96,100-101` 的单调 OR 不同形，负例一旦入 conformance 就锁死现状。（**补记 2026-10-18 第二轮**：A/B 之「未定」已由 owner 裁 A 并经 `b18c741` 落地为 403，见 CONF-A-37；本条残存的真值冲突已转为「本体未回写」而非「码未定」，组合代数的 ∩/OR 之问仍开放，归 CONF-A-26/CONF-P-2。）

**流程／审批（0004·0014）**：包络式 approval（线性步骤、单 approver、条件路由）可投产；会签／或签／代理／金额分级路由全部无规范落点（CONF-A-1），且 `patterns/registry/approval.yaml:296-299` 自称 INFORMATIVE ONLY 却携带硬禁令——按内核第四条，这一步的修复应是 registry 与 pattern 文档的词汇收敛，而不是给编译器加并行汇聚分支。

**呈现（0010·0011）**：默认路径可用（`spec/03-patterns.md:271-279` 已把键集、层级、优先级链、layout 归属定为正文），冲突集中在载体表述与码域并存（CONF-A-4/5/6/30），均为加注／改数据级；多 Pattern 横向合并与动作 label 的 i18n 坐标是真缺口（CONF-A-27），不阻塞单 Pattern 场景。

**底座决策（ADR-0001）**：作为工程决策记录仍可用，但其正文至少保留七处已被 accepted RFC、owner 裁决或代码事实取代的口径（CONF-A-14/28/29/33/34/35 与 §13 的 D-mig 条目），并含两处指向不存在小节的悬空锚点（ADR:1368/1552 引「§8.6」）。判定：任何以 ADR 正文为准的投产检查都会与 spec 冲突；现行排序必须就地写成「ADR 记历史决策，现行法律看 spec/ 与 `docs/rfcs/README.md` 台账」（CONF-A-32 已裁定）。

**建议收敛顺序（只依四条内核与权威链，不含实施成本估算）**：21 条已裁定项分四组推进——① 纯加注／改指针 13 条（CONF-A-2/4/6/8/9/14/15/28/29/30/32/33/35），零风险且不需要任何批次授权；② 改数据或 spec 正文 6 条（CONF-A-7/11/19/21/23/26），按内核第四条优先落 registry 与 spec，不加编译分支；③ 改模板／pass 既有分支 1 条（CONF-A-24，transition 执行 effects）；④ 需新批次设计 1 条（CONF-A-27，动作 label 的稳定坐标）。其余 12 条需 owner 项一次性交板，其中 CONF-A-13（码位分叉与死委托链）影响面最广——它同时决定 0019 的引用侧校验、0020 的 ACT 族重定义与 0004 的旁路诊断落点；CONF-A-10（path 本体）次之，因为 0016/0019/0020 三份件的端点条款都锚在它上面。

## 8. 补记 2026-10-18 第二轮（两份伴随文档报告 · 逐条回原文取证）

本节只**追加**新编号 CONF-A-37…40，未重排 §1 既有 1–36；§1 各行结论一律保留，其口径变化在本节与 §6 补记中登记，不改写 §1 原文。取证基准：`git show b18c741 --stat`、`docs/rfcs/RFC-0020-action-contract.md`、`docs/rfcs/RFC-0020-revision-ownership-ring.md`、`docs/rfcs/RFC-0021-decision-brief.md`、`docs/rfcs/RFC-0021-accumulating-effect.md`、`docs/rfcs/README.md`、`spec/03-patterns.md` §3.2.1、`spec/level-2-profile.md`、`spec/05-actions-and-capabilities.md`、`spec/appendix-b-open-decisions.md`、`patterns/registry/{ownership,crud,assignment,rbac,audit-log}.yaml`、`conformance/extensions/actions.x6/scenarios/`。

### 8.1 冲突表（第二轮新增）

| ID | 主题 | 涉及文件与行号 | 各方口径（一句原话） | 类型 | 四条内核下的收敛方向 | 状态 | 影响 RFC | 来源 |
|---|---|---|---|---|---|---|---|---|
| CONF-A-37 | 方案 A 已落地实现／conformance，本体 §11/§4.1/F2 未回写 ⇒ ownership 环归属三份互斥真值 | `docs/rfcs/RFC-0020-action-contract.md:104,477,481`（§2 F2:39 同口径）；commit `b18c741`（2026-10-11，stat：改 `templates/laravel.v2/overlays/action_controller.php.jet`＋`internal/render/v2/actiongate.go`＋`git mv` 场景 500_ring5_guard_failed_ownership→500_ring1_authorization_denied_ownership＋RB-ring-A-report.md，**未含**任一 docs/rfcs／spec）；`conformance/.../500_ring1_authorization_denied_ownership.yaml:1-2`（「ownership-ring decision A」403）；`docs/rfcs/RFC-0020-revision-ownership-ring.md:3`（「提案（待 owner 裁决）」）、`:7-8`（承诺「裁决通过后再落勘误节」）、`:51-58`（方案 A）；`docs/rfcs/README.md:70`（台账「accepted 未吸收」，无环决策注记）、`:88,96`（伴随文档须以勘误节落回正文）；`spec/05:225-229` 全 Unspecified 且 grep `authorization_denied/guard_failed/ownership` 零命中；本体 grep「勘误」零命中；§14 派发表 :622-630 七行无 §11 环表一行 | 本体 :477「…∩ ownership…→403」与 :481「结构化守卫（terminal/ownership）→422」并存；实现/场景已是「仅 ring 1 · 403」；修订件 A/B 未选且自称待裁决 ⇒ 三份真值、权威链第 2 层（spec/05）空缺 | duplicate-definition | 方向**已由 b18c741 落地**（非重开 A/B）：本体一次性改写 §11 ring1/ring5 两行＋§4.1 guards 行＋F2，同批把修订件 :3 状态改为「已裁 A／已落地 b18c741／以本体 §11 为准」，README:70 加注记——纯改文本（`docs/rfcs/README.md:42`＋`spec/08 §4.2` 即收口令，同 CONF-A-32）；本体入 spec/05 属阶段 B 吸收批 → 派发归 owner（同 CONF-A-23）。⛔ 不新增 Index 单列行（伴随文档不单列是已裁，DECISION-JOURNAL D-12） | 已裁定 | 0020（含其修订件） | GAP-0020R-1／0020R 交叉声明#1/#8/#9 |
| CONF-A-38 | ownership 组/集合属主 `target: Group`：声明位存在、执行缺位、零诊断；属主谓词形状与动作名空间两处真值 | `patterns/registry/ownership.yaml:36-44`（`target: User\|Group`，Group 谓词 `CurrentSubject in group_members(owner_field)`）、`:58-59`（predicate_user/predicate_group）、`:78-79`（**excluded: group_or_queue_owner** 自相矛盾）、`:24`（默认动作 `[read,update,delete]`）；本体 §11:477 ring1 无析取槽、§4.1:104 guards 只两族标量；`docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md:201`（`field == current_user ∨ current_user ∈ field`）；`patterns/registry/crud.yaml:101`（`[list,create,get,update,delete]`）vs 本体 §4.1:98 kind 闭集 8 值含 `list/get`（权限侧折叠 list/get→read）；`conformance/.../scenarios/` 13 项无一含组属主；`patterns/registry/assignment.yaml:6-7`（proposal-draft/unspecified）、`audit-log.yaml:6-7`（同） | 修订件 :54 断言 ring 1 承载 ownership「完整两半」，实际身份半边仅 User 标量等值；registry 一处允许 Group target、另一处 excluded 关掉 ⇒ 声明得出、跑不通、不报错 | duplicate-definition | 内核二默认判错，先改数据/词汇表：① 把未执行的 `target: Group` 纳入既有 declared-but-unexecuted 探针（一条清单条目，非编译新分支，内核四）；② 属主谓词形状一词归 RFC-0013:201 统一形状并进 ownership registry；③ 勘误节加一行 `read ≡ {list, get}` 映射声明（GAP-0020R-5）；组主体开槽与 D-06/D-07（sharing×group）同题，归一批次派发 → owner | 需 owner | 0020（修订件）, 0013, 0005, 0009 | GAP-0020R-2／GAP-0020R-3／0020R 交叉声明#5/#7 |
| CONF-A-39 | 决策材料把目标定成「RC-02 翻绿」，累计能力边界／替代落点整维缺失且无缺项理由 | `docs/rfcs/RFC-0021-decision-brief.md:5`（「供 owner 一次阅读裁决 §13 的 8 个开放问题」）、`:18-19`（「验收目标只有一条硬要求：RC-02 从红翻绿」）、`:52`（「收益为零」）、`:71,73`（「此场景不成立」「不会出事」）、`:86-98`（Q3 只 {add}、:93 把 sub 等同退款）、`:101-118`（Q4 只问 lockForUpdate）；grep `ledger`/`服务`/`Expression`/`registry`/`扇出`/`行级`/`逐行`/`collection` 全 0；8 处「登记」（:77,97,133,167,177,204,217,220）无一指向能力边界；`docs/rfcs/RFC-0021-accumulating-effect.md §9 :239/:240`（拒绝方案 D 手写 Declared Service、E ledger on_transition）——材料对 D/E 零复述（**唯 G CEL 于 :87 复述一次，故原报告「D/E/G 零字复述」对 G 稍过头**，边界两项 D/E 成立）；`docs/patterns/ledger.md:191`（SO 行已开票量归 ledger 数量账）；`docs/examples/led-erp-full/capability-matrix.md`（out-of-model registry 纪律，材料未用作落点） | 材料只覆盖 RC-02 一条路径（D1=2），行级扇出/减法/累计上限/非变迁触发四类高频需求既未选、未登记、无缺项理由；ledger 边界在材料内不可见 | boundary-overlap | 内核二：材料补一节「边界选项与不列为决策项的理由」，把 §9 D/E/G 拒绝理由转成 owner 可判对照，并追加「已知不可表达清单」（GAP-0021DB-02）——纯改文本，不动已裁（D-27/D-31 不重开）。accumulate↔ledger 划界表本身属类型簇 CONF-T-14/T-41（D-16），本条只裁材料侧缺维 | 已裁定 | 0021（及其决策材料）, 0003, 0018 | GAP-0021DB-01/02／0021DB 交叉声明#3/#4 |
| CONF-A-40 | CAP-006 挂载闭集三分叉：材料 :41/:47 vs RFC §7:201 vs §14:346（Q1 已裁收窄未回写 §7） | `docs/rfcs/RFC-0021-decision-brief.md:41`（挂载闭集依据 = `internal/diagnostic/codes.go:357` CAP-006 文案，command 落 accumulate 报 CAP-006）、`:47`；`docs/rfcs/RFC-0021-accumulating-effect.md:201`（§7 违规表「落在既非 command 又非派生 transition → CAP-006（复用）」＝command 视为合法宿主，不报）、`:346`（§14 裁决表 Q1＝只开 transition，「command 落 accumulate → CAP-006」）；`spec/06:94-102` §5.3 指定 CAP-* 唯一登记点为 spec/05；`spec/05:225-229` 仍 Unspecified、grep `accumulate` spec/ 零命中 | 同一 CAP-006 现两义：§7 把 command 当合法挂载（不报），§14/材料把 command 判非法（报）；收窄只见于 §14，未回写 §7，且闭集结论停在 Go 码表文案、spec/ 零收录 | duplicate-definition | 依 owner 2026-10-15 补裁（§14/D-27）裁定 §14 为准、§7:201 出勘误改写（command 落 accumulate → CAP-006）——纯文本；CAP-006 文案属诊断说明、非语言法律，闭集结论须回填 spec/05+spec/02（GAP-0021DB-05），spec/05 吸收批次派发 → owner（同 CONF-A-13） | 已裁定 | 0021（材料＋正文）, 0020 | 0021DB 交叉声明#1/#5 |

### 8.2 两份报告 §2 核查账目（逐份 claims/escalations）

| 报告 | claims | 成立·已核实（归 CONF） | 被既有 CONF 吸收 | 跨簇移交·不重裁 | escalations（去向） |
|---|---|---|---|---|---|
| RFC-0020-revision-ownership-ring-review.md | 10 | 3（#1→A-37、#7→A-38、#8→A-37/A-23；blocking GAP-0020R-1/R-2 均成立） | #2（∩ vs 单调 OR）→ CONF-A-26 已裁；#10（待裁决 vs 已落地）→ 口径漂移，非新冲突 | #3（RFC-0001 OR 源）→ CONF-P-1/P-2；#4（RFC-0002/0009 槽位）→ CONF-P-4；#5（RFC-0013 谓词形状）→ 并 A-38；#6（RFC-0005 一词两指）→ CONF-P/CONF-T 术语簇 | 3（E1→D-01/D-05、E2→D-06、E3→D-27） |
| RFC-0021-decision-brief-review.md | 6 | 2（#1→A-40、#3→A-39；blocking GAP-0021DB-01/R-02 均成立） | #5（spec/06 §5.3 落点）→ CONF-A-13 已登记 CAP 命名空间 | #2（Q8 已查清 vs §2 待查证）→ CONF-T-44 已判纯勘误（类型簇）；#4（重放两义）→ CONF-T-41 同批（类型簇）；#6（伴随文档定位 draft 未决 vs README:88 已定稿）→ README 自身即并存，登记不裁 | 4（E1/E2→D-16、E3→D-29 新、E4→CONF-T-41/44 材料侧新证） |

### 8.3 逐条取证补注（关键行号回原文核实）

- **CONF-A-37**：`git show b18c741 --stat` 实测改动四文件全在实现/conformance/report 层，**无一落入 docs/rfcs／spec**；本体 §11:477（`…∩ ownership…` 403）、:481（`结构化守卫（terminal/ownership）` 422）、§4.1:104（`terminal_state_deny / ownership_deny` 两族）、F2:39 四处 ownership 文本经复读**一字未改**；`grep 勘误 docs/rfcs/RFC-0020-action-contract.md` 零命中；修订件 :3 仍「提案（待 owner 裁决）」、:7-8 仍承诺「裁决通过后再落勘误节」。⇒ 「owner 已裁并落地、但规范文本零回写」为**事实**（非判读），blocking GAP-0020R-1 **成立**。README:70 台账仍只写「accepted 未吸收」、§14 派发表七行无环表行 ⇒ 权威链第 2 层（spec/05）空缺，三份真值。采信顺位：Level Profile（`spec/level-2-profile.md:93-101`）＞ spec/ 正文（`spec/05:225-229` Unspecified，无法律）＞ accepted 本体（已被 b18c741 落地实现取代），故**不能**据本体 §11 判实现错，反过来须以已裁 A 回写本体。
- **CONF-A-38**：`ownership.yaml:36-44` 确将 `target` 允许 `Group` 并给 `predicate_group`（:59），而 `:78-79` `excluded: group_or_queue_owner` —— 同一 registry **自相矛盾**；本体 §4.1:104/F2:39 只两族标量守卫、§11:477 无析取槽；`conformance/extensions/actions.x6/scenarios/` 实测 13 项，`ls` 无组属主场景；`assignment.yaml:6-7`、`audit-log.yaml:6-7` 均 `proposal-draft/unspecified`（转办/留痕无现行载体）。⇒ blocking GAP-0020R-2「声明得出、跑不通、零诊断」**成立**。⚠️ 报告把执行缺位系于 `internal/tir/endpoint.go:259-263`、`internal/lower/lower.go:512-540`（KERN-017 探针清单）、闸门模板标量比较等**实现层**证据，本台账只在文档/registry/conformance 层复核，未独立复跑代码，采信其 `evidence_confidence: high` 之文档级部分；「target: Group 无消费者」的文档侧依据以 ownership.yaml:78-79 excluded + 13 场景无组属主 + 本体无析取槽 三点已足。
- **CONF-A-39**：`RFC-0021-decision-brief.md:18-19` 确将目标钉成「RC-02 从红翻绿」；grep `ledger|服务|Expression|registry|扇出|行级|逐行|collection` 八词全 0（已实测），故四类边界替代落点在材料内不可见 **成立**；8 处「登记」全在 :77/97/133/167/177/204/217/220，无一指向能力边界 **成立**。唯 **校正一处**：报告称 §9 替代方案「D/E/G 零字复述」，实测 `:87` 复述了方案 G（「§9 拒绝方案 G…理由为过度设计」），故 G 非零字复述；但真正承载「ledger 边界／服务落点」的 D（Declared Service）与 E（ledger on_transition）在材料内 grep 均 0 ⇒ 核心 blocking 结论（能力边界整维缺失、无缺项理由）不受影响，已在 CONF-A-39 行注记该漂移。
- **CONF-A-40**：`RFC-0021-accumulating-effect.md §7:201` 原文「落在既非 command 又非派生 transition → CAP-006（复用）」= 把 command 当合法挂载；`§14:346` 裁决表「只开 transition…command 落 accumulate → CAP-006」；材料 `:41/:47` 与 §14 同侧。⇒ §7 未随 §14 收窄、CAP-006 现两义 **成立**。`spec/06:94-102` §5.3 明确 CAP-* 登记点为 spec/05，`grep accumulate spec/` 零命中（已实测）⇒ 闭集法律未入 spec，与 CONF-A-13 同批。**行号补正**：材料 `:41` 所引 `internal/diagnostic/codes.go:357` 在现树不是 CAP-006（该区段是 Status 注释与 PRES-033/034），CAP-006 实测在 **`:448`**，`Meaning` 文案语义与 §14:346 一致 ⇒ 依据成立、引用行号过期，已登记 §6 补记。

### 8.4 跨簇移交（不重裁，仅登记去向）

- CONF-A-38 的「组主体开槽」与 CONF-A-37/#2 的「ring 1 合取 vs 单调 OR」触及权限簇 **CONF-P-2**（第四合取槽，已 escalate）与 **CONF-P-4**（deny/例外/收回/到期排期）——本文件不重裁，转 `OWNER-DECISIONS.md` D-06/D-07。
- CONF-A-39 的 accumulate↔ledger 划界、CONF-A-40 的 Q8 事实漂移属类型簇 **CONF-T-14/T-41/T-44** 已定范围——本文件只裁材料侧缺维与 CAP-006 挂载闭集，划界表本体归 `OWNER-DECISIONS.md` D-16。
- 「重放」两义（材料＝客户端重试 vs ledger.md:134-135＝余额重放/Repost）已由类型簇 CONF-T-41/CONF-T-15 认领，本文件不重复登记。

### 8.5 与既有报告口径的对齐（详见 §6 补记）

`RFC-0020-review.md`、CONF-A-25（本文件 §1）、`OWNER-DECISIONS.md` D-28 把 ownership 环归属读作**未裁决（A/B 二选一、RB-02 实测 422）**；第二轮 `RFC-0020-revision-ownership-ring-review.md` 读作**已裁 A 且 b18c741 已落地 403、唯本体未回写**。二者并非判读分歧而是**状态过期**：b18c741（2026-10-11）与场景改名（500_ring5→500_ring1）为反证一手事实。⇒ CONF-A-25 的「需 owner」在**方向层已被 b18c741 满足**，其未闭合部分（本体未回写）转为新冲突 CONF-A-37（已裁定方向 + spec/05 派发待 owner）。此漂移登记于 §6，不改 §1 CONF-A-25 原文；采信顺位 Level Profile → spec/ 正文 → 被纳入的 accepted RFC，b18c741 属实现层不高于 RFC 本体，故仍须以「回写本体」而非「判实现错」收口。

## 9. 补记 · 终检归口 2026-10-18（第三轮：`CONCLUSION-CHECK.md` 判定的漏网项 #7）

**触发**：`CONCLUSION-CHECK.md §2` 主题表第 7 行「生命周期钉子命名与形状」判 **漏网**，理由（§2-#7 原文）：「`CONF-T-12` 在 `OWNER-DECISIONS.md`／`INDEX.md`／另两簇全文 0 命中，钉子主题的合并账目缺一份证据」。本轮取证**证实该指控成立**，并给它补上动作侧的落点行。
**纪律**：只**追加** CONF-A-41，§1 的 1–36 与 §8 的 37–40 原文一律保留、不重排；未修改任何 RFC / spec / registry / pattern / 单份审查报告 / `CONCLUSION-CHECK.md`。
**取证基准（本轮亲自复读）**：`docs/rfcs/RFC-0013-unified-cross-pattern-vocabulary.md:168-190`、`docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md:152`、`patterns/registry/lifecycle.yaml:29-51`、`patterns/registry/ledger.yaml:81-82,130-141,199-201,364,439`、`docs/patterns/ledger.md:150,164,190,225-226`、`patterns/registry/snapshot.yaml:26-27,404,412` 与 `docs/patterns/snapshot.md:36,167`、`docs/patterns/schema-prep-open-questions.md:194`（D12，该文件头 `:1-3` 自标「Working notes（非规范）」）、`docs/patterns/README.md:79,82`、`spec/03-patterns.md`（388 行，`grep on_state|on_transition|lifecycle_pin|钉子` **零命中**，已实测）、`spec/level-2-profile.md`（无钉子条款）、`spec/README.md:32-41`。

### 9.1 新增冲突行（沿用 §1／§8 表式与 CONF-A 编号）

| ID | 主题 | 涉及文件与行号 | 各方口径（一句原话） | 类型 | 四条内核下的收敛方向 | 状态 | 影响 RFC | 来源 |
|---|---|---|---|---|---|---|---|---|
| CONF-A-41 | 生命周期钉子的**名称与形状**在动作·Pattern 侧的第二份真值：`on_state` vs `on_transition`、纯引用 vs 携带 `events[]` 载荷（承接 `CONF-T-12` 的钉子半边，与 CONF-A-22 并案） | `docs/rfcs/RFC-0013-…:168-176`（`lifecycle_pin ::= {kind: state\|transition\|action, name, entity?}`）、`:178`（「`name` MUST 在…`states` / `transitions[].name` / `transitions[].action` 可解析，否则 `PAT-003`」）、`:179`（「钉子是**纯引用**：不携带条件、不携带副作用」）、`:185`（ledger → `on_transition`，kind `transition`）、`:190`（「MUST NOT 私造参数语法」）；`docs/rfcs/RFC-0003-…:152`（「可选与 lifecycle `on_state` 钉过账（交互，非本 RFC 锁死语法）」）；`patterns/registry/lifecycle.yaml:29-51`（transition item `required: [from, to, action]`，**无 `name`**）；`patterns/registry/ledger.yaml:81-82`＋`:130-141`＋`:439`（`on_transition` 带 `events[]`，未知事件报 `…unknown_on_transition_event`）；`docs/patterns/ledger.md:150,164,190`；`docs/patterns/schema-prep-open-questions.md:194`（**D12「过账钉子锁形状」已增参 `on_transition: {kind: transition, name, entity?, events[]}`，并关闭原 `lifecycle_on_state_post_syntax` Unspecified**）；`docs/patterns/README.md:82`（ledger 可执行集含「`on_transition` 钉子 ＋ events 词汇（PAT-002/003）」）；对照：`patterns/registry/snapshot.yaml:26-27,404,412` 与 `docs/patterns/snapshot.md:36,167`、`docs/patterns/README.md:79` 用的是 `on_state: {kind: state, name}`；`spec/03-patterns.md`／`spec/level-2-profile.md` 均无钉子条款 | RFC-0013:179「钉子是纯引用：不携带条件、不携带副作用」↔ D12／`ledger.yaml:81-82` 已把 `events[]` 写进钉子载荷 ↔ `RFC-0003:152` 仍写作 `on_state`；而 snapshot 的 `on_state` 是 `kind: state` 的**另一枚钉子**，与 ledger 的 `kind: transition` 属两种 kind，不构成同名冲突 | terminology-drift | 拆三问分别处置：① **解析之问**（`kind: transition` 恒不可解析，因 `lifecycle.yaml:29-51` 无 `name`）已由 CONF-P-15 事实层裁毕、二选一归 D-13，本行不重裁；② **名称之问**（`RFC-0003:152` 的 `on_state` vs 已采纳的 `on_transition`）方向可判且属改文本级——`RFC-0003:152` 自注「交互，非本 RFC 锁死语法」，故它不是与 RFC-0013 对立的两份真值，而是一处**未随 D12 回写的旧名**，采 CONF-T-12 的「一处改指 `on_transition`」；③ **载荷之问**（纯引用 vs `events[]`）现行链无法律 ⇒ 随 D-13 交 owner，本行只补一条成本证据：pattern 层（rank 4/5，非规范）**已单方面采纳带载荷那一侧**（D12 ＋ `docs/patterns/README.md:82` 的可执行集），故 owner 若选 A（纯引用）需改 `ledger.yaml` 现有 events 形状，选 B 则需给变迁加 `name` 并扩 Kernel 词汇。⛔ 不新增 Kernel 条款、不在本簇代裁 | 需 owner | 0003, 0004, 0013, 0020, 0021 | `CONCLUSION-CHECK.md §2` 主题表 #7／`§3-#7`／`§5-8` ＋ 类型簇 `CONF-T-12`（`CONFLICTS-types.md:33`）＋ 本簇 CONF-A-22（`:58`）＋ `0003-review.md:53`、`0013-review.md:81-88` |

### 9.2 权威顺序逐 rank 采信（名称与载荷两问）

1. **rank 1 Level Profile：无钉子条款**（`spec/level-2-profile.md` 通读，仅 `:75-79` 的 L2-LIFE-001 定「变迁由 `(from, action)` 寻址」这一事实，被 CONF-P-15 引用）⇒ 对名称与形状**不立法**。
2. **rank 2 `spec/` 正文：零命中**（`spec/03-patterns.md` 388 行无 `on_state`/`on_transition`/`lifecycle_pin`/钉子；`spec/05-actions-and-capabilities.md:229` 的 ActionRule 形状仍 Unspecified）⇒ 现行链上**没有钉子词汇的法律**，任何一处「MUST」都来自 draft 或 pattern 文档。
3. **rank 3**：`RFC-0013` 为 **draft**（`docs/rfcs/README.md:44-49` 的「RFC 决策」档），`RFC-0003` 同为 draft ⇒ 依 `spec/README.md:40-41` 二者均不得增加现行符合性要求，**互证不能定向**。
4. **rank 4/5**：`patterns/registry/{lifecycle,ledger,snapshot}.yaml`、`docs/patterns/{ledger,snapshot,README}.md`、`schema-prep-open-questions.md`（其 `:1-3` 自标 Working notes 非规范）——**已事实上收敛到 `on_transition`＋`events[]`**，但只作成本与既成事实证据，不作法律依据。
⇒ **名称之问采 rank 4/5 的既成侧（`on_transition`）为方向、但不构成现行 MUST；载荷之问只能 owner 在 D-13 的 A/B 里二选一**。这与 D-13 现有推荐（A：`(from, action)` 寻址＋纯引用，载荷走 Pattern 自身参数）**不矛盾**——本行只是把「pattern 层已按 B 的半边落地」这一新事实交到 owner 面前，不重开 A/B。

### 9.3 与既有行／他簇的分工（防重复计数）

- **CONF-A-22**（`:58`，RFC-0020 `on: [approve]` 裸名列表 vs 钉子形状）：本行不覆盖它，两者是「同一形状缺位的两种表现」，合并轮同归 D-13，只计一次。
- **CONF-P-15／P-16**（权限簇，解析目标不存在／纯引用 vs 携带载荷）：方向性裁定仍在那两行，本行不重裁，只补 pattern 层既成事实与 `RFC-0003:152` 旧名证据。
- **CONF-T-12（类型簇）**的两个半边分处归口：**名称半边 → 本行 CONF-A-41 → D-13**；**账本桶字段类型半边 → 留 CONF-T-12，归 `OWNER-DECISIONS.md` D-02 的来源列（证据级补引，不新开 owner 问题）**。
- `CONCLUSION-CHECK §3-#7` 把 `docs/patterns/ledger.md:87-90` 的 `type: decimal` 判为「错侧」——**本簇取证不支持该定性，予以驳回（降为加注级）**：`ledger.md:80` 自注该蓝本「informative；**不**改 Q2C」，`ledger.yaml:480` 自注「Informative inventory host fragment. Not part of quote-to-cash model」；`spec/02-kernel.md:83` 明载 `decimal` 为 **Specified** 类型，`docs/rfcs/RFC-0017-unit-conversion.md:481-485` 更写明「`decimal` 不查 `units` 表……若该字段实际无单位（如百分比、系数），**应保持 `decimal`**」，`RFC-0003:86` 亦声明「**不**引入 Kernel 新类型」。⇒ 按 rank 2 正文，informative 蓝本用 `decimal` 合法，缺陷是**未登记它与 `units` 表的关系**（正是 CONF-T-12 原写的两个可选动作之一：「改 `quantity`，**或显式登记与 `units` 表的交互 defer**」）。故本项落 `CONF-T-12` 既有 `verified` 判定内的**加注级**处置，不升为 owner 事项，也不判任何一份文档错侧。

### 9.4 计数核对（本簇第三轮）

- 冲突行 41：§1 的 36 ＋ §8 的 4 ＋ §9 的 1。状态分布：已裁定 24 ＋ 需 owner 14 ＝ verified **38**，另 rejected 3，合计 **41**。
- claims／escalations 复核面**不变**（69 条 claims、37 条 escalations）：CONF-A-41 不来自任何新报告的 claim，而来自 `CONCLUSION-CHECK.md §2` 主题表与类型簇 CONF-T-12 的跨簇缺口，故不重复计入取证账。
- 驳回 1 条：`CONCLUSION-CHECK §3-#7` 对 `type: decimal` 的「错侧」定性（理由见 §9.3）。
- 三簇合计：冲突 **115**（27＋47＋41）、verified **92**（25＋29＋38）、rejected **7**（2＋2＋3）、需 owner **42**（12＋16＋14），详见 `INDEX.md §5`。

<!-- conflict-review-isolated: 本台账只对本簇 8 份报告的交叠声明负责；跨簇裁定以 spec/README.md:30-41 为唯一准绳，不修改他人报告。§8 为 2026-10-18 补记第二轮，仅追加 CONF-A-37…40；§9 为 2026-10-18 终检归口补记，仅追加 CONF-A-41，未重排 1–40；§9.4 的三簇合计已由复核轮改为重算值 115／92 -->

<!-- verified-aggregates: verify-g3 2026-10-18 -->
