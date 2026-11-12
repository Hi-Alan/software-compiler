# Metamodel JSON 导出（BM Editor 2.0）

**分类：** C 类（实现说明，非 normative 契约）

## 用途

`GET /api/bootstrap` 的 `metamodel` 段返回 `schema_version: "2.0.0"` 的 JSON。它由 `internal/metamodel` 从 Go 运行时结构与 registry 资产导出，供 Vue3 通用表单渲染 BIR、Presentation Spec、Pattern 参数面、layout / interact 索引与诊断码表。`GET /api/metamodel` 为兼容端点。新增运行时注册或闭集扩展后刷新元模型即可出现在 UI，不在前端复制词表。

## 来源（单真值）

| JSON 段 | 声明来源 | 执行来源 |
|---------|----------|----------|
| `field_types` | `bir.FieldTypeSpecs()` | `internal/bir` 校验器 |
| `patterns` | `patterns/registry/*.yaml` + `pattern.ParamSurface` | `internal/pattern` expander |
| `interaction_relations` | `patterns/interaction/interact.yaml` | `internal/presentation/interact.go` |
| `layout` | `patterns/presentation/layout.yaml` | `internal/layouttree` |
| `codes` | `diagnostic.AllCodes()` | 全编译器 |
| `unavailable` | 诚实登记（如 interaction shell） | — |
| `documents.bir` / `documents.ps` | `internal/bir` 与 `internal/prespec` 结构反射 | 严格 YAML 解码器与 `presentation.LoadFromDir` |
| `pattern_categories` / `poea_family_map` | registry `category` / `__metadata` | POEA 分组提示 |
| `patterns[].requires` | registry `requires` | Pattern 添加器过滤 |

Registry YAML **仅**由 `internal/bmedit/registry` 加载，**不**进入 `internal/pattern` 运行时（见 `registry_placeholder_test.go`）。

## 编辑保真（YAML）

- **标量定点**：`yamledit.PatchScalar` 在值未变时保持原文字节（`IdentityUnchanged`）。
- **双文档事务**：`cmd/bm-editor` 的通用文档编辑层以 `bir|ps` 标识 `business.ir.yaml` 与 `presentation.yaml`，用 JSON-pointer-like 路径做任意深度 set/add/remove/move/rename_key；BIR 与 PS 在临时目录经同一校验门后一次性原子发布。该编辑层的契约与 `internal/bmedit/yamledit` 同源，后续可下沉为独立包而不改变 HTTP 契约。
- **闸门**：结构反射、registry 资产与 Go 闭集 lockstep；空 patch 字节恒等；任意属性 round-trip；无效 PS 保存必须同时保留两个原文件。

## 参数类型

Registry 参数类型由 `CanonicalParamType` 归一化并保留机器可读类型面；历史拼写改动必须同时通过 registry YAML 参数与 Go `ParamSurface` 的双向 lockstep，见 `internal/bmedit/registry/canonical_param_type.go` 与测试。

## 稳定性

`schema_version` 随 Editor 契约演进；Breaking 变更须同步 `templates/vue-bm-editor/skeleton/app/src/`、Go 导出器与其 lockstep 测试。
