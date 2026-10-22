# Org-scope Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-19
> **Authority:** yes（`org-scope` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`；**不在当前 0.2.0-rc.1 Level 2 Core Profile**（[`spec/03-patterns.md` §3.2.1](../../spec/03-patterns.md)、level-2-profile L2-SCOPE-001）  
> Registry entry: [`patterns/registry/org-scope.yaml`](../../patterns/registry/org-scope.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| 维度字段（`via`）、角色→谓词形状、授予动作 | `managed_orgs` 成员集、记录上的组织槽取值 |

管辖集如何算出属身份/Target，不进本 Pattern Expansion。

## 应用场景

`org-scope` 表达「记录挂在某个组织/维度槽位上，用户管辖组织集覆盖该槽位时，获得一组记录级权限」。典型说法是「部门经理可查看本部门所有报价/订单」（OD-31、WD-31、Quote-to-Cash 规则 12），维度字段常名 `sales_org` / `department_id`。

它适合以下场景：

- 业务对象有明确的组织归属（部门、销售组织、可见性组等）；
- 记录级可见（默认）的放开轴是「维度 ∈ 我管辖的组织」；
- 与 `ownership`、[`sharing`](sharing.md) 等按 RFC-0001 单调 OR 叠加（经理看本部门 ∪ 销售看自己的）。

它不适合：

- 单槽属主「我是负责人」——那是 [`ownership`](ownership.md)；
- 同实例多个具名岗位（项目经理 / 财务）——[`stakeholder`](stakeholder.md)（实现可选 SRA L2）；
- **一任务上多部门分饰设计 / 执行 / 检验**——见下文[非示例](#非示例一任务多部门职责设计--执行--检验)；
- 单条例外授权——那是 [`sharing`](sharing.md)（G10）；
- 全局角色 × 动作矩阵本身——那是 [`rbac`](rbac.md)（谁有 `managed_orgs` 常由 rbac/身份上下文决定）；
- 审批候选人路由——那是 `approval`（WD-23；路由 ≠ grant）。

## 业务需求

一个可移植的组织范围模式至少需要确定：

- 哪个 Entity 声明 org-scope；
- 维度落在哪个 reference 字段（`via`）；
- 用户管辖集从何处读（默认 `current_user.managed_orgs`；如何算出由 Target/身份模型提供）；
- 匹配时授予哪些动作（默认读）；
- 是否按 L1 角色门控（长形 `roles[]`）；
- 与其它记录级 Pattern 如何 OR 组合。

## 解决方案

Pattern 声明挂在业务 Entity 上。Quote-to-Cash 蓝本：

**短形（Customer）：**

```yaml
- name: Customer
  fields:
    - { name: sales_org, type: reference, target: SalesOrg, label: 销售部门 }
  patterns:
    - name: crud
    - name: ownership
      params: { field: owner }
    - name: org-scope
      params: { via: sales_org }
```

**长形（Quote / SalesOrder）：**

```yaml
- name: Quote
  fields:
    - { name: sales_org, type: reference, target: SalesOrg, label: 销售部门 }
  patterns:
    - name: org-scope
      params:
        roles:
          - role: sales_manager
            predicate: "sales_org in current_user.managed_orgs"
```

Expand 产生权限级 Capability IR 候选：

- 确保 `via`（或谓词中引用的维度字段）为合法 reference；
- 注入记录级 grant：`via ∈ managed_orgs`（短形）或「持有 `role` ∧ predicate」（长形）；默认动作 `[read]`；
- 组合代数标注为 **monotone relaxation**（RFC-0001）：本 grant 只放开、不收紧其它源。

不生成 CRUD 页面；不物化 `managed_orgs` 进业务表；不替代 `rbac` 对象级动作检查。

### 短形 / 长形等价

| 写法 | 展开 |
|------|------|
| `{ via: F }` | 一条 grant：`predicate: "F in current_user.managed_orgs"`，`actions: [read]`；**不**在 BIR 绑定具体 L1 角色名——「谁有非空 managed_orgs」由 rbac/身份上下文决定。短形符合 [BM-SPEC §1.5](../../theory/BM-SPEC.md)：个性化（谁有管辖集）不进谓词本身 |
| `roles: [{ role, predicate, actions? }]` | 每条额外要求用户持有该 `role` 时 grant 才参与 OR（与 Quote-to-Cash（[Q2C](../abbreviations.md#q2c)）`sales_manager` 一致） |

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `via` | Field name | 短形 **是**；长形可由 `roles[].predicate` 引用 | — | 维度 reference 字段；常指向带 [`tree`](tree.md) 的 Org 实体 |
| `scope` | scope_enum | 否 | `department_and_below` | **封闭枚举**数据范围（对齐国内通行五档：用友/金蝶/主流低代码/RBAC 框架）；见下表。谓词由 Expand 按枚举值生成，建模者**不**写自由表达式 |
| `roles` | list | 否 | — | 每项 `{ role, predicate, actions? }`；谓词须引用 `via` 或等价维度；MUST ⊆ `permission_predicate` 子集 |
| `actions` | action[] | 否 | `[read]` | 短形或缺省 roles 项时的授予动作（经理可见为主；不同于 ownership 默认写删） |
| `include_subtree` | boolean | 否 | `true` | 管辖集是否含子节点后代（「本部门及以下」）。升核心——子树闭包是真实需求第一名（PD-31、WD-06、SF-21 角色层级）；依赖 [`tree`](tree.md) pattern 提供闭包表 |
| `managed_orgs_attr` | path | 否 | `current_user.managed_orgs` | 用户管辖组织集的上下文路径；**Target MUST 声明提供该属性**（render_touches / Target preflight 契约），否则编译报 `PAT-003`（非运行时缺属性） |

### `scope` 封闭枚举

| 值 | 含义 | 展开谓词 |
|----|------|----------|
| `self` | 仅本人记录 | 等价于 ownership（不产生 org-scope grant） |
| `own_department` | 本部门（不含下级） | `via ∈ current_user.orgs`，`include_subtree: false` |
| `department_and_below` | 本部门及以下（**默认**） | `via ∈ current_user.managed_orgs`，`include_subtree: true`；managed_orgs 由 Target 按 tree 闭包计算 |
| `specified` | 指定部门 | `via ∈ <显式列表>`；列表由 `managed_orgs_attr` 或 roles 谓词提供 |
| `all` | 全部 | 注入 `predicate: true`（租户内全可见） |

**闭包计算归属：** `include_subtree` 的闭包语义归属**谓词侧**（BIR 可见语义），非身份侧。身份侧 `managed_orgs` 只供裸集合（由 Target 按 tree pattern 闭包表物化）。此设计消除当前文档「`managed_orgs` 闭包（身份侧）」与「`include_subtree`（谓词侧）」的语义分裂——二者等价但规范口径必须统一。

**`include_subtree` 编译契约：** `include_subtree: true` MUST 展开为闭包表 join（物化路径 / 嵌套集），MUST NOT 展开为运行时递归查询（否则列表页性能塌方且 conformance 无法对表）。这是 org-scope × tree 的 Composition 规则；若 Target 无法提供闭包表，拒绝编译。

省略 `via` 且无合法 `roles` → `PAT-002`。`via` 已存在但非 reference → `PAT-003`。

**谓词子集约束（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md)）：** `roles[].predicate` 必须是 `permission_predicate` 封闭形状子集（正合取；禁否定、函数、跨实体路径）；`current_user` 属性限于封闭集（`id`/`org`/`orgs`/`managed_orgs`/`roles`）。违反形状 → `PAT-002`；引用不可解析 → `PAT-003`。

**compileScope 契约（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md) §6.3）：** 本 Pattern 作为记录级 grant 源，CapIR 上 MUST 携带 `compile_scope: query` 能力声明——意为该 grant 可编译为集合化查询的 WHERE 析取项；Target MUST NOT 以「逐行 check 后内存过滤」实现授权 list。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6 已定性：

> `org-scope` → SRA **L1 的范围维**（或弱「部门」型主体）

它回答「我在公司默认可及多大组织切片？」，**不是** L2 具名岗位表，也不是 L3 沿单据关联传导。

| | `org-scope`（本 Pattern） | 完整 SRA |
|---|---|---|
| 层 | L1 范围维 | L1 × L2 × L3 |
| 谓词 | `via ∈ UserScope(u)` | 另含干系人边、传导规则 |
| 存储 | 宿主上一列维度 reference | 另有 stakeholder / 推导矩阵 |
| 组合 | RFC-0001 的一个 grant 源 | 同左，仍服从单调 OR |

**易混句：**

| 说法 | 判定 |
|---|---|
| org-scope 语义是组织/维度切片 | **对**——Pattern 职责 |
| org-scope = 完整 SRA | **错**——只是 L1 范围维 |
| Target 可用 `OrgScopeGrantSource` 承载 | **对**——作为 L1 grant 与 ownership OR |
| 实现 org-scope 必须上完整 SRA 引擎 | **错**——扁平谓词即可 |

分层记法：

```text
Pattern 语义（精准）:  org-scope  →  via + UserScope 谓词
求值标尺（更宽）:    SRA L1×L2×L3 + RFC-0001 OR
Target 实现（可选）:  sra-laravel OrgScopeGrantSource | Odoo ir.rule | …
```

## 实现方案对照

语料与平台可参考形态如下；**候选核心形态只列 A（扁平管辖集）**——org-scope 整体未纳入 0.2.0-rc.1 Level 2 Core Profile（spec §3.2.1），其余见「扩展候选」。

### 语料与平台

| 方案 | 证据 | 做法 | 对 Pattern 的启示 |
|---|---|---|---|
| Odoo ir.rule | OD-31 | Domain 谓词过滤行 | Pattern + Expression；列表与 check 同源 |
| Salesforce 角色层级 | SF-21 | 上级获下级记录访问（可关） | org-scope × tree **向上**继承 |
| Workday Segment / 组织树 | WD-31、WD-06 | 按数据切片；树服务安全+路由 | 管辖集常绑组织树位置 |
| Pipedrive Visibility groups | PD-31 | Owner 组决定可见；组可嵌套 | 组树 × 可见性 |
| ERPNext User Permissions | EN-32 | 维度值切片 + **沿 Link 传递** | 非「本部门」的另一参数形态 |
| ServiceNow Before-query | SN-21 | 查前改写 query | 同目标、脚本 Escape，声明性弱 |
| 多公司两级 | EP-13 | Company × Site | scope 可多维 |

### 本仓库 Target

| 方案 | 位置 | 覆盖 |
|---|---|---|
| `OrgScopeGrantSource` | [`packages/sra-laravel`](../../packages/sra-laravel/src/GrantSources/OrgScopeGrantSource.php) | `via ∈ managedOrgs`；check + `compileScope`；无子树/多维/Link 传递 |

### 谱系与本版取舍

| 档 | 形态 | 本版 |
|---|---|---|
| **A. 扁平管辖集 + scope 枚举** | `scope` 五档枚举 + `via ∈ managed_orgs` + `include_subtree` | **候选核心（未入 Profile）** |
| B. 向上继承 | 上级看下级记录（SF-21 hierarchy） | **proposed**——与 A 的关系是「推导管辖集」而非新 grant 形状；从组织树 + 汇报线自动推导 managed_orgs |
| C. 维度 + Link 传递 | EN-32 | 扩展候选 |
| D. 多维 scope | Company×Site | 扩展候选 |
| 引擎 | Domain / GrantSource OR / Before-query | Target 选择；Pattern 只定谓词与组合 |

```mermaid
flowchart TB
  subgraph core [Candidate_core]
    Flat["A_Flat: scope_enum + via_in_managed_orgs + include_subtree"]
  end
  subgraph proposed_ext [Proposed]
    Up["B_Hierarchy_up: derive managed_orgs from org tree"]
  end
  subgraph ext [Extensions]
    Link["C_Link_propagate"]
    Multi["D_Multi_dim"]
  end
  Flat -.-> Up
  Flat -.-> Link
  Flat -.-> Multi
```

## 模式总结

### POEA 六元组

| 要素 | `org-scope` 候选定义 |
|---|---|
| Name | `org-scope` |
| Intent | 为宿主提供维度字段及「维度 ∈ 用户管辖组织」的记录级 grant |
| Params | 短形必选 `via`；可选 `scope`（封闭枚举）/ `include_subtree` / `roles` / `actions` / `managed_orgs_attr` |
| Requires | 宿主 Entity；`via`（或谓词引用字段）可解析为合法 reference；Target MUST 声明提供 `managed_orgs_attr` |
| Expansion | 确保维度字段；按 `scope` 枚举生成谓词（或消费长形 `roles[].predicate`）；注入记录级 grant（单调 OR）；`include_subtree` MUST 展开为闭包表 join |
| Invariants | 谓词形状稳定（⊆ permission_predicate）；闭包计算归属谓词侧；不否认 crud 动作存在；不收紧其它 grant 源 |

### 与 `ownership` / [`sharing`](sharing.md) / `rbac`

```text
allowed(op, r, u) ⇔ ∨ { ownership?, org-scope?, sharing?, rbac-grant?, … }
```

- **ownership**：OR——「我的单 ∪ 本部门单」（RFC-0001 / Q2C 规则 7+12）。
- **[`sharing`](sharing.md)**：实例例外授权；**OR** 放开。
- **rbac**：对象/动作轴；常决定谁拥有 `managed_orgs`；有 `read` 能力通常仍须过记录级谓词。
- **tree**：本 Pattern 只消费维度字段；子树闭包见扩展。
- **approval 路由**：候选人集 ≠ org-scope grant；正交（须再与 rbac 合取；WD-23）。

## 非示例：一任务多部门职责（设计 / 执行 / 检验）

**场景：** 一项「任务」由部门 A **设计**、部门 B **执行**、部门 C **检验**——同一实例上三种**具名组织关系**，且往往对应不同写权限（改设计稿 ≠ 填进度 ≠ 检验放行）。

**为何不是 `org-scope`：** 本 Pattern 假设记录上主要是**单一（或等价）组织归属维** `via`，谓词为 `via ∈ managed_orgs`。三部门分责打破该假设：

| 硬塞 org-scope 的做法 | 问题 |
|---|---|
| 只留一个 `via`（例如只写执行部门） | A / C 权责与可见性说不清 |
| 三个字段各挂一条 org-scope | 变成「任一相关部门成员按本部门规则进来」，**分不清**设计 / 执行 / 检验能力 |
| 把 A∪B∪C 都塞进 `managed_orgs` | 污染「我管辖哪些销售组织」的身份语义 |

**更贴切的落点：** BIR 声明 [`stakeholder`](stakeholder.md)（`subject_types` 含 `org`）；实现可用 SRA **L2 组织边**或其他边表——边上带关系类型，再按「关系 × 部门内 L1 角色 → abilities」放权（theory R5 / L2-E org / L2-D 矩阵）：

```text
任务 T：
  (rel=designing,  subject=OrgA)
  (rel=executing,  subject=OrgB)
  (rel=inspecting, subject=OrgC)

例：designing × engineer → update_design
    executing × worker   → update_progress
    inspecting × qa      → approve_inspect
```

| 机制 | 是否合适 | 说明 |
|---|---|---|
| **org-scope** | 否（作主模型） | 单维归属切片，无关系类型 |
| **ownership** | 否 | 单槽属主 |
| **[`sharing`](sharing.md)** | 勉强凑 | 可逐条授权，无岗位语义、难审计 |
| **[`stakeholder`](stakeholder.md)**（实现可 SRA L2） | **是** | BIR 具名岗位；Target 可选边表 / SRA |

**补充：** 若产品只要「相关部门的人都能**看见**这张任务」，仍可用 org-scope（或 [`sharing`](sharing.md)）做**粗可见性**；设计 / 执行 / 检验的**写权限与路由**仍须 stakeholder / L2 关系，不能指望一条 `via ∈ managed_orgs` 搞定。

参见 [`stakeholder`](stakeholder.md)；[`theory/SRA.md`](../../theory/SRA.md) §6–8；[`ownership`](ownership.md) 对「多具名岗位」的划界与此同构。

## 扩展候选（语料方案）

| 题 | 证据 | 候选 |
|---|---|---|
| 维度 + Link 传递 | EN-32 | 切片值沿 reference 传到引用单据 |
| 多维 scope | EP-13 | `via: [company, site]` 或复合谓词 |
| 管辖集如何算出 | WD-31 Role-based 组 | 身份/岗位绑定组织树位置——属 Target/身份模型，非本 Pattern Expansion |
| 一任务多部门分责 | （交付常见；SRA R5） | **不**升格进 org-scope；BIR 用 [`stakeholder`](stakeholder.md)，见[非示例](#非示例一任务多部门职责设计--执行--检验) |
| 写范围绑定（WSB） | SRA R2；RFC-0002 `accepted` | create/update 拟写属性 ∈ 授权组织；横切收紧，非 OR grant；见 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md) |

## 尚未确定的语义

- 多维 `via` 的 BIR 表示；
- 空 `managed_orgs` 时：本源不授予，其它源仍可 OR（与 ownership 空属主对称）；
- 与 `assignment` / 组织调岗导致管辖集变更的审计；
- WSB `write_scope` 完整参数语法（纪律已见 RFC-0002 `accepted`）；
- EN-32 Link 传递归属：org-scope 谱系 vs permission-propagation 谱系（当前两者均可认领，有重叠风险）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 组织维度字段、`scope` 枚举 → 谓词形状；`managed_orgs` 成员 ∈ 运行时/身份 |
| 核心 params | `via`；`scope`（封闭枚举五档）；`include_subtree`（默认 true）；可选 `roles` / `actions` / `managed_orgs_attr` |
| proposed / unspecified | 向上继承（hierarchy_up）；多维 via；WSB 完整语法（纪律见 RFC-0002 `accepted`）；EN-32 谱系归属 |
| Requires | 宿主 Entity；谓词引用字段可解析；常依赖 tree(组织)；Target MUST 声明提供 `managed_orgs_attr` |
| Expansion | 按 `scope` 枚举生成谓词；`include_subtree` MUST 展开为闭包表 join；记录级 org grant |
| Invariants | 只放开不收紧；闭包归属谓词侧；≠ 一任务多部门岗位（→ stakeholder） |
| Composition | 与 ownership/sharing **OR**；写侧 WSB 横切（非 OR）；include_subtree × tree 须闭包表 join |
| render_touches | `fields: [org_dimension_reference]`；`grants`；`grant_compose`；`target_preflight: [managed_orgs_attr]` |

**写 schema 候选枚举：** `scope` 封闭五档；`include_subtree` boolean；角色码为 string（产品词表）；`predicate` ⊆ `permission_predicate` 子集。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6 |
| 组合代数 | [`docs/rfcs/RFC-0001-permission-composition-algebra.md`](../rfcs/RFC-0001-permission-composition-algebra.md) |
| 部门/组可见 | OD-31、WD-31、PD-31 |
| 查询改写形态 | SN-21 |
| 维度传递变体 | EN-32 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) |
| Conformance | [`conformance/level-2/quote-to-cash/manifest.yaml`](../../conformance/level-2/quote-to-cash/manifest.yaml)（org-scope 在 excluded 列表；golden 待 Profile 纳入后补） |
| Target 窄实现 | [`packages/sra-laravel` `OrgScopeGrantSource`](../../packages/sra-laravel/src/GrantSources/OrgScopeGrantSource.php) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
