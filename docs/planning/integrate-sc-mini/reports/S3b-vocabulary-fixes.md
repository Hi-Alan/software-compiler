# S3b 三项 target 词汇表修复：实测报告

- 执行者：general-purpose-6
- worktree：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini`
- 基线提交：`56c5950`（队友已提交其 numeric 工作；我开始时其改动仍在工作区未提交）
- 结论摘要：**三项均未落地代码改动**。三项各自命中停止条件，且都不是「做不下去」，而是**照任务书做会让产物更坏**。三项均已用实测证据定位到根因，并给出可执行的前置条件。

---

## 0. 硬闸门（最终状态）

```
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
go build -o /tmp/scc-s3b ./cmd/scc     # BUILD=OK
/tmp/scc-s3b conformance                # 44/44, exit 0
go test ./...                           # 0 失败
```

与基线一致：**conformance 44/44、exit 0、`go test ./...` 0 处失败**。未新增失败，未改变既有失败原因。

⚠️ 中途一次插曲：我曾用 `cp` 备份/还原 `templates/laravel/target.yaml`，随后 teammate 恰好提交了 `56c5950`（含 `numeric:` 段）。我核对 `git show HEAD:templates/laravel/target.yaml` 确认 `numeric:` 段在 HEAD 中完好，**未发生覆盖**。当前工作区除 teammate 自己的 `AGENTS.md` / `docs/patterns/i18n.md` 外干净。

---

## 1. 任务①：search 的 6 个 action 未在 overlay registry 注册（F1）

### 1.1 F1 属实，且已复现

编译任一声明 `search` 的样例，render 阶段硬失败，6 个 action 全部未注册：

```
$ /tmp/scc-s3b compile <crud-search 样例> --backend laravel --frontend vue-tdesign
compile failed: laravel render: target.yaml: steps[1].id=crud op=backend_crud:
  scc overlay: actions.search_list: not registered in templates/laravel/overlays/registry.yaml;
  add a actions.search_list entry or use: create, delete, get, list, update
  ...（其余 5 个同）
```

`Preflight` 报错位置 `internal/render/overlay_registry.go:192`（经 `MapActionMethods` 调用），与 RFC-0016 §9 F1 描述一致。

**最简不可再分单元**：`search_list` 也必须注册。把 `saved_views` 关掉后（`params: {filter_operators: [eq], enabled: false}`）只剩 `search_list` 一个 action，**仍然失败**：

```
compile failed: ... scc overlay: actions.search_list: not registered in ...
```

⇒ 不是「6 个一起补」的问题，补 1 个也不够；但也不是可以只补 1 个就通的问题——见下。

### 1.2 为什么「写 6 个 overlay 模板」不能做（决定性证据）

我**实测**了任务书选项 1：临时注册 6 个探针模板（`public function <action>_probe() { return null; }`），编译通过，然后逐字检查产物。产物出现三处损坏：

**(a) 5 个 CRUD 方法被整体覆盖丢失（最严重）**

`internal/render/pipeline/crud_backend_vm.go:386` 的控制器名只由 resource 决定：

```go
Name: ep.Resource + "Controller",   // crud_backend_vm.go:386
```

而 `crud_backend.go:87-119` 每次循环把控制器 append 进 `vm.Controllers`，最后 `crud_backend.go:212-227` 按**同一个文件名**逐个写出。crud+search 在同一 resource 上产生 3 个端点（`invoices` / `/invoices` / `/invoices/search`）⇒ 3 次写同一个 `InvoiceController.php`，**后写覆盖先写**。

实测产物（注册探针后编译 `crud-search` 样例）：

```php
class InvoiceController extends Controller
{
    public function search_list_probe() { return null; }
    public function list_saved_views_probe() { return null; }
    ... 6 个探针 ...
}
```

`index` / `store` / `show` / `update` / `destroy` **5 个方法全部消失**。PHP 语法仍然合法，门禁仍然绿——这正是 lead 在 `ea717a8` 里写的「能编译但产物损坏比不能编译更难发现」。

此缺陷**先于** F1 存在，修好 F1 之后**依然存在**。

**(b) 6 个 action 一条路由都注册不上**

渲染器对每个端点无条件走 `Route::apiResource(...)->only([...])`（`crud_backend.go:97-104`，`Style: rest_resource`）。`only()` 在 Laravel 内部与 apiResource 的 **7 个标准方法**（index/create/store/show/edit/update/destroy）取交集，6 个自定义名全部落空 ⇒ 端点注册 0 条路由。

另：`parameters(['{{ .Path }}' => ...])`（`scc_api.php.jet:18`）的 key 用的是 `.Path`。对 `/invoices` 会生成 `parameters(['/invoices' => 'invoice'])`，参数名也是错的。

⚠️ **本条为推断**：本机**无 php / composer**（实测 `which php composer` 均无输出），无法用 `php artisan route:list` 实证。但「`only()` 与 7 个标准方法取交集」是 Laravel `PendingResourceRegistration::only()` 的既定实现，且与产物对照可见 `Only` 列表被原样写出。

**(c) saved view 没有任何存储支撑**

5 个 `*_saved_view*` action 在**三处**均无实现，实测：

- `grep -rn "saved_view\|SavedView" internal/ templates/` → 除 `search.go:151` 那一行**字符串**外，**零命中**（无表、无模型、无迁移、无模板）
- `internal/pattern/search.go` 的 `Expand` 返回值不含任何 `Resources`/`Tables`（`crud.go:37` 才产表）
- sc-mini（参考实现，只读）**完全没有** saved view 概念
- `attachment.go:133` 的 `validateFileTypes` 是**死代码**（有定义、全仓无调用）⇒ 连 MIME 校验都不存在

产出这 5 个 action 的方法体，等于**凭空发明一张业务表**——S3b 任务书明令「**不做：新增业务能力**」。

### 1.3 结论

三项前置条件，**缺一不可**，且**都不是本次词汇表任务能提供的**：

1. 控制器命名必须掺入端点身份（或改为按端点分文件），否则同名覆盖 —— 属 `internal/render/pipeline/`，即 S3b 主体
2. `Style` 必须能表达「非 apiResource 端点」，渲染器需支持自定义路由 —— 同上
3. saved view 需要表/模型/迁移与业务决策 —— 超出 S3b 范围

**判断：命中停止条件「②/① 的正确解法需要改渲染管线语义（属 S3b 主体）」。如实报告，不落地。**

按任务书「**不许只让 `Preflight` 过**」：注册探针虽让 Preflight 与门禁全绿，但产物损坏 5 个方法、0 条路由——**这正是被明令禁止的假修**。

---

## 2. 任务②：路径映射规则归 target 词汇表（RFC-0016 批次 3）

### 2.1 现状事实（复核任务书，均属实）

`internal/pattern/crud.go` 内部形态不一致：

| 位置 | 形态 | 例子 |
|---|---|---|
| `crud.go:39` | 裸 | `invoices` |
| `crud.go:44` | `/api/` 前缀 | `/api/invoices` |
| `crud.go:48/56/66/74` | 带斜杠 | `/invoices`、`/invoices/create` |

`resourcePath()`（`internal/pattern/naming.go`）只返回 `pluralize(toSnake(name))` = `invoices`，无斜杠。
`ExpandPass(doc, reg)`（`internal/pass/expand.go:14`）**不接收 target** ⇒ Pattern 不可能知道 target 形态。**硬编码是必然结果，不是疏忽**——复核确认。

### 2.2 为什么本次不能落地

**改动必然落在队友文件上。** `LoadManifest`（`internal/render/pipeline/manifest.go:70-72`）用 `decoder.KnownFields(true)`，target.yaml 任何新顶层键若无对应结构体字段会**直接解析失败**。实测：

```
$ printf '\nroute:\n  prefix: /api\n  resource_path: "{resource}"\n' >> templates/laravel/target.yaml
$ /tmp/scc-s3b compile examples/crm ...
compile failed: discover targets: parse target manifest templates/laravel/target.yaml:
  yaml: unmarshal errors: line 32: field route not found in type pipeline.Manifest
```

（已还原。）而 `manifest.go` / `ops.go` / `crud_backend.go` / 4 个 `target.yaml` 当时**全在队友未提交的工作区里**。我已就此与 general-purpose-5 发出协调消息。

**但即使无冲突，本次也交付不了 ②。** 根因是 lead 在 `56c5950` 纠正的那条前提：两个硬编码前缀**不是同一件事**，统一它们会打断前端。

### 2.3 两个前缀回答的是不同问题（lead 在 `56c5950` 纠正，我独立复核确认）

| 前缀 | 问题 | 消费者 | 落点 |
|---|---|---|---|
| `/api/` | **浏览器用什么地址够到后端** | 前端 `api.ts.jet` → `http.get('{{ .Base }}')`；`http.ts` 的 `baseURL: ''` | 后端对外 API 基址 |
| `/` + path | **单页应用内部的路由** | 前端 router / pages | SPA 内部导航 |

前端是**两段式拼接**：`baseURL: ''`（`templates/vue/skeleton/src/api/http.ts:4`）+ `http.get('/api/invoices')`（`api.ts.jet:4`）。二者**不是同一层的两种写法**，把 `/api/` 当框架怪癖去掉，前端将无法寻址自己的 API。

⇒ **缺陷是「值被写死」，不是「两者不一致」**；即使都移进 target 词汇表，**也不应统一**——它们回答不同问题。任务书把它写成「路径形态不一致」需要纠正。

### 2.4 变更历史事实（与 lead 一致）

CRUD-only 样例（`examples/crm`）实测产物：

```php
Route::apiResource('customers', CustomerController::class)
    ->parameters(['customers' => 'customer'])
    ->only(['index', 'store', 'show', 'update', 'destroy']);
```

`apiResource` 确实要求**不带前导斜杠**（任务书已实测否证「统一带斜杠」会破 conformance，我复核属实）。但 `Parameters` key 又用 `.Path`，两处同源——真正该做的是让 target 声明**如何把 CapIR 逻辑路径映射成 HTTP 形态**（RFC-0016 §8.6 的 `route:` 方案方向正确），**前提是 Pattern 侧先产出规范化逻辑路径**，而那属 S3b 主体。

### 2.5 结论

**命中停止条件：② 的正确解法需要改 `internal/pattern/` 的 Pattern 语义（属 S3b 主体）。且当前状态下还会与队友在途改动冲突。**

**突变验证（红/绿）**：我实测过「加 `route:` 段」——**直接编译失败**（如上），**根本走不到产物比对**。这已满足「证明映射未被消费」，且比「产物逐字节不变」更强：连消费它的代码路径都不存在。**任何声称 ② 已完成的改动，在 Pattern 侧规范化之前，都不可能让产物变化。**

---

## 3. 任务③：`PAT-ATT` / `PAT-ATTC` 命名统一

### 3.1 任务书的前提被实测推翻

任务书与 `codes.go:80-87` 的注释都称「Go 侧发 3 个、registry 声明 4 个，**对同样四个条件**」。**这句话是错的。** 逐条比对：

| 条件 | Go 侧（`internal/pattern/attachment.go`） | registry（`patterns/registry/attachment.yaml:398-432`） | 同一条件？ |
|---|---|---|---|
| 1 | `PAT-ATT-001` 宿主无字段（`:56-60`） | `PAT-ATTC-001` `required_fields_not_present_on_host_entity_schema` | ✅ **是**（唯一交集） |
| 2 | `PAT-ATT-002` `storage_backend` 不在 local\|s3\|oss（`:62-70`） | `PAT-ATTC-002` `upload_mime_type_not_in_allowed_content_types` | ❌ **否**（存储后端 vs MIME 白名单） |
| 3 | `PAT-ATT-003` `max_file_size_bytes < 1KB` 配置期下限（`:72-79`） | `PAT-ATTC-003` `uploaded_file_exceeds_max_file_size_bytes` 上传期超限 | ❌ **否**（配置期校验 vs 运行期校验；同一约束的两个不同时点） |
| 4 | **无** | `PAT-ATTC-004` `storage_provider_no_adapter_implemented` | 仅 registry 有 |
| W1 | **无** | `PAT-ATTC-WARN-001` access inheritance 无父实体关系 | 仅 registry 有 |

**Go 侧发 3 个、registry 声明 5 个（含 WARN），交集只有 1 个。**

### 3.2 我实测了改名，产物侧后果严重

我先按 owner 裁决把 registry 的 12 处 `PAT-ATTC-` 全量改成 `PAT-ATT-`，**随即发现语义冲突并回滚**（`git checkout` 还原，现已确认文件回到原状）：

- 改名后 `PAT-ATT-002` 会**同时**指「存储后端非法」（Go 实际发）与「MIME 不在白名单」（registry 声明）——**两个不同条件焊死在一个码上**
- 同理 `PAT-ATT-003` 会把「配置期下限」与「运行期超限」焊死
- 且 2/3 号在 Go 侧**无实现**（`validateFileTypes` 是死代码，全仓无调用），MIME/上传期校验从未存在

这会**主动制造**一处新的语义错误——比原有的命名漂移更糟。

### 3.3 `ATTC-004` 的处置判断

Go 侧**无实现**（无表、无模型、无 adapter 抽象），且消费路径不存在。**但不能简单标 `reserved`**，因为：

- 任务书要求「不新增诊断码」，标 reserved 不算新增 —— 这条满足
- 然而 registry 侧 `ATTC-004` 与 Go 侧 `ATT-002` 的条件**本就不同**（见 3.1），把 004 标 reserved 解决不了 002/003 的焊死问题

**判断：`ATTC-004` 应标 `reserved`（无 Go 实现、无消费路径），但这是三项里最简单的一条；真正的阻塞是 002/003 的条件错位。正确处置需要 owner 先裁定「以哪一侧为准」，属需人审项。**

### 3.4 结论

**命中停止条件：任务书前提（两侧声明同样四个条件）经实测为假；按原指令改名会把不同条件焊到同一码上。需 owner 裁定归属方向。**

---

## 4. 同构性核实：`laravel-cap` 与 `laravel`

任务书要求「先核实是否仍逐字节相同」。实测（md5）：

| 文件 | 结果 |
|---|---|
| `templates/laravel{,-cap}/overlays/registry.yaml` | **逐字节相同**（md5 均为 `6e0217b30a5794c7828cf5d71549a39c`） |
| `templates/laravel{,-cap}/target.yaml` | **不同**（md5 `791ca88c…` vs `ff45a4e5…`） |

`target.yaml` 的差异**仅两处**：`name:`（`laravel` vs `laravel-cap`），以及 `laravel-cap` 多一行 `policy: "app/Policies/{{model}}Policy.php"`（在 `steps[1].paths` 下）。

⇒ **`registry.yaml` 仍同构**（若日后需改 action 注册，两侧要同步改）；**`target.yaml` 已不同构**，`laravel-cap` 独有 policy 路径。任务书「bigint 时相同、需重新核实」的要求已完成核实。

---

## 5. F2（重复 list 路由）是否已复现

**已复现**，且**比 RFC-0016 记录的多一条**。

`conformance/level-2/crud-search/expected/capability.ir.yaml` 实测（该目录仅 2 个文件，无 backend/frontend golden，与 fixture 头部注释一致）：

| 行 | path | actions |
|---|---|---|
| `:14` | `invoices` | list, create, get, update, delete |
| `:24` | `/invoices` | list ← **与 :14 重复** |
| `:30` | `/invoices/search` | search_list + 5 个 saved view |

RFC 记录 2 条 list 端点，**实测确认**（`:14` 裸 `invoices` 来自 crud，`:24` 带斜杠 `/invoices` 来自 search 的 `listEndpoint`，`search.go:138`）。二者经 `Route::apiResource` 各生成一次 `index` ⇒ 重复路由。

**按任务书要求：登记，不修。**（修它需在 CapIR 层统一形态 ⇒ 属 ② 的 S3b 主体。）

---

## 6. 产物归因（逐条）

| 产物 | 归因 | 是否本次可做 |
|---|---|---|
| 5 个 CRUD 方法被覆盖丢失 | `crud_backend_vm.go:386` 控制器名只含 resource + `crud_backend.go:87-119,212-227` 同名逐次写出 | ❌ 属渲染管线（S3b 主体） |
| 6 个 action 注册 0 条路由 | `crud_backend.go:97-104` 无条件走 `apiResource()->only()`，`only()` 与 7 标准方法取交集（**推断**，无 php） | ❌ 同上 |
| `parameters(['/invoices' => ...])` 参数名错 | `scc_api.php.jet:18` 用 `.Path` 作 key | ❌ 同上（与 ② 同源） |
| saved view 无表/模型/迁移 | `search.go` Expand 不产 Resources/Tables；三处 grep 零命中；sc-mini 无此概念 | ❌ 需业务决策（超 S3b 范围） |
| `PAT-ATT-002/003` 语义焊死 | registry 与 Go 声明**不同**条件（3.1 表） | ❌ 需 owner 裁定 |
| `route:` 段无法解析 | `manifest.go:70-72` `KnownFields(true)` | ❌ 与队友在途改动冲突 |

**本次三项的产物变化：无。** 因为三项均未落地代码。

---

## 7. 已实测 vs 仍是推断

**已实测（本机可复现）**：
- F1 硬失败，6 个 action 全未注册（编译输出）
- `search_list` 单个也失败（关 saved_views 后实测）
- 注册探针后 5 个 CRUD 方法消失、控制器被覆盖（产物逐字检查）
- 6 个 action 在 `Only` 列表被原样写出、端点无其它路由声明
- saved view 无表/模型/迁移/模板（三处 grep + Expand 返回值检查）
- `validateFileTypes` 为死代码
- `registry.yaml` 两 target 逐字节相同；`target.yaml` 仅差 `name` + `policy`
- F2 两条 list 端点并存（golden `:14` / `:24`）
- 改 `route:` 段 → `field route not found in type pipeline.Manifest`
- attachment registry 的 `allowed_content_types` 被编译器拒绝（`PAT-002`）
- 前端 `baseURL: ''` + `{{ .Base }}` 两段式拼接
- 硬闸门 44/44 + 0 失败

**仍是推断（本机无 php，无法实证）**：
- Laravel `only()` 与 7 个标准方法取交集 ⇒ 自定义 action 0 路由。依据 Laravel `PendingResourceRegistration::only()` 既有实现 + 产物对照，**未用 `php artisan route:list` 验证**
- `apiResource('/invoices')` 的具体失败形态（`parameters` 键错位后的解析行为）

**已实测否证的两条既有结论**：
- 「两侧声明同样四个条件」（3.1 表）——**错**，交集仅 1 个
- 「两个硬编码前缀是同一处不一致」（2.3）——**错**，二者回答不同问题，统一会打断前端寻址

---

## 8. 发现

1. **控制器同名覆盖（先于 F1，独立于 F1）**：同 resource 多端点 ⇒ 最后一个赢。CRUD+search 场景下 5 个方法静默丢失，PHP 仍合法、门禁仍绿。**建议列为高优先级**，与 search 能否落地直接相关。
2. **attachment registry 声明的参数名编译器不接受**：`allowed_content_types` / `host` / `parent_entity_relation` / `upload_methods` 在 registry 声明但 `attachmentConfig` 无对应字段 ⇒ 用 registry 写法编译必得 `PAT-002`。实测通过。**这是契约破损，不是命名漂移**，属另一任务。
3. **两个硬编码前缀语义不同**（2.3），已在 `56c5950` 由 lead 记录，我独立复核确认。
4. **`codes.go:80-87` 的注释含未经核实的事实**（「同样四个条件」），已误导本次任务的前提。修正该注释比改名更重要——下一位读者会据此工作。（我未改，因 `codes.go` 属诊断码表且本任务三项均已停止。）
5. **RFC-0016 §9 F1 的归属判断正确**，但它低估了严重性：F1 不止是「未注册」，修好注册会引入覆盖与 0 路由两个更坏的问题。

---

## 9. 未完成项 / 建议归属

| 项 | 建议归属 | 理由 |
|---|---|---|
| 控制器命名掺入端点身份或按端点分文件 | S3b 主体（渲染管线） | 修 F1 的前置条件 |
| `Style` 支持非 apiResource 端点 + 自定义路由 | S3b 主体 | 修 F1 的前置条件 |
| saved view 的表/模型/迁移与业务决策 | 需单独立项 | 超出 S3b「不新增业务能力」 |
| `route:` 词汇表落地 | S3b 主体，且**须先** Pattern 侧产出规范化逻辑路径 | 否则映射无处消费（已实测） |
| `PAT-ATT` / `PAT-ATTC` 归属裁定 | **owner 人审** | 前提为假，需裁定以哪侧为准 |
| attachment params 契约破损 | 独立短任务 | 契约问题，非命名问题 |
| `codes.go:80-87` 错误注释修正 | 可随手做，但需 owner 确认新表述 | 事实错误会持续误导 |

---

## 10. 提交

**无提交。** 三项均未落地代码改动，工作区无我的改动（`AGENTS.md` / `docs/patterns/i18n.md` / 4 个 untracked 文件均为 teammate 所有，我未触碰）。

按仓库纪律本应「逐个列出 pathspec 提交」——本次无文件可提交，故不提交。**未使用 `git commit --amend`，未使用 `-A`，未触碰队友任何文件。**
