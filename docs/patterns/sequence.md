# Sequence Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/sequence.yaml`](../../patterns/registry/sequence.yaml)  
> Scope: Business Pattern / data（身份/编号）/ proposed Level 3

## 应用场景

`sequence` 表达「宿主实体按**编号掩码**自动分配业务单号，并可按期重置序号」。典型说法是「报价单号 `QT-2026-00001`」「发票按月重置」（EN-07 Naming Series、OD-27、DL-21、SN-08；Quote-to-Cash 蓝本）。

它适合以下场景：

- 单据需要人类可读、可排序的业务编号（非仅内部 surrogate key）；
- 掩码含日期段与递增序号，且可按年/月/日重置；
- 取号时机为**创建时**，或绑在某条 [`lifecycle`](lifecycle.md) 变迁动作上（DL-21：validate 时发正式号）。

它不适合：

- 数据库自增主键 / UUID——那是存储实现，不是业务编号 Pattern；
- Cancel 后 Amend 产生 `-1`、`-2` 修订后缀——那是 versioning（EN-22），不是本 Pattern；
- 运行时弹窗手填编号（EN-07 Prompt）、或「用某字段值当号」——本版只钉 Naming Series，另三态见尚未确定；
- 业务字段冻结副本——那是 `snapshot`；
- 单据派生溯源——那是 `document-flow`。

**易混句：** sequence = **按掩码发业务号**；不是主键，不是修订链，不是手填 Prompt。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| `field` / `mask` / `reset` / `allocate_on` | 当前序号计数器、已占用号段 |
| 取号挂点（create 或 lifecycle action） | 具体分配出的字符串值 |

见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。

## 业务需求

一个可移植的编号器至少需要确定：

- 哪个 Entity、哪个字符串字段承载正式编号；
- 掩码形状与允许的 token；
- 序号是否、以及按何种周期重置；
- 何时分配：创建时，还是某 lifecycle `action`；
- 正式号分配后能否经普通 `update` 改写；
- 与 lifecycle / document-flow / versioning 如何划界。

## 解决方案

Pattern 声明挂在业务 Entity 上。Quote-to-Cash 蓝本（省略 `allocate_on` ≡ 默认 `create`）：

```yaml
- name: Quote
  fields:
    - { name: quote_number, type: string, label: 报价单号 }
  patterns:
    - name: crud
    - name: sequence
      params:
        field: quote_number
        mask: "QT-{YYYY}-{SEQ:5}"
        reset: yearly
        # allocate_on: create   # 默认；可省略
```

DL-21 风格（变迁时取正式号）：

```yaml
- name: Invoice
  fields:
    - { name: ref, type: string }
    - name: state
      type: enum
      values: [draft, validated, cancelled]
  patterns:
    - name: lifecycle
      params:
        field: state
        states: [draft, validated, cancelled]
        initial: draft
        transitions:
          - { from: draft, to: validated, action: validate }
          - { from: validated, to: cancelled, action: cancel }
    - name: sequence
      params:
        field: ref
        mask: "FA{YY}{MM}-{SEQ:4}"
        reset: monthly
        allocate_on: { action: validate }
```

Expand 产生数据族 Capability IR 候选：

- 确保 `field` 存在且为可承载字符串的字段类型；
- 校验 `mask` token 集合；投影 sequence 定义（mask / reset / allocate_on）；
- 在 `create` 或指定 lifecycle `action` 上挂「分配编号」副作用意图；
- **不**把当前计数器写入 BIR；**不**生成审批 / 状态机 / 主键策略。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `field` | Field name | **是** | — | 承载正式编号的字符串字段 |
| `mask` | string | **是** | — | 编号掩码，见下方 token |
| `reset` | enum | 否 | `never` | `never` \| `yearly` \| `monthly` \| `daily` |
| `allocate_on` | `create` \| `{ action: string }` | 否 | `create` | 取号时机；见专节 |

`field` / `mask` 省略 → `PAT-002`。非法 `reset` → `PAT-002`。

### Mask tokens（本版封闭集）

| Token | 含义 |
|-------|------|
| `{YYYY}` | 四位年 |
| `{YY}` | 两位年 |
| `{MM}` | 两位月 |
| `{DD}` | 两位日 |
| `{SEQ:n}` | 零填充递增序号，宽度 `n`（正整数） |

字面量可与 token 混排（如 `QT-{YYYY}-{SEQ:5}`）。未知 `{…}` token → `PAT-002`。

### `allocate_on` 校验

| 值 | 要求 |
|----|------|
| 省略或 `create` | 创建宿主记录时分配；**不**要求宿主有 lifecycle |
| `{ action: X }` | 宿主 **MUST** 有 [`lifecycle`](lifecycle.md)；`X` **MUST** ∈ 某条 `transitions[].action`；否则 `PAT-003` |

同一宿主可挂多个 `sequence`（不同 `field`，如未来扩展）；同一 `field` 重复声明 → `PAT-CONFLICT-001`。

## 与 lifecycle 的结合

| | `lifecycle` | `sequence` |
|---|---|---|
| 管什么 | 状态集、变迁、动作名 | 掩码、重置、取号时机 |
| 不管什么 | 号码从哪来 | 状态机拓扑 |

**方案 C（本版决议）：**

1. **默认** `allocate_on: create`——与 OD-27 / SN-08 / Quote-to-Cash 一致；无 lifecycle 也可挂 sequence。
2. **可选** `allocate_on: { action: X }`——与 DL-21 一致：仅在命名变迁成功时分配正式号。
3. 时机规则由 **sequence 参数**声明，不在 lifecycle 内分配号码；lifecycle 只提供动作挂点。

**不变量（正式号）：** 一旦分配写入 `field`，不得经普通 `crud.update` 改写该字段；更正路径（作废重开、管理员纠错）属 Target / Escape，本版不规定。

临时号（如 DL-21 的 `PROV...`）形状与是否在 draft 阶段占用号段——见尚未确定。

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| EN Naming Series | EN-07 | 掩码 + 按期重置；参数空间蓝本 |
| OD ir.sequence | OD-27 | 前缀/日期/按年重置 |
| DL 验证时取号 | DL-21 | `allocate_on.action` |
| SN 每表自动编号 | SN-08 | 定论级第四证 |
| EN Prompt / 字段值 / 格式化 | EN-07 另三态 | 本版不收录，进 unspecified |
| EN Amend `-1` | EN-22 | **不是** sequence |

## 模式总结

### POEA 六元组

| 要素 | `sequence` 候选定义 |
|---|---|
| Name | `sequence` |
| Intent | 按掩码为宿主分配业务编号，支持按期重置与可选 lifecycle 取号时机 |
| Params | `field`、`mask` 必填；`reset` 默认 `never`；`allocate_on` 默认 `create` |
| Requires | 宿主 Entity；`field` 存在；`allocate_on.action` 时要求 lifecycle 含该 action |
| Expansion | 投影 sequence 定义；在 create 或指定 action 上挂分配意图 |
| Invariants | 正式号不可经普通 update 改写；不把计数器写入 BIR；同一 field 不重复声明 |

### 与其它 Pattern

- **lifecycle：** 见上文结合专节；完整绑定见 [`lifecycle.md`](lifecycle.md)。
- **audit-log：** 可记录「何时取号」；不替代编号分配。
- **snapshot：** 冻结业务字段副本 ≠ 发号。
- **document-flow：** 派生单据可各挂自己的 sequence；溯源链不是编号器。
- **versioning（EN-22）：** 修订后缀另议，勿塞进 mask。

## 非示例

### 1. 把 sequence 当 surrogate PK

```yaml
# 错误：用 sequence 替代内部主键
- sequence: { field: id, mask: "{SEQ:10}" }
```

**正确方向：** 内部 id 由 Target/存储约定；业务单号另字段 + sequence。

### 2. `allocate_on.action` 但无 lifecycle

```yaml
patterns:
  - sequence:
      field: ref
      mask: "X-{SEQ:4}"
      allocate_on: { action: validate }  # 宿主无 lifecycle → PAT-003
```

### 3. 用 sequence 表达 Amend 修订链

```text
# 错误：SO-0001-1、SO-0001-2 当作 sequence mask 语义
```

**正确方向：** versioning / 修订链（EN-22），不是 Naming Series。

### 4. 未知 mask token

```yaml
mask: "QT-{UUID}"   # PAT-002
```

## 尚未确定的语义

- draft 阶段临时号（`PROV...`）形状与是否占用正式号段（DL-21 细节）；
- 多公司 / 多组织独立序列（与 multi-company 交互）；
- 并发取号与空洞（跳号）的 Target 保证级别；
- EN-07 另三态：字段值命名、Prompt 手填、格式化串（非 Naming Series）；
- 同一实体多个 sequence 字段的完整组合测试矩阵。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| Naming Series 参数空间 | [`corpus/systems/erpnext.md`](../../corpus/systems/erpnext.md) EN-07 |
| ir.sequence | [`corpus/systems/odoo.md`](../../corpus/systems/odoo.md) OD-27 |
| 验证时取号 | [`corpus/systems/dolibarr.md`](../../corpus/systems/dolibarr.md) DL-21 |
| 每表自动编号 | [`corpus/systems/servicenow.md`](../../corpus/systems/servicenow.md) SN-08 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) Quote / SalesOrder / Invoice |
| Conformance 挂点 | [`examples/quote-to-cash/traceability.yaml`](../../examples/quote-to-cash/traceability.yaml) `pattern.sequence` |
| 与 lifecycle 交互 | [`docs/patterns/lifecycle.md`](lifecycle.md) |

[`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) 中 sequence 实例省略 `allocate_on`，按本草案等价于 `create`。当前 Registry 可执行集仍仅 `crud`；本草案不接入编译器。
