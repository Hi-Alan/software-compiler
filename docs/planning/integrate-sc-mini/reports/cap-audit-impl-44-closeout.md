# 能力审计 · impl-44 closeout（CONF-REL-03：search 动词 registry + 可渲染片段）

- **日期**：2026-10-20
- **批次**：波次 7 / impl-44（M 面 — 生产力）
- **依据**：`spec/03-patterns.md` §4.1 `render_touches.actions` 闭集；
  `internal/pattern/search.go:145-153`（Expand 产出的 action 名）；
  `docs/planning/integrate-sc-mini/reports/S3-0-search-crud-merge-analysis.md` §3.1（F1 缺口）；
  `conformance/level-2/crud-search/expected/capability.ir.yaml`（期望 action 面）
- **范围**：三个后端 target 的 registry、18 个 methods 片段、v2 渲染上下文的
  action 聚合与 search 路由发射、`internal/render/v2` 测试、两处过期注释。
  未改 `templates/*/target.yaml` 的 `cel_types`，未开新诊断号，未 regen 全量 golden，
  未 commit，未写 memory

## 1. 缺口事实（改动前）

| 位置 | 改动前 | 后果 |
|------|--------|------|
| `templates/{laravel,laravel-cap,gin}/overlays/registry.yaml` | `actions:` 只有 6 个 CRUD/derive 动词 | `buildAppContext` 逐个 endpoint 调 `ActionMethod` → `actions.search_list is not registered` |
| Laravel `action_methods` | 只有 `index/store/show/update/destroy` | 即使注册片段，search 路由也没有可用的方法名 |
| v2 EntityContext | 只按 `endpointFor` 的第一个 endpoint 渲染 methods | 同一 resource 的 search endpoint 方法永远不出现 |
| gin app routes | 每个 endpoint 调 `register<pascal(path)>Routes` | `invoices/search` 生成 `registerInvoices/searchRoutes`，生成物不是合法 Go |
| Laravel scc_api | 每个 endpoint 一条 `apiResource` | `invoices/search` 被当成 resource，且重复 `use` 同一 controller |

复现（改动前）：

```
$ go build -o /tmp/scc ./cmd/scc
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out --backend laravel --frontend ""
compile failed: endpoint Invoice: overlays/registry.yaml: actions.search_list is not registered
```

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| registry（laravel） | `templates/laravel/overlays/registry.yaml:93-105` | 注册 §4.1 的 6 个 search 动词；`derive` 保留 |
| registry（laravel-cap） | `templates/laravel-cap/overlays/registry.yaml:110-122` | 同上 |
| registry（gin） | `templates/gin/overlays/registry.yaml:95-111` | 同上 |
| action_methods（laravel） | `templates/laravel/overlays/registry.yaml:128-139` | `search_list→search`、`list_saved_views→savedViews`、`create_saved_view→storeSavedView`、`update_saved_view→updateSavedView`、`delete_saved_view→destroySavedView`、`run_saved_view→runSavedView`；与 apiResource 五动词不冲突 |
| action_methods（laravel-cap） | `templates/laravel-cap/overlays/registry.yaml:144-155` | 同上 |
| action_methods（gin） | `templates/gin/overlays/registry.yaml:130-144` | `<method><Entity>` 拼出 `searchInvoice` 等，与片段函数名一致 |
| 片段（laravel） | `templates/laravel/overlays/methods/{search_list,list_saved_views,create_saved_view,update_saved_view,delete_saved_view,run_saved_view}.php.jet` | `search_list` 复用 list 的 C1/C2/C3/C5；saved-view 五动词为 501 + TODO |
| 片段（laravel-cap） | `templates/laravel-cap/overlays/methods/` 同名 6 个 | 同上（cap 的 read scope 用 `HasAuthSubject`） |
| 片段（gin） | `templates/gin/overlays/methods/{search_list,list_saved_views,create_saved_view,update_saved_view,delete_saved_view,run_saved_view}.jet` | `search_list` 复用 list 的 `scc.QuerySpec`/`scc.Search`；其余 501 + TODO |
| action 聚合 | `internal/render/v2/context.go:127`、`context_fragments.go:101` | `EntityContext.ActionVerbs` 为同 resource 全部 endpoint 的并集（去重、按 endpoint 顺序）；控制器仍是一个 |
| search 路由视图 | `internal/render/v2/context.go:97-113`、`:448` | `SearchRouteView.Path` 直接取 CapIR 的 `endpoints[].path`（`/<resource>/search`），不重新拼 |
| 路由发射（laravel/cap） | `templates/{laravel,laravel-cap}/overlays/scc_api.php.jet:25-36` | 显式 `Route::get/post/put/delete`；saved-view 子路径是本 target 的 REST 约定 |
| 路由发射（gin） | `templates/gin/overlays/handler.go.jet:132-140` | 同一 entity 的 register 函数内发射 search 路由；静态段在参数段之前 |
| app routes 去重 | `internal/render/v2/context.go:365-397` | 非 search endpoint 按 controller 去重，gin 不再生成非法的 `registerInvoices/searchRoutes` |
| 端点选择 | `internal/render/v2/context.go:618` | `endpointFor` 优先返回非 search endpoint（controller/model/migration 视图需要 CRUD 事实） |
| 测试 | `internal/render/v2/search_registry_test.go` | 4 个用例：三 target 闭集注册 + 片段可解析；Laravel 方法名不冲突；方法名与片段声明一致；CapIR 路径/路由表；多 endpoint 动作并集 |
| 测试勘误 | `internal/render/v2/pipeline_test.go:270-276` | 裸构造的 `EntityContext` 同步设置 `ActionVerbs`（唯一真值已迁移） |
| 过期注释 | `internal/conformance/runner.go:625-631`、`:561-564`、`conformance/level-2/crud-search/input/business.ir.yaml` | 原文称“6 个 action 未注册、Lower/Render 必失败”，已与事实不符 |

### 2.1 saved-view 为什么是 501 而不是内存/空列表

saved view 需要**按 subject 持久化**，而实体 schema 不声明这张表；在本批开一条
migration 会越过 `CONF-REL-03` 的边界。返回空列表会让客户端以为功能可用
（静默假成功），内存数组在 PHP-FPM/多进程下请求间即丢（更隐蔽的假成功）。
因此五个端点统一返回 `501 not_implemented`，并在片段头部写明缺的是
`saved_views` 表与 subject scope。这与仓库既有的 `SCC_UNSUPPORTED` 诚实性纪律同向。

### 2.2 为什么 search 片段不直接复用 list 片段

registry 的 `actions.<verb>` 是 **一个动词一个片段**；把 `search_list` 指向
`list.php.jet` 会在同一 controller 里再声明一个 `index()`，PHP 直接致命错误。
因此 `search_list` 是独立片段，方法名由 `action_methods` 决定，检索逻辑与
`list` 保持同源（C1/C2/C3/C5 逐段对应）。重复是当前“一动词一片段”结构的
固有成本，不是新引入的分叉点。

## 3. 验证

```
# 1) 新增/受影响单测
$ go test ./internal/render/v2/ -run 'Registry|Search|Action' -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2

# 2) render 包全量
$ go test ./internal/render/v2/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2

# 3) 后端渲染（laravel / gin），退出码 0
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out-lv --backend laravel --frontend ""
$ /tmp/scc compile conformance/level-2/crud-search/input -o /tmp/out-gin --backend gin --frontend ""

# 4) 生成的 gin 工程可编译
$ cd /tmp/out-gin/backend && go build ./...
（无输出，退出码 0）

# 5) 全仓测试
$ go test ./... -count=1
仅 1 处失败：TestAnalyticsArtifactRunnerPassesItsOwnGoldens
  （CONF-RPT-02 残余：median 的 COALESCE 已从编译器移除、golden 未 regen，与本批无关）
```

生成物抽查：

- `routes/scc_api.php`：CapIR 路径 `invoices/search` 直出；不再对
  `invoices/search` 调 `apiResource`；不再重复 `use InvoiceController`。
- `InvoiceController.php`：新增 `search` 与五个 saved-view 方法。
- `gen_handler_Invoice.go`：`searchInvoice` 等 6 个 handler 与 6 条路由。

## 4. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | **前端**仍拒绝这 6 个 action kind：`context_frontend_action.go` 的 `frontActionKinds ∪ restActionKinds` 不含 search 动词，故带 frontend 的完整 compile 仍红 | 前端 action 面（需决定是否给 search 单独建 client caller，不能静默塞进 `restActionKinds`） |
| R2 | saved-view 五端点仍是 501：缺 `saved_views` 表与 subject scope | 后续批次（表声明 + 迁移） |
| R3 | `pagination_mode: cursor` 仍无渲染实现；`search_list` 与 `list` 一样走 offset | search pattern 的既有缺口，非本批引入 |

## 5. 自评

- 只碰 registry、methods 片段、v2 action 聚合/路由发射与对应测试；未改
  `target.yaml`、未开诊断号、未 regen golden、未 commit。
- `CONF-REL-03` 的原始残余（“三份 registry 只有 6 个 CRUD 动词，search 动词无片段”）
  已消除，且后端产物从“预检硬失败”变为“路由 + handler 可用”。
- R1 被明确记录而非隐藏：若把 search 动词塞进 `restActionKinds`，本批会“全绿”，
  但前端会把未实现的入口当作已挂载——本批选择不这么做。
