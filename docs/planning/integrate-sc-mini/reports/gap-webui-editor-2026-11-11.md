> **Doc-status:** snapshot
> **As-of:** 2026-11-11
> **Authority:** no（本轮 Web UI 缺口审计；事实以代码与测试结果为准）

# Web UI Editor 缺口清单（审计时点）

## 1. 审计对象

当前 worktree 中 BM Editor 相关实现全部未跟踪：`cmd/bm-editor/`、`cmd/scc/compile_editor_ui.go`、`internal/bmedit/`、`internal/metamodel/`、`templates/vue-bm-editor/`、`examples/bm-editor-ui/`。以下缺口以 `AGENTS-01.md` 的分层约束、owner 本轮七项要求、当前编译器运行时实现为判据。

## 2. 阻断缺口

| ID | 缺口 | 证据 | 处置 |
|---|---|---|---|
| WUI-G01 | 无新建/打开/列出/克隆项目 | `cmd/bm-editor/handlers.go` 只有读取既有目录；`pathguard.ValidateModelDir` 要求目录已存在 | 新增 `project.Workspace` 与 `/api/projects`；模板含 BIR + PS，原子发布 |
| WUI-G02 | BIR 属性编辑不完整 | `bir_schema.go` 手抄 4/13/5 个 entity/field/relation 属性；Vue 只改字段 label；缺 constraints/actions/capabilities/locales/units/currencies 与大量 field 属性 | 改由 `internal/bir` 反射导出 schema；通用文档编辑覆盖任意路径 |
| WUI-G03 | 没有 `presentation.yaml` 编辑与校验 | `cmd/bm-editor/**` 无 PS 读写；所有 patch 固定写 `business.ir.yaml`；`compile.Check` 不加载 PS | BIR/PS 双文档事务；统一 `metavalidate` 合并 `compile.Check` 与 `LoadFromDir` + `ExpandInteractions` + `ExpandLayouts` |
| WUI-G04 | pattern/layout/interact 新增资产不能全部自动扩展 | pattern 扫 `patterns/registry/*.yaml`；metamodel 只读硬编码 `patterns/presentation/layout.yaml` 与 `patterns/interaction/interact.yaml` 六个保留键，且 `interaction.shell` 固定 unavailable | 三类资产目录扫描；Go 闭集与 YAML lockstep；添加临时资产后元模型出现的测试 |
| WUI-G05 | WebUI 自身未由 BIR/PS 生成 | 手写 Vue 源码 + `npm ci` + `go:embed`；`templates/vue-bm-editor/target.yaml` 无效且被 `render2.Discover` 扫到，使两个 render/v2 测试红 | 建立 `examples/bm-editor-ui/{business.ir.yaml,presentation.yaml}`；合法 v2 `vue-bm-editor` target；`scc compile` 生成声明/路由/清单 |
| WUI-G06 | 不具备项目编译/预览 | `/api/compile-state` 仅 `compilable|draft`；无 `compile.Run`、无产物清单、无 preview | `/api/compile` 用 staging 跑正式 v2 流水线，返回确定性产物与预览 |
| WUI-G07 | 不是生产级交互/审美/安全 | 三栏裸 CSS、`prompt/confirm/alert`、无响应式/加载/错误态；query token、非 constant-time 比较、弱 Origin 检查、静态资源与 401 处理粗糙 | Vue3 组件化工作台、项目向导、诊断面板、命令面板、toast；constant-time token、CSRF、无 URL token、CSP、body limit |
| WUI-G08 | 构建可复现性不足 | `compileui.Compile` 在模板源树跑 npm、忽略部分错误、无清理/哈希；`package.json` 用 `^`；legacy 与 Vue 双轨 | 临时 staging 复制 `skeleton/app`，精确依赖版本，失败即失败，无 legacy fallback |
| WUI-G09 | 第二真值与死接口 | `KernelSchemaBIR()` 手抄且漏字段；`widget-map.json` 无消费者；`CanonicalParamType` 丢类型 | 反射/声明导出；删或接真实消费点；保留类型而非降为 string/object |

## 3. 已保留的可复用部件

- `internal/bmedit/yamledit`：yaml.Node 定点编辑与 identity-preserving scalar patch。
- `internal/bmedit/delta`：补丁编排与既有测试思路。
- `internal/bmedit/pathguard`：根目录白名单与 symlink 解析。
- `cmd/bm-editor/handlers.go`：临时目录校验后原子写事务。
- `internal/metamodel/metamodel.go`：从 `bir.FieldTypeSpecs`、`DefaultRegistry()`、`diagnostic.AllCodes` 等运行时入口导出的方向。

## 4. 验收判据

1. `internal/render/v2` 目标 schema 与 registry 闸门全绿。
2. `scc compile examples/bm-editor-ui -o /tmp/... --backend gin --frontend vue-bm-editor` 成功，生成 `frontend/src/generated/editor-manifest.json` 与 `editor-routes.ts`，且内容来自 Target IR。
3. 新增临时 pattern/layout/interact 资产后，`metamodel` 与 UI 选项自动出现；删除后消失。
4. BIR 与 PS 任意属性均可经通用 schema form 编辑，非法写入被统一校验拒绝且两个文件不变。
5. 新建/打开/克隆/编译/预览端到端可测；Go/Vue 构建与低耗回归通过。
6. `README.md`、作者指南、MVP 文档、`PROGRESS.md`、决策与缺口台账与代码一致。

## 5. 收口状态（2026-11-11）

上述 WUI-G01..G09 已由本轮实现覆盖：项目工作区、BIR/PS 双文档事务、反射元模型与资产扫描、合法
`vue-bm-editor` target、`compile-editor-ui` 自生成构建、现代 Vue3 工作台与安全闸门均已落盘。
验收证据与残余边界见 [webui-editor-closeout-2026-11-11.md](webui-editor-closeout-2026-11-11.md)。

### 5.1 浏览器验收补证（第四轮）

判据 5 的「端到端可测」此前依赖手测；现已由 `scripts/bm-editor-e2e.mjs` 固化：真实 Chromium 跑
`42/42` 断言，覆盖默认中文/英文可用、每个场景页的增改保存 HTTP 200、客户端校验不落盘、编译成功、
三类夹具无客户端错误、全站无通用 JSON 编辑器。命令与证据见
[webui-editor-closeout-2026-11-11.md](webui-editor-closeout-2026-11-11.md) §5。

i18n 判据同时收紧为：`src/` 除 `i18n/messages.ts` 外零中文字面量（全树 U+4E00–U+9FFF 扫描为 0），
`zh`/`en` 键集差集为空（各 699 键）。
