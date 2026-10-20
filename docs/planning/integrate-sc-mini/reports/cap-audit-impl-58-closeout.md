# 能力审计 · impl-58 closeout（run_saved_view 服务端执行）

- **日期**：2026-10-20
- **批次**：波次 9 / impl-58（M 面 — 生产力）
- **依据**：`reports/cap-audit-impl-53-closeout.md` §2.3 与 §4 R2（run 只返回定义）；
  `templates/{laravel,laravel-cap,gin}/overlays/methods/{search_list,run_saved_view}.*`；
  派发原则「run MUST 返回与 search_list 同形的行集」
- **范围**：三 target 的共享集合查询体与两处调用点、registry `helpers` 段、
  `ControllerView.HasCollectionQuery`、gin skeleton 的按值查询面、`internal/render/v2` 单测。
  **未** commit、未写 memory、未 regen golden、未改 CapIR / 前端

## 1. 缺口事实（改动前）

impl-53 的 `run` 返回**存储的定义**（`filter` + `sort`），由客户端重放到 search 端点。
当时的理由是「不在 run 里复制 C1/C2/C3」（§2.3）。这条理由成立，但结论只对了一半：

| 事实 | 改动前 |
|------|--------|
| `run` 的响应 | `{id, name, filter, sort, visibility, …}` —— 定义，不是行集 |
| 「运行一个视图」的执行者 | 客户端。视图的语义只有在客户端**恰好**按 search 的信封重放时才成立 |
| 共享的查询体 | 只有 `search_list` 一份；`list` 另有一份历史副本 |
| 直接复制的代价 | 三 target 各抄一遍 C1/C2/C3 → 同一检索语义两套实现，白名单两份真值 |

本批把「共享」做实：C1/C2/C3（cap 另含 C4，两 target 均含 C5）抽成 **每 target 一份**
的集合查询体，`search` 与 `run` 都按值调用它；`run` 的响应改为与 search 相同的分页信封。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 共享体（laravel） | `templates/laravel/overlays/methods/collection_query.php.jet` | `private function collectionPage($query, Request $request, string $keywords, array $filter, string $sortField, string $sortDir, array $with = [])`：C1 关键字、C2 白名单过滤、C3 白名单排序、C5 白名单预载、分页信封 |
| 共享体（laravel-cap） | `templates/laravel-cap/overlays/methods/collection_query.php.jet` | 同上；分页段是 cap 的 C4（`$size` 归一 + `withQueryString()`） |
| 共享体（gin） | `templates/gin/overlays/methods/collection_query.jet` | `func collectionRows<Entity>(c *gin.Context, stored *storedQuery<Entity>)`：白名单、读权限、COUNT/SELECT/扫描/投射/信封 |
| search 调用点 | 三 target 的 `methods/search_list.*` | 请求值作为参数：`trim(query('search'))`、`(array) query('filter')`、`query('sort')`、`query('sort_dir')`、`query('with')`；gin 传 `nil` |
| run 调用点 | 三 target 的 `methods/run_saved_view.*` | 解码 `filter_json` / `sort_json` 后按值调用同一体；不再返回定义 |
| registry | 三份 `overlays/registry.yaml` | 新增 `helpers:` 段（`collection_query`）；helper 不是 action，没有 slot |
| 上下文 | `internal/render/v2/context.go` | `ControllerView.HasCollectionQuery`：`search_list` 或 `run_saved_view` 存在即为 true |
| 组合 | `internal/render/v2/context_fragments.go` | `buildMethodsBody` 在动作片段之后渲染一次 helper；渲染空体是构建失败 |
| registry 解析 | `internal/render/v2/registry.go` | `helpers` 表 + `resolveFragment("helpers", …)` |
| gin 按值查询面 | `templates/gin/skeleton/scc/query.go` | `WhereValues` / `OrderKey` / `SearchValue` 三个按值入口；`Where` / `Order` / `Search` 委派给它们（请求面行为不变，唯入参读取改为 `Values`） |
| 单测 | `internal/render/v2/search_registry_test.go` | `TestRunSavedViewExecutesTheSharedCollectionQuery`（三 target × 一次声明、两次调用、run 不再返回定义、run/search 不重复实现谓词） |

### 2.1 为什么是「一个 helper + 两个调用点」，而不是 include

- **不是 include**：`search` 与 `run` 需要不同的**值来源**（请求 / 存储定义），
  直接把 C1/C2/C3 的文本 include 进两个方法，值来源仍会在每个调用点分叉。
- **不是复制**：把整段谓词抄进 `run` 会让白名单再出现一份；`impl-53` 拒绝的正是这件事。
- **按值参数**是唯一同时满足两条的形态：谓词体一份，值从参数进。
  `search` 传请求值，`run` 传解码后的存储值，两者在 helper 内部走同一段 `foreach`。

laravel 与 laravel-cap 的 helper 除 C4 分页段外逐字相同。两 target 的模板树本就相互独立
（impl-53 的五段 saved-view 方法已经逐字相同），跨 target 共享文件会破坏
「target 自持模板」的边界（`target.yaml` 只认自己的 `overlays/`）。

### 2.2 `run` 的语义

| 维度 | 决策 | 理由 |
|------|------|------|
| 取行 | `id = ? AND (subject = 当前主体 OR visibility = 'public')` | 与 `list_saved_views` 同一 subject/visibility 规则；非 owner 且非 public → 404（不泄露存在性） |
| 未认证 | 401 | 与 impl-53 一致 |
| 过滤/排序 | 只来自 `filter_json` / `sort_json` | 视图是「保存的请求」；请求上的 `filter[…]` / `sort` 在 run 端**未声明**，按「未声明参数不改变任何东西」忽略 |
| 关键字 | run 恒为 `''` | 视图只存 filter + sort；因此 gin 新增 `scc.SearchValue(term, cols)`，`Search(c, cols)` 委派给它 |
| 关系预载 | run 不读 `with`（`$with = []`） | 同上：视图不存 `with`；需要预载时由 view 契约扩展（残余 R1） |
| 分页 | 与 search 同一 pager 参数与上限 | 「同形的行集」包含信封；run 是集合读，不是明细读 |
| 宿主读 scope | search 的同一入口（laravel `scopeRead` / gin `authorize…Object` + ownership） | 运行视图不是绕过策略的旁路 |
| 损坏的 `sort_json` | 回退 `id DESC`（与 search 无 sort 时一致） | 行由 create/update 写入，畸形是数据问题；读取不因此 500 |

### 2.3 顺带修正：gin 的 filter 信封读取

`QuerySpec.Where` 原本只读平坦键（`?number=A`），而 wire 与前端发的是
`filter[number]=A`（impl-56 §1.1），`impl-56` R5 用 grep 断言「gin 模板也读 `filter`」，
实际读不到。若不改，run（存的是 logical→value 的 map，必然生效）与 search（读不到信封，
恒不生效）永远无法证明同形。

本批在 `Values` 里读 `filter[logical]`，保留平坦键作为兼容，信封优先；`Where` 委派，
因此 gin 的 `list` / `search` / `export` 同时获得信封读取。**行为只增不减**：
未声明键仍然被忽略。

## 3. 验证

```
# 1) 相关单测（新）
$ GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off go test ./internal/render/v2/ -run 'SavedView|RunSavedView' -count=1 -v
--- PASS: TestSavedViewsFactsFollowTheVerbSet
--- PASS: TestSavedViewFragmentsPersistToTheCompanionTable (laravel / laravel-cap / gin)
--- PASS: TestSavedViewNamesAreUniquePerSubject (laravel / laravel-cap / gin)
--- PASS: TestRunSavedViewExecutesTheSharedCollectionQuery (laravel / laravel-cap / gin)

# 2) render 包全量 + 全仓
$ GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off go test ./internal/render/... -count=1
ok  internal/render   ok  internal/render/v2
$ GOMODCACHE=$HOME/go/pkg/mod GOPROXY=off go test ./... -count=1
（全包 ok）

# 3) 三个后端渲染（crud-search 输入）
$ scc compile conformance/level-2/crud-search/input -o /tmp/out-lv    --backend laravel    --frontend ""
$ scc compile conformance/level-2/crud-search/input -o /tmp/out-lvcap --backend laravel-cap --frontend ""
$ scc compile conformance/level-2/crud-search/input -o /tmp/out-gin   --backend gin        --frontend ""
（三条退出码均为 0）

# 4) 产物可编译
$ docker run --rm -v …/backend:/app -w /app scc-acceptance-php:8.4 php -l app/Http/Controllers/Api/InvoiceController.php
（laravel / laravel-cap 均 No syntax errors detected）
$ cd /tmp/out-gin/backend && go build ./... && go run . -check
migrations ok

# 5) search-only 变体（`enabled: false`，没有 saved-view 动词）
$ scc compile /tmp/in-only -o /tmp/out-only-lv  --backend laravel --frontend ""   → exit 0，php -l 绿
$ scc compile /tmp/in-only -o /tmp/out-only-gin --backend gin     --frontend ""   → exit 0，go build 绿
（helper 仍渲染并被 search 调用；不生成伴生表 / run 方法）
```

gin 真实 HTTP 冒烟（`/tmp/out-gin/backend`，`subjects.json` 两个主体，三条 invoice）：

| 请求 | 结果 |
|------|------|
| `GET /api/invoices/search?filter[number]=A-100` | `[1]` |
| `POST /api/invoices/search/saved-views`（filter `{"number":"A-100"}`，sort `amount desc`） | 201 |
| `POST …/saved-views/1/run` | `[1]` —— 与上一行 search 同集 |
| `GET /api/invoices/search?sort=amount&direction=desc` | `[3,2,1]` |
| `POST …/saved-views/2/run`（filter `{}`，sort `amount desc`） | `[3,2,1]` —— 与上一行 search 同集同序 |
| `POST …/saved-views/1/run`（u2，private） | 404 `not_found` |
| `POST …/saved-views/1/run`（匿名） | 401 `unauthenticated` |
| `POST …/saved-views/999/run`（u1） | 404 `not_found` |
| u1 建 public 视图 → u2 run | 200，返回该视图的行集 |
| `POST …/saved-views/2/run?per_page=2&page=2` | `meta.total=3, per_page=2, current_page=2`，行 `[1]` |

## 4. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | run 不读 `with`：视图不存关系预载，需要预载的集合只能走 search | 若 view 契约增加 `with`，把参数传进同一 helper 即可 |
| R2 | gin 的 `WhereValues` 只接受字符串值；`filter: {"field": ["a","b"]}` 不展开成 `IN`。laravel 的请求面对数组/逗号有 `whereIn`，gin 请求面没有 | 与 impl-56 R2（算子未投影）同源，属查询语义批 |
| R3 | laravel / laravel-cap 只做 `php -l`，未实跑 `artisan migrate` / HTTP | 继承 impl-53 R6 |
| R4 | 仍无 saved-view 的 conformance 运行时场景 | 继承 impl-53 R5 |
| R5 | `list` 仍各自持有一份 C1/C2/C3（laravel 与 gin 的 `list.*`），未与本批 helper 合并 | `plain_list_query_test.go` 以渲染级字符串 pin 住 list 的形状，合并需要同一批改测试；属后续批 |
| R6 | gin 的 `filter[…]` 修正没有仓内单测（skeleton 不是本仓可编译的包），只有 gin 冒烟 | 若需要，可在渲染测试里断言 skeleton 文本，但那只是同义反复 |

## 5. 自评

- 只碰「让 run 与 search 共用一条查询」所需的上下文、registry 段、三 target 的
  helper 与两处调用点、gin skeleton 的按值入口；未改 CapIR、未改前端、未开诊断号、
  未 regen golden、未 commit、未写 memory。
- impl-53 R2（「run 返回定义、不在服务端执行查询」）已消除：三个后端都把存储定义
  注入 search 的同一查询体；gin 用真实 HTTP 证明 filter 改变结果集且与 search 同集，
  权限（401 / 私有 404 / public 可运行）与分页信封同时核验。
- 未把「同形」做成口号：测试按 target 断言「共享体只渲染一次、被 search 与 run
  各调用一次、run 不再返回定义、run/search 都不再自带谓词」，任何一处退回复制都会红。
