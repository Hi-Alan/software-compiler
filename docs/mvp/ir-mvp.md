# IR ⇒ Code MVP 切片说明

> 本文只描述 **MVP 已实现** 的 IR 与流水线，不是完整规范。当前实现覆盖 **Level 2 Core**（见 [BM Spec 0.3.0-rc.1](../../spec/README.md)）；Domain DSL / 完整 Workflow / Interaction Expand 等仍待补。

## 目标

用手写 **Business IR YAML**，经确定性 Pass，产出 **可移植 Target IR YAML**，再由 Target-specific Renderer 渲染为：

- Laravel 12 API + MySQL
- Vue 3 + Vite + TDesign Vue Next

业务样例：Customer / Contact CRUD。

## 流水线

```
Business IR (YAML)
  → NormalizePass（list_columns / form_fields 约定）
  → RelationPass（配对校验 + Enrichment：table / FK 列名）
  → ExpandPass（Pattern Registry → Capability IR）
  → LowerToTargetPass（BIR + Enrichment + Capability IR → Target IR）
  → business.ir.normalized.yaml + diagnostics.json + conformance.yaml
  → capability.ir.yaml + backend.ir.yaml + frontend.ir.yaml
  → Renderer Registry → Laravel / Vue Renderer
  → output/backend + output/frontend
```

**Presentation v0 已接线：** `presentation.x6` 扩展消费 [`examples/crm/presentation.yaml`](../../examples/crm/presentation.yaml)（compose/emphasis 等）；Data Projection 产出 `data.projection.yaml`。无 PS 时仍退化 BIR `list_columns` / `form_fields` hints。  
**仍未做：** [Interaction Pattern](../../theory/INTERACTION.md) Expand、DP includes 深度参数化。扩展机制见 [extension-mechanism.md](../extension-mechanism.md)。

入口命令：

```bash
go run ./cmd/scc compile examples/crm -o output
# 可选：-templates templates
# 可选：--backend laravel --frontend vue-tdesign
```

模板资产在仓库根 [`templates/`](../../templates/)（`laravel|vue/{skeleton,overlays}`）；overlay 使用 [Jet](https://github.com/CloudyKit/jet)（`*.jet`），并由 [`registry.yaml`](../../templates/laravel/overlays/registry.yaml) 将 IR 语义键映射到碎片模板。Go Renderer 只做通用 Resolve / Preflight / 预渲染组合，**扩展 action / 字段类型 / 约束不改 Go**。HTML 转义已关闭（生成源码而非 HTML 页）。

## 边界原则

| 层 | 允许 | 禁止 |
|----|------|------|
| Business IR | 实体、字段、`reference`/`collection`、pattern、呈现提示 | 表名、FK 列名、ORM、校验 DSL、框架名 |
| Capability IR | endpoint / page / menu / api 语义意图；逻辑实体名与字段名 | 物理表名/列名、框架词法 |
| Target IR | schema / resource / endpoint / page / api（语义类型） | `apiResource`、`fillable`、`exists:…`、`foreignId`、TDesign 控件名 |
| Renderer / templates | 框架 DSL、物理列映射、图标映射 | 回读 Business IR |

`list_columns` / `form_fields` 留在 BIR，仅为 Convention 呈现提示，**不是** UI Target（Deprecated-toward-PS；正式归属见 [PRESENTATION.md](../../theory/PRESENTATION.md)）。

## Business IR（MVP）

见 [examples/crm/business.ir.yaml](../../examples/crm/business.ir.yaml) 与 [schemas/business.ir.schema.yaml](../../schemas/business.ir.schema.yaml)。呈现规格样例（未被 compile 消费）：[examples/crm/presentation.yaml](../../examples/crm/presentation.yaml)、[schemas/presentation.spec.schema.yaml](../../schemas/presentation.spec.schema.yaml)。

| 能力 | 支持 |
|------|------|
| 字段类型 | `string`, `enum`, `reference` |
| Pattern | `crud` |
| 关系 | `collection` ↔ `reference` 成对校验 |
| 权限 / 工作流 / AI | 不做 |
| Presentation Spec / Interaction Pattern | 不做（见 theory；X6 pending） |

约定（Normalize / Enrichment）：

- 表名 = snake plural（`Customer` → `customers`），仅存 Enrichment，不进手写 YAML
- `reference` 字段 `customer` → 物理列 `customer_id`（Enrichment / Lower）
- `list_columns` / `form_fields` 默认取全部 fields
- CRUD 搜索字段取源顺序中首个 `string` / `enum` 字段；不存在时不声明搜索

## Capability IR（MVP）

Pattern Expand 产物，落盘到 `output/ir/capability.ir.yaml`。Schema：[`schemas/capability.ir.schema.yaml`](../../schemas/capability.ir.schema.yaml)。Golden：[`testdata/crm/capability.ir.yaml`](../../testdata/crm/capability.ir.yaml)。

| 能力 | 支持 |
|------|------|
| Pattern | `crud` → endpoints / pages / menus / apis + `emit_schema` |
| 物理名 | 不含；Lower 阶段注入 Enrichment |

实现：[`internal/capir/`](../../internal/capir/)、[`internal/pattern/`](../../internal/pattern/)、[`internal/pass/expand.go`](../../internal/pass/expand.go)。

## Target IR（MVP，可移植）

中间产物落盘到 `output/ir/`：

- `business.ir.normalized.yaml` — Level 1 缺省补全后的规范化 BIR
- `diagnostics.json` — 结构化 error/warning/info 集合
- `conformance.yaml` — 生成该产物的编译器规范版本与 Level 声明
- `capability.ir.yaml` — Pattern 展开后的可移植能力语义
- `backend.ir.yaml` — `schema.tables` / `resources` / `endpoints`（含结构化 validation）
- `frontend.ir.yaml` — `menus` / `pages` / `apis`

**Renderer 只读 Target IR，不回读 Business IR。**

列类型语义枚举：`id | string | enum | reference | timestamp`。  
Endpoint：`style: rest_resource`，actions：`list | create | get | update | delete`。  
Frontend 字段类型与 BIR 对齐：`string | enum | reference`；`menus.icon` 为抽象 key（如 `entity`）。
引用选择器的 `target_display` 取目标实体首个 `string` / `enum` 字段，无此字段时回退为 `id`；
这是 Target IR 呈现约定，不是 BIR `display` 语义。

Schema：`schemas/backend.ir.schema.yaml`、`schemas/frontend.ir.schema.yaml`。

## Laravel 渲染约定（MVP）

Renderer 从 portable IR **本地派生** view-model（框架词法仅出现于此）：

| 产物 | 约定 |
|------|------|
| Model | 物理列 `$fillable` + `casts()` + Eloquent 关系方法 |
| Form Request | 语义字段名校验；`constraints` registry → 规则碎片（按 IR validation） |
| API Resource | JSON 键用语义名；`reference` 映射物理属性 |
| Controller | `actions` registry → method 碎片；仅生成 IR 声明的 actions；校验后语义→物理列再 create/update；搜索列来自 endpoint `search` |
| Migration | `columns` registry；`reference` 派生为 `foreignId` 键后查碎片；表按 FK 拓扑序 |
| routes/scc_api.php | `apiResource` + `parameters` + `only`（`action_methods` 方言映射） |

共享入口约定：**骨架只 require/import，旁路 `scc_*` 由 overlay 整文件覆写**。

不做：Auth、Policy、Service、嵌套资源路由、softDeletes。

## Vue 渲染约定（MVP）

| 产物 | 约定 |
|------|------|
| 表单 | `widgets` / `field_init` / `field_setup` / `field_mount` registry 按字段 type 组合；语义字段名提交 API；reference 选项读取 `target_display` |
| 菜单 | 抽象 `icon` key → TDesign 图标名 |
| router / menu | `scc_*` overlay 整文件覆写 |

## 运行产物

```bash
docker compose up -d
cd output/backend && cp .env.example .env && composer install && php artisan key:generate && php artisan migrate && php artisan serve
cd output/frontend && npm ci && npm run dev
```

无 Docker 时可用 SQLite。前端将 `/api` 代理到 `http://127.0.0.1:8000`。

## 验证标准

1. 一条命令从 Business IR 产出 `output/`
2. migrate 成功，客户/联系人 API 可用（JSON 使用语义字段名，如 `customer`）
3. TDesign 页面可完成增删改查；联系人表单可选所属客户
4. 改 Business IR 加字段后重新编译，migration 与 form 出现新字段

扩展 Target 见 [extending-targets.md](extending-targets.md)。
