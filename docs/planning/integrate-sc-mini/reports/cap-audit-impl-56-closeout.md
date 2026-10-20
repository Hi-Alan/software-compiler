# 能力审计 · impl-56 closeout（search 宿主的 filter 信封）

- **日期**：2026-10-20
- **批次**：波次 9 / impl-56（M 面 — 生产力）
- **依据**：impl-50 closeout §4 R4（`filter_operators` 未投影到客户端信封）；impl-55 closeout §4 R1
  （`keywords` / `search` 键名跨层不一致）、§4 R2（filter 信封→impl-56）；
  `templates/laravel/overlays/methods/search_list.php.jet`（C1 `search` / C2 `filter[logical]`）；
  `conformance/level-2/crud-search/`
- **范围**：`templates/vue/overlays/list.vue.jet`、`templates/vue-cap/overlays/list.vue.jet`、
  两处上下文注释、一个渲染单测（扩展 + 新增）。**未改** `context_frontend.go`（见 §1）、
  未开新诊断号、未 regen golden、未 commit、未写 memory

## 1. 缺口事实（改动前）

### 1.1 filter 区域本已投影，缺的是「一份信封」的键名

| 事实 | 位置 | 改动前 |
|------|------|--------|
| 编译器有 Filters 投影 | `context_frontend.go:1259-1278` | `view.Filters` → `ctx.Filters` / `FilterShapes` / `FilterQueryKey`，与 target 无关 |
| 两个 list 模板都并入 bar | `vue/…/list.vue.jet:51-56`、`vue-cap/…/list.vue.jet:29-34` | search 路径的 `buildQuery()` 已 `Object.assign(params, filterQuery())` |
| 参数名取 wire | `wire/blocks.go:140`（`filterQueryKey = "filter"`） | 页面发 `filter[logical]=value`，与后端 C2 `$request->query('filter')` 同名 |
| **keyword 键名** | 两个模板的 `buildQuery()` | 发 **`params.keywords`**；wire `listSource` 声明的是 **`search`**（`wire.go:386-388`），laravel `list.php.jet:11` 与 `search_list.php.jet:12` 都读 `query('search')` |

因此「search 页是否带 filter」不是缺口；真正的缺口是**同一个信封里 keyword 用了未声明的键**：
search 宿主页编译通过，但关键字在运行时**不过滤**。`shared/acceptance/CompilerDialect.php:171`
把 spec 的 `keywords` 改写成 `search` 再发请求，正好把这条链路错误挡在验收之外——这也是它一直没被发现的原因。

### 1.2 复现（改动前）

改动前，用 `crud-search` 输入 + 一份声明 `filter-bar` 的 presentation 实编译，产物里同时出现：

```ts
if (keyword.value.trim()) {
  params.keywords = keyword.value.trim()   // 无端点声明此键
}
Object.assign(params, filterQuery())        // filter 键正确
```

后端 `InvoiceController` 的 `index()` / `search()` 都只读 `query('search')`。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| keyword 键对齐 | `templates/vue/overlays/list.vue.jet:46-55`、`templates/vue-cap/overlays/list.vue.jet:24-33` | `params.keywords` → `params.search`；注释写明「键是 wire 的 `search`，不是 spec 的 `keywords`」 |
| 上下文注释 | `context_frontend_action.go:75,239` | 信封描述由 `keywords` 改为 `search`（`QueryParams` 的语义不变） |
| 单测（扩展） | `context_frontend_action_test.go` `TestRenderFrontendMountsSearchSurface` | 断言改为 `params.search`，并**反向**断言页面不含 `params.keywords` |
| 单测（新增） | 同文件 `TestRenderFrontendSearchHostCarriesFilterEnvelope` | 同时具备 `SearchAction` + wire `Filters` + 页面 layout 的宿主，两个真实 target 各断言：search caller 收 `buildQuery()`、`Object.assign(params, filterQuery())`、`params.search`、wire 的 `queryKey: 'filter'`、wire 的字段闭集（含 enum `values`）、目标 pager 信封、无 `params.keywords`、无第二条 `list{{ .Entity }}` 读 |

**没有改 `context_frontend.go`**：§1.1 的三行事实表明 Filters 投影早已存在且与 search 无关；
为 search 另造一份投影会变成第二处「哪些字段可过滤」的定义（DRY / 一份真值冲突）。

## 3. 验证

```
# 1) 任务指定
$ GOFLAGS=-mod=mod GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off \
  go test ./internal/render/v2/... -count=1
ok  github.com/Alan/SoftwareCompiler/internal/render/v2  0.962s

# 2) 新增/扩展用例
$ go test ./internal/render/v2/ -run 'SearchHostCarriesFilterEnvelope|MountsSearchSurface' -count=1 -v
--- PASS: TestRenderFrontendMountsSearchSurface (4 子例)
--- PASS: TestRenderFrontendSearchHostCarriesFilterEnvelope
    --- PASS: .../vue-tdesign
    --- PASS: .../vue-cap

# 3) 受影响包
$ go test ./internal/render/... ./internal/projection/... ./internal/compile/... -count=1
ok ×5

# 4) conformance 基线不动
$ /tmp/scc56 compile conformance/level-2/crud-search/input -o /tmp/out56-cap  --backend laravel --frontend vue-cap      ⇒ exit=0
$ /tmp/scc56 compile conformance/level-2/crud-search/input -o /tmp/out56-vue  --backend laravel --frontend vue-tdesign  ⇒ exit=0
```

### 3.1 端到端证据（search 宿主 + filter 区域）

`crud-search` 语料自身没有 presentation；另取它的 `business.ir.yaml`，加一份只声明 filter 区域的
presentation（`layout.blocks[0].kind = filter-bar`），编译两个前端：

```
$ /tmp/scc56 compile /tmp/in56 -o /tmp/out56-fcap --backend laravel --frontend vue-cap      ⇒ exit=0
$ /tmp/scc56 compile /tmp/in56 -o /tmp/out56-fvue --backend laravel --frontend vue-tdesign  ⇒ exit=0
```

产物抽查（`/tmp/out56-fcap/frontend/src/views/InvoiceList.vue`）：

```ts
function buildQuery(): Record<string, unknown> {
  const params = { per_page: pageSize.value, page: page.value }
  if (keyword.value.trim()) { params.search = keyword.value.trim() }
  Object.assign(params, filterQuery())          // ← bar 并入同一次读
  return params
}
const filterShapes = [
  { blockId: 'filters', queryKey: 'filter', source: 'list', fields: [
    { name: 'amount', label: '金额', type: 'string' },
    { name: 'number', label: '发票号', type: 'string' },
  ] },
]
const res = await searchInvoice(buildQuery())
```

后端同一编译产物的 `InvoiceController`（`search()` 与 `index()` 同形）：

```php
$keywords = trim((string) $request->query('search', ''));
$filterable = ['amount' => 'amount', 'created_at' => 'created_at', 'number' => 'number', 'updated_at' => 'updated_at'];
foreach ((array) $request->query('filter', []) as $key => $value) { ... }
```

- bar 的字段集 = wire 的 `FilterKeys`（本语料为 `amount` / `number`），是后端 `$filterable`
  **白名单的子集**：bar 不可能发出后端不接受的键。
- 键名三处一致：前端 `filter` / `search`，wire `query_key: filter` + `QueryKeys` 含 `search`，
  后端 C1/C2 读同名键。

**反证（falsification）**：把 `vue-cap/overlays/list.vue.jet` 的
`Object.assign(params, filterQuery())` 临时删除，`TestRenderFrontendSearchHostCarriesFilterEnvelope`
立即 RED（cap 子例失败），恢复即 green ⇒ 该断言压在真实模板的合并点上，不是自洽 fixture。

## 4. 残余（记录在案，不隐藏）

| # | 残余 | 归属 |
|---|------|------|
| R1 | **字段闭集是子集而非等集**：前端 bar 的字段 = DP `FilterKeys`（本语料在显式 query intents 下等于 search 键），后端 `$filterable` = 读形全部非计算键（含 `created_at` / `updated_at`）。方向安全（前端发不出后端不认的键），但后端接受的部分键在 bar 上不可选 | L3 是否扩 `filterable` 的裁定，非本批 |
| R2 | **算子仍未投影**：search pattern 声明 `filter_operators: [eq, neq]`，前端只发值（隐含 eq），后端 C2 只实现 eq / `in`（逗号）。`neq` 在当前信封里无法表达；本次未发明算子语法 | 需先裁定 `filter` 的算子承载形（impl-50 §4 R4 的剩余部分） |
| R3 | filter shape 的 `source` 仍写 `"list"`，而 search 宿主页的读走 search 路由。该字段是契约元数据，两个模板都不消费；它描述的是「bar 的值随 host 的列表读走」，在 search 宿主上语义仍成立但与路由名不同形 | 记录在案；若要做成路由名，属于 wire 的 source 模型变更 |
| R4 | 未跑 TS 类型检查（仓库无 `node_modules`/`tsc`，离线）。「可编译」仍为结构性核验：`buildQuery` 返回 `Record<string, unknown>`、caller 形参同型、`filterQuery` 在 `buildQuery` 之前发射 | 同 impl-50 §4 R3 / impl-55 §4 R4 |
| R5 | 只核验了 laravel 后端；gin 的 list/search 模板同样读 `search` / `filter`（grep 核对），未做 gin 实编译 | 记录在案 |

## 5. 自评

- 先证伪「compiler 缺 Filters 投影」再动手：投影在共用页面构造器里，**不是** search 专属；
  没有为了对称补一段只对 search 生效的代码。
- 本批真正的修正是**删掉一个未声明的键**（`keywords`）而不是新增功能；验收方言一直在替它兜底，
  所以它才能跨两个批次存活——这类「测试帮你改名」的缺口值得记录，已写进 §1.1。
- 反证落在真实模板的 `Object.assign` 上，而不是断言自己新加的 fixture。
- 改动面：模板 2 文件 · 注释 1 文件 · 测试 1 文件；无 golden 变更、无诊断号、无 commit。
