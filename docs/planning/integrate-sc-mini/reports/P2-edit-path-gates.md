# P2 · EditPath 两条无门控规则的测试与突变验证

- 仓库：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini`
- 基线：**HEAD `8e02deb`**（下称「基线」）；本文所有行号锚点均基于该提交
- 结论：两条规则各钉住一个测试，且各自只被对应的突变打红；生产代码零改动（两次突变已还原，`git diff` 无输出）

## 1. 两个测试

| # | 规则 | 测试名 | 位置 |
|---|------|--------|------|
| 1 | 无 `mode=edit` 页 ⇒ 不渲染编辑链接 | `TestFrontendListEditEntryAbsentWithoutEditPage` | `internal/render/v2/context_frontend_routes_test.go:127` |
| 2 | 契约无 `update` 动词 ⇒ 不渲染编辑链接 | `TestFrontendListEditEntryAbsentWithoutUpdateVerb` | `internal/render/v2/context_frontend_routes_test.go:168` |

两者都走真实模板路径（`loadRealFrontendTarget(t, "vue-tdesign")` + `fixtureFrontend()`/`fixtureWire()` + `NewWriter(t.TempDir())`），断言落在真实产物 `frontend/src/views/CustomerList.vue` 上。

### 测试 1 断言清单（`:127`）

输入：`fe := fixtureFrontend(); fe.Pages = fe.Pages[:2]` —— 只留 `Pages[0]` list `/customers` 与 `Pages[1]` form/create `/customers/create`，摘掉唯一的 form/edit `/customers/:id/edit`。wire 原样。

| 断言 | 行号 | 内容 | 性质 |
|------|------|------|------|
| a | `:141` | list context `EditPath == ""` | 规则本身（context 层） |
| b | `:151` | 产物**不含** `>编辑</t-link>` | 规则本身（产物层） |
| c | `:155` | 产物**仍含** `>删除</t-link>` | **非空洞性证明**：`RowOps = RowUpdate \|\| RowDelete`，删除仍在 ⇒ `#ops` 槽确实渲染了，编辑链接缺席不是因为操作列整体没出来 |

### 测试 2 断言清单（`:168`）

输入：`fe := fixtureFrontend()` 原样（保留 edit 页）；wire 为 `fixtureWire()` 过滤掉 `Entity=="Customer" && Kind=="update"` 的动作，`r.SetWire(w)`。**`delete` 保留**（摘掉它会让 `#ops` 整体消失，断言退化为空洞）。

| 断言 | 行号 | 内容 | 性质 |
|------|------|------|------|
| a | `:190` | list context `EditPath == ""` | 规则本身（context 层） |
| b | `:203` | 产物**不含** `>编辑</t-link>` | 规则本身（产物层） |
| c | `:207` | 产物**仍含** `>删除</t-link>` | **非空洞性证明**：动词语义上 `RowOps` 仍为真，操作列仍渲染 |
| 前置 | `:193` | `RowUpdate == false` | 输入自检：证明第 2 条动作真的被摘掉了，否则后面三条可能因「输入没生效」而假绿 |

> 断言串用 `>编辑</t-link>` / `>删除</t-link>`，同时覆盖模板的两个分支：`@click="onEdit(row)"`（有前置条件）与 `router.push(...)`（无前置条件），两者结尾一致。

`TestFrontendListEditEntryUsesPagePath`（`:96`）与 `TestFrontendRejectsSecondEditPage`（基线 `:123`，现状 `:230`）未被修改、未放宽。

## 2. 突变验证

两次突变都只改基线 `context_frontend.go:986` 那一处：

```
986:	if ctx.RowUpdate && editPath != "" {
987:		ctx.EditPath = editPath
988:	}
```

### 突变 A（钉测试 1：没有 edit 页时兜底出一个路径）

临时改动（保留 `RowUpdate` 判断，这样交叉对照才有意义）：

```go
	if ctx.RowUpdate {
		ctx.EditPath = editPath
		if ctx.EditPath == "" {
			ctx.EditPath = p.Path + "/:id/edit"
		}
	}
```

- 只跑的用例：`go test ./internal/render/v2 -run '^TestFrontendListEditEntryAbsentWithoutEditPage$' -v`
- 结果：**FAIL**（失败原文逐字，页面转储已省略并标注）：

```
=== RUN   TestFrontendListEditEntryAbsentWithoutEditPage
    context_frontend_routes_test.go:142: list page EditPath = "/customers/:id/edit", want empty: no mode=edit page exists to link to
    context_frontend_routes_test.go:152: the list must carry no edit link when the entity has no mode=edit page:
        <script setup lang="ts">
        ...（此处为完整 CustomerList.vue 转储，含 <t-link … @click="router.push(`/customers/${row.id}/edit`)">编辑</t-link>，省略）
--- FAIL: TestFrontendListEditEntryAbsentWithoutEditPage (0.02s)
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	0.986s
FAIL
```

- 断言 c（删除链接仍在）**未触发** —— 说明这次红是编辑链接回来了，而不是操作列塌了。

### 突变 B（钉测试 2：只看页面不看动词）

临时改动：

```go
	if editPath != "" {
		ctx.EditPath = editPath
	}
```

- 只跑的用例：`go test ./internal/render/v2 -run '^TestFrontendListEditEntryAbsentWithoutUpdateVerb$' -v`
- 结果：**FAIL**（失败原文逐字，页面转储已省略并标注）：

```
=== RUN   TestFrontendListEditEntryAbsentWithoutUpdateVerb
    context_frontend_routes_test.go:191: list page EditPath = "/customers/:id/edit", want empty: the contract serves no update verb
    context_frontend_routes_test.go:204: the list must carry no edit link when the contract serves no update verb:
        <script setup lang="ts">
        ...（此处为完整 CustomerList.vue 转储，省略）
--- FAIL: TestFrontendListEditEntryAbsentWithoutUpdateVerb (0.02s)
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/render/v2	0.494s
FAIL
```

- 前置自检 `RowUpdate == false` 通过（未报错），证明 update 动作确实已从 wire 摘掉；断言 c 未触发。

## 3. 交叉对照（受控）

| 突变 | 测试 1 | 测试 2 | 结论 |
|------|--------|--------|------|
| A（`editPath` 为空时兜底） | **FAIL** | PASS (0.02s) | A 只红测试 1 —— 两条规则在「页缺失」这条轴上解耦 |
| B（只看页面，不看 `RowUpdate`） | PASS (0.02s) | **FAIL** | B 只红测试 2 —— 两条规则在「动词缺失」这条轴上解耦 |

交叉运行命令分别为 `-run '^TestFrontendListEditEntryAbsentWithoutUpdateVerb$'`（突变 A 下）与 `-run '^TestFrontendListEditEntryAbsentWithoutEditPage$'`（突变 B 下）。没有出现交叉变红，即两条门控互不代偿。

## 4. 还原证据

突变 B 之后已把 `:986` 恢复为基线原文。以下两条命令均**无输出**：

```
$ git diff -- internal/render/v2/context_frontend.go
$ git status --porcelain -- internal/render/v2/context_frontend.go
```

（同一次执行加了 `--- diff ---` / `--- status ---` / `--- end ---` 三条分隔标记，标记之间为空。）

持久改动只有测试文件：`internal/render/v2/context_frontend_routes_test.go`（新增两个测试 + 一个 helper）。模板、`internal/projection/wire` 生产代码、`targets.x6` 均未触碰。

## 5. 回归结果

| 命令 | 结果 |
|------|------|
| `/private/tmp/rc/regress.sh build` | **PASS**（exit 0；`[build] scc -> /tmp/scc-regress/scc`，产物已刷新，`build.log` 为空） |
| `/private/tmp/rc/regress.sh test ./internal/render/v2` | **PASS**（exit 0；`ok github.com/Alan/SoftwareCompiler/internal/render/v2 0.860s`） |

未运行 `go test ./...`，未运行 conformance。定向 `-run` 只用于第 2、3 节的突变与交叉对照。

## 6. 规格没写死、我自己定的

| 项 | 我定的做法 | 理由 |
|----|-----------|------|
| 测试落在哪个文件 | `context_frontend_routes_test.go`（追加在既有 edit/create entry 测试旁） | 同一条规则的正反两面放在一起，改规则时两处能同时看到 |
| 共用 helper | 新增 `listContextOf(t, contexts)`（`:214`） | 两个测试都要从 contexts 里挑 list 页；不抽出会重复 8 行。未改动既有用例去用它 |
| 测试 1 是否需要 patch wire | **不需要** | 摘掉的是 edit 页，`fixtureWire().Views[0].ViewID` 是 `/customers/create`，create 页仍在，视图查找不受影响。与 `TestFrontendListCreateEntryUsesPagePath`（`:194`）不同——那里摘掉 create 页才必须 patch `ViewID` |
| 测试 2 的过滤写法 | `kept := w.Actions[:0]` 原地过滤，条件 `Entity=="Customer" && Kind=="update"` | 一次遍历、不动 `Views`、不复制结构体 |
| 测试 2 多一条 `RowUpdate == false` | 加 | 纯输入自检：若过滤失效，测试会因「输入没生效」而假绿；它不表达规则，只保证规则真的被考到 |
| 突变 A 的写法 | 保留 `RowUpdate` 判断，只在 `editPath == ""` 时兜底 `p.Path + "/:id/edit"` | 任务允许保留；保留后突变 A 只影响「页缺失」轴，交叉对照才有信息量 |
| 断言 c 的字符串 | `>删除</t-link>` | 与模板删除链接结尾一致，不受 `:disabled` 分支影响 |

## 7. 行号锚点声明

本文所有 `context_frontend.go`、`pipeline_frontend_test.go`、`context_frontend_routes_test.go` 的既有行号锚点（`:986`、`:919`、`:835`、`:122-138`、`:161+`、`:96`、`:194`）均基于 **HEAD `8e02deb`**。测试文件内的新行号（`:127`、`:168`、`:214`）基于本次改动后的工作区。
