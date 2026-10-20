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

## 扩展模式（v2，已落地）

```text
Target IR
    → internal/render/v2（LoadTarget + Jet overlays）
    → templates/<name>/{target.yaml, skeleton, overlays/registry.yaml}
    → output/
```

| 层 | 谁维护 | 改什么 |
|----|--------|--------|
| **v2 renderer** | 厂商（[`internal/render/v2/`](../../internal/render/v2/)） | 读 manifest 词汇表，执行 overlay 注册表 |
| **templates/\<name\>/** | Target 作者 | `target.yaml` 闭集键、Jet、registry、skeleton |
| **专用 Driver** | 仅 `driver: generic` 现行 | 新 driver id 须先扩规范 |

`scc compile --pipeline v2` 使用 v2 发现与渲染路径。规范闭集见 [spec/10-target-vocabulary.md](../../spec/10-target-vocabulary.md)。

官方证明物：[`templates/laravel/target.yaml`](../../templates/laravel/target.yaml)、[`templates/gin/target.yaml`](../../templates/gin/target.yaml)、[`templates/vue/target.yaml`](../../templates/vue/target.yaml)。

Schema（informative，须与 `LoadTarget` 一致；顶层闭集、嵌套闭集与五份官方模板的一致性由 [`target_schema_test.go`](../../internal/render/v2/target_schema_test.go) 守门）：[`schemas/target.manifest.schema.yaml`](../../schemas/target.manifest.schema.yaml)

### `target.yaml` 形状（现行，⛔ 无 `globals` / `steps`）

```yaml
name: my-backend
kind: backend
driver: generic
root: backend
skeleton: skeleton
overlays: overlays
language:
  types: { string: string, integer: int, ... }
storage:
  column_types: { ... }
  aggregates: { ... }
pagination:
  size_key: page_size
  page_key: page
transport:
  api_prefix: /api
paths:
  migration: "..."
  # …
numeric:          # 后端 narrowing cast 时 SHOULD 声明
  rounding: half_up
```

细节与必填子集见 [spec/10-target-vocabulary.md](../../spec/10-target-vocabulary.md)。Overlay 注册见同目录 `overlays/registry.yaml`。

声明 T2 `runtime.prepare` 的 target 由该段写凭据表（gin 的 `subjects.json`）。表里的键名**就是 skeleton 解码结构体的契约**：每行 `{"id", "roles"}` 必须与 `skeleton/scc/subject.go` 的 `Named` json tag 逐字对齐，否则解码会静默成功而主体为空（impl-59）。任一 target 改配方或改结构体，都要同步改另一边；gin 由 [`gin_runtime_contract_test.go`](../../internal/render/v2/gin_runtime_contract_test.go) 守门（从 `target.yaml` 的 heredoc 抽样本 → 对比 skeleton 的 tag → 断言每个 token 解出非空 `id`/`roles`）。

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
2. 改 `target.yaml`：`name: nestjs`，按 [spec/10](../../spec/10-target-vocabulary.md) 调整 `paths`、`language` 与 `transport` 等词汇键（⛔ `globals` / `steps` 已废弃，加载器拒绝）
3. 重写 `skeleton/` 与 `overlays/*.jet` + `registry.yaml`（Nest/TS 词法）
4. 确认 `registry.yaml` 覆盖所用 Pattern 的 `RenderTouches`（至少 `crud` 的五个 `actions`）
5. `scc compile examples/crm -o /tmp/out --backend nestjs`
6. discover 自动注册；**无需**改 `compile.go`、**无需**新 `driverX.go`

前端同理：复制 `templates/vue/`，改 `target.yaml` 的 `paths` / `language` / `transport` 词汇，再在 `overlays/registry.yaml` 调整 `icons` 等前端语义键。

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
