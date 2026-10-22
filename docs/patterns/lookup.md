# Lookup Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-19
> **Authority:** yes（`lookup` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `implemented`（编译器已接入：`internal/pattern/lookup.go`）；Kernel 强度位已 Specified（[RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md)）  
> Registry entry: [`patterns/registry/lookup.yaml`](../../patterns/registry/lookup.yaml)  
> Scope: Business Pattern / structural / Level 2  
> Demo: [`examples/lookup-demo/business.ir.yaml`](../../examples/lookup-demo/business.ir.yaml)

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| 宿主为目录实体的角色、`display_field`、入站弱引用删除策略 | 目录行内容；业务单上的引用 id |

引用方**不**挂本 Pattern，只用 Relation 强度 `lookup`（双轴见下）。

## 应用场景

`lookup` 是基础设施级 Pattern：表达「低频变更、可运行时维护、供多处引用的目录数据」。典型对象是付款条件、付款方式、币种、计量单位、国家/省份、运输方式等字典表（Dolibarr 的 `llx_c_*` 族，见 DL-06）。

它适合以下场景：

- 取值由业务用户维护，而不是写死在模型里的封闭枚举；
- 同一目录被多张业务表通过外键反复引用；
- 删除目录行时，若仍被引用则应拒绝，而不是级联抹掉业务单据；
- 引用侧需要稳定的展示名（display），供选择器与只读投影使用。

它不适合：

- `Product`、`Contact`、`Customer`、`User` 等业务主数据——它们被引用是 Kernel `Relation`（`reference` / `collection`），不是字典 Pattern；
- 订单行对订单头的强属主——那是 `master-detail`；
- 封闭且极少变更的取值集合——应使用 Kernel `enum`（OD-07）。

## 双轴划界

| 轴 | 载体 | 语义 | 证据 |
|---|---|---|---|
| **Pattern `lookup`** | 字典 Entity 上的 Pattern 声明 | 宿主是可维护的目录数据 | DL-06、OD-07、erp-crm 双侧惯例 |
| **Relation 强度 `lookup`** | Kernel Relation 的属主强度位 | 弱引用：可空/可跨、无级联属主、不开放 roll-up | SF-03；与 `master_detail` 对立 |

两轴正交：

- 指向字典实体的字段，Relation 强度通常为 `lookup`；
- 指向 `Product` / `Contact` 的字段同样可以是强度 `lookup`，但目标实体**不**因此获得 Pattern `lookup`；
- 同一条 Relation 不能既是强度 `lookup` 又是 `master_detail`（`PAT-CONFLICT-001`）。

## 业务需求

一个可移植的字典 Pattern 至少需要确定：

- 哪个 Entity 是目录宿主；
- 宿主用哪个字段作为对外 display；
- 其他实体引用该目录时，默认 Relation 强度为弱引用；
- 目录行被引用时的删除策略（默认 `restrict`）；
- 与 `enum`、业务主数据 Relation、`master-detail` 的边界。

## 解决方案

Pattern 声明挂在**字典 Entity**上，不挂在引用方字段上。引用方只需声明普通 `reference`（或 collection 的反向），由 Kernel 关系强度表达弱引用。

```yaml
# 字典宿主
- name: PaymentTerm
  display: name
  fields:
    - { name: name, type: string, required: true }
    - { name: days, type: integer, required: true }
  patterns:
    - name: crud
    - name: lookup
      params:
        display_field: name
        on_delete: restrict

# 业务实体仅用 Relation 引用；不把 lookup Pattern 挂到 Quote 或 Product 上
- name: Quote
  fields:
    - { name: payment_term, type: reference, target: PaymentTerm }
    - { name: customer, type: reference, target: Customer, required: true }
    - { name: product_hint, type: reference, target: Product }  # 仅示例：业务主数据 = Relation
```

Expand 产生实体级 / 关系级 Capability IR 候选：

- 将宿主标记为 `lookup_catalog: true`（或等价目录角色）；
- 确保存在可用的 `display` 字段（显式参数或宿主已有 `display`）；
- 将所有以宿主为 `target` 的 `reference` 默认投影为 Relation 强度 `lookup`（若尚未被 `master-detail` 占用）；
- 将目录删除策略投影为 `on_delete: restrict`（或参数指定值）；
- 可选：为引用字段注入「存在性」校验（目标记录必须存在）。

Capability IR 已落地目录元数据字段（`catalog_role` / `display_field` / `sentinel_field` / `sort_field` / `allow_inactive`，见 `internal/capir/types.go`）。

## 参数决议

| 参数 | 类型 | 默认值 | 语义 |
|---|---|---|---|
| `display_field` | Field name | 宿主 `display`，否则唯一 `name`/`title`/`label` 候选 | 选择器与引用投影使用的展示字段 |
| `on_delete` | enum: `restrict` \| `set_null` | `restrict` | 目录行删除时对入站引用的行为；`cascade` 不在本 Pattern 默认空间内 |
| `allow_inactive` | boolean | `false` | 是否允许引用已停用目录行（需宿主另有 active/archived 字段；否则报 `PAT-002`，不得静默忽略） |
| `sentinel_field` | Field name | `is_sentinel` | 标记保留哨兵行的 boolean 字段（见下节） |
| `sort_field` | Field name | `sort_order` | 完全决定选择器选项顺序的 integer 字段（升序） |

`display_field` 歧义时必须报错。`set_null` 仅当引用字段可空时合法。自定义 `sentinel_field` / `sort_field` 必须存在于宿主字段中（KERN-009）。`allow_inactive` 在宿主无 active 字段时报 `PAT-002`（不得静默忽略，违反封闭词汇纪律）。

### 草案参数（proposed）

以下参数有强语料证据，升为 proposed 候选：

| 参数 | 类型 | 默认值 | 语义 | 证据 |
|---|---|---|---|---|
| `filter` | expression \| null | `null` | 候选集过滤谓词：引用方选择器只展示满足条件的目录行。`null` = 不过滤。属 Expression（声明式），不进 Expansion 必选部分 | Odoo many2one `domain`（纯声明式语法）、ERPNext link field `filters`/`get_query`、SF lookup filters |
| `archive` | struct \| null | `null` | 停用语义三规则（见下）。`null` = 不声明停用语义 | Odoo `active=False`、SF inactive picklist value |

**`filter` 参数的三级谱**（SN-06）：

1. **简单条件**（声明式，可进 Expression 词表）：`{ field: status, op: eq, value: active }`——第一级没有理由推迟进 proposed；
2. **动态过滤器**（依赖上下文，如当前用户/租户）：属 Expression 高级形态；
3. **脚本级**（自定义查询）：属 Escape。

本 Pattern 最多预留第一级谓词挂点，二三级留给后续 RFC。

**停用语义三规则**（`archive` 参数显式声明）：

| 规则 | 语义 | 证据 |
|------|------|------|
| 不可新选 | 停用行不出现在引用方选择器的候选集中 | Odoo `active=False` 默认从搜索排除 |
| 存量保留 | 已引用停用行的记录仍显示引用目标名称（历史值不丢失） | SF inactive picklist value 保留历史值；Odoo 引用侧仍显示名称 |
| 统计排除 | 报表/聚合中是否计入停用行（由 Target 定缺省，Pattern 只声明意图） | 各平台行为不一，Pattern 只投影意图 |

### `code_field` 唯一约束（proposed）

`code_field` 已 proposed（RFC-0007），但当前未声明唯一约束。行业标准是目录表的 code 字段全局唯一（Dolibarr 字典表 code 唯一、Odoo 模型 code 唯一）。`code_field` 升级时应连带 unique 约束投影：Expand 将 `code_field` 投影为 `unique: true`（Kernel schema 层）。

## 哨兵行与条件联动

有些目录项带**预定语义**（如「其他」），需要三类保障，各归其层：

### 排序：纯数据约定

所有目录行按 `sort_field` **升序**排列，没有任何"哨兵置底"的渲染特例。多个语义项各自通过预定的 `sort_order` 值占据位置；「其他」之所以永远在最后，只是约定给它分配了最大的排序号。

### 保护：维护接口拒绝破坏哨兵

`sentinel_field=true` 的行在生成的维护端点受保护（BIR 投影校验意图，具体状态码属 Target）：

- 删除哨兵行 → **拒绝**（意图：`Sentinel catalog rows cannot be deleted.`）；
- 修改哨兵行的 `display_field` → **拒绝**（意图：禁改名）；其余字段（如排序号）可改。

### 条件联动：消费方 `reveal_field`

联动声明在**消费实体的 reference 字段**上，目录本身不感知：

```yaml
- name: Ticket
  fields:
    - name: category
      type: reference
      target: ComplaintCategory
      required: true
      reveal_field: category_other   # 选中哨兵行时揭示
    - { name: category_other, type: string, label: 其他说明 }
```

编译产物两侧配合：

- **前端**：选项按 `sort_field` 升序；选中 `is_sentinel=true` 的行时内联揭示 `category_other` 文本框（否则隐藏并清空）；
- **后端**：`category_other` 获得 `conditional_required` 校验意图——服务端根据所选目录行的哨兵列决定是否必填（具体实现属 Target）。

**泛化说明：** `reveal_field` 当前设计是「单哨兵、单 reveal 字段」的特化形态。SF 的 dependent fields 是更泛化的形式（一对多依赖、多级级联揭示）。建议未来将 `reveal_field` 泛化为「消费方 reference 字段的依赖声明」，支持多级 reveal（选「其他」后再揭示第二个字段）。当前保持单 reveal 设计，但 BIR 投影时应为泛化预留扩展位。

校验规则（KERN-009）：`reveal_field` 必须指向同实体已存在的 string 兄弟字段，且 reference 目标必须声明 `lookup` 模式。

## 模式总结

### POEA 六元组

| 要素 | `lookup` 候选定义 |
|---|---|
| Name | `lookup` |
| Intent | 将宿主声明为可维护、可被弱引用的目录数据 |
| Params | display 字段、删除策略、是否允许引用停用行 |
| Requires | 宿主为 Entity；至少一个可用于 display 的字段 |
| Expansion | 标记目录角色，固定入站弱引用强度与删除策略，补齐 display |
| Invariants | 非强属主；与同关系上的 master-detail 互斥；display 可解析；被引用删除服从策略 |

### 与 `crud` 的组合

`lookup` 本身不生成 CRUD 动作。字典维护入口来自同时声明的 `crud`：

```yaml
patterns:
  - name: crud
  - name: lookup
    params:
      display_field: name
```

### 与 `enum` 的判据（OD-07）

| 条件 | 选择 |
|---|---|
| 取值封闭、仅建模者变更 | Kernel `enum` |
| 终端用户需增删取值 | Entity + `lookup`（可再叠 `crud`） |

### 与业务主数据 Relation

`Product`、`Contact`、`User` 等常被引用，但它们是业务主数据，不是目录。正确写法：

```yaml
# Product：只有 crud（及权限等），没有 lookup Pattern
- name: Product
  patterns: [crud]

# QuoteLine：用 reference 指向 Product；强度由 Kernel 标为 lookup
- name: QuoteLine
  fields:
    - { name: product, type: reference, target: Product, required: true }
```

Q2C 示例已按双轴清理：业务主数据实体只挂 `crud`（及权限等），弱引用只保留 Relation `strength: lookup`。

## 尚未确定的语义

以下行为有语料证据，但依赖其他层或专项 RFC：

- 引用候选集按上下文过滤的**第二级（动态过滤器）和第三级（脚本级）**——第一级「简单条件」已升级为 proposed `filter` 参数（见上节）；
- 目录行的停用 / 归档与 `soft-delete` 的组合——停用语义三规则已升级为 proposed `archive` 参数（见上节），但与 soft-delete 的交叉仍属结构族横切未决；
- **多语言 display 与 code+name 分工（已升级为 proposed 参数）**：`display_i18n`（display 字段为 `localized_string`）+ `code_field`（稳定 Kernel key，与本地化 name 拆分），见 [`i18n.md`](i18n.md) 与 [RFC-0007](../rfcs/RFC-0007-i18n-localization.md)（横切关注点，非独立 Pattern）；`code_field` 唯一约束已升级为 proposed（见上节）；
- 选择器页面形态（下拉、可搜索 lookup dialog）——属 Presentation / Interaction Pattern。
- Expand 正文（catalog 角色 / display 解析 / `on_delete` / FK 列命名）已由 [RFC-0010 §6.1](../rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) 收口；物理 FK 列名由 Enrichment 标准表示（X5，[RFC-0010 §6.2](../rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md)）标定；Presentation 接线见 X6（[RFC-0010 §6.3](../rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md)）。

字典树化（国家→省）允许与 [`tree`](tree.md) 组合，展开顺序仍属结构族内未细化规则。

候选集过滤的第二、三级属于 Expression（声明式高级形态）或 Escape（脚本级）；本 Pattern 已预留第一级谓词挂点（proposed `filter`），更高级别留给后续 RFC。

**`on_delete` 语义归属澄清：** lookup 文档不再声称「将所有 reference 默认投影为 lookup」——这是 Kernel 缺省行为（RFC-0005 已定 omit→lookup 缺省），不是 lookup Pattern 的 Expand 职责。lookup Pattern 只负责 catalog 元数据（display / sentinel / sort / archive / filter）；`on_delete` 语义收口到消费边，由 Kernel 统一处理（见 [RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 宿主为**目录实体**的角色 + `display_field` / 删除策略；引用方用 Kernel Relation 强度 `lookup`，不挂本 Pattern |
| 核心 params | `display_field`；入站删除策略（restrict / set_null）；`allow_inactive`（无 active 字段 → `PAT-002`） |
| proposed / unspecified | proposed: `filter`（候选集过滤第一级）、`archive`（停用语义三规则）、`code_field` unique 约束、`display_i18n`（RFC-0007）；unspecified: SN-06 二三级过滤、soft-delete 组合 |
| Requires | 宿主 Entity；可解析 display 字段 |
| Expansion | 标 catalog 角色、固定弱引用强度与删除策略（`on_delete` 投影属 Kernel 缺省，非 Pattern Expand 职责） |
| Invariants | 非强属主；同关系上不可与 master-detail 并存 |
| Composition | 可与 [`tree`](tree.md) 组合；≠ 业务主数据上的 lookup Relation |
| render_touches | `relation_strengths: [lookup]`；`catalog_roles`；`delete_behaviors` |

**写 schema 候选枚举：** `on_delete ∈ {restrict, set_null}`（Kernel `on_delete` 统一枚举见 [RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md)）。双轴（Pattern vs Relation 强度）须在 Kernel schema 脚注；强度位见 [RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md)（`accepted`）。

## 追溯

| 内容 | 当前来源 |
|---|---|
| Pattern inventory 与状态 | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 关系属主强度（Specified） | [`spec/02-kernel.md` §2.5.1](../../spec/02-kernel.md)；[RFC-0005](../rfcs/RFC-0005-relation-ownership-strength.md) `accepted` |
| 字典表基础设施证据 | [`corpus/systems/dolibarr.md`](../../corpus/systems/dolibarr.md) DL-06 |
| 枚举 vs 字典判据 | [`corpus/systems/odoo.md`](../../corpus/systems/odoo.md) OD-07 |
| 弱引用强度对照 | [`corpus/systems/salesforce.md`](../../corpus/systems/salesforce.md) SF-03 |
| 候选集过滤 | [`corpus/systems/servicenow.md`](../../corpus/systems/servicenow.md) SN-06 |
| 领域双侧惯例 | [`corpus/erp-crm-patterns.md`](../../corpus/erp-crm-patterns.md) |
| 与 master-detail 冲突规则 | [`docs/patterns/master-detail.md`](master-detail.md) |
| Expand 收口 / Enrichment (X5) / Presentation (X6) | [RFC-0010](../rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) |
| 层级目录组合 | [`docs/patterns/tree.md`](tree.md) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
