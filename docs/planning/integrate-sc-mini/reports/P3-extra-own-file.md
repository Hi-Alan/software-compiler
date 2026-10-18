# P3-extra-own-file — 作者声明的额外页独占组件文件

## 1. 结论

PS 声明的额外页（presentation view 带 `path`）现在**无论内容是否与默认表单相同**都有自己的组件文件，判据是页面来源（`tir.Page.AdditionalPage`）而非内容等价；模式生成的 create 页与第一张 edit 页保持共用空 stem。共改 3 个源码文件、加 1 份编译夹具、改/增 3 个测试文件。

## 2. 改动清单

| 符号 | 文件 | 语义 |
| --- | --- | --- |
| `tir.Page.AdditionalPage` | `internal/tir/frontend.go` | 新增标记字段 `AdditionalPage bool \`yaml:"-"\``：记录「这一页由 presentation.projectPagesV2 作为作者声明的额外页追加」，**不是**文件名/模板事实；模式页恒为零值；不进入 IR 序列化。 |
| `projectPagesV2` | `internal/presentation/spec_v2.go` | 在 `page := *source` 之后、append 之前置 `page.AdditionalPage = true`；`createPath`/`editPath` 语义与 `buildFrontendPageContexts` 的两段推导未动。 |
| `pageStems` | `internal/render/v2/context_frontend.go` | 新增第三条规则：带标记的页**一律** `stems[i] = pagePathStem(p.Path)`，不进入 `samePageRendering` 合并分支、不写入 `seeds`；零值页保持原两条规则。文档注释写明规则与理由（作者声明的另一张页面 vs 模式生成的同一张屏幕）。 |
| `samePageRendering` | `internal/render/v2/context_frontend.go` | 等价性比较时同时清空 `AdditionalPage`（与清 `Path`/`Mode` 同样处理）；注释说明标记回答「谁声明了这一页」，不回答「它渲染什么」。 |
| `buildFrontendPageContexts` | `internal/render/v2/context_frontend.go` | **未改**：两条额外页 stem 撞车且内容不同仍由它构建失败并点名两条 path 与组件名。 |

`templates/vue*/target.yaml` 的 `paths.form` 早在上一批已读 `{{ .Stem }}`，本批未触碰模板。

## 3. 新增测试与它钉住的属性

| 测试名 | 断言了什么 | 反例（会让它变红） |
| --- | --- | --- |
| `TestFrontendAdditionalPageWithDefaultContentGetsOwnFile`（`internal/render/v2/context_frontend_extra_page_test.go`） | 额外页取 `fixtureFrontend().Pages[1]`（create 页）整体复制，仅改 `Path=/customers/quick-add` 并置标记；先断言两页内容等价（非空性），再断言 `pageStems == ["","","","QuickAdd"]`、组件串 `CustomerList,CustomerForm,CustomerForm,CustomerQuickAddForm`、router 含 `{ path: '/customers/quick-add', component: CustomerQuickAddForm },`、`CustomerQuickAddForm.vue` 被写出、`component: CustomerForm }` 恰出现 2 次且 create/edit 两行都在、不存在 `{ path: '/customers/quick-add', component: CustomerForm }` | 任何按内容等价决定文件的规则：该页回流进空 stem → 组件串第 4 项变成 `CustomerForm`，且默认文件出现第三条路由 |
| `TestFrontendDefaultPagesKeepOneFormFile`（同上文件） | 未追加额外页的 `fixtureFrontend()`：`pageStems == ["","",""]`、组件串 `CustomerList,CustomerForm,CustomerForm`、渲染后 `frontend/src/views` 下 `.vue` 文件恰为 `CustomerForm.vue,CustomerList.vue` | 给所有页都发 stem / 多写一个 form 文件 |
| `TestProjectV2MarksAdditionalPageWithTheDefaultFormsContent`（`internal/presentation/spec_v2_extra_page_test.go`） | 声明字段集与默认表单**完全相同**（`[name, phone, level]`）时，`ProjectV2` 后第 4 页仍 `AdditionalPage == true`，且清空 `Path/API/Mode/AdditionalPage` 后与 create 页 `reflect.DeepEqual` 相等 | 标记由内容推导（内容相同则不置位） |
| `TestProjectV2MaterializesAdditionalPage`（扩写同文件既有测试） | `fe.Pages[3].AdditionalPage == true`，`fe.Pages[:3]` 全部为 `false` | projectPagesV2 未置位，或把模式页也标了 |
| `TestPSAdditionalPageWithDefaultContentKeepsOwnComponent`（`internal/compile/ps_extra_page_test.go` + 夹具 `testdata/pspage/extra-same-fields-page/`） | 编译夹具端到端：router 含 `{ path: '/customers/quick-add', component: CustomerQuickAddForm },`；该路径不得是 `component: CustomerForm`；create/edit 两行仍在；`CustomerQuickAddForm.vue` 存在；`CustomerForm.vue` 仍含 `level` | 与上一条同源（内容相同即合并），或额外页覆盖默认文件 |

夹具 `extra-same-fields-page`：`business.ir.yaml` 由 `extra-form-page` 复制（一个 crud entity，字段 name/phone/level），`presentation.yaml` 的前两个 overlay 视图原样，第三个视图改为 `path: /customers/quick-add`、`fields: [name, phone, level]`（与模式 form 页字段集同名同序）。即「与 create 页只差 path」。

既有测试逐条复跑通过（不改断言）：`TestPageStemsKeepsTheDefaultFileAndNamesAdditionalPages`、`TestFrontendAdditionalPageGetsItsOwnFileAndRoute`、`TestFrontendStemCollisionFailsBuild`、`TestFrontendSecondEditPageKeepsListEntryOnFirst`、`TestFrontendListEditEntryAbsentWithoutEditPage`、`TestFrontendListEditEntryAbsentWithoutUpdateVerb`。

## 4. 证伪实测

临时改动（仅在 `pageStems` 内，其余不动）：

```go
// FALSIFICATION PROBE (temporary): the marker branch is disabled so the
// appended page falls through to the content comparison below.
if false && p.AdditionalPage {
    stems[i] = pagePathStem(p.Path)
    continue
}
```

`go test ./internal/render/v2 -run TestFrontendAdditionalPageWithDefaultContentGetsOwnFile -count=1 -v` —— **红**（原始输出每行带 `context_frontend_extra_page_test.go:<行>:` 前缀，此处省行号）：

```
page /customers/quick-add stem = "", want "QuickAdd"
components = CustomerList,CustomerForm,CustomerForm,CustomerForm, want CustomerList,CustomerForm,CustomerForm,CustomerQuickAddForm
--- FAIL: TestFrontendAdditionalPageWithDefaultContentGetsOwnFile
```

还原（恢复 `if p.AdditionalPage { ... }`，无探针残留，`grep -r FALSIFICATION internal/` 为空）后复跑：`--- PASS: TestFrontendAdditionalPageWithDefaultContentGetsOwnFile`；同一次复跑 `TestPSAdditionalPageWithDefaultContentKeepsOwnComponent` 亦 PASS。

## 5. 默认产物不变：兜底断言

用 `TestFrontendDefaultPagesKeepOneFormFile`（§3 第 2 行）兜底：未追加额外页时 stem 全空、组件全为默认名、`src/views` 下只有两个默认 `.vue`（`.gitkeep` 是 target 自带的目录占位，非页面组件，断言只看 `.vue`）。

没有做 HEAD 二进制对照，两条理由：

1. 本特性本身尚未提交：工作区里额外页机制（`projectPagesV2`、`paths.form` 的 `Stem`、`pageStems`）都是已改未提交状态，HEAD 里没有额外页机制，diff 会被上一批改动整体污染，无法归因到本批；
2. 标记是 `yaml:"-"`，不进 IR；对零值页 `pageStems` 的取值路径逐字节未变（新增分支只在 `AdditionalPage == true` 时命中），因此落盘产物不可能因本批改变，兜底断言比一次污染严重的 diff 更能说明问题。

## 6. 回归结果

```
.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
  [build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc   (PASS)

.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./internal/presentation ./internal/render/v2 ./internal/compile
  PASS  ./internal/presentation
  PASS  ./internal/render/v2
  PASS  ./internal/compile
```

逐包计数（同批 `go test -count=1 -v`，日志目录 `/tmp/scc-regress/integrate-sc-mini-501/log-30994/`）：

| 包 | PASS | FAIL | SKIP |
| --- | --- | --- | --- |
| `./internal/presentation` | 45 | 0 | 0 |
| `./internal/render/v2` | 128 | 0 | 0 |
| `./internal/compile` | 56 | 0 | 0 |

无 skip，故无 Reason 需列。全程未使用根目录陈旧 `./scc`。

## 7. 边界与未做

- `yaml:"-"` ⇒ 落盘 `ir/frontend.ir.yaml` 重读后标记丢失，读回的页会被当作模式页。**已核实生产路径不存在「读盘 IR 再渲染」**：
  - 生产写出点唯一：`internal/compile/compile.go` 的 `writeYAML(filepath.Join(irDir, "frontend.ir.yaml"), frontend)`；渲染紧随其后，用的是**同一个内存变量** `frontend`，不是从磁盘读回。
  - 其余所有 `frontend.ir.yaml` 提及点都在测试/断言侧：`internal/conformance/runner.go`（`sample.compare(...)` 逐字节比对 golden）、`internal/conformance/layout_x6.go`（比对 + 解码页面做 layout 断言）、`internal/compile/*_test.go`、`internal/lower/*_test.go`。它们只读不渲染。
  - 结论：当前不是生产缺陷；登记为**限制**——若将来出现 IR-only → Render 的二次渲染入口，额外页会在那次渲染里退回共用文件。本批不修（修法是在 IR 里落一个可序列化的来源字段，属语义扩展，不在允许域内）。
- 未做：未给 `buildFrontendPageContexts` 的撞车检查加额外分支（按派工单要求不动）；两条额外页 stem 相同且内容不同仍由既有检查失败并点名两 path 与组件名。

## 8. 未解决 / 风险

- 无阻塞项。
- 低风险备注：`gofmt -l` 仍会列出 `internal/render/v2/context.go`、`context_layout.go`、`internal/presentation/layout.go` 以及 `context_frontend.go`（仅文件末尾多余空行，HEAD 里即如此）。这些是本批之前就存在的格式偏差，未顺手格式化，以免把无关 diff 混进本批。
