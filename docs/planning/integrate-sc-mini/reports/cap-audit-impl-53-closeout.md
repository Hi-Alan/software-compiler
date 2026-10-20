# 能力审计 · impl-53 closeout（saved_views 伴生表 + 后端实装）

- **日期**：2026-10-20
- **批次**：波次 8 / impl-53（M 面 — 生产力）
- **依据**：`reports/cap-audit-impl-44-closeout.md` §2.1（为何 501）；
  `patterns/registry/search.yaml:97-163`（saved_views 字段语义）；
  `internal/pattern/search.go:145-153`（六个 search 动词）；
  `internal/render/v2/context.go`（`SearchRouteView` / `EntityContext`）
- **范围**：v2 渲染上下文、三个后端 target 的 saved-view 片段与伴生表 migration、
  `internal/render/v2` 测试。未开诊断号、未 commit、未写 memory、未改 CapIR/前端

## 1. 改动前的事实

impl-44 把五个 saved-view 端点渲染为 `501 not_implemented`。理由不是“还没写”，
而是**没有地方可写**：实体 schema 不声明 `saved_views` 表，返回空列表或内存数组
都会制造“功能可用”的假成功（详见 impl-44 closeout §2.1）。

本批把“没有地方可写”变成一条显式事实：渲染器为带 saved-view 动词的资源派生出
伴生表 `{host_table}_saved_views`，并由第二份 migration 建表。表不是输入 schema 的
业务列，因此不混入实体自己的 migration。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 上下文事实 | `internal/render/v2/context.go` | `SavedViewsView{Table, HostKey}`：`Table = Entity.Table + "_saved_views"`，`HostKey = "id"`（lowering 注入的代理键）；仅当端点携带 `list_saved_views`/`create_saved_view`/`update_saved_view`/`delete_saved_view`/`run_saved_view` 时非 nil |
| 主体契约 | `context.go: buildAppContext / buildControllerView` | `HasSavedViews` 进入 `ControllerView`；`HasAuthSubject` 增加 saved-view 触发（伴生表按 subject 隔离）；新增 `HasReadScope = HasPermissions || HasPartition`，避免 saved-view 把 cap 的 `scopeRead` 误开 |
| 第二 migration（laravel） | `templates/laravel/overlays/migration_saved_views.php.jet` | `subject / name / filter_json / sort_json / visibility / timestamps` + subject 索引 |
| 第二 migration（laravel-cap） | `templates/laravel-cap/overlays/migration_saved_views.php.jet` | 同 laravel |
| 第二 migration（gin） | `templates/gin/overlays/migration_saved_views.sql.jet` | 同语义的 SQLite DDL；`created_at`/`updated_at` 用 `CURRENT_TIMESTAMP` 默认值 |
| registry / slot | 三份 `overlays/registry.yaml` + 三份 `target.yaml` | 新增 `migration_saved_views`（entity scope、`optional: true`）与对应输出路径；无 saved-view 动词时模板渲染空体、overlay 跳过 |
| 五段方法（laravel） | `templates/laravel/overlays/methods/{list,create,update,delete,run}_saved_view*.php.jet` | 真实 `DB::table(...)`；list 读 subject/public，create 写入，update/delete 仅 owner，run 返回可运行定义 |
| 五段方法（laravel-cap） | `templates/laravel-cap/overlays/methods/` 同名 | 同 laravel（cap 的 subject 契约还带 `tenantId`，saved-view 不使用） |
| 五段方法（gin） | `templates/gin/overlays/methods/{list,create,update,delete,run}_saved_view*.jet` | 真实 `appDB.Query/Exec/QueryRow`；`scc.SubjectOf` 鉴权；JSON 编解码伴生表字段 |
| import 守卫 | `laravel{, -cap}/overlays/controller.php.jet`、`gin/overlays/handler.go.jet` | saved-view 方法需要 `Request`/`DB`（PHP）与 `database/sql`/`encoding/json`/`errors`/`strconv`（Go）；守卫按 `HasSavedViews` 开启，未使用不引入 |
| 测试 | `internal/render/v2/search_registry_test.go` | `TestSavedViewsFactsFollowTheVerbSet`：`search_list` 独存不派生表；saved-view 动词派生 `invoices_saved_views`/`id`，并断言 `HasAuthSubject`/`HasReadScope`；`TestSavedViewFragmentsPersistToTheCompanionTable`：三 target 五片段不再含 501、均命名伴生表，migration 模板建表 |

### 2.1 为什么是“第二份 migration”，不是加在实体 migration 里

实体 migration 的列块来自输入 schema；把伴生表塞进同一个 `CREATE TABLE` 之外的
语句，会让“实体 schema 等于输入声明”这条既有不变量变得不可读。第二份 migration
的槽位与文件名都由 target 声明，且**不是 `once`**：migration 是编译器每次重建的
构建产物，`once` 在本仓库的定义是“首次播种、之后开发者字节优先”（S2b），与
schema 产物相反。此处沿用既有 migration 的“每构建重写”纪律。

伴生表与宿主表之间**没有外键**：saved view 作用于整个集合，不指向某一行。因此
两份 migration 的文件名顺序不是承载性事实；文件名取
`..._create_saved_views_for_{host}_table`，便于人读。

### 2.2 scope 与 visibility

- 写/改/删：`subject = 当前认证主体`，非 owner 一律 404（不泄露存在性）。
- 读/运行：`subject = 当前主体 OR visibility = 'public'`。
- `visibility` 闭集：`private | shared | public`，默认 `private`。
- `shared` 目前没有协作者模型，行为等同 `private`；这是记录在案的残余（§4 R1），
  不是静默忽略：写进表、按 private 读。
- 未认证请求统一 401（laravel `abort(401)`；gin `scc.Fail(401, …)`）。

### 2.3 `run` 的语义

`run` 返回**存储的定义**（`filter` + `sort`），由客户端把它重放到
`search_list` 端点。没有在 `run` 里复制 C1/C2/C3 查询：那会让同一条检索语义拥有
两套实现，且 search 的 whitelist 只有一份。提示词允许这一投影（“或返回 filter
payload”）。残余见 §4 R2。

## 3. 验证

```
# 1) 新增/相关单测
$ go test ./internal/render/v2/ -run 'SavedView' -count=1 -v
--- PASS: TestSavedViewsFactsFollowTheVerbSet
--- PASS: TestSavedViewFragmentsPersistToTheCompanionTable (laravel / laravel-cap / gin)

# 2) render 包全量
$ go test ./internal/render/v2/... -count=1
ok  	github.com/Alan/SoftwareCompiler/internal/render/v2

# 3) 三个后端渲染
$ scc compile conformance/level-2/crud-search/input -o /tmp/out-lv --backend laravel --frontend ""
$ scc compile conformance/level-2/crud-search/input -o /tmp/out-lvcap --backend laravel-cap --frontend ""
$ scc compile conformance/level-2/crud-search/input -o /tmp/out-gin --backend gin --frontend ""
（三条退出码均为 0）

# 4) 生成的 gin 工程可编译、migration 可应用
$ cd /tmp/out-gin/backend && go build ./... && go run . -check
migrations ok

# 4b) 两份 PHP 产物的语法检查（acceptance 镜像）
$ docker run --rm -v …:/app -w /app scc-acceptance-php:8.4 php -l app/Http/Controllers/Api/InvoiceController.php
$ docker run --rm -v …:/app -w /app scc-acceptance-php:8.4 php -l database/migrations/20000101000000_01_create_saved_views_for_invoices_table.php
（laravel 与 laravel-cap 均 No syntax errors detected）

# 5) 手工 HTTP 冒烟（非 conformance 场景；gin 产物，subjects.json 两个主体）
POST   /api/invoices/search/saved-views            → 201，行落库
GET    /api/invoices/search/saved-views            → 200，返回该行
POST   /api/invoices/search/saved-views/1/run      → 200，返回存储定义
PUT    /api/invoices/search/saved-views/1          → 200（owner）
DELETE /api/invoices/search/saved-views/1          → 204（owner）
匿名 POST                                          → 401
u1 建 public view；u2 LIST 可见；u2 PUT/DELETE     → 404；u2 RUN → 200

# 6) 全仓测试
$ go test ./... -count=1
仅 1 处失败：TestAnalyticsArtifactRunnerPassesItsOwnGoldens
  （CONF-RPT-02 残余：median 的 COALESCE 已从编译器移除、golden 未 regen，与本批无关）
```

生成物抽查（laravel）：

- `database/migrations/20000101000000_01_create_saved_views_for_invoices_table.php`
  建 `invoices_saved_views`，含 `subject` 索引。
- `routes/scc_api.php` 五条 saved-view 路由指向 `savedViews/storeSavedView/updateSavedView/destroySavedView/runSavedView`。
- `InvoiceController.php` 五个方法使用 `DB::table('invoices_saved_views')`，不再有 501。
- 控制器因 saved-view 事实获得 `CurrentSubject` 构造注入；`HasReadScope` 仍为 false，
  因而不会调用未声明的 `scopeRead`（cap 正对照已核）。

生成物抽查（gin）：

- `migrations/20000101000000_01_create_saved_views_for_invoices.sql` 与宿主表 migration 并存。
- `gen_handler_Invoice.go` 的五个 handler 用 `appDB` + `scc.SubjectOf`，路由五条。
- 表字段与 laravel 同名同义（`filter_json` / `sort_json` / `visibility`）。

## 4. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | `visibility = shared` 没有协作者模型，行为等同 private | 需要 sharing/collaborator 契约落地后再收紧 |
| R2 | `run` 返回定义、不在服务端执行查询 | 若后续要求服务端执行，把 stored filter 注入 search 的同一 query builder；本批选择不复制 C1/C2/C3 |
| R3 | saved-view 列表不分页 | 视图集合通常很小；若需分页，复用 `Pager` |
| R4 | 名称唯一性未落物理唯一约束（registry 的 `saved_view_unique_name` 仍是 proposed） | 已由 [impl-57](cap-audit-impl-57-closeout.md) 闭合 |
| R5 | 无 saved-view 的 conformance 运行时场景/语料（gin 已做手工 HTTP 冒烟：CRUD + subject scope；laravel 未跑 HTTP） | 后续 conformance 批次 |
| R6 | laravel/laravel-cap 只跑了 `php -l` 与 migration 语法，未跑完整 `artisan migrate` / `route:list`（T1 镜像验收负责） | 验收环境 |

## 5. 自评

- 只碰 saved-view 所需的上下文、三 target 的片段/migration/slot、两处 import 守卫与
  cap 的读 scope 判定；未改 CapIR、未改前端、未开诊断号、未 regen golden、未 commit。
- impl-44 R2（“saved-view 五端点仍是 501”）已消除：表、迁移、五条真实持久化路径
  在 laravel / laravel-cap / gin 三个后端均渲染成功；laravel 与 gin 的产物分别通过
  `php -l`、`go build`、`go run . -check`，gin 另做了真实 HTTP 冒烟。
- 未把 `run` 伪装成“执行了查询”：它明确返回定义，残余 R2 写在这里。
