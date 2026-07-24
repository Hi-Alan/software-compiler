# Stakeholder Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/stakeholder.yaml`](../../patterns/registry/stakeholder.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## 应用场景

`stakeholder` 表达「宿主实例上声明**具名岗位字典**，并通过任命边把主体（人 / 组织）挂到岗位上」。典型说法是「任务要有策划、设计、执行、验收」「项目上有项目经理 / 财务 / 资料员」（对齐 [SRA](../../theory/SRA.md) L2-E；Salesforce Teams 一类实现）。

它适合以下场景：

- 同一业务对象上**多种异质职责**（每岗不同能力）；
- BIR 必须写出岗位码与基数，实现层再选用 SRA L2、中间表、Teams 等；
- 与 [`ownership`](ownership.md)（单槽退化）、[`assignment`](assignment.md)（同质派单动作）组合。

它不适合：

- 单槽属主 grant——那是 [`ownership`](ownership.md)；
- 同质多人受派（无岗位码）——那是 [`assignment`](assignment.md) 的 `multiplicity: multi`；
- 本部门整批可见——那是 [`org-scope`](org-scope.md)；
- 无岗位语义的逐条例外——那是 [`sharing`](sharing.md)；
- 全局角色 × 动作——那是 [`rbac`](rbac.md)。

**易混句：** BIR 用本 Pattern **声明需求**；[SRA](../../theory/SRA.md) L2 是**候选实现**，不是 BIR 本体。没有 Pattern 声明，就无法在实现层「选用 SRA」。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| 岗位码列表、每岗基数、主体类型包络 | 任命边：谁在哪个 `role_code` 上 |
| （可选）岗位 → 默认能力矩阵形状 | 矩阵在租户侧的具体成员（product overlay） |
| 任命动作词汇（若自带） | 具体 appoint/remove 历史 |

见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。

## 业务需求

- 哪个 Entity 声明 stakeholder；
- 有哪些 `role_code`、每岗 `cardinality`（one / many）；
- 主体可否为 `user` / `org`；
- 岗位匹配时是否注入记录级 grant（及动作集）；
- 任命靠自带 `appoint`/`remove`，还是与 [`assignment`](assignment.md) 组合；
- 与 ownership / sharing / org-scope 如何 OR 组合（RFC-0001）。

## 解决方案

```yaml
- name: Task
  patterns:
    - stakeholder:
        roles:
          - { code: planner,  cardinality: one }
          - { code: designer, cardinality: one }
          - { code: executor, cardinality: one }
          - { code: acceptor, cardinality: one }
        subject_types: [user]
        actions: [appoint, remove]
```

组织主体例（设计 / 执行 / 检验部门，见 [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)）：

```yaml
- stakeholder:
    roles:
      - { code: designing,  cardinality: one }
      - { code: executing,  cardinality: one }
      - { code: inspecting, cardinality: one }
    subject_types: [org]
```

Expand 产生权限/协作级 Capability IR 候选：

- 校验 `roles` 非空、`code` 唯一；
- 投影岗位字典与边形状 `(entity, role_code, subject)`；
- 可选注入记录级 grant：`subject matches current_user (or org membership) ∧ role → abilities`（单调 OR）；
- 注入任命动作词汇（若给出）；
- **不**写死 Target 必须用 SRA；**不**把具体任命人写进 BIR。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `roles` | role[] | **是** | — | 岗位列表；每项含 `code`（必填）、`cardinality`（默认 `one`） |
| `subject_types` | enum[] | 否 | `[user]` | 允许的主体：`user` \| `org` |
| `actions` | action[] | 否 | `[appoint, remove]` | 任命动作词汇 |
| `grant_actions` | action[] \| map | 否 | — | 省略=本版不强制注入 grant；给出则按岗或统一授予（与 ownership 同类） |

省略 `roles` 或空列表 → `PAT-002`。`code` 重复 → `PAT-003`。

### `roles[].cardinality`

| 值 | 语义 |
|----|------|
| **`one`** | 该岗至多一个 subject |
| **`many`** | 该岗允许多 subject（同岗多人） |

## 与其它 Pattern

- **[`ownership`](ownership.md)：** L2 单槽退化；有完整多岗位时用本 Pattern，ownership 仍可并存（例如另有商业属主）。
- **[`assignment`](assignment.md)：** 同质槽 + 派/转/认领；异质岗不用 assignment。可组合：assignment 动作写入某 `role_code` 的 subject。
- **[`org-scope`](org-scope.md) / [`sharing`](sharing.md)：** 粗可见或扁平例外；不能替代具名岗位。
- **[`rbac`](rbac.md)：** 谁可执行 appoint；对象级动作与岗位 grant 正交合取。
- **[SRA](../../theory/SRA.md)：** L2-E / L2-D 为实现蓝本；非唯一 Target。

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| SRA L2-E 边表 | theory/SRA | `(entity, role_code, subject)`；推荐实现之一 |
| Salesforce Account/Opportunity Team | SF | 具名成员 + 角色 |
| org-scope / sharing 硬凑多岗 | — | **非示例**；见划界 |

## 模式总结

### POEA 六元组

| 要素 | `stakeholder` 候选定义 |
|---|---|
| Name | `stakeholder` |
| Intent | 为宿主声明具名岗位字典与任命边（可选 grant） |
| Params | **必选** `roles`；可选 `subject_types` / `actions` / `grant_actions` |
| Requires | 宿主 Entity；roles 合法 |
| Expansion | 投影字典与边形状；可选 grant；注入任命动作；不绑定唯一 Target |
| Invariants | 不替代 ownership 单槽语义；不把同质 multi 冒充岗位；不把任命人写进 BIR |

## 非示例

### 1. 只用 theory「上 SRA」而不写 Pattern

产品说「实现用 SRA」，BIR 无 `stakeholder` → 需求未表达，无法选型与校验。

**正确方向：** BIR 挂本 Pattern；Target 再选 SRA 或其他。

### 2. 用 assignment 表达四岗

见 [`assignment` 非示例 6](assignment.md)。

### 3. 用多行 sharing 假装岗位

见 [`sharing`](sharing.md) / [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)。

### 4. 把具体用户写进 BIR

```yaml
# 错误
stakeholder:
  roles:
    - { code: planner, user: user_42 }
```

**正确方向：** BIR 只定 `code` / `cardinality`；任命是运行时边。

## 尚未确定的语义

- 岗位 → abilities 完整矩阵 DSL 与 tenant overlay；
- 与 L3 传导（`permission-propagation` 候选）的组合；
- `grant_actions` 按岗 map 的正式语法；
- 与 assignment 组合时动作名归一（assign vs appoint）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| POEA | [`theory/POEA.md`](../../theory/POEA.md) |
| 蓝本 | [SRA](../../theory/SRA.md) L2；SF Teams |
| 退化特例 | [`ownership`](ownership.md) |
| 同质对照 | [`assignment`](assignment.md) `multiplicity` |

当前 Registry 可执行集仍仅 `crud`。本草案不接入编译器。Quote-to-Cash 无本 Pattern 实例。
