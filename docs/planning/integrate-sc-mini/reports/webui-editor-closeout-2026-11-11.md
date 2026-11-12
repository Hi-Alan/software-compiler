> **Doc-status:** snapshot
> **As-of:** 2026-11-11
> **Authority:** no（本轮 Web UI 收口证据；状态以命令结果与工作区文件为准）

# Web UI Editor 收口报告（2026-11-11）

## 1. 交付面

| 能力 | 落点 |
|---|---|
| Go 服务与项目工作区 | `cmd/bm-editor/`（`main.go`、`security.go`、`routes` 等价拆分、`projects.go`、`handlers.go`、`apply.go`、`compile_http.go`、`static.go`） |
| Vue3 工作台 | `templates/vue-bm-editor/skeleton/app/`（Vue 3.5、Vite 6、TypeScript、`App.vue`、`Workspace.vue`、`SchemaForm.vue`、`PatternRefEditor.vue`、`ProjectDashboard.vue` 等） |
| 历史与草稿 | 撤销/重做按整文档快照回写服务端；Pattern 选择器读取实时的 `metamodel.patterns` 与参数面 |
| 自身生成输入 | `examples/bm-editor-ui/{business.ir.yaml,presentation.yaml}` |
| 自身生成 target | `templates/vue-bm-editor/target.yaml` + `overlays/{registry.yaml,editor-manifest.json.jet,editor-routes.ts.jet}` |
| 元模型单真值 | `internal/metamodel/`（反射 BIR/PS 结构、扫描 pattern/layout/interact 资产、导出 `documents`） |
| 构建/嵌入 | `scc compile-editor-ui` → `internal/bmedit/compileui` → `cmd/bm-editor/editor/dist` |
| 回归注册 | `conformance/targets.yaml` 的 `bm-editor-ui` 条目 |

## 2. 实测证据

```text
GOCACHE=/tmp/scc-regress/gocache go test -count=1 ./...
EXIT=0
```

```text
GOCACHE=/tmp/scc-regress/gocache go vet ./cmd/bm-editor ./cmd/scc ./internal/metamodel ./internal/bmedit/...
EXIT=0
```

```text
GOCACHE=/tmp/scc-regress/gocache go test -count=1 ./internal/render/v2 \
  -run 'TestTargetManifestsConformToSchema|TestFrontendTargetsNeedNoConstraintTable|TestTargetSchemaTopLevelMatchesLoader'
ok
```

```text
go run ./cmd/scc compile examples/bm-editor-ui -o /tmp/... --backend gin --frontend vue-bm-editor --pipeline v2
compiled ... entities: 7, pages: 21
```

连续两次 compile 的 `frontend/src/generated/editor-manifest.json` 与
`editor-routes.ts` 哈希一致；`editor-manifest.json` 通过
`python3 -m json.tool`。`compile-editor-ui` 连续两次输出目录逐文件哈希一致。

`templates/vue-bm-editor/skeleton/app` 在临时目录通过：

```text
npm run typecheck  → 0
npm run build      → 0
```

`/api/bootstrap` 的测试验证了 `metamodel.documents` 含完整 `bir`/`ps` schema，
且 `layout_assets`/`interact_assets` 存在。`/api/apply` 的测试验证了 BIR+PS
双文档事务、失败不落盘、路径别名和通用 `set/add/remove/move/rename_key`。

`targets.x6` 全量检查中 `t1.target_verify.bm-editor-ui.vue-bm-editor.compile_render_probe`
通过；该次运行的全部 86 个检查为 `86 passed / 0 skipped`。扩展单独运行时
CLI 仍报告「Level 2 not claimed」是扩展套件口径，不是检查失败。

## 3. 决策与边界

- 推翻旧实现：手写 Vue 旁路、无效 target、`KernelSchemaBIR` 手抄目录、双轨 legacy UI、无消费者 widget-map。
- 采用：BIR/PS 经正式 `compile.Run` 生成应用声明、路由与生成清单；Go 服务与通用 Vue 交互壳是 target
  skeleton/once 组件。详见
  [webui-editor-architecture-decision-2026-11-11.md](webui-editor-architecture-decision-2026-11-11.md)。
- 新增 pattern/layout/interact 的自动能力边界：先完成运行时注册/闭集扩展（Pattern 的
  DefaultRegistry、参数面、白名单、YAML、conformance；layout/interact 的 Go 闭集、YAML、schema、
  lockstep），元模型和 UI 随即自动出现；单个 YAML 文件不会凭空获得执行语义。测试已在
  `internal/metamodel/schema_assets_test.go` 覆盖「资产变化→元模型变化」与动态 layout enum。
- 未做：把通用 Vue/Go 壳逐文件由 BIR 生成（需新 TIR/lower/golden 里程碑）；`bm-editor-ui` 的
  T2 行为场景（conformance 条目显式 `scenarios: false, required: false`）。
- Playwright 浏览器回归已补上（见 §5）：脚本复用宿主已有的 `playwright-core` 与系统 Chrome，
  不向仓库安装依赖。
- 第二轮补强：`PatternRefEditor.vue` 从实时 `metamodel.patterns` 选择 Pattern、按 registry
  参数面生成默认参数并编辑 JSON 参数；BIR schema 将 PatternRef 暴露为 `pattern_ref`，不再走通用
  JSON 兜底。撤销/重做现在把整文档快照回写服务端，而不是只改本地视图。第三轮修复 patch 成功
  后 history 重复入栈；最终 embed 通过「连续构建哈希一致」与「移除 ignored dist 后仍可 go build」两项验证。

## 4. 已知残余

- 元模型仍保留 `KernelSchemaBIR` 作为旧客户端兼容字段，但已改为从同一反射 schema 派生；新客户端使用
  `documents`。
- `CanonicalParamType` 仍保留历史拼写归一化；新增参数时须同时更新 registry YAML 与
  `ParamSurface` 的 lockstep 测试。
- `templates/vue-bm-editor` 的生成 target 是前端 target；后端 Editor API 是 developer-owned Go
  skeleton，不在 `templates/gin` 的 CRUD 生成路径内。

## 5. 第四轮收口：i18n 与浏览器回归（2026-11-11 夜）

### 5.1 默认语言与全量 i18n

- 默认语言为 `zh-CN`，`en` 完整可用；`zhCN` 仍是键集真值源，`en` 由
  `Record<MessageKey, string>` 强制对齐。校验：`zh` 699 键 / `en` 699 键，两侧差集为空。
- `src/` 下除 `i18n/messages.ts` 外**已无任何中文字面量**（脚本按 U+4E00–U+9FFF 全树扫描，命中 0）。
  原残余的 3 处（`model/defaults.ts` 的字段默认标签、约束默认消息、能力默认标题）改为走 `t()`；
  新增键 `defaults.name` / `defaults.title` / `constraint.kind.validation` / `defaults.newCapability`。
- 同时清掉此前散落的英文硬编码：`error.requestFailed`、`error.network`、`error.timeout`、
  `error.unknown`、`yaml.largeDocument`、`compile.output`、`dialog.defaultValue`、`toast.dismiss`、
  `diagnostics.filterLabel`、`dashboard.summaryLabel`。语言切换后错误提示、产物面板、对话框、
  toast 的 aria-label 与 diff 提示都随之切换。

### 5.2 浏览器端到端回归

`scripts/bm-editor-e2e.mjs` 驱动真实 Chromium（Playwright）跑完 **42 项断言全绿**：

```text
PLAYWRIGHT_CORE=<host>/node_modules/playwright-core \
GOCACHE=/tmp/scc-regress/gocache \
node scripts/bm-editor-e2e.mjs --repo . --out /tmp/bm-editor-e2e-round6 --port 18768
42/42 checks passed
```

覆盖（`--out /tmp/bm-editor-e2e-round6`）：默认中文、英文可用、新建项目；应用标题/实体标签/字段/关系（含反向引用）/Pattern 参数/
约束/呈现提示/列/包含/交互/布局/能力与动作/版本升级解锁货币与单位/编译；新增
**「新建能力默认标题随语言切换」**（英文 `New capability` / 中文 `新能力`）与
**「新建实体预置字段标签随语言切换」**（英文 `Name`/`Title`，中文 `名称`/`标题`）；
客户端校验拦截非法标识符且不产生 API 写入；`crm` / `layout-showcase` / `led-erp-full` 夹具
打开无客户端错误；全站无通用 JSON 编辑器、无 4xx/5xx（`/api/apply` 校验失败除外）、无 console error。

### 5.3 脚本自身的两个坑（已修）

1. **陈旧监听者伪装成鉴权失败**：先前用 `go run ./cmd/bm-editor` 启动，`go run` 会再 exec 一个子进程，
   `SIGTERM` 只杀掉包装进程，真正的服务仍在 127.0.0.1:PORT 上监听，下一轮新服务绑不上端口而静默复用
   旧实例（token 已轮换），页面显示 “token, Origin/Referer, or CSRF check failed”。现在改为先
   `go build` 出二进制再直接 spawn，退出即释放端口。
2. **端口预检**：`assertPortFree(port)` 在启动前用 net server 试探，占用时直接失败并提示
   `lsof -nP -iTCP:<port> -sTCP:LISTEN`，不再把「端口被占」误诊成安全校验问题。已用占用 18792 的
   反向用例验证该报错。

### 5.4 本轮命令证据

```text
npm run typecheck                     → 0
scc compile-editor-ui -o cmd/bm-editor/editor/dist → ✓ 123 modules, index-6tEnUEKs.js
go build ./cmd/bm-editor ./cmd/scc    → 0
go test -count=1 ./...                → EXIT=0
node scripts/bm-editor-e2e.mjs        → 41/41
```
