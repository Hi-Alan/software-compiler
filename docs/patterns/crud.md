# CRUD Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-26
> **Authority:** yes（`crud` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `specified-draft`  
> Registry entry: [`patterns/registry/crud.yaml`](../../patterns/registry/crud.yaml)  
> Scope: Business Pattern / structural

## BIR 包络 vs 运行时（§1.5）

`crud` 声明「启用标准访问面」。记录内容、删除策略（hard/soft）、系统字段归属和乐观锁等运行时细节交由 `crud-behaviors` discipline pattern 管理；见上文。

## 应用场景

`crud` 适用于需要为业务实体提供基础维护入口的场景，例如后台管理、主数据维护，以及订单、客户、联系人等业务对象的基础数据操作。它解决的是“让一个已经定义好字段的实体可被标准方式访问和维护”，不负责表达实体自身的业务流程。

典型场景包括：

- 为客户、联系人、产品等主数据提供列表和维护表单；
- 为新业务实体快速建立一致的 REST 访问面；
- 为后续叠加生命周期、权限、审批等 Pattern 提供基础动作和页面能力。

## 业务需求

宿主 Entity 需要具备以下基础能力：

- 查询实体集合；
- 创建一条实体记录；
- 获取一条实体记录；
- 更新一条实体记录；
- 删除一条实体记录；
- 提供列表页、创建表单和编辑表单的可移植页面意图；
- 使后端 endpoint、前端 API、菜单和页面引用同一个宿主实体。

## 解决方案

在 Business IR 的 Entity 上声明 `crud`，Expand Pass 将该声明确定性地展开为 Capability IR。Capability IR 只描述可移植的语义能力，再由不同 Target 执行 Lower 和 Render；Pattern 本身不绑定 Laravel、Vue、数据库表名或模板目录。

规范形式的 PatternInstance 为：

```yaml
patterns:
  - name: crud
    params: {}
```

`0.1` 版本的 `Business IR` 只接受标量简写（对象形式会报 `PROC-001`）：

```yaml
patterns: [crud]
```

两种写法在 Pattern 抽象语义上等价；对象形式已接入当前 BIR loader（`version: "0.2"`，见 `internal/pattern/registry.go` 的 `PatternRef`）。

展开产生以下能力：

| Capability IR 部分 | 结果 |
|---|---|
| schema | `emit_schema: true` |
| endpoint | 一个 `rest_resource` endpoint |
| actions | `list`, `create`, `get`, `update`, `delete` |
| API | 一个以资源路径命名的 API intent |
| menu | 一个指向列表页的菜单 intent |
| pages | 一个列表页、一个创建表单、一个编辑表单 |

资源路径由 `pluralize(snake_case(host.name))` 产生。例如 `Customer` 展开为 `customers`，API base 为 `/api/customers`，路由参数为 `customer`。

### 草案参数（proposed）

当前 `crud` 核心 params 为空（`{}`）。以下参数有语料证据，升为 proposed 候选：

| 参数 | 类型 | 默认值 | 语义 | 证据 |
|---|---|---|---|---|
| `resource_name` | string | `pluralize(snake_case(host.name))` | 显式覆盖资源路径段；非英语实体名、不可数名词（Series、Criteria）或拼音命名时消除 `pluralize` 不确定性 | Django `verbose_name_plural`、SF Custom Object `apiName` |
| `suppress_menu` | boolean | `false` | 抑制 Expand 自动生成的菜单 intent。用于 detail 实体（由 `master-detail` 嵌套访问）、权限收窄场景或纯 API 实体 | Odoo `menu="False"`、SF 无独立 tab 的 detail 对象 |

菜单注入默认为 `true`（生成菜单 intent），但权限族只能**收紧**（隐藏菜单项），不能删除已由 crud 注入的 IR 节点——这是组合代数的单向约束。

### 列表查询面（proposed `query_intents`）

真实平台的 list 动作从不裸奔。`crud` 当前对分页、排序、过滤只写「不负责」，没有预留挂点，后续各 Target 自行实现必然漂移。proposed 在 `render_touches` 增加 `query_intents` 键：

| 键 | 类型 | 语义 |
|---|---|---|
| `sortable` | boolean | 列表是否声明可排序列（排序字段集由 BIR field 元数据提供） |
| `searchable` | boolean | 列表是否声明全文/模糊搜索入口 |
| `page_size` | integer \| null | 默认分页大小；`null` 表示不限制（由 Target 定缺省） |

这些键只声明「有这个能力面」，具体查询语法（OData `$orderby`、Django `ordering`、Odoo `order`）属 Target。

## 模式总结

### POEA 六元组

| 要素 | `crud` 定义 |
|---|---|
| Name | `crud` |
| Intent | 为宿主实体提供标准 CRUD 能力面和基础页面意图 |
| Params | 核心 `{}`；proposed `resource_name`、`suppress_menu` |
| Requires | 宿主为 Entity，且至少有一个 Field |
| Expansion | 生成 schema、endpoint、API、菜单和三类页面实例 |
| Invariants | 动作可追溯、动作集合受限、引用宿主一致、相同输入的能力片段稳定 |

### 适用边界

`crud` 只提供基础结构和访问动作。它不定义：

- 记录级权限、字段级权限和组织范围；
- 生命周期状态、动作状态约束和审批；
- 主从级联、审计日志和跨单据转换；
- 删除采用 hard delete 还是 soft delete。

这些能力应由其他正交 Pattern、Presentation Spec、Interaction Pattern 或后续 RFC 表达。`delete` 的持久化策略（hard vs soft）已由 `crud-behaviors` discipline pattern 闭合（见下文）。

### Structural-Family Discipline (`crud-behaviors`)

为消除以下三个跨切关注点的 Target 漂移，`CrudBehaviorsPattern` 将删除语义、系统字段归属和乐观并发锁统一为 **一个** structural-family composition discipline。每个 CRUD entity 必须声明恰好一个 `crud-behaviors` 实例。

> **设计原则**：不选默认值 → 强制模型作者决策；不自动注入列 → 只做归属声明 + 编译期验证；对 crud / lookup / tree 统一生效，避免各 Pattern 各自定义删语义导致不一致。

#### 1. 删除语义（必需）

```yaml
patterns:
  - name: crud-behaviors
    params:
      delete_semantics: "soft_delete"   # or "hard_delete"
```

| 选项 | 含义 | 适用场景 |
|------|------|---------|
| `hard_delete` | 物理删除，数据不保留 | 系统日志、临时数据、审计独立于业务数据 |
| `soft_delete` | 标记删除（`deleted_at IS NULL`），可恢复 | 业务关键数据、合规要求保留记录 |

- **必填参数**：省略 → `PAT-002` 编译期错误
- **对树/主从的影响**：tree / master-detail 的 `on_delete_children` 与宿主 crud 的删语义正交——tree 处理子节点，crud-behaviors 处理记录本身。lookup 始终物理删除（字典数据无恢复需求）。
- **决策建议**：默认思考 `soft_delete`。硬删除需要显式声明，符合"防误删"原则。

#### 2. 系统字段归属（可选）

```yaml
patterns:
  - name: crud-behaviors
    params:
      system_fields:
        created_at: "created_at"       # → timestamp
        updated_at: "updated_at"       # → timestamp
        created_by: "created_by"       # → FK to Principal or null
        updated_by: "updated_by"       # → FK to Principal or null
```

- `system_fields` 的 key 是**语义名称**，value 必须引用宿主 entity 上已声明的字段名
- Target MUST NOT 自行创建同名字段（除非与 system_fields 集合交集非空）
- 编译期验证：引用的字段必须存在；类型需符合约定
- **这解决了"三源漂移"**——系统字段来自 Kernel / crud 展开 / Target 注入的三个来源统一为"模型作者显式声明 + Target 自动填充值"

#### 3. 乐观锁（可选）

```yaml
patterns:
  - name: crud-behaviors
    params:
      optimistic_lock: true
      optimistic_lock_field: "version"   # must be integer field on host
```

- `optimistic_lock_field` 引用的字段必须在宿主 entity 上预先声明（类型为 integer）
- **编译期检查**：存在性、非空、类型校验、不与 delete_semantics 名冲突
- **运行时行为**：update action 在 WHERE 条件中注入 `version = {latest}` 守卫（通过 interaction phase `add_guard` 规则）
- 替代方案评估：未采用 ETag / If-Match header 方案，version field 是 SF SystemModstamp、Django 等平台共识模式

#### 设计决策总结

| 决策 | 选择 | 理由 |
|------|------|------|
| 删语义是否设默认？ | **不设** | 防止隐式选择；每个业务场景不同，强制显式声明 |
| SystemFields 是否自动注入列？ | **不注入** | 模式只做归属声明 + 字段存在性验证；列的物理创建是 Target 责任 |
| OptimisticLock 是否引入 ETag？ | **仅 version field** | 简化实现、兼容平台共识 |
| CrudBehaviorsPattern 是否可以重复？ | **不允许** | 同一 entity 上多个 `crud-behaviors` → `PAT-002`（registry 重名校验） |

### Unspecified / 仍待扩展（proposed & unspecified）

以下语义当前为 **unspecified**（故意未决，防止 Target 自行补全）：

| 主题 | 候选方向 | 理由 |
|------|----------|------|
| 批量 / 幂等动作 | `bulk_create` / `upsert`（按 external ID 幂等创建或更新） | `import-export` 覆盖文件级导入导出，不是 API 级 `bulk_create`；幂等键属 Kernel unique field，upsert 动作属 crud 扩展 |

### 前置条件与失败

没有字段的 Entity 不满足 `requires`，Expand 必须以 `PAT-003` 失败。未知 Pattern、参数错误和展开后不变量失败分别使用 `PAT-001`、`PAT-002` 和 `PAT-INV-001`。

当前 `crud` 没有参数，因此任何非空参数都不属于本版本规范。对象形式已接入 BIR loader；拒绝未知参数的静态检查仍是未竟事项（当前 `crud` 的 Expand 不校验参数，spec L2-PAT-001 对其尚不可执行）。

## YAML 字段说明

[`crud.yaml`](../../patterns/registry/crud.yaml) 是 Pattern Registry 物理格式的候选草案，不代表 Registry 加载、版本化和分发机制已经实现。

- `spec_version` 描述 Registry 条目格式版本，`version` 描述该 Pattern 的语义版本；
- `status: specified-draft` 表示语义以现有 Level 1 规范和实现为基线，但物理格式仍待正式采纳；
- `requires`、`expansion`、`invariants` 对应 POEA 六元组的可机械检查部分；
- `render_touches` 是 Pattern 到 Target 的语义键契约，不是 Pattern 到模板目录的映射；
- `presentation_defaults` 是 Pattern 级默认呈现声明（proposal-grade，见 [RFC-0011](../rfcs/RFC-0011-pattern-presentation-defaults-and-interaction.md)），与 `render_touches` **并列**：前者声明"这些 IR 上的默认呈现值"，后者声明"会碰哪些 IR 语义键"。由 **presentation 维护人**编辑，**BM 维护员不碰**（BIR 只声明 `patterns: [crud]`）。MUST NOT 改业务语义（仅 `default_list_columns` / `default_form_fields` / `default_emphasis` / `default_groups`，引用 BIR 用 `host.` 前缀 + `compose`）。默认 PS 生成层级：`presentation_defaults` → Expand 进 normalized BIR → 投影 `presentation.default.yaml` → 与 `presentation.user.yaml` 三路合并 → 最终 PS；优先级链 `user PS > pattern presentation_defaults > BIR hints`；
- `unspecified` 显式记录本版本未作决定的语义，防止实现自行补全；
- `examples[].expected` 是单个 Entity 的 Capability IR 片段，可作为后续 Registry loader 的 golden fixture。

`expansion.operations` 使用封闭的声明式操作名。它们是候选规范词汇，不是可执行脚本，也不允许携带目标框架代码。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 无业务运行时数据槽；实例即「启用标准访问面」 |
| 核心 params | `{}`；proposed `resource_name` / `suppress_menu`；非空 params → 未来 `PAT-002` |
| proposed / unspecified | proposed: `resource_name`、`suppress_menu`、`query_intents`（sortable/searchable/page_size）；unspecified: 批量/幂等动作 (`bulk_create`/`upsert`)；three-way gap（`deletion_semantics`、乐观锁、系统字段归属）已由 `crud-behaviors` discipline pattern 闭合，见上文 |
| Requires | 宿主 Entity 且 `fields` ≥ 1 → `PAT-003` |
| Expansion | **可执行**（Go）；声明式 ops 与实现对齐 |
| Invariants | 动作可追溯、动作集封闭、同宿主、幂等片段 |
| Composition | 被 lifecycle/approval/权限族收窄或叠加；无互斥对；权限族只能收紧菜单（不可删除已注入 IR）；`master-detail` MAY 收窄同挂 detail 的 crud（抑制独立 menu/list，保留嵌套访问） |
| render_touches | `actions`: list/create/get/update/delete；`page_kinds`: list/form；proposed `query_intents`: sortable/searchable/page_size |
| presentation_defaults | pattern 级默认呈现（proposal-grade）；`default_list_columns`/`default_form_fields`/`default_emphasis`/`default_groups`；引用 BIR 用 `host.` 前缀；由 presentation 维护人编辑，BM 维护员不碰（见 RFC-0011） |

**写 schema 候选枚举：** `CrudAction`；`page_kinds ∈ {list, form}`。规范字段名 **`render_touches`**（非 `touches`）。

## 与当前实现的对应关系

| 规范内容 | 当前来源 |
|---|---|
| Pattern 抽象语法与 `crud` 语义 | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| Expand 行为和命名规则 | [`internal/pattern/crud.go`](../../internal/pattern/crud.go) |
| Pattern 到 Target 的 `render_touches`（历史称 touches） | [`internal/pattern/contract.go`](../../internal/pattern/contract.go) |
| Capability IR 字段形状 | [`schemas/capability.ir.schema.yaml`](../../schemas/capability.ir.schema.yaml) |
| Level 1 可执行示例 | [`examples/crm/business.ir.yaml`](../../examples/crm/business.ir.yaml) |

幂等性在本草案中限定为：相同宿主快照和参数必须产生相等的能力片段。当前 Registry 对重复 PatternInstance 的合并和冲突处理尚未形成完整规范，因此不在此处承诺重复实例自动去重。
