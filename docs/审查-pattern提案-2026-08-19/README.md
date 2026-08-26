# Pattern 提案语义完整性审查（2026-08-19）— 索引与执行清单

## 文件索引

| 文件 | 内容 |
|---|---|
| [主报告.md](主报告.md) | 总评、21 个 pattern 评级总表、8 条系统性发现（S1–S8）、分族详评、优先级行动清单 |
| [分报告/01-结构族.md](分报告/01-结构族.md) | crud / master-detail / lookup / tree |
| [分报告/02-流程族.md](分报告/02-流程族.md) | lifecycle / approval |
| [分报告/03-权限族A.md](分报告/03-权限族A.md) | ownership / rbac / org-scope / sharing |
| [分报告/04-权限族B.md](分报告/04-权限族B.md) | stakeholder / permission-propagation / field-security |
| [分报告/05-协作数据族.md](分报告/05-协作数据族.md) | audit-log / assignment / sequence / snapshot |
| [分报告/06-数据族.md](分报告/06-数据族.md) | document-flow / import-export / ledger / multi-company |

## 执行清单（勾选进度）

依据主报告 §6，按优先级排列；完成后勾选并在对应 pattern 文档 / RFC 中落地。

### P0（结构性/纪律级，修改代价小）

- [x] lifecycle×approval 分叉缝：显式 `bypass_to` + 提交动作绑定判据 + 唯一性措辞消歧（主报告 S1）
  - 落地（2026-08-20，流程族 commit 1c8a90d，2026-08-26 核验补记）：approval.md `entry_action` 自动识别判据（唯一一条 `to == pending_state ∧ from != pending_state` 边，否则 PAT-002）+ `bypass_to: {state, action}`（方案 a，零魔法）+ `when` 省略 ≡ 恒真；lifecycle.md 唯一性措辞消歧为「action 边内非空；同名 action 多条边须 from 相同且守卫互补（守卫 RFC 前 PAT-CONFLICT）」+ `terminal` 终态标记及默认 denied
- [x] 「Expand 可提议」MAY 措辞改确定性规则（audit-log / assignment，主报告 S3）
  - 落地（2026-08-20，协作+数据族）：approval/assignment 同挂 audit-log → MUST 合并动作事件；audit-log 新增 `merge_approval_events`（默认 true，显式 false 关闭）；两侧 registry composition 改 `specified_deterministic`
- [x] lookup 正文剔除 Laravel/HTTP 实现泄漏（分报告 01 §3.2-1）
  - 落地（2026-08-20，结构族 commit 451923e，2026-08-26 核验补记）：正文无 Laravel/HTTP/422/Rule:: 残留；正文收窄为静态可投影语义（sentinel 不可删 / display 不可改意图），状态码与实现归 Target
- [x] 权限谓词子集横切 RFC 立项 → [RFC-0012](../../rfcs/RFC-0012-permission-predicate-subset.md)（`draft`，待 review → accepted）

### P1（补位即可用）

- [x] 统一 Kernel OnDelete 封闭集 → [RFC-0013](../../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md) §6.0（`draft`）
- [x] 统一角色词表跨 pattern 校验 → [RFC-0013](../../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md) §6.1（`draft`）
- [x] 统一 lifecycle「钉子」参数形状 → [RFC-0013](../../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md) §6.2（`draft`）
- [x] 静态诊断批量补位：reset×mask 一致性、传导图无环、L3-P↔L3-C 全局断言、FLS 引用禁令、match_on 唯一性、events×lifecycle、allocate_on 幂等、多 snapshot 实例交集（主报告 S4，共七条以上）
  - 进展（2026-08-20，权限族B）：传导图无环 / L3-P↔L3-C 全局断言 / FLS computed 引用禁令三条已落 pattern 文档 + registry（permission-propagation.md、field-security.md）；机器 Validate 已落第一波（见备注）
  - 进展（2026-08-20，协作+数据族）：reset×mask 日期粒度（PAT-002）/ events 含 state_change×无 lifecycle（PAT-003）/ allocate_on 至多分配一次幂等守卫 / 多 snapshot 实例字段交集（PAT-CONFLICT-001）四条已落 sequence.md、audit-log.md、snapshot.md + registry
  - 进展（2026-08-25，数据族）：match_on 唯一性（PAT-002）/ ledger event_matrix 三条形状校验（软事件 on_hand≡0、transfer 双边对称、声明桶非零向量，I1 改运行时口径）/ multi-company check_company 一致性（PAT-CONFLICT-001）已落 import-export.md、ledger.md、multi-company.md + registry（D7/D11/D16）；机器 Validate 已落第一波（见备注）
- [x] approval L2 增补：`user_field` 路由、`recall`、`when` 缺省恒真、`empty_candidates`、`reject_to`（分报告 02）
  - 落地（2026-08-20，流程族 commit 1c8a90d，2026-08-26 核验补记）：`approver` 判别联合 `{kind: role|user_field}`（org_relative 留 L3）、`recall` 动作族（仅 running Run 可撤回）、`when` 省略≡恒真、`reject_to: initiator|previous_step`、`auto_pass`/`empty_candidates` 封闭枚举、`invalidate_on_edit`、quorum 第四模式 `ordered`、notification 自动提议（与 audit-log 对等）、×assignment 待办划界均已落 approval.md + registry
- [x] org-scope 核心改 scope 封闭枚举 + `include_subtree` 闭包钉死（分报告 03）
  - 落地（2026-08-20，权限族 commit defb6a3，2026-08-26 核验补记）：`scope` 五档封闭枚举（self/own_department/department_and_below/…，对齐国内五档），谓词由 Expand 按枚举生成禁自由表达式；`include_subtree` 升核心、闭包语义钉死谓词侧 + 编译契约（MUST 闭包表 join，无闭包表拒绝编译）；RFC-0012 谓词子集与 compileScope 契约接入
- [x] sequence `gap_tolerance` 合规位；multi-company 共享粒度决议；import-export dry-run/引用解析 MUST 面（分报告 05/06）
  - 进展（2026-08-20，协作+数据族）：`gap_tolerance ∈ {gaps_allowed, strict_no_gap}` 已落 sequence.md + registry（机制留 Target）；财年/时区/取消号/序列选择键入 Unspecified。
  - 进展（2026-08-25，数据族）：multi-company 共享粒度决议（本版实体级，记录级混合 Unspecified）+ `data_crossing` 枚举化 `cross_partition` + 全维 AND/禁空 + check_company 已落 multi-company.md + registry；import-export dry-run 预检、错误报告落盘、引用解析 MUST（match_on/lookup code_field）、sync_scope 静态谓词、match_on 唯一性已落 import-export.md + registry（D7–D10、D16）
- [x] 裁决 RFC-0009 共享表形状矛盾并修 §6.1「两型 MUST」表述（分报告 03）
  - 落地（2026-08-20，权限族 commit defb6a3，2026-08-26 核验补记）：§6.1 已裁决——共享表钉死**指针表形态**（`record_id`/`record_type`/`shared_with`/`shared_by`，宿主字段反规范化归 RFC-0010 X5）；「两型 MUST」改为「两型区分的是分享行如何产生：owner-based 核心 MUST / criteria-based 扩展子形态（SF-22 沉重代价收窄）」

### P2（表达面扩展）

- [x] 主体集 `{user, org, group}` + 退化码 `{owner, assignee}` → [RFC-0013](../../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md) §6.3（`draft`；四处 pattern 文档同步待 RFC accepted 后执行）
  - 进展（2026-08-20，权限族B）：stakeholder / permission-propagation 两处已按 RFC-0013 draft 口径同步（group 主体、assignee 约定码）；ownership 亦已先行同步
- [x] permission-propagation 多源列表化、子→父只读；stakeholder `edge_override`；crud 系统字段/查询面挂点；master-detail `reparentable`；tree move_node；snapshot `line_set`/`captures`；document-flow `allow_rederive`/`source_gate`；audit-log `fields`/`retention`/`view` 事件
  - 进展（2026-08-20，权限族B）：propagation 多源列表化 + 子→父只读 + via 可空语义、stakeholder `edge_override`（岗位默认 grant + 边级收紧）已落两份 pattern 文档 + registry
  - 进展（2026-08-20，协作+数据族）：snapshot `line_set`（行集封闭，默认 frozen）+ `captures`（标量拉取升 proposal，汇率用例）、audit-log `fields`（字段过滤）/ `retention`（保留期包络）/ `view`、`restore` 预留事件、assignment `auto_assign` 触发面 + `requires_assigned_before` 必派校验已落四份 pattern 文档 + registry
  - 进展（2026-08-25，数据族）：document-flow `allow_rederive`（默认 once）+ `source_gate`（RFC-0013 §6.2 state 钉子）+ 映射三档收死 same_name + 派生实例 initial state 已落 document-flow.md + registry（D1–D4）
  - 进展（2026-08-26 核验补记）：crud `query_intents`（sortable/searchable/page_size，proposed）+ 系统字段归属 Unspecified、master-detail `reparentable`（默认 false 对标 SF）与 `on_delete: reparent` 词汇区分、tree `move_node` 动作意图（含迁入不得指向子孙校验）已于结构族 commit 451923e 落地
- [x] Target 义务键族（render_touches 扩展）+ conformance 求值口径声明（主报告 S5）
  - 进展（2026-08-20，协作+数据族）：先行落地两个义务键——`freeze_behaviors: [audit_append_only]`（audit-log）与 `freeze_behaviors: [snapshot_atomic]`（snapshot）；field-security overlay 保存校验契约同型。
  - 收口（2026-08-26）：pattern-field-authoring.md 新增 §7.2「义务键族 freeze_behaviors 规范化」——义务键=Target MUST 契约投影（BIR 正确不表达事务，合规 Target 不得呈现中间态）；命名约定 `<语义域>_<义务形态>`；封闭键族登记表四键（audit_append_only / snapshot_atomic / snapshot_artifact_immutable / update_denied_while_pending），新增须双处登记禁私造；conformance 求值口径通则（golden 涉 Target 策略自由度 MUST 声明口径、不同口径不混跑、断言对象=终态等价）；§7 示例同步 approval 现行 render_touches
- [x] 「策略参数必须显式、编译器不填默认业务策略」升格为结构族写作通则（分报告 01）
  - 落地（2026-08-26）：pattern-field-authoring.md §2 Params 面纪律增「策略参数必须显式」通则——业务策略自由度 MUST 建模者显式选择，缺参报 PAT-002/003 而非静默默认；技术默认不受约束；先例 tree/master-detail/sequence 点名

## 备注

- **清单状态（2026-08-26）：执行清单全部勾选完毕。** 六族 pattern 改进 + P0/P1/P2 全部落地；其中 2026-08-26 批次为收口——逐项核验 2026-08-20 各族 commit 已实际落地的条目补记勾选（S1 分叉缝、lookup 泄漏、approval L2、org-scope、RFC-0009、crud/master-detail/tree 表达面），并新落两项横切（义务键族规范化 §7.2、策略参数显式写作通则）。剩余开放面只有两类：RFC-0012/0013/0006 等 draft 待用户 review → accepted（accepted 后按各自 §7 Spec Impact 同步）；机器 Validate 第一波已落（2026-08，validation-only expander 机制）：8 个 pattern（sequence/audit-log/snapshot/permission-propagation/ledger/multi-company/import-export/document-flow）注册进 DefaultRegistry 只跑静态断言、不投影能力面；field-security 补 computed 引用禁令；bir/validate.go 新增文档级跨实体校验（document-flow from/preserve 同名承接/source_gate、传导图无环、check_company 分区一致性）。审查静态断言至此全部机器化，余项：能力投影（validation-only → 展开）、import-export match_on 唯一性（BIR 约束为 CEL 无结构化唯一性声明，需 schema 先行）、propagation L3-P↔L3-C 全局互斥断言、snapshot 多实例交集（同名唯一约束下不可触发，记录为非检查项）。
- 横切决议（谓词子集、钉子形状、OnDelete 统一）须以 RFC 形式落规范文本，单改 pattern 文档会造成第三套口径。
- 报告中「证据来源」小节保留了对标平台出处，采纳建议前可对目标版本二次核验。
- 横切决议已落规范文本：[RFC-0012](../../rfcs/RFC-0012-permission-predicate-subset.md)（权限谓词子集）、[RFC-0013](../../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)（统一横切词汇）——均为 `draft`，勾选条目以 RFC **accepted** 为完成口径；RFC 内 §7 Spec Impact 列出了 accepted 后需同步的 pattern 文档清单。
