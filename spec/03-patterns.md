# 03 — Patterns

> **Status:** Normative (Level 1/2 Core)
> **Version:** 0.3.0-rc.1
> **Layer:** Pattern — 可参数化、可展开、带不变量的业务模式

---

## 1. Purpose

Pattern 层是复杂度的泄洪区：表达力增长发生在 Pattern 库而非 Kernel。Pattern 是可执行的编译单元，由 POEA 六元组定义。

**Normative requirement：** 新 Pattern 入库 MUST 提供完整六元组定义，并证明不可由既有 Pattern 组合表达（正交性）。分类学见 [theory/POEA.md §3](../theory/POEA.md)。

---

## 2. Abstract Syntax

### 2.1 Pattern 定义（Registry 条目）

```
PatternDef ::= {
  name: PatternName,            -- kebab-case, globally unique
  intent: String,               -- human-facing
  params: ParamSignature,       -- typed, with defaults
  requires: Requirement*,        -- host entity / other patterns
  expansion: ExpansionSpec,     -- deterministic IR → IR
  invariants: Invariant*         -- post-expansion checks
  render_touches?: RenderTouches -- CapIR/TIR 语义键契约；见 §4.1（informative / MVP 已落地）
  presentation_defaults?: PresDefaults -- pattern 级默认呈现（proposal-grade；见 RFC-0011）
}
```

`render_touches` **不是**「对应哪个 template 目录」，而是 Expand 会写入、各 Target 的 `registry.yaml` / 前端配方 MUST 覆盖的语义键集合。组织 overlays 时按这些键分区，禁止按 Pattern 名建一级目录。

六元组形式化定义：[theory/POEA.md §2](../theory/POEA.md)。

### 2.2 Pattern 实例（BIR 中的引用）

```
PatternInstance ::=
    PatternName                  -- Level 1 scalar form
  | {
      name: PatternName,
      params?: ParamValueMap     -- Level 2 Core closed object form
    }
```

**L1-PAT-001：** Level 1 serialization MUST 使用 `patterns: [crud]`；对象形式
在 BIR `0.1` 中不合法。

**L2-PAT-001：** BIR `0.2` MAY 使用对象形式。对象 MUST 只包含 `name` 与
可选 `params`；未知对象字段、未知参数、参数类型错误和同名重复实例 MUST 报
`PAT-002`。无参数 Pattern 序列化为标量；有参数 Pattern 序列化为对象。

Level 2 Core 参数签名：

| Pattern | 参数 |
|---------|------|
| `crud` | 无参数 |
| `master-detail` | `parent_field?: field_name`；`line_order_field?: field_name`；`cascade_delete?: boolean = true` |
| `lifecycle` | `field: enum_field`；`states: non_empty_unique_string+`；`initial: string`；`transitions: {from,to,action}+` |
| `ownership` | `field: principal_field`；`actions?: action_name+ = [read,update,delete]` |
| `rbac` | `roles: {role: string, actions: map<action_name, standard|all_within_tenant>}+` |

Level 2 可选 Pattern 参数签名：

| Pattern | 参数 |
|---------|------|
| `reporting` | `metrics?: metric_def[] = []`；`ranges?: range_def[] = []`；`dimensions?: dimension_def[] = []`；`breakdowns?: breakdown_def[] = []`；`filters?: filter_def[] = []`；`max_page_size?: integer`；`sort_fields?: field_name_list = []` |

`reporting` 的子结构键与默认值以 [`patterns/registry/reporting.yaml`](../patterns/registry/reporting.yaml) 为准；未知键与类型错误 MUST 报 `PAT-002`。展开语义见 §4.2。

`lookup` 参数属于 `pattern.lookup` 扩展，不增加 Level 2 Core MUST。

### 2.3 Pattern Registry

```
PatternRegistry ::= PatternDef+
```

Registry 分层（informative）：核心库 → 行业库 → 企业私有库。见 [theory/POEA.md §5](../theory/POEA.md)。

**Unspecified in this version：** Registry 的物理格式、版本化与分发机制。Schema 前跨切未决与建议见 [`docs/patterns/schema-prep-open-questions.md`](../docs/patterns/schema-prep-open-questions.md)。

---

## 3. Static Semantics

### 3.1 实例良构性

| 规则 | 级别 |
|------|------|
| `PatternInstance.name` MUST 存在于 PatternRegistry | MUST |
| Level 1 Pattern name MUST 唯一；重复实例报 `PAT-002` | MUST |
| 实例 params MUST 满足 §2.2 的类型、必填、默认值和封闭字段约束 | Level 2 MUST（可选 Pattern 以接受为前提） |
| 宿主 Entity MUST 满足 PatternDef.requires | MUST |

### 3.2 组合规则

组合代数（normative 摘要；字段级规则见
[`03-pattern-composition.md`](03-pattern-composition.md)，权限族细则见 §3.2.1）：

1. **展开有序：** 结构族 → 流程族 → 权限族 → 协作/数据/分析族；
2. **交互显式化：** 两 Pattern 对同一 IR 构造有冲突主张时，MUST 存在交互规则（权限族见 §3.2.1）；
3. **冲突即错误：** 无交互规则可解的冲突 MUST 报 `PAT-CONFLICT-001`；
4. **不变量合取：** 组合后 MUST 满足所有成员 Pattern 的 Invariants。

Capability IR 的身份键、stable union、原子配置、冲突诊断和输出保留规则见
[`03-pattern-composition.md`](03-pattern-composition.md)。设计依据见
[theory/POEA.md §4](../theory/POEA.md)。

#### 3.2.1 Permission composition（Specified — RFC-0001）

> **Status:** Specified by [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) (`accepted`).  
> **Conformance:** Level 2 Core 仅纳入 `ownership`、`rbac` 与 lifecycle guard 的闭合子集。

**模型：单调放开（monotone relaxation）。**

```
allowed_grants(op, r, u) ⇔ ∨_i P_i(op, r, u)   # 已声明的记录级 grant Pattern

effective(op, r, u [, attrs]) ⇔
    State.allows(op, r)
  ∧  WSB.allows(op, r, attrs?)                 # 若启用；细节 §3.2.2
  ∧  allowed_grants(op, r, u)

可见字段值 ⇔ effective(read, r, u) ∧ field_readable(f, u)
```

| 规则 | 级别 |
|------|------|
| 记录级 grant 同操作取 **OR**；新增 grant MUST NOT 使 `allowed_grants` 对既有 `(op,r,u)` 从 true→false | MUST |
| State / WSB **只能收紧** `effective`，不得伪装成记录级 deny | MUST |
| field-security 与记录级正交；不得用字段 ACL 实现记录过滤，反之亦然 | MUST |
| 无任何记录级权限 Pattern → 访问语义 Unspecified；Validate SHOULD `PAT-PERM-002`；Target MUST 文档化默认 | SHOULD / Unspecified |
| grant 参数/展开含 deny、except、revoke 形收紧 → `PAT-PERM-001`；field-security 耦合记录过滤 → `PAT-PERM-003` | MUST |

Level 2 Core 的 grant 源封闭为 `ownership` 与 `rbac-wide`。org-scope、sharing、
stakeholder、permission-propagation、field-security 与 WSB 不属于本 Profile。

**`current_user`（Profile 现行封闭集）：** 生成 Target 只经 `CurrentSubject` 适配器取
`{id, roles}`（[level-2-profile.md §6](level-2-profile.md) L2-AUTH-001）。`org` / `orgs` /
`managed_orgs` 等上下文属性**不在**当前 Profile；它们只出现在本节与 §6 的 **Informative** 示例中，
MUST NOT 据示例扩大该封闭集（扩展须经 Profile 演进，见 [appendix-b §10](appendix-b-open-decisions.md)）。

试金石：[examples/quote-to-cash/README.md §4](../examples/quote-to-cash/README.md)；golden：[conformance/level-2/quote-to-cash/permission-matrix.yaml](../conformance/level-2/quote-to-cash/permission-matrix.yaml)。本节即规范正文；[RFC-0001 §6](../docs/rfcs/RFC-0001-permission-composition-algebra.md) 为决策档案（informative），不得与本节并列作第二份 MUST。

#### 3.2.2 Permission propagation & crosscuts（Specified — RFC-0002）

> **Status:** Specified by [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) (`accepted`).  
> **Conformance:** **Not included in BM Spec 0.3.0-rc.1 Level 2 Core.** 本节记录
> accepted RFC 的后续版本设计，不能据此声明当前 Level 2 能力。

**Record-axis grant sources（扩展 §3.2.1）：** 记录级 `allowed_grants` 的 OR 集合 MAY 包含（在已声明时）：

```
ownership ∨ org-scope ∨ sharing ∨ stakeholder(L2-E∨L2-D) ∨ permission-propagation ∨ rbac-wide
```

新增上述 grant 源 MUST 服从 §3.2.1 单调性。

**L3-P vs L3-C（MUST 互斥）：**

| 符号 | BIR 表达 | 语义 |
|------|----------|------|
| L3-P | 宿主声明 `permission-propagation` | 子实体**保留**授权面；grant 来自源岗位传导 |
| L3-C | master-detail 交互 `controlled_by_parent` | 子实体**无**独立授权面；check/list/subjects 归约到父 |

同一宿主 MUST NOT 同时启用两者；冲突 → `PAT-CONFLICT-001`。

**L2-D（SHOULD）：** `stakeholder` MAY 声明 `derived` / `org_edge_matrix`。推导 MUST NOT 被 Expand 物化为海量用户级任命边。禁止用加宽 `org-scope` 或批写 `sharing` 冒充 L2-D。

**WSB — Write-Scope Binding（横切）：** 对 `create` / `update`：

```
effective(op,r,u,attrs?) ⇔
    State.allows(op, r)
    ∧  WSB.allows(op, r, attrs?)
    ∧  allowed_grants(op, r, u)
```

- WSB 约束拟写属性落在授权范围（与 org-scope **同源范围、不同挂点**）；
- WSB MUST **只能收紧**；MUST NOT 作为记录级 deny 剥夺他人已有的 read（保持单调 OR）；
- 声称「用 WSB 收紧别人的可见性」→ `PAT-PERM-001`。

BIR 形状（informative 候选，挂 `org-scope`）：

```yaml
org-scope:
  via: department_id
  write_scope:
    fields: [department_id]
    # 拟写值须 ∈ current_user 授权组织集
```

完整参数语法 Unspecified；纪律优先于语法。

**SRA 不作为 Pattern（MUST）：** BIR MUST NOT 使用 Pattern 名 `sra`。需求用本小节所列 Pattern / 交互表达；Target MAY 用 SRA 代数实现求值。

| Code | Severity | Condition |
|------|----------|-----------|
| `PAT-CONFLICT-001` | error | `permission-propagation` 与 `controlled_by_parent` 同宿主 |
| `PAT-PERM-001` | error | WSB 或其它构造违反单调性（§3.2.1） |
| `PAT-003` | error | 传导 `role` / 推导 `role` 在源或本字典不可解析 |

本节即规范落点；[RFC-0002 §6](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) 为决策档案（informative），不得并列作第二份 MUST。本节的 L3-P / L3-C / WSB **不在** 0.3.0-rc.1 Level 2 Core 内。

#### 3.2.3 Pattern 事件共享词表（R10）

**一份词表，Pattern 自选子集：**

| 事件名 | 典型消费者 |
|--------|------------|
| `create`, `update`, `delete`, `state_change` | notification、audit-log |
| `view`, `restore` | audit-log（notification MAY 不订阅） |

Pattern MUST NOT 私造未登记事件名；子集 MUST 在 registry / `docs/patterns/` 文档中声明。

#### 3.2.4 field-security 多轴（R4）

| 轴 | 本代语义 | 本代 enforcement |
|----|----------|------------------|
| `readable_by` | 字段读投影 | **已执行**（Expand → DP） |
| mask / exportable / searchable / storage / when / profile | 作者可声明 | **pending** — warning，不升 error |
| `encrypt_at_rest` | 存储加密意图 | **pending** — `KERN-017` warning |

computed 字段引用受限字段时，结果 `readable_by` MUST ⊆ 各引用字段 `readable_by`（实现已检查，见 registry 注释）。

#### 3.2.5 Export 列授权两层（informative）

1. **编译期 L1 读投影交集**：角色对某列无读权限 ⇒ 该列在导出产物中**不存在**（整列裁剪）。
2. **运行时字段授权**：表头可保留，无权限单元格 **置空**（单元格级）。

两种形态 MAY 并存于不同 target / 路径；规范 MUST NOT 只写其中一种为唯一合法形态。

### 3.3 已登记 Pattern（inventory 摘要）

以下 Pattern 在语料中有收敛证据，**语义展开 Unspecified in this version**（除 `crud` 与 §4.2 的 `reporting`）：

| Pattern | 分类 | 证据强度 | 规范状态 |
|---------|------|---------|---------|
| `crud` | 结构 | strong | **Specified** (Level 1, MVP) |
| `master-detail` | 结构 | strong | **Specified**（Level 2 Core）— 依赖 Kernel 强度位 [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) `accepted`；与边强度 `lookup` 互斥 |
| `lookup` | 结构 | strong | **Specified**（Expand 收口见 [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md)）— 字典轴；与 Relation 强度 `lookup` 正交（RFC-0005） |
| `tree` | 结构 | strong | Unspecified |
| `lifecycle` | 流程 | strong | **Specified**（Level 2 Core：field/states/initial/transitions；field_rules 延后） |
| `approval` | 流程 | strong | Unspecified |
| `ownership` | 权限 | strong | **Specified**（Level 2 Core：external principal grant） |
| `org-scope` | 权限 | strong | Unspecified |
| `rbac` | 权限 | strong | **Specified**（Level 2 Core：role × action × standard/all_within_tenant） |
| `field-security` | 权限 | convergent | **Partially specified（R4）** — 记录级 `readable_by` 已投影；其余轴（mask / exportable / searchable / storage / when / profile、`encrypt_at_rest`）本代允许声明，语义见 §3.2.4；未 enforcement 轴 MUST 以 warning 可见（如 `KERN-017`），**MUST NOT 静默丢弃** |
| `sharing` | 权限 | convergent | Unspecified in this version — RFC-0009 已 accepted，但未被 0.3.0-rc.1 Profile 纳入 |
| `audit-log` | 协作 | strong | Unspecified |
| `assignment` | 协作 | strong | Unspecified |
| `notification` | 协作 | strong | Unspecified — 订阅槽 + 事件→收件人规则；权限是前置不是结果（飞书/SF/GitHub 三证）；事件名 MUST 取自 §3.2.3 共享词表之子集；见 [`docs/patterns/notification.md`](../docs/patterns/notification.md)；[`patterns/registry/notification.yaml`](../patterns/registry/notification.yaml)；conformance L2 |
| `stakeholder` | 权限 | convergent | Unspecified（Expand）— 实例具名岗位（BIR）；含 L2-D `derived` / `org_edge_matrix` 子形态；纪律 [§3.2.2](#322-permission-propagation--crosscutsspecified--rfc-0002) / [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) `accepted`；见 [`docs/patterns/stakeholder.md`](../docs/patterns/stakeholder.md) |
| `permission-propagation` | 权限 | convergent | Unspecified（Expand）— 沿关联岗位传导（SRA L3-P）；与 master-detail `controlled_by_parent`（L3-C）互斥；纪律 [§3.2.2](#322-permission-propagation--crosscutsspecified--rfc-0002) / [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) `accepted`；见 [`docs/patterns/permission-propagation.md`](../docs/patterns/permission-propagation.md) |
| `sequence` | 候选（数据族） | strong | Unspecified — 编号掩码 + 按期重置；默认 create，可选绑 lifecycle action；见 [`docs/patterns/sequence.md`](../docs/patterns/sequence.md) |
| `snapshot` | 候选（数据族） | convergent | Unspecified — 交易时点字段副本；与 Expression 主从聚合划界见 inventory；见 [`docs/patterns/snapshot.md`](../docs/patterns/snapshot.md) |
| `document-flow` | 候选（数据族·单据派生） | convergent | Unspecified — G8；一对一派生 + 溯源；族别 `data`（非 `flow`）；见 [`docs/patterns/document-flow.md`](../docs/patterns/document-flow.md)；[schema-prep-open-questions.md](../docs/patterns/schema-prep-open-questions.md)；[appendix-b G8](appendix-b-open-decisions.md)；conformance L3 |
| `import-export` | 候选（数据族） | strong | Unspecified — 批量导入导出、模板、错误报告；格式/版式建议不进 BIR；见 [`docs/patterns/import-export.md`](../docs/patterns/import-export.md)；conformance L3 |
| `attachment` | 数据族 | strong | **档案已补（cap-audit 4.1）** — 见 [`docs/patterns/attachment.md`](../docs/patterns/attachment.md)；[`patterns/registry/attachment.yaml`](../patterns/registry/attachment.yaml) |
| `crud-behaviors` | 结构/纪律 | strong | **档案已补** — delete 语义等；[`docs/patterns/crud-behaviors.md`](../docs/patterns/crud-behaviors.md) |
| `reporting` | 分析 | strong | **Specified（Level 2 可选）** — 运营统计/reporting 能力；展开与诊断见 §4.2；Level Profile [§5.2](level-2-profile.md)；见 [`docs/patterns/reporting.md`](../docs/patterns/reporting.md) |
| `search` | 结构 | strong | **档案已补** — 列表/保存视图动词见 §4.1 actions 闭集；[`docs/patterns/search.md`](../docs/patterns/search.md) |
| `validation` | 结构 | strong | **档案已补** — 谓词迁移见 [04-expressions §4.3](04-expressions.md)；[`docs/patterns/validation.md`](../docs/patterns/validation.md) |
| `webhook` | 集成 | strong | **档案已补** — [`docs/patterns/webhook.md`](../docs/patterns/webhook.md) |
| `sla-escalation` | 候选 | convergent | Unspecified — SN-33 + IN-14 近似；待 ITSM/制造语料复核 |
| `ledger` | 候选（数据族） | convergent | Unspecified — 流水→多桶余额；见 [`docs/patterns/ledger.md`](../docs/patterns/ledger.md)；[`patterns/registry/ledger.yaml`](../patterns/registry/ledger.yaml)；[RFC-0003](../docs/rfcs/RFC-0003-ledger-multi-bucket-balance.md)（`draft`）；语料 [ledger-odoo-erpnext.md](../corpus/systems/ledger-odoo-erpnext.md)；[appendix-b G15](appendix-b-open-decisions.md)；conformance L3 |
| `multi-company` | 候选（数据族·多租户） | strong | Unspecified（Expand）— 数据切分轴；与访问轴 `org-scope`/`sharing`/`rbac` 正交（[RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md)）；`shared_definitions`（实体级）/ `cross_partition` 枚举（EP-13；原 `data_crossing` 布尔已收窄，见 schema-prep D16）；Promote 提案见 [RFC-0006](../docs/rfcs/RFC-0006-multi-company-tenancy.md)（`draft`）；registry [`patterns/registry/multi-company.yaml`](../patterns/registry/multi-company.yaml)；conformance L3 |
| `time-series-aggregate` | 候选（数据族/行业库） | observation | Unspecified — 待 IoT/MES 语料复核（证据等级见 [00-conventions §7](00-conventions.md)） |

完整频次表与候选说明：[corpus/inventory.md §2](../corpus/inventory.md)（含与 Expression 主从聚合、`snapshot`、`audit-log` 的划界）。

**横切关注点（非 Pattern）：** `i18n` / localization **不是**业务 Pattern（无业务不变量、不展开动作/页面）。按 [RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md)（`accepted`）拆分落点：内容 i18n（目录 display、code+name）进 Kernel（新增 `localized_string` 字段类型 + `lookup` 的 `display_i18n` / `code_field` 参数）；结构标签 i18n（entity/field/enum `label`）进 Presentation / Target 层消息目录，不进 BIR。与 `enum` / `lookup` / `reference` 的协调矩阵见该 RFC §6。

---

## 4. Dynamic / Expansion Semantics

Expand Pass MUST 对每个 PatternInstance 执行确定性 IR → IR 展开。

### 4.1 `crud`（Level 1 唯一已指定展开）

**Intent：** 实体具备基本 CRUD 生命周期与访问动作。

**Requires：** 宿主 Entity 至少有 1 个 Field。

**Expansion（normative summary）：** 展开后 IR MUST 包含以下动作词汇（名称 MAY 在 Target Lower 阶段映射）：

- `list`, `create`, `get`, `update`, `delete`

并 MUST 产出 page kinds：`list`、`form`（create/edit 路径可为同 kind 多页）。

**RenderTouches（Pattern → Target 契约）：**

Expand 之后、Render 之前，契约挂在 **CapIR/TIR 语义键**，**不是** Pattern 名到 template 目录的映射。

| render_touches（历史文称 touches，同义） | 落入 TIR | Target 义务 |
|---------|----------|-------------|
| `actions`（**闭集**，非举例）：`list`, `create`, `get`, `update`, `delete`, `derive`, `search_list`, `list_saved_views`, `create_saved_view`, `update_saved_view`, `delete_saved_view`, `run_saved_view` | `endpoints[].actions` | 后端 Target **仅对其声称支持的 Pattern** MUST 在 `registry.yaml` 的 `actions`（及建议的 `action_methods`）覆盖该 Pattern Expand 产出的动词；缺覆盖 MUST 诊断，**MUST NOT 静默** |
| `page_kinds`: list, form | `pages[].kind` | 前端 Target 的前端配方（MVP：`frontend_crud`）MUST 支持；**当前不是** registry 键 |

**禁止：** 以 `templates/<target>/crud/` 或「每个 Pattern 一个 overlay 包」作为规范组织方式。overlays 按语义键分区（`actions/`、`columns/`、`widgets/`…）。

实现：[`internal/pattern/contract.go`](../internal/pattern/contract.go)（`RenderTouches` / `UnionRenderTouches`）；官方 Target 对照测试见 `internal/render/pipeline/pattern_contract_test.go`。

**`presentation_defaults`（Pattern → 默认呈现契约，proposal-grade）：**

> 规范见 [RFC-0011](../docs/rfcs/RFC-0011-pattern-presentation-defaults-and-interaction.md)。以下为摘要。

`presentation_defaults` 与 `render_touches` **并列**于 registry 顶层，但职责不同：

- `render_touches` = "会碰哪些 IR 语义键"（`actions` / `page_kinds`，封闭集）；
- `presentation_defaults` = "这些 IR 上的默认呈现值"，由 **presentation 维护人**编辑，**BM 维护员不碰**（BIR 只声明 `patterns: [crud]`）。

键集合（仅呈现维度，MUST NOT 改业务语义）：`default_list_columns` / `default_form_fields` / `default_emphasis` / `default_groups`。引用 BIR 数据用 `host.` 通配前缀（展开解析为具体实体字段）+ `compose` 机制。

**生成层级（单向投影）：** `presentation_defaults` → Expand 进 normalized BIR → 编译器投影 `presentation.default.yaml` → 与 `presentation.user.yaml` 结构化三路合并 → 最终 PS。默认 PS **必须**经 normalized BIR 一致点，不得绕开 Expand 直接读 registry。

**优先级链：** `user PS > pattern presentation_defaults > BIR hints`（与 RFC-0010 §6.3 接力）。

**Interaction 正交边界：** `presentation_defaults` 可引用 Interaction Pattern（`patterns/interaction/*.yaml`，组件间影响），但页面级 layout（master-detail-edit 等）属 **presentation 的 layout 维度**，归 PS 管辖，与 Interaction Pattern 正交（详见 RFC-0011 §5）。

示例见 [`patterns/registry/crud.yaml`](../patterns/registry/crud.yaml) 的 `presentation_defaults` 段。

**Invariants：**

- 每个动作 MUST 可追溯到宿主 Entity；
- 删除行为 **Unspecified in this version**（soft-delete vs hard-delete）。

### 4.2 `reporting`（Level 2 可选）

> **Status:** Specified（optional）— [RFC-0018](../docs/rfcs/RFC-0018-reporting-metrics-breakdown.md) 为决策档案（Informative）；符合性锚点为 [level-2-profile.md §5.2](level-2-profile.md) 的 `L2-RPT-*`。本节定义声明与展开语义，与 Profile 不构成两份独立真值：参数与展开细节以本节为准，Level 2 符合性判定以 Profile 为准。

**Intent：** 宿主实体声明结构化查询能力：metrics（闭集聚合）、ranges（命名时间窗）、dimensions（分组轴）与 breakdowns（metric × dimension 引用）。聚合与分桶的方言拼写归 target 词汇表（`storage.aggregates` / `storage.buckets`），不在本节定义。

**Requires：** 无。`reporting` 可与任意实体组合；宿主无 `crud` 时 `PAT-RPT-WARN-001` 为 reserved warning，当前不抛出，不构成展开前置。

**Expansion（normative summary）：**

1. **参数面封闭。** `params` 只接受 `metrics`、`ranges`、`dimensions`、`breakdowns`、`filters`、`max_page_size`、`sort_fields`。未知参数、类型错误与同名重复 Pattern 实例 MUST 报 `PAT-002`；子结构 MUST 只接受 registry 声明的键。
2. **metrics ↔ ranges 互存。** 声明 metrics 而 ranges 为空 MUST 报 `PAT-RPT-022`；声明 ranges 而 metrics 为空 MUST 报 `PAT-RPT-023`。
3. **标识符。** `metrics[].name`、`ranges[].name`、`dimensions[].name`、`breakdowns[].name` MUST 匹配 `^[a-z][a-z0-9_]*$`；metric 名与 range 名 MUST 分别在宿主内唯一，dimension 与 breakdown 名 MUST 在各自列表内唯一（`PAT-RPT-004/005/012/020/021`）。
4. **可见性不变。** `reporting` MUST NOT 注入 `field_grants` 或扩大字段可见性；只有权限 Pattern 控制 `readable_by`。消费字段的 L1 裁剪检查见 [level-2-profile.md §5.2](level-2-profile.md)（`PAT-RPT-028`）。

**Metrics（MUST）：**

- 每个 metric MUST 恰取一种形式：`agg` + `field`，或 `expression`；两者同时声明或都缺失 MUST 报 `PAT-RPT-003`。
- `agg` MUST ∈ `count | count_distinct | sum | avg | median | min | max`；越界 MUST 报 `PAT-RPT-003`。
- `count` MUST NOT 声明 `field`；其余 agg MUST 声明 `field`（`PAT-RPT-007`）。
- `field` MUST 解析到宿主字段（`PAT-RPT-001`）。
- `count_distinct` MUST 作用于 `reference` 或 `enum` 字段（`PAT-RPT-009`）。`sum` / `avg` / `median` MUST 作用于数值字段（`integer`、`bigint`、`decimal`、`money`、`quantity`）（`PAT-RPT-010`）。`min` / `max` 不设类型门。
- `date_field` MAY 省略，缺省为 `created_at`。声明值或缺省锚点 MUST 为 `date` / `datetime` 字段；托管系统列 `created_at` / `updated_at` 即使未在实体中声明，也 MUST 作为合法锚点，除非实体显式声明同名字段且其类型不是 `date` / `datetime`（`PAT-RPT-008`）。
- `unit` 是结果呈现的不透明标签，MUST NOT 触发换算或量纲校验。
- `filter` 是度量口径（WHERE 级），操作子 MUST ∈ `equals | not_equals | one_of | is_empty | is_not_empty | is_true | is_false | greater_than | less_than`；`ref_is_sentinel` MUST NOT 出现。`field` MUST 解析到宿主字段；`greater_than` / `less_than` MUST 作用于数值或时态字段；`equals` / `not_equals` / `one_of` / `greater_than` / `less_than` MUST 携带 `values`。违反任一条件 MUST 报 `PAT-RPT-011`。
- `expression` MUST 与 `agg` / `field` 互斥；MUST 先经共享 CEL 检查器（`EXPR-TYPE-001` / `EXPR-REF-001`），结果类型 MUST 为整数；在 CEL→SQL 投影器落地前，声明 expression metric MUST 以 `EXPR-PROJ-001` 拒绝整次编译。MUST NOT 静默降级、MUST NOT 回退到隐含聚合。

**Ranges（MUST）：**

- `kind` MUST ∈ `calendar | rolling`，缺省 `calendar`（`PAT-RPT-025`）；`period` MUST ∈ `day | week | month | year | all`（`PAT-RPT-024`）。
- `kind: rolling` MUST 声明正的 `window_days`（`PAT-RPT-026`），且 MUST NOT 声明非零 `offset`（`PAT-RPT-019`）。
- 非零 `offset` MUST 仅用于 `calendar` 且 `period != all`（`PAT-RPT-018`）；它 MUST 将窗口的 `from` 与 `to` 平移同一整期，MUST NOT 扩窗。
- 窗口语义 MUST 为半开区间 `[from, to)`。
- 跨宿主同名 range 的 `kind`、`period`、`window_days`、`offset` MUST 逐字段相等；否则 MUST 报 `PAT-RPT-027`。该检查 MUST 在 Pattern 展开后、Lower 之前完成。

**Dimensions（MUST）：**

- 三种模式 MUST 互斥：自有字段、`bucket`、`via`。`via` 与 `bucket` 同时声明 MUST 报 `PAT-RPT-002`。
- 自有字段模式（无 `via` / `bucket`）MUST 仅用于 `enum` 或 `boolean` 字段（`PAT-RPT-017`）。
- `bucket` MUST ∈ `day | week | month | quarter | year`，且字段 MUST 为 `date` / `datetime`（`PAT-RPT-013`）。
- `via` 的每一跳 MUST 为 `reference` 字段且 MUST 为 many-to-one；链深 MUST ≤ 4；终端的 `field` MUST 在 via 目标实体上解析。首跳不在宿主、跳不是 `reference`、链不落地或深度越界 MUST 报 `PAT-RPT-002`。

**Breakdowns（MUST）：**

- `metric` MUST 引用同一宿主的 `metrics` 项（`PAT-RPT-014`）；`group_by` MUST 引用同一宿主的 `dimensions` 项（`PAT-RPT-015`）。跨宿主引用在本声明模型下不可表达（`PAT-RPT-016` 为 reserved）。

**Diagnostics：** 本节涉及 `PAT-RPT-001..028`（`006`、`016` reserved）、`EXPR-PROJ-001` 与 `PAT-RPT-WARN-001`（reserved）。条件与级别以本节与 registry 为准，码义以 [`internal/diagnostic/codes.go`](../internal/diagnostic/codes.go) 为准。

### 4.3 其他 Pattern

**Unspecified in this version.** 展开规格待 RFC，参数蓝本见语料（如 WD-20~25 对 approval）。

---

## 5. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `PAT-001` | error | 未知 Pattern 名 |
| `PAT-002` | error | params 类型或必填项不满足 |
| `PAT-003` | error | requires 前置条件不满足（含传导/推导 role 不可解析，见 §3.2.2） |
| `PAT-CONFLICT-001` | error | Pattern 组合冲突且无交互规则（含 L3-P ↔ L3-C 同宿主，见 §3.2.2） |
| `PAT-PERM-001` | error | grant / WSB 违反单调性（§3.2.1 / §3.2.2） |
| `PAT-INV-001` | error | 展开后不变量验证失败 |

上表只列 Pattern 层的通用码。各 Pattern 的条件专属码（如 `PAT-VAL-*`、`PAT-ATTC-*`、`PAT-WB-*`、`PAT-DG-001`）由 [`patterns/registry/`](../../patterns/registry/) 对应文件的 `diagnostics:` 块声明条件与级别。码的现行状态（`active` / `reserved`）以 `internal/diagnostic/codes.go` 为准：`reserved` 表示号位与含义已固定、但当前没有抛出点，**不构成**任何 Level 的符合性要求。

---

## 6. Examples

**Example（Informative）— 组合声明：**

```yaml
entities:
  - name: Customer
    label: 客户
    fields: [...]
    patterns:
      - crud
      - ownership
      - lifecycle:
          states: [潜在, 跟进中, 成交, 流失]
```

`master-detail`、`lifecycle`、`ownership` 与 `rbac` 是 Level 2 Core；
下例中其它 Pattern 仍是延后项。

**Example（Informative）— Quote-to-Cash 权限与流程组合：**

完整 Model 参考见 [examples/quote-to-cash/business.model.yaml](../examples/quote-to-cash/business.model.yaml)；L2 IR 见 [business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml)。SalesOrder 片段：

> **Informative only.** 下列示例中的 `approval`、`org-scope`、`sharing` 与
> `current_user.managed_orgs` **均不在** Level 2 Profile；Profile 现行 `current_user`
> 封闭集为 `{id, roles}`（[level-2-profile.md §6](level-2-profile.md)）。示例不得作为符合性依据。

```yaml
patterns:
  - crud
  - master-detail: { child: OrderLine, cascade_delete: true }
  - lifecycle:
      field: state
      states: [draft, pending_approval, confirmed, cancelled]
      initial: draft
      transitions:
        - { from: draft, to: pending_approval, action: submit }
        - { from: pending_approval, to: confirmed, action: confirm }
        - { from: draft, to: cancelled, action: cancel }
  - approval:
      when: "grand_total > 50000"
      approver_role: sales_manager
      freeze_on_submit: true
  - ownership: { field: owner }
  - org-scope:
      roles:
        - role: sales_manager
          predicate: "sales_org in current_user.managed_orgs"
  - sharing:
      via: RecordShare
      predicate: "current_user.id in shared_with"
  - rbac:
      roles:
        - role: general_manager
          actions: { read: all_within_tenant }
```

Conformance 待 RFC 项见 [conformance/level-2/quote-to-cash/manifest.yaml](../conformance/level-2/quote-to-cash/manifest.yaml) 与 [level-3/](../conformance/level-3/quote-to-cash/manifest.yaml)。

---

## 7. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| PatternInstance 引用语法 | MUST | MUST | MUST |
| `crud` 展开 | MUST | MUST | MUST |
| `reporting`（Level 2 可选） | — | **可选 MUST**（[§4.2](#42-reportinglevel-2-可选)） | 同左 |
| 结构族 Pattern | — | **Unspecified** | **Unspecified** |
| 权限族 Pattern | — | **Unspecified** | **Unspecified** |
| 流程族 Pattern | — | **Unspecified** | **Unspecified** |
| Pattern 组合代数 | — | **权限细则 MUST**（[§3.2.1](#321-permission-compositionspecified--rfc-0001)；RFC-0001）；L3-P/L3-C/WSB 纪律 MUST（[§3.2.2](#322-permission-propagation--crosscutsspecified--rfc-0002)；RFC-0002）；全族组合通则仍 informative | 同左 |
| `workflow` 自由编排（图进 BIR） | — | — | **不入库** — 边界见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)；引擎实现 `approval` 属 Target |

---

## 8. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| Pattern 六元组 | POEA §2 | — | — | — |
| crud | universal | — | business.ir.schema.yaml | testdata/crm/, conformance/level-1/quote-to-cash/ |
| master-detail | SF-03, EN-04 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md)（强度位）；Expand pending | — | conformance/level-2/quote-to-cash/manifest.yaml |
| lookup | DL-06, SF-03 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md)（双轴）；Expand 收口 [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) | — | — |
| 组合代数 | POEA §4 | [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) accepted | — | conformance/level-2/quote-to-cash/permission-matrix.yaml |
| L3-P / L3-C / WSB / L2-D 纪律 | SRA；SF-25 | [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md) accepted | — | packages/sra-schema/golden/（informative） |
| sla-escalation | SN-33 | pending | — | — |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
