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
executable:
  - approval
  - crud
  - field-security
  - lifecycle
  - lookup
  - master-detail
  - ownership
  - rbac
```

## 实现进度

| Pattern | 族 | 规范状态（spec §3.3） | Profile | Go 实现 | 已执行子集 | 已知缺口 |
|---|---|---|---|---|---|---|
| `crud` | 结构 | Specified（Level 1, MVP） | Level 1 MUST | `crud.go` | 完整展开：schema/endpoint/actions/API/menu/pages | 未知参数检查未接线（spec L2-PAT-001 对其不可执行）；delete 语义 Unspecified |
| `master-detail` | 结构 | Specified（Level 2 Core） | 已纳入 L2（L2-SCOPE-001） | `masterdetail.go` | 投影 BIR 预标的 `strength: master_detail` 边 | RFC-0005 §6.3 双端标记、`parent_field` 缺省解析、行序补全；`child`/`relation` 参数与 spec §2.2 分歧待裁决；同关系 `lookup` 强度 + Pattern 的冲突检测未接线 |
| `lookup` | 结构 | Specified（Expand 收口 RFC-0010，draft） | 参考实现扩展（非 L2 MUST） | `lookup.go` | 目录元数据五参数展开（catalog_role/display/sentinel/sort/allow_inactive） | `display_i18n`/`code_field` 未实现（未知参数被静默忽略）；display 解析缺「宿主 display」一环；KERN-009/PAT-002 双轨诊断待统一 |
| `tree` | 结构 | Unspecified | 未纳入 | — | — | Expand 未实现 |
| `lifecycle` | 流程 | Specified（Level 2 Core；`field_rules` 延后） | 已纳入 L2（L2-SCOPE-001） | `lifecycle.go` | field/states/initial/transitions 四参数校验与投影 | `field_rules`、守卫表达式、动作端点投影 |
| `approval` | 流程 | Unspecified | 未纳入（L2 明示 out of scope） | `approval.go` | 必选参数校验、与 lifecycle 交叉校验、`freeze_on_submit` 条件化冻结守卫（字段/待批态派生自 lifecycle 参数） | `when` 投影、`approver_role` 路由挂点、approve/reject 动作面注入、`exclude_initiator`；缺前置报 `PAT-004`（该码入 spec §5 待办） |
| `ownership` | 权限 | Specified（Level 2 Core） | 已纳入 L2（L2-SCOPE-001） | `ownership.go` | 外部 principal grant 展开（`field` × `actions`） | — |
| `rbac` | 权限 | Specified（Level 2 Core） | 已纳入 L2（L2-SCOPE-001） | `rbac.go` | role × action × `standard`/`all_within_tenant` 展开 + PAT-PERM-001 单调性守卫 | PAT-PERM-001 为形状检查（扫参数键不扫值） |
| `org-scope` | 权限 | Unspecified | 未纳入（L2-SCOPE-001） | — | — | — |
| `sharing` | 权限 | 语义由 RFC-0009（accepted）规定；0.2.0-rc.1 Unspecified | 未纳入 | — | — | — |
| `stakeholder` | 权限 | Unspecified（Expand；含 L2-D 子形态） | 未纳入 | — | — | — |
| `permission-propagation` | 权限 | Unspecified（Expand；RFC-0002 纪律 accepted） | 未纳入 | — | — | — |
| `field-security` | 权限 | Unspecified（convergent） | 未纳入 | `field_security.go` | `readable_by` 子集展开（字段存在性/角色非空校验，投影 `field_grants`） | `writable_by`/`mask`/`exportable`/`searchable`/`storage`/`when`/`profiles` 未投影 |
| `audit-log` | 协作 | Unspecified（strong） | 未纳入（proposed L2） | — | — | — |
| `assignment` | 协作 | Unspecified（strong） | 未纳入（proposed L2） | — | — | — |
| `notification` | 协作 | Unspecified（strong） | 未纳入（proposed L2） | — | — | — |
| `sequence` | 数据 | Unspecified（候选） | 未纳入（proposed L3） | — | — | 绑 action 重复触发与重置桶键语义未定（见提案） |
| `snapshot` | 数据 | Unspecified（候选，convergent） | 未纳入（proposed L3） | — | — | — |
| `document-flow` | 数据（单据派生） | Unspecified（候选，G8） | 未纳入（proposed L3） | — | — | — |
| `import-export` | 数据 | Unspecified（候选） | 未纳入（proposed L3） | — | — | — |
| `ledger` | 数据 | Unspecified（候选；RFC-0003 draft） | 未纳入（proposed L3） | — | — | — |
| `multi-company` | 数据（多租户） | Unspecified（候选；RFC-0006 draft） | 未纳入（proposed L3） | — | — | — |

## 横切与元文档

| 文档 | 定位 | 说明 |
|---|---|---|
| [`i18n.md`](i18n.md) | 横切关注点设计文档（**非 Pattern**） | spec §3.3 已判定 i18n 不是业务 Pattern；内容属 Kernel（`localized_string`）与 Presentation 消息目录变更（RFC-0007 draft）；安置位置待裁决 |
| [`pattern-field-authoring.md`](pattern-field-authoring.md) | 写作纪律指南（非规范） | 入库核对表与三层纪律的权威出处 |
| [`schema-prep-open-questions.md`](schema-prep-open-questions.md) | Schema 前跨切未决（非规范） | spec §2.3「Registry 物理格式 Unspecified」的规范性外链 |
