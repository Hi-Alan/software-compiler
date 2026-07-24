# Field-security Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/field-security.yaml`](../../patterns/registry/field-security.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## 应用场景

`field-security` 表达「指定字段对哪些 L1 角色**可读 / 可写**」。典型说法是「成本价仅财务可见」（OD-33、SF-24、Quote-to-Cash 规则 8），常称 FLS（Field-Level Security）。

它适合以下场景：

- 对象级已允许 `read`/`update`，但仍需隐藏或锁住个别敏感字段；
- 与 [`rbac`](rbac.md) 对象轴、[`ownership`](ownership.md) / [`org-scope`](org-scope.md) / `sharing` 记录轴**正交叠加**（SF-24）；
- 未授权字段从 UI / API 响应中剔除、掩码或只读（OD-33）。

它不适合：

- 本部门 / 组织切片的**整行**可见——那是 [`org-scope`](org-scope.md)；
- 对象级能否 create/read/update——那是 [`rbac`](rbac.md)；
- 单槽属主——那是 [`ownership`](ownership.md)；
- 单条例外分享整行——那是 `sharing`（G10）；
- 审批中冻结整单编辑——那是 [`lifecycle`](lifecycle.md) `field_rules`（可与本 Pattern **合取**，见下文）。

**易混句：** 能 `read` 这条 `Product` ≠ 能看见 `cost_price`；记录通过之后 FLS 仍可挡字段。

## 业务需求

一个可移植的字段安全模式至少需要确定：

- 哪个 Entity 声明 field-security；
- 哪些字段受约束；
- 各字段对哪些 L1 角色可读、对哪些可写；
- 可读是否默认蕴含可写（本版默认否）；
- 与对象轴 / 记录轴 / 状态机字段规则如何叠加。

## 解决方案

Pattern 声明挂在业务 Entity 上。Quote-to-Cash 蓝本（Product）：

```yaml
- name: Product
  fields:
    - { name: name, type: string, required: true }
    - { name: list_price, type: money, label: 标准价 }
    - name: cost_price
      type: money
      label: 成本价
      security: finance_only   # 便捷旁注 → 可读角色别名
  patterns:
    - name: crud
    - name: lookup
    - name: field-security
      params:
        fields:
          - field: cost_price
            readable_by: [finance, general_manager]
            # writable_by 省略；read_implies_write 默认 false
```

Expand 产生字段级 Capability IR 候选：

- 校验 `fields[].field` 存在于宿主；
- 解析旁注 `security:` 别名（若使用）为 `readable_by`（或等价）；
- 写入每字段的 `readable_by` / `writable_by` 角色集；
- 投影「未授权则剔除 / 掩码 / 只读」意图（具体机制属 Target）。

**不**注入记录级 grant；**不**修改 ownership / org-scope 谓词；**不**替代 rbac 对象矩阵。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `fields` | list | **是** | — | 非空；每项约束一个字段 |
| `fields[].field` | Field name | **是** | — | 宿主已有字段 |
| `fields[].readable_by` | role[] | 否* | — | 这些 L1 角色可读该字段 |
| `fields[].writable_by` | role[] | 否* | — | 这些 L1 角色可写该字段 |
| `read_implies_write` | boolean | 否 | **`false`** | 为 true 时，`readable_by` 自动并入可写集；成本价场景保持 false |
| 字段旁注 `security:` | alias | 便捷 | — | 展开为可读角色集（如 `finance_only`）；别名须可解析，否则 `PAT-002` |

\* 每项至少具备 `readable_by` 或 `writable_by` 之一（旁注展开后计入）。

未列入 `fields` 的字段：不受本 Pattern 约束（仅受对象级 rbac 等约束）。字段名不存在 → `PAT-003`。空 `fields` → `PAT-002`。

**不可读者不可写**（不变量）：即使用 `writable_by` 列出某角色，若其不在有效可读集中，写仍拒绝——或 Expand 期直接报 `PAT-INV-001`。推荐建模时保持 `writable_by ⊆ readable_by`。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6：

> `field-security` → **横切，与 SRA 正交**

它不是 L1 / L2 / L3「境」，不参与干系人边或组织切片求值；在「对象允许 ∧ 记录允许」之后裁剪字段面。

```text
对象轴:  rbac
记录轴:  ownership ∨ org-scope ∨ sharing ∨ rbac-wide-grant?
字段轴:  field-security          ← 本 Pattern
```

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| Odoo 字段 groups | OD-33 | 单字段标注；未授权从视图/API 移除 |
| SF FLS | SF-24 | 与对象 / 记录轴正交 |
| ERPNext Permission Level | EN-31 | **字段组**编号再授权——扩展 |
| Workday Security Domain | WD-30 | 域批量授权——扩展 |
| SN 字段 ACL 先于表 | SN-20 | 求值顺序：字段约束不可被「表级允许」吞掉 |
| 表达式结果派生 | WD-32 | 引用受限字段时结果字段安全性——扩展 |
| sra-laravel | — | 首版**未**实现字段 ACL；记录级管道与 FLS 正交 |

本版核心：**单字段 × `readable_by` / `writable_by`**。字段组、安全域、表达式派生见扩展候选。

## 模式总结

### POEA 六元组

| 要素 | `field-security` 候选定义 |
|---|---|
| Name | `field-security` |
| Intent | 为宿主指定字段的 L1 角色级读/写约束 |
| Params | **必选** `fields`；可选 `read_implies_write`（默认 false） |
| Requires | 宿主 Entity；所列 field 存在 |
| Expansion | 注入字段级 read/write 角色集；投影剔除/掩码意图 |
| Invariants | 正交于记录 grant；不可读者不可写；不收紧/替代对象 rbac 的「动作是否存在」 |

### 与其它 Pattern

- **rbac**：对象动作；FLS 叠加上去（SF-24）。
- **ownership / org-scope / sharing**：能否碰到该行；碰到后仍受 FLS。
- **lifecycle `field_rules`**：状态机下的可写性与 FLS **合取**，更严者生效（例如待批时全员不可改成本价，即便财务在 `writable_by` 中——若 `field_rules` 更严）。
- **Expression / computed**（WD-32）：结果字段安全性派生——扩展，本版不规范。

## 扩展候选（语料方案）

| 题 | 证据 | 候选 |
|---|---|---|
| 字段组 / Permission Level | EN-31 | `groups: [{ id, fields[], readable_by }]` |
| 安全域批量授权 | WD-30 | 域 → 字段集 → 角色 |
| 表达式安全性派生 | WD-32 | 引用受限字段 → 结果字段继承或抬升约束 |
| 旁注别名注册表 | Q2C `finance_only` | 全局 alias → role[] 映射资产 |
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

**正确方向：** 显式 `field-security` 限制 `cost_price.readable_by`。

## 尚未确定的语义

- 旁注别名（`finance_only` 等）的规范注册位置与版本化；
- API 未授权字段的规范表现（omit / mask / 403）；
- 与报表 / 导出通道是否强制同源 FLS（从业要求倾向「是」，Target 须可测）；
- WD-32 派生规则的形式化。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6（正交横切） |
| 二轴 / 字段 | SF-24、OD-33、SN-20 |
| 字段组 / 域 | EN-31、WD-30 |
| 表达式派生 | WD-32 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) |
| Conformance | [`conformance/level-2/quote-to-cash/manifest.yaml`](../../conformance/level-2/quote-to-cash/manifest.yaml) `pattern.field_security.cost_price` |

当前 Registry 可执行集仍仅 `crud`。本草案不接入编译器。`packages/sra-laravel` 首版无字段 ACL 实现。
