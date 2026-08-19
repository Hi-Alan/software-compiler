# Multi-Company Pattern Spec

> Status: `proposal-draft`；规范状态 `Unspecified`（RFC-0006 `draft`）  
> Registry entry: [`patterns/registry/multi-company.yaml`](../../patterns/registry/multi-company.yaml)  
> Scope: Business Pattern / data / proposed Level 3  
> RFC: [`docs/rfcs/RFC-0006-multi-company-tenancy.md`](../../docs/rfcs/RFC-0006-multi-company-tenancy.md)

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| 维度字段（`dimensions`）、双开关（`shared_definitions` / `data_crossing`） | 租户/组织槽取值、跨租户可见集；embedded 姿态下的 overlay |

「数据属于哪个租户」「谁可见」的求值属身份/Target，不进本 Pattern Expansion。

## 应用场景

`multi-company` 表达「业务实体的数据按一个或多个组织/租户维度归属」，并暴露两个正交开关：

- **`shared_definitions`（定义共享）**：目录/定义数据（国家、币种、付款条件等）跨租户共享可见（EP-13）。
- **`data_crossing`（数据跨界）**：运营数据可跨租户边界可见（EP-13）。

典型说法是「销售订单按公司×站点切分；付款条件表在所有公司共享」（OD-34 / EP-13）。

它适合以下场景：

- 多组织/多公司运营，数据须按组织维度隔离；
- 部分定义数据需跨租户共享（字典共享）；
- 合规/集团内存在跨公司可见的运营数据。

它不适合：

- 「当前用户能看哪些记录」——那是 [`org-scope`](org-scope.md)（访问轴）；
- 单条记录例外授权——那是 [`sharing`](sharing.md)（G10）；
- 全局角色 × 动作矩阵——那是 [`rbac`](rbac.md)；
- 把 partition 维度当隐式约定强塞每实体——违反 X7 双姿态与 02-kernel §1。

## 业务需求

一个可移植的多租户模式至少需要确定：

- 宿主数据按哪些维度字段归属（`dimensions`）；
- 定义数据是否跨租户共享（`shared_definitions`）；
- 运营数据是否可跨界可见（`data_crossing`）；
- 与访问轴（`org-scope` / `sharing` / `rbac`）如何正交叠加。

## 解决方案

Pattern 声明挂在业务 Entity 上：

```yaml
- name: SalesOrder
  fields:
    - { name: company, type: reference, target: Company, required: true }
    - { name: site, type: reference, target: Site, required: true }
  patterns:
    - name: multi-company
      params:
        dimensions: [company, site]
        shared_definitions: false
        data_crossing: false
```

Expand 产生数据分区级 Capability IR 候选：

- 标记宿主的租户维度字段；
- 注入数据分区元数据（`partition_dimensions`）；
- 按 `shared_definitions` 标记跨租户共享目录角色；
- 按 `data_crossing` 放宽分区谓词。

**不**生成 CRUD 页面；**不**产出记录级 grant；**不**替代 `org-scope` 等访问侧检查。

### 与访问轴的正交（RFC-0001）

```text
# 数据侧（本 Pattern）：数据属于租户 T
partition(T) ⇔ ∧_d (record.dimension[d] = T.d)

# 访问侧（org-scope/sharing/rbac，RFC-0001 单调 OR）：
allowed(op, r, u) ⇔ ∨ { ownership?, org-scope?, sharing?, rbac-grant?, … }
# 最终可见 ⇔ partition(record) 落在 u 的可见租户集 ∪ shared_definitions ∪ data_crossing
```

- `multi-company` 约束**数据归属**；`org-scope` 等约束**访问授权**；二者经组合代数正交叠加，不得互相伪装。
- `shared_definitions=true` 的目录对所有租户可见，但业务单据引用它仍由 `org-scope` 决定。
- `data_crossing=true` 放宽分区谓词，须与 `org-scope` 显式交互规则并存，不构成访问 grant。

## 参数决议

| 参数 | 类型 | 必填 | 默认 | 语义 |
|---|---|---|---|---|
| `dimensions` | `FieldName+` | 是（≥1） | `[company]` | 数据归属维度字段；如 `[company]` 或 `[company, site]` |
| `shared_definitions` | boolean | 否 | `false` | 定义/字典数据是否跨租户共享 |
| `data_crossing` | boolean | 否 | `false` | 运营数据是否可跨租户可见 |

`dimensions` 任一字段不存在或非 `reference` → `PAT-003`；维度字段被 `master-detail` 强属主占用 → `PAT-CONFLICT-001`。

## 与 X7 双姿态的关系

[`spec/appendix-b` X7](../../spec/appendix-b-open-decisions.md) 已立「BIR 包络 vs 租户配置面」双姿态：

- **product**：partition 维度锁进 BIR，不得每租户 fork BIR 加维度；
- **embedded**：允许租户管理员 overlay 维度/共享策略，但须经边界约束。

本 Pattern 显式消费该双姿态。

## 模式总结

### POEA 六元组

| 要素 | `multi-company` 提案定义 |
|---|---|
| Name | `multi-company` |
| Intent | 声明宿主数据按组织/租户维度切分，暴露定义共享与数据跨界双开关 |
| Params | `dimensions: FieldName+`；`shared_definitions` / `data_crossing` |
| Requires | 宿主 Entity；`dimensions[]` 可解析为合法 `reference` |
| Expansion | 标记租户维度；注入分区元数据；按双开关标记共享/跨界 |
| Invariants | 维度为 reference；不产出记录级 grant；与访问轴正交 |

### 与 `org-scope` / [`sharing`](sharing.md) / [`rbac`](rbac.md)

```text
可见(op, r, u) ⇔ partition(r) 落在 (u 可见租户集 ∪ shared_definitions ∪ data_crossing)
                   ∧ allowed(op, r, u)   # org-scope ∨ sharing ∨ rbac …（RFC-0001 OR）
```

- **org-scope**：访问轴 grant；本 Pattern 是数据轴，二者正交。
- **sharing**：单条记录例外授权，独立于 partition。
- **rbac**：决定谁持有 `managed_orgs` / 租户 scope 能力。

## 尚未确定的语义

- embedded 姿态下 partition overlay 的边界约束（X7）；
- 纯 SaaS 单 schema / 跨云租户隔离形态；
- `data_crossing` 与 `org-scope` 谓词的完整交互规则（需交互 RFC）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 维度字段、双开关；租户槽取值 ∈ 运行时/身份 |
| 核心 params | `dimensions`（≥1）；`shared_definitions` / `data_crossing` |
| proposed / unspecified | embedded overlay；跨 schema 隔离 |
| Requires | 宿主 Entity；维度字段可解析为 reference |
| Expansion | 数据分区元数据；共享/跨界标记 |
| Invariants | 维度为 reference；不产出 grant；与访问轴正交 |
| Composition | 与 org-scope/sharing/rbac 正交（RFC-0001） |
| render_touches | `partition_dimensions`；`shared_definition_roles`；`data_crossing_flags` |

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory 与状态 | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 双开关证据 | [`corpus/systems/infor-epicor.md`](../../corpus/systems/infor-epicor.md) EP-13 |
| domain separation | [`corpus/systems/servicenow.md`](../../corpus/systems/servicenow.md) SN-22 |
| 多公司 | OD-34 / DL-34 |
| 访问轴组合 | [`docs/rfcs/RFC-0001-permission-composition-algebra.md`](../rfcs/RFC-0001-permission-composition-algebra.md) |
| 配置分层双姿态 | [`spec/appendix-b-open-decisions.md`](../../spec/appendix-b-open-decisions.md) X7 |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
