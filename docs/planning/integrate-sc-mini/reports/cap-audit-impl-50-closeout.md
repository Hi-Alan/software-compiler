# 能力审计 · impl-50 closeout（search 前端 action kind + vue client caller）

- **日期**：2026-10-20
- **批次**：波次 8 / impl-50（M 面 — 生产力）
- **依据**：`docs/planning/integrate-sc-mini/reports/cap-audit-impl-44-closeout.md` §4 R1
  （前端拒绝 6 个 search action kind，且**不得**静默塞进 `restActionKinds`）；
  `spec/03-patterns.md:302`（`actions` 闭集含 6 个 search 动词）；
  `internal/pattern/search.go:152`（search endpoint 的 action 名）；
  `conformance/level-2/crud-search/`
- **范围**：v2 前端的 action kind 闭集、`frontAction`/`frontActions` 派生、api client 与
  list 页挂载点、vue / vue-cap 两个模板；以及 L4 的 search 路由派生（见 §2.1，非改不可）。
  未 regen 任何 golden，未改 `target.yaml`，未开新诊断号，未 commit，未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `context_frontend_action.go:121` `frontActionKinds` | 只有 transition / command / export | search 动词既不在挂载集也不在 rest 集 ⇒ 渲染硬失败 |
| `frontActions` | 未知 kind 直接报错 | 带前端的 `crud-search` compile 绿不了 |
| `projection/wire/actions.go` `actionRoute` | 没有 search 分支 | 6 个 search 动作的 Method/Path 落到兜底：**全部 `GET /invoices`**（资源基址），而非后端实际服务的 `invoices/search...` |
| vue-cap `api.ts.jet` | 不读 `.Actions` | cap 壳没有任何 action caller 的挂载点 |
| vue-cap `list.vue.jet:41` | 恒调 `list{{ .Entity }}(buildQuery())` | 有 search 端点时仍读 CRUD 列表路由 |

复现（改动前）：

```
$ go build -o /tmp/scc ./cmd/scc
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out --backend laravel --frontend vue-cap
compile failed: v2 vue-cap render: entity Invoice: action create_saved_view declares kind
"create_saved_view", which is outside the action kind closed set the frontend mounts
```

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| kind 闭集拆分 | `internal/render/v2/context_frontend_action.go:149-165` | 新增 `searchActionKinds`（6 动词），与 `restActionKinds` **并列而不合并**；`frontActions`（`:489`）对 search kind 走**挂载**分支（`frontActionKinds ∪ searchActionKinds` 才挂载，rest 集仍只 `continue`） |
| caller 命名 | 同上 `searchActionPrefixes` | `searchInvoice` / `listSavedViewsInvoice` / `createSavedViewInvoice` / `updateSavedViewInvoice` / `deleteSavedViewInvoice` / `runSavedViewInvoice`；与后端 `action_methods` 派生的 handler 名同形 |
| call 形状 | `FrontActionView.QueryParams`（新字段） | `search_list` 是**列表读**：信封（keywords/filters/分页）走 query params；create/update/run 带 body；update/delete/run 由路径 `:id` 段派生 `RowAddressed` |
| API 上下文 | `context_frontend.go` `FrontendAPIContext.SearchActions` | 从 `Actions` 里**筛选**同一批 face（`frontSearchActions`），不二次派生 ⇒ 通用 action 循环与 search 段不可能漂移 |
| 页面上下文 | `context_frontend.go` `FrontendPageContext.SearchAction` | 取 `search_list` 一张 face；list 页据此把请求指向 search 路由 |
| vue-cap api client | `templates/vue-cap/overlays/api.ts.jet` | `{{ range .SearchActions }}`，四种 call 形状（query / row+body / row / body / 无参）；saved-view 五动词**导出 caller**但后端仍 501（见 §4 R2），注释就地说明 |
| vue-cap list 页 | `templates/vue-cap/overlays/list.vue.jet:6,41-50` | 有 `SearchAction` 时 import 并调用 search caller，**同一个** `buildQuery()`；`list{{ .Entity }}` 不再作为第二条读 |
| vue 模板 | `templates/vue/overlays/api.ts.jet` | 通用 `.Actions` 循环新增 `.QueryParams` 分支（`search_list` 带 params），其余分支不变 |
| 单测 | `context_frontend_action_test.go` | `TestSearchActionKindsAreMountedAndSeparateFromRest`（集合互斥，防"冒充已挂载"回归）· `TestFrontActionsMountSearchCallers`（6 张 face 逐字段）· `TestRenderFrontendMountsSearchSurface`（两个真实 target 的 api client + vue-cap list 页，含"未解析 `:id`"负例） |
| L4 单测 | `internal/projection/wire/actions_test.go` | `TestAttachActionsSearchRoutes`（6 条路由）· `TestAttachActionsSearchWithoutSearchEndpoint`（缺 search endpoint ⇒ 6 条 WIRE-001 且不产 face） |

### 2.1 为什么动了 L4 的 `actionRoute`（范围外但非改不可）

任务要求"Method/Path 取自 wire"。实测 wire 里 6 个 search 动作全是 `GET /invoices`
（`actionRoute` 无 search 分支，落兜底），而后端 `routes/scc_api.php` 发的是
`invoices/search`、`invoices/search/saved-views[/{viewId}][/run]`。
若照 wire 出 caller，客户端会打 CRUD 列表路由——**两端都能编译**，正是本架构用 L4
消除的那类静默分歧。因此按"一份真值"的原则修派生端，而不是在渲染端二次拼路径：

- `searchActionVerbs`（wire 侧闭集）+ `searchActionBase(ec)`：从 CapIR 的 endpoint
  取 pattern 自己的路由（`invoices/search` → `/invoices/search`）；
- 6 个 kind 各给 method/path；保存视图子路径与后端路由表同一拼法；
- 缺 search endpoint 时**不猜基址**：发 `WIRE-001` 并跳过该 face（诊断在案，不是静默丢）。

影响面：全仓只有 `conformance/level-2/crud-search` 带 search 动作，且该 case 不产
backend/frontend golden（`expected/` 只有 `capability.ir.yaml`）⇒ **无 golden 变更**。
`ActionGates` 里 search 条目的 `Path` 随之变真；模板只对 `kind == "command"` 发路由，
search 不是 command，产物不变。

## 3. 验证

```
# 1) 任务指定
$ GOFLAGS=-mod=mod GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off \
  go test ./internal/render/v2/... -run Front -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2

# 2) 新增用例
$ go test ./internal/render/v2/ -run 'SearchActionKinds|MountSearch|MountsSearchSurface' -v -count=1
--- PASS: TestSearchActionKindsAreMountedAndSeparateFromRest
--- PASS: TestFrontActionsMountSearchCallers
--- PASS: TestRenderFrontendMountsSearchSurface (vue-tdesign / vue-cap / vue-cap list page)
$ go test ./internal/projection/wire/ -run AttachActions -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/projection/wire

# 3) 实跑（任务要求的那条）
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out-cs2 \
    --backend laravel --frontend vue-cap
compiled … exit=0
  endpoints: 2 · pages: 3 · pending: 3
# 4) 同输入换 vue-tdesign（模板同步改过，一并核验）
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out-cs3 \
    --backend laravel --frontend vue-tdesign   ⇒ exit=0

# 5) 受影响包
$ go test ./internal/render/... ./internal/projection/... ./internal/compile/... -count=1
ok ×5

# 6) 全仓
$ go test ./... -count=1
仅 TestAnalyticsArtifactRunnerPassesItsOwnGoldens 失败（CONF-RPT-02 median 的
COALESCE 已从编译器移除、golden 未 regen），与 impl-44 closeout §3 记录的同一处。
```

生成物抽查（`/tmp/out-cs2`）：

- `frontend/src/api/invoices.ts`：`searchInvoice(params)` → `GET /api/invoices/search`；
  五个 saved-view caller 分别打 `/api/invoices/search/saved-views[/${id}][/run]`，
  无残留 `:id` 字面量。
- `frontend/src/views/InvoiceList.vue`：`import { searchInvoice, removeInvoice }`，
  `const res = await searchInvoice(buildQuery())`；`listInvoice` 不再出现在页面里。
- `backend/routes/scc_api.php`（未改）：`Route::get('invoices/search', …)` 等 6 条，
  与客户端 caller 一一对应。

**反证（falsification）**：把 `list.vue.jet` 的 `{{- if .SearchAction }}` 临时改成
`{{- if false }}` 后 `TestRenderFrontendMountsSearchSurface` 立刻 RED（页面回落到
`listQuote`），改回即 green ⇒ 该断言确实压在真实模板上，不是自洽的 fixture。

## 4. 残余（记录在案，不隐藏）

| # | 残余 | 归属 |
|---|------|------|
| R1 | **vue-tdesign 的 list 页**仍读 `list{{ .Entity }}`；它的 api client 已导出 `search{{ .Entity }}`（通用 `.Actions` 循环），但页面没改指向。cap 壳是任务要求的挂载点，普通 target 的页面改写未做——不是缺陷，是未派 | 若要求两 target 页面一致，另派 |
| R2 | saved-view 五端点仍是 **501**：缺 `saved_views` 表与 subject scope。caller 已导出（任务允许 stub），运行时命中 501 | impl-53 |
| R3 | **未跑 TS 类型检查**：仓库无 `node_modules`/`tsc`，本机离线，装依赖会拉网。因此"可编译"是结构性核验（caller 形状合法、路径参数全部解析、import 与调用同名、`noUnusedLocals:false`），不是 `vue-tsc` 结论 | 有前端工具链的环境可补一次 |
| R4 | `frontend_ir` 的 `search_fields` 与 `search_list` 的过滤算子（`filter_operators`）仍未投影到客户端信封；list 页只发 `keywords` + 分页 | search pattern 的既有缺口，非本批引入 |

## 5. 自评

- 没有把 search 动词塞进 `restActionKinds`：两者**并列**，且 `TestSearchActionKindsAreMountedAndSeparateFromRest` 把"互斥"钉成回归条件。
- "Method/Path 取自 wire"是**先让 wire 说真话**才成立的：改的是派生端一处，渲染端一行路径都没拼。
- 未 regen 无关 golden、未 commit、未写 memory。
- 改动面：wire 1 文件（+helper/+6 case）· 渲染 3 文件（闭集/上下文/页面字段）· 模板 3 文件 · 测试 2 文件；`context_frontend.go` 的尾部空行等既有 gofmt 差异未顺手改。
