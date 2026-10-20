# 能力审计 · impl-57 closeout（saved_view 名称唯一）

- **日期**：2026-10-20
- **批次**：波次 9 / impl-57（M 面）
- **依据**：`reports/cap-audit-impl-53-closeout.md` §4 R4（名称唯一未落物理约束）；
  `templates/{laravel,laravel-cap,gin}/overlays/migration_saved_views.*`；
  `patterns/registry/search.yaml` 的 `saved_view_unique_name`（proposed）
- **范围**：三 target 的伴生表 DDL、create/update 冲突映射、gin 运行时响应助手、
  registry 约束转正、`internal/render/v2` 单测。未 commit、未写 memory、未改 CapIR/前端

## 1. 决策与物理键

派发决策：同一 `(host scope, subject_id, name)` MUST 唯一，违反返回 **422**。

落到现有 schema（impl-53 的伴生表）：

| 决策维度 | 物理落点 | 理由 |
|---|---|---|
| host scope | **表本身**（`{host_table}_saved_views`） | 每宿主一张表，表名已是 scope，不需要 host 判别列 |
| subject_id | 列 `subject`（存的是 subject id 字符串） | impl-53 的列名已是 `subject`，不改名、不新增列 |
| name | 列 `name` | 原样 |

⇒ 物理键 **`UNIQUE (subject, name)`**。

三点说明：

1. **visibility 不进键**。registry 原文写的是 “host-entity + visibility-scope
   boundary”，本次按派发决策收紧为 (host, subject, name)：visibility 是同一行的
   属性，不是命名空间；同一 subject 不能同时持有同名 private 与 public 视图。
   原文的模糊措辞已随约束转正改写（§4）。
2. **不再保留单列 `subject` 索引**。复合唯一键的左前缀就是 subject，impl-53 的
   `index('subject')` 变成冗余写放大，本批删除。
3. **不新增错误码**。422 复用既有 `validation_failed` 形状；`errors.name` 承载
   明确文案，前端无需新增映射。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| DDL（laravel） | `templates/laravel/overlays/migration_saved_views.php.jet` | `$table->unique(['subject', 'name'])`；删 `index('subject')` |
| DDL（laravel-cap） | `templates/laravel-cap/overlays/migration_saved_views.php.jet` | 同 laravel |
| DDL（gin） | `templates/gin/overlays/migration_saved_views.sql.jet` | 表级 `UNIQUE (subject, name)`；删单列索引 |
| 冲突捕获（laravel/cap） | `methods/create_saved_view.php.jet`、`methods/update_saved_view.php.jet` | `catch (UniqueConstraintViolationException)` → `savedViewNameTaken()` |
| 422 形状（laravel/cap） | `methods/list_saved_views.php.jet` | `savedViewNameTaken()`：`validation_failed` + `errors.name` + 明确文案，422 |
| 导入（laravel/cap） | `overlays/controller.php.jet` | `HasSavedViews` 时引入 `Illuminate\Database\UniqueConstraintViolationException` |
| 冲突识别（gin） | `methods/list_saved_views.jet` | `isSavedViewNameConflict(err)`：SQLite 驱动消息的 `UNIQUE constraint failed` |
| 422 形状（gin） | `skeleton/scc/response.go` | `ValidationConflict(c, field, message)`：与 `ValidationFailed` 同码同形，只把 message 换成具体约束 |
| 冲突分支（gin） | `methods/create_saved_view.jet`、`methods/update_saved_view.jet` | 命中 → `scc.ValidationConflict(c, "name", "A saved view with this name already exists.")` |
| 导入（gin） | `overlays/handler.go.jet` | `HasSavedViews` 时引入 `strings`（按 gofmt 序放在 `strconv` 之后） |
| registry | `patterns/registry/search.yaml` | `proposed_constraints.saved_view_unique_name` 删除；`constraints` 新增 `SRCH-SAVED-VIEW-UNIQUE-NAME`（error） |
| 单测 | `internal/render/v2/search_registry_test.go` | `TestSavedViewNamesAreUniquePerSubject`（三 target × DDL/两写动词/422 形状） |

### 2.1 为什么用数据库约束而不是先查后写

先 `SELECT` 再 `INSERT` 的检查在并发下可被穿透，而且会让“唯一”有两个真值。
本批让 DDL 做唯一权威，处理器只负责**把约束违反翻译成 422**：

- Laravel 12 的 `UniqueConstraintViolationException` 是框架对 SQLSTATE 的归一化，
  MySQL / PostgreSQL / SQLite 走同一条 catch；
- gin 目标声明的引擎是 SQLite（`modernc.org/sqlite`）。生成物不引入 driver 包，
  以免 handler 与具体驱动耦合，判定留在驱动消息的
  `UNIQUE constraint failed`（复合键会拼成 `table.subject, table.name`）。
  残余 R1 记录这一依赖。

### 2.2 为什么 Laravel 不 throw `ValidationException`

派发括号里给的机制是 “Laravel ValidationException / gin 4xx JSON”。生成器里
saved-view 的既有 422 一律是**手写 JSON**（`code` + `message` + `errors`，
见 create/update 的 name/visibility 校验），不是框架异常渲染。若此处改抛
`ValidationException`，同一端点会出现两种 422 形状（一个有 `code`、一个没有），
客户端得多写一条分支。因此本批沿用既有形状，语义等同 ValidationException：
HTTP 422 + `errors.name`。

## 3. 验证

```
# 1) 新增单测
$ go test ./internal/render/v2/ -run 'SavedView' -count=1 -v
--- PASS: TestSavedViewsFactsFollowTheVerbSet
--- PASS: TestSavedViewFragmentsPersistToTheCompanionTable (laravel / laravel-cap / gin)
--- PASS: TestSavedViewNamesAreUniquePerSubject (laravel / laravel-cap / gin)

# 2) render 包全量
$ go test ./internal/render/... -count=1
ok  github.com/Alan/SoftwareCompiler/internal/render
ok  github.com/Alan/SoftwareCompiler/internal/render/v2

# 3) 全仓构建
$ go build ./...

# 4) 三个后端渲染（均 exit 0）
$ scc compile conformance/level-2/crud-search/input -o /tmp/out57-gin   --backend gin         --frontend ""
$ scc compile conformance/level-2/crud-search/input -o /tmp/out57-lv    --backend laravel     --frontend ""
$ scc compile conformance/level-2/crud-search/input -o /tmp/out57-lvcap --backend laravel-cap --frontend ""

# 5) gin 产物
$ cd /tmp/out57-gin/backend && go build ./... && go run . -check -db /tmp/out57-smoke.db
migrations ok

# 6) PHP 产物语法
$ docker run --rm -v /tmp/out57-lv/backend:/app -w /app scc-acceptance-php:8.4 \
    php -l app/Http/Controllers/Api/InvoiceController.php
$ docker run --rm -v /tmp/out57-lv/backend:/app -w /app scc-acceptance-php:8.4 \
    php -l database/migrations/20000101000000_01_create_saved_views_for_invoices_table.php
（laravel 与 laravel-cap 均 No syntax errors detected）
```

生成物抽查（laravel，同 cap）：

- 迁移：`$table->unique(['subject', 'name']);`，无 `$table->index('subject')`。
- 控制器：`use Illuminate\Database\UniqueConstraintViolationException;`；
  `storeSavedView` / `updateSavedView` 各有 catch → `savedViewNameTaken()`；
  该 helper 返回 422 `validation_failed` + `errors.name`。

### 3.1 gin 重复名 HTTP 冒烟（真实进程 + 真实 SQLite）

`subjects.json` 用 `scc.Named` 的字段拼写（见 §5 R2）：

| # | 请求 | 结果 |
|---|------|------|
| 1 | sales `POST {name: "My View"}` | **201**，落库 `1 \| sales \| My View` |
| 2 | sales 再 `POST {name: "My View"}` | **422** `{"code":"validation_failed","message":"A saved view with this name already exists.","errors":{"name":"…”}}`，无第二行 |
| 3 | finance `POST {name: "My View"}` | **201**，`2 \| finance \| My View`（subject 隔离） |
| 4 | sales `POST {name: "Other"}` | **201**，`3 \| sales \| Other` |
| 5 | sales `PUT /3 {name: "My View"}` | **422**，同名同上形状，行仍是 `Other` |
| 6 | sales `PUT /1 {name: "My View"}`（自身同名） | **200**，不是冲突 |

第 6 条是边界：唯一键约束的是“另一行同名”，同一行改名到自己的名字不触发。

## 4. registry 转正

- 删除 `saved_views.proposed_constraints`（唯一条目 `saved_view_unique_name`）；
  `proposed_fields`（icon / share_link）保持 proposed，不动。
- 顶层 `constraints` 新增：

```yaml
- code: SRCH-SAVED-VIEW-UNIQUE-NAME
  severity: error
  description: >-
    A saved view name MUST be unique per host collection and subject. ...
```

描述写清：host collection 即表；物理键 `(subject, name)`；visibility 不是
命名空间；冲突 MUST 422 且不落行；数据库约束而非先查后写是权威。

## 5. 残余（不在本批）

| # | 残余 | 归属 |
|---|------|------|
| R1 | gin 的唯一冲突识别依赖 SQLite 驱动消息 `UNIQUE constraint failed`。换引擎或驱动改文案时需同步；当前 target 声明 SQLite，风险有界 | 换引擎时 |
| R2 | **发现（未修）**：`templates/gin/target.yaml` 的 `runtime.prepare` 写 `{"id":…,"roles":[…]}`，而 `scc.Named` 的字段是 `SubjectID`/`RoleList`（无 json tag）。按声明配方加载时所有 subject 的 id 都是空串、roles 为空 —— 本批冒烟改用结构体拼写才得到 subject 隔离。这会让任何按 subject/role 断言的 gin T2 场景失真 | 需单开批次（target 运行配方或 `Named` 的 JSON 契约，二选一） |
| R3 | **发现（未修）**：gin `runtime.reset` 先 `./sccapp -check -db app.db`（已建表）再 `start`，而 `ApplyMigrations` 无版本表、每次启动重放 DDL → `table already exists`。本批冒烟改为直接启动、只建一次库 | 需单开批次（迁移记账或 reset 配方） |
| R4 | laravel/laravel-cap 仍只做 `php -l`，未跑 `artisan migrate`（无 vendor，继承 impl-53 R6） | 验收环境 |
| R5 | 无 saved-view 的 conformance 运行时场景（impl-53 R5 仍在）；本批负例是渲染单测 + gin 手工冒烟 | 后续 conformance 批次 |
| R6 | 并发两写由 SQLite 单连接串行化；Laravel 侧并发落到数据库约束，无应用层重试 | 无（约束即答案） |

## 6. 自评

- 唯一性只有一处真值：DDL。处理器不复制判定，只翻译违反。
- 三 target 的 422 形状一致（`code` + `message` + `errors.name`），未开新码。
- 只碰 saved-view 的 DDL、两写动词、一个响应助手、三处 import 守卫、
  registry 与单测；未改 CapIR、未改前端、未 regen golden、未 commit。
- impl-53 R4 已闭合；impl-53 R5 / R6 原样继承（§5 R4/R5）。
- 冒烟过程暴露的两个 gin 运行配方问题记在 §5 R2/R3，不在本批修。
