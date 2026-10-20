# 能力审计 · impl-55 closeout（vue list 页读 `SearchAction`）

- **日期**：2026-10-20
- **批次**：波次 9 / impl-55（M 面 — 生产力）
- **依据**：wave9 任务表；impl-50 closeout §4 R1（vue-tdesign list 页仍读 `list{{ .Entity }}`）
- **范围**：`templates/vue/overlays/list.vue.jet` + 一处渲染单测。未改 `context_frontend.go`（见 §1），
  未改 cel_types，未动 golden，未 commit，未写 memory

## 1. `SearchAction` 的赋值路径（任务步骤 1）

`FrontendPageContext.SearchAction` 由 `buildListPageContext` 赋值
（`internal/render/v2/context_frontend.go:1158-1164`），该函数是**两个前端 target 共用**的页面上下文构造器
（`vue` / `vue-cap` 只差 overlays），不是 cap 专属分支。因此 vue target 早已拿到同一份
`search_list` face；缺的只是模板侧的挂载点。**无需补赋值**，本次只改模板与测试。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| import 指向 | `templates/vue/overlays/list.vue.jet:14` | 有 `SearchAction` 时 import `{{ .SearchAction.Function }}`，否则仍 `list{{ .Entity }}`——与 cap 同形 |
| `buildQuery()` | 同上 `:40-58` | 仅在 `SearchAction` 存在时发射：分页信封（`{{ .Pager.SizeKey }}` + 目标声明了 `page_key` 时 `page: 1`）+ 非空 `keywords` + （声明 filter 时）`Object.assign(params, filterQuery())` |
| `load()` | 同上 `:62-73` | `SearchAction` 存在时 `await {{ .SearchAction.Function }}(buildQuery())`；否则走原有分支，字节不变 |
| 单测 | `internal/render/v2/context_frontend_action_test.go` `TestRenderFrontendMountsSearchSurface` | 把原 cap-only 的 list 页子测扩成 `vue-tdesign` / `vue-cap` 两例，各按自己的解包形状断言：调用 search caller、import 同名 caller、页面不再出现 `await listQuote(`、`buildQuery` 存在且带 `keywords` |

`list{{ .Entity }}` 不再作为第二条读：一个页面只有一个 builder、一次请求，与 cap 的同一原则。

非 search 宿主的产物**逐字未变**（`conformance/level-2/lifecycle` 渲染结果仍是
`await listProcurementOrder({ search: ..., per_page: 20 })`，无 `buildQuery`）。

## 3. 验证

```
# 1) 新增/扩展用例
$ GOFLAGS=-mod=mod GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off \
  go test ./internal/render/v2/ -run 'SearchActionKinds|MountSearch|MountsSearchSurface' -v -count=1
--- PASS: TestSearchActionKindsAreMountedAndSeparateFromRest
--- PASS: TestFrontActionsMountSearchCallers
--- PASS: TestRenderFrontendMountsSearchSurface
    --- PASS: .../vue-tdesign
    --- PASS: .../vue-cap
    --- PASS: .../vue-tdesign_list_page_reads_the_search_route
    --- PASS: .../vue-cap_list_page_reads_the_search_route

# 2) 任务指定实跑
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out-after --backend laravel --frontend vue-tdesign
compiled … exit=0 · endpoints 2 · pages 3 · pending 3
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out-after-gin --backend gin --frontend vue-tdesign   ⇒ exit=0
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out-after-cap --backend laravel --frontend vue-cap  ⇒ exit=0

# 3) 受影响包
$ go test ./internal/render/... -count=1
ok  internal/render  0.4s
ok  internal/render/v2  1.3s
```

生成物抽查（`/tmp/out-after`）：

- `frontend/src/views/InvoiceList.vue`：`import { searchInvoice, removeInvoice }`；
  `function buildQuery(): Record<string, unknown> { const params = { per_page: 20 }; if (keyword…) params.keywords = … }`；
  `const { data } = await searchInvoice(buildQuery())`；`listInvoice` 不再出现。
- `frontend/src/api/invoices.ts`（未改）：`searchInvoice(params)` → `GET /api/invoices/search`。

**反证（falsification）**：把 vue 模板的 `{{- if .SearchAction }}` 临时改成 `{{- if false }}`，
`TestRenderFrontendMountsSearchSurface/vue-tdesign_list_page_reads_the_search_route` 立刻 RED
（页面回落到 `listQuote`），改回即 green ⇒ 断言压在真实模板上。

## 4. 残余（记录在案，不隐藏）

| # | 残余 | 归属 |
|---|------|------|
| R1 | **关键字键名跨层不一致**：两个前端 target 的 search 页都发 `keywords`，而三个后端模板（`laravel` / `laravel-cap` / `gin`）都读 `query('search')`。即 cap 与 vue 的 search 页当前**编译通过但关键字不过滤**。本次按任务要求与 cap 对齐（`keywords`），**没有**顺手改后端或 cap——那是"一份真值"缺席的跨层决策，需要先裁定键名归 wire 还是归 target | 待裁（跨 target） |
| R2 | filter 信封只做"声明了就并入"的透传：search 路径下的 `filter[]` 键名与后端 C2 的 `filterable` 映射尚未对账 | impl-56 |
| R3 | vue 页无分页 UI（无 `total`/页码状态），所以"分页一致"是**信封级**：只发目标声明的 size（vue target 未声明 `page_key`，故不发页码）。cap 页才有页码与分页控件 | 记录在案 |
| R4 | 未跑 TS 类型检查（仓库无 `node_modules`/`tsc`，离线）。"可编译"是结构性核验：`buildQuery` 返回 `Record<string, unknown>`、caller 形参同型、`keyword` 在 builder 之前声明 | 同 impl-50 §4 R3 |

## 5. 自评

- 先把"赋值是否存在"查清再动手：`SearchAction` 在共用构造器里，**不是** cap 分支，所以没有为了对称去补一段只对 cap 生效的代码。
- 非 search 页面逐字不变——把新行为整段关在 `{{- if .SearchAction }}` 内，是这次"不扩散"的关键。
- 发现并记录 R1 而不是默默沿用：沿用一个已知的跨层键名分歧会让 vue 页复制 cap 页的隐性失效；本批的授权边界（"对齐 cap"）不足以单方面改后端契约。
- 改动面：模板 1 文件 · 测试 1 文件；无 golden 变更。
