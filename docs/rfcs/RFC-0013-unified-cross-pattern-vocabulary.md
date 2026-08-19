# RFC-0013: Unified Cross-Pattern Vocabulary（统一横切词汇：删除行为 · 角色词表 · 生命周期钉子 · 主体与退化码）

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-08-19 |
| **Closes** | 横切（非 appendix-b 单号；审查报告 S6/S7 词汇分裂与主体半成品） |
| **Amends** | [RFC-0005](RFC-0005-relation-ownership-strength.md) §6.0/6.2（OnDelete 封闭集）；[RFC-0010](RFC-0010-lookup-expansion-enrichment-presentation.md) §6.1（`orphan` 归一） |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.5；[03-patterns.md](../../spec/03-patterns.md) §3.1（实例引用规则）；结构/权限/数据族 Pattern 文档 |
| **Conformance** | Level 2（OnDelete / 角色词表）；Level 3（钉子消费点 / group 主体） |
| **Reference case** | [examples/quote-to-cash](../../examples/quote-to-cash/README.md)；[docs/patterns 审查 2026-08-19](../审查-pattern提案-2026-08-19/主报告.md)（S6/S7） |

---

## 1. Summary

四项横切词汇统一：

1. **Kernel `on_delete` 封闭集**统一为 `restrict | cascade | set_null | reparent`（`orphan` 收编为 `set_null` 历史别名；tree 的 `on_delete_children` 值域并入 Kernel 枚举）；
2. **模型级角色词表**：rbac 声明的角色构成有效词表（可选顶层登记），org-scope / stakeholder / field-security 的角色引用 MUST 可解析；
3. **lifecycle 钉子**（`lifecycle_pin`）：统一「引用某 lifecycle 状态/变迁/动作」的参数形状，供 document-flow / ledger / approval / sequence / import-export 复用；
4. **主体集** `{user, org, group}` 与**约定退化码** `{owner, assignee}`。

---

## 2. Motivation

审查（2026-08-19）发现同一语义在三处使用不同词表、两个共享词汇只做了一半：

1. **删除行为枚举三处打架**：RFC-0005 §6.0 给 `delete_behavior ::= restrict | set_null | cascade`（按 strength 门控）；RFC-0010 §6.1 给 `{restrict, set_null, cascade, orphan}`（其中 `orphan` 的定义「允许悬空（FK 置 NULL）」与 `set_null` 同义重复）；tree 另立 `on_delete_children ∈ {restrict, cascade, reparent}`。Kernel schema 落地时必然出现两套枚举互斥；`reparent`（删父时子改挂祖父）与 master-detail 未决的「改挂 master」共享词汇却无统一归属。
2. **角色码词表分裂**：rbac 声明 `roles[].role`；org-scope 长形 `roles[].role` 是自由 string；stakeholder 有 `role_code` / `l1_roles`；field-security 的 `readable_by` 值是角色引用。四者间无共享校验——拼写漂移在编译期静默通过（`PAT-003` 目前只查动作名）。
3. **lifecycle「钉子」四处各自另议**：document-flow 的 `source_gate`、ledger 的过账时机、import-export 的状态门控、approval 的提交动作绑定——四个 pattern 各需「引用某 lifecycle 变迁名」的参数，形状各异则 L3 conformance 对数据族全部不可测。
4. **主体与退化码只做了一半**：`owner` 有约定退化码、`assignee` 没有；`subject_types` 只有 `{user, org}`，而真实平台记录授权的第一公民除了人就是组（SF-06 队列属主、SN-32 assignment group、Dynamics 记录 owner 即 User|Team）。

---

## 3. Corpus Evidence

| 样本 | 语料 | 强度 | 支撑的决议 |
|------|------|------|------------|
| 记录必有 Owner（用户**或队列**） | SF-06 | strong | 主体集含 `group` |
| assignment_group 组受派 | SN-32 | strong | `group` 主体 + `assignee` 退化码（与 SF-06 互证） |
| 组织相对角色路由（沿层级寻址） | WD-22 | strong | 退化码消费点（审批路由沿组织解析） |
| Lookup vs Master-Detail 二分（能力按强度门控） | SF-03 | strong（RFC-0005 已引） | OnDelete 合法空间按载体门控的既有先例 |

**不得声称语料完备。** OnDelete 的 `reparent` 值与钉子形状为设计裁决（对标 Odoo/Salesforce/SAP 的外部证据见审查分报告 01/06，informative）；主体集与退化码有语料内 strong 证据。

---

## 4. Alternatives

### 决议一：OnDelete 封闭集

**A. 统一 Kernel 枚举 `restrict | cascade | set_null | reparent`，`orphan` 收编为 `set_null` 别名（采纳）**

| 优点 | 缺点 |
|------|------|
| 单一 Kernel schema；RFC-0005/0010/tree 三处合一 | RFC-0005（accepted）需修订注记 |
| `reparent` 有唯一归属（自引用边的删除策略） | — |

**B. 各 pattern 维持私有枚举（现状）**——否决：Kernel schema 落地时两套枚举打架，Target 各自解释。
**C. 扩展更多值（`set_default` 等，对标 Odoo many2one 全集）**——否决：YAGNI，语料未收敛；未来有强证据另开 RFC。

### 决议二：角色词表

**A. 有效词表 = 顶层可选登记 ∪ rbac 各实例声明；跨 pattern 引用 MUST 可解析（采纳）**

| 优点 | 缺点 |
|------|------|
| 拼写漂移编译期报错（PAT-003） | 需要词表解析 pass（依赖 rbac 先展开，族序已保证） |
| 不新增 Kernel 实体形状 | — |

**B. 自由 string（现状）**——否决：静默漂移。
**C. Kernel 强制全局角色实体**——否决：角色是产品概念非结构概念；RFC-0001 家族已定 rbac 承载。

### 决议三：lifecycle 钉子

**A. 统一形状 `on: {kind: state|transition|action, name, entity?}`（采纳）**——四处复用、静态可校验。
**B. 各 pattern 自定参数名（现状）**——否决：L3 conformance 不可测；同一「引用 lifecycle 符号」语义四套写法。
**C. 钉子进 Kernel（实体形状层）**——否决：钉子是 Pattern 实例参数的引用规则，不是元模型位。

### 决议四：主体与退化码

**A. `principal_kind ::= user | org | group`；约定退化码 `{owner, assignee}`（采纳）**——SF-06/SN-32 语料内两证 + Dynamics 外部证据。
**B. 仅 `{user, org}`（现状）**——否决：横切功能组（售前专家组、值班二线）无表达；`org` 是树节点承载不了。
**C. 完全开放 principal 类型注册**——否决：封闭词汇纪律；group 成员表已属运行时。

---

## 5. Pattern vs Kernel 分层

| 决议 | 归属 | 论证 |
|------|------|------|
| OnDelete 枚举 | **Kernel**（RFC-0005 已定） | 本 RFC 只修订枚举与门控表——删除行为是引用边元模型位，非 Pattern 私有 |
| 角色词表 | **spec 03 §3.1**（实例引用规则） | 词表内容是产品概念；规范只定义「引用必须可解析」的公共规则 |
| lifecycle 钉子 | **spec 03 §3.1**（实例引用规则） | 同上；钉子是跨 Pattern 参数的共享形状 |
| 主体集 / 退化码 | **Kernel（类型）+ Pattern（消费）** | `principal` 多态类型进 Kernel 字段类型空间；退化码是权限族消费点的约定词汇 |

**Escape 影响：** 无新增 Escape。group 成员解析、钉子触发的运行时行为、reparent 的迁移校验全部留运行时 / Target。

---

## 6. Normative Text

> 以下文本拟修订 [02-kernel.md](../../spec/02-kernel.md) §2.5 并写入 [03-patterns.md](../../spec/03-patterns.md) §3.1。本 RFC 状态为 `draft`；accepted 后对引用 Level 为规范性要求。

### 6.0 Kernel OnDelete 统一封闭集（MUST；修订 RFC-0005 §6.0/6.2）

```
delete_behavior ::= restrict | cascade | set_null | reparent
```

- **`orphan` 归一**：`orphan` ≡ `set_null`（历史别名，见 RFC-0010 §6.1「FK 置 NULL」定义与 set_null 同义）。loader 读入 `orphan` MUST 归一化为 `set_null` 并发 deprecation warning；新 BIR MUST NOT 写 `orphan`（`PAT-002`）。
- **合法空间按载体门控**（扩展 RFC-0005 §6.2 表）：

| 载体 | 合法 `on_delete` | 默认 |
|------|------------------|------|
| `strength: lookup` 边 | `restrict` \| `set_null` | `restrict`（`set_null` 仅当引用可空） |
| `strength: master_detail` 边 | `restrict` \| `cascade` | 按 Pattern `cascade_delete` 投影 |
| 自引用边（tree 父边） | `restrict` \| `cascade` \| `reparent` | 无缺省——MUST 显式（对齐 tree「编译器不填默认业务策略」纪律） |

- **`reparent` 语义**：删除被引用节点时，其子节点改挂到被删节点的父（删根则置空，仅当父边可空）。仅合法于自引用边；`lookup` / `master_detail` 边出现 `reparent` → `KERN-REL-001`。
- **tree 参数收编**：`on_delete_children` 保留为 Pattern 显式必选入口，值域 MUST ⊆ Kernel `delete_behavior`（实际空间即上表自引用行）；Expand 投影为父边 `on_delete` 位。非枚举值 → `PAT-002`。
- **词汇区分（informative）**：master-detail 存续期改挂（`reparentable`，提案中）是 Pattern 参数，与 `on_delete: reparent`（删除时改挂）语义正交、共享词汇。

### 6.1 模型级角色词表与跨 Pattern 解析（MUST）

```
BIR 顶层（可选）:
  roles: [ <role_code>, ... ]        # 模型级登记（产品词表）

有效词表 = 顶层 roles[] ∪ 全部 rbac 实例的 roles[].role
```

- org-scope 长形 `roles[].role`、stakeholder `role_code` 与 `derived[].l1_roles`、field-security `readable_by` / `writable_by` 的值 MUST 在有效词表可解析，否则 `PAT-003`；
- 词表解析在**全部 Expand 完成后**的 Validate 波次执行（rbac 属权限族、后展开——族序依赖为显式契约）；
- 角色码书写规范：snake_case；大小写不敏感归一化由 loader 定（implemented 波次）；

**限定名结构**：角色码采用限定名，由 `.` 分隔的段组成：

```
role_code       ::= model_segment "." name_segment
                  | group_segment "." model_segment "." name_segment
segment         ::= snake_case
```

- 两段形式 `model.name` 为主（如 `customer.owner`、`sales_order.admin`）；
- 三段形式 `group.model.name` 仅在跨功能域消歧时使用（如 `sales.order.admin` vs `finance.order.approver`）；
- `group` 为功能域分组名（如 `sales`、`finance`、`hr`），非组织结构；
- 完整限定名 MUST 全局唯一；

**标签（label）**：每个角色 MUST 附带人类可读标签，用于 UI 展示与 i18n。标签随角色声明一同登记：

```yaml
# BIR 顶层登记
roles:
  - code: customer.owner
    label: 客户所有者

# rbac 实例声明
- rbac:
    roles:
      - role: sales_order.admin
        label: 订单管理员
        actions: { ... }
```

### 6.2 lifecycle 钉子（MUST）

```
lifecycle_pin ::= {
  kind:  state | transition | action,
  name:  <symbol>,
  entity?: EntityName        # 省略 → 宿主实体
}
```

- `name` MUST 在 `entity`（缺省宿主）的 `lifecycle` 对应词汇表（`states` / `transitions[].name` / `transitions[].action`）可解析，否则 `PAT-003`；
- 钉子是**纯引用**：不携带条件、不携带副作用——条件走 Expression，动作走 ActionRule（RFC-0004 边界不变）；
- 登记消费点（本 RFC 锁形状，各 Pattern 文档锁语义）：

| Pattern | 参数（现有或提案） | kind |
|---------|-------------------|------|
| document-flow | `source_gate`（提案） | `state` |
| ledger | `on_transition`（提案） | `transition` |
| approval | 提交边绑定判据 / `bypass_to`（提案） | `transition` / `action` |
| sequence | `allocate_on` | `action` |
| import-export | 状态门控（提案） | `state` |

- 新 Pattern 引用 lifecycle 符号 MUST 使用本形状，MUST NOT 私造参数语法（静态校验一致性由 Validate 保证）。

### 6.3 主体集与约定退化码（MUST）

```
principal_kind ::= user | org | group

conventional_role ::= owner | assignee    # 约定退化码
```

- **group**：运行时用户组成员表（BIR 只声明形状，不物化成员）；与 assignment 受派组共用同一运行时组表（单一 group 词汇）；
- 适用面：stakeholder `subject_types ⊆ {user, org, group}`；ownership `target` 与 sharing `subject` 支持组主体（授权谓词形状 `field == current_user ∨ current_user ∈ field`，进 RFC-0012 子集）；rbac 主体维度不受影响；
- **退化码**：permission-propagation `rules[].role`（及未来同类消费点）接受约定码 `owner`（宿主属主）与 `assignee`（当前受派人/受派组现任成员，仅当 `from` 宿主声明 `assignment`）；约定码不进角色词表、不可被产品词表遮蔽；
- `assignee` 的解析依赖运行时受派快照——求值属运行时，BIR 只引用码名。

### 6.4 Diagnostics（MUST）

| Code | Severity | Condition（可判定） |
|------|----------|---------------------|
| `KERN-REL-001` | error | `on_delete` 不在当前载体的合法空间（含 lookup/master_detail 边出现 `reparent`） |
| `PAT-002` | error | 新 BIR 写 `orphan`；`on_delete_children` 非法值；钉子携带条件/副作用语法 |
| `PAT-003` | error | 角色引用不在有效词表；钉子 `name` 在目标 lifecycle 不可解析；`assignee` 用于未声明 `assignment` 的宿主 |
| `PAT-CONFLICT-001` | error | 同实体钉子引用的 lifecycle 符号与该实体实际 lifecycle 声明冲突（如 state 不存在已被 PAT-003 覆盖，此码保留给交叉冲突） |

---

## 7. Spec Impact

| 文档 | accept 动作 |
|------|-------------|
| [02-kernel.md](../../spec/02-kernel.md) §2.5 | `delete_behavior` 枚举修订（+`reparent`）；orphan 别名注记；`principal` 多态类型 |
| [03-patterns.md](../../spec/03-patterns.md) §3.1 | 新增「实例引用规则」：角色词表解析、lifecycle 钉子形状、约定退化码 |
| RFC-0005 / RFC-0010 | 各加修订注记指向本 RFC（OrDelete 枚举 / orphan 归一） |
| tree.md / master-detail.md / lookup.md | `on_delete` 统一引用；`on_delete_children` 值域收编 |
| rbac.md / org-scope.md / stakeholder.md / field-security.md | 角色词表解析义务 |
| document-flow.md / ledger.md / approval.md / sequence.md / import-export.md | 钉子形状引用 |
| schemas | 枚举与钉子形状校验（implemented 波次） |

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无新 MUST（无 strength/on_delete 的 L1 BIR 零影响） |
| Level 2 | OnDelete 统一枚举与门控；角色词表解析（rbac 已 Specified，波及 org-scope/sharing） |
| Level 3 | 钉子消费点（document-flow/ledger/import-export）；group 主体与 assignee 退化码 |

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| 现有 L1/L2 BIR（无 on_delete） | 零修改（缺省语义不变） |
| tree `on_delete_children: reparent` 等现值 | **零修改**（值域已兼容统一枚举；Expand 改投影 Kernel 位） |
| RFC-0010 语义下写过 `orphan` 的草案 | loader 归一化 + deprecation warning；新写法 PAT-002 |
| Q2C 角色引用（`sales_manager` 已在 rbac 声明） | **零修改**（已在有效词表） |
| org-scope/stakeholder 自由角色 string | Validate 新增 PAT-003——拼写错误从静默变为编译期报错（这是本 RFC 的目的，非破坏） |

BIR `version`：MINOR bump。

---

## 10. Test Plan

### 10.1 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| `strength: lookup` 边 `on_delete: reparent` | `KERN-REL-001` |
| 新 BIR `on_delete: orphan` | `PAT-002`（+ 归一化 warning 的过渡期行为） |
| org-scope `roles[].role: sales_manger`（拼写漂移） | `PAT-003` |
| document-flow 钉子 `name: submited`（不存在） | `PAT-003` |
| propagation `rules[].role: assignee` 而宿主无 assignment | `PAT-003` |
| 钉子携带 `when:` 条件语法 | `PAT-002` |

### 10.2 Golden

| 断言 | expect |
|------|--------|
| tree `on_delete_children: reparent` 投影 | 宿主父边 `on_delete: reparent` |
| 角色词表解析 | Q2C `sales_manager` 可解析 |
| 退化码 | propagation `owner` 码归一化形状 |

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|----|------|------|
| — | group 运行时成员表形状与 Target 契约（成员解析、缓存） | Target 契约 / assignment 修订 |
| — | `assignee` × `exclude_initiator`（approval）等消费细节 | approval 修订 RFC |
| — | approval 分叉缝（`bypass_to`）的参数语义本体 | approval 修订 RFC（本 RFC 只锁钉子形状） |
| — | `set_default` 等更多删除行为（Odoo 全集） | 未来 RFC（须新语料证据） |
| — | 顶层 `roles:` 登记与租户侧角色管理（product 姿态）的边界 | rbac / Registry RFC |

---

## 12. Decision Record

**提议裁决（2026-08-19，draft 待接受）：**

1. **OnDelete**：统一 Kernel 封闭集 `restrict | cascade | set_null | reparent`；`orphan` ≡ `set_null` 别名收编；tree `on_delete_children` 值域并入；合法空间按载体门控（lookup / master_detail / 自引用三行表）；
2. **角色词表**：有效词表 = 顶层可选登记 ∪ rbac 声明；org-scope / stakeholder / field-security 引用 MUST 可解析（PAT-003，Validate 波次）；
3. **角色码限定名**：角色码采用 `[group.]model.name` 限定名（两段为主，三段消歧），全局唯一；每个角色 MUST 附带人类可读标签（label）；
4. **lifecycle 钉子**：统一 `on: {kind: state|transition|action, name, entity?}` 纯引用形状，五个消费点复用，禁私造参数语法；
5. **主体与退化码**：`principal_kind ::= user | org | group`（group = 运行时成员表）；约定退化码 `{owner, assignee}`；
6. RFC-0005（§6.0/6.2）与 RFC-0010（§6.1）按 §7 加修订注记。

**理由：** 词汇分裂是审查确认的系统性缺陷（S6/S7）——不统一则 Kernel schema 与 L3 conformance 双双无法落地；主体/退化码有 SF-06/SN-32 语料内 strong 证据与 Dynamics 外部互证。全部决议为收编既有语义，无新增行为面，迁移零破坏。
