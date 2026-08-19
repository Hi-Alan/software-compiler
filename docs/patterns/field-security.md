# Field-security Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/field-security.yaml`](../../patterns/registry/field-security.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## 应用场景

`field-security` 表达「指定字段对哪些 L1 角色**可读 / 可写**」。典型说法是「成本价仅财务可见」（OD-33、SF-24、Quote-to-Cash 规则 8），常称 FLS（Field-Level Security）。

它适合以下场景：

- 对象级已允许 `read`/`update`，但仍需隐藏或锁住个别敏感字段；
- 与 [`rbac`](rbac.md) 对象轴、[`ownership`](ownership.md) / [`org-scope`](org-scope.md) / [`sharing`](sharing.md) 记录轴**正交叠加**（SF-24）；
- 未授权字段从 UI / API 响应中剔除、掩码或只读（OD-33）。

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

## 业务需求

一个可移植的字段安全模式至少需要确定：

- 哪个 Entity 声明 field-security；
- 哪些字段受约束；
- 宿主/模型的 `config_posture`（或 Target 默认）；
- product：recommend / 可选 floor/ceiling；embedded：封闭角色列表；
- 可读是否默认蕴含可写（本版默认否）；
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

Expand 产生字段级 Capability IR 候选：

- 校验 `fields[].field` 存在于宿主；
- 解析旁注 `security:` 为敏感域（及默认 recommend / 终态种子）；
- 解析 `config_posture` 与项级 `admin`（无显式则姿态默认）；
- 写入每字段的角色集 / floor / ceiling / `admin` 意图；
- **product / overlay：** 投影剔除/掩码意图 **及** Target overlay 配置面；
- **embedded / off：** 仅静态 field_grants；**不**投影 overlay UI。

**不**注入记录级 grant；**不**修改 ownership / org-scope 谓词；**不**替代 rbac 对象矩阵。product 下**不**把租户终态角色表写进 BIR；embedded 下封闭列表**即**编译期终态。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `fields` | list | **是** | — | 非空；每项约束一个字段 |
| `fields[].field` | Field name | **是** | — | 宿主已有字段 |
| `fields[].readable_by` | role[] | 否* | — | product = recommend；embedded = 封闭终态（同字段名） |
| `fields[].writable_by` | role[] | 否* | — | 同上，可写侧 |
| `fields[].floor` | role[] | 否 | — | 产品硬要求；overlay 时管理员不可取消（proposal） |
| `fields[].ceiling` | role[] | 否 | — | 上界；overlay 时管理员不可越权（proposal） |
| `fields[].admin` | `overlay` \| `off` | 否 | **继承 `config_posture`**（product→overlay，embedded→off） | `off` = 仅用 BIR 列表/floor，不读运行时矩阵 |
| `read_implies_write` | boolean | 否 | **`false`** | 为 true 时可读并入可写；成本价保持 false |
| 字段旁注 `security:` | domain alias | 便捷 | — | **敏感域**名；product 下域成员可运行时扩展 |

\* 每项至少具备 `readable_by` 或 `writable_by` 之一（旁注展开后计入）。

未列入 `fields` 的字段：不受本 Pattern 约束（仅受对象级 rbac 等约束）。字段名不存在 → `PAT-003`。空 `fields` → `PAT-002`。

**候选 `when` 参数约束（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md) §6.1）：** 若未来引入 `fields[].when` 条件参数，其值 MUST ⊆ `permission_predicate` 子集（正合取、禁否定），且只能收紧本字段可见性（AND 进字段谓词），MUST NOT 当记录过滤器（`PAT-PERM-003`）。

**不可读者不可写**（不变量）：有效可写集 ⊆ 有效可读集。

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

本版核心：**单字段 × `readable_by` / `writable_by`（语义随姿态）+ 可选包络**。字段组、表达式派生见扩展候选。

## 模式总结

### POEA 六元组

| 要素 | `field-security` 候选定义 |
|---|---|
| Name | `field-security` |
| Intent | 为宿主字段声明读/写角色约束（product 包络或 embedded 封闭终态） |
| Params | **必选** `fields`；可选 `read_implies_write`；项内角色列表 / floor / ceiling / admin；继承 `config_posture` |
| Requires | 宿主 Entity；所列 field 存在 |
| Expansion | 注入字段级 grants；product/overlay 另投影配置面；embedded/off 仅静态 |
| Invariants | 正交于记录 grant；不可读者不可写；不收紧/替代对象 rbac；不另造第二套 Pattern |

### 与其它 Pattern

- **rbac**：对象动作；FLS 叠加上去（SF-24）。同姿态继承 `config_posture`。
- **ownership / org-scope / [`sharing`](sharing.md)**：能否碰到该行；碰到后仍受 FLS。
- **lifecycle `field_rules`**：状态机下的可写性与 FLS **合取**，更严者生效。
- **Expression / computed**（WD-32）：结果字段安全性派生——扩展，本版不规范。

## 扩展候选（语料方案）

| 题 | 证据 | 候选 |
|---|---|---|
| 字段组 / Permission Level | EN-31 | `groups: [{ id, fields[], readable_by }]` |
| 安全域批量授权 | WD-30 | 域 → 字段集；product 下域成员运行时配置 |
| 表达式安全性派生 | WD-32 | 引用受限字段 → 结果字段继承或抬升约束 |
| 敏感域成员表 | Q2C `finance_only` | 域 → role[] 由管理员维护；BIR 只绑字段↔域 |
| API 表现 | OD-33 | `omit` \| `null_mask` \| `error`——Target 策略 |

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

## 尚未确定的语义

- `config_posture` 根字段的正式 schema 与 Target 默认优先级细节；
- 敏感域别名注册表 vs 运行时域成员表的规范分界与版本化；
- `floor` / `ceiling` / `admin` 的正式 schema（本版为 proposal，Q2C 仍用扁平 `readable_by`）；
- API 未授权字段的规范表现（omit / mask / 403）；
- 与报表 / 导出通道是否强制同源 FLS（从业要求倾向「是」，Target 须可测）；
- WD-32 派生规则的形式化。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 字段→角色可读/可写（及 floor/ceiling/admin）；租户矩阵终态视 `config_posture` |
| 核心 params | `fields[]`；可选 `read_implies_write` |
| proposed / unspecified | security domain；floor/ceiling 正式 schema；API 未授权表现 |
| Requires | fields 非空；每项至少 readable_by 或 writable_by；字段存在 |
| Expansion | 注入 field_grants 包络；overlay 面意图 |
| Invariants | 正交记录 grant；不可读者不可写；不替代对象 rbac |
| Composition | 与 lifecycle `field_rules` 合取取严；WD-32 派生待 RFC |
| render_touches | `fields: [field_level_security]` |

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
