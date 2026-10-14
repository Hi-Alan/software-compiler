# R54 — real-template-axis end-to-end gate

Batch: **R54**. Worktree: `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`, branch `integrate/sc-mini`.

## 1. 目标与缺口

渲染轴上的既有 gate（`internal/render/v2/pipeline_frontend_test.go` 中的
`TestRenderFrontendBlocksRenderPanel` 与 `TestRenderFrontendComposeColumnCell`）走的是
`writeFixtureTarget(...)` 造出来的**合成** target，其 `form.vue.jet` / `list.vue.jet` 是手工写死的
近似模板（见 `:257-271`、`:506-519`）。后果：真实的
`templates/vue.v2/overlays/form.vue.jet` 与 `list.vue.jet` 里的分支没有任何测试加载，
真模板文件**不承重** —— 改动它们全仓仍绿。

本批次补上"真实目标目录"轴上的 gate：用 fixture IR 渲染**真实的** target 目录，
并对**真实模板**产出的 markup 做断言。

## 2. 交付物

- 新增（唯一生产改动，纯测试）：`internal/render/v2/pipeline_frontend_realtemplate_test.go`
  - `TestRenderRealTemplateBlocksPanel` — ps:blocks 真模板轴 gate，覆盖 `vue.v2` + `vue-cap.v2`。
  - `TestRenderRealTemplateComposeColumnCell` — ps:compose 真模板轴 gate，覆盖 `vue.v2` + `vue-cap.v2`。
- 本报告。

机制（复用既有 helper，未自造）：
`loadFrontendFixture(t, dir)`（`pipeline_frontend_test.go:192`）→ `loadFixture` → `LoadTarget` →
`New` → `Renderer` + `SetWire(fixtureWire())`；IR 用 `fixtureFrontend()` / `fixtureFrontendBackend()`；
输出经 `NewWriter(t.TempDir())` 落盘后按真实 `target.v2.yaml:76-81` 的路径读回
（root `frontend`，list `src/views/{{ .Entity }}List.vue`，form `src/views/{{ .Entity }}Form.vue`）。

真实目录相对本包目录（`internal/render/v2`）为 **三层上溯**：
`filepath.Join("..", "..", "..", "templates", name)`。
> 注：任务书里给的 `filepath.Join("..","..","templates",...)` 少了一层；按包路径
> `internal/render/v2`，repo 根在上溯三层处。首次运行即报
> `open ../../templates/vue.v2/target.v2.yaml: no such file or directory`，改三层后通过。

## 3. 阶段 0 —— 真目录可渲染（通过）

命令：

```
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test -r TestRenderRealTemplate
```

结果（修正层数后）：

```
  PASS  -run TestRenderRealTemplate
```

真实 `vue.v2` 与 `vue-cap.v2` 都能用 fixture IR（`fixtureFrontend` + `fixtureFrontendBackend`
+ `fixtureWire`）完整跑通 `RenderFrontend`，**无需改真模板、无需弱化 fixture**。
阶段 0 判定：**可行**。

## 4. 变异 red-proof（承重证明）

### 4.0 基线 sha256（变异前 = 恢复后必须一致）

```
45a2d2ebecc37502009bd6a6119b32b5cadf740df3b297c21ab7013208a2abef  templates/vue.v2/overlays/form.vue.jet
601c234da571dab3ba06f9c56e281d5fbf6fe7c7aadbd8d013c818fde0334af3  templates/vue.v2/overlays/list.vue.jet
4892615326a410369a1f388a224e3b751c842c8cc79b3c44197ade46c098a960  templates/vue-cap.v2/overlays/form.vue.jet
f4962f510b1b118062ece1c17524f68e41c7c5800aaaf0773901a6da5aaebaa2  templates/vue-cap.v2/overlays/list.vue.jet
```

> 行号勘误：任务书给的是 `form.vue.jet:102` / `list.vue.jet:24`。实际（本分支）
> `vue.v2` 为 `form.vue.jet:103`、`list.vue.jet:23`；`vue-cap.v2` 为
> `form.vue.jet:95`、`list.vue.jet:19`。变异按内容定位，不按行号。

### 4.1 blocks — `vue.v2/overlays/form.vue.jet:103` `.Title` → `.ID`

变异（仍是合法模板）：

```
-        <t-collapse-panel header="{{ .Title }}">
+        <t-collapse-panel header="{{ .ID }}">
```

命令与 verbatim RED：

```
$ .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test -r TestRenderRealTemplate
--- FAIL: TestRenderRealTemplateBlocksPanel (0.02s)
    --- FAIL: TestRenderRealTemplateBlocksPanel/vue.v2 (0.01s)
        pipeline_frontend_realtemplate_test.go:72: real vue.v2 form.vue.jet must render the block Title into the collapse-panel header; got:
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	2.212s
FAIL
```

恢复后 sha256 = 基线 `45a2d2eb…`，`git status --porcelain -- templates/` 为空。

### 4.2 compose — `vue.v2/overlays/list.vue.jet:23` `{{ if .CellExpr }}` → `{{ if false }}`

```
$ .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test -r TestRenderRealTemplate
--- FAIL: TestRenderRealTemplateComposeColumnCell (0.02s)
    --- FAIL: TestRenderRealTemplateComposeColumnCell/vue.v2 (0.01s)
        pipeline_frontend_realtemplate_test.go:117: real vue.v2 list.vue.jet must render the compose CellExpr as h('span', <expr>); got:
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	2.534s
FAIL
```

恢复后 sha256 = 基线 `601c234d…`，templates/ git 状态干净。

### 4.3 blocks — `vue-cap.v2/overlays/form.vue.jet:95` `.Title` → `.ID`

```
--- FAIL: TestRenderRealTemplateBlocksPanel (0.02s)
    --- FAIL: TestRenderRealTemplateBlocksPanel/vue-cap.v2 (0.01s)
        pipeline_frontend_realtemplate_test.go:72: real vue-cap.v2 form.vue.jet must render the block Title into the collapse-panel header; got:
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	2.294s
FAIL
```

恢复后 sha256 = 基线 `48926153…`。

### 4.4 compose — `vue-cap.v2/overlays/list.vue.jet:19` `{{ if .CellExpr }}` → `{{ if false }}`

```
--- FAIL: TestRenderRealTemplateComposeColumnCell (0.01s)
    --- FAIL: TestRenderRealTemplateComposeColumnCell/vue-cap.v2 (0.01s)
        pipeline_frontend_realtemplate_test.go:117: real vue-cap.v2 list.vue.jet must render the compose CellExpr as h('span', <expr>); got:
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	2.129s
FAIL
```

恢复后 sha256 = 基线 `f4962f51…`。

四个模板恢复后一起校验：

```
45a2d2ebecc37502009bd6a6119b32b5cadf740df3b297c21ab7013208a2abef  templates/vue.v2/overlays/form.vue.jet
601c234da571dab3ba06f9c56e281d5fbf6fe7c7aadbd8d013c818fde0334af3  templates/vue.v2/overlays/list.vue.jet
4892615326a410369a1f388a224e3b751c842c8cc79b3c44197ade46c098a960  templates/vue-cap.v2/overlays/form.vue.jet
f4962f510b1b118062ece1c17524f68e41c7c5800aaaf0773901a6da5aaebaa2  templates/vue-cap.v2/overlays/list.vue.jet
（git status --porcelain -- templates/ 为空）
```

### 4.5 交叉确认：变异下"唯一红"的正是新 gate

把 4.1 的变异重新贴回后跑**全仓** `test ./...`：

```
  FAIL  ./...  (19 ok, 3 FAIL; log: …/test-all.log)
--- FAIL: TestRenderRealTemplateBlocksPanel (0.02s)
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	3.342s
```

日志中 `^FAIL` 仅命中 `internal/render/v2`，`^--- FAIL` 仅命中
`TestRenderRealTemplateBlocksPanel`。即：变异 4.1 下全仓只有新 gate 变红，
其余 19 个包全绿 —— 直接证明（a）真模板此前不承重，（b）新 gate 现在使其承重。

## 5. 最终绿色运行（恢复后）

```
$ .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./...
  [test] running full repo (./...) ...
  PASS  ./... (20 packages ok, 0 FAIL)

$ .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
  [build] scc -> /tmp/scc-regress/…/scc (reused if sources unchanged)
```

## 6. 断言细节（gate 到底钉了什么）

- blocks（两个真 target）：真实 `form.vue.jet` 在 `HasBlocks` 时发出
  `<t-collapse-panel header="基本信息">`（块的 `Title`），且不得出现
  `<t-collapse-panel header="main">`（`ID`）。后者正是 `.Title`→`.ID` 变异的确切形状。
- compose（两个真 target）：真实 `list.vue.jet` 对带 `CellExpr` 的列发出
  `=> h('span', row.name + ' · ' + row.level)`（TDesign `cell:` 函数）。

## 7. Residuals / 说明

- 无 residual：真 target 目录对 fixture IR 完整渲染通过，未改真模板、未弱化 fixture。
- 覆盖范围：`vue.v2` 与 `vue-cap.v2` 的 blocks/compose 两分支均已 gate；四个真模板文件
  现在都在测试路径上承重。
- 边界：仅在 `ps:blocks`/`ps:compose` 两条分支上做了真模板轴断言；真模板其它分支
  （stats/breakdowns/derive/列地址 cell 等）仍未在真模板轴上 gate，超出本批次范围。
- 纪律：未提交；`templates/**` 已 sha256-verified 恢复；`internal/conformance/**`、
  非测试 Go 文件、goldens、`PROGRESS.md` 均未触碰。
