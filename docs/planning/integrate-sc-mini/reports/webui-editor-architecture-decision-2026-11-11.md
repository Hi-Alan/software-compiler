> **Doc-status:** snapshot
> **As-of:** 2026-11-11
> **Authority:** no（本轮 Web UI 子项目架构裁决与实测断点；不定义编译器规范）
> **Supersedes:** 不适用

# Web UI Editor 架构裁决（2026-11-11）

## 1. 审计结论

本 worktree 已有一批未跟踪的 BM Editor 代码。审计结论如下：

- `cmd/bm-editor`、`internal/bmedit`、`internal/metamodel`、`templates/vue-bm-editor`、`examples/bm-editor-ui`、`cmd/scc/compile_editor_ui.go` 全部未跟踪；`cmd/scc/main.go` 仅增加了旁路 `compile-editor-ui`。
- 既有实现是手写 Vue/Vite + `npm ci` + `go:embed`，不是 `BIR → CapIR → TIR → Renderer` 产物。`templates/vue-bm-editor/target.yaml` 是缺 `pagination`、`transport`、`paths` 与 `overlays/` 的无效 target，却被 `render2.Discover` 扫描。`internal/render/v2` 的 `TestTargetManifestsConformToSchema` 与 `TestFrontendTargetsNeedNoConstraintTable` 已实测变红。
- `internal/metamodel/bir_schema.go` 手抄并漏掉 BIR 属性，构成第二套真值。Presentation Spec、layout、interact 均无编辑路径；无新建项目、多项目、编译预览、完整属性表单或现代交互。
- `gin` + `vue-tdesign` 目标对已存在且可编译到 `/tmp`；`scc compile` 会加载 `business.ir.yaml`、可选 `presentation.yaml`，走正式 v2 流水线并产出 Go 后端与 Vue3 前端。

## 2. 决策

按 `AGENTS-02-decision-model.md` §4 与 §5 的「一份定义、代码是产物、范围随闸门走」原则，作如下 `[自决]`：

1. **推翻**：`templates/vue-bm-editor/target.yaml` 的「工具 target」叙事、`compile-editor-ui` npm 旁路、`widget-map.json` 无消费者生成链、手写 `KernelSchemaBIR()`、双轨 legacy/Vue 前端。理由：它们制造平行真值或违反既有 target 闸门，且无法交付完整属性编辑。
2. **保留并重构**：`internal/bmedit/yamledit` 的 YAML 定点编辑、`delta.Patch`、临时目录校验后原子写、`pathguard`、现有测试的思路。
3. **采用**：为 Web UI 自身创建可编译的 `examples/bm-editor-ui/business.ir.yaml` 与 `presentation.yaml`，并用现有 `scc compile --backend gin --frontend vue-bm-editor` 生成它的声明式产物；`vue-bm-editor` 改成合法 v2 frontend target，其 `overlays/registry.yaml` 由 Target IR 渲染 `editor-manifest.json` 与 `editor-routes.ts`。Go 服务与通用 Vue 壳仍为 developer-owned skeleton/once 组件：它们是元工具解释器，不是业务声明。任何词表、Pattern、layout、interact 属性都从编译器导出，不在壳里硬编码。
4. **不采用**：直接复用 `gin` 生成的 CRUD 后台作为 Editor 后端，或新增完整 Go backend target。前者会把 Editor 逻辑塞进 `once` 文件并制造第二真源；后者需要扩 TIR/lower/golden，成本远超本轮目标。
5. **自动扩展**：Pattern 从 `patterns/registry/*.yaml` 动态扫描；layout 从 `patterns/presentation/*.yaml` 与 `internal/layouttree` 闭集导出；interact 从 `patterns/interaction/*.yaml`（index + per-kind 资产）与 `internal/presentation` 闭集导出。新增资产并完成运行时注册/闭集扩展后，刷新元模型即可获得能力，不修改 UI 源码。纯新增 YAML 不能凭空获得可执行语义；新增 Pattern 还需按 `docs/patterns/pattern-implementation.md` 同步 Go 注册表、参数面、BIR 名字白名单、registry 资产、文档与 conformance；layout/interact 闭集还需同步 Go 表、registry YAML、schema、诊断与 lockstep 测试。新增资产必须过闸门：注册表声明 ↔ Go 执行集 ↔ Web UI 元模型。
6. **完整编辑**：使用通用 YAML 节点编辑（BIR、PS 两份文档）覆盖 BIR 所有结构、entity/field/relation/pattern/params/constraints/actions/capabilities、PS views/columns/groups/blocks/includes/interact/layout 全部属性。表单由元模型驱动，复杂对象用结构化 JSON 编辑器，不逐字段手写 Vue 模板。
7. **生产面**：项目工作区、新建/打开/保存、编译预览、诊断与完整性、显式失败、原子写、路径白名单、CSRF/Origin/constant-time token、确定性构建、响应式现代视觉。

## 3. 待执行闸门

- 新增 `templates/vue-bm-editor/overlays/registry.yaml` 与 app-scope overlay；补齐合法 `target.yaml`；`internal/render/v2` 既有红测必须转绿。
- `scc compile examples/bm-editor-ui -o <tmp> --backend gin --frontend vue-bm-editor` 必须成功并生成 `frontend/src/generated/editor-manifest.json`、`editor-routes.ts`、`ir/*.yaml`。
- `go test ./...`（或低耗回归等价范围）必须全绿；Vue `npm run typecheck && npm run build` 必须通过。
- 新增测试：新增 pattern/layout/interact 资产后元模型自动出现；BIR/PS 任意属性编辑 round-trip；项目新建/打开/编译端到端；无效 target 与缺失 overlay 拒绝。
- 文档更新：`README.md`、`docs/bm-editor-authoring-guide.md`、`docs/mvp/metamodel-export.md`、`docs/mvp/bm-editor-build.md`、`PROGRESS.md`、`gap*.md`、`decision*.md`。

## 4. 边界声明

「Web UI 子项目本身使用本项目既有 BIR/presentation 机制生成」按以下可验证含义执行：其**应用模型、页面声明、路由、字段/属性词表与生成清单**由 `scc compile` 的 BIR/PS 流水线生成；通用运行时壳与 Go 工具服务保留为输入的 target skeleton/once 组件，不把编译器本身变成第二份 Vue 源码生成器。若要求连壳也逐文件由 BIR 生成，需另立 TIR 扩展里程碑，本轮不做该不可逆契约变更。该限制与只读审计结论一致：Pattern 的完整可执行能力须按 `docs/patterns/pattern-implementation.md` 完成 Go 运行时注册、参数面、名字白名单、registry 资产与 conformance；layout/interact 的 mode/arrange/kind/effect/operator 闭集扩展须同步 Go 表、registry YAML、schema、诊断和 lockstep 闸门。Web UI 的「自动获得能力」是指这些权威扩展完成后，元模型自动导出、UI 不改源码；不是单靠落一个 YAML 文件凭空获得执行语义。
