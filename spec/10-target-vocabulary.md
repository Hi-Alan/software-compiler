# 10 — Target manifest vocabulary

> **Status:** Normative (cap-audit R3/R9; RFC-0024 draft)  
> **Loader authority:** [`internal/render/v2/target.go`](../internal/render/v2/target.go) `LoadTarget` with `KnownFields(true)` — unknown top-level keys MUST be rejected.

## 1. Purpose

Target manifest（`target.yaml`）声明**如何把 Target IR 拼成框架产物**。Kernel/Profile 只定义语义；物理列、HTTP 键名、CEL 标量映射、聚合拼写等 MUST 在此声明。本文件是顶层键闭集与「缺声明时行为」的唯一规范落点（一份定义）。

## 2. Closed top-level keys

| Key | Backend | Frontend | 说明 |
|-----|---------|----------|------|
| `name` | MUST | MUST | Target ID；**禁止**用目录名代替 |
| `kind` | MUST | MUST | `backend` \| `frontend` |
| `driver` | MUST | MUST | 现行仅 `generic` |
| `root` | MUST | MUST | 产物子树（如 `backend` / `frontend`） |
| `skeleton` | MUST | MUST | skeleton 相对路径 |
| `overlays` | MUST | MUST | overlays 相对路径 |
| `language` | MUST | MUST | `language.types` 覆盖契约 |
| `storage` | MUST | 部分 | 见 §3 |
| `numeric` | SHOULD | 通常省略 | 后端 narrowing cast / 单位换算舍入 |
| `action` | MAY | MAY | `cel_types`（后端 gate）/ `predicates`、`accessors`、`disjunction`（前端谓词、访问器与连接拼写，§3） |
| `naming` | MUST | MUST | 标识符配方：`controller_suffix` / `service_contract_suffix` / `stats_fetch` / `breakdown_fetch` / `related_fetch`（§3） |
| `pagination` | MUST | MUST | 列表请求 envelope 键名 |
| `transport` | MUST | 部分 | API 前缀 |
| `service` | MAY | — | 服务渲染词汇 |
| `paths` | MUST | MUST | 输出槽 → 路径模板 |
| `verify` | MAY | MAY | T1 静态检查 |
| `runtime` | MAY | MAY | T2 进程管理 |

⛔ 已废弃、加载器会拒绝的形状：`globals`、`steps`（v1 pipeline op 表）——见 [extending-targets.md](../docs/mvp/extending-targets.md)。

## 3. Coverage contract vs optional

**覆盖契约（缺条目 = 构建失败，禁止空串）：**

- `language.types` — 每个将落库的 IR 类型 MUST 有映射
- `storage.column_types` — 后端
- `storage.aggregates` / `storage.buckets` / `storage.key_cast` — 使用对应 IR 时
- `action.cel_types` — 使用 CEL gate 时
- `action.predicates` — 使用前端禁用谓词时（算子闭集归编译器，表达式拼写归 target）
- `action.accessors` — 使用前端谓词时（`row` / `form` 两支）
- `action.disjunction` — 同一 entry 合并多个谓词原子时（`separator` 与 `wrap` 均须非空）
- `naming` — 标识符配方（闭集 5 键，见 §2）：渲染路径使用到的键 MUST 声明且非空，缺键 = 构建失败。renderer MUST NOT 回落到 Go 内的后缀/函数名默认值；`service_contract_suffix` 的消费端是模板的 `.ContractClass`，MUST NOT 在模板里二次拼接后缀
- `storage.i18n` — 当 BIR 存在 `localized_string` 字段时 MUST 声明（策略闭集见 [RFC-0007 §11.6](../docs/rfcs/RFC-0007-i18n-localization.md)；**不选默认策略**，失败见 `I18N-010`）

前端谓词的十个算子（`is_empty`、`is_not_empty`、`equals`、`not_equals`、`is_true`、`is_false`、`one_of`、`ref_is_sentinel`、`greater_than`、`less_than`）是**编译器拥有的语义闭集**；其表达式拼写、字段访问器拼写与多原子连接方式（`separator` / `wrap`）是 **target 数据**。占位符闭集：`{read}`（字段访问器）、`{value}`（单值字面量）、`{terms}`（`one_of` 项列表）、`{field}`（访问器内字段名）。加载期校验算子键、必需占位符与未知占位符；**缺键或使用未声明的算子/访问器 MUST 构建失败，禁止回退**到 Go 内拼写或其它 target 的拼写。

**可缺省（缺省行为 MUST 在本表或 RFC-0024 附表写清，禁止无声改变产物）：**

- `numeric` — 缺省时 narrowing cast 相关路径 MUST 失败（见 [02-kernel §2.4.2](02-kernel.md)）
- `service.*` — 缺省 = 不启用该排序/拼写行为
- `pagination.options_size` — 仅 frontend target 的 reference 选项加载使用；声明了 reference 字段却缺省该键 MUST 构建失败（见 §4）

## 4. Pagination mode normalization

- IR / DP 闭集：**`page` \| `cursor`**（见 `internal/projection` 的 `PaginationModePage` / `PaginationModeCursor`）。
- Pattern registry 作者面历史名 **`offset`** MUST 规范化为 **`page`**（同一语义，禁止两套真值并存）。
- **列表页大小（caps）的唯一真值是 DP L3**：`internal/projection/requests.go DeriveRequests` 派生基线 `DefaultPageSize=20` / `DefaultMaxPageSize=100`（实体声明的 caps 覆盖基线），lower 原样搬进 TIR；renderer 缺 caps MUST 构建失败（DP producer 违约），MUST NOT 回落到 target。
- `pagination.size_key` / `page_key` MUST 只承载 HTTP 参数名；target 词汇表 MUST NOT 承载列表默认/上限页大小。
- 前端 reference 选项页大小是另一事实：`pagination.options_size`（仅 frontend target 声明，当前值 100）；声明了 reference 字段却缺该键 MUST 构建失败。
- Pattern registry `crud` 的 `pagination.default`（现登记于 `proposed_params`）是**文档镜像**，由 `internal/pattern` 一致性测试钉住（默认值 == DP 常量，`mode: offset` ≡ IR `page`）；它不是活缺省，活缺省只在上一条的 DP L3。

## 5. Member slot (R9)

- Target IR / CapIR 携带**逻辑成员槽名**（如字面量 `id` 或实体 snake_case）与**成员位标记**（该段是否为成员位）；MUST NOT 携带路由标点。
- **路由标点**（`:id`、`{id}`、`<id>`）由各 target 的模板拼写：同一份 IR 换 target 只换模板，不改 IR。
- `transport` 词汇闭集只有 `api_prefix`；MUST NOT 新增 `member_slot` / `path_param_style` / `route_syntax` 一类键，加载器 MUST 拒绝此类键。
- 成员槽的语义由 `RoutePath`（`Base` / `Member` / `Slot` / `Suffix`）载体与模板共同消费；`spec/11 §4.1` 的 `:id` 属 PS 声明面的历史拼写，本节不据此改 `spec/11`。

## 6. Traceability

Manifest 与 [`schemas/target.manifest.schema.yaml`](../schemas/target.manifest.schema.yaml)、[`docs/mvp/extending-targets.md`](../docs/mvp/extending-targets.md) MUST 与 `LoadTarget` 一致；漂移视为 STALE，以 Go 守门为准直至 schema 重写完成。
