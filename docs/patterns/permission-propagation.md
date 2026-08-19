# Permission-Propagation Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/permission-propagation.yaml`](../../patterns/registry/permission-propagation.yaml)  
> Scope: Business Pattern / access / proposed Level 2（SRA L3-P）  
> Discipline: [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`）

## 应用场景

`permission-propagation` 表达「子实体上的记录级 grant **不单独派人**，而由用户在**源（父）实体**上的具名岗位（或 ownership 退化角色），经声明的 `role → ability` 规则沿关联传导而来」。典型说法是「项目文档管理员可读下属合同」「项目经理可改本合同」（对齐 [SRA](../../theory/SRA.md) **L3-P**）。

它适合以下场景：

- 子单据（合同、订单、收款）权限跟父对象岗位走，避免给每条子记录批写 sharing / stakeholder；
- BIR 必须写出**显式**传导规则（源实体、关联字段、岗位码 → 动作），禁止仅靠约定；
- 与源侧 [`stakeholder`](stakeholder.md) / [`ownership`](ownership.md) 及记录轴其它 grant 按 [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md) **单调 OR** 叠加。

它不适合：

- 子实体**根本没有独立授权面**、check/list 全部归约到父——那是 [`master-detail`](master-detail.md) × 权限的 **`controlled_by_parent`（L3-C）** 交互，**与本 Pattern 互斥**（见 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)）；
- 本实例上任命具名岗位——那是 [`stakeholder`](stakeholder.md)（L2-E）；
- 无岗位语义的逐条例外——那是 [`sharing`](sharing.md)；
- 本部门整批可见——那是 [`org-scope`](org-scope.md)；
- 全局角色 × 动作——那是 [`rbac`](rbac.md)。

**易混句：** 本 Pattern = **声明式岗位传导（L3-P）**；L3-C = **权限随父、无子授权面**。二者不得同挂。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| `from` 源实体、`via` 关联字段、`rules`（role → actions） | 源实例上的任命边 / 属主值 |
| （可选）源角色是否含 ownership 退化码 | 列表集合化策略（EXISTS / whereHas / 物化） |

见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。

## 业务需求

- 哪个（子）Entity 声明传导；
- 权限从哪个源 Entity 传来（`from`）；
- 子记录如何指向源（`via` reference 字段）；
- 源上哪些 `role_code` 传导哪些动作；
- 源侧岗位从何处来（通常 `from` 上的 `stakeholder`；可选 ownership 退化）；
- 与 L3-C、其它记录级 Pattern 如何划界与 OR 组合。

## 解决方案

Pattern 声明挂在**目标（子）实体**上。蓝本（SRA R3 / sra-laravel L3-P）：

```yaml
- name: Project
  patterns:
    - stakeholder:
        roles:
          - { code: manager, cardinality: one }
          - { code: doc_admin, cardinality: many }
        subject_types: [user]
        grant_actions:
          manager: [read, update]
          doc_admin: [read]

- name: Contract
  fields:
    - { name: project, type: reference, target: Project, required: true }
  patterns:
    - crud
    - permission-propagation:
        from: Project
        via: project
        rules:
          - { role: doc_admin, actions: [read] }
          - { role: manager, actions: [read, update] }
```

Expand 产生权限级 Capability IR 候选：

- 校验 `from` 实体存在；`via` 为指向 `from` 的 reference；
- 校验每条 `rules[].role` 在源侧可解析（`from` 的 `stakeholder.roles`，或约定 ownership 退化码 `owner`）；
- 注入记录级 grant：`∃ 源 s = host.via` 且用户在 `s` 上具有 `role` 且该 role 对本宿主授予 `actions`（单调 OR）；
- 标注列表须集合化（不得对每行现场走图）；
- **不**注入对象级 rbac；**不**在子实体上伪造 stakeholder 任命边；**不**与 `controlled_by_parent` 同开。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `from` | Entity name | **是** | — | 源（父）实体；省略 → `PAT-002` |
| `via` | Field name | **是** | — | 宿主上指向 `from` 的 reference；省略 → `PAT-002` |
| `rules` | rule[] | **是** | — | 传导规则；每项含 `role`（必填）、`actions`（默认 `[read]`） |

`rules` 空列表 → `PAT-002`。`from` / `via` 不可解析 → `PAT-003`。`role` 在源侧不可解析 → `PAT-003`。宿主同时声明 `controlled_by_parent`（经 master-detail 交互）→ `PAT-CONFLICT-001`（见 RFC-0002）。

### `rules[].role`

| 来源 | 语义 |
|------|------|
| `from` 上 `stakeholder.roles[].code` | 标准：源侧具名岗位 |
| 约定码 `owner` | 当 `from` 声明 `ownership` 时，属主视为退化角色 |

### `rules[].actions`

匹配时授予的动作列表；默认 `[read]`。键须 ⊆ 宿主已登记动作词汇（与 rbac 同纪律）。

## 与 SRA 的关系

[`theory/SRA.md`](../../theory/SRA.md) §6 / §8.3：

> 未入库候选 → **`permission-propagation`（L3-P）**  
> L3-P：声明式 `Parent.role → Child.ability`；与 L3-C **互斥声明**

```text
记录轴:  ownership ∨ org-scope ∨ sharing ∨ stakeholder ∨ permission-propagation ∨ rbac-wide?
结构归约: master-detail → controlled_by_parent（L3-C；与本 Pattern 互斥）
横切:     State ∧ WSB（只能收紧；见 RFC-0002）
```

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| SRA L3-P / sra-laravel | theory/SRA；golden `l3-propagation-parent` | 显式规则 + 集合化 list |
| Salesforce 隐式父共享 / 关系传导 | SF 平台同构 | 付费消化复杂度；本 Pattern 要求**显式** rules |
| 批写 sharing / 子实体 stakeholder | — | **非示例**：授权爆炸、难审计 |
| master-detail  alone | SF-25 | 那是 L3-C，不是按岗传导 |

## 模式总结

### POEA 六元组

| 要素 | `permission-propagation` 候选定义 |
|---|---|
| Name | `permission-propagation` |
| Intent | 沿关联将源实体岗位（或 owner）传导为宿主记录级 grant |
| Params | **必选** `from`、`via`、`rules` |
| Requires | 宿主 Entity；`from` 可解析；`via` → `from`；源侧角色可解析；非 L3-C |
| Expansion | 注入传导记录 grant；monotone OR；标注集合化 list |
| Invariants | 只放开不收紧；不伪造子实体任命；与 `controlled_by_parent` 互斥；不把任命人写进 BIR |

### 与其它 Pattern

- **[`stakeholder`](stakeholder.md)：** 通常挂在 `from`；本 Pattern 消费其 `role_code`。
- **[`ownership`](ownership.md)：** 源侧可用 `role: owner` 退化传导。
- **[`master-detail`](master-detail.md)：** L3-C 交互与本 Pattern **互斥**；明细无独立授权面用 C，可独立授权子实体用 P。
- **ownership / org-scope / sharing / stakeholder / rbac-wide：** 同记录轴 **OR**（RFC-0001）。
- **[`rbac`](rbac.md)：** 对象轴；传导只贡献记录谓词。

## 非示例

### 1. 用 sharing 批写假装传导

```yaml
# 错误：每个 Contract 插入 RecordShare，模拟「项目经理可见」
```

**正确方向：** 本 Pattern + 源侧 stakeholder。

### 2. 与 controlled_by_parent 同挂

```yaml
# 错误：OrderLine 既 controlled_by_parent 又 permission-propagation
```

**正确方向：** 明细用 L3-C；可独立授权的子实体（如 Contract）用本 Pattern。

### 3. 只靠 master-detail 暗示「经理能读子单」

结构关系 ≠ 岗位传导。无 `rules` 则 BIR 未表达 L3-P。

### 4. 把具体用户写进 rules

```yaml
# 错误
rules:
  - { role: doc_admin, user: user_42, actions: [read] }
```

**正确方向：** 任命在源侧运行时边；BIR 只定 role → actions。

## 尚未确定的语义

- 多跳传导（祖 → 父 → 子）是否允许及深度上限；
- 源角色来自 L2-D 推导时，explain 路径如何标注（Target）；
- `via` 多态 / 多字段关联；
- 与 sharing「子行是否继承父分享」的交界（sharing 草案已标 unspecified）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `rules[]`：from / via / role → actions；任命仍在源侧运行时 |
| 核心 params | `rules[]` |
| proposed / unspecified | 多跳深度；via 多态 |
| Requires | from/via 可解析；非 L3-C |
| Expansion | 传导记录 grant（OR）；集合化 list 标注 |
| Invariants | 只放开；与 `controlled_by_parent` **互斥** |
| Composition | 纪律 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`） |
| render_touches | `fields: [record_level_propagation]`；`grants`；`grant_compose` |

**写 schema 候选枚举：** `conflicts_with: [master-detail.controlled_by_parent]`（机器字段候选）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 纪律 RFC | [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`） |
| 组合代数 | [RFC-0001](../rfcs/RFC-0001-permission-composition-algebra.md) |
| SRA 对照 | [`theory/SRA.md`](../../theory/SRA.md) §6、§8.3 |
| 实现证明 | [`packages/sra-laravel`](../../packages/sra-laravel/) L3-P；golden `l3-propagation-parent` |
| L3-C 对照 | [`master-detail.md`](master-detail.md)；SF-25 |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
