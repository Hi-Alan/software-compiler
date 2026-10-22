# Multi-Company Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-25
> **Authority:** yes（`multi-company` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；规范状态 `Unspecified`（RFC-0006 `draft`）  
> Registry entry: [`patterns/registry/multi-company.yaml`](../../patterns/registry/multi-company.yaml)  
> Scope: Business Pattern / data / proposed Level 3  
> RFC: [`docs/rfcs/RFC-0006-multi-company-tenancy.md`](../../docs/rfcs/RFC-0006-multi-company-tenancy.md)

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| 维度字段（`dimensions`，required/禁空）、`shared_definitions`（实体级）、`cross_partition` 枚举 | 租户/组织槽取值、跨租户可见集求值；embedded 姿态下的 overlay |

「数据属于哪个租户」「谁可见」的求值属身份/Target，不进本 Pattern Expansion。

## 应用场景

`multi-company` 表达「业务实体的数据按一个或多个组织/租户维度归属」，并暴露两个正交开关：

- **`shared_definitions`（定义共享）**：目录/定义数据（国家、币种、付款条件等）跨租户共享可见（EP-13）。**本版粒度 = 实体级**：`true` 即整实体共享（见「共享粒度决议」）。
- **`cross_partition`（数据跨界，原 `data_crossing` 布尔收窄为枚举）**：运营数据跨租户边界的可见形态——`none`（默认）| `read_all` | `declared_pairs`（见参数决议）。

典型说法是「销售订单按公司×站点切分；付款条件表在所有公司共享」（OD-34 / EP-13）。

它适合以下场景：

- 多组织/多公司运营，数据须按组织维度隔离；
- 部分定义数据需跨租户共享（字典共享）；
- 合规/集团内存在跨公司可见的运营数据。

它不适合：

- 「当前用户能看哪些记录」——那是 [`org-scope`](org-scope.md)（访问轴）；
- 单条记录例外授权——那是 [`sharing`](sharing.md)（G10）；
- 全局角色 × 动作矩阵——那是 [`rbac`](rbac.md)；
- **company-dependent 字段**（同一定义数据每公司一份参数，如成本/售价/科目映射）——本版无承载位置，Unspecified（见尚未确定）；
- **跨公司对开单据**（A 公司 SO 确认自动生成 B 公司 PO/Bill + transit 过账）——inter-company 派生语义，Unspecified（非 `cross_partition` 可见性开关）；
- **合并报表（consolidation）**——划归 report 族（Odoo consolidation / SAP EC-CS 同形），本 Pattern 只管数据归属；
- 把 partition 维度当隐式约定强塞每实体——违反 X7 双姿态与 02-kernel §1。

## 业务需求

一个可移植的多租户模式至少需要确定：

- 宿主数据按哪些维度字段归属（`dimensions`）；
- 定义数据是否跨租户共享（`shared_definitions`）；
- 运营数据跨租户可见的形态（`cross_partition`）；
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
        cross_partition: none
```

Expand 产生数据分区级 Capability IR 候选：

- 标记宿主的租户维度字段（并校验各维度字段 `required: true`，值禁空）；
- 注入数据分区元数据（`partition_dimensions`）；
- 按 `shared_definitions` 标记跨租户共享目录角色（实体级）；
- 按 `cross_partition` 枚举投影跨界形态（本版仅 `none` 规范化）。

**不**生成 CRUD 页面；**不**产出记录级 grant；**不**替代 `org-scope` 等访问侧检查。

### 与访问轴的正交（RFC-0001）

```text
# 数据侧（本 Pattern）：数据属于租户 T
partition(T) ⇔ ∧_d (record.dimension[d] = T.d)

# 访问侧（org-scope/sharing/rbac，RFC-0001 单调 OR）：
allowed(op, r, u) ⇔ ∨ { ownership?, org-scope?, sharing?, rbac-grant?, … }
# 最终可见 ⇔ partition(record) 落在 u 的可见租户集 ∪ shared_definitions ∪ cross_partition 放宽集
```

- `multi-company` 约束**数据归属**；`org-scope` 等约束**访问授权**；二者经组合代数正交叠加，不得互相伪装。
- `shared_definitions=true` 的目录对所有租户可见（**实体级**，见共享粒度决议），但业务单据引用它仍由 `org-scope` 决定。
- `cross_partition ≠ none` 时放宽分区谓词，须与 `org-scope` 显式交互规则并存，不构成访问 grant（见参数决议）。

### 多维匹配语义（本版定死）

```text
partition(r, T) ⇔ ∧_d (r.dimensions[d] = T.d)     # 全维 AND，无逐维独立上卷
```

- **全维 AND**：`dimensions` 中每个维度的值都必须与目标租户槽匹配——`company` 匹配但 `site` 不同 ⇒ 不可见。这是纯静态展开问题，本版定死，不挂 Unspecified。
- **维度值禁空**：运营数据宿主的维度字段 MUST `required: true` 且值非空；「空值 = 全公司共享」的记录级混合语义（Odoo `company_id = false` 并存）→ Unspecified（见共享粒度决议）。
- 上卷继承（company 匹配即可见、site 缺省继承）**不是**本版语义。

## 参数决议

| 参数 | 类型 | 必填 | 默认 | 语义 |
|---|---|---|---|---|
| `dimensions` | `FieldName+` | 是（≥1） | `[company]` | 数据归属维度字段；如 `[company]` 或 `[company, site]`；各字段 MUST 为 `required` reference（禁空，见多维匹配） |
| `shared_definitions` | boolean | 否 | `false` | 定义/字典数据是否跨租户共享（**本版实体级**） |
| `cross_partition` | `none` \| `read_all` \| `declared_pairs` | 否 | `none` | 运营数据跨租户可见形态；**本版仅 `none` 规范化**，`read_all`/`declared_pairs` 已收窄为枚举但语义 Unspecified（见下） |

### `cross_partition` 枚举化（原 `data_crossing` 布尔收窄）

单一布尔无法确定 Expand 生成什么谓词（放宽到全集？白名单对？只读？），破坏确定性：

| 值 | 语义 | 本版状态 |
|---|------|----------|
| `none` | 不放宽：运营数据仅本租户可见 | **规范化**（默认） |
| `read_all` | 跨界数据对全部租户只读可见（集团总览口径） | Unspecified |
| `declared_pairs` | 显式声明的公司对白名单（声明式、可静态展开） | Unspecified（含公司对列表语法） |

枚举化本身是确定性改进：Expand 对已知值可判行为，未知值 → `PAT-002`；与 `org-scope` 的完整交互规则仍需后续 RFC。

### 共享粒度决议（本版）

**本版实体级**：`shared_definitions: true` = 整实体跨租户共享。**记录级混合**（同一实体下 `company_id = X` 专有记录与空值共享记录并存，Odoo record rule `company_id in (allowed) or company_id is null` 形状）**不承载**，显式 Unspecified——它要求空值语义与 Target 过滤谓词形状的完整规范，超出本版。决议必须写出：它直接决定 Target 过滤谓词形状，悬置会让 Target 无从生成。

### `check_company` 同构不变量

宿主上凡 `reference → 分区维度宿主`（如 `Company`）的字段，其分区维度 MUST 与宿主自身一致（编译期可校验：两侧 dimensions 字段指向同一分区实体即通过静态检查；Odoo `check_company` 约束同形）。运行时记录值不一致 → 拒绝写入。静态形状冲突 → `PAT-CONFLICT-001`。

`dimensions` 任一字段不存在或非 `reference` → `PAT-003`；维度字段被 `master-detail` 强属主占用 → `PAT-CONFLICT-001`；维度字段非 `required`（可空）→ `PAT-002`；`cross_partition` 非法值 → `PAT-002`。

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
| Intent | 声明宿主数据按组织/租户维度切分（全维 AND、值禁空），暴露实体级定义共享与跨界形态枚举 |
| Params | `dimensions: FieldName+`（required reference）；`shared_definitions`（实体级）；`cross_partition: none\|read_all\|declared_pairs`（本版仅 none） |
| Requires | 宿主 Entity；`dimensions[]` 可解析为 required `reference` |
| Expansion | 标记租户维度；注入分区元数据；按开关标记共享/跨界形态 |
| Invariants | 维度为 required reference；全维 AND 匹配；check_company 分区一致性；不产出记录级 grant；与访问轴正交 |

### 与数据族同伴的组合规则（本版补全）

| 对方 | 规则 |
|------|------|
| [`ledger`](ledger.md) | `balance_key` MAY 含分区维度（Odoo quant `company_id` 同形）；含之则 `transfer` 双侧分区值 MUST 相同，**跨 partition transfer 本版禁止**（inter-company 语义，Unspecified） |
| [`import-export`](import-export.md) | 宿主挂分区维度时，导入文件 MUST 含组织维度列；导出按分区谓词过滤 |
| [`document-flow`](document-flow.md) | `from`/`to` 均挂分区维度时两侧分区值 MUST 相同；**跨 partition 派生 = inter-company 对开单据，Unspecified**，非本 Pattern `cross_partition` 能表达 |
| [`sequence`](sequence.md) | 编号器计数器 MAY 按分区维度独立切片（Odoo `ir.sequence.company_id` 同形）；是否切片由 sequence 自身参数决定，无默认跨公司合并 |

### 与 `org-scope` / [`sharing`](sharing.md) / [`rbac`](rbac.md)

```text
可见(op, r, u) ⇔ partition(r) 落在 (u 可见租户集 ∪ shared_definitions ∪ cross_partition 放宽集)
                   ∧ allowed(op, r, u)   # org-scope ∨ sharing ∨ rbac …（RFC-0001 OR）
```

- **org-scope**：访问轴 grant；本 Pattern 是数据轴，二者正交。
- **sharing**：单条记录例外授权，独立于 partition。
- **rbac**：决定谁持有 `managed_orgs` / 租户 scope 能力。

## 尚未确定的语义

- **company-dependent 字段**（每公司一份参数值：成本、售价、科目映射；Odoo `company_dependent` / SAP 客户主数据分层同形）——本版无承载位置；
- **记录级混合共享**（空值 `company_id` 与专有记录并存；见共享粒度决议）；
- **active company（当前公司）与新建默认值**（Odoo company selector / SAP 会话公司代码决定新记录归属默认）——「新记录 company 默认取活动公司」可声明但本版未立参；
- **inter-company 对开单据**（SO→对方 PO/Bill 自动派生、按对方货币重算、transit 过账）；
- `cross_partition` 的 `read_all` / `declared_pairs` 语义与公司对列表语法；与 `org-scope` 谓词的完整交互规则（需交互 RFC）；
- **consolidation 合并报表**——划归 report 族，此处仅登记划界；
- embedded 姿态下 partition overlay 的边界约束（X7）；
- 纯 SaaS 单 schema / 跨云租户隔离形态。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 维度字段（required）、共享开关（实体级）、cross_partition 枚举；租户槽取值 ∈ 运行时/身份 |
| 核心 params | `dimensions`（≥1，required reference）；`shared_definitions`；`cross_partition` |
| proposed / unspecified | embedded overlay；跨 schema 隔离；记录级混合；company-dependent；active-company 默认；inter-company；consolidation |
| Requires | 宿主 Entity；维度字段可解析为 required reference |
| Expansion | 数据分区元数据；共享/跨界形态标记 |
| Invariants | 维度为 required reference；全维 AND；check_company 一致性；不产出 grant；与访问轴正交 |
| Composition | 与 org-scope/sharing/rbac 正交（RFC-0001）；与 ledger/import-export/document-flow/sequence 四条组合规则 |
| render_touches | `partition_dimensions`；`shared_definition_roles`；`cross_partition_flags` |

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
