# 如何扩展 Target

本指南说明在 **portable Target IR** 已落地的前提下，如何增加新的后端或前端 Target。

## 原则

| 层 | 是否需要改 |
|----|------------|
| Business IR / schemas/business | 通常否 |
| portable Target IR (`internal/tir`) | **仅当语义不足**（新 column type、新 page kind 等） |
| Lower (`internal/pass/lower.go`) | 仅当需产出新语义字段 |
| **Renderer + templates + 注册** | **是（主路径）** |

框架 DSL（Eloquent、Validation 字符串、UI 组件库）只允许出现在 Renderer / templates。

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
   - MVP 官方 Target 的 overlay 使用 Jet（`*.jet`）；其他 Target 可自选模板技术，只要实现 `Render` 契约即可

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
