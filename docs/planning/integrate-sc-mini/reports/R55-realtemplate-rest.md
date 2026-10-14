# R55 — real-template axis, remaining branches (stats / breakdowns / derive / address cell)

Batch: **R55** (`r55-realtemplate-rest`). Worktree: `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`, branch `integrate/sc-mini`. HEAD at start: `07d8d02`.

纯测试批：未改任何生产代码（`templates/**` 或非 `_test.go` 的 Go 文件）。唯一改动是扩展
`internal/render/v2/pipeline_frontend_realtemplate_test.go`。

## 1. 结论先行

R54（`e17cf7b`）只在 `ps:blocks` / `ps:compose` 两条分支上建立了真模板轴 gate，其 §7 登记
了「真模板其余分支（stats/breakdowns/derive/列地址 cell）仍未在真模板轴上 gate」这一缺口。
本批把该缺口补齐：新增 4 个真模板轴 gate，覆盖 **两个** 真 target（`vue.v2` + `vue-cap.v2`），
四条分支全部**可达**且**承重**（逐 gate 语义突变均变红，且不影响其它 gate）。

四条分支**均可达**，没有不可达分支 —— 触发所需的 fixture 数据（wire 上报区形状、IR 的
`Derives`、`address` 列）在既有 fixture 上**不存在**，但补充它们是补 fixture 数据、
不是自造合成模板（与 R54 补 `Blocks`/compose 列同性质）。真实 `.jet` 文件本身未动。

## 2. 阶段 0 —— 真模板分支定位（`文件:行号` @ HEAD `07d8d02`）

真实模板（本包目录 `internal/render/v2` 上溯三层即 repo 根）：

### 2.1 stats（S4-B 统计区）

| 目标 | 脚本分支 | 模板标记 | import |
|---|---|---|---|
| `templates/vue.v2/overlays/list.vue.jet` | `:112-137` | `:213-220` | `:4` |
| `templates/vue-cap.v2/overlays/list.vue.jet` | `:70-97` | `:165-172` | `:6` |

- 触发条件：页面 context 的 `.Stats` 非空，来源 = wire 的 `/customers` 列表视图
  `ViewShape.Stats *wire.StatsShape`（`context_frontend.go:610-616`，`wireViewByID`）。
- 产出字面量（`list.vue.jet:116-120`）：`const statCells = [` + 每 cell
  `  { range: '{{ .Range }}', metric: '{{ .Metric }}', jsonPath: '{{ .JSONPath }}', label: '{{ jsStr(.Label) }}', unit: '{{ jsStr(.Unit) }}' },`
  ，及模板标记 `<div class="stat-bar">`。

### 2.2 breakdowns（S4-B 分组区）

| 目标 | 脚本分支 | 模板标记 |
|---|---|---|
| `templates/vue.v2/overlays/list.vue.jet` | `:138-181` | `:242-247` |
| `templates/vue-cap.v2/overlays/list.vue.jet` | `:98-141` | `:190-195` |

- 触发条件：`.Breakdowns` 非空，来源 = wire 视图 `ViewShape.Breakdowns []*wire.BreakdownShape`
  （`context_frontend.go:617-622`）。
- 产出字面量：每区 `const bd_{{ .Shape.Name }}_label = '{{ jsStr(.Shape.Label) }}'`
  （`:147`）、`const bd_{{ .Shape.Name }}_ranges = [`（`:148`）、
  `const bd_{{ .Shape.Name }}_declaredRows = [ → { key: '{{ .Key }}', label: '{{ jsStr(.Label) }}' }`
  （`:153-157`），及模板标记 `<div class="bd-section">`。

### 2.3 derive（文档流派发按钮）

| 目标 | `runDerive` 定义 | 按钮 | import |
|---|---|---|---|
| `templates/vue.v2/overlays/form.vue.jet` | `:82-88` | `:125-127` | `:4` |
| `templates/vue-cap.v2/overlays/form.vue.jet` | `:74-80` | `:116-118` | `:4` |

- 触发条件：form 页面 context 的 `.Derives` 非空，来源 = `tir2.Page.Derives []tir2.DeriveAction`
  （`context_frontend.go:662`）。
- 产出字面量：`async function runDerive(action: string) {` + `await derive{{ .Entity }}(Number(id.value), action)`
  ，及按钮 `<t-button v-if="isEdit" variant="outline" @click="runDerive('{{ .Action }}')">{{ .Action }}</t-button>`。
- 注：`templates/vue-cap.v2/target.v2.yaml:22-24` 声明「derive lowering 未 landed，故本 target 不渲染」，
  但 `vue-cap.v2/overlays/form.vue.jet` **实际带有**该分支（真实文件里的真实代码）。
  本 gate 通过直接设置 IR `Derives` 触达该分支，证明的是**该真实模板分支**承重。

### 2.4 地址列 `cell:`（address 列六子键拼接）

| 目标 | 行 |
|---|---|
| `templates/vue.v2/overlays/list.vue.jet` | `:23` |
| `templates/vue-cap.v2/overlays/list.vue.jet` | `:19` |

- 触发条件：某列 `.Type == "address"`（`context_frontend.go:582-587` 的类型覆盖通过
  `target.v2.yaml` 的 `language.types.address`，两 target 均声明）。
- 产出字面量：
  `{{ if .Type == "address" }}, cell: (_h: unknown, { row }: { row: Record<string, unknown> }) => [row.{{ .Name }}_line1, row.{{ .Name }}_line2, row.{{ .Name }}_city, row.{{ .Name }}_region, row.{{ .Name }}_country, row.{{ .Name }}_postal_code].filter(Boolean).join(', '){{ end }}`
  —— 即 address 六子键与 `formPayloadKeys` 的 address 载荷形状一致。

### 2.5 既有 fixture 可达性判定

`fixtureWire()` 只带 `/customers/create` 表单视图（无 `/customers` 列表视图）⇒ **stats/breakdowns
在既有 fixture 下不可达**；`fixtureFrontend()` 的 list 页无 `Derives`、无 address 列 ⇒
**derive/地址列在既有 fixture 下不可达**。

补充（补 fixture 数据，非改生产代码、非自造合成模板）：
- `reportingWire()`（测试内 helper）：`fixtureWire()` + 一个 `/customers` 列表视图，携带
  1 个 `StatsShape` 与 1 个 `BreakdownShape`。
- derive：向 form 页（`Pages[1]`/`Pages[2]`）设 `Derives = []tir2.DeriveAction{{Action:"convert"}}`。
- 地址列：向 list 页 `Pages[0].Columns` 追加 `{Name:"addr", Label:"地址", Type:"address"}`。

## 3. 交付物（代码）

文件：`internal/render/v2/pipeline_frontend_realtemplate_test.go`（扩展，未新建文件）

- `reportingWire()` (`:130`) — 列表视图 + 统计/分组区 wire 形状
- `renderRealList()` (`:151`) / `renderRealForm()` (`:173`) — 穿真实 target 目录渲染并读回
- `TestRenderRealTemplateListStats` (`:200`) — stats，覆盖两 target
- `TestRenderRealTemplateListBreakdowns` (`:228`) — breakdowns，覆盖两 target
- `TestRenderRealTemplateFormDerive` (`:264`) — derive，覆盖两 target
- `TestRenderRealTemplateAddressColumnCell` (`:292`) — 地址列 cell，覆盖两 target

复用既有 helper（未自造）：`loadFrontendFixture`（`pipeline_frontend_test.go:192`）、
`fixtureFrontend()`（`:105`）、`fixtureFrontendBackend()`（`:143`）、`fixtureWire()`（`:158`）、
`realTemplateDir()`/`realFrontendTargets`（R54 建立）。断言均为**具体产物字面量**，
非「不 panic / 不报错」。

## 4. 逐 gate 承重证明（语义突变）

突变均为**可解析**的布尔替换（`{{ if X }}` → `{{ if false }}`），
**未**使用 `{{/* */}}` 注释（R54 实测该 `.jet` 引擎不接受 `{{/* */}}`，会造成解析错）。
每个 gate 的突变**同时**施加于 `vue.v2` 与 `vue-cap.v2` 两文件对应行；运行
`TestRenderRealTemplate*` 全部（含 R54 的 blocks/compose）。

### 4.0 基线 sha256（突变前 = 恢复后一致，已核对）

```
601c234da571dab3ba06f9c56e281d5fbf6fe7c7aadbd8d013c818fde0334af3  templates/vue.v2/overlays/list.vue.jet
45a2d2ebecc37502009bd6a6119b32b5cadf740df3b297c21ab7013208a2abef  templates/vue.v2/overlays/form.vue.jet
f4962f510b1b118062ece1c17524f68e41c7c5800aaaf0773901a6da5aaebaa2  templates/vue-cap.v2/overlays/list.vue.jet
4892615326a410369a1f388a224e3b751c842c8cc79b3c44197ade46c098a960  templates/vue-cap.v2/overlays/form.vue.jet
```

（与 R54 §4.0 记录的基线一致；每轮突变后 `git checkout -- templates/` 还原并重新 sha256 核对，
`git status --porcelain -- templates/` 为空。）

### 4.1 stats — `list.vue.jet` `.Stats` 分支 → `false`

- 突变：两文件 stats 脚本块条件 `{{- if .Stats }}` → `{{- if false }}`
  （`vue.v2/overlays/list.vue.jet:112`、`vue-cap.v2/overlays/list.vue.jet:70`）。
- 变红 gate：`TestRenderRealTemplateListStats`（两 target 子测试均红）。
  verbatim：
  ```
  pipeline_frontend_realtemplate_test.go:207: real vue.v2 list.vue.jet must render the stats cell declared on the wire; want "  { range: 'this_month', metric: 'ticket_count', jsonPath: '.this_month.ticket_count', label: '本月工单', unit: '件' },"
  pipeline_frontend_realtemplate_test.go:207: real vue-cap.v2 list.vue.jet must render the stats cell declared on the wire; want ...
  ```
- 隔离性：同轮 `-run TestRenderRealTemplate` 下 blocks/compose/breakdowns/derive/地址列**全绿**。
- 还原：`git checkout -- templates/` → `601c234d…` / `f4962f51…` 一致。

### 4.2 breakdowns — `list.vue.jet` `.Breakdowns` 分支 → `false`

- 突变：`{{- if .Breakdowns }}` → `{{- if false }}`
  （`vue.v2/overlays/list.vue.jet:138`、`vue-cap.v2/overlays/list.vue.jet:98`）。
- 变红 gate：`TestRenderRealTemplateListBreakdowns`（两 target 子测试均红）。
  ```
  pipeline_frontend_realtemplate_test.go:234: real vue.v2 list.vue.jet must render the breakdown region label; got:
  pipeline_frontend_realtemplate_test.go:234: real vue-cap.v2 list.vue.jet must render the breakdown region label; got:
  ```
- 隔离性：同轮 stats/blocks/compose/derive/地址列**全绿**。
- 还原：→ `601c234d…` / `f4962f51…` 一致。

### 4.3 derive — `form.vue.jet` `.Derives` 分支 → `false`

- 突变：`{{- if .Derives }}` → `{{- if false }}`（runDerive 定义块）
  （`vue.v2/overlays/form.vue.jet:82`、`vue-cap.v2/overlays/form.vue.jet:74`）。
- 变红 gate：`TestRenderRealTemplateFormDerive`（两 target 子测试均红）。
  ```
  pipeline_frontend_realtemplate_test.go:274: real vue.v2 form.vue.jet must define runDerive against the entity's derive caller; got:
  pipeline_frontend_realtemplate_test.go:274: real vue-cap.v2 form.vue.jet must define runDerive against the entity's derive caller; got:
  ```
- 隔离性：同轮 stats/breakdowns/blocks/compose/地址列**全绿**。
- 还原：→ `45a2d2eb…` / `48926153…` 一致。

### 4.4 地址列 cell — `list.vue.jet` `{{ if .Type == "address" }}` → `false`

- 突变：`{{ if .Type == "address" }}` → `{{ if false }}`
  （`vue.v2/overlays/list.vue.jet:23`、`vue-cap.v2/overlays/list.vue.jet:19`）。
- 变红 gate：`TestRenderRealTemplateAddressColumnCell`（两 target 子测试均红）。
  ```
  pipeline_frontend_realtemplate_test.go:302: real vue.v2 list.vue.jet must render an address column through its six-subkey cell function; want "cell: (_h: unknown, { row }: { row: Record<string, unknown> }) => [row.addr_line1, ...].filter(Boolean).join(', ')"; got:
  pipeline_frontend_realtemplate_test.go:302: real vue-cap.v2 list.vue.jet must render an address column through its six-subkey cell function; want ...
  ```
- 隔离性：同轮 stats/breakdowns/derive/blocks/compose**全绿**。
- 还原：→ `601c234d…` / `f4962f51…` 一致（四模板最终 sha256 见 §4.0）。

## 5. 全仓口径

```
$ SCC_CACHE=/tmp/scc-regress/r55-realtemplate-rest regress.sh test ./...
  PASS  ./... (20 packages ok, 0 FAIL)
```

测试文件格式化：`gofmt -l` 对改动文件无输出。

## 6. 边界声明（⛔ 不外推）

- 本批覆盖：真模板轴上 **stats / breakdowns / derive / 地址列 cell** 四条分支，
  两个真 target 均覆盖。加上 R54 的 blocks/compose，真模板轴上共 6 条分支已 gate。
- **未覆盖**（超出本批范围，不得外推）：真模板 `list.vue.jet` 的其它分支
  （`HasSelection` 选择态、`CollectionActions`、`RowCommands`、`RowDeleteDisabled`/
  `RowUpdateDisabled` 行级前置门、`Emphasis` 视觉强调、`HasSearch` 等）与
  `form.vue.jet` 的 `Lifecycle`/`Reference`/`Blocks`(R54 已覆盖) 等分支，均仍**未**在
  真模板轴 gate。本批结论**仅**限于上述 4 条分支。
- **不可达分支**：无。四条分支均通过补 fixture 数据（wire 上报区 / IR `Derives` / address 列）可达。
- **derive（vue-cap）语义说明**：`vue-cap.v2/target.v2.yaml` 声明 derive lowering 未 landed，
  生产管线当前不会为该 target 填 `Derives`；本 gate 直接设置 IR 触达该真实模板分支。
  这是「模板分支是否承重」的证明，**不**代表生产链路会产出 derive 按钮。
- **本事证明的强度**：突变证明真模板对应行**承重**（改动即红）；不证明分支在**生产** fixture 下
  必然被触发（生产触发依赖 wire/lowering，是另一条轴）。

## 7. 锚点

- 仓库根：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- 起始 HEAD：`07d8d02`（`docs(R54): record the real-template gate (§76) and close §3 #11`）
- 交付提交：`d2a4583` — `test(render): gate remaining real-template branches (stats/breakdowns/derive/address cell)`
  （路径限定：`internal/render/v2/pipeline_frontend_realtemplate_test.go` + 本报告；未含 `internal/conformance/targetlayer.go`）
- 报告：`docs/planning/integrate-sc-mini/reports/R55-realtemplate-rest.md`（本文件）
- 模板基线 sha256：见 §4.0（R54 记录值一致）
- ⚠️ 兄弟会话在途文件 `internal/conformance/targetlayer.go`（`M` 状态）全程未触碰、未提交。
