# Rbac Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-19
> **Authority:** yes（`rbac` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `specified-core`；Level 2 冻结 role × action × `standard|all_within_tenant`
> Registry entry: [`patterns/registry/rbac.yaml`](../../patterns/registry/rbac.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## 应用场景

`rbac` 表达「系统角色对某业务 Entity 拥有哪些**动作**（及可选的记录范围修饰）」。典型说法是「销售可建报价」「总经理可读租户内全部报价」（OD-30、EN-30、Quote-to-Cash），矩阵常落在 Profile / Permission Set / ir.model.access / Bouncer 角色上。

它适合以下场景：

- 需要回答「这类用户对**这个对象类型**能不能 create / read / update / delete / submit / approve…」；
- 动作词汇由 `crud` / `lifecycle` / `approval` 等展开注入，且可扩展（EN-30、PD-34、WD-23）；
- 与记录级 `ownership` / `org-scope` / [`sharing`](sharing.md) **正交**：对象轴允许之后，通常仍须过记录谓词（SF-24）；宽范围如 `all_within_tenant` 则作为 rbac 侧显式记录 grant 参与 RFC-0001 **OR**。

它不适合：

- 本部门单据可见——那是 [`org-scope`](org-scope.md)；
- 单槽属主——那是 [`ownership`](ownership.md)；
- 字段级读写（FLS）——那是 [`field-security`](field-security.md)；
- 单条例外分享——那是 [`sharing`](sharing.md)（G10）；
- 一任务上多部门分饰设计 / 执行 / 检验——[`stakeholder`](stakeholder.md)（见 [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)）；
- 审批**路由到谁**——那是 `approval`；路由 ≠ 有权（WD-23）。

## BIR 包络 vs 租户配置

见 [BM-SPEC §1.5](../../theory/BM-SPEC.md) / [X7](../../spec/appendix-b-open-decisions.md)（含双姿态）。

- **product：** BIR 声明角色码词汇与角色×动作**策略形状**（及宽范围修饰）；列表为 recommend；客户自建角色及其矩阵勾选属管理员 overlay。
- **embedded：** 同一 `roles` 语法即**编译期封闭矩阵**；默认 `admin: off`；改授权 = 改 BIR 再编译（最轻、最好调）。

Quote-to-Cash（[Q2C](../abbreviations.md#q2c)）角色表是 **product** 演示词汇。项级可覆盖姿态默认。样板细节见 [`field-security`](field-security.md)。

## 业务需求

一个可移植的 RBAC 模式至少需要确定：

- 哪个 Entity 挂 rbac 矩阵；
- 有哪些 L1 角色、各角色允许哪些动作；
- 动作名从何处来（宿主已登记词汇）；
- 某动作是否带记录范围修饰（默认仅对象级 / `all_within_tenant` 等）；
- 与记录级 Pattern、字段级 Pattern 如何叠加。

## 解决方案

Pattern 声明挂在业务 Entity 上。Quote-to-Cash 蓝本：

```yaml
- name: Quote
  patterns:
    - name: crud
    - name: ownership
      params: { field: owner }
    - name: org-scope
      params:
        roles:
          - role: sales_manager
            predicate: "sales_org in current_user.managed_orgs"
    - name: rbac
      params:
        roles:
          - role: general_manager
            actions: { read: all_within_tenant }
```

Expand 产生权限级 Capability IR 候选：

- 校验 `roles[].actions` 的键 ⊆ 宿主已登记动作词汇；
- 注入对象级 access 矩阵（角色 × 动作）；
- 若范围修饰为 `all_within_tenant`（等），再注入记录级 grant（如 `rbac:general_manager`），`compose: monotone_relaxation`；
- 默认（隐式 `standard`）**不**因「有 read 能力」自动放行每条记录。

**多角色并集单调（Invariant）：** 当一主体持有多个角色时，各角色授予的 actions 取**并集**——加角色只可能放开、MUST NOT 因新增角色而收紧已有授权（SF Profile + 多 Permission Set 只加不减）。此不变量是 RFC-0001 单调 OR 在角色轴的投射；Target 实现 MUST NOT 采用「最后匹配角色覆盖」语义。

**动作登记表：** 宿主已登记动作词汇是 IR 一等构造——crud / lifecycle / approval 等 Pattern 的 Expand 向「动作登记表」注入动作名；rbac 的 Requires 校验从该登记表读取。Expand Pass 须保证族序正确执行（结构→流程→权限），使 rbac 校验时动作表已完整。

不生成 CRUD 页面；不展开组织 `via`；不替代 field-security。

### 范围修饰

| 修饰 | 含义 |
|------|------|
| `standard` | 对象级允许该动作；**记录**仍须 ownership / org-scope / [`sharing`](sharing.md) 等谓词（Target 策略须声明合取顺序） |
| `all_within_tenant` | 本 rbac 源对指定动作注入租户宽记录 grant，与其它记录源 **OR**（Q2C 总经理可读） |

**范围修饰为开放枚举：** 修饰词汇由数据切分 pattern（如 [`multi-company`](multi-company.md)）注册——例如 `all_within_company`（EP-13）由 multi-company 定义而非 rbac 自举。rbac 本身只封闭 `{standard, all_within_tenant}` 为 Level 2 Core Profile 核心集；额外修饰词须由切分轴 pattern 声明其记录 grant 谓词形状后，rbac 展开方可引用。此设计避免 rbac 与 multi-company 两处词汇漂移。

**`all_within_tenant` 编译契约：** 作为记录 grant，它展开为 `predicate: true` ∩ 租户边界过滤。租户边界由 multi-company / Kernel 注入——rbac 展开只声明依赖租户列存在性，**不**自行重写租户过滤逻辑，避免与 multi-company Pattern 双写。

**易混句：** 有 `read` 能力 ≠ 能看每条记录；`all_within_tenant` 是显式宽 grant，不是默认。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `roles` | list | **是** | — | 非空；每项 `{ role, actions }` |
| `roles[].role` | string | **是** | — | L1 角色名；与 Bouncer/组的对齐由 Target 决定 |
| `roles[].actions` | map | **是** | — | 动作名 → `standard \| all_within_tenant` |

**动作词汇：** 至少覆盖 crud 四位；允许 lifecycle / approval 注入的 `submit` / `approve` / `cancel` / `rescind` 等。本 Pattern **不**冻结完整枚举；Expansion 要求「矩阵键 ⊆ 宿主已登记动作」。

空 `roles` 或缺 `actions` → `PAT-002`。动作名未登记 → `PAT-003`。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6：

> `rbac` 主要覆盖 **L1**（系统境：全局角色 / 职能）

| | `rbac`（本 Pattern） | `org-scope` | 完整 SRA L2 |
|---|---|---|---|
| 回答 | 我在系统里能做哪些**对象动作**？ | 默认可及哪片**组织数据**？ | 本实例上我是什么**岗位**？ |
| 存储 | 角色×动作矩阵（常在权限库） | 记录 `via` + UserScope | 干系人边 / 推导 |
| 记录 | 默认不过滤行；可选宽 grant | 行谓词 | 行谓词 |

分层记法：

```text
Pattern 语义（精准）:  rbac  →  role × action (+ optional record scope)
求值标尺（更宽）:    SRA L1×L2×L3 + RFC-0001 OR
Target 实现（可选）:  RoleGrantSource | Bouncer | ir.model.access | …
```

## 实现方案对照

| 方案 | 证据 / 位置 | 启示 |
|---|---|---|
| Odoo ir.model.access | OD-30 | 组 × 模型 × CRUD |
| SF Profile / Permission Set | SF-24 | 对象+字段与记录共享**二轴** |
| Pipedrive 三层 | PD-30 | 功能 / 动作 / 数据分层 |
| ERPNext / Dolibarr 动作矩阵 | EN-30、DL-30 | 动作远超 CRUD；可与 lifecycle 变迁对齐 |
| Workday 安全策略 | WD-23、WD-30 | 流程动作进词汇；域分组为扩展 |
| `RoleGrantSource` / `BouncerGrantSource` | [`packages/sra-laravel`](../../packages/sra-laravel/src/GrantSources/RoleGrantSource.php) | L1 矩阵；explain path `l1` |

本版核心：**角色 × 可扩展动作 + 可选租户宽 grant**。菜单/进程安全、安全域分组见扩展候选。

## 模式总结

### POEA 六元组

| 要素 | `rbac` 候选定义 |
|---|---|
| Name | `rbac` |
| Intent | 为宿主提供 L1 角色×动作矩阵及可选宽记录 grant |
| Params | **必选** `roles`（每项 role + actions） |
| Requires | 宿主 Entity；动作键已登记（IR 动作登记表） |
| Expansion | 对象级矩阵；条件注入记录 grant（单调 OR）；多角色 actions 取并集 |
| Invariants | 不代替记录谓词默认行为；不收紧其它 grant；不充当 field-security；多角色并集单调 |

### 与 `ownership` / `org-scope` / [`sharing`](sharing.md) / `field-security`

```text
对象/动作轴:  rbac (and field-security on fields)
记录轴:      ownership ∨ org-scope ∨ sharing ∨ rbac-wide-grant?
```

- **ownership / org-scope / [`sharing`](sharing.md)**：记录谓词；与 rbac 对象轴正交；宽 rbac grant 与它们 **OR**（RFC-0001）。
- **[`field-security`](field-security.md)**：字段轴；与对象 CRUD 正交叠加（SF-24）。
- **approval**：路由候选人 ≠ 已授权；`approve` 等须在 rbac 矩阵中单独出现（WD-23）。
- **crud / lifecycle**：向 rbac 提供默认可授权动作名。

## 扩展候选（语料方案）

| 题 | 证据 | 候选 |
|---|---|---|
| 菜单 / 进程安全 | EP-14 | UI 面授权；不阻塞对象矩阵 |
| 安全域 / 字段分组批量授权 | WD-30、EN-31 | 与 field-security 参数空间协同 |
| Role-based 组随组织位置 | WD-31 | rbac × tree 交互；角色解析属身份模型 |
| 外部身份 / portal 角色 | OD-35、MD-30 | `identity` 维；与 ownership 外部属主协同 |
| 配置态权限（谁能改模型） | IN-10 | 组织流程 / 仓库权限，不入库本 Pattern 核心 |

## 非示例

### 1. 用 rbac 冒充「本部门可见」

```yaml
# 错误：经理看本部门报价不应只靠 rbac
rbac:
  roles:
    - role: sales_manager
      actions: { read: true }   # 仍不知「本部门」
```

**正确方向：** [`org-scope`](org-scope.md) 写 `sales_org in managed_orgs`；rbac 至多授予 `sales_manager` 角色本身（及对象级 create 等）。

### 2. 用 rbac 角色列表表达一任务三部门

```yaml
# 错误
rbac:
  roles:
    - role: design_dept
    - role: exec_dept
    - role: inspect_dept
```

**正确方向：** BIR 声明 [`stakeholder`](stakeholder.md)（designing / executing / inspecting）；见 [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)。

## 尚未确定的语义

- `standard` 与记录谓词的规范合取点（Gate 前 / Authorizer 内）——属 Target 策略，须在 conformance 中可测；
- 角色互斥 / 职责分离（SoD）：`conflicts_with` 参数候选（WD-24 Exclude Initiator 型合规刚需；SAP GRC / Dynamics 365 互斥角色校验）。注意 SoD 是**任命时校验**而非运行时 deny，不违反 PAT-PERM-001 单调性；建议作编译期可检参数（任命数据在运行时则至少给 Target 静态约束形状）；
- 「代建」语义：助理替销售建单时 create 时 owner ≠ creator——rbac 有 create 意味着任何持 create 的角色可指定任意属主；SF 用「Created By ≠ Owner」+ 记录级检查区分。当前无表达，标 Unspecified；
- 无界角色与 R6 `subjects` 类型级枚举的纪律（sra-laravel 已有 unbounded 先例）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 角色×动作矩阵及可选宽记录 grant；租户任命 ∈ 运行时（product） |
| 核心 params | `roles[]`：role + actions（及可选范围修饰） |
| proposed / unspecified | 范围修饰封闭集；合取点属 Target |
| Requires | 动作键 ⊆ 宿主已登记动作 |
| Expansion | 对象级矩阵；条件记录 grant（OR） |
| Invariants | 不代替默认记录谓词；不充当 field-security |
| Composition | 与记录级 Pattern 正交；流程动作由 lifecycle/approval 注入词表 |
| render_touches | `grants: [object_level, record_level_optional]`；`grant_compose` |

**写 schema 候选枚举：** 范围修饰候选 `{all_within_tenant, …}`（未封闭）；动作键开放但须 ⊆ 宿主动作表。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6 |
| 组合代数 | [`docs/rfcs/RFC-0001-permission-composition-algebra.md`](../rfcs/RFC-0001-permission-composition-algebra.md) |
| 对象矩阵 | OD-30、EN-30、DL-30、PD-34 |
| 二轴划界 | SF-24、PD-30 |
| 流程动作 | WD-23 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) |
| Target | [`RoleGrantSource`](../../packages/sra-laravel/src/GrantSources/RoleGrantSource.php) / [`BouncerGrantSource`](../../packages/sra-laravel/src/GrantSources/BouncerGrantSource.php) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
