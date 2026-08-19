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

## BIR 包络 vs 租户配置（§1.5）

对齐 [BM-SPEC §1.5](../../theory/BM-SPEC.md) / [appendix-b X7](../../spec/appendix-b-open-decisions.md) 与 [`field-security`](field-security.md) 样板。多租户各有编号规则时：**不要**为每个租户 fork BIR；用 product 姿态 + overlay。

### 分层

| 进 BIR（不变包络） | 租户运行时（个性化） | 永远是运行时 |
|--------------------|----------------------|--------------|
| `field`；`allocate_on`（取号时机） | 具体 `mask` / `reset`（product overlay） | 当前序号、已占用号段、已分配字符串 |
| Naming Series 能力；允许的 token 集 | 前缀、日期段、SEQ 宽度（在 ceiling 内） | — |
| 可选 `floor` / `ceiling`（掩码/重置约束） | `admin: overlay` 改种子，不得破包络 | — |

```text
effective_mask / reset ≈ clamp(floor ∪ tenant_overlay ∪ recommend?, ceiling?)
```

- **product：** BIR 里的 `mask` / `reset` = **recommend 种子**（Q2C 的 `QT-{YYYY}-{SEQ:5}` / `yearly`），**不是**全市场封闭终态。租户改前缀或重置周期 → 管理员配置面，**不改 BIR**。
- **embedded：** 同字段语法 = **编译期封闭终态**；无 overlay 管道（改规则则改 BIR 再编译）。

### 双姿态

| 姿态 | `mask` / `reset` 含义 | 无显式 `admin` 时 | Expansion |
|------|----------------------|-------------------|-----------|
| **product** | recommend | 继承 → `overlay` | 投影 sequence 定义 **及** Target overlay 配置面 |
| **embedded** | 封闭终态 | 继承 → `off` | 静态 sequence 定义；**不**投影 overlay UI |

项级 `admin` 可覆盖姿态默认。

### 建议锁在 BIR（勿放租户可任意改）

| 项 | 原因 |
|----|------|
| `field` | 承载字段是产品结构 |
| `allocate_on` | create vs validate 是业务规则（DL-21），不是皮肤 |
| 是否启用 sequence | 有无业务单号是产品决策 |
| token 词汇 / Naming Series 边界 | 禁止 Prompt/PK 等模式漂移 |

租户最常改：**前缀、日期段、`{SEQ:n}` 宽度、`reset`**——落在 overlay，可选 `ceiling` 卡住合规（如「必须含年」「SEQ ≥ 5」）。

### 多租户 vs 多公司

| 轴 | 含义 | 配置落点 |
|----|------|----------|
| **多租户** | 租户间隔离计数器与 overlay | 每租户一份 overlay；BIR 共享 |
| **多公司**（同租户内） | 常要每公司一条序列 | 运行时维度键 `(tenant, company, sequence_key) → counter`；**不是**每公司一份 BIR（细节仍见尚未确定） |

**反模式：** product 下为每个租户 fork `business.model.yaml` 改一行 mask；把当前序号写进 BIR；用多个 Pattern 名区分租户规则。

## 业务需求

一个可移植的编号器至少需要确定：

- 哪个 Entity、哪个字符串字段承载正式编号；
- 掩码形状与允许的 token；
- 宿主/模型的 `config_posture`（或 Target 默认）；
- product：`mask`/`reset` 为 recommend，可选 floor/ceiling + overlay；embedded：封闭终态；
- 序号是否、以及按何种周期重置；
- 何时分配：创建时，还是某 lifecycle `action`；
- 正式号分配后能否经普通 `update` 改写；
- 与 lifecycle / document-flow / versioning 如何划界。

## 解决方案

### product 蓝本（Quote-to-Cash）

`mask` / `reset` 为 **recommend**（省略 `allocate_on` ≡ 默认 `create`）：

```yaml
# config_posture: product   # 根元数据或 Target 默认
- name: Quote
  fields:
    - { name: quote_number, type: string, label: 报价单号 }
  patterns:
    - name: crud
    - name: sequence
      params:
        field: quote_number
        mask: "QT-{YYYY}-{SEQ:5}"   # = recommend 种子
        reset: yearly
        # allocate_on: create   # 默认；进 BIR 不变包络
        # 可选包络（proposal）：
        # floor: { mask_must_include: [SEQ] }
        # ceiling: { reset: [never, yearly, monthly], seq_width_max: 8 }
        # admin: overlay   # 可省略：继承 product → overlay
```

租户要把前缀改成 `ACME-` 或改成 `monthly` → 管理员 overlay，**不**改上述 BIR。

### embedded 蓝本（同一语法，封闭终态）

```yaml
# config_posture: embedded
- name: Quote
  patterns:
    - name: sequence
      params:
        field: quote_number
        mask: "QT-{YYYY}-{SEQ:5}"   # = 编译期封闭终态
        reset: yearly
        # admin: off   # 可省略：继承 embedded → off
```

### DL-21 风格（变迁时取正式号）

`allocate_on` 属包络（两种姿态都进 BIR，不由租户 overlay 改时机）：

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
        allocate_on: { kind: action, name: validate }
```

Expand 产生数据族 Capability IR 候选：

- 确保 `field` 存在且为可承载字符串的字段类型；
- 校验 `mask` token 集合；解析 `config_posture` 与项级 `admin`；
- 投影 sequence 定义（`field` / `allocate_on` 为包络；`mask` / `reset` 按姿态为 recommend 或封闭终态）；
- **product / overlay：** 投影分配意图 **及** Target sequence 配置面；
- **embedded / off：** 仅静态定义；**不**投影 overlay UI；
- 在 `create` 或指定 lifecycle `action` 上挂「分配编号」副作用意图；
- **不**把当前计数器 / 租户终态 mask 表写入 BIR（product）；**不**生成审批 / 状态机 / 主键策略。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `field` | Field name | **是** | — | 承载正式编号的字符串字段（BIR 包络） |
| `mask` | string | **是** | — | 编号掩码；**product = recommend**，**embedded = 封闭终态** |
| `reset` | enum | 否 | `never` | `never` \| `yearly` \| `monthly` \| `daily`；姿态语义同 `mask` |
| `allocate_on` | `lifecycle_pin` | 否 | `{ kind: action, name: create }` | 取号时机；**两种姿态均进 BIR 包络**，见专节 |
| `floor` | object | 否 | — | 产品硬下限（proposal；如必须含 `{SEQ:n}`） |
| `ceiling` | object | 否 | — | 产品上界（proposal；如允许的 `reset` 集、SEQ 宽度上限） |
| `admin` | `overlay` \| `off` | 否 | 随姿态 | 省略时 product→`overlay`，embedded→`off` |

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
| `{ kind: action, name: X }` | 宿主 **MUST** 有 [`lifecycle`](lifecycle.md)；`X` **MUST** ∈ 某条 `transitions[].action`；否则 `PAT-003` |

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
| Params | `field`、`mask` 必填；`reset` 默认 `never`；`allocate_on` 默认 `create`；可选 floor/ceiling/admin |
| Requires | 宿主 Entity；`field` 存在；`allocate_on.action` 时要求 lifecycle 含该 action |
| Expansion | 投影 sequence 定义（含姿态）；create/action 挂分配意图；product 可投影 overlay 面 |
| Invariants | 正式号不可经普通 update 改写；不把计数器/租户终态 mask 表写入 BIR（product）；同一 field 不重复声明 |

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
      allocate_on: { kind: action, name: validate }  # 宿主无 lifecycle → PAT-003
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

### 5. product 下为租户 fork BIR 改 mask

```yaml
# 错误：每个客户一份 business.model.yaml，只为改前缀
mask: "ACME-{YYYY}-{SEQ:5}"
```

**正确方向：** 保持 recommend（如 Q2C 的 `QT-…`）；租户在 overlay 改前缀；必要时用 `ceiling` 限制可改范围。见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。

### 6. embedded 却期望热改掩码

`config_posture: embedded` 且 `admin: off` 时，不应指望运行时 UI 改 mask/reset 而不重编译；要热改则 `admin: overlay` 或改用 product。

## 尚未确定的语义

- draft 阶段临时号（`PROV...`）形状与是否占用正式号段（DL-21 细节）；
- 多公司 / 多组织独立序列的维度键形状（与 multi-company 交互；原则：运行时分桶，不 fork BIR）；
- `floor` / `ceiling` 对象的正式 schema（SEQ 宽度、必含 token、允许的 reset 集）；
- 并发取号与空洞（跳号）的 Target 保证级别；
- EN-07 另三态：字段值命名、Prompt 手填、格式化串（非 Naming Series）；
- 同一实体多个 sequence 字段的完整组合测试矩阵；
- `config_posture` 根字段 vs Target 默认的优先级（与 FLS / X7 同槽）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `field` / mask / reset / `allocate_on` / admin；计数器值 ∈ 运行时 |
| 核心 params | `field` 必填；mask/reset 视 posture |
| proposed / unspecified | 临时号；多公司维度键形状 |
| Requires | 字段存在；`allocate_on.action` 时须 lifecycle 含该 action |
| Expansion | 取号副作用意图；overlay 面 |
| Invariants | 非 surrogate PK；未知 mask token 拒绝 |
| Composition | 与 lifecycle 挂 `allocate_on`；≠ document-flow |
| render_touches | `fields: [sequence_number]` |

**写 schema 候选枚举：** mask token **本版已封闭**（见参数决议）；`allocate_on` ∈ `lifecycle_pin`（`{ kind: action, name: create }` | `{ kind: action, name: <action> }`）；`admin ∈ {overlay, off}`。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| BIR vs 租户配置 | [BM-SPEC §1.5](../../theory/BM-SPEC.md)；[appendix-b X7](../../spec/appendix-b-open-decisions.md)；[`field-security.md`](field-security.md) |
| Naming Series 参数空间 | [`corpus/systems/erpnext.md`](../../corpus/systems/erpnext.md) EN-07 |
| ir.sequence | [`corpus/systems/odoo.md`](../../corpus/systems/odoo.md) OD-27 |
| 验证时取号 | [`corpus/systems/dolibarr.md`](../../corpus/systems/dolibarr.md) DL-21 |
| 每表自动编号 | [`corpus/systems/servicenow.md`](../../corpus/systems/servicenow.md) SN-08 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) Quote / SalesOrder / Invoice |
| Conformance 挂点 | [`examples/quote-to-cash/traceability.yaml`](../../examples/quote-to-cash/traceability.yaml) `pattern.sequence` |
| 与 lifecycle 交互 | [`docs/patterns/lifecycle.md`](lifecycle.md) |

[`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) 中 sequence 实例省略 `allocate_on`，按本草案等价于 `create`；在 **product** 姿态下其 `mask`/`reset` 读作 recommend 种子。实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
