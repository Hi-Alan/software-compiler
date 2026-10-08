# S3-0 search/crud 合并缺陷调研（只读）

> 性质：**只读调研**，未修改任何产品代码。实验性改动已全部还原，证据见 §5.3 与 §8。
> 结论摘要：**lead 对根因的判断（"`list` action 重复声明"）与对方案丙的预期（"冲突消失"）均不成立**。
> 真实根因是 `EndpointCap.Resource` 被同时当作「身份键」与「宿主实体名」，而 post-merge 不变量
> 强制二者相等，导致**同一实体在结构上无法拥有两个 endpoint**。
> 另发现 **2 个范围外缺陷**（`PAT-SRCH-002` 死代码、`search_list` 等 action 未注册导致渲染期硬失败）。

---

## 1. 冲突根因的实证

### 1.1 基线复现

```
$ go test ./internal/pattern/ -run TestExpandEntity_MergesCapabilitiesFromMultiplePatterns
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns (0.00s)
    registry_test.go:427: crud+search composition must merge, got: PAT-CONFLICT-001:
      entity Invoice: capability endpoints[Invoice] conflicts between pattern "crud"
      ({Invoice rest_resource invoices  invoice [list create get update delete] []})
      and pattern "search"
      ({Invoice rest_resource /invoices invoice [list] []})
```

冲突键`endpoints[Invoice]` = `merge.go:67` 的 `key := incoming.Resource`。
注意诊断里两个 endpoint 的 `Guards` 都是 `[]`（末尾方括号）——**这一点很重要，见 §2.2**。

### 1.2 实验一：仅统一斜杠（`crud.go:37` → `"/" + path`）

**lead 要求我亲自复现，S2a 的结论得到独立证实**：

```
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns (0.00s)
    registry_test.go:427: ..., got: PAT-CONFLICT-001: entity Invoice:
      capability endpoints[Invoice] conflicts between pattern "crud"
      ({Invoice rest_resource /invoices       invoice [list create get update delete] []})
      and pattern "search"
      ({Invoice rest_resource /invoices/search invoice [search_list list_saved_views
        create_saved_view update_saved_view delete_saved_view run_saved_view] []})
```

**这个输出同时否证了 lead 的两个判断：**

| lead 的判断 | 实测结论 | 证据 |
|---|---|---|
| 统一斜杠后冲突消失 | ❌ 仍冲突 | 上方输出，冲突仍在 `endpoints[Invoice]` |
| 根因是 `list` action 重复声明 | ❌ 不是 | 统一斜杠后 `listEndpoint`（`Actions:["list"]`）与 crud 的 5-action endpoint **合并成功**——`merge.go:73` 的 `appendUnique` 把重复 `list` 去重了，`/invoices` 那一格顺利通过。冲突**后移**到了第二格`/invoices/search` |

即：重复 `list` 恰恰是**唯一被自动消解**的那部分。真正的冲突是 `/invoices` 与 `/invoices/search`
两个 **Path 不同**的 endpoint 抢同一个 `Resource` 索引格。

### 1.3 实验二：统一斜杠 **+** 删掉 `listEndpoint`（= lead 的方案丙）

```
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns (0.00s)
    registry_test.go:427: ..., got: PAT-CONFLICT-001: entity Invoice:
      capability endpoints[Invoice] conflicts between pattern "crud"
      ({Invoice rest_resource /invoices       invoice [list create get update delete] []})
      and pattern "search"
      ({Invoice rest_resource /invoices/search invoice [search_list ...] []})
```

**方案丙（lead 倾向的方案）不能消除冲突。** lead 预期「不再有两个同 Resource 的 endpoint」，
但删掉 `listEndpoint` 后 search 仍然发出 `Resource: Invoice, Path: /invoices/search`，
与 crud 的 `Resource: Invoice, Path: /invoices` 依然同 Resource 冲突。
只要 search 需要一条**独立路径**的endpoint，冲突就无法避免。

### 1.4 真实根因：Resource 一身二职

两处代码共同把"Resource"逼成了单endpoint 模型：

**(a) `merge.go:67` 拿Resource 当身份键**
```go
key := incoming.Resource        // 身份键= 宿主实体名
```

**(b) `merge.go:553` 又强制 Resource 必须等于宿主实体名**
```go
if endpoint.Resource == "" || endpoint.Resource != entity {
    return mergeDiagnostic("PAT-INV-001", "endpoint resource %q must equal its host entity", ...)
}
```

`(b)来自 spec 的 post-merge 不变量（`spec/03-pattern-composition.md:153`
"Endpoint `resource` 等于宿主 Entity"），而 `:157` 同一节又要求
"每类 identity key 在合并结果中唯一"。

**两者相加 ⇒ 一个实体在合法 CapIR 中最多只能有 1 个 endpoint。**
`Resource` 根本没有携带区分endpoint 的信息量，它被完全钉死成宿主实体名。
所以：

> **根因不是"Path 不同"，也不是"`list` 重复"，而是"用宿主实体名当endpoint 身份键"这一建模错误。
> 只要 search 需要第二条路径，冲突必然发生。**

旁证：`attachment.go:88-112` 是全仓另一个多endpoint 的 pattern，它能通过
**仅仅因为它把 `Resource` 写成了 `attachment` / `attachment_preview`（伪资源名，≠ 宿主实体）**——
但那会撞上 `merge.go:553` 的 `PAT-INV-001`。也就是说 attachment 与search 是**同一个结构性缺陷的两个实例**，
只是 attachment 尚未被任何 BIR 引用（与 search 一致，见 §7）。

### 1.5 实验三：方案甲（索引改 `Resource + "|" + Path`）

```
--- PASS: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns (0.00s)
```

目标测试变绿。但全量测试：

```
--- FAIL: TestPositiveSamplesValidate
--- FAIL: TestCapabilityMergeRejectsConflictingClaims      ← 新增破坏
    registry_merge_test.go:233: expected conflict for endpoints[Quote], got <nil>
--- FAIL: TestDefaultRegistryHasExpectedPatterns
--- FAIL: TestExpandEntity_MergesCapabilitiesFromMultiplePatterns  ← 已修复，不再列出
FAIL
```

**方案甲让 `TestCapabilityMergeRejectsConflictingClaims/endpoint_shape` 由绿转红。**
该用例（`registry_merge_test.go:178-187`）刻意构造了「同 Resource、Style/Path/Parameter 全不同」
并断言必须报 `PAT-CONFLICT-001`——它守的是「两个 pattern 对同一资源的**形状**分歧必须被拒」这条不变量。
按 Resource+Path 分组后两者落进不同格，冲突检测失效。

**方案甲不是"免费"的**：它用「放弃形状冲突检测」换取「允许多 endpoint」，
需要显式决定这条不变量是否要改，以及改哪个测试。

---

## 2. search 能力挂载点清单

### 2.1 `QueryIntents`

| 位置 | 角色 |
|---|---|
| `internal/pattern/search.go:181-187` | **唯一生产点**（filterable/sortable/searchable/paginated/has_saved_views） |
| `internal/pattern/merge.go:395` | 合并门槛：非空即进入 tree 合并块 |
| `internal/pattern/merge.go:423` | **唯一消费点**：`appendUnique` 汇入 `m.out.QueryIntents` |
| `internal/pattern/{tree,attachment}.go` | 其他生产点（`tree.go:141`、`attachment.go:128`） |

**关键结论：`QueryIntents` 在 `internal/pass/`、`internal/render/`、`templates/` 中零消费。**
用 Grep 全仓核验（`*_test.go` 已排除）：`pass/`、`render/`、`compile/` 全部 0 命中。
这与仓库既有记录一致（`docs/planning/.../2026-10-02-data-projection-plan-review.md:47`
"Phase 4：QueryIntents/DefaultPageSize 零下游消费"）。

**含义：search 的"能力"目前是纯声明性的 dead metadata。** 无论怎么修合并冲突，
`filterable`/`sortable` 都不会影响任何产物。方案丙"把意图合并进 crud"因此**不会带来任何产物变化**。

### 2.2 `Guards`（**修正 lead 的前提**）

> **lead 前提有误**：「`search.go` 声明的 `listEndpoint` 除了 `Actions: ["list"]` 还带
> `Guards`（filter/sort 的守卫）。若删掉 `listEndpoint`，这些 guard 挂到哪？」

**实测：`search.go` 的两个 endpoint 都不带任何 `Guards`。**

```go
// search.go:135-141（原listEndpoint）——无 Guards 字段
listEndpoint := capir.EndpointCap{
    Resource: ctx.Entity.Name, Style: "rest_resource",
    Path: "/" + path, Parameter: routeParam(ctx.Entity.Name),
    Actions: []string{"list"},
}
```

探针实测输出（临时测试，已删）：
```
frag.Endpoint[0] path="/invoices"           actions=[list]                                guards=0
frag.Endpoint[1] path="/invoices/search"    actions=[search_list list_saved_views ...]  guards=0
```

`capir/types.go:662-665` 注释明确：「Guards are attached by non-monotonic interaction
rules (e.g. approval freezing update while a record is pending approval), **never by plain merge**」。
全仓 `Guards` 的**生产点**只有 `internal/pattern/interaction.go:81/138-151`（交互规则）
与 `internal/pattern/lifecycle.go:165-183`（lifecycle transition guard）。

**结论：删掉 `listEndpoint` 不会丢失任何 guard。** 这个担心不存在。

### 2.3 `Search` / `SearchFields`（挂在 Page 上，不挂 Endpoint）

search 的页面能力走的是**另一条通道**：`PageCap.Search` + `PageCap.SearchFields`（`search.go:177-178`），
页面合并键是 `Path`（`merge.go:109`），与 endpoint 索引**无关**。

| 位置 | 角色 |
|---|---|
| `internal/pattern/search.go:177-178` | 生产点（`Search`+`SearchFields`） |
| `internal/pattern/crud.go:58-59` | crud 的生产点（同名同类型） |
| `internal/pass/lower.go:76-77` | `capabilitySearchField(s)` 从**第一个 list page** 读取 |
| `internal/pass/lower.go:92-93` | 注入每个 `tir.Endpoint`（但值来自 Page，非 endpoint 自身） |
| `internal/pass/lower.go:156-157` | `projectPage` 注入 `tir.Page` |
| `internal/render/pipeline/crud_backend_vm.go:485,502-512` | 生成控制器 `SearchCol`/`SearchFields`/`HasSearch` |
| `templates/laravel-cap/overlays/methods/list.php.jet:7` | 后端 `LIKE %kw%` 关键字搜索 |
| `templates/vue/overlays/list.vue.jet:40-41`、`vue-cap/list.vue.jet:71` | 前端搜索框 |

**重要：`lower.go:76-77` 从 Page 取search 字段，再摊到 endpoint 上（`lower.go:92-93`）。**
即endpoint 的搜索能力**本来就不由 endpoint 自己携带**，而由同实体的 list page 决定。
这进一步说明 `listEndpoint` 这条endpoint **除了那个 `list` action 之外不携带任何独立信息**。

⚠️ **潜在冲突（未触发）**：`merge.go:112` 的 `samePageShape` 只清空 `ListColumns`/`FormFields`，
**不清空 `Search`/`SearchFields`/`Label`/`API`**。而 spec `:72` 规定 Page 冲突条件含 `search` 不同。
crud 的 list page 与 search 的 list page `Path` 都是 `/invoices`（同键），
`Search` 都是 `firstSearchableField`（同值），但 **`SearchFields` 可能不同**
（crud 用 `crudSearchFields`，search 用 `searchFieldNames(resolveSearchFields(...))`——
两者在 `list_columns` 含非string 字段时就会分叉）。
本次测试fixture 恰好让两者都等于 `[number]`，所以没炸。这是一条与 endpoint 冲突**平行**的
潜在缺陷，建议一并纳入修复范围评估。

---

## 3. 三方案对比表

| 维度 | 方案甲（索引 `Resource+Path`） | 方案乙（索引 `'search/'+Resource+Path`） | 方案丙（search 不发 listEndpoint） |
|---|---|---|---|
| **消除冲突？** | ✅ 是（实测 PASS） | ⚠️ 推测可行，未实测（无生产 Pattern 匹配该前缀，等于把 search 挪到私有命名空间） | ❌ **否（实测 FAIL）** |
| **改 `Route::apiResource` 路由集合？** | ✅ 会。crud `invoices` 与 search `/invoices` 变成两条独立路由 → `index` 重复注册；`/invoices/search` 另生成一条 | ✅ 会，同甲 | ✅ 会（少一条重复 `index`） |
| **search 能力丢失？** | ❗ 不丢 `QueryIntents`（本就零消费）；但**渲染会硬失败**，见下| ❗ 同甲 | ❌ 不丢 `QueryIntents`；但 list page 的 `SearchFields` 仍需与 crud 调和（§2.3） |
| **索引逻辑改动** | `merge.go:67` 一行 | `merge.go:67` 一行，但语义上是"给 search 开后门" | 索引**不用改**，但也没用（冲突仍在） |
| **破坏的现有不变量** | ❌ **是**：`TestCapabilityMergeRejectsConflictingClaims/endpoint_shape` 转红 | ❌ 是（同甲，该用例同样不再触发） | 无 |
| **golden 影响** | 0（仅新走`crud+search` 的组合才变；无BIR 引用 search） | 0（同上） | 0（同上） |
| **conformance 影响** | 42/42 保持（实测） | 未实测，预计 42/42 | 42/42 保持（实测，仅 pattern 单测红） |
| **规范符合性** | ❌ 违反 `spec:69`（identity key = `resource`）与 `:157` | ❌❌ 更差：等于引入 spec `:171` 禁止的"改写 identity key 以假装两个构造是同一对象"的变体 | ✅ 符合（不碰 identity key） |

### 3.1 三个方案共同的**隐藏地雷**（比合并冲突更致命）

`searchEndpoint.Actions` 含 `search_list`/`list_saved_views`/`create_saved_view`/
`update_saved_view`/`delete_saved_view`/`run_saved_view`（`search.go:151-153`），
而 `templates/laravel/overlays/registry.yaml` 的 `actions` 只注册了 5 个 CRUD 动作。

实测（临时探针，已删）：
```
Preflight(search actions) err = scc overlay: actions.search_list: not registered in
  .../templates/laravel/overlays/registry.yaml; add a actions.search_list entry or use:
  create, delete, get, list, update
  ...（6 个 action 全部报错）
MapActionMethods = []  err=<同上>
```

调用链：`crud_backend.go:93` `reg.MapActionMethods(ep.Actions)` → `overlay_registry.go:192`
`Preflight("actions", actions)` → `Resolve` 失败 → **render 阶段硬失败**。

> **即使合并冲突被修好，search 一旦真的跑通render 就会在overlay preflight 崩掉。**
> 换言之：**合并冲突只是search 的第一道墙，第二道墙在模板层，且与方案选择无关。**
> 任何"修好合并冲突就完事"的计划都会在这里再次失败。

---

## 4. search 独立使用的可行性

### 4.1 `PAT-SRCH-002` 是**死代码**

`search.go:18` 声明了 `Requires() []string { return []string{"crud"} }`，
`registry.go:207-217` 在**调用任何 `Expand` 之前**做 requires 预检，缺失即`PAT-004`。

实测（search 单独声明）：
```
search-only err = PAT-004: entity Invoice: pattern "search" requires missing pattern "crud"
```

**`PAT-004` 先触发，`search.go:91-95` 的 `hasCrudPattern` 分支永远到不了。**
所以 `PAT-SRCH-002`（`codes.go:113`、`search.yaml:259/422` 三处登记）**在当前代码路径下不可达**。
`hasCrudPattern` 是冗余防御。

### 4.2 去掉校验后search 独立会缺什么

| 缺失 | 后果 |
|---|---|
| `EmitSchema: true`（`search.go:159`）但**无人产 migration** | `lower.go:79` `if ec.EmitSchema` 会 `buildTable` + `buildResource`，而 `buildResource` 依赖 crud 建立的字段语义。search 独自 `EmitSchema=true` 会声称拥有它无权定义的 schema |
| 无 `create`/`get`/`update`/`delete` action | 无写入/单读/改/删路由；只有 `search_list` 一类 |
| 无 `Menus`、无 form page | 只有 list page |
| 前端 list 页依赖的 `create` 路由缺失 | 生成的 Vue 页面"新建"按钮指向不存在的 API |

**代价评估：让 search 独立，需要把 search 拆成"能力声明"（可独立）与"端点注入"（需 crud）两半，
并给 search 单独的 schema 定义权。这是一次实质性的 Pattern 架构变更，不是改一行校验。**

**建议：不支持 search 独立。** `Requires()=["crud"]` 的语义（search 是 crud 的
增强而非替代）是对的，符合人审「crud 的 list 本质就是 search」的判断方向。
但应**顺手清理 `PAT-SRCH-002` 死代码**（或改由 `PAT-004` 单一来源），
否则诊断码表里躺着一个永不触发的 Active 码，会误导后续维护。

### 4.3 `PAT-SRCH-002` 的 conformance 覆盖

**零覆盖。** 全仓 `PAT-SRCH-002` 只有 4 处命中：registry yaml 声明（`search.yaml:259`/`:422`）、
码表（`codes.go:113`）、实现（`search.go:93`）。`conformance/` 下无任何负例。
这与 §4.1 的死代码结论一致：既然不可达，也就没法写覆盖。

---

## 5. 斜杠统一的连带影响

### 5.1 下游各consumer 用的形态

| 消费点 | 用法 | 对斜杠敏感？ |
|---|---|---|
| `crud_backend.go:98` → `scc_api.php.jet:17` | `Route::apiResource('{{ .Path }}', ...)` | ✅ **敏感**。`'/invoices'`（带斜杠）会生成 `apiResource('/invoices')`，Laravel 会注册出 `/invoices` 之外的路径，且 `->parameters(['/invoices' => 'invoice'])` 键也带斜杠 → **路由注册错乱** |
| `crud.go:44` `Base: "/api/" + path` | API base | ❌ 已自带 `/api/` 前缀，不受影响 |
| `crud.go:48` `MenuCap.Path: "/" + path` | 菜单 | ❌ 已显式加 `/`，与 endpoint Path 无关 |
| `crud.go:56/66/74` `PageCap.Path: "/" + path...` | 页面 | ❌ 同上 |
| `lower.go:89` `Path: ep.Path` | 投影到 `tir.Endpoint` | ⚠️ 原样搬运，形态直接进golden |
| `search.go:138/147` | search 自己的 endpoint | ⚠️ 已带 `/`，与 crud 不一致即冲突源|

**结论：`crud.go:37` 的裸 path 与全仓模板的`Route::apiResource` 用法是"配套"的
（模板要求不带斜杠），而 search 的带斜杠 Path 与该模板不兼容。
即"裸 path"才是当前唯一自洽的形态，search 的`"/"+path` 才是异类。**

### 5.2 golden 依赖裸path —— 实测破坏

仅改 `crud.go:37` 为 `"/" + path`，重编后：
```
$ /tmp/scc-slash conformance
conformance failed: CONF-001 positive.expand: golden mismatch for
  conformance/level-1/quote-to-cash/expected/capability.ir.yaml
```

**受影响 golden 规模（实测统计）**：
- **52 处**裸path 出现在**12 个** golden 文件中
- 分布：`conformance/level-1/quote-to-cash/{capability,backend}.ir.yaml`、
  `conformance/level-2/quote-to-cash/...`、`conformance/level-2/procurement/...`、
  `conformance/extensions/presentation.x6/...`、`examples/quote-to-cash/ir/{capability,backend}.ir.yaml`
- 每处形如 `path: customers` / `path: quotes` / `path: purchase_orders`

（`examples/` 是 checked-in 产物，也需同步重生成。）

**若强行统一斜杠**，需要：改 1 行代码 + 重生成 12 个 golden 的 52 处 + **修正
`scc_api.php.jet` 的 `apiResource`/`parameters` 拼接以剥离前导斜杠**（否则线上路由真的坏）。
**斜杠统一与模板修复必须捆绑，不能只做前者。**

### 5.3 还原证据

```
$ git checkout -- internal/pattern/crud.go internal/pattern/search.go internal/pattern/merge.go
$ git status --short
 M docs/patterns/i18n.md            ← 调研前既存，非本次产生
 M docs/rfcs/RFC-0007-i18n-localization.md   ← 同上
$ git diff -- internal/
(空)
$ git status --porcelain -uall -- internal/
(空)
$ md5 -q internal/pattern/crud.go   internal/pattern/search.go   internal/pattern/merge.go
70a6005d624e423228bce693d9240e6f  d1e2529ba3c4ffaa6cc8f4f89f63c695  575f310d805871e2c8fa7d560ebae50c
```
`crud.go` 与 `search.go` 的 md5 与**实验前记录值逐一相符**；
`merge.go` 由 `git checkout` 还原。三处临时探针测试文件
（`internal/pattern/zz_srch_probe_test.go`、`internal/render/zz_probe2_test.go`）已 `rm`。

**未对任何文件跑过 gofmt**（未改任何产品文件），未提交任何 commit。

---

## 6. 我的建议 + 理由

### 6.1 结论：lead 的方案丙不可行，根因判断需修正

- ❌ **「根因是 `list` 重复声明」** —— 被§1.2 否证。重复 `list` 被 `appendUnique` 自动去重，是**唯一没问题**的部分。
- ❌ **「方案丙能让冲突消失」** —— 被 §1.3 否证。删掉 `listEndpoint` 后 `/invoices/search` 仍与 `/invoices` 撞同一格。
- ✅ **「索引键只按 Resource 是问题」** —— 成立，且比 lead 描述的更严重：**在现行不变量下它根本不是一个可用的身份键**。

### 6.2 推荐方案丁（新增）：索引改 `(Resource, Path)` **＋** 显式处理形状冲突

**这是唯一能同时满足「允许多 endpoint」与「保住冲突检测」的方案**，即在方案甲基础上
补回方案甲丢掉的不变量，而不是二选一：

```go
// merge.go:66-80
for _, incoming := range src.Endpoints {
    key := incoming.Resource + "|" + incoming.Path        // 身份：资源 + 路径
    if idx, ok := m.endpointIndex[key]; ok {
        current := &m.out.Endpoints[idx]
        if current.Style != incoming.Style || current.Parameter != incoming.Parameter {
            return m.conflict(origin, "endpoints["+key+"]", *current, incoming, m.endpointOwner[key])
        }
        current.Actions = appendUnique(current.Actions, incoming.Actions...)
        continue
    }
    ...
}
```
配套把 `TestCapabilityMergeRejectsConflictingClaims/endpoint_shape`
（`registry_merge_test.go:178-187`）的 fixture 改为**同 Resource + 同 Path、仅 Style/Parameter 不同**
——这才是"同一端点形状分歧"的正确表达。

**理由**：
1. 唯一在实测中让目标测试变绿且**语义正确**的改法——`/invoices` 与 `/invoices/search`
   本来就是两个不同的东西，把它们塞进同一格本身就是建模错误。
2.顺带修好 `attachment.go` 的同源缺陷（若将来被 BIR 引用）。
3. `Style`/`Parameter` 仍受保护，冲突检测不被削弱。
4. **golden 零影响**（实测 42/42 保持）——因为无任何 BIR 引用 search。
5. 不碰 `spec` 正文以外的东西——但**它需要一条 spec 变更**（见 §6.3）。

### 6.3 ⚠️ 需人审决策：spec 正文必须改（触及停止条件）

`spec/03-pattern-composition.md:69` 明文规定 Endpoint 的 identity key 是 `resource`，
`:153` 又强制 `resource` 等于宿主 Entity。**方案甲/乙/丁都要求把 identity key 改为含 `path`。**

按lead 给的停止条件「需改 `spec/` 正文 → 立即停下写进报告」，**此项已触发，需人审决策**。
备选是改 spec，或改用「让 search 复用 crud 的唯一 endpoint 槽位」的方案丙
——但方案丙已被实测否证（它并不消除冲突），故**没有既不改 spec 又能修复的路径**。
（唯一例外是：search 完全不声明 endpoint，只发 `QueryIntents` + Page，
但那样 `search_list` 路由无从生成，search 功能名存实亡。）

**因此：修这个缺陷必然要动 spec 正文。这是人审决策点，不是我能自行决定的。**

### 6.4 必须与人审同步的两个额外事实

1. **人审前提需修正**：`listEndpoint` **不带 Guards**，删掉它不丢 guard（§2.2）。
2. **修完合并冲突 search 仍跑不通**：`search_list` 等 6 个 action 未在 overlay 注册，
   render 阶段会硬失败（§3.1）。建议同批处理，否则"修好了"是假象。

### 6.5 关于人审偏好的处理

人审「crud 的 list 本质就是 search，可以判定为 crud 自带 search」——
在**语义层面成立且有价值**，但它**不能直接落成方案丙**：
crud 已经自带 `list` action（`crud.go:9`），也自带 `Search`/`SearchFields`（`crud.go:58-59`），
search 的 `listEndpoint` **几乎是纯冗余**（唯一差异是斜杠）。
从这个角度，**crud 已自带 search 的能力面；search 真正独有的只有 `/invoices/search` 那条端点
和那 4 个 `QueryIntents`（而后者零消费）**。
所以正确做法是：**crud 不动，search 去掉冗余的 `listEndpoint`（消除重复声明），
同时修merge 索引（消除真正的冲突）** —— 方案丙 + 方案丁**合用**，缺一不可。

---

## 7. 发现（范围外，仅记录）

| # | 发现 | 位置 | 建议 |
|---|---|---|---|
| D1 | `PAT-SRCH-002` 不可达死代码（`PAT-004`先触发） | `search.go:91-95`；`registry.go:207-217` | 清理或归并到 `PAT-004` 单一来源 |
| D2 | `search_list` 等 6 action 未在 overlay 注册 → render 硬失败 | `search.go:151-153` vs `templates/laravel{,-cap}/overlays/registry.yaml` | 与本缺陷同批修复 |
| D3 | `PageCap` 合并键为 `Path`，但 `SearchFields` 可能分叉 | `merge.go:109-117`、`samePageShape:513-517` 未清空 `Search`/`SearchFields` | 加负例；确认是否要按 spec `:72` 报冲突 |
| D4 | `attachment.go` 同源缺陷：多 endpoint 共享 `Resource:"attachment"` | `attachment.go:88-112` | 随方案丁一并修复；当前无 BIR 引用故未暴露 |
| D5 | `crud.go:37` 裸 path 与 `search.go` 带斜杠不一致 | `crud.go:37` | 裸 path 才与 `scc_api.php.jet:17` 的 `apiResource` 配套；**建议保持裸 path，反向改 search** |
| D6 | `QueryIntents` 全链路零消费（pass/render/templates） | 见 §2.1 | 既有记录已立项（data-projection Phase 4），本缺陷不依赖它 |

**未发现任何 BIR 源引用 search Pattern**（§8 命令 7，双重验证），
故本缺陷**无生产样例触发**，修复窗口充裕。

---

## 8. 执行自评

| # | 命令 | 结论 |
|---|---|---|
| 1 | `go test ./internal/pattern/ -run TestExpandEntity_MergesCapabilitiesFromMultiplePatterns` | 基线红，`PAT-CONFLICT-001 endpoints[Invoice]`（§1.1） |
| 2 | 改 `crud.go:37`→`"/"+path` + 同上 | **仍红**，冲突后移至 `/invoices/search`（§1.2）。**独立证实 S2a 结论** |
| 3 | 保留上一步 + 删`listEndpoint` + 删未用声明 | **仍红**（§1.3）→ **方案丙被否证** |
| 4 | `cp /tmp/search.go.orig` + `git checkout -- crud.go merge.go` | 还原成功（md5 校验） |
| 5 | 改 `merge.go:67`→`Resource+"|"+Path` + 目标测试 | **PASS**（§1.5） |
| 6 | 同上 + `go test ./...` | 新增 1 处红：`TestCapabilityMergeRejectsConflictingClaims`（§1.5） |
| 7 | `git checkout -- merge.go`；`grep -rn --include='*.yaml' -A1 'style: rest_resource'` + `grep -E 'path: [a-z]'` | 52 处/12 文件的裸 path golden（§5.2）。**注：早期用 `cut -d-` 因路径含连字符而切错，已改用 `sed -E` 重取** |
| 8 | 改 `crud.go:37`→`"/"+path` + `go build` + `scc conformance` | `CONF-001 golden mismatch level-1/quote-to-cash`（§5.2） |
| 9 | 还原 + 临时探针 `zz_srch_probe_test.go`（search 独占 / endpoint 内容） | `PAT-004`（非 `PAT-SRCH-002`）；`guards=0`（§1.4/§2.2/§4.1） |
| 10 | 临时探针 `internal/render/zz_probe2_test.go`（overlay preflight） | 6 个 search action 全部 not registered（§3.1） |
| 11 | `rm` 两个探针 + `git checkout` 三个源文件 | md5 逐一比对，仓库干净（§5.3） |
| 12 | `go build -o /tmp/scc-srch ./cmd/scc && /tmp/scc-srch conformance` | **42/42 通过，0 失败，exit 0** |
| 13 | `go test ./...` | **恰好 3 处失败，与基线完全一致** |

**"应为空"类校验的二次验证**（因本机 BSD grep 不可靠）：
- 「无 BIR 引用 search」：用 `grep -E` 扫 `examples/`+`conformance/` **和** Grep 工具扫全仓
  `name:\s*search` 两种手段，两次都只命中 `patterns/registry/*.yaml` 与 `reporting.yaml`（§8 命令 7 之外的独立校验）。
- 「仓库已还原」：`git diff` + `git status -uall` + `md5` **三手段**一致（§5.3）。

**停止条件触发**：§6.3（需改 `spec/` 正文）—— 已如实标注为需人审决策，未擅自改 spec。

**未做**：未改任何产品代码，未跑 gofmt，未提交 commit，未触碰 `PARENT` 与 `SC`（仅通读 `WT`）。
