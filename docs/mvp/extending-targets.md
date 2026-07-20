# 如何扩展 Target

本指南说明在 **portable Target IR** 已落地的前提下，如何增加新的后端或前端 Target。

**全景参考：** Render / Pattern / Interaction 三层扩展模型见 [extension-mechanism.md](../extension-mechanism.md)。本文只覆盖 **Render（Target）** 实操。

## 原则

| 层 | 是否需要改 |
|----|------------|
| Business IR / schemas/business | 通常否 |
| portable Target IR (`internal/tir`) | **仅当语义不足**（新 column type、新 page kind 等） |
| Lower (`internal/pass/lower.go`) | 仅当需产出新语义字段 |
| **templates + `target.yaml` + `registry.yaml`** | **是（主路径）** |

框架 DSL（Eloquent、Validation、UI 组件库）只允许出现在 templates（Jet overlays / skeleton）。

---

## 扩展模式（已落地）

```text
Target IR
    → 通用 CRUD Driver（pipeline steps 解释器）
    → templates/<name>/{target.yaml, skeleton, overlays}
    → output/
```

| 层 | 谁维护 | 改什么 |
|----|--------|--------|
| **通用 Driver** | 厂商（[`internal/render/pipeline/`](../../internal/render/pipeline/)） | `copy_skeleton` / `backend_crud` / `frontend_crud` 等封闭 op |
| **templates/\<name\>/** | Target 作者 | 路径、Jet、registry、skeleton |
| **专用 L2 Driver** | 仅复杂异构时 | 新 Go 配方（非常态；须说明为何 generic 不够） |

`scc compile` 启动时 [`DiscoverTargets`](../../internal/render/pipeline/discover.go) 扫描 `templates/*/target.yaml` 并自动注册（**无需 blank import**）。

官方证明物：

- [`templates/laravel/target.yaml`](../../templates/laravel/target.yaml) — `driver: generic` + `backend_crud`
- [`templates/vue/target.yaml`](../../templates/vue/target.yaml) — `driver: generic` + `frontend_crud`

Schema：[`schemas/target.manifest.schema.yaml`](../../schemas/target.manifest.schema.yaml)

### `target.yaml` 形状

```yaml
name: nestjs                 # --backend / --frontend 名
kind: backend                # backend | frontend
skeleton: skeleton
overlays: overlays
driver: generic
globals: []                  # php | vue（Jet helpers）
steps:
  - op: copy_skeleton
  - op: backend_crud         # 或 frontend_crud
    paths:
      migration: "src/migrations/{{timestamp}}_{{index}}_{{table}}.ts"
      model: "src/models/{{model}}.ts"
      # … 按需覆盖默认路径
```

封闭 op（MVP）：

| op | 作用 |
|----|------|
| `copy_skeleton` | 复制 skeleton → outDir |
| `backend_crud` | REST CRUD：表 / 模型 / 校验 / 控制器 / 路由（路径由 `paths` 配置） |
| `frontend_crud` | list/form/api/router/menu（路径与 `icons` 可配置） |

---

## 在现有 Target 上扩展（不改 Go）

1. 在 `templates/<target>/overlays/` 下新增 Jet 碎片
2. 在同目录 [`registry.yaml`](../../templates/laravel/overlays/registry.yaml) 注册语义键 → 碎片路径
3. 重新 `scc compile`

| registry 段 | 驱动源 | 作用 |
|-------------|--------|------|
| `actions` / `action_methods` | `endpoints[].actions` | Controller method 碎片 + 路由方言名 |
| `columns` | schema 列类型 | Migration 列碎片 |
| `constraints` | validation constraints | Form Request 规则碎片 |
| `widgets` / `field_*` | `pages[].fields[].type` | 表单控件与 setup 碎片 |

- **仅目标框架表现变化** → 只加碎片 + registry
- **可移植语义（多 Target 共用）** → 先扩展 TIR / Lower，再为各 Target 补 registry
- **Pattern 契约：** 按 [spec/03-patterns.md §4.1](../../spec/03-patterns.md) 的 `RenderTouches` 覆盖语义键；**不要**按 Pattern 名建 `overlays/crud/` 目录。`crud` 要求后端 `actions`（及建议的 `action_methods`）覆盖 list/create/get/update/delete；前端配方支持 page kind `list`/`form`。全景见 [extension-mechanism.md §2.2](../extension-mechanism.md)

---

## 检查清单：新增 Target（同构 CRUD，不改 Go）

以假想 `nestjs` 后端为例（**不必**落盘本仓库）：

1. 复制 `templates/laravel/` → `templates/nestjs/`
2. 改 `target.yaml`：`name: nestjs`，调整 `paths` 与 `globals`
3. 重写 `skeleton/` 与 `overlays/*.jet` + `registry.yaml`（Nest/TS 词法）
4. 确认 `registry.yaml` 覆盖所用 Pattern 的 `RenderTouches`（至少 `crud` 的五个 `actions`）
5. `scc compile examples/crm -o /tmp/out --backend nestjs`
6. discover 自动注册；**无需**改 `compile.go`、**无需**新 `driverX.go`

前端同理：复制 `templates/vue/`，改 `frontend_crud` 的 `paths` / `icons`。

---

## 何时需要专用 L2 Driver（升 Go）

仅当 **generic CRUD 编排不够** 时再写专用配方（并登记理由）：

| 信号 | 例子 |
|------|------|
| 编排与 REST CRUD 不同构 | GraphQL schema 优先、gRPC、事件溯源 |
| 需跨 IR 图算法 / 多遍分析 | 超出 FK 拓扑的依赖分析 |
| 需嵌入外部 codegen | `protoc`、框架 AST 管道 |
| steps 开始堆框架专名伪指令 | 说明该升 L2，而不是膨胀通用 op |

**纪律：** 禁止「每个 UI 库 / 后端框架一个私有 Go 文件」回潮；优先扩 **通用** op 或改 templates。

---

## 何时扩展 TIR

仅当多个 Target 需要同一**可移植语义**时：

- 新字段类型（`money`、`datetime`）
- 新 endpoint style / page kind

流程：改 `internal/tir` + schemas + Lower + golden，再为各 Target 补 overlays。

---

## Stub 验证

`internal/render/registry_test.go` 与 `internal/render/pipeline/discover_test.go` 验证注册表与 manifest 发现，不依赖 per-Target blank import。
