# 如何扩展 Target

本指南说明在 **portable Target IR** 已落地的前提下，如何增加新的后端或前端 Target。

**全景参考：** Render / Pattern / Interaction 三层扩展模型见 [extension-mechanism.md](../extension-mechanism.md)。本文只覆盖 **Render（Target）** 实操。

## 原则

| 层 | 是否需要改 |
|----|------------|
| Business IR / schemas/business | 通常否 |
| portable Target IR (`internal/tir`) | **仅当语义不足**（新 column type、新 page kind 等） |
| Lower (`internal/pass/lower.go`) | 仅当需产出新语义字段 |
| **Renderer + templates + `registry.yaml`** | **是（主路径）** |

框架 DSL（Eloquent、Validation 字符串、UI 组件库）只允许出现在 Renderer / templates。

## 在现有 Target 上扩展（不改 Go）

官方 laravel / vue overlays 使用 **配置驱动碎片组合**：

1. 在 `templates/<target>/overlays/` 下新增碎片（如 `methods/export.php.jet`、`fields/money/form_item.vue.jet`）
2. 在同目录 [`registry.yaml`](../../templates/laravel/overlays/registry.yaml) 注册语义键 → 碎片路径
3. 重新编译；**无需修改 Go**

| registry 段 | 驱动源 | 作用 |
|-------------|--------|------|
| `actions` / `action_methods` | `endpoints[].actions` | Controller method 碎片 + 路由 `only` 方言名 |
| `columns` | schema 列派生类型 | Migration 列碎片 |
| `constraints` | `validation.*.constraints[].kind` | Form Request 规则碎片 |
| `widgets` / `field_*` | `pages[].fields[].type` | Vue 表单控件与 setup 碎片 |

引擎在组合前会 **Resolve + Preflight**：未注册或文件缺失时以 `scc overlay:` 前缀报错并列出已知键。

新增 endpoint action 或字段类型时：

- **仅目标框架表现变化** → 只加碎片 + registry 行
- **可移植语义（多 Target 共用）** → 先扩展 TIR / Lower，再为各 Target 补 registry

## 检查清单：新增后端 Target（例：nestjs）

1. **实现 Renderer**
   - 新建包，例如 `internal/render/nestjs/`
   - 实现 `render.BackendRenderer`：
     ```go
     type Renderer struct{}
     func (Renderer) Name() string { return "nestjs" }
     func (Renderer) Render(ir *tir.BackendIR, outDir, templatesRoot string) error { ... }
     ```
   - 在 `init()` 中调用 `render.RegisterBackend(&Renderer{})`
   - 从 portable IR **本地派生**框架 view-model（勿把 Nest 装饰器写进 TIR）

2. **模板资产**
   - 添加 `templates/nestjs/{skeleton,overlays}/`
   - 目录约定与 Laravel 相同：`render.TargetPaths(templatesRoot, "nestjs")`
   - MVP 官方 Target 的 overlay 使用 Jet（`*.jet`）+ `registry.yaml` 碎片注册；其他 Target 可自选模板技术，只要实现 `Render` 契约即可

3. **注册进编译管线**
   - 在 `internal/compile/compile.go`（或 CLI）增加 blank import：
     `_ "github.com/Alan/SoftwareCompiler/internal/render/nestjs"`

4. **CLI**
   - `scc compile … --backend nestjs`（无需改 CLI 解析逻辑，只要已注册）

5. **验证**
   - `go test ./...`
   - `go run ./cmd/scc compile examples/crm -o /tmp/out --backend nestjs`
   - 未知名应报错：`--backend does-not-exist`

## 检查清单：新增前端 Target（例：react）

同上，实现 `render.FrontendRenderer`，`Name()` 返回如 `react`，注册 `RegisterFrontend`，模板放 `templates/react/`，使用 `--frontend react`。

抽象 `menus.icon`（如 `entity`）在 Renderer 内映射到具体图标库名称。

## 何时扩展 TIR（而不是只写 Renderer）

仅当多个 Target 都需要同一语义时，例如：

- 新字段类型（`money`、`datetime`）
- 新 endpoint style（非 `rest_resource`）
- 新 page kind（`detail`、`dashboard`）

流程：先改 `internal/tir` + schemas + Lower + golden，再让各 Renderer 消费。

## Stub 验证（本仓库）

`internal/render/registry_test.go` 用临时 stub renderer 验证注册表查找与未知 target 报错，证明扩展点不依赖改 `compile.Run` 的 if-else。
