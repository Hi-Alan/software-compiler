# Field-security Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-20
> **Authority:** yes（`field-security` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/field-security.yaml`](../../patterns/registry/field-security.yaml)  
> Scope: Business Pattern / access / proposed Level 2
>
> **实现状态**：`readable_by` 子集已接入编译器（`internal/pattern/field_security.go`），投影 `capir.EntityCapabilities.field_grants`，作为 Data Projection 的授权输入。`writable_by`/`mask`/`exportable`/`searchable`/`storage`/`when`/`profiles` 维度仍未投影。

## 应用场景

`field-security` 表达「指定字段的多维安全约束」——可见性（readable/writable）、降级呈现（mask）、导出控制（exportable）、搜索控制（searchable）、物理存储（storage）、状态驱动可见性（when）、可复用安全模板（profiles）。典型说法是「成本价仅财务可见」（OD-33、SF-24、Quote-to-Cash 规则 8）或「SSN 客服只看末四位、不可导出、不可模糊搜索、必须加密存储」或「预算明细在审批中仅审批人可见」，常称 FLS（Field-Level Security）。

它适合以下场景：

- 对象级已允许 `read`/`update`，但仍需隐藏或锁住个别敏感字段；
- 同一字段在不同角色面前呈现不同粒度（全文 / 部分掩码 / 占位符 / 不可见）；
- 字段可在 UI 可见但禁止出现在批量导出中（PII 合规）；
- 字段可看但不可搜索，或仅允许精确匹配、禁止模糊搜索；
- 字段需声明物理层加密存储意图（不影响运行时授权，影响 DDL 生成）；
- 字段可见性随生命周期状态变化（草稿→审批→批准）；
- 多个字段共享同一套安全配置，允许逐字段微调；
- 与 [`rbac`](rbac.md) 对象轴、[`ownership`](ownership.md) / [`org-scope`](org-scope.md) / [`sharing`](sharing.md) 记录轴**正交叠加**（SF-24）。

它不适合：

- 本部门 / 组织切片的**整行**可见——那是 [`org-scope`](org-scope.md)；
- 对象级能否 create/read/update——那是 [`rbac`](rbac.md)；
- 单槽属主——那是 [`ownership`](ownership.md)；
- 单条例外分享整行——那是 [`sharing`](sharing.md)（G10）；
- 审批中冻结整单编辑——那是 [`lifecycle`](lifecycle.md) `field_rules`（可与本 Pattern **合取**，见下文）。

**易混句：** 能 `read` 这条 `Product` ≠ 能看见 `cost_price`；记录通过之后 FLS 仍可挡字段。

## BIR 包络 vs 租户配置（一级原则样板）

本 Pattern 是 [BM-SPEC §1.5](../../theory/BM-SPEC.md) / [appendix-b X7](../../spec/appendix-b-open-decisions.md) 的**第一个完整样板**（含双姿态）。

### product 姿态（Quote-to-Cash（[Q2C](../abbreviations.md#q2c)）默认）

| 进 BIR（不变） | 租户管理员（个性化） |
|----------------|----------------------|
| 哪些字段敏感；字段 ↔ 敏感域 | 域 / 字段矩阵上勾选哪些 L1 角色 |
| `recommend` 种子角色集；可选 `floor` / `ceiling` | `admin: overlay` 增删角色（不得破 ceiling、不得去掉 floor） |

```text
effective_readable = clamp(floor ∪ admin_overlay ∪ recommend?, ceiling?)
```

`readable_by` / `writable_by` = **产品 recommend（种子）**，**不是**租户终态封闭白名单。客户新增「成本审计员」→ 管理员在 FLS UI 勾选，**不改 BIR**。

### 双姿态

| 姿态 | `readable_by` 含义 | 无显式 `admin` 时 | Expansion |
|------|-------------------|-------------------|-----------|
| **product** | recommend | 继承 → `overlay` | 投影 overlay 配置面 + 包络 |
| **embedded** | **封闭终态** | 继承 → `off` | 静态 field_grants；**不**投影 overlay UI |

项级 `admin` 覆盖姿态默认。实现同构见 [`packages/sra-laravel/docs/USAGE.md`](../../packages/sra-laravel/docs/USAGE.md) 的 `floor` / `recommend` / `ceiling` / `admin: overlay|off`（字段 ACL 首版尚未落地，语义对齐）。

## 多维控制

一个字段的安全关切不止「谁能看 / 谁能写」。本 Pattern 将字段级安全声明拆为七个正交维度，全部在同一个 `fields[]` 项中声明：

| 维度 | 参数 | 回答的问题 | 正交于 |
|---|---|---|---|
| **可见性** | `readable_by` / `writable_by` | 哪些角色能看/写这个字段的完整值？ | 记录轴、对象轴 |
| **降级呈现** | `mask` | 无权限（或部分权限）的角色看到什么？ | readable_by 决定「能不能看」，mask 决定「看到什么形态」 |
| **导出控制** | `exportable` | 字段值能否出现在 CSV/Excel/报表导出中？ | 可在 UI 可见但不可导出（PII 合规常见） |
| **搜索控制** | `searchable` | 字段能否作为搜索/筛选条件？精确匹配与模糊搜索分别控制 | 可在 UI 可见但不可搜索 |
| **物理存储** | `storage` | 字段是否需要加密存储？数据分类标签？ | 不影响运行时授权，仅影响 DDL/部署生成 |
| **状态驱动** | `when` | 不同生命周期状态下，可见性是否收紧？ | 外层 readable_by 为 ceiling，when 分段收紧 |
| **模板复用** | `profiles` / `profile` | 多字段共享同一套安全配置？ | 声明层引用+覆盖，不影响语义 |

### 维度间的子集不变量

`exportable` 和 `searchable` 的角色列表 MUST ⊆ `readable_by`。逻辑：你不能导出/搜索一个你看不见的字段。`false`（完全禁止）始终合法——它是比 readable 更严的约束。

`when[].readable_by` MUST ⊆ 外层 `readable_by`。逻辑：状态分段只能收紧可见性，不能放宽。`when[].writable_by` 同理。

**「不可读者不可写」不变量（双层定价）：** 有效可写集 ⊆ 有效可读集，拆为两层写死——

1. **编译期可验（MUST，`PAT-INV-001`）：** BIR 内 `writable_by ⊆ readable_by`（经 profile 展开后），且包络满足 `floor` 的可写侧 ⊆ `ceiling` 的可读侧；
2. **配置面 Target 契约（MUST）：** product/overlay 姿态下编译期终态在租户侧，Expand 后编译器**不可静态验证**终态——凡投影 FLS 配置面的 Target，overlay 保存时 MUST 拒绝使 `effective_writable ⊄ effective_readable` 的修改（终态校验义务作为显式契约移交配置面，而非声称编译器能兑现）。

**ceiling 单轴：** `ceiling` 是**单一角色集同时封顶可读与可写**——`writable ⊆ readable ⊆ ceiling` 传递封顶（可写 ceiling ≜ 可读 ceiling），不设两轴各自独立的 ceiling（否则双层不变量多一个可违反的自由度）。

**computed/expression 字段引用禁令（MUST，`PAT-003`）：** computed / expression / formula 字段 MUST NOT 引用受本 Pattern 约束的字段，**除非**该结果字段显式继承被引用字段的全部约束（结果字段 `readable_by` ⊆ 各被引用字段 `readable_by` 的交集）。引用图是静态的，编译期可机械检查。理由（WD-32，与 SF「FLS 全栈生效」互证）：不加此禁令，用户可把 `cost_price` 拼进一个所有人可读的 formula 字段绕过 FLS。完整的「安全性沿引用派生」仍列扩展候选；本禁令是先堵真实绕过路径的最小不变量。

### mask 的语义

`mask` 不是 `readable_by` 的子状态，而是**降级呈现策略**：

- `mask.default`：角色不在 `readable_by` 中时的默认处理（`omit` | `null_mask` | `error`）。
- `mask.rules[]`：为特定角色指定降级策略，而非完全拒绝。例如 support 不在 `readable_by` 中，但通过 mask rule 可以看到末四位。

求值顺序：先查 `readable_by`——如果角色在列表中，看到完整值，mask rules 不生效。如果角色不在 `readable_by` 中，查 `mask.rules`——匹配到则按策略降级呈现。都未匹配则走 `mask.default`。

### storage 的定位

`storage` 声明物理层意图（加密、密钥引用、数据分类），**不参与运行时授权计算**。它放在 field-security 而非另建 pattern 的理由是：开发者查看一个字段的安全性时，希望在一个声明点看全所有关切。但它在 Expansion 中走独立的 codegen 路径（DDL annotation），不进入 `field_grants` 的授权求值。

### 状态驱动的可见性（`when`）

某些字段的可见性随生命周期状态变化：提案在草稿阶段协作者都能看，审批中只有审批人可见，批准后才全面公开。`when` 参数实现这种状态分段可见：

```yaml
fields:
  - field: budget_detail
    readable_by: [project_team, approver]  # 外层 = ceiling（全状态最大可见集）
    when:
      - state: [draft, revision]
        readable_by: [project_team]        # 草稿/修订：仅项目组
      - state: [review]
        readable_by: [approver]            # 审批中：仅审批人
      # approved 状态：未列在 when 中 → 回退到外层 [project_team, approver]
```

**求值规则：** 外层 `readable_by` 是 ceiling（最大可见集）。当宿主实体处于 `when[].state` 列出的状态时，该条目的角色列表**替换**外层列表。未覆盖的状态回退到外层。

**不变量：** `when[].readable_by` MUST ⊆ 外层 `readable_by`（只能收紧，不能放宽）。`when` 条目 MUST 符合 `permission_predicate` 子集（RFC-0012 §6.1：正合取、禁否定、不得当记录过滤器）。

**与 lifecycle 的关系：** `when` 引用 lifecycle 定义的状态名（宿主必须有 lifecycle pattern）。lifecycle `field_rules` 管**可写性**随状态变化，field-security `when` 管**可见性**随状态变化。两者合取时更严者生效。

### 可复用安全模板（`profiles`）

多个字段安全设置完全相同时，逐字段复制声明既冗长又易出错。`profiles` 提供可复用的安全模板：

```yaml
# 顶层定义模板
profiles:
  - name: pii_full
    readable_by: [finance]
    mask:
      default: omit
      rules:
        - roles: [support]
          strategy: partial
          reveal: { mode: last_n, count: 4 }
    exportable: false
    searchable:
      exact: [finance]
      fuzzy: false
    storage:
      encrypt_at_rest: true
      key_ref: "vault://pii-key"
      classification: PII

# 字段引用模板
fields:
  - field: ssn
    profile: pii_full
  - field: passport
    profile: pii_full
  - field: bank_account
    profile: pii_full
    searchable:
      exact: [finance, auditor]  # 覆盖 profile 中的 searchable.exact
      fuzzy: false
```

**展开语义：** `profile` 先填充默认值，字段级显式声明**覆盖**（replace）profile 中的对应维度。这和 `config_posture` 的继承逻辑一致——近处优先。覆盖后的有效值仍须满足所有不变量（如 exportable ⊆ readable_by）。

**与其他复用机制的关系：**

- **字段组**（EN-31）：多个字段共享同一个安全声明 → 侧重「哪些字段归一组」
- **安全域**（WD-30）：一个域映射到多个字段 → 侧重「域→字段集→角色」
- **profiles**（本机制）：可复用的安全配置模板 → 侧重「配置复用，允许逐字段覆盖」

profiles 最轻量，不需要引入域的概念，纯粹是声明层面的引用+覆盖。字段组和安全域可以在 profiles 之上再加。

## 业务需求

一个可移植的字段安全模式至少需要确定：

- 哪个 Entity 声明 field-security；
- 哪些字段受约束；
- 宿主/模型的 `config_posture`（或 Target 默认）；
- product：recommend / 可选 floor/ceiling；embedded：封闭角色列表；
- 可读是否默认蕴含可写（本版默认否）；
- 未授权时的降级呈现策略（mask default + per-role rules）；
- 导出控制（是否允许出现在批量导出中）；
- 搜索控制（精确匹配 / 模糊搜索 分别的角色约束）；
- 物理存储意图（加密、密钥引用、数据分类）；
- 状态驱动的可见性（哪些生命周期状态下可见性收紧）；
- 可复用安全模板（多字段共享配置、允许逐字段覆盖）；
- 与对象轴 / 记录轴 / 状态机字段规则如何叠加。

## 解决方案

### product 蓝本（Quote-to-Cash）

列表为 **recommend**：

```yaml
# config_posture: product   # 根元数据或 Target 默认
- name: Product
  fields:
    - { name: name, type: string, required: true }
    - { name: list_price, type: money, label: 标准价 }
    - name: cost_price
      type: money
      label: 成本价
      security: finance_only   # 敏感域别名：字段↔域进 BIR；域↔角色可运行时扩展
  patterns:
    - name: crud
    - name: lookup
    - name: field-security
      params:
        fields:
          - field: cost_price
            readable_by: [finance, general_manager]  # = recommend
            # writable_by 省略；read_implies_write 默认 false
            # 可选显式包络（proposal）：
            # floor: [finance]
            # ceiling: [finance, general_manager, cost_auditor]
            # admin: overlay   # 可省略：继承 product → overlay
```

### embedded 蓝本（同一语法，封闭终态）

```yaml
# config_posture: embedded
- name: Product
  patterns:
    - name: field-security
      params:
        fields:
          - field: cost_price
            readable_by: [finance, general_manager]  # = 编译期封闭终态
            # admin: off   # 可省略：继承 embedded → off
```

### 多维蓝本（PII 字段：SSN）

```yaml
- name: Customer
  fields:
    - { name: name, type: string }
    - name: ssn
      type: string
      label: 社会安全号
  patterns:
    - name: field-security
      params:
        fields:
          - field: ssn
            readable_by: [finance, support]
            # 降级呈现：无权限默认 omit；support 看末四位
            mask:
              default: omit
              rules:
                - roles: [support]
                  strategy: partial
                  reveal:
                    mode: last_n
                    count: 4
            # 导出控制：任何人不可导出
            exportable: false
            # 搜索控制：finance 可精确匹配，模糊搜索全禁
            searchable:
              exact: [finance]
              fuzzy: false
            # 物理存储：加密 + 密钥引用 + 数据分类
            storage:
              encrypt_at_rest: true
              key_ref: "vault://pii-ssn-key"
              classification: PII
```

### 状态驱动蓝本（`when`）

```yaml
- name: Proposal
  fields:
    - { name: title, type: string }
    - name: budget_detail
      type: money
      label: 预算明细
  patterns:
    - name: lifecycle
      params:
        states: [draft, revision, review, approved]
        # ...
    - name: field-security
      params:
        fields:
          - field: budget_detail
            readable_by: [project_team, approver]  # 全状态最大可见集
            when:
              - state: [draft, revision]
                readable_by: [project_team]        # 草稿/修订：仅项目组
              - state: [review]
                readable_by: [approver]            # 审批中：仅审批人
              # approved：回退到外层 [project_team, approver]
```

### 模板复用蓝本（`profiles`）

```yaml
- name: Customer
  fields:
    - { name: name, type: string }
    - { name: ssn, type: string }
    - { name: passport, type: string }
    - { name: bank_account, type: string }
  patterns:
    - name: field-security
      params:
        # 顶层定义可复用模板
        profiles:
          - name: pii_full
            readable_by: [finance]
            mask:
              default: omit
              rules:
                - roles: [support]
                  strategy: partial
                  reveal: { mode: last_n, count: 4 }
            exportable: false
            searchable:
              exact: [finance]
              fuzzy: false
            storage:
              encrypt_at_rest: true
              key_ref: "vault://pii-key"
              classification: PII
        # 字段引用模板，允许逐字段覆盖
        fields:
          - field: ssn
            profile: pii_full
          - field: passport
            profile: pii_full
          - field: bank_account
            profile: pii_full
            searchable:
              exact: [finance, auditor]  # 覆盖 profile 中的 searchable.exact
              fuzzy: false
```

Expand 产生字段级 Capability IR 候选：

- 校验 `fields[].field` 存在于宿主；
- 解析旁注 `security:` 为敏感域（及默认 recommend / 终态种子）；
- 解析 `config_posture` 与项级 `admin`（无显式则姿态默认）；
- 解析 `profiles[]` 命名模板；展开 `fields[].profile` 引用为默认值，字段级声明覆盖（近处优先）；
- 写入每字段的角色集 / floor / ceiling / `admin` 意图；
- 写入每字段的 mask default + per-role 降级规则；
- 写入每字段的 exportable 约束（默认继承 readable_by）；
- 写入每字段的 searchable exact/fuzzy 约束；
- 写入每字段的 storage 物理声明（不影响授权，仅 DDL codegen）；
- 写入每字段的 `when` 状态分段可见性覆盖（外层为 ceiling，when 条目收紧）；
- **product / overlay：** 投影剔除/掩码意图 **及** Target overlay 配置面；
- **embedded / off：** 仅静态 field_grants；**不**投影 overlay UI。

**不**注入记录级 grant；**不**修改 ownership / org-scope 谓词；**不**替代 rbac 对象矩阵。product 下**不**把租户终态角色表写进 BIR；embedded 下封闭列表**即**编译期终态。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `fields` | list | **是** | — | 非空；每项约束一个字段 |
| `fields[].field` | Field name | **是** | — | 宿主已有字段 |
| `fields[].profile` | string | 否* | — | 引用 `profiles[]` 中的命名模板；字段级声明覆盖 profile 值 |
| `fields[].readable_by` | role[] | 否* | — | product = recommend；embedded = 封闭终态 |
| `fields[].writable_by` | role[] | 否* | — | 同上，可写侧 |
| `fields[].floor` | role[] | 否 | — | 产品硬要求；overlay 时管理员不可取消（proposal）。**单轴**：可写 floor ⊆ 可读 ceiling |
| `fields[].ceiling` | role[] | 否 | — | 上界；overlay 时管理员不可越权（proposal）。**单轴封顶**：`writable ⊆ readable ⊆ ceiling`，可写 ceiling ≜ 可读 ceiling |
| `fields[].admin` | `overlay` \| `off` | 否 | **继承 `config_posture`** | `off` = 仅用 BIR 列表/floor，不读运行时矩阵 |
| `fields[].mask` | object | 否 | `{default: omit}` | 降级呈现策略：default（无权限时行为）+ per-role rules |
| `fields[].mask.default` | `omit` \| `null_mask` \| `error` | 否 | `omit` | 无权限角色的默认处理 |
| `fields[].mask.rules[]` | list | 否 | — | 每项含 roles + strategy(partial\|full_placeholder) + 可选 reveal |
| `fields[].exportable` | `false` \| role[] \| `inherit_readable` | 否 | `inherit_readable` | 导出控制；false=禁止导出；role[] ⊆ readable_by |
| `fields[].searchable` | object \| `inherit_readable` | 否 | `inherit_readable` | 搜索控制；含 exact 和 fuzzy 两个子维度 |
| `fields[].searchable.exact` | `false` \| role[] \| `inherit_readable` | 否 | `inherit_readable` | 精确匹配搜索角色约束 |
| `fields[].searchable.fuzzy` | `false` \| role[] \| `inherit_readable` | 否 | `inherit_readable` | 模糊/部分搜索角色约束 |
| `fields[].storage` | object | 否 | — | 物理存储声明（不影响授权） |
| `fields[].storage.encrypt_at_rest` | boolean | 否 | — | 是否要求列级加密 |
| `fields[].storage.key_ref` | string | 否** | — | 加密密钥引用（encrypt_at_rest=true 时必填） |
| `fields[].storage.classification` | string | 否 | — | 数据分类标签（PII/PCI/PHI 等） |
| `fields[].when` | list | 否 | — | 状态驱动可见性覆盖；每项含 state + readable_by/writable_by/mask |
| `fields[].when[].state` | state[] | **是** | — | 生命周期状态列表（宿主须有 lifecycle pattern） |
| `fields[].when[].readable_by` | role[] | 否 | — | 该状态下的可见角色；MUST ⊆ 外层 readable_by |
| `fields[].when[].writable_by` | role[] | 否 | — | 该状态下的可写角色；MUST ⊆ 外层 writable_by |
| `fields[].when[].mask` | object | 否 | — | 该状态下的降级呈现覆盖；schema 同 fields[].mask |
| `profiles` | list | 否 | — | 可复用安全模板列表 |
| `profiles[].name` | string | **是** | — | 模板唯一名称 |
| `profiles[].readable_by` 等 | 同 fields[] 各维度 | 否 | — | 模板提供的默认安全配置 |
| `read_implies_write` | boolean | 否 | **`false`** | 为 true 时可读并入可写 |
| 字段旁注 `security:` | domain alias | 便捷 | — | **敏感域**名；product 下域成员可运行时扩展 |

\* 每项至少具备 `profile`、`readable_by`、`writable_by` 之一（旁注展开后计入）。
\*\* `key_ref` 在 `encrypt_at_rest: true` 时必填（`PAT-002`）。

未列入 `fields` 的字段：不受本 Pattern 约束（仅受对象级 rbac 等约束）。字段名不存在 → `PAT-003`。空 `fields` → `PAT-002`。

**`when` 参数约束（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md) §6.1）：** `fields[].when` 条件参数 MUST ⊆ `permission_predicate` 子集（正合取、禁否定），且只能收紧本字段可见性（替换外层角色列表为子集），MUST NOT 当记录过滤器（`PAT-PERM-003`）。`when[].state` MUST 引用宿主 lifecycle 中定义的有效状态。

**不可读者不可写**（不变量，双层定价）：编译期可验层——BIR 内（经 profile 展开后）`writable_by ⊆ readable_by`，且可写 floor ⊆ 可读 ceiling（`PAT-INV-001`）；配置面契约层——overlay 保存时 Target MUST 拒绝使有效可写集超出有效可读集的修改（见「维度间的子集不变量」）。

**敏感域旁注与显式项双入口合并：** 同一字段既有 `security:` 旁注域又在 `fields[]` 显式列出时，**显式项覆盖域默认**（近处优先，与 profile 覆盖同律）；域成员表（product 下运行时可扩展）与 **embedded 姿态互斥**——embedded 下域成员表 MUST 不可变，否则「封闭终态」承诺破产（同挂 → `PAT-002`）。

**报表/导出通道同源 FLS（MUST）：** 批量导出、报表、聚合视图等所有取数通道 MUST 与交互式 UI 同源执行本 Pattern 约束（SF FLS 全栈生效与 WD-32 互证）；Unspecified 收窄为「未覆盖通道的**检测机制**」（如何发现旁路通道），而非语义本身。`exportable` 参数控制「能否出现在导出中」这一更细粒度。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6：

> `field-security` → **横切，与 SRA 正交**

它不是 L1 / L2 / L3「境」，不参与干系人边或组织切片求值；在「对象允许 ∧ 记录允许」之后裁剪字段面。岗位/角色码与 `config_posture` 见 BM-SPEC §1.5。

```text
对象轴:  rbac
记录轴:  ownership ∨ org-scope ∨ sharing ∨ rbac-wide-grant?
字段轴:  field-security          ← 本 Pattern（姿态决定 recommend+overlay 或静态封闭）
```

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| Odoo 字段 groups | OD-33 | 单字段标注；未授权从视图/API 移除；groups 成员可配 |
| SF FLS | SF-24 | 与对象 / 记录轴正交；Profile/Permission Set 为管理员配置面 |
| ERPNext Permission Level | EN-31 | **字段组**编号再授权——扩展 |
| Workday Security Domain | WD-30 | 域批量授权——敏感域形态 |
| SN 字段 ACL 先于表 | SN-20 | 求值顺序：字段约束不可被「表级允许」吞掉 |
| 表达式结果派生 | WD-32 | 引用受限字段时结果字段安全性——扩展 |
| sra-laravel | — | 首版**未**实现字段 ACL；`data_roles` floor/ceiling/`admin: off|overlay` 为同构证明 |
| PII 合规（GDPR/PCI-DSS） | — | 字段可看不可导出、mask 降级、加密存储——多维控制的外部驱动力 |

本版核心：**单字段 × 多维控制（readable/writable + mask + exportable + searchable + storage + when + profiles，语义随姿态）+ 可选包络**。字段组、表达式派生见扩展候选。

## 模式总结

### POEA 六元组

| 要素 | `field-security` 候选定义 |
|---|---|
| Name | `field-security` |
| Intent | 为宿主字段声明多维安全约束：可见性（read/write）、降级呈现（mask）、导出控制、搜索控制、物理存储、状态驱动可见性（when）、可复用模板（profiles） |
| Params | **必选** `fields`；可选 `profiles`（模板定义）、`read_implies_write`；项内角色列表 / floor / ceiling / admin / mask / exportable / searchable / storage / when / profile（模板引用）；继承 `config_posture` |
| Requires | 宿主 Entity；所列 field 存在；每项至少 profile/readable_by/writable_by 之一；exportable/searchable ⊆ readable_by；when[].roles ⊆ 外层 roles；when[].state 须为有效 lifecycle 状态；encrypt_at_rest→key_ref；profile 引用须可解析；writable_by ⊆ readable_by（编译期层）；computed 字段不得引用受约束字段除非显式继承约束 |
| Expansion | 解析 profiles → 展开 profile 引用 → 注入字段级 grants + mask rules + export/search 约束 + when 覆盖；storage 走独立 DDL codegen；product/overlay 另投影配置面（含 overlay 保存时拒绝 writable⊄readable 的 Target 契约）；embedded/off 仅静态 |
| Invariants | 正交于记录 grant；不可读者不可写（编译期层 + 配置面契约层）；exportable/searchable ⊆ readable；when ⊆ 外层；ceiling 单轴（writable ⊆ readable ⊆ ceiling）；storage 不影响授权求值；computed 引用禁令；报表/导出通道同源 FLS；profile 覆盖后仍满足所有不变量；不收紧/替代对象 rbac |

### 与其它 Pattern

- **rbac**：对象动作；FLS 叠加上去（SF-24）。同姿态继承 `config_posture`。
- **ownership / org-scope / [`sharing`](sharing.md)**：能否碰到该行；碰到后仍受 FLS。
- **[`stakeholder`](stakeholder.md)**：**岗位级字段安全刻意不支持**——岗位是记录相关的（同一岗位码在不同记录上），把 `role_code` 塞进 `readable_by` 会破坏字段轴 × 记录轴正交性（PAT-PERM-003 同源风险）。「executor 岗可读任务内部备注」的正解 = stakeholder 岗位 grant（记录轴）+ FLS 按全局 L1 角色控字段；本 Pattern 词汇只认 L1（有效角色词表，RFC-0013 §6.1）。见非示例 5。
- **lifecycle `field_rules`**：状态机下的可写性与 FLS **合取**，更严者生效。
- **Expression / computed**（WD-32）：引用受限字段 → 结果字段继承或抬升约束——**最小禁令已进 Invariants**（computed 不得引用受约束字段除非显式继承）；完整派生规则形式化见扩展候选。

## 扩展候选（语料方案）

| 题 | 证据 | 候选 | 状态 |
|---|---|---|---|
| 字段组 / Permission Level | EN-31 | `groups: [{ id, fields[], readable_by }]` | 待 RFC |
| 安全域批量授权 | WD-30 | 域 → 字段集；product 下域成员运行时配置 | 待 RFC |
| 表达式安全性派生 | WD-32 | 引用受限字段 → 结果字段继承或抬升约束 | **最小禁令已进 Invariants**（computed 引用禁令）；完整派生规则形式化待 RFC |
| 敏感域成员表 | Q2C `finance_only` | 域 → role[] 由管理员维护；BIR 只绑字段↔域 | 待 RFC（embedded × 域成员表互斥已定，见参数决议） |
| ~~API 未授权表现~~ | ~~OD-33~~ | ~~`omit` \| `null_mask` \| `error`~~ | **已纳入** `mask.default` |
| ~~导出/报表通道 FLS~~ | — | ~~导出是否强制同源 FLS~~ | **已纳入**：报表/导出通道同源 FLS 升 MUST（见参数决议）+ `exportable` 参数 |
| ~~状态驱动可见性~~ | — | ~~字段可见性随生命周期状态变化~~ | **已纳入** `when` 参数 |
| ~~多字段重复配置~~ | — | ~~可复用安全模板~~ | **已纳入** `profiles` + `profile` 引用 |
| ~~readable_by 分级枚举~~ | — | ~~`full \| masked \| none`~~ | **不采纳**：分级可见已由 `mask.rules[]`（per-role 降级呈现）表达，再开 readable_by 枚举会双轨 |
| 条件 FLS（记录谓词） | SN-20 | `when: <permission_predicate>` 按记录条件收紧 | `when` 已按**状态**分段；**记录谓词**条件（仅 assignee 可读 work_notes）依赖记录轴 grant（stakeholder），刻意不进 FLS——正交性优先 |
| mask rules 管理 overlay | — | mask rules 是否同 readable_by 一样可运行时配置 | 待 RFC（见 unspecified） |
| searchable fuzzy 语义 | — | fuzzy 的精确含义（LIKE/contains/prefix/regex）由 Target 定 | 见 unspecified |

## 非示例

### 1. 用 FLS 冒充行级组织可见

```yaml
# 错误：把「本部门可见」写成字段 readable_by
field-security:
  fields:
    - field: name
      readable_by: [sales_manager]
```

**正确方向：** [`org-scope`](org-scope.md) 约束整行；FLS 只挡敏感列。

### 2. 只配 rbac、不配成本价 FLS

```yaml
# 错误：期望销售看不到 cost_price，却只有
rbac:
  roles:
    - role: sales
      actions: { read: standard, update: standard }
# 未声明 field-security → 销售可读到成本价字段（对象 read 已过）
```

**正确方向：** 显式 `field-security` 给出成本价约束（product 下为 recommend / 敏感域）。

### 3. product 姿态下为新角色改 BIR

```yaml
# 错误（config_posture: product）：客户新增「成本审计员」就改产品模型
readable_by: [finance, general_manager, cost_auditor]
```

**正确方向：** BIR 保持 recommend（及可选 ceiling）；管理员 overlay 勾选。见 BM-SPEC §1.5。

### 4. embedded 姿态下假装有热配置面

```yaml
# 错误（config_posture: embedded，且 admin 默认 off）：
# 期望客户在 UI 热加角色可读成本价，却未 admin: overlay、未发射配置面
readable_by: [finance, general_manager]
```

**正确方向：** 要么改 BIR 再编译（embedded 契约）；要么显式 `admin: overlay` 并接受配置面重量。

### 5. 把岗位码塞进 readable_by 冒充岗位级字段安全

```yaml
# 错误：期望「executor 岗可读内部备注」
field-security:
  fields:
    - field: internal_note
      readable_by: [executor]   # executor 是 stakeholder 岗位码，不是全局角色
```

岗位是记录相关的（同一 `executor` 码在不同任务上指向不同人）；FLS 的角色词汇只认全局 L1（有效角色词表）。塞岗位码会破坏字段轴 × 记录轴正交性。

**正确方向：** [`stakeholder`](stakeholder.md) 岗位 grant（记录轴，让 executor 碰到这条记录）+ FLS 按全局 L1 角色控制 `internal_note` 对非项目角色隐藏。

## 尚未确定的语义

- `config_posture` 根字段的正式 schema 与 Target 默认优先级细节；
- 敏感域别名注册表 vs 运行时域成员表的规范分界与版本化（embedded × 域成员表互斥已定）；
- 旁路通道的**检测机制**（如何发现未覆盖 FLS 的取数通道；同源语义本身已 MUST，见参数决议）；
- `floor` / `ceiling` / `admin` 的正式 schema（本版为 proposal，Q2C 仍用扁平 `readable_by`）；
- WD-32 派生规则的**完整**形式化（最小 computed 引用禁令已进 Invariants）；
- `mask.rules[]` 是否跟随 `readable_by` 的 product/overlay 模型（租户管理员可配），还是 BIR 固定——当前版本 mask rules 进 BIR，不投影 overlay；
- `searchable.fuzzy` 的精确语义（LIKE / contains / prefix / regex）由 Target 定义，Pattern 仅声明角色约束；
- `storage.key_ref` 到实际 KMS/Vault 操作的映射由 Target 定义，Pattern 仅声明意图；
- `profiles[]` 是否可被租户管理员扩展（同 readable_by 的 product/overlay 模型），还是 BIR 固定——当前版本 profiles 为 BIR 固定，字段级覆盖继承姿态；
- `when[].mask` 覆盖是否跟随 overlay 模型——当前版本为 BIR 固定。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 字段→角色可读/可写（及 floor/ceiling/admin）+ mask rules + export/search 约束 + storage 声明 + when 状态覆盖 + profiles 模板；租户矩阵终态视 `config_posture` |
| 核心 params | `fields[]`（含 mask/exportable/searchable/storage/when/profile）+ `profiles[]`（模板定义）；可选 `read_implies_write` |
| proposed / unspecified | security domain；floor/ceiling 正式 schema；mask rules overlay 模型；fuzzy 语义；storage key 映射；profiles overlay 模型；when mask overlay 模型；旁路通道检测机制 |
| Requires | fields 非空；每项至少 profile/readable_by/writable_by 之一；字段存在；exportable/searchable ⊆ readable_by；when[].roles ⊆ 外层；when[].state 有效；encrypt_at_rest→key_ref；profile 引用可解析；writable_by ⊆ readable_by（编译期层）；computed 引用禁令 |
| Expansion | 解析 profiles → 展开 profile 引用 → 注入 field_grants + mask rules + export/search 约束 + when 覆盖；storage 走 DDL codegen；overlay 面意图 + overlay 保存时拒绝 writable⊄readable 的 Target 契约 |
| Invariants | 正交记录 grant；不可读者不可写（双层：编译期 + 配置面契约）；exportable/searchable ⊆ readable；when ⊆ 外层；ceiling 单轴；storage 不影响授权；computed 引用禁令；报表/导出通道同源 FLS；profile 覆盖后仍满足不变量 |
| Composition | 与 lifecycle `field_rules` 合取取严 + when 引用 lifecycle 状态；岗位级字段安全划界给 stakeholder（记录轴）；WD-32 派生形式化待 RFC |
| render_touches | `fields: [field_level_security]`（投影配置面的 Target 同时承接 overlay 保存校验契约） |

**写 schema 候选枚举：** `admin ∈ {overlay, off}`；`config_posture ∈ {product, embedded}`（根字段，非本 Pattern 独有）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 配置分层 / 双姿态 | [`theory/BM-SPEC.md`](../../theory/BM-SPEC.md) §1.5；[appendix-b X7](../../spec/appendix-b-open-decisions.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6（正交横切） |
| 二轴 / 字段 | SF-24、OD-33、SN-20 |
| 字段组 / 域 | EN-31、WD-30 |
| 表达式派生 | WD-32 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml)（**product**；列表 = recommend） |
| Conformance | [`conformance/level-2/quote-to-cash/manifest.yaml`](../../conformance/level-2/quote-to-cash/manifest.yaml) `pattern.field_security.cost_price` |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。`packages/sra-laravel` 首版无字段 ACL 实现。
