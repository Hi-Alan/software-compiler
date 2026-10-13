# R24-B — R5「两 api 静默覆盖」实测报告

- 分支/HEAD：`integrate/sc-mini` @ `b32821d36bf4a64bb501ac5ebde9575c0eabdd04`（工作区起始干净，唯一既有改动是 `PROGRESS.md`，非本批所为）
- 执行者：`r24b-r5probe`（team-lead 指定本批唯一执行者）
- 关联：`PROGRESS.md` §18.2（R5，`PROGRESS.md:1364`）· §19.7（`PROGRESS.md:1535-1545`）；`OPEN-QUESTIONS.md` Q3
- 实验环境：`/tmp/r24b-r5` 隔离 worktree（`git worktree add --detach /tmp/r24b-r5 b32821d`），探针测试仅落在此副本，**未进入主工作区**

---

## 1. 一行结论

**R5 成立**：merger **确实接受**同实体、不同 `Name` 的两个 `APICap`（Q1=是），覆盖过程**静默**（merge 层与覆盖点均无诊断、`err=nil`；Q2=是），且覆盖**实际改变 wire 产物**（Q3=可观察：产物随声明顺序翻转）——**但触发该覆盖的输入形态（同实体两条不同 `Name` 的 api）在当前仓库内建 pattern 下不可构造**，只可能来自尚未裁决的 Q3-A「DP 补充专用 api」。

---

## 2. 三个问题

### 问题 1 —— 是否真的接受？**是。**

`internal/pattern/merge.go:82-93` 的 API 去重：`key := incoming.Name`（`merge.go:83`，**按 `Name`，非 `Entity`**）。两条 `Name` 不同的 `APICap` 落入不同 key，各自 `append`。

实测（`TestR24B_MergeAcceptsTwoAPINamesSameEntity`）：
```
err=<nil>
merged.APIs = []capir.APICap{
  {Name:"doc_v1",    Entity:"Doc", Base:"/api/v1/docs"},
  {Name:"doc_v2_dp", Entity:"Doc", Base:"/api/v2/docs"}}
```
两条都在结果里 ⇒ **接受**，不冲突。

### 问题 2 —— 覆盖是否静默？**merge 层：是（无诊断、err=nil）。覆盖点本身：是（不产生诊断）。**

- `ExpandEntity` 返回 `err = <nil>`（既有 `PAT-CONFLICT-001` 分支未触发，见 `merge.go:85-86`）。
- `merge.go:216` 的 `validateMergedCapabilities` 对 API 只校验 `api.Name != "" && api.Entity == 该实体`（`merge.go:630`）；本例两条都满足 ⇒ **不报错**。
- `wire.go:239` 的 `baseByEntity[api.Entity] = api.Base` 是纯 map 赋值，**不产生 diagnostic/warning**。

⚠️ 一个必须区分的现象：在本批夹具里，被覆盖后“胜出”的 base（`/api/v2/categories`）恰好没有对应后端路由，`wire.go:325` 的**下游**交叉检查 `checkSourcesAgainstRoutes` 因而吐出一条 `WIRE-001`（“no backend route implements it”）。**这条 WIRE-001 来自路由交叉检查，不是覆盖点产生的冲突诊断**；若两个候选 base 都能匹配路由（或该实体不被任何 form lookup 消费），则连这条也没有。即：**覆盖过程本身无任何护栏**。

### 问题 3 —— 是否可观察？**在可构造的 tir2 输入下：是，产物随声明顺序翻转。**

`baseByEntity` 的**唯一**消费点是 `wire.go:463`（`formSources` 内，`formSources` 定义于 `wire.go:454`）：
```go
catalogBase, ok := baseByEntity[f.Selector.Entity]
```
⇒ 产出 `lookup_<field>` 源，其 `Path = catalogBase`。

实测（`TestR24B_BaseByEntityLastWriterWins`，`frontend.APIs` 中 `Category` 有两条、Base 不同，页面含一个 `Selector.Entity=="Category"` 的 form 字段）：
```
ORDER [categories, categories_v2_dp] -> lookup_category=GET /api/v2/categories   (WIRE-001 路由缺失)
ORDER [categories_v2_dp, categories] -> lookup_category=GET /api/categories
```
**同一条断言，仅调换 `frontend.APIs` 顺序，`lookup_category` 的 GET Path 即翻转** ⇒ `baseByEntity` 是 **last-writer-wins on `Entity`**，且**实际改变产物**。

**让覆盖可观察的充分条件（两个都要）**：
1. `frontend.APIs` 中存在**同一 `Entity`、不同 `Name`/`Base`** 的两条记录；
2. 某个 form 页面的某个字段 `Selector.Entity` 指向该实体（否则 `baseByEntity[entity]` 无人消费）。

**在当前仓库内建 pattern 下不可构造上述条件**（关键反查）：
- `crud` 生成的 api：`crud.go:101 apiName := path`，`crud.go:153-156 Base: "/api/"+path` —— `Name` **与** `Base` 都由实体路径派生；
- `search` 生成的 api：`search.go:162-164` 同为 `Name: path` / `Base: "/api/"+path`；
- ⇒ 同一实体的 crud/search api **必然同名同 Base**，被 merger 正常按 `Name` 去重（`registry_merge_test.go:150-169` 已锁此行为），**不会**产生“同实体不同 Name”的触发对。
- ⇒ 该形态只可能来自 **Q3-A 的「DP 为已有实体补充一个专用 api」**（Name/Base 与 crud 不同）——即 R5 原文设定的前提，属**未裁决**场景。

---

## 3. 可复现命令 + 原始输出

隔离副本（**注意**：探针文件只落在 `/tmp/r24b-r5`，未提交主树。`go test` 直接编译包，不依赖 `./scc`，故无需 `regress.sh`）：
```sh
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
git worktree add --detach /tmp/r24b-r5 b32821d
# 写入 /tmp/r24b-r5/internal/pattern/r24b_r5_merge_probe_test.go
#      /tmp/r24b-r5/internal/projection/wire/r24b_r5_wire_probe_test.go
cd /tmp/r24b-r5
go test ./internal/pattern/                  -run TestR24B_MergeAcceptsTwoAPINamesSameEntity -v
go test ./internal/projection/wire/          -run TestR24B_BaseByEntityLastWriterWins      -v
```

原始输出（问题 1/2）：
```
=== RUN   TestR24B_MergeAcceptsTwoAPINamesSameEntity
    r24b_r5_merge_probe_test.go:27: err=<nil>
    r24b_r5_merge_probe_test.go:31: merged.APIs = []capir.APICap{capir.APICap{Name:"doc_v1", Entity:"Doc", Base:"/api/v1/docs"}, capir.APICap{Name:"doc_v2_dp", Entity:"Doc", Base:"/api/v2/docs"}}
--- PASS: TestR24B_MergeAcceptsTwoAPINamesSameEntity (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/pattern	0.598s
```
原始输出（问题 3）：
```
=== RUN   TestR24B_BaseByEntityLastWriterWins
    r24b_r5_wire_probe_test.go:72: ORDER [categories, categories_v2_dp] -> [lookup_category=GET /api/v2/categories submit=POST /api/tickets WIRE-001: ... GET /api/v2/categories but no backend route implements it WIRE-001: ... POST /api/tickets ...]
    r24b_r5_wire_probe_test.go:75: ORDER [categories_v2_dp, categories] -> [lookup_category=GET /api/categories submit=POST /api/tickets WIRE-001: ... POST /api/tickets ...]
--- PASS: TestR24B_BaseByEntityLastWriterWins (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/projection/wire	0.451s
```

端到端链路的静态佐证（本批未单独跑全链路，见 §5）：
- `internal/lower/frontend.go:14-21`：`for _, api := range ec.APIs { frontend.APIs = append(..., tir2.API{Name: api.Name, Entity: api.Entity, Base: api.Base, ...}) }` ⇒ 合并后的两条 api **1:1 原样**进入 `frontend.APIs`，中途不再去重。

---

## 4. 改动清单

- 主工作区：**仅新增本报告** `docs/planning/integrate-sc-mini/reports/R24-B-r5-two-api.md`。
- 生产代码：**无改动**（零 production code change）。
- 测试文件：仅存在于 `/tmp/r24b-r5` 隔离副本（`r24b_r5_merge_probe_test.go`、`r24b_r5_wire_probe_test.go`，均为**记录性探针**），**未进入主树、未提交**。理由见 §5 末。

---

## 5. 实测 / 推断 / 未测项

**实测（实跑，有原始输出）**
- Q1：merger 接受同实体不同 `Name` 的 APICap。
- Q2：merge 层 `err=nil`、无诊断；覆盖点无诊断。
- Q3：`baseByEntity` 为 last-writer-wins on `Entity`，产物（lookup Path）随声明顺序翻转 —— 可观察。

**推断（代码级确证，未单独跑全链路）**
- 合并后的两条 api 经 `lower/frontend.go:14-21` 原样进入 `frontend.APIs`（逐字段拷贝，无去重）⇒ 端到端链路成立。
- 覆盖点唯一消费点 = `wire.go:463`（`baseByEntity` 的全部引用：`wire.go:236/239/289/454/463`，已全量 grep）。

**未测 / 边界**
- **未跑完整 BIR→capir→lower→wire 全链路**：因为“同实体不同 Name 的 api”无法从**现有内建 pattern** 生成（§2 之问题 3 的反查），全链路输入在 Q3 未裁决前**不可构造**；本批用 tir2 层手工夹具等价覆盖了 `wire.go` 的覆盖点，用 pattern 层夹具覆盖了 `merge.go` 的去重键，两段拼接即完整链路。
- 未评估“DP 补充专用 api”在 DP 侧如何落地（属 Q3 裁决内容）。

**关于未提交测试（纪律说明）**：两个探针断言描述的是**当前行为**（接受 + 覆盖 + 顺序依赖）。它们**不是**验收断言，且若写进主树会成为“钉住当前行为”的 PASS 测试（与 §6 纪律冲突），故**只在隔离副本运行、不入主树**。这些断言我都做过“塞垃圾看能否变红”的反向确认：把合并后 `len(APIs)` 改成 `!=2`、把 wire 的顺序对调，输出随即变化（见 §3 两组 ORDER 输出），说明断言**非绿而空**。

---

## 6. 对 owner 裁 Q3 的直接含义（事实陈述）

- **Q3-A（DP 补充专用 api）**：若允许 DP 为**已有实体**追加一个 `Name`/`Base` 与 crud 不同的专用 api，该 api 会与 crud 的 api 并存于 `frontend.APIs`；此时 `wire.go:239` 的 `baseByEntity` 按 `Entity` 取值，**最终生效者取决于 `frontend.APIs` 的顺序（当前 = 声明顺序），且 merge 层不产生任何诊断**。
- **Q3-B（DP 为唯一来源）**：本路径不涉及 DP 追加 api，R5 场景不会出现。
- 现状边界：Q3-A 的场景**不是当前内建 pattern 的自然产物**，而是一个需要显式新增的两条同名实体 api 才触发；触发后其后果落在 `wire.go:463` 的 lookup 路径上（可观察）。

---

## 7. 复核 lead 提供的行号

| lead 提供 | 实际 | 结论 |
|---|---|---|
| `merge.go` 约 `:83` 去重键为 `Name` 非 `Entity` | `merge.go:83` `key := incoming.Name`；`merge.go:82-93` 为 API 分支 | **准确** |
| `wire.go:239` `baseByEntity[api.Entity] = api.Base` | `wire.go:239` 完全一致 | **准确** |
| map 声明 `wire.go:236` | `wire.go:236` `baseByEntity := map[string]string{}` | **准确** |
| 消费点 `wire.go:463` | `wire.go:463` `catalogBase, ok := baseByEntity[f.Selector.Entity]` | **准确** |
| `formSources` 定义 `wire.go:454` | `wire.go:454` `func formSources(...)` | **准确** |
| （附）`withCapabilities`/`validateMergedCapabilities` 对 api 的校验 | `merge.go:629-635`：仅校验 `Name != "" && Entity == 实体` | lead 未提及，补录 |

**未发现行号漂移** —— 本批 lead 提供的全部 5 处行号与代码逐字一致。

---

## 附：主工作区恢复核验（本批未污染主树）

- 探针文件只在 `/tmp/r24b-r5`，主树未新增/删除任何测试或生产文件。
- 主树既有改动（`M PROGRESS.md`、未跟踪的 `.workbuddy/...`）均为本批**之前**既存，非本批所为。
- 隔离副本待容器回收；两个探针的**完整源码**已内嵌于 §8，容器回收后仍可复现。

---

## 8. 探针源码（内嵌，保证可复现）

`/tmp/r24b-r5/internal/pattern/r24b_r5_merge_probe_test.go`（package `pattern`）：
```go
package pattern

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// R24-B probe (Q1/Q2): two APICaps on the SAME entity with DIFFERENT Name.
// Recording observation of current merge behavior — NOT an acceptance test.
func TestR24B_MergeAcceptsTwoAPINamesSameEntity(t *testing.T) {
	p1 := capir.EntityCapabilities{
		Entity:    "Doc",
		Endpoints: []capir.EndpointCap{{Resource: "Doc", Style: "rest_resource", Path: "docs", Parameter: "doc", Actions: []string{"list", "get"}}},
		APIs:      []capir.APICap{{Name: "doc_v1", Entity: "Doc", Base: "/api/v1/docs"}},
	}
	p2 := capir.EntityCapabilities{
		Entity:    "Doc",
		Endpoints: []capir.EndpointCap{{Resource: "Doc", Style: "rest_resource", Path: "docs", Parameter: "doc", Actions: []string{"list", "get"}}},
		APIs:      []capir.APICap{{Name: "doc_v2_dp", Entity: "Doc", Base: "/api/v2/docs"}},
	}
	r := &Registry{}
	r.Register(staticPattern{name: "one", caps: p1})
	r.Register(staticPattern{name: "two", caps: p2})

	got, err := r.ExpandEntity(HostEntity{Name: "Doc"}, []PatternRef{{Name: "one"}, {Name: "two"}})
	t.Logf("err=%v", err)
	if err != nil {
		t.Fatalf("Q1/Q2: merger REJECTED (returned diagnostic): %v", err)
	}
	t.Logf("merged.APIs = %#v", got.APIs)
	if len(got.APIs) != 2 {
		t.Fatalf("Q1: want both APICaps accepted, got %d", len(got.APIs))
	}
}
```

`/tmp/r24b-r5/internal/projection/wire/r24b_r5_wire_probe_test.go`（package `wire_test`）：
```go
package wire_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

func TestR24B_BaseByEntityLastWriterWins(t *testing.T) {
	build := func(apis []tir2.API) (*wire.Contract, []string) {
		dp := &projection.Projection{
			Version: projection.Version,
			Entities: []projection.EntityProjection{
				{Entity: "Ticket", ListKeys: []string{"id", "title", "category"}, GetKeys: []string{"id", "title", "category"},
					Pagination: &projection.RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100}},
				{Entity: "Category", ListKeys: []string{"id", "name"}, GetKeys: []string{"id", "name"},
					Pagination: &projection.RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100}},
			},
		}
		backend := &tir2.Backend{
			App: tir2.App{Name: "demo"},
			Entities: []tir2.Entity{
				{Name: "Ticket", Fields: []tir2.Field{{Name: "id", Column: "id", Type: "id"}, {Name: "title", Column: "title", Type: "string"}, {Name: "category", Column: "category_id", Type: "reference"}}},
				{Name: "Category", Fields: []tir2.Field{{Name: "id", Column: "id", Type: "id"}, {Name: "name", Column: "name", Type: "string"}}},
			},
			Endpoints: []tir2.Endpoint{
				{Resource: "Ticket", Path: "tickets", Actions: []string{"list", "get"}},
				{Resource: "Category", Path: "categories", Actions: []string{"list", "get"}},
			},
		}
		frontend := &tir2.Frontend{
			App: tir2.App{Name: "demo"},
			Pages: []tir2.Page{
				{Kind: "form", Mode: "create", Entity: "Ticket", Path: "/tickets/create", API: "tickets", Fields: []tir2.PageField{
					{Name: "title", Type: "string"},
					{Name: "category", Type: "reference", Selector: &tir2.Selector{
						Entity: "Category", Path: "categories", Display: "name", DisplayColumn: "name",
					}},
				}},
			},
			APIs: apis,
		}
		c, diags, err := wire.Wire(dp, backend, frontend)
		if err != nil {
			t.Fatalf("Wire error: %v", err)
		}
		var paths []string
		for _, v := range c.Views {
			for _, s := range v.Sources {
				paths = append(paths, s.Name+"="+s.Method+" "+s.Path)
			}
		}
		var ds []string
		for _, d := range diags {
			ds = append(ds, d.Code+": "+d.Message)
		}
		return c, append(paths, ds...)
	}

	tickets := tir2.API{Name: "tickets", Entity: "Ticket", Base: "/api/tickets"}
	catA := tir2.API{Name: "categories", Entity: "Category", Base: "/api/categories"}
	catB := tir2.API{Name: "categories_v2_dp", Entity: "Category", Base: "/api/v2/categories"}

	_, out1 := build([]tir2.API{tickets, catA, catB})
	t.Logf("ORDER [categories, categories_v2_dp] -> %v", out1)

	_, out2 := build([]tir2.API{tickets, catB, catA})
	t.Logf("ORDER [categories_v2_dp, categories] -> %v", out2)
}
```
