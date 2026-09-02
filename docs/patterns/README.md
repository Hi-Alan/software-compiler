# Pattern 库索引

> 本文件是全库**实现进度的唯一权威索引**。Pattern 的语义契约在各篇 `<pattern>.md`；规范状态（Specified / Unspecified、Profile 归属）以 [`spec/03-patterns.md` §3.3](../../spec/03-patterns.md) 为权威。
> 下表中的可执行集由 `internal/pattern/status_index_test.go` **机器断言**：新增或移除 expander 时，必须同步更新 Go 实现、本表与下方机器校验块，否则 CI 红灯。

## 分工纪律（三层 + 一索引）

1. `docs/patterns/*.md` = 人读语义契约，只写**目标语义**（应当成立什么），不写实现进度；
2. `patterns/registry/*.yaml` = 同契约的机器形状草案（status 字段属机器草案的一部分）；
3. `internal/pattern/*.go` = 唯一执行真相（当前实况是什么）；
4. **本文件** = 目标与实况之间的**差值报告**：是否接入、已执行子集、已知缺口，只在这里维护一份。

## 机器校验块

```yaml
# checked by internal/pattern/status_index_test.go — MUST stay in sync with DefaultRegistry
# permission-propagation 为 validation-only expander：只执行文档级静态断言
# （参数校验 + 组合静态检查），不投影能力面——见下表「已执行子集」列。
# （audit-log / import-export / sequence 于 2026-08 Validate 波次已完整投影；
# document-flow / ledger / multi-company / snapshot 于 L3 波次由 validation-only 转为完整投影。）
# 已知债务（merge 白名单）：sequence / tree / pagination / webhook / reporting /
# SoDConstraints 等单值能力字段经 capabilityMerger.merge() 后仍会丢失（其投影
# 在 CapIR 合并层不存活），已单列修复计划，未随 L3 波次处理。
executable:
  - approval
  - assignment
  - attachment
  - audit-log
  - crud
  - crud-behaviors
  - document-flow
  - field-security
  - import-export
  - ledger
  - lifecycle
  - lookup
  - master-detail
  - multi-company
  - notification
  - org-scope
  - ownership
  - permission-propagation
  - rbac
  - reporting
  - search
  - sequence
  - sharing
  - snapshot
  - stakeholder
  - tree
  - validation
  - webhook
```

```

## 实现进度

| Pattern | 族 | 规范状态（spec §3.3） | Profile | Go 实现 | 已执行子集 | 已知缺口 |
|---|---|---|---|---|---|---|
| `crud` | 结构 | Specified（Level 1, MVP） | Level 1 MUST | `crud.go` | 完整展开：schema/endpoint/actions/API/menu/pages | 未知参数检查未接线（spec L2-PAT-001 对其不可执行）；delete 语义 Unspecified |
| `crud-behaviors` | 结构 | Specified（Level 2, requires crud） | 已纳入 | `crud_behaviors.go` | delete_semantics (hard/soft); optimistic_lock + interaction guard; system_fields (created_at/updated_at/created_by/updated_by), sorted | — |
| `master-detail` | 结构 | Specified（Level 2 Core） | 已纳入 L2（L2-SCOPE-001） | `masterdetail.go` | 投影 BIR 预标的 `strength: master_detail` 边 | RFC-0005 §6.3 双端标记、`parent_field` 缺省解析、行序补全；`child`/`relation` 参数与 spec §2.2 分歧待裁决；同关系 `lookup` 强度 + Pattern 的冲突检测未接线 |
| `lookup` | 结构 | Specified（Expand 收口 RFC-0010，draft） | 参考实现扩展（非 L2 MUST） | `lookup.go` | 目录元数据五参数展开（catalog_role/display/sentinel/sort/allow_inactive） | `display_i18n`/`code_field` 未实现（未知参数被静默忽略）；display 解析缺「宿主 display」一环；KERN-009/PAT-002 双轨诊断待统一 |
| `tree` | 结构 | proposal-draft | 已纳入 | `tree.go` | 必须参数 `parent_field`（默认 parent 自引用 nullable reference）、`root_mode`/`on_delete_children`（PAT-002）、可选 `max_depth`/`sibling_order_field`；投影 `SelfTree` 自反父子边 + `hierarchy_role` 投影校验/子树查询意图 | `parent_field` 非自引用 nullable reference 校验、`children_relation`（无默认）默认解析、`max_depth` 与 `sibling_order_field` 参数、参数未知性检查 |
| `lifecycle` | 流程 | Specified（Level 2 Core；`field_rules` 延后） | 已纳入 L2（L2-SCOPE-001） | `lifecycle.go` | field/states/initial/transitions 四参数校验与投影 | `field_rules`、守卫表达式、动作端点投影 |
| `approval` | 流程 | Unspecified | 未纳入（L2 明示 out of scope） | `approval.go` | 必选参数校验、与 lifecycle 交叉校验、`freeze_on_submit` 条件化冻结守卫（字段/待批态派生自 lifecycle 参数） | `when` 投影、`approver_role` 路由挂点、approve/reject 动作面注入、`exclude_initiator`；缺前置报 `PAT-004`（该码入 spec §5 待办） |
| `ownership` | 权限 | Specified（Level 2 Core） | 已纳入 L2（L2-SCOPE-001） | `ownership.go` | 外部 principal grant 展开（`field` × `actions`） | — |
| `rbac` | 权限 | Specified（Level 2 Core） | 已纳入 L2（L2-SCOPE-001） | `rbac.go` | role × action × `standard`/`all_within_tenant` 展开 + PAT-PERM-001 单调性守卫 | PAT-PERM-001 为形状检查（扫参数键不扫值） |
| `org-scope` | 权限 | Unspecified（strong；L1 scope dimension） | 未纳入（proposed L2） | `org_scope.go` | short-form (via + enum scope predicate); long-form (roles × predicates); monotone_or compose; closure-table subtree join | `link_propagate` / multi-dimension (`Company × Site`); empty_managed_orgs semantics; EN-32 lineage family membership vs permission-propagation |
| `sharing` | 权限 | Unspecified（convergent；RFC-0009 accepted） | 未纳入 | `sharing.go` | via/predicate/record_types/actions/subject 校验（PAT-002/003）；record-level flat grant → CapIR FieldGrants（monotone_or compose，默认 actions=read） | 共享表运行时维护与回收（Phase 2 SRA） |
| `stakeholder` | 权限 | Unspecified（Expand；含 L2-D 子形态） | 未纳入 | `stakeholder.go` | PAT-002: roles[] / cardinality / subject_types 校验；Dual-channel monotone_OR grant 注入（grant_actions 统一通道 + org_edge_matrix[*].actions）；CapIR StakeholderCapabilities 投影（Roles/SubjectTypes/ActionVocabulary/GrantActions） | derived rules 运行时派生（PAT-003）、edge_override tightness invariant — L3 scope |
| `permission-propagation` | 权限 | Unspecified（Expand；RFC-0002 纪律 accepted） | 未纳入 | `propagation.go`（validation-only） | sources 非空、via 解析为 reference→from、direction 枚举与 to_parent_readonly ⊆ [read]、legacy 顶 Level from/via/rules 拒绝（PAT-002/003） | 能力投影未实现；L3-P↔L3-C 全局互斥断言未接线；rules 键 ⊆ 动作词汇未校验 |
| `field-security` | 权限 | Unspecified（convergent） | 未纳入 | `field_security.go` | `readable_by`/`writable_by` 子集展开（字段存在性/角色非空校验，投影 `field_grants`）；mask/exportable/searchable/storage/when/profiles 六维解析与投影；computed 字段引用禁令（引用受限字段须显式继承约束，PAT-003） | 掩码/加密运行时执行（Phase 2 SRA） |
| `audit-log` | 协作 | Unspecified（strong） | 未纳入（proposed L2） | `auditlog.go` | events 封闭词汇、state_change ⇒ 宿主有 lifecycle（PAT-003）、fields 过滤字段存在、include_actions 非空；CapIR AuditLogCapabilities 投影（events/field_level/retention/merge_approval_events/include_actions） | merge 事件合并为运行时执行（Phase 2 SRA） |
| `assignment` | 协作 | Unspecified（strong） | 未纳入（proposed L2） | `assignment.go` | mode/field/actions/multiplicity/claim_own_created 校验（PAT-002/003）；CapIR AssignmentCapabilities 投影（assign/reassign/claim 动作词汇注入）；notification auto_subscribe 级联检测可触发 | `auto_assign`/`requires_assigned_before` 运行时执行（Phase 2 SRA） |
| `notification` | 协作 | Unspecified（strong） | 未纳入（proposed L2） | `notification.go` | watch slot; events vocabulary (closed set: create/update/delete/state_change); auto_subscribe shapes; rules with event/predicate/recipients; role:{l1_role} broadcast; subscription + delivery are runtime | delivery channels/templates → Target artifacts; collaboration events vocab closure (assign/approve/...); tenant rule overlay; digest/mute preferences; time-triggered rules; template escape contract |
| `sequence` | 数据 | Unspecified（候选） | 未纳入（proposed L3） | `sequence.go` | field/mask 必填与字段存在、reset 枚举、reset×mask 日期粒度（PAT-002）、gap_tolerance/admin 枚举、allocate_on action 钉子解析（PAT-003）；CapIR SequenceCapabilities 投影（field/mask/reset/allocate_on/gap_tolerance/admin/floor/ceiling） | floor/ceiling 种子校验未做；单值字段 merge 白名单缺口（投影经 merge 后丢失，见机器校验块注释） |
| `snapshot` | 数据 | Unspecified（候选，convergent） | 未纳入（proposed L3） | `snapshot.go` | on_state 钉子必填且 ∈ lifecycle states（PAT-003）、fields/captures/artifacts 至少其一、scope 须 master-detail 子实体、line_set 枚举；CapIR SnapshotCapabilities 投影（on_state/fields/captures/artifacts/scope/line_set） | scope 子实体字段存在性（跨实体）与 capture 路径解析未做；多实例交集在同名唯一约束下不可触发（记录为非检查项） |
| `document-flow` | 数据（单据派生） | Unspecified（候选，G8） | 未纳入（proposed L3） | `documentflow.go` + bir 文档级 | from/action/preserve 必填、allow_rederive/source_gate 形状、trace_field 显式校验或唯一推断（PAT-002）；CapIR DocumentFlowCapabilities 投影（source_entity/to/derive_action/copy_refs/trace_ref_field 必填 + allow_rederive/source_gate）；文档级：from 存在（PAT-003）、preserve 源可解析 + 宿主同名承接、source_gate ∈ from lifecycle states | preserve×master-detail 双侧强度校验仅到同名关系层 |
| `import-export` | 数据 | Unspecified（候选） | 未纳入（proposed L3） | `importexport.go` | directions/match_on/fields/ceiling 枚举与存在性（PAT-002）；CapIR ImportExportCapabilities 投影（directions/match_on/fields/ceiling） | match_on 唯一性不可校验（BIR 约束为 CEL 表达式，无结构化唯一性声明）——记录为已知缺口 |
| `ledger` | 数据 | Unspecified（候选；RFC-0003 draft） | 未纳入（proposed L3） | `ledger.go` | balance_key 非空且存在、桶覆盖最小集、adjust_semantics/posting_order 枚举、event_matrix 三条形状静态校验（软事件 on_hand≡0 / transfer 双边 / 声明桶非零，PAT-002）、on_transition 钉子 + events 词汇（PAT-002/003）；CapIR LedgerCapabilities 投影（balance_key/buckets/soft_events_in_journal/allow_negative_on_hand/posting_order/adjust_semantics/event_matrix/on_transition） | I1 按设计留运行时口径 |
| `multi-company` | 数据（多租户） | Unspecified（候选；RFC-0006 draft） | 未纳入（proposed L3） | `multicompany.go` + bir 文档级 | dimensions 非空/reference/required（PAT-002/003）、cross_partition 枚举；CapIR MultiCompanyCapabilities 投影（partition_dimensions 解析后含默认 company/shared_definition/cross_partition）；文档级：check_company 引用分区一致性（PAT-CONFLICT-001） | 文档级 check_company 跨实体校验在 bir 层，Partition 运行时分区执行（Phase 2 SRA） |

## 横切与元文档

| 文档 | 定位 | 说明 |
|---|---|---|
| [`i18n.md`](i18n.md) | 横切关注点设计文档（**非 Pattern**） | spec §3.3 已判定 i18n 不是业务 Pattern；内容属 Kernel（`localized_string`）与 Presentation 消息目录变更（RFC-0007 draft）；安置位置待裁决 |
| [`pattern-field-authoring.md`](pattern-field-authoring.md) | 写作纪律指南（非规范） | 入库核对表与三层纪律的权威出处 |
| [`pattern-implementation.md`](pattern-implementation.md) | Go 实现规范（非规范） | `internal/pattern/*.go` 实现步骤、诊断码速查、词汇一致性机器断言（`registry_yaml_params_test.go`）与 Definition of Done |
| [`schema-prep-open-questions.md`](schema-prep-open-questions.md) | Schema 前跨切未决（非规范） | spec §2.3「Registry 物理格式 Unspecified」的规范性外链 |
