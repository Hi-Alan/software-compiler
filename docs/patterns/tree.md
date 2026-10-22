# Tree Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-19
> **Authority:** yes（`tree` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/tree.yaml`](../../patterns/registry/tree.yaml)  
> Scope: Business Pattern / structural / proposed Level 2

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| 父字段、`root_mode`、`on_delete_children`、可选深度/兄弟序 | 节点父子实例、子树成员 |

本 Pattern 只提供可遍历骨架，不写入 org-scope / approval 的授权或路由结果。

## 应用场景

`tree` 表达**同一实体上的自引用层级**：每条记录至多一个父节点，根节点父引用为空。典型对象是销售/监督组织、商品类目、账号层级、可见性组树（OD-05、WD-06、MD-05、PD-31、SX-06）。

它适合以下场景：

- 节点与父节点是同一 Entity，不是头行两个实体；
- 需要按子树列举、上移/下移、防止环路；
- 其他 Pattern（`org-scope`、审批相对路由、报表汇总）要把该树当作公共骨架遍历（WD-06）。

它不适合：

- 订单头 → 订单行——那是 `master-detail`（异实体强属主）；
- 表继承 / 子类型（ServiceNow `task` 层级）——那是 Gap G13，不是树；
- 多父 DAG、图、物料替代网——超出本 Pattern；BOM 若需「结构树 + 行属性」，应是 `tree` 与 `master-detail`（或行业库）组合，而不是把 BOM 做成第三个关系强度。

## 业务需求

一个可移植的树模式至少需要确定：

- 哪个 Entity 承载层级；
- 哪个可空 `reference` 指回同一 Entity（父节点）；
- 可选的 children `collection` 名称；
- 建模者选择：`root_mode`（森林 / 单根）、`on_delete_children`、是否限制 `max_depth`、是否声明兄弟序；
- 环路、自指、迁入子孙节点等非法结构如何拒绝；
- 与 `org-scope` / `approval` 的交互边界（本 Pattern 只提供结构，不提供权限或路由语义）。

## 解决方案

Pattern 声明挂在层级 Entity 上。Quote-to-Cash 的 `SalesOrg` 是参数蓝本：

```yaml
- name: SalesOrg
  display: name
  fields:
    - { name: name, type: string, required: true }
    - { name: parent, type: reference, target: SalesOrg }  # 根为 null
  patterns:
    - name: crud
    - name: tree
      params:
        parent_field: parent
        root_mode: forest
        on_delete_children: restrict
```

策略类参数由**建模者在实例上显式选择**，规范只提供封闭选项，不替业务选定「正确」删子策略或单根/多根。

Expand 产生结构级 Capability IR 候选：

- 确保 `parent_field` 为指向宿主自身的可空 `reference`；
- 确保（或注入）反向 `collection`（默认名可解析）；
- 将自引用关系标记为树边（非 `master_detail`）；
- **投影校验意图**（非编译期保证）：无环、不得以自身为父、迁入不得指向子孙；并按 `root_mode` 投影单根或森林约束。这些全部是**运行时数据约束**，编译期只投影校验意图（具体检查属 Target）；
- 投影可移植查询意图：`list_roots`、`list_children`、`subtree`（具体 SQL/CTE 属 Target）；
- 投影动作意图：`move_node`（换父操作，含「迁入不得指向子孙」校验意图）；
- 按实例参数投影删子策略。

存储形态（邻接表 / 路径枚举 / nested set）是 Target 优化，BIR 侧以邻接表（`parent_field`）为规范形状；与语料和 Quote-to-Cash 一致。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `parent_field` | Field name | 否 | `parent` | 指向宿主自身的可空 reference |
| `children_relation` | Relation name | 否 | 唯一已有自反 collection，否则 `children` | 父 → 子集合 |
| `root_mode` | enum: `forest` \| `single_root` | **是** | — | 允许多根森林，或全局恰好一个根 |
| `on_delete_children` | enum: `restrict` \| `cascade` \| `reparent` | **是** | — | 删父时：拒绝 / 级联删子树 / 子改挂到祖父（根则置空） |
| `max_depth` | integer \| null | 否 | `null` | 最大深度；省略或 `null` 表示不限制（由建模者选择是否设上限） |
| `sibling_order_field` | Field name \| null | 否 | `null` | 兄弟稳定排序字段；省略表示无序 |

`root_mode` 与 `on_delete_children` 省略时必须报 `PAT-002`，不得由编译器静默填默认业务策略。

`parent_field` 已存在但目标不是宿主、或不可空且模型仍需要根节点时，必须报错。`reparent` 在无祖父（删的是根）时将子的 `parent` 置空。`single_root` 下不得出现第二个 `parent == null` 的节点。

## 模式总结

### POEA 六元组

| 要素 | `tree` 候选定义 |
|---|---|
| Name | `tree` |
| Intent | 在单一实体上建立无环、单父的自引用层级 |
| Params | 父字段、子集合名、**必选** `root_mode` / `on_delete_children`、可选深度与兄弟序 |
| Requires | 宿主 Entity；父字段可解析为自反可空 reference；策略参数已显式给出 |
| Expansion | 补全自反父子关系，标记树边，按所选模式投影结构校验与子树查询意图 |
| Invariants | 无环、单父、根约束符合 `root_mode`、迁入不形成环、删子策略与参数一致 |

### 与 `master-detail` 的划界

| | `tree` | `master-detail` |
|---|---|---|
| 实体 | 同一 Entity 自引用 | 异 Entity 头行 |
| 父/主 | 可空；单根或森林由 `root_mode` 选定 | detail 父引用通常必填 |
| 典型 | 组织、类目 | Quote → QuoteLine |
| 聚合门控 | 不开放 SF-13 式 roll-up | 强关系上可门控聚合 |

不得把「类目父级」建模成异实体 master-detail 来假装树；也不得把订单行改成自引用树。

### 与 `lookup` 的组合

字典可树化（国家→省）。合法组合是：**实体同时是目录与树**，或「树节点实体 + 业务侧 Relation 引用」：

```yaml
patterns:
  - name: crud
  - name: lookup
    params: { display_field: name }
  - name: tree
    params:
      parent_field: parent
      root_mode: forest
      on_delete_children: restrict
```

`SalesOrg` 被 `Customer.sales_org` 引用，是 Kernel Relation；按 [`lookup.md`](lookup.md) 双轴，**不应**仅因常被引用就挂 `lookup` Pattern。Quote-to-Cash 里 `SalesOrg.patterns` 含 `lookup`、且 `tree` 未写齐策略参数，视为示例残留；本 Pattern 要求实例显式给出 `root_mode` 与 `on_delete_children`。

### 与 `org-scope` / `approval`（WD-06）

`tree` 只提供可遍历的层级骨架。沿树向上继承可见性（SF-21）、按「组织相对角色」解析审批人（WD-22）属于交互规则，不在本 Expansion 内伪造权限或路由结果。

### `move_node` 动作意图

应用场景里写了「上移/下移、防止环路」，但 Expansion 的查询意图只有 `list_roots`/`list_children`/`subtree`，没有 `move_node`（换父）和兄弟重排的动作意图归属。`move_node` 是树节点维护的标准操作（Odoo 类目/合作伙伴层级、SF account hierarchy 的日常操作就是移动节点），它和「迁入不得指向子孙」的校验意图是一对，应一起投影。

| 动作意图 | 语义 | 校验意图 |
|----------|------|----------|
| `move_node` | 将节点从一个父节点移到另一个父节点 | 迁入目标不得是该节点的子孙（防环） |
| `reorder_siblings` | 兄弟节点重排（当 `sibling_order_field` 存在时） | 重排后兄弟序唯一且连续 |

### `subtree` 查询意图升 Target MUST

Odoo 用 `parent_store`（materialized path）解决深树子树查询，说明这是 Target 必然要做的物化。建议 `render_touches` 里把 `query_intents: subtree` 升为 Target MUST 键（而非 proposed），否则深树性能各 Target 漂移。`list_roots` / `list_children` 同理。

### BOM 组合缝隙规则

BOM = tree（结构）× master-detail（行属性）的说法合理，但「tree 节点上挂 master-detail 明细」的组合展开顺序没有写。建议 informative 组合顺序：

1. **先展开 tree**：补全自反父子关系、标记树边、投影校验意图；
2. **再展开 master-detail**：在 tree 节点上补全明细集合关系；
3. **最后展开 crud**：为节点实体生成维护入口。

这个顺序保证树边先于明细边被标记，避免 master-detail Expand 误将树边当作普通 collection。

### 同级约束（unspecified）

同级重名禁止、同级序唯一——低优先级，当前 unspecified。如未来有强语料证据，可升级为 proposed `sibling_unique_name: boolean` 参数。

## 尚未确定的语义

- `max_depth` / 环检的编译期 vs 运行时检查分工；
- 子树查询的分页与权限裁剪（必与 `org-scope` 交互 RFC）；
- 闭包表等 Target 物化是否允许作为优化投影而不回写 BIR。

`root_mode`、`on_delete_children`、是否限制深度、是否声明兄弟序——均已收进参数空间，由建模者选型，不再作为规范层未决项。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 父字段、`root_mode`、`on_delete_children`、可选深度/兄弟序；节点实例 ∈ 运行时 |
| 核心 params | 父字段；`root_mode`；`on_delete_children`（均须显式） |
| proposed / unspecified | max_depth 编译期 vs 运行时；闭包表属 Target；同级约束（sibling unique name/order） |
| Requires | 自反可空 reference；策略参数齐全 |
| Expansion | 补自反边、**投影校验意图**（非注入不变量）、子树查询意图、`move_node` 动作意图 |
| Invariants | 无环、单父、根约束、迁入不环（全部为运行时数据约束，编译期投影校验意图） |
| Composition | ≠ master-detail；为 org-scope / approval 提供骨架，不伪造权限；BOM 组合 informative 顺序：tree → master-detail → crud |
| render_touches | `relation_kinds: [self_reference_tree]`；`root_modes`；`delete_behaviors`（Kernel `on_delete` 统一枚举见 [RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)）；`query_intents`: list_roots / list_children / subtree（Target MUST）；`action_intents`: move_node / reorder_siblings |

**写 schema 候选枚举：** `root_mode ∈ {forest, single_root}`；`on_delete_children ∈ {restrict, cascade, reparent}`（值域 ⊆ Kernel `delete_behavior`，见 [RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)）。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| POEA 结构族定义 | [`theory/POEA.md`](../../theory/POEA.md) §3.1 |
| 组织树为权限/路由骨架 | [`corpus/systems/workday.md`](../../corpus/systems/workday.md) WD-06 |
| 联系人/伙伴层级 | [`corpus/systems/odoo.md`](../../corpus/systems/odoo.md) OD-05 |
| 类目树 | [`corpus/systems/medusa.md`](../../corpus/systems/medusa.md) MD-05 |
| 可见性组树 | [`corpus/systems/pipedrive.md`](../../corpus/systems/pipedrive.md) PD-31 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) `SalesOrg` |
| Level 2 清单 | [`corpus/inventory.md`](../../corpus/inventory.md) §6；[`spec/07-conformance.md`](../../spec/07-conformance.md) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。待与关系强度 / 结构族 Expand 一并实现。
