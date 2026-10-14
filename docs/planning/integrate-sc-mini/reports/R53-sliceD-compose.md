# R53 — S3d 前置切片 D：v2 前端投影接通 `ps:compose`（组合列）

- worktree：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- 分支 `integrate/sc-mini`，起点 HEAD `7546823`（实测 `git rev-parse HEAD`，工作区另有兄弟会话在途的 `M internal/conformance/targetlayer.go`，**未看/未改/未暂存**）。
- 本批范围：把 v1 已具备的 Presentation-Spec `ps:compose`（列表组合列）移植到 v2 管线。形态由 owner 裁死：**载体照搬 v1（含 `CellExpr`）+ DP 输出 compose 所需列 + 前端装配**。
- 行号锚点：本报告所有 `文件:行号` 为**改动后工作区**的行号（除非注明「改动前」）。派工前提逐条复验见 §①/§⑧。

---

## ① 阶段 0：两个阻塞点的**实跑**证实（非静态推断）

派工单要求先实跑 §1.6 的 `TypeOf("compose")`。实测中两个阻塞点**按管线顺序先后**各暴露一次。步骤：先只落 `tir2.PageCol` 三字段 + `ProjectV2` 追加 compose 列（**不动** `wire.listRowFields`），编译 x6 输入并渲染前端。

**阻塞点 1（DP，先到）** —— 命令：
```
/tmp/scc-regress/integrate-sc-mini-501/scc compile \
  conformance/extensions/presentation.x6/input -o /tmp/x6out --frontend vue-tdesign --backend ""
```
输出（exit 0，stderr）：
```
compile failed: wire: page /customers column "identity" matches no key the entity "Customer" list row carries
```
⇒ 证实 recon A5：compose 列（名 `identity`）既非存储字段、也无 `identity_*` 前缀键，落进 `wire.go:449-464` 的「matches no key」分支。**这不是设计，是 v1 无 wire 阶段的历史事实**。

**阻塞点 2（渲染，DP 修好后到）** —— 命令同上，输出：
```
compile failed: v2 vue-tdesign render: page /customers: column identity: target vue-tdesign declares no language.types entry for "compose"
```
`--frontend vue-cap`（`--backend ""`）给出同形错误：
```
compile failed: v2 vue-cap render: page /customers: column identity: target vue-cap declares no language.types entry for "compose"
```
⇒ 证实 §1.6：两个 target 的 `language.types` 均缺 `compose`，`render/v2/context_frontend.go:583` 的 `r.Target.TypeOf(c.Type)` 覆盖检查在此构建期失败。**两个阻塞点均实跑证实，非静态推断。**

可改域内前提（`internal/tir/types.go:337-347` v1 载体三字段、`spec.go:431-445` v1 投影与 `:391-396` compose Parts 的 PRES-002、`spec.go:497/505/519` 的 `formatParts/sameStrings/cellExpr` 同包可直接复用）—— 逐条读证：**证实**。`templates/vue/target.yaml`/`templates/vue-cap/target.yaml` **无 `language:` 段**（`/usr/bin/grep -n "language\|types:"` 二者均 exit 1）⇒ **v1 没有对应词条**。

---

## ② 载体 + 投影 + DP（设计）

### 载体（`internal/tir2/frontend.go`）
`PageCol` 追加三字段，**逐字照搬 v1** `tir.PageCol`（`internal/tir/types.go:343-346`）的名与 yaml tag；既有字段序未动（`Emphasis` 仍在其原位，三字段追加其后）：
```go
	// frontend.go:82-86 注释：composed-column carrier (ps:compose)，同 v1。
	// frontend.go:99-101
	Format   string   `yaml:"format,omitempty"`    // semantic template e.g. "{name} · {level}"
	Parts    []string `yaml:"parts,omitempty"`     // BIR field names for a composed column
	CellExpr string   `yaml:"cell_expr,omitempty"` // generated JS expression for composed columns
```
⛔ 未加 `Source`（v1 有，v2 不加）；⛔ 未改既有字段。

### 投影（`internal/presentation/spec_v2.go`）
- `ProjectV2` 先建 `known`（每实体累计所有页的 `Fields`+`Columns`，`spec_v2.go:59-72`），与 v1 `Project`（`spec.go:354-369`）同构；list 页走 `projectListColumnsV2(page, view, known[page.Entity])`（`:79`），现返回 `[]diagnostic.Diagnostic`。
- `projectListColumnsV2`（`:112-149`）对 `cs.Kind=="compose"`：逐 `part` 查 `entityFields`，未知 ⇒ 发 **`PRES-002`**（复用族码，消息体与 `spec.go:394` 对齐：`compose column %q references unknown field %q`，`Location=view.ID`，`Source=presentationViewSource(view.ID)`），**并有任一 part 非法则整列跳过**（切片 A 建立的约定：非法列跳过而非塞零值，⛔ 不开新号位）；合法则 `append` 一列：`{Name, Label, Type:"compose", Emphasis, Format, Parts, CellExpr: cellExpr(cs.Format, cs.Parts)}`。`cellExpr` **复用**同包 `spec.go:519`（⛔ 未复制第二份）。
- 顶部 `:24-28` 注释由「compose 未接通」改为「ps:compose 已接通」。

### DP（`internal/projection/wire/wire.go`）
- 抽出 `addField(f tir2.Field)`（`:406-419`），把「字段本体 + money `_currency`/quantity `_unit` 卫星键」的既有逻辑集中一处；plain 列的 `addField` 调用与 compose part 的调用**共用同一路径**。
- `listRowFields` 循环（`:426`）新增 `if col.Type == "compose"` 分支：逐 `part` 取 `fields[part]`，走 `addField`；`fields[part]` 不存在 ⇒ **仍报错**（`wire: page %s compose column %q part %q matches no key …`，`:441`）。plain 列路径（`:447-471`）与错误消息**逐字不变**。
- ⇒ compose 列的 row 键来自其 `Parts`（与 L2 `viewConsumptionSet` 同一条规则：compose 贡献 `Parts` 不贡献列名），**fail-closed 未放宽**：part 既非存储字段、也无对应 L2 前缀键时仍报错。

---

## ③ 渲染层 + target 词汇表 + 模板

### 视图模型（`internal/render/v2/context_frontend.go`）
- `ListColumnView` 增 `CellExpr string`（`:255-265`）；填充点 `:586` 增 `CellExpr: c.CellExpr`，把 IR 的 `cell_expr` 逐字带到模板。
- `:583` 的 `TypeOf` 覆盖循环未改逻辑，注释补一句「compose 是 PS 列 kind 而非 BIR 标量，词汇表带 `compose` 词条」。

### target 词汇表（两个 v2 target）
`templates/vue.v2/target.v2.yaml:65` 与 `templates/vue-cap.v2/target.v2.yaml:75` 各新增 `compose: string`。
- **该表语义与消费点（先读懂再填）**：`language.types` 是「本 target 语言如何拼写一个声明类型」；唯一消费点是 `Target.TypeOf`（`render/v2/target.go:538-540`），前端 list 侧只做**覆盖检查**（`context_frontend.go:583` 丢弃拼写、只用 `err`）。`.Type` 在模板里被比较（`== "address"`），但那读的是**声明类型**不是拼写。
- **v1 是否有对应词条**：**没有**。v1 `target.yaml` 无 `language:` 段，v1 前端渲染直接把 `*tir.Page` 交给 `list.vue.jet`（`render/pipeline/crud_frontend.go:132`），模板引用 `.Name/.Label/.Emphasis/.CellExpr`，**从不做列类型覆盖检查** ⇒ 故 v1 不需要也没有 `compose` 词条。
- 值取 `string`：compose 列经 `cell_expr` 渲染出的就是一个字符串（组件外无标量类型）。⛔ 未把 target 语法烤进 Go：拼写只在 target yaml，Go 只读词汇表。

### 模板（移植自 v1，⛔ 无新增 CSS）
- `templates/vue.v2/overlays/list.vue.jet:23` 与 `templates/vue-cap.v2/overlays/list.vue.jet:19` 的列行末追加 `{{ if .CellExpr }}, cell: (h: typeof import('vue').h, { row }: { row: Record<string, string | number> }) => h('span', {{ .CellExpr }}){{ end }}`，**逐字移植**自 v1 `templates/vue/overlays/list.vue.jet:13` / `templates/vue-cap/overlays/list.vue.jet:19`。
- 与既有 `address` 分支互斥（compose 的 `Type != "address"`），两分支不出现在同一列。
- **未新增任何 CSS 类/样式**：`.em-*` 两个 v2 模板本就有（复用），compose 段只输出 `cell:` 结构。

---

## ④ 门禁收缩（三处正向 3 → 2；两处负向一字不动）

| 位置 | 改动 |
|---|---|
| `internal/lower/lower.go:257-260` | append 列表去掉 `"ps:compose"`（现 `ps:interaction, ps:overlay`） |
| `internal/lower/lower.go:185-220` | 新增 `ps:compose — DROPPED by R53 slice D`（照抄 A/B/C 的 DROPPED 叙事体例）；`:236-239` R12 段落补 slice B/C/D 各句 |
| `internal/compile/v2_ir_test.go:137-145` | 正向列表去掉 `ps:compose`（现 `dp:l1, dp:l4, ps:interaction, ps:overlay`）+ 注释补 slice D |
| `internal/compile/v2_ir_test.go:154-158` | 负向名单**解释注释**改「five wired by A/B/C and R53 slice D」；**名单字面 `:160-161` 七项零改动** |
| `internal/conformance/v2_conformance_golden_test.go:172-186` | `psPending` 去掉 `ps:compose`（现 2 项）+ 注释补 slice D |
| `internal/conformance/v2_conformance_golden_test.go:188-196` | `psFrontendSide` 解释注释改「still-pending two PLUS the five wired」；**名单字面 `:194-195` 七项零改动** |
| `internal/compile/compile.go:327-343` | 陈述「compose 未接通」的注释改写；剩余 pending 收为 `ps:overlay / ps:interaction`；补 Parts 交叉校验一句 |

**负向名单实测仍各 7 项**：`v2_ir_test.go:160-161`、`v2_conformance_golden_test.go:194-195`（`ps:blocks, ps:compose, ps:emphasis, ps:form-order, ps:interaction, ps:label, ps:overlay`）。它们断言「后端 IR 永远不得声明前端侧 pending」，全强度保留；`ps:compose` 仍在其内（已接通的是**前端**侧，后端依旧不得声明）。

---

## ⑤ golden 逐条归因（三类入口）

| 入口 | 命令 | 结果 |
|---|---|---|
| v2ir | `S3A3_REGEN_V2IR=1 go test -count=1 ./internal/compile/...` | 写 **7** 个样本（6 `examples/` + `conformance-presentation-x6`） |
| v2conf | `R9B1_REGEN_V2CONF=1 go test -count=1 ./internal/conformance/...` | 写 3 个 `conformance-level*` |
| ps-narrow | `R17_REGEN_PS_NARROW=1 go test -count=1 ./internal/lower/...` | 写 1 个（`ps-narrow-list-columns`） |

逐条归因（每处都能指回 `ps:compose` 接通；`git diff` 逐文件人工核对，**无第三类行**）：

1. **`v2ir/conformance-presentation-x6/frontend.ir.v2.yaml`**（+9/-1）：list 页 columns 末尾新增 `identity`（`name/label/type: compose/emphasis/format/parts/cell_expr`，对应 x6 input `presentation.yaml:13-19`）；pending 删 `- ps:compose`。
2. **`v2ir/crm/frontend.ir.v2.yaml`**（+9/-1）：list 页新增 `identity`（对应 `examples/crm/presentation.yaml` 的 compose 列）；pending 删 `- ps:compose`。
3. **`v2ir/led-erp|lookup-demo|quote-to-cash|procurement|led-erp-full`（各 -1）**：仅 pending 删 `- ps:compose`（这些输入无 compose 列）。
4. **`v2ir/conformance-level1-quote-to-cash|level2-lifecycle|level2-unit-conversion`（各 -1）**：同上，仅 pending 删 `- ps:compose`。
5. **`lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml`（-1）**：仅 pending 删 `- ps:compose`（该夹具无 compose 列，故不新增列）。

**`data.projection.yaml` 全部未变**（`git status` 未列）：x6/crm 的 compose `Parts` 恰好被普通列覆盖（x6: `name,tier`；crm: `name,level`），故 `row_fields` 不变——见 §⑦ 的诚实说明与边界夹具。

**测试次序注**：`go test ./internal/conformance/...` 内 `runner_test.go`（`TestLevel1Suite` 等）按文件名排在 `v2_conformance_golden_test.go` 之前，故 regen 当次它们先比较旧 golden 报 drifted；golden 已写盘，随后不带 regen 的重跑（`regress.sh test ./...`）全绿，确认该 exit=1 纯属同一 `go test` 内执行次序。

---

## ⑥ 承重突变实验（语义突变、可编译 ⇒ 两轴变红 + fail-closed 闭环）

记录突变前三文件的 sha256，突变后逐一还原并复核 sha256 复原。

### 轴 ①：IR golden
- 突变：`spec_v2.go:143` 的 `CellExpr: cellExpr(cs.Format, cs.Parts)` → `CellExpr: ""`（仍可编译）。
- 命令：`go test -count=1 -run 'TestV2IRGolden/conformance-presentation-x6' ./internal/compile/`
- 结果：**红**（`v2 IR golden drifted for conformance-presentation-x6/frontend.ir.v2.yaml`，失败 diff 两侧正是 `cell_expr: row.name + ' · ' + row.tier`）。
- 还原后 sha256 `2720485…b498e1` 复原，重跑**绿**。

### 轴 ②：渲染轴（新门控 `TestRenderFrontendComposeColumnCell`）
- 突变：`context_frontend.go:586` 填充去掉 `CellExpr: c.CellExpr`（仍可编译）。
- 命令：`go test -count=1 -run TestRenderFrontendComposeColumnCell ./internal/render/v2/`
- 结果：**红**（`a compose column's CellExpr must render as the cell function`）。
- 还原后 sha256 `65396c6…c46d4a` 复原，重跑**绿**。
- **这是本批新增的渲染轴门控**（仿 R53 的 `TestRenderFrontendBlocksRenderPanel`，`pipeline_frontend_test.go:536`）：不经真实 target 目录，用 fixture target 的 `list.vue.jet` 变体（`{{ if .CellExpr }}`）驱动同一视图模型代码路径。⇒ 渲染/产物轴**有**门控（不再是「无门控残留」）。

### fail-closed 闭环 + 塞垃圾
- 负例：`TestWireListRowComposeColumnKeys`（`list_row_crosscheck_test.go:86`）三子测试：正例（part `sku` 未被任何列展示 ⇒ `row_fields` 必含 `sku`）、part 非存储字段（`ghost` ⇒ 报错 `compose column "label" part "ghost"`）、part 是存储字段但 L2 未携带（`note` ⇒ `reads key "note"`）。
- 塞垃圾：把 `wire.go:439-442` 的 `if !ok { return error }` 改成 `if !ok { continue }`（静默吞掉未知 part，仍可编译）⇒ `TestWireListRowComposeColumnKeys/a_compose_part_that_names_no_storage_field_is_refused` **变红**（`a compose part that names no storage field must fail the build`）。还原后 sha256 `a58ed2c…5789ba` 复原，重跑**绿**。
- ⇒ fail-closed 未放宽，且负例是**活的**（能被垃圾打破）。

---

## ⑦ 正向判据（真的产出，不是只改名单）+ 产物级验证

### IR 轴（x6 输入，实际多出 compose 列）
`scc compile conformance/extensions/presentation.x6/input` 的 `ir/frontend.ir.v2.yaml` list 页 columns 实际多出（`/tmp/x6out/ir/frontend.ir.v2.yaml`，与 golden 逐字一致）：
```yaml
        - name: identity
          label: 客户
          type: compose
          emphasis: primary
          format: '{name} · {tier}'
          parts:
            - name
            - tier
          cell_expr: row.name + ' · ' + row.tier
```
pending 由 5 项（含 `ps:compose`）变为 4 项。

### 产物级验证（文本 golden 通过 ≠ 产物可执行；两 target 各一次，实编译）
- `vue-tdesign`：`/tmp/x6out/frontend/src/views/CustomerList.vue:14`
  ```
  { colKey: 'identity', title: '客户', className: 'em-primary', cell: (h: typeof import('vue').h, { row }: { row: Record<string, string | number> }) => h('span', row.name + ' · ' + row.tier) },
  ```
- `vue-cap`：`/tmp/x6out2/frontend/src/views/CustomerList.vue:20`（同一行片段）。
⇒ compose 列从 PS → tir2 → 视图模型 → 模板产物**贯通**。

### DP 侧（**诚实说明**）
x6 该 list 页 `wire` 的 `row_fields`：**before == after == `[id, name, tier]`**（`/tmp/x6out/ir/data.projection.yaml:69-72`，与 golden 未变一致）。原因（非缺陷）：x6 的 compose `Parts = [name, tier]` 恰好被两个普通列覆盖，故按 Parts 派生不产生新键——**x6 输入无法把「按 Parts 派生」与「该页本来就有这些键」分开**。
⇒ 真正能分辨的**边界夹具**是本批新增的 `TestWireListRowComposeColumnKeys` 正例：compose 列 `Parts=["title","sku"]`，`sku` 是 L2 携带的存储字段但**无任何列展示**；断言行键集为 `[id, title, category, sku]`——`sku` 只可能来自 compose 派生。**DP 确实输出了 compose 所需的列。**

---

## ⑧ recon §D 8 条未验证项逐条回答

1. **A5「会撞 :423」** —— **本批证实**（§① 阻塞点 1，实跑）。
2. **`R17_REGEN_PS_NARROW` 是否波及** —— **本批证实：波及（1 行）**。该夹具无 compose 列，但其 golden 的 `pending:` 含 `ps:compose`，随名单收缩而变；`TestPSNarrowListColumnsGolden` 已在 regen 前变红（`ps_narrow_list_columns_golden_test.go:93`）。
3. **`vue-cap.v2` 的 types 是否同缺 `compose`** —— **本批证实：同样缺**（§① 实跑 `vue-cap declares no language.types entry for "compose"`；`templates/vue-cap.v2/target.v2.yaml:53-70` 原来确实无该键）。
4. **v1 渲染是否有「列类型覆盖」检查** —— **本批证实：没有**。v1 `renderFrontendCRUD` 把 `*tir.Page`（`crud_frontend.go:114-133`）直接交给模板；`list.vue.jet` 只引用 `.Name/.Label/.Emphasis/.CellExpr`，`render/pipeline/**` 无任何对 list 列的 `TypeOf` 调用（grep 命中 0）。⇒ v1 无需 `compose` 词条。
5. **x6 `row_fields` 在 ①/② 下是否真不变** —— **本批证实：不变**（§⑦）。⇒ 判 ①/② 必须新造夹具（本批已造，见 §⑦）。
6. **`data_projection.p3_*` 等 v1 正向用例是否全绿** —— **本批证实：全绿**（它们 `pipeline: v1`；`regress.sh conformance`（全扩展）PASS，`presentation.x6 + analytics.x6` 合跑 `T0 compiler: 160 passed, 0 skipped`，与基线一致）。
7. **形态 ② 的边界夹具是否存在** —— **本批确认：此前无；本批新建**（`TestWireListRowComposeColumnKeys` 正例，§⑦）。owner 已裁形态 ①，形态 ② 不落地。
8. **兄弟会话在途的 `targetlayer.go` 是否冲突** —— **本批未读其内容做结论**；`git status` 仍为 `M`，本批**未碰**。本批改到 render/target 层（`context_frontend.go` + 两个 `target.v2.yaml`），与 `targetlayer.go`（conformance 层）无文件重叠；全量 `./...` 与全量 conformance 均绿，**未见冲突**。

**对 recon §C.2「孤儿 golden 无门控（GAP-011）」的更新**：R53 第二段（`3e4a046`）已把 `conformance-presentation-x6` 注册进 `TestV2IRGolden` 的样本表（`v2_ir_test.go:72-75`），故该 frontend golden **现在有门控**；本批的 x6 golden 变红→重生成正是经此门控驱动，不再是手工同步。若需关闭 GAP-011 的登记，属 runner/文档域，本批不改。

---

## ⑨ 残留（不得视作已解决）

1. **x6 DP `row_fields` 对 compose 接通不敏感**：x6（及 crm）的 compose `Parts` 全被普通列覆盖，故这两份 `data.projection.yaml` 在 ①② 下相同。DP 承重目前由 `wire` 单测的边界夹具证明，**产物级 DP golden 无法区分**；若日后要求产物级 DP 判别，需新增一个「compose part 不被任何列展示」的 conformance/示例夹具（超出本批可改域里的 `conformance/extensions/**`，未做）。
2. **`internal/conformance/runner.go:738-753` 的解释注释仍称 x6 frontend 留在 v1 是因为「tir2 无任何 PS 载体」**：本批后 label/emphasis/form-order/blocks/compose 均有 tir2 载体，该理由对 compose 也已不再成立。`runner.go` 由 lead 在改、**禁碰**，未改；留给其 owner 更新理由（或真正迁移 `x6.frontend_projection` 到 v2——后者需 v2 frontend golden 与 v1 golden 语义可比方可）。
3. **`ps:interaction` / `ps:overlay` 仍 pending**：按派工刻意未动。
4. **`internal/conformance/targetlayer.go`（兄弟会话 `M`）**：未看/未改/未暂存；本批未越域。
5. **GAP-011 登记本身**：x6 frontend v2 golden 现有门控（见 §⑧ 末），但仓库文档层的 GAP-011 陈述是否需随之更新，属 runner/文档域，本批不改。

### 未做的事（明确）
- 未改 `internal/conformance/targetlayer.go` · `internal/conformance/runner.go` · `templates/vue/**` · `templates/vue-cap/**`（v1 只读参照）· `internal/render/pipeline/**` · `internal/analytics/**` · `cmd/**` · `conformance/extensions/**` · `PROGRESS.md` · `PROGRESS-ARCHIVE-*.md` · `DECISION-JOURNAL.md`。
- 未新增 CSS 类/样式。
- 未 commit（按要求留给 lead 代提）。

---

## ⑩ 验证纪律记录

一律经 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`：

- `regress.sh build` → OK。
- `regress.sh test ./...` → `PASS ./... (20 packages ok, 0 FAIL)`（含本批新增两个门控）。
- `regress.sh conformance presentation.x6 analytics.x6` → PASS；**计数实测**（合跑口径）：`T0 compiler: 160 passed, 0 skipped`，与派工基线**一致，无计数变化**。
- 额外：`regress.sh conformance`（全扩展）→ PASS（防御性）。
- 端到端：`scc compile conformance/extensions/presentation.x6/input --frontend vue-tdesign|vue-cap --backend ""` 均成功渲染出 compose 单元格（§⑦）。

**突变前 sha256（三文件，均已还原复核一致）**：
- `internal/presentation/spec_v2.go` = `272048549562e49cd139953f2d7be81f5282de5542f4dc6b9a69634dc9b498e1`
- `internal/render/v2/context_frontend.go` = `65396c6b1b1a18d30ca701af268bd2518871ff32d59784360b5682e4efc46d4a`
- `internal/projection/wire/wire.go` = `a58ed2cbde5309ceff75bc94294b8b97983f5ef34edd518baf13ad03ac5789ba`

---

## 结论

`ps:compose` 已从 v1 移植到 v2：`tir2.PageCol` 新增同形 `Format/Parts/CellExpr` 载体（含预烤 `cell_expr`）；`ProjectV2` 追加 compose 列并复用 `cellExpr`、接通 `Parts` 的 PRES-002 交叉校验；DP `wire.listRowFields` 按 `Parts` 派生行键（fail-closed 未放宽）；渲染视图模型 + 两个 v2 模板照 v1 范式接通，两个 target 词汇表各加 `compose` 词条。三处正向门禁 3→2、两处负向名单零改动；三类 golden 全部逐条归因到本批；两轴承重突变（IR golden / 新建渲染门控）均观察到红并还原经 sha256 复核，fail-closed 负例经「塞垃圾」证明是活的。

### 本批文件清单（`git status --short`，仅列本批改动；`M internal/conformance/targetlayer.go` 为兄弟会话在途，非本批）
```
 M internal/compile/compile.go
 M internal/compile/testdata/v2ir/conformance-level1-quote-to-cash/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/conformance-level2-lifecycle/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/conformance-level2-unit-conversion/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/crm/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/led-erp-full/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/led-erp/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/lookup-demo/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/procurement/frontend.ir.v2.yaml
 M internal/compile/testdata/v2ir/quote-to-cash/frontend.ir.v2.yaml
 M internal/compile/v2_ir_test.go
 M internal/conformance/v2_conformance_golden_test.go
 M internal/lower/lower.go
 M internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml
 M internal/presentation/spec_v2.go
 M internal/projection/wire/list_row_crosscheck_test.go   (新增 TestWireListRowComposeColumnKeys + listViewOf)
 M internal/projection/wire/wire.go
 M internal/render/v2/context_frontend.go
 M internal/render/v2/pipeline_frontend_test.go           (新增 TestRenderFrontendComposeColumnCell + composeFixtureTemplates)
 M internal/tir2/frontend.go
 M templates/vue-cap.v2/overlays/list.vue.jet
 M templates/vue-cap.v2/target.v2.yaml
 M templates/vue.v2/overlays/list.vue.jet
 M templates/vue.v2/target.v2.yaml
?? docs/planning/integrate-sc-mini/reports/R53-sliceD-compose.md
```
