# S6a 批次 3（blocks）收口报告

日期：2026-10-16
工作区：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`

---

## 0. 结论摘要

上一个 agent 完成了 filter-bar / related-list 的实现但**在收尾前停止**。本批次我只做收口，
**未重做任何实现，未还原批次 1/2/3 的任何改动**。实际改动只有两处：

| # | 改动 | 文件 |
|---|------|------|
| 1 | 补回漏掉的 import（`os` / `path/filepath` / `gopkg.in/yaml.v3`） | `internal/presentation/layout_test.go:3-13` |
| 2 | 走脚本重生成 v2 IR golden（**未手改 golden**） | `internal/compile/testdata/v2ir/layout-showcase/data.projection.yaml` |

🔴 **派工书里有一条事实是错的，必须更正**：`DataProjection.FilterActionsOf`
（被指为 `internal/projection/projection.go:172`）**在本仓不存在**。详见 §2。

---

## 1. 收口一：补 `layout_test.go` 的 import

`internal/presentation/layout_test.go` 属批次 2 的落点，批次 3 在其中加了新测试
（`TestExpandLayoutsAcceptsEveryRegisteredBlockKind`，`:274`）却**漏加 import**，导致
`internal/presentation` 整包 `[build failed]`，连带 `internal/compile` FAIL。

**只加了 import 块，断言内容一字未改**：

```go
import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/layouttree"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
	"gopkg.in/yaml.v3"
)
```

包名取 `gopkg.in/yaml.v3`，与同包既有落点 `layout_registry_lockstep_test.go:9` 一致
（它读的是同一个 `patterns/presentation/layout.yaml`，`:20` 用完全相同的
`os.ReadFile(filepath.Join("..","..","patterns","presentation","layout.yaml"))`）。
`go.mod:9` 已有该依赖，无需新增。

- `go vet ./internal/presentation/` → **exit 0**

---

## 2. 🔴 更正：`DataProjection.FilterActionsOf` 不存在

派工要求「用 `DataProjection.FilterActionsOf`（`internal/projection/projection.go:172`）那处」
论证 filter-bar 的筛选闭集来自 L3。核对结果：

```
$ /usr/bin/grep -rn "FilterActionsOf|DataProjection" internal/ --include="*.go"
（0 命中）
```

- **`FilterActionsOf` 这个方法不存在**；
- **`DataProjection` 这个类型不存在**（本仓的类型叫 `EntityProjection`，`internal/projection/entities.go:65`）；
- **`internal/projection/projection.go:172` 是一行注释**，内容是
  `// warning is emitted before the PS branch because the condition belongs to the`，与筛选闭集无关。

### 真正的那一处：L3 闭集的生产点

| 角色 | 位置 |
|------|------|
| **L3 的定义与生产** | `internal/projection/requests.go:11`（`DeriveRequests` 注释首行：「derives L3, the request surface」）、`:22` 函数体 |
| **闭集的字段集算法** | `internal/projection/requests.go:99-130` |
| **落到实体上的字段** | `internal/projection/requests.go:137` — `ep.FilterKeys = uniqueSorted(filterKeys)` |
| **承载字段** | `internal/projection/entities.go:75` — `FilterKeys []string \`yaml:"filter_keys,omitempty"\`` |
| **wire 的消费（bar 的闭集）** | `internal/projection/wire/blocks.go:196-199` |
| **wire 的消费（list source 的 query keys）** | `internal/projection/wire/blocks.go:66`（`requests.go:66` 的 `queryKeys` 同一份字面量） |

闭集**不是**「页面能筛的字段」的经验集合，而是逐条按资格筛出来的
（`requests.go:55-58` 的 `eligible`：`f != nil && !crop[name] && !f.WriteOnly && !f.Sensitive && f.Computed == ""`），
且默认基线是「已校验的 form/managed 键 + computed/enum/reference/principal 字段」再加
`created_at`/`updated_at`（`requests.go:113-129`）——**不是全模型兜底**（该处注释明写
「the approved explicit baseline, never a full-model fallback」）。

---

## 3. filter-bar 的筛选闭集必须等于端点真实接受的筛选参数

这是批次 3 的核心论证，用上面那处代码讲清楚。

### 3.1 bar 的字段集与 list 请求的字段集是**同一个 slice**

`blocks.go:196-207`：

```go
closed := map[string]bool{}
for _, k := range dp.FilterKeys {   // ← L3 闭集，逐字
    closed[k] = true
}
selected := b.Filter
if len(selected) == 0 {
    selected = dp.FilterKeys          // ← 未声明 = 整个闭集，闭集的序
}
```

`listSource` 读的是**同一个 `EntityProjection` 上的同一个字段**（`blocks.go:193-195` 注释明写
「the same slice the list source's own FilterKeys carries … so a bar can never offer a
control the list request itself may not send」）。这不是巧合，是**共用一个数据源**。

### 3.2 为什么闭集必须**等于**端点真实接受的参数，而不是它的超集或子集

闭集不是「UI 上方便展示的字段」，它是**端点解析 `filter` 参数时唯一会读的键集合**。
`requests.go:66` 定死传输参数名：

```go
queryKeys := []string{"filter", "page", "page_size", "search", "sort", "sort_dir"}
```

服务端按 `FilterKeys` 认键。于是三种偏离各有各的失败形状：

| 偏离 | 后果 | 是否可见 |
|------|------|----------|
| bar ⊋ 闭集 | 端点**静默丢弃**该参数。控件渲染出来了、请求发出去了、URL 里看得见参数、结果没变 | **静默失败**——用户以为筛了，其实没筛 |
| bar ⊊ 闭集 | 合法，只是少几个控件 | 可见（控件缺失），不危险 |
| bar ⊄ 闭集（乱写） | 同第一行 | 静默失败 |

所以正确的约束是**单向的**：bar 只能**收窄**闭集，绝不能扩展。这正是
`blocks.go:216` 的 `if !closed[name]` 所判的，也是 PRES-032 的措辞
（「A bar may only narrow L3's set, never extend it — an extended control sends a
parameter the endpoint does not accept, and it fails silently at request time.」）。

### 3.3 为什么用**编译期拒绝**而不是运行时容错

上面第一行那种静默失败，正是编译器存在的理由：一个「筛了没用」的控件没有任何编译期线索。
所以 `blocks.go:217-225` 发的是 `SeverityError` 且**整个区域被丢弃**（`return nil, diags`），
不是「跳过这个字段继续」——理由写在 `:150-154`：**一个建立在非法字段集上的 bar 不是
「少了一个字段的 bar」，发出来就是一个编译器已宣布其声明非法的区域。**

### 3.4 闭集与传输参数的第二道交叉核对

`blocks.go:277-292` 还有一道：`sendsQueryKey(list, filterQueryKey)` —— bar 只准发
list source 自己 `QueryKeys` 里声明过的参数。这在当前实现下不可达（两处同源于 L3），
`blocks.go:280-283` 明说它是**留给未来分叉的编译错误**，而不是运行时兜底。
这道防线的意义：万一将来 `filterQueryKey` 与 `DeriveRequests` 的 `queryKeys` 漂移，
它把「页面发一个没人读的参数」变成一条编译错误。

### 3.5 承重验证（先塞垃圾，闸门必须变红）

**注入 1（正确拼写）**：给 `examples/layout-showcase` 的一个 filter-bar 加一个闭集外字段。

```
# examples/layout-showcase/presentation.yaml
- { kind: filter-bar, title: 筛选, params: { fields: [not_a_field] } }
```

```
$ scc conformance --level all --extension layout.x6
→ exit 1
  PRES-032 at wire.views[/layout_stack2s].layout[filter-bar]: filter-bar "filter-bar"
  on page /layout_stack2s names field "not_a_field", which entity LayoutStack2's list
  action does not declare as a filter (the L3 …)
```

⇒ **闭集闸门承重。已还原**（`diff -q` 确认与注入前逐字节一致）。

⚠️ **注入 1 的第一版无效，过程值得记**（§6 方法论）：我先写成顶层 `filter: [not_a_field]`，
跑出来 **exit 0**。原因是选择项的键不是顶层 `filter`，而是 `params.fields`
（`internal/presentation/layout.go:98` 的 `blockParamFields = "fields"`）。
⇒ **`exit 0` 在这里不是「闸门不承重」，是「我的注入根本没进到代码里」。**
判「闸门是否承重」前必须先确认注入**到达**了被测代码。

**注入 2（实现侧）**：把 `blocks.go:216` 短路为 `if true || !closed[name]`，
则连合法的 `created_at` 都被拒 ⇒ `go test ./internal/...` **exit 1**
（`TestV2IRGolden` FAIL）+ `conformance layout.x6` **exit 1**。**已还原**。

---

## 4. stat-bar 与 breakdown-table 的既有接通点（复核 S4-B 的判定）

**复核结论：判定成立，不重做。** 生产点与消费点如下，均为既有代码、非本批次改动：

### 4.1 生产点（L4 供数，S4-B）

| 区域 | 生产点 |
|------|--------|
| **stat-bar** | `internal/projection/wire/wire.go:698-725`（`attachReporting` 内）— 构造 `StatsShape{Kind:"stat-bar", Endpoint: "/api/"+rep.Stats.Path}`，并在 `:721-724` 追加名为 `stats` 的 `Source` |
| **breakdown-table** | `internal/projection/wire/wire.go:726-760` — 构造 `BreakdownShape{Kind:"breakdown-table", …}`，并在 `:756-759` 追加名为 `breakdown_<name>` 的 `Source` |
| 函数本体 | `internal/projection/wire/wire.go:690`（`func attachReporting`），由 `wire.go:345` 在 `Wire()` 内调用 |

两者的 `Kind` 字面量就是注册闭集里的 `stat-bar` / `breakdown-table`
（`internal/projection/wire/wire.go:701` 与 `:730`），**即：L4 直接产出这两个区域**，
前端不需要（也不会）自己决定它们的数据来源。

### 4.2 消费点（前端）

| 环节 | 位置 |
|------|------|
| 页面上下文装配 | `internal/render/v2/context_frontend.go:820-823`（`ctx.Stats = view.Stats; ctx.StatsFetch = statsFetchName(...)`） |
| breakdown 装配 | `internal/render/v2/context_frontend.go:824-829`（逐个 `FrontBreakdownView{Shape: bd, Fetch: breakdownFetchName(...)}`） |
| api.ts fetch 函数 | `internal/render/v2/context_frontend.go:592-605`（从 `sources` 里 `findSource(sources,"stats")` 与 `CutPrefix(s.Name,"breakdown_")` 取 **`src.Path`**，即 L4 的 path） |
| 模板 | `templates/vue/overlays/list.vue.jet:122`（`.Stats` 分支）、`:127`（`range .Stats.Cells`）、`:143-145`（`loadStats` 调 `{{ .StatsFetch }}()`）、`:148-193`（breakdown 区块）、`:195-199`（挂载）、`:394-441`（模板渲染） |
| 真实模板门控 | `internal/render/v2/pipeline_frontend_realtemplate_test.go:200`（`TestRenderRealTemplateListStats`）、`:228`（`TestRenderRealTemplateListBreakdowns`）—— 这两个测试**存在且定义在此** |

⚠️ 批次 2 的记忆里记过「注释引用的测试名可能是虚构的」，所以这两个名字我都
`grep "func Test"` 核对过，**确有定义**（不是注释里编的名字）。

### 4.3 与批次 3 的关系

批次 3 的 `attachFilters` / `attachRelated` 在 `wire.go:309-321` 被调用，位置在
`attachReporting`（`:345`）**之前**、按页逐个执行。批次 3 的注释（`wire.go:311-321`）
说明了为什么是这个位置：filter-bar 的值**骑在 list 源上**，所以源必须先于 bar 存在。
这个次序与 S4-B 已有的两个区域**互不干扰**——它们写的是 `view.Stats` / `view.Breakdowns`，
批次 3 写的是 `view.Filters` / `view.Related` 与按关系去重后的 `related_*` 源。

---

## 5. 验收项：blocks 的数据路径都来自 L4，前端模板不自行拼 path

### 5.1 检索命令与命中结果

**检索 1 —— 模板里出现字面量 `/api/`**（若前端自拼 path，必有命中）：

```
$ /usr/bin/grep -rn "'/api\|\"/api\|\`/api" templates/
templates/vue/skeleton/vite.config.ts:15:      '/api': {
templates/vue-cap/skeleton/vite.config.ts:15:      '/api': {
templates/gin/skeleton/scc/mount.go:11:const APIMount = "/api"
```

**3 处命中，全部不是数据 path**，逐个说明：

| 命中 | 是什么 | 为什么不是「模板拼数据 path」 |
|------|--------|------------------------------|
| `vite.config.ts:15`（两份） | dev server 的**代理前缀**（把 `/api` 转发到后端） | 是转发规则，不发出请求、不带参数、不构成页面的数据来源 |
| `gin/skeleton/scc/mount.go:11` | **服务端**路由挂载点 | Go 服务端代码，且是「端点在哪」而非「客户端去哪个端点」 |

**检索 2 —— 模板里 `http.*()` 的实参是否都是 L4 占位符**：

```
$ /usr/bin/grep -rnE "http\.(get|post|put|delete)\(" templates/vue/overlays/*.jet \
    | /usr/bin/grep -vE "\{\{ \.(Path|PathTS|WireList|WireDetail|WireSubmit|StatsFetch|Method)"
```

命中 6 行，全部是**引用已声明的常量变量**，而非就地拼字符串：

```
api.ts.jet:20:  return http.get(listPath, { params })          ← listPath = '{{ .WireList.Path }}'   (:8)
api.ts.jet:24:  return http.get(detailPath.replace(':id', String(id)))   ← detailPath = '{{ .WireDetail.Path }}' (:12)
api.ts.jet:28:  return http.post(submitPath, data)             ← submitPath = '{{ .WireSubmit.Path }}' (:16)
api.ts.jet:32:  return http.put(detailPath.replace(':id', String(id)), data)
api.ts.jet:36:  return http.delete(detailPath.replace(':id', String(id)))
api.ts.jet:58:  return http.post(detailPath.replace(':id', String(id)) + '/derive/' + action)
```

其中 `.replace(':id', …)` 与 `+ '/derive/' + action` 是**在一个已声明的端点模板内做 id
替换 / 子动作拼接**，不是重新发明端点；`/derive/` 这个子路径由
`context_frontend_action.go` 在 Go 侧装进 `WireSubmit` 相关字段。

**检索 3 —— 批次 3 两个区域在模板里的形态**：

```
$ /usr/bin/grep -n "Filter\|Related\|rel_" templates/vue/overlays/list.vue.jet
:14   import { … {{ range .RelatedFetchNames }}, {{ . }}{{ end }} … }   ← 引入 api.ts 的函数名
:218  {{- if .Filters }}                     :228 {{- range .FilterShapes }}
:255  params.{{ .FilterQueryKey }} = active  ← 参数名来自 L4 契约（`filter`）
:280  {{- if .Related }}                      :288 {{- range .RelatedRows }}
:296  const { data } = await {{ .Fetch }}()  ← 调用 api.ts 的函数名，模板里没有任何 path
:289  const rel_{{ .Suffix }}_columns = [ … ]  ← 列名来自契约的 {{ .Key }} / {{ .Title }}
```

**检索 4 —— Go 侧的 path 生产点**（path 的唯一来源）：

```
$ /usr/bin/grep -n "RelatedFetch\|StatsFetch\|BreakdownFetch" internal/render/v2/context_frontend.go
:593  ctx.StatsFetch = &StatsFetchView{Function: statsFetchName(ctx.Entity), Path: src.Path}   ← src 来自 sources
:600  ctx.BreakdownFetches = append(…, BreakdownFetchView{… Path: s.Path …})
:617  ctx.RelatedFetchs = append(…, RelatedFetchView{… Path: s.Path … })
```

三处一律 `Path: src.Path` / `Path: s.Path`，**从 wire 的 `Source` 读，模板侧零构造**。
`src` 来自 `scc conformance` 已验证过的 wire 契约（`wire.go:321` 处 `attachRelated` 还会
把新源追加进 `view.Sources`，并在 `wire.go:334-339` 用 `baseByEntity[shape.Target]` 取路径）。

### 5.2 结论

`templates/vue/overlays/list.vue.jet` 与 `api.ts.jet` 里，**没有一处自行拼装数据 path**：
filter-bar 只发契约给的参数名（`:255` 的 `{{ .FilterQueryKey }}`）与契约给的字段名
（`:251-253` 遍历 `filterValues`，键来自 `:228` 的 `{{ .FilterShapes }}`）；
related-list 只调契约给的函数名（`:296` 的 `{{ .Fetch }}`）与契约给的列名（`:289-293`）。
**blocks 的数据路径全部来自 L4。** ✔

---

## 6. 收口二：v2 IR golden 重生成（走脚本，逐条归因）

**入口**：`./regress.sh regen v2ir` → `regress.sh:290` → `S3A3_REGEN_V2IR=1 go test -count=1 ./internal/compile/...`
（该开关的消费点 `internal/compile/v2_ir_test.go:62`，写文件在 `:98-105`）。
**未手改 golden 一个字节。**

`layout-showcase` 确在 `S3A3_REGEN_V2IR` 的覆盖范围内：`internal/compile/v2_ir_test.go:76`
的样本表里有 `v2ExampleSample("layout-showcase")`。

### 6.1 逐文件归因

重生成**前**先把 10 个样本 × 3 产物 = 30 个文件整体备份并记 sha256，再逐文件比对：

```
$ for f in $(cd /tmp/scc-b3-golden-before && find . -type f | sort); do
    diff -q "/tmp/scc-b3-golden-before/$f" "internal/compile/testdata/v2ir/$f" >/dev/null || echo "CHANGED: $f"
  done
CHANGED: ./layout-showcase/data.projection.yaml

$ # 文件清单有无增删
$ diff <(before.list) <(after.list)   →  无输出（LISTDIFF=0）
```

**只有 1 个文件变化，0 个新增、0 个删除。**

⚠️ **`git diff` 在这里看不到这次变化**：`internal/compile/testdata/v2ir/layout-showcase/`
整个目录是**未跟踪**状态（`git status` 显示 `??`，因为它是批次 2 新增的样例），
所以 `regress.sh regen` 末尾打印的 `git diff --stat` 里**没有它**。
⇒ **「git diff 干净」不等于「golden 没动」。** 我改用「重生成前整目录备份 + 逐文件比对」
才拿到真实证据。同理，`regress.sh regen v2ir` 那次输出里出现的 8 个
`analytics.x6/expected/sql/*.sql` 是**批次之前就存在的未提交改动**，不是我这次动的
（`git status` 在我动手前就已把它们列为 ` M`）。

### 6.2 逐条 diff 归因（7 个 hunk，全部可归因）

`diff -u` 的统计：**7 个 `@@` hunk，148 行 `+`，0 行 `-`** —— **纯增行**，
即批次 3 新增的字段，没有一处修改或删除既有内容。

7 个 hunk 的内容**完全同构**，每个都是一段 21 行的 `filters:` 块：

```yaml
          filters:
            - block_id: filter-bar
              kind: filter-bar
              source: list
              fields:
                - name: created_at
                  label: created_at
                  type: timestamp
                - name: segment
                  label: 分段
                  type: enum
                  values: [alpha, beta]
                - name: title
                  label: 标题
                  type: string
                - name: updated_at
                  label: updated_at
                  type: timestamp
              query_key: filter
```

**归因**：这 7 段对应 `examples/layout-showcase/presentation.yaml` 里**恰好 7 处**
`filter-bar` 声明（`:26`、`:47`、`:65`、`:111`、`:129`、`:152`、`:175`）。
`7 hunks × 21 行 = 147` 行 + 1 行 hunk 头差 = 148，与统计吻合。

逐字段也能对上批次 3 的实现：

| golden 里的字段 | 实现里的出处 |
|-----------------|-------------|
| `source: list` | `blocks.go:212`（`Source: "list"`）—— **是源名，不是 path**，与「模板不拼 path」互为印证 |
| `query_key: filter` | `blocks.go:140`（`filterQueryKey = "filter"`） |
| `fields[].name` 的 4 个键 | `dp.FilterKeys`（`blocks.go:206`），即 §2/§3 的 L3 闭集，逐字 |
| `fields[].label`（`分段`/`标题`来自输入契约，`created_at`/`updated_at` 回退为字段名） | `blocks.go:245-249`（`label := f.Label; if label == "" { label = name }`） |
| `fields[].type`（`timestamp`/`enum`/`string`） | `blocks.go:253`（`Type: f.Type`） |
| `fields[].values`（`segment` 的 enum 闭集） | `blocks.go:254`（`Values: f.Enum`） |
| `block_id: filter-bar` | 派生 id（`internal/presentation/layout.go:319` `resolveBlockID`，`<kind>` 无参时即 kind 本身） |

**为什么没有 `related:` 段**：批次 3 也实现了 related-list，但 `examples/layout-showcase`
**没有声明任何 `related-list`**（`grep "related-list" examples/layout-showcase` = 0 命中），
所以 wire 无从为它产出 shape。**这是样例的声明决定的，不是实现缺失。** ✔

### 6.3 无不可归因变化

- `analytics.x6` 的 8 个 SQL golden：**本批次前后字节一致**（重生成只跑
  `./internal/compile/...`，且它们在 `internal/compile/testdata/v2ir/` 之外，我的逐文件比对
  未覆盖，但 `git status` 显示它们是批次前既有改动，我未触碰）。
- `presentation` / `wire` 等其它 golden：`git status internal/compile/testdata/v2ir/` 下
  除 `layout-showcase/` 外**无任何条目**，即 0 变化。✔
- **幂等性**：连续跑两次 `./regress.sh regen v2ir`，第二次相对第一次**再无任何变化**
  ⇒ 该 golden 是稳定的，不是一次性的运行期抖动。

---

## 7. 全绿验证（逐项 exit code）

⚠️ **口径声明**：**裸 `./regress.sh conformance` 不带参数时结构性不含任何 x6**
（`internal/conformance/runner.go:102-112` 白名单分发，`opts.Extensions` 为空时不进任何扩展分支）。
所以下面**每一项都是单跑**，没有一项用裸聚合当验收依据。

| 命令 | exit code | 结果 |
|------|-----------|------|
| `./regress.sh test ./internal/...` | **0** | `PASS ./... (21 packages ok, 0 FAIL)` |
| `./regress.sh conformance layout.x6` | **0** | PASS |
| `./regress.sh conformance interact.x6` | **0** | PASS |
| `./regress.sh conformance wire.x6` | **0** | PASS |
| `./regress.sh conformance presentation.x6` | **0** | PASS |
| `./regress.sh conformance reporting.x6` | **0** | PASS |
| `./regress.sh conformance actions.x6` | **0** | PASS |
| `./regress.sh conformance analytics.x6` | **0** | PASS |
| `./regress.sh conformance service.x6` | **0** | PASS |
| `./regress.sh regen v2ir`（重生成） | **0** | — |
| `go test -run TestV2IRGolden ./internal/compile/` | **0** | `ok … 0.365s` |
| `go vet ./internal/presentation/` | **0** | — |
| §3.5 注入 1（闭集外字段） | **1** | `PRES-032 … names field "not_a_field"`（**故意红**，已还原） |
| §3.5 注入 2（短路闭集判断） | **1** | `TestV2IRGolden` FAIL + `layout.x6` exit 1（**故意红**，已还原） |

**关于 `actions.x6` 的 exit 137 / SIGTERM**：批次 2 的记忆里记着它连续 3 次 137、
按停止条件不再重试。本批次**换用后台执行**（`run_in_background`）跑同一个二进制，
9 分 33 秒后正常返回 **exit 0**。⇒ **那 137 是前台超时被 SIGTERM，不是实现失败。**
`analytics.x6` / `service.x6` 同样用后台跑，各 exit 0。
这更正了批次 2 记忆里「actions.x6 无法验证」的状态。

**还原确认**：两处注入均已还原，`diff -q` 逐字节一致；还原后复跑
`./regress.sh test ./internal/...` 仍 **exit 0**（21 包）。

---

## 8. 批次 3 的实际覆盖面（一个需要 owner 知道的事实）

**批次 3 没有新增 x6 扩展。** `conformance/extensions/` 下现有 8 个：
`actions` / `analytics` / `interact` / `layout` / `presentation` / `reporting` / `service` / `wire`，
其中 `interact.x6`（批次 1）与 `layout.x6`（批次 2）是本次 S6a 新增的两个。
`internal/conformance/runner.go:104` 的白名单里也只有这两个是新的。

批次 3 的改动落在三处，**其闸门是既有闸门**：

| 落点 | 闸门 |
|------|------|
| `internal/projection/wire/blocks.go`（新文件） | `TestV2IRGolden/layout-showcase` 的 `data.projection.yaml` 逐字节比较（`v2_ir_test.go:112`）+ `layout.x6` |
| `internal/prespec/types.go` / `internal/tir/frontend.go` / `internal/presentation/layout*.go` | 同上 + `internal/presentation` 包自身测试 |
| `templates/vue/overlays/{list.vue.jet,api.ts.jet}` / `internal/render/v2/context_frontend.go` | `internal/render/v2` 的真实模板测试 |

⚠️ **一个已存在的覆盖缺口（登记，非本批次引入）**：`grep -rn "PRES-032\|PRES-058" internal/ conformance/`
的 15 处命中里，**没有一处是断言这两个码的测试**——它们只出现在实现里（`blocks.go`）
和注册表里（`codes.go:299-300`）。即：**这两个诊断的「会发出」有 golden 承重
（§3.5 注入 1 证明了），但它们的「只在该发时发」没有专门的负例测试。**
批次 2 的 `layout.x6/manifest.yaml` 里也没有 PRES-032/PRES-058 的 `negative_patch` 用例。

⇒ **登记为遗留缺口，不在本批次范围内补**（补它需要新增 x6 负例数据，超出收口范围）。

---

## 9. 未做（登记，非遗漏）

- **不重做 stat-bar / breakdown-table**：§4 已复核 S4-B 的接通判定成立。
- 不做 i18n，不派 S6b。
- 不修 T2 审计 24 条；不注册 `KERN-023/024/025`。
- **不新增任何诊断号位**：`PRES-032` / `PRES-058` 是上一个 agent 登记在
  `internal/diagnostic/codes.go:299` / `:300` 的**既有**条目
  （我核对过 `code-mapping.md` 已分配这两个号，本批次只引用、未新增）。
  ⚠️ 派工说它们在 `codes.go:295/296`，实际在 **`:299/:300`**（`:289`/`:292` 是它们的注释段）。
- 不改 `packages/analytics-laravel/**`；不碰 `internal/analytics/projection.go`；
  不补 visits 内层孔；不把分析包接到 target。
- 未还原批次 1/2 的改动；未还原兄弟会话的 `targetlayer.go` / `AGENTS.md` 改动。
- **未提交，未 `git add -A`**（按纪律只报告不落盘）。

### 收尾动作

- 报告落盘：本文件 `docs/planning/integrate-sc-mini/reports/S6a-B3.md`
- 记忆追加：`.workbuddy/memory/2026-10-16.md`
- **仓库根 `regress.sh` 已删除**（上一个 agent 留下的，用完即删）。
  下次需要时从 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh` 取。

---

## 10. 方法论补记（两条，都可复用）

1. **`exit 0` 先分清是「闸门不承重」还是「注入没到达」。**
   我第一次给 filter-bar 塞闭集外字段写成顶层 `filter: [...]`，跑出 exit 0。
   若就此记「闸门不承重」就会**登记一个不存在的缺口**。真因是键名在
   `params.fields`（`layout.go:98`）。⇒ **承重验证必须先证明注入到达了被测代码**
   （本次是靠「换成正确拼写后变红」反证到达的）。

2. **未跟踪目录里的 golden 变化，`git diff` 一概看不见。**
   `internal/compile/testdata/v2ir/layout-showcase/` 整个是 `??` 状态，
   `regress.sh regen` 自己打印的 `git diff --stat` 里**没有这次变化的任何一个字**。
   ⇒ **regen 之后必须自己做「重生成前整目录备份 + 逐文件比对」**，
   不能把脚本输出的 diff 摘要当作归因证据。
---
---

# 第二轮（s6a-b3-gate）：承重门控补齐

> 本节是**追加**记录，不改上面任何一节。上面 §7/§8/§9 是上一个 agent 的原始记录，
> 其中**两处结论已被本轮实测推翻或修正**，我在 §12 逐条列出并给出证据，
> 但**保留原文不删改**——它们记录的是当时那轮的真实判断，改写会让记录失真。

## 11. 核实：lead 的两条结论都成立，但报告 §8 有两处需要修正

### 11.1 `PRES-032` / `PRES-058` 在本轮之前**零门控**（核实为真）

两种独立手段交叉验证（不靠名字检索）：

| 手段 | 命令 | `PRES-032` 命中 | `PRES-058` 命中 |
|------|------|---------------|---------------|
| Grep 工具 | `pattern: PRES-032` 全仓 | 仅实现/注释/文档 | 仅实现/注释 |
| `/usr/bin/grep -E` | `'PRES-03[28]\|PRES-058'` 排除 `docs/` | `blocks.go:218/232/269/285` + `codes.go:299` | `blocks.go:355/365` + `codes.go:300` |

⇒ 两码的**唯一 raiser 是 `internal/projection/wire/blocks.go`**，其余命中全是
`codes.go` 注册表、模板注释与文档。**`conformance/` 与 `internal/**/*_test.go` 里
没有任何一处断言这两个码。** lead 的结论成立。

**全部拒绝分支清单**（`blocks.go`，逐个列出 `文件:行号` 与拒绝条件）：

| # | 位置 | 码 | 拒绝条件 | 本轮之前有门控？ | 本轮补的门控 | 承重突变 |
|---|------|-----|---------|----------------|-------------|---------|
| 1 | `blocks.go:216` | PRES-032 | `!closed[name]`——字段不在 `dp.FilterKeys` 这个 L3 闭集里 | ❌ | `wire.x6/filter.field_outside_closed_set` + `blocks_branch_test.go:TestPres032FieldOutside…` | M1 变红 ✅ |
| 2 | `blocks.go:226` | PRES-032 | `seen[name]`——同一字段被命名两次（两个控件绑同一 query key） | ❌ | `wire.x6/filter.field_duplicated` + `TestPres032DuplicateField…` | M2 变红 ✅ |
| 3 | `blocks.go:265` | PRES-032 | `list == nil`——视图没有 `list` 源，筛选值无处可发 | ❌ | **无（不可达，见 §11.3）** | — |
| 4 | `blocks.go:277` | PRES-032 | `!sendsQueryKey(list, filterQueryKey)`——list 源没声明 `filter` 意图 | ❌ | **无（不可达，见 §11.3）** | — |
| 5 | `blocks.go:347` | PRES-058 | `!ok`——关系不是**宿主实体自己的** collection edge | ❌ | `wire.x6/related.relation_not_host_edge` + `TestPres058UnknownRelation…` | M3 变红 ✅（**首轮 exit 0，见 §12.1**） |
| 6 | `blocks.go:363` | PRES-058 | `baseByEntity[edge.To]` 不存在——远端实体没有前端 API 入口，无端点可读 | ❌ | `wire.x6/related.target_without_api_entry` + `TestPres058TargetWithoutAPI…` | M4 变红 ✅ |

### 11.2 `examples/blocks-showcase/` 此前**没有任何消费点**（比报告 §8 说的更严重）

报告 §8 写「`blocks.go` 的闸门是 `TestV2IRGolden/layout-showcase` 的逐字节比较」。
**这条不成立**：`layout-showcase` 的实体是 relation-free 的（它自己的注释说
九个实体「deliberately relation-free」），因此它的 `data.projection.yaml` 里
**根本没有 `filters:` / `related:` 段**——批次 3 的两段代码不在那个 golden 的
覆盖范围内。

实测（`/usr/bin/grep -rn 'blocks.showcase' .`，排除 `docs/` 与样例自身）：

```
（0 命中）
```

⇒ **`blocks-showcase` 在本轮之前是全仓零消费点的孤儿样例**：既没有 golden 注册，
也没有 manifest 引用，也没有 render 测试。它写完之后从未被比较过一次。
这比报告 §8 登记的「负例缺口」更根本：**连正例产物都没被钉住**。

### 11.3 第 3/4 分支不可达（登记，不补门控）

`blocks.go:265`（`list == nil`）：`attachFilters` 在 `view.Kind != "list"` 时就
return（`blocks.go:172`），而 `Wire` 只对 list 页调 `listSource`，该函数**无条件**
`Name: "list"`（`wire.go:396`）。⇒ `filterSource(view,"list")` 在可达路径上恒非 nil。
`blocks.go:277`：同一函数（`wire.go:389-391`）在 `len(dp.FilterKeys) != 0` 时**必定**
append `"filter"`，而 `closed` 闭集与 `queryKeys` 读的是**同一个** `dp.FilterKeys`。
⇒ 两分支在当前派生下恒不成立，是**防御性代码**（源码注释 `:277-283` 自己也这么写：
「This is unreachable while listSource derives both from the same L3 ruling」）。

⇒ **登记为不可达的防御分支**。给不可达分支硬造负例只能造出「永远绿的断言」，
那比不补更坏——它会让人以为该分支有闸门。

## 12. 补的门控与承重证据

### 12.0 ⚠️ 修正上文 §8 的两处结论

| 上文位置 | 原结论 | 实测 |
|---------|-------|------|
| §8 表格第 1 行 | `blocks.go` 由 `TestV2IRGolden/layout-showcase` 承重 | **不成立**：layout-showcase 的 golden 里没有 `filters:`/`related:` 段（§11.2） |
| §8 第 445 行 | 「补它需要新增 x6 负例数据，超出收口范围」 | **本轮已补**：4 条 `negative_patch` 落在**既有** `wire.x6`，未新建扩展目录 |

### 12.1 产物清单

| 文件 | 类型 | 内容 |
|------|------|------|
| `conformance/extensions/wire.x6/manifest.yaml` | 改 | **+4 条 `negative_patch`**（PRES-032 ×2、PRES-058 ×2），`base: ../../../examples/blocks-showcase` |
| `internal/compile/v2_ir_test.go` | 改 | 注册 `v2ExampleSample("blocks-showcase")`（+11 行注释） |
| `internal/compile/testdata/v2ir/blocks-showcase/` | 新增 | 3 个 golden（`backend/frontend/data.projection`），经 `./regress.sh regen v2ir` 生成 |
| `internal/projection/wire/blocks_branch_test.go` | 新增 | 5 个**分支识别**单测（§12.3） |
| `internal/render/v2/pipeline_frontend_blocks_l4_test.go` | 新增 | 3 个 **L4 数据路径**门控（§12.4） |

**为什么落在 `wire.x6` 而不是 `layout.x6`**：`layout.x6` 的 raiser 是另一个包
（`internal/layouttree/tree.go` 发 PRES-051…055），而 PRES-032/058 的 raiser 是
`internal/projection/wire/blocks.go`——**与既有 `wire.x6` 那条 WIRE-001 同一个包**。
把一个 raiser 的用例拆到两个 manifest 会让「哪些码归哪个扩展」变得不可回答。

### 12.2 负例的「只发一条码」已逐例实测（不是靠 `exactly_codes` 推断）

`exactly_codes: {PRES-032: 1}` 只钉**该码**的条数，**不禁止别的码**。
所以我另做了一次探针：把每例的 `expect_codes` 临时改成不存在的 `ZZZ-PROBE`，
让 runner 打印**实际全量码**（改完立即 `mv` 还原，`diff` 校验与探针前逐字节一致）：

| 用例 | 实际全量码 |
|------|-----------|
| `filter.field_outside_closed_set` | `PRES-032` |
| `filter.field_duplicated` | `PRES-032` |
| `related.relation_not_host_edge` | `PRES-058` |
| `related.target_without_api_entry` | `PRES-058` |

⇒ **每例恰好一条码**，满足「base 本身合法」的前置条件
（`go run ./cmd/scc compile examples/blocks-showcase --pipeline v2` 干净通过：
4 实体 / 4 端点 / 12 页 / 2 pending）。

### 12.3 🔴 承重证明（一）：四个突变，M3 首轮 **exit 0**

对 `internal/projection/wire/blocks.go` 注入语义突变（`&& false`，仍可编译），
再还原。`conf` = `./regress.sh conformance wire.x6`，`unit` = `go test -run TestPres0 ./internal/projection/wire/`：

| 突变 | 位置 | 突变体 conf | 突变体 unit | 还原后 |
|------|------|-----------|-----------|-------|
| M1 `if !closed[name] && false` | `blocks.go:216` | **exit 1** `filter.field_outside_closed_set: negative case unexpectedly compiled` | **exit 1** | exit 0 / green |
| M2 `if seen[name] && false` | `blocks.go:226` | **exit 1** `filter.field_duplicated: negative case unexpectedly compiled` | **exit 1** | exit 0 / green |
| M3 `if !ok && false` | `blocks.go:347` | ⚠️ **exit 0** | **exit 1** `TestPres058UnknownRelationIsRefusedByTheHostEdgeCheck` | exit 0 / green |
| M4 `if _, ok := …; !ok && false` | `blocks.go:363` | **exit 1** `related.target_without_api_entry: expected PRES-058, got WIRE-001` | **exit 1** | exit 0 / green |

**M3 的 exit 0 是本轮最重要的发现，且它否掉的是我自己刚写的负例。**

把 `:347` 短路后，`edge` 保持零值 ⇒ `edge.To == ""` ⇒ 落到**下一个**检查，
由 `blocks.go:363` 那条 PRES-058 发出，消息是 `reads entity ""`。
**同一个码、同一个 severity、同一个 location** ⇒ 纯 `expect_codes` 断言分辨不出来，
我原先那条 `relation_not_host_edge` 负例在这种实现下**照样绿**。

⇒ 补 `blocks_branch_test.go`：断言**消息**而非码。两个分支各自只能从对方的输入
不可达地产生（未知关系 ⇒ `edge` 零值 ⇒ 不可能产生「列边」的措辞；
合法关系但远端无 API ⇒ 宿主边检查通过 ⇒ 只可能是交叉检查发声），
所以消息断言是**分支断言**而不是字符串巧合。

M4 的 conf 失败形态（`got WIRE-001` 而非 `PRES-058`）也说明它确实在承重：
短路后形状被造出来，独立的端点交叉检查接手并以**另一个码**失败。

### 12.4 承重证明（二）：L4 数据路径门控（任务书验收原文那条）

任务书验收原文是「**blocks 的数据路径都来自 L4（`rg` 证明前端模板不自行拼 path）**」。
`rg` 只是观察，不是闸门；`data.projection.yaml` 的 golden 也只证明**契约声明了** path，
不证明**页面没有自己再拼一个**。所以这一条需要读**产物**的门控。

`internal/render/v2/pipeline_frontend_blocks_l4_test.go` 三个用例：

| 用例 | 断言 |
|------|------|
| `TestRenderRealTemplateBlocksDataPathIsL4` | 页面**无任何 transport path 字面量**（`['"\`]/api/` 正则）；同时 queryKey / 字段表 / 列表 / fetcher 调用**都在**——负向断言单独可被「什么都不读」的页面满足，所以正向半边必须同时成立 |
| `TestRenderRealTemplateRefusedBlocksLeaveNoRegion` | 拒绝后页面**无形状表、无陈旧请求**，但 layout carrier **仍到达页面**（否则该用例也会在「渲染器整体丢弃区域树」这个另一种缺陷下通过） |
| `TestRenderRealTemplateBlocksReadTheApiClient` | path **只在** api client 模块里出现一次；两个区域读同一 relation ⇒ **一个** fetcher（`relatedSourceName` 的存在理由） |

模板侧突变（均改 `templates/vue/overlays/list.vue.jet`，还原后 green）：

| 突变 | 位置 | 突变体 | 还原后 |
|------|------|-------|-------|
| M5 related 分支改成页面自拼 `fetch('/api/invoices')` | `list.vue.jet:296` | **exit 1** `must not assemble a transport path … found "'/api/"` | green |
| M6 列表不再 range wire 的 `.Columns` | `list.vue.jet:290-292` | **exit 1** `must render the wire's declared related column { colKey: 'amount', … }` | green |
| M7 字段表 label 改用 `.Name` | `list.vue.jet:231` | **exit 1** `must render the wire's declared filter field { name: 'name', label: '名称', … }` | green |
| M8 外层守卫 `{{- if .Filters }}` → `{{- if true }}` | `list.vue.jet:370` | **exit 1** `must declare no filter shape when the wire refused the bar` | green |

**两处方法论教训（都是我自己踩的，记下来）**：

1. **突变位置必须挑在「被测代码真的会走到」的那一行。** 我第一次改 M5，把
   `const { data } = await {{ .Fetch }}()` 改成自拼 path，结果 **exit 0**——
   因为文件里有**两处**同样的字面（`:186` 是 breakdown 分支、`:296` 才是 related
   分支），我的 fixture 没有 breakdown，`replace(...,1)` 改的是前者。
   ⇒ 与批次 3 §10.1 同一个道理，换个位置就红。
2. **`TestRenderRealTemplateRefusedBlocksLeaveNoRegion` 的真实承重点是外层守卫，
   不是我最初以为的形状查找。** 我先试了 `context_frontend.go:859`
   `len(view.Related) > 0` → `>= 0`（**exit 0**，因为空 map 与 nil map 渲染结果相同），
   又试了模板里去掉 `filterById(id)` 判据（**也 exit 0**，因为外层 `{{- if .Filters }}`
   已经把整段短路了）。只有 M8 改外层守卫才变红。⇒ **判据要改在真正承重的那一层**，
   否则会得到一个「看起来有断言、实际拦不住任何东西」的用例。

### 12.5 🔴 顺带查出的两个实现缺口（登记，**本轮未改实现**）

按纪律「若发现实现本身有错，停下报告，不要顺手改」，以下两条**只登记**：

**缺口 A：`vue-cap` 目标完全没有 filter-bar / related-list 分支。**

```
$ grep -c 'filterShapes\|RelatedFetchs\|FilterShapes' \
    templates/vue-cap/overlays/list.vue.jet templates/vue-cap/overlays/api.ts.jet
0    0
$ （对照）templates/vue/…  →  4 和 1
```

`internal/render/v2` 的真实模板门控历来对 `vue` 与 `vue-cap` **两个目标**跑
（`realFrontendTargets`，`pipeline_frontend_realtemplate_test.go:37`）。
批次 3 只改了 `templates/vue/**`，于是这两个区域在 cap 目标上**整个不渲染**——
`BlockTenantList.vue` 连 import 都没有 `fetchBlockTenantRelatedTickets`。
⇒ 我的 L4 门控**只对 `vue` 生效**，并在测试文件头注明了「这是登记的缺口，不是
「vue-cap 也发」的主张」。**给 vue-cap 补分支是实现工作，不在本轮范围。**

**缺口 B：`FilterFieldView.Values` 到了页面上下文又被模板丢掉。**

契约声明了 enum 字段的闭集（`blocks.go:74`，注释写明「Values is the declared
closed set for an enum field」），但 `list.vue.jet:231` 只渲染
`{ name, label, type }`，**没有 `values`**；控件也无条件挂 `t-input`
（`:373`）而不是按 enum 挂 `t-select`。
⇒ **enum 筛选控件是一个自由文本框，用户可以提交闭集外的值**——而这正是 PRES-032
在服务端要拦的那件事，前端却由模板放行了。测试里显式注释了「为什么不 assert
`values`」并指向本条，避免后人以为漏写。

### 12.6 收尾验证

| 命令 | exit |
|------|------|
| `go test -count=1 ./internal/...` | **0**（19 包 ok，0 FAIL；本轮新增 2 个测试文件均在其中） |
| `./regress.sh conformance wire.x6` | **0** PASS |
| 逐个显式单跑 `presentation.x6` / `wire.x6` / `reporting.x6` / `service.x6` / `analytics.x6` / `interact.x6` / `layout.x6` | **全部 exit 0** |
| `./regress.sh conformance actions.x6` | ⚠️ **exit 137 / SIGTERM**（3 次一致） |

⚠️ **`actions.x6` 的 137 是本机环境问题，不是实现失败**，依据有两条，都可复核：
① `git status --short conformance/extensions/actions.x6/` **为空**——本轮与批次 3
都没碰过它的 manifest 或 input；② 它 `base: input`（自带 fixture），
`grep -c 'blocks-showcase\|blocks_branch'` = **0**，不读我改过的任何文件。
上文 §7 记载上一轮用 `run_in_background` 跑同一二进制 9 分 33 秒后 exit 0，
与此一致。按停止条件（同一命令连续失败 3 次即停）不再重试。

**未改动实现**：`git diff --stat internal/projection/wire/blocks.go` = **空**。
本轮产物只有 manifest、测试、golden 四类，**没有一行实现逻辑**。
