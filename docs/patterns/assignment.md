# Assignment Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/assignment.yaml`](../../patterns/registry/assignment.yaml)  
> Scope: Business Pattern / collaboration / proposed Level 2

## 应用场景

`assignment` 表达「宿主支持把工作**派给 / 转给**用户或组（动作 + 受派槽）」。典型说法是「工单按条件派到组或人」「客户转交负责人」（ServiceNow SN-32、ERPNext EN-25；[POEA](../../theory/POEA.md)「分配与转移」）。

[Quote-to-Cash](../../examples/quote-to-cash/README.md)（[Q2C](../abbreviations.md#q2c)）**未**挂载本 Pattern；参数蓝本取自语料，并与 [`ownership`](ownership.md) 预留的「转交」交互对齐。

它适合以下场景：

- 派单、转交、（扩展）认领等协作动作入口；
- 受派人落在属主槽（与 ownership 同字段）或独立 `assignee` / `assignment_group`；
- 槽位与规则**形状**进 [Business IR](../abbreviations.md#bir)（BIR）；当前受派人是运行时数据（[BM-SPEC §1.5](../../theory/BM-SPEC.md)）。

它不适合：

- 「我是属主所以能读/写」的记录级 grant——那是 [`ownership`](ownership.md)；
- **异质具名岗位**（策划 / 设计 / 执行 / 验收）——那是 [`stakeholder`](stakeholder.md)（BIR 声明岗位字典；实现可选 SRA L2 等）；
- 审批批给谁——那是 [`approval`](approval.md) 路由；
- 本部门可见——那是 [`org-scope`](org-scope.md)；
- 单条例外分享——那是 [`sharing`](sharing.md)；
- 派单 UI / 工作台本身——属 Target。

**易混句：** ownership = **谁有属主权（grant）**；assignment = **如何把人派到同质槽上（动作 / 规则）**；stakeholder = **实例上具名岗位**。assignment 可写 `owner` / `assignee`，但不替代 ownership grant，也不承载岗位字典。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| `mode`、受派字段、是否允许组、**`multiplicity`** | 当前 `assignee` / `owner` 值（及 multi 时成员集） |
| **`claim_own_created`**（deny / allow / tenant） | `tenant` 时：管理员选定的有效允许/禁止 |
| （扩展）条件派单规则形状 | 派单历史；规则命中结果 |

## 业务需求

一个可移植的派单模式至少需要确定：

- 哪个 Entity 声明 assignment；
- 受派人落在哪个字段（属主槽或独立槽）；
- **同质受派是否允许多人**（`multiplicity`）；
- 是否支持组 / 队列；
- 注入哪些动作名（assign / reassign；claim 为扩展）；
- **创建人能否认领自己的单**（BIR 三态，见下）；
- 与 ownership、stakeholder、approval、rbac、audit-log 如何划界与组合。

## 解决方案

核心形态：**槽 + 动作**。条件派单规则表（SN-32）为本版**扩展候选**。

### 形态 A：转交属主（与 ownership 同槽）

```yaml
- name: Case
  fields:
    - { name: owner, type: reference, target: User }
  patterns:
    - ownership: { field: owner }
    - assignment:
        mode: reassign_owner
        field: owner
        multiplicity: single
        allow_group: false
```

### 形态 B：独立受派人 / 组 + 认领 SoD（SN-32 风格）

```yaml
- name: Incident
  fields:
    - { name: assignee, type: reference, target: User }
    - { name: assignment_group, type: reference, target: Group }
  patterns:
    - assignment:
        mode: assignee_field
        field: assignee
        group_field: assignment_group
        allow_group: true
        multiplicity: single
        actions: [assign, reassign, claim]
        claim_own_created: deny   # BIR 锁定：创建人不可认领（SoD）
```

### 形态 C：同质多受派（DL-33）

```yaml
- name: Opportunity
  patterns:
    - assignment:
        mode: assignee_field
        field: assignees          # 集合槽或中间表由 Expand/Target 落地
        multiplicity: multi      # BIR：允许多人同为受派
```

异质四岗（策划/设计/执行/验收）**不**用本形态——见 [`stakeholder`](stakeholder.md)。

Expand 产生协作级 Capability IR 候选：

- 校验 `field`（及可选 `group_field`）为合法 reference（`multi` 时允许集合/关联形状）；
- `reassign_owner` 时与 ownership 字段对齐（不一致 → 诊断）；
- 解析 `multiplicity`（默认 `single`）；
- 注入动作 `assign` / `reassign`（及显式列出的 `claim`）；
- 解析 `claim_own_created`（启用 claim 时；默认 `deny`）；
- **不**注入记录级 grant；**不**定义审批候选人；**不**生成派单 UI；**不**声明异质岗位字典。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `mode` | enum | **是** | — | `reassign_owner` \| `assignee_field` |
| `field` | Field name | **是** | — | 用户受派 reference 字段（`multi` 时可为实现约定的集合槽名） |
| `group_field` | Field name | 否 | — | 组受派字段；`allow_group` 时常用 |
| `allow_group` | boolean | 否 | `false` | 受派对象可否为组 / 队列（SF Queue / SN group）；与 multiplicity **正交** |
| `multiplicity` | enum | 否 | **`single`** | 同质受派基数：`single` \| `multi`（BIR 规定；≠ 多属主 grant） |
| `actions` | action[] | 否 | `[assign, reassign]` | 注入动作词汇；含 `claim` 时启用认领 |
| `claim_own_created` | enum | 否* | **`deny`** | 创建人能否 claim 本单：`deny` \| `allow` \| `tenant`（见下节） |

\* 仅当 `actions` 含 `claim` 时适用；未启用 claim 时忽略本参数（不得靠它暗开 claim）。省略且已启用 claim → **`deny`**。

省略 `mode` / `field` → `PAT-002`。字段不存在或类型不合法 → `PAT-003`。`reassign_owner` 与 ownership 槽冲突 → `PAT-003` 或组合诊断。`claim_own_created: tenant` 且 `config_posture: embedded` → `PAT-002`（embedded 须写死 `deny`/`allow`）。`multiplicity: multi` 且 `mode: reassign_owner` 与单槽 ownership 冲突 → `PAT-003`（多属主须另声明，不靠 assignment 暗开）。

### `multiplicity`（已锁定）

| 值 | 语义 |
|----|------|
| **`single`** | 同一受派语义上至多一人（默认） |
| **`multi`** | 允许多人同为受派；存储形状（集合字段 / 中间表）由 Expand/Target 选定，**是否允许多**必须 BIR 写明 |

与 [`stakeholder`](stakeholder.md) 划界：`multi` = **同质**多人；异质岗位码 → stakeholder。
## 认领（claim）与职责分离（SoD）

**「能否认领自己创建的单」必须由 BIR 规定**——锁死允许/禁止，或声明交给租户配置。禁止静默口头约定。见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)；简写 [claim](../abbreviations.md#claim) / [SoD](../abbreviations.md#sod)。

### claim 动作

- 执行者**把自己**写入受派槽；与 assign/reassign（指定别人）相对。
- 须显式列入 `actions`（默认不含）；证据候选 SA-26。

### `claim_own_created` 三态（已锁定）

| 值 | 语义 | 与双姿态 |
|----|------|----------|
| **`deny`** | SoD：创建人不可 claim（类比 approval [`exclude_initiator`](approval.md)） | 硬锁；管理员**不可**放开 |
| **`allow`** | 允许创建人认领 | 硬锁；管理员**不可**收紧为禁止（要可配须改 BIR 为 `tenant`） |
| **`tenant`** | BIR 声明可配置；有效值由租户 overlay | 仅 **product**（或项级 overlay）；**embedded 禁止**——应直接写 `deny`/`allow` |

```yaml
# deny（默认，合规）
claim_own_created: deny

# allow（产品明确允许自领）
claim_own_created: allow

# tenant（多租户产品；管理员在配置面选定）
claim_own_created: tenant
# config_posture: product
```

「创建人」解析候选（informative，字段名未冻结）：`created_by` / 创建时的 `owner` / audit-log 首条 create 执行者。

## 与其它 Pattern

- **[`ownership`](ownership.md)：** 槽可共用；assignment 改槽值，ownership 解释 grant。
- **[`stakeholder`](stakeholder.md)：** 异质岗位字典与任命边；assignment 只管同质槽 + 动作，可组合写入某 `role_code` 的 subject。
- **[`approval`](approval.md)：** 路由候选人 ≠ 受派人；SoD 对称物为 `exclude_initiator` ↔ `claim_own_created`。
- **[`rbac`](rbac.md)：** 谁可执行 assign / reassign / claim。
- **[`audit-log`](audit-log.md)：** Expand 可提议将派单/认领动作并入 trail 事件。
- **[`org-scope`](org-scope.md) / [`sharing`](sharing.md)：** 记录可见轴；不是派单。
- **[SRA](../../theory/SRA.md)：** 同质 `multiplicity` 由本 Pattern；异质岗位 BIR 用 stakeholder，实现**可**选 SRA L2。

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| ServiceNow Assignment Rule / group | SN-32 | 条件 → 人 / 组；核心蓝本 |
| ERPNext ToDo Assignment | EN-25 | 分派动作 |
| Salesforce Owner / Queue | SF-06 | 属主可组；转交与 ownership 同槽 |
| Dolibarr 多销售代表 | DL-33 | 同质 multi → `multiplicity: multi`；≠ stakeholder |
| Workday Exclude Initiator | WD-24 | SoD 声明式；claim_own_created 对齐 |

## 模式总结

### POEA 六元组

| 要素 | `assignment` 候选定义 |
|---|---|
| Name | `assignment` |
| Intent | 为宿主提供派单 / 转交 /（可选）认领动作与**同质**受派槽 |
| Params | **必选** `mode`、`field`；可选 `group_field` / `allow_group` / `multiplicity` / `actions` / `claim_own_created` |
| Requires | 宿主 Entity；字段可解析；`reassign_owner` 时与 ownership 可对齐 |
| Expansion | 校验槽；解析 multiplicity；注入动作；解析 claim_own_created；不注入 grant |
| Invariants | 不替代 ownership grant；不充当审批路由；不声明异质岗位；不把当前受派人写进 BIR；claim 自领策略由 BIR 三态规定 |

## 扩展候选

| 题 | 证据 | 候选 |
|---|---|---|
| 条件派单规则 | SN-32 | `rules: [{ when, assign_to }]`；product 下成员可 overlay |
| `multi` 存储形状 | DL-33 | 集合字段 vs 中间表——Expand/Target 未冻；**是否 multi** 已由 `multiplicity` 锁定 |
| 组 / 队列属主 | SF-06 | `allow_group: true` + ownership target 扩展 |

## 非示例

### 1. 用 assignment 冒充属主 grant

```yaml
# 错误：只挂 assignment，期望「被派人能读」
assignment:
  mode: assignee_field
  field: assignee
# 未挂 ownership / 其它记录 grant → 读权限无来源
```

**正确方向：** 需要读权时声明 [`ownership`](ownership.md)（或其它记录源）；assignment 只负责把人写入槽。

### 2. 用派单规则冒充审批路由

条件「金额 > 5 万 → 派给经理」≠ 审批候选人集。批给谁走 [`approval`](approval.md)。

### 3. 把具体用户写进 BIR

```yaml
# 错误
assignment:
  field: assignee
  default_user: user_42
```

**正确方向：** 运行时写入字段；BIR 只定槽与动作。

### 4. embedded 下用 tenant

```yaml
# 错误：config_posture: embedded 却
claim_own_created: tenant
```

**正确方向：** embedded 写死 `deny` 或 `allow`（[BM-SPEC §1.5](../../theory/BM-SPEC.md) 双姿态）。

### 5. 未开 claim 却指望自领策略

仅写 `claim_own_created: deny` 而不把 `claim` 列入 `actions` → 参数不适用；不会暗开认领。

### 6. 用 assignment 冒充异质岗位

```yaml
# 错误：策划/设计/执行/验收写成四个 assignee 字段 + assignment
assignment:
  mode: assignee_field
  field: planner
  multiplicity: multi
```

**正确方向：** BIR 声明 [`stakeholder`](stakeholder.md) 的 `roles`；实现可选 SRA L2 或其他边表。

## 尚未确定的语义

- 条件规则 DSL 与 admin overlay（SN-32 完整形态）；
- **创建人**正式字段名 / 解析顺序（`created_by` vs owner-at-create vs audit）；
- `multiplicity: multi` 的具体存储 DSL（集合字段 vs 中间表）；
- 与组织调岗导致受派失效的审计。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `mode` / 字段 / multiplicity / claim_own_created；当前受派人 ∈ 运行时 |
| 核心 params | `mode`、`field`；`allow_group`；`multiplicity`；`claim_own_created` |
| proposed / unspecified | 条件派单 DSL；multi 存储形态 |
| Requires | 字段合法；与 ownership 单槽冲突时 `PAT-003` |
| Expansion | 注入 assign/reassign（claim 扩展）动作意图 |
| Invariants | ≠ stakeholder 异质岗；不替代 ownership grant |
| Composition | 可写 owner 槽；SoD 与 claim_own_created |
| render_touches | `fields: [assignment_actions]` |

**写 schema 候选枚举：** `mode ∈ {reassign_owner, assignee_field}`；`multiplicity ∈ {single, multi}`；`claim_own_created ∈ {deny, allow, tenant}`。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| POEA | [`theory/POEA.md`](../../theory/POEA.md) |
| 蓝本 | SN-32、EN-25；旁证 SF-06、DL-33 |
| SoD / 双姿态 | WD-24；[BM-SPEC §1.5](../../theory/BM-SPEC.md)；[`claim_own_created`](#认领-claim-与职责分离-sod) |
| 同质 multi | [`multiplicity`](#multiplicity-已锁定)；DL-33 |
| 异质岗位 | [`stakeholder`](stakeholder.md)；实现可 [SRA](../../theory/SRA.md) L2 |
| 与 ownership | [`ownership.md`](ownership.md) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。Quote-to-Cash 无本 Pattern 实例。
