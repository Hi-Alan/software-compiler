# P2-edit-path：列表页「编辑」链接改读编辑页的 `Path`

- 仓库：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`，分支 `integrate/sc-mini`，HEAD `7ee9ce3`。
- 锚点：本文所有行号基于**当前工作区**（含 P1 CreatePath / P1 pagination、P2 路由枚举的未提交改动）。未 `git add`/`commit`。
- 范围：`internal/render/v2/context_frontend.go`、`templates/vue/overlays/list.vue.jet`、`templates/vue-cap/overlays/list.vue.jet`、`internal/render/v2/context_frontend_routes_test.go`（新增测试文件，P2 未跟踪产物）。未触碰 `targets.x6`、`prespec`、`presentation`、`target.yaml`、`lower.go`、`conformance/**`、`pipeline.go`。

## 1. 改前拼接点实测（两条独立证据）

### 证据 A：按语义检索编辑链接（`grep -n "edit"`，当前工作区）

| 文件 | 命中行 | 编辑链接拼接点数 |
|---|---|---|
| `templates/vue/overlays/list.vue.jet` | `:76`（`onEdit(row)` 函数体）、`:356`（`RowUpdateDisabled` 为空的分支）、`:451`（另一处表格的同名分支） | **3** |
| `templates/vue-cap/overlays/list.vue.jet` | `:290`（该处**无任何门控**，无条件渲染） | **1** |

### 证据 B：按字面形态检索（`grep -n '}/edit`'` 与 `grep -c 'row.id}/edit'`）

| 文件 | `grep -n '}/edit`'` 行号 | `grep -c 'row.id}/edit'` |
|---|---|---|
| `templates/vue/overlays/list.vue.jet` | 76 / 356 / 451 | **3** |
| `templates/vue-cap/overlays/list.vue.jet` | 290 | **1** |

两条证据的计数一致：**vue 3 处，vue-cap 1 处**。

### 对 `P2-pages.md:143` 的订正

`docs/planning/integrate-sc-mini/reports/P2-pages.md:143` 写「vue 3 处、vue-cap 2 处」。**`2 处` 是过期/口径不一致的计数**，依据：

- `git show HEAD:templates/vue-cap/overlays/list.vue.jet` 里与本议题相关的路径拼接点共 2 个，但只有 1 个是**编辑**链接：`:288`（`` router.push(`{{ .Path }}/${row.id}/edit`) ``）与 `:236`（`router.push('{{ .Path }}/create')`，**create** 按钮）。即「2」把 create 拼接点也算进了「编辑链接」栏，与 vue 一侧的「3」口径（只数编辑链接；vue HEAD 的 create 拼接点在 `:316`，未计入）不一致。
- 同一命令在 HEAD 的 vue 模板上是 4 个（编辑 76/356/451 + create 316），vue-cap 是 2 个（编辑 288 + create 236）。
- P1 已把 vue-cap 的 create 按钮改成 `.CreatePath`（见 `git diff templates/vue-cap/overlays/list.vue.jet` 的 `@@ -233,7 +233,9 @@` 段），因此工作区里 vue-cap 只剩 **1 个**编辑拼接点。

结论：**改前真实基数是 vue 3 处、vue-cap 1 处**；报告中「vue-cap 2 处」应订正为 1 处，且原因不是 P1 改了编辑链接，而是原计数混入了 create 拼接点。

## 2. `EditPath` 的推导形态与门控口径

### 推导（`internal/render/v2/context_frontend.go`）

- 字段：`FrontendPageContext.EditPath`（`:247-256`，紧邻 `CreatePath`，英文注释沿用既有风格）。
- 建表：`buildFrontendPageContexts` 里 `editPath := map[string]string{}`（`:829-854`），只收 `Kind == "form" && Mode == "edit"`。
- 多个 `mode=edit` 页面：**构建失败**（在 `:841-851`），错误列出该实体**全部** edit 页 path，顺序为 `fe.Pages` 的 IR 顺序（确定性），不取第一个。
- 赋值：`buildListPageContext` 新增 `editPath` 形参（`:897`），调用点在 `:869`；`if ctx.RowUpdate && editPath != ""` 时写入 `ctx.EditPath`（`:982-988`）。
- 模板：`{{ replace(.EditPath, ":id", "${row.id}", -1) }}`，即 jet 内置的 `strings.Replace`，把唯一 `:id` 换成 `row.id`（vue `:79/:360/:455`，vue-cap `:291`）。

### 门控口径的选择：把 `RowUpdate` 折进 `EditPath`，模板只留 `.EditPath` 一道门

理由：

1. **两份模板必须同口径**。vue 原本有 `{{- if .RowUpdate }}` 门，vue-cap 原本**一道门都没有**。若保留 `RowUpdate` 门再各自嵌 `EditPath`，vue-cap 仍需补一道 `RowUpdate` 才对齐，等于两份模板对「编辑链接何时存在」写两套条件；折成 `EditPath` 后两份模板的判据是同一个字段、同一个语义。
2. **单字段承载合取语义，消除「半真」组合**。`RowUpdate` 为真但无 edit 页，或反之，都只会产出坏链接；把一个合取事实拆成两个模板条件，任何一处漏写就退化成今天的 bug。`EditPath` 的注释（`:247-256`）明确写了它同时要求 update 契约与 edit 页。
3. `RowUpdate` 本身仍用于 `RowOps` 计算（`:884`），未被删除，语义没有丢。
4. 附带修掉一条死代码路径：`onEdit` 函数体推的是 `EditPath`，若只按 `RowUpdateDisabled` 门控，会出现「有谓词、无 edit 页」的空路径死函数；现在 `onEdit` 的定义同时要求 `EditPath`（vue `:70-81`）。

## 3. 多 edit 页的错误消息原文与钉住它的测试

原文（由临时探针实测取得，探针随后删除，未留在仓库）：

```
entity Customer has 2 mode=edit pages (/customers/:id/edit, /customers/:id/addressEdit); a list page carries one edit entry, so taking the first would silently drop the others — keep exactly one mode=edit page per entity
```

钉住它的测试：

- `TestFrontendRejectsSecondEditPage`（`internal/render/v2/context_frontend_routes_test.go:123`）：把 `fe.Pages[2]`（`mode=edit`）克隆到 `/customers/:id/addressEdit`，断言**构建失败**、错误里同时含 `/customers/:id/edit` 与 `/customers/:id/addressEdit`、且含 `mode=edit`。
- `TestFrontendListEditEntryUsesPagePath`（同文件 `:96`）：把**唯一** edit 页改到 `/customers/:id/addressEdit`，断言产物里出现 `` router.push(`/customers/${row.id}/addressEdit`) ``、且不出现 `${row.id}/edit`——证明链接来自页面 `Path` 而非 list path 拼接。

### 对 `TestFrontendRoutesEnumerateEveryPage` 的处置

原测试用 `Mode` 仍为 `edit` 的第三页并期望渲染成功，改后按规则 3 必须失败。因此：

- 原测试保留，但第三页的 `Mode` 改成 `"duplicate"`（`:49-93`）。它承载的主张「路由按页面枚举、每页按自身 path 注册、共用一个组件、只 import 一次、landing redirect 仍是 list 页」**断言一条未放宽**，只是不再借 `mode=edit` 这个已被规则 3 拒绝的形状。
- 否定面由新测试 `TestFrontendRejectsSecondEditPage` 承接，**没有**为了让测试变绿而把实现改回「静默取第一个」。

## 4. crm 生成的那一行原文

`examples/crm`，`--backend laravel --frontend vue-tdesign`，`<out>/frontend/src/views/CustomerList.vue:50`：

```
          <t-link theme="primary" @click="router.push(`/customers/${row.id}/edit`)">编辑</t-link>
```

与改前逐字相同；来源已是 `/customers/:id/edit` 这个页面的 `Path`（`replace` 只替换 `:id`）。

顺带用 cap 前端复核同口径（`--backend laravel-cap --frontend vue-cap`），`CustomerList.vue:88`：

```
          <t-link theme="primary" @click="router.push(`/customers/${row.id}/edit`)">编辑</t-link>
```

## 5. 执行的命令与结果

| 命令 | 结果 |
|---|---|
| `/private/tmp/rc/regress.sh build` | 通过，产物 `/tmp/scc-regress/scc`（mtime 23:55，晚于最后一次 Go 改动的 23:54，确认为新构建） |
| `/private/tmp/rc/regress.sh test ./internal/render/v2` | **PASS**（含未改动的 `context_frontend_action_test.go` 对 `` `${row.id}/edit` `` 的三处断言） |
| `go test ./internal/render/v2 -run 'TestFrontendListEditEntryUsesPagePath\|TestFrontendRejectsSecondEditPage\|TestFrontendRoutesEnumerateEveryPage' -v` | 3 个用例逐个 PASS（仅用于确认新用例真的跑到） |
| `scc compile examples/crm --backend laravel --frontend vue-tdesign -o $(mktemp -d)` | 成功（pages: 9，pending: 2），输出路径在第 4 节 |
| `scc compile examples/crm --backend laravel-cap --frontend vue-cap -o $(mktemp -d)` | 成功，输出路径在第 4 节 |

中间失败一次，已修复：首版模板写的是 jet 的「无括号」函数调用 `{{ replace .EditPath ":id" "${row.id}" -1 }}`，jet 解析器在 `.EditPath` 处报 `parsing pipeline: unexpected token '.EditPath' (expected pipe or right delimiter)`；改为标准调用语法 `{{ replace(.EditPath, ":id", "${row.id}", -1) }}` 后通过。**`-1` 作为 `int` 实参可正常传入 `strings.Replace`，产物即第 4 节的字面结果**，无需退回 JS `.replace` 写法。

## 6. 「规格没写死、我自己定了」的清单

1. **错误消息措辞**：`entity %s has %d mode=edit pages (%s); a list page carries one edit entry, so taking the first would silently drop the others — keep exactly one mode=edit page per entity`。规格只要求「写明全部 path + 为什么 + 顺序确定」，具体文字与「保持每实体一个 mode=edit 页」的整改建议是我定的。
2. **拒绝时机**：在 `buildFrontendPageContexts` 建表时立即返回 error（规格只说「构建失败」），因此即便该实体没有 list 页也会失败——因为多 edit 页本身就说明 IR 与该不变式冲突，而该函数的 `error` 返回是现成的失败通道。
3. **`EditPath` 只在同时有 update 动词与 edit 页时非空**（折入口径），而不是「只要有 edit 页就填、模板再判 `RowUpdate`」。
4. **`onEdit` 的门**改为「`.EditPath` 且 `.RowUpdateDisabled`」双层，外层新门是为了消除空路径死函数。
5. **`TestFrontendRoutesEnumerateEveryPage` 的第三页 `Mode` 取 `"duplicate"`**：规格允许「保留一条正例、`Mode` 不取 edit」，具体取值由我定；它不影响路由与组件去重（`Mode` 仅在 `create` 偏好与 `samePageRendering` 里被忽略/比较）。
6. **vue-cap 的编辑链接新增了 `{{- if .EditPath }}` 门**（改前完全无条件）。这是「两份模板口径一致」的直接后果，也让 cap 前端在无 edit 页时不再渲染死链接；crm-cap 产物文本不变（第 4 节）。
7. **测试放置**：两个新用例都放在 `context_frontend_routes_test.go`（P2 的页面枚举测试文件），而非新建文件，因为二者都是「页面集合 → 链接/路由」这条不变式的一部分。

## 7. 未做但值得记一笔

- `templates/{vue,vue-cap}` 的 list 模板里，`RowOps` 门控在 vue 有、vue-cap 没有（cap 的操作列无条件渲染）。这是既有分歧，不在本批允许的目标内，未动。
- `EditPath` 的 `:id` 替换在模板侧完成（`replace`），未在 Go 里新增第二个「已替换」字段：模板侧可行且产物逐字相同（第 4 节），新增字段会让同一事实出现两个来源。
