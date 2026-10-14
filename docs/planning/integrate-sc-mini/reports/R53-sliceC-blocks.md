# R53 — S3d 前置切片 C：v2 前端投影接通 `ps:blocks`（表单分组块）

- worktree：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- 分支 `integrate/sc-mini`，起点 HEAD `619e94b`
- 本批范围：把 v1 已具备的 Presentation-Spec `ps:blocks`（form 页表单分组块）移植到 v2 管线。
- 派工前提已逐条核实（行号为我实际读到的行号，非派工单原文）。

---

## ① 载体设计（tir2 新增字段的逐字定义 + 与 v1 同形的理由）

`internal/tir2/frontend.go`：

```go
// Pages[i].Blocks（加在既有字段之后，未动既有字段序）
Blocks []PageBlock `yaml:"blocks,omitempty"`          // frontend.go:52

// PageBlock 是新类型，字段与 yaml tag 与 v1 tir.PageBlock 逐字同形
type PageBlock struct {                                // frontend.go:61
	ID     string   `yaml:"id"`
	Type   string   `yaml:"type"` // field-group
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}
```

v1 对照（`internal/tir/types.go:350-355`）：

```go
type PageBlock struct {
	ID     string   `yaml:"id"`
	Type   string   `yaml:"type"` // field-group
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}
```

**同形理由**：blocks 是一条「页面呈现」事实（哪几个字段归为哪个具名分组、按什么顺序），与 v1 描述的是同一条事实。两个前端 IR 对同一条事实用同一形状表述，才能让 v2 的 golden、渲染视图模型与 v1 乃至 X6 PS 的 `BlockSpec` 之间是三处同名同义的搬运而不是三套语义。`PageBlock` 只承载逻辑字段名（`Fields []string`）与分组元数据，**不含任何模板/CSS 词汇**（无 class、无 template 名），满足 tir2「后端无关」的约束。

`tir2.PageCol` 一字未改（本批 `Emphasis` 保持切片 B 原样）；`tir2.Page` 既有字段序未动，`Blocks` 追加在 `Lifecycle` 之后。

---

## ② 接线点（`文件:行号` 全清单）

### 载体与投影
| 位置 | 内容 |
|---|---|
| `internal/tir2/frontend.go:52` | `Page.Blocks []PageBlock` 新字段 |
| `internal/tir2/frontend.go:61-66` | `PageBlock` struct（含说明注释） |
| `internal/presentation/spec_v2.go:21-23` | 顶部注释改写：`ps:blocks` 由「需要载体、tir2 不存在」改为「已接通」 |
| `internal/presentation/spec_v2.go:100-113` | `projectFormV2` 注释改写：新增 blocks 半段说明（v1 同源、同拷贝、无第二套语义） |
| `internal/presentation/spec_v2.go:138-148` | blocks 写入：`MaterializeBlocks(*view)` → `page.Blocks`，空则置 nil |

数据源与 v1 完全同源：`MaterializeBlocks(view)`（`internal/presentation/spec.go:337` → `internal/prespec/form.go:23`），**未自创第二套 block 语义**。

### 渲染视图模型
| 位置 | 内容 |
|---|---|
| `internal/render/v2/context_frontend.go:183-184` | `FrontendPageContext` 新增 `HasBlocks bool` / `Blocks []FormBlockView` |
| `internal/render/v2/context_frontend.go:317-326` | 新类型 `FormBlockView{ID, Title, Body}`（对照 v1 `formBlockData`，`internal/render/pipeline/crud_frontend.go:22-26`） |
| `internal/render/v2/context_frontend.go:780-809` | `buildFormPageContext` 内 blocks 填充：按 `p.Blocks` 逐块取字段（跳过 reveal 字段）、`composeFrontendFieldKind(r,"widgets",...,"\n")` 拼 Body、Title 空则回退 ID；有块时不产出扁平 `WidgetsBody`（v1 语义） |

### 模板
| 位置 | 内容 |
|---|---|
| `templates/vue.v2/overlays/form.vue.jet:100-108` | `{{- if .HasBlocks }} … <t-collapse> 逐块 <t-collapse-panel header="{{ .Title }}">{{ .Body }}</…> {{- else }}{{ .WidgetsBody }}{{- end }}` |
| `templates/vue-cap.v2/overlays/form.vue.jet:92-100` | 同上（cap 版结构同族） |

两个 v2 模板的移植来源：`templates/vue/overlays/form.vue.jet:84-94` 与 `templates/vue-cap/overlays/form.vue.jet:94-104`（v1）。**未新增任何 CSS 类/样式**——`t-collapse` / `t-collapse-panel` 是 TDesign 组件，v1 即已内建；仅输出结构。

v1 render 上下文里 `HasBlocks`/`Blocks` 的构造点（派工 §0.1 要求给出）：`internal/render/pipeline/crud_frontend.go:243-267`（`HasBlocks` 在 `:267`），类型定义在 `:38-39`，`formBlockData` 在 `:22-26`。

### 门禁收缩（3 处正向名单）
| 位置 | 内容 |
|---|---|
| `internal/lower/lower.go:243-247` | `frontend.Pending = append(..., "ps:compose","ps:interaction","ps:overlay")`（去掉 `ps:blocks`） |
| `internal/lower/lower.go:204-209` | 新增 `ps:blocks — DROPPED by R50 slice C` 记录（照抄 A/B 的 DROPPED 叙事体例） |
| `internal/compile/v2_ir_test.go:100-106` | 正向 pending 列表去掉 `ps:blocks`；`:93-100` 注释加 slice C 一句 |
| `internal/compile/v2_ir_test.go:117-119` | 负向名单解释注释把「three wired by A/B」改为「four wired by A/B/C」并列入 `ps:blocks`（**名单字面未动**） |
| `internal/conformance/v2_conformance_golden_test.go:183-186` | `psPending` 去掉 `ps:blocks`；`:169-181` 注释加 slice C 一句 |
| `internal/conformance/v2_conformance_golden_test.go:187-191` | `psFrontendSide` 解释注释改为「still-pending three PLUS the four wired by A/B/C」（**名单字面 193-196 未动**） |

### 其余同步注释
| 位置 | 内容 |
|---|---|
| `internal/compile/compile.go:327-337` | 注释由「slices A/B」改为「A/B/C」并列入 blocks；「剩余 pending」由 `ps:compose / ps:blocks` 改为仅 `ps:compose` |

---

## ③ 门禁收缩前后计数（实测）

三处**正向** `ps:*` pending 名单，收缩前各含 **4** 项、收缩后各含 **3** 项：

| 名单 | 收缩前（实测） | 收缩后（实测） | 读到的原文行号 |
|---|---|---|---|
| `internal/lower/lower.go` append | `ps:blocks, ps:compose, ps:interaction, ps:overlay`（4） | `ps:compose, ps:interaction, ps:overlay`（3） | 旧 238-241 → 现 243-246 |
| `internal/compile/v2_ir_test.go` 正向 | `ps:blocks, ps:compose, ps:interaction, ps:overlay`（4） | 同上去掉 blocks（3） | 旧 100-103 → 现 103-105 |
| `internal/conformance/v2_conformance_golden_test.go` `psPending` | 同上（4） | 同上去掉 blocks（3） | 旧 181-184 → 现 183-186 |

**负向**名单（全套 7 项）**一字未动**，实测仍为 7 项：`internal/compile/v2_ir_test.go:121-122`、`internal/conformance/v2_conformance_golden_test.go:194-195`（`ps:blocks, ps:compose, ps:emphasis, ps:form-order, ps:interaction, ps:label, ps:overlay`）。它们断言「后端 IR 永远不得声明前端侧 pending」，仍全强度。

> 说明：我额外只改了这两处负向名单的**解释注释**里的「three wired by A/B」计数（现为 four A/B/C），**名单字面（list literal）零改动**；否则注释会陈述一个已不成立的事实。若 lead 要求连解释注释也逐字冻结，可回退这两处注释。

---

## ④ golden 逐条归因（四类入口）

重生成命令与结果：

| 入口 | 命令 | 结果 |
|---|---|---|
| v2ir（compile） | `regress.sh regen v2ir`（= `S3A3_REGEN_V2IR=1 go test ./internal/compile/...`） | 写 6 个 example golden |
| v2conf（conformance） | `R9B1_REGEN_V2CONF=1 go test ./internal/conformance/...` | 写 3 个 conformance golden（详见下方「测试次序」注） |
| ps-narrow（lower） | `R17_REGEN_PS_NARROW=1 go test ./internal/lower/...` | exit 0，写 1 个 golden |
| x6 expected（手工） | 无测试写它，手工同步 | 见 §⑥ |

逐条归因（每处都能指回 `ps:blocks` 接通）：

1. **`internal/compile/testdata/v2ir/crm/frontend.ir.v2.yaml`**（+24 行）
   - 两个 Customer form 页各新增 `blocks:` 段：`basic`(`field-group`, title `基本信息`, fields `[name, phone]`) 与 `extra`(title `其它`, fields `[level]`) —— 对应 `examples/crm/presentation.yaml:31-37` 的 `groups`。
   - `pending:` 删除 `- ps:blocks` 一行。
2. **`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml`**（手工同步，+14 行）
   - 两个 Customer form 页各新增 `blocks:` 段：`main`(title `基本信息`, fields `[tier, name]`) —— 对应 x6 input `presentation.yaml:31-34` 的 `groups`。
   - `pending:` 删除 `- ps:blocks` 一行。见 §⑥。
3. **`internal/compile/testdata/v2ir/conformance-level1-quote-to-cash/frontend.ir.v2.yaml`**（-1）
   - 仅 `pending:` 删除 `- ps:blocks`。
4. **`internal/compile/testdata/v2ir/conformance-level2-lifecycle/frontend.ir.v2.yaml`**（-1）— 同上。
5. **`internal/compile/testdata/v2ir/conformance-level2-unit-conversion/frontend.ir.v2.yaml`**（-1）— 同上。
6. **`internal/compile/testdata/v2ir/led-erp/frontend.ir.v2.yaml`**（-1）— 仅删 `- ps:blocks`。
7. **`internal/compile/testdata/v2ir/led-erp-full/frontend.ir.v2.yaml`**（-1）— 同上。
8. **`internal/compile/testdata/v2ir/lookup-demo/frontend.ir.v2.yaml`**（-1）— 同上。
9. **`internal/compile/testdata/v2ir/procurement/frontend.ir.v2.yaml`**（-1）— 同上。
10. **`internal/compile/testdata/v2ir/quote-to-cash/frontend.ir.v2.yaml`**（-1）— 同上。
11. **`internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml`**（-1）— 仅删 `- ps:blocks`（该夹具无 groups，故不新增 blocks 段）。

**无关变化排查**：全部 diff 只有「新增 blocks 段」与「pending 删 `- ps:blocks`」两类行，无行号漂移、无格式重排、无其他字段变化。`git diff` 已逐文件人工核对。

**测试次序注（为何 v2conf 那条 `go test` exit=1）**：`go test ./internal/conformance/...` 内，`runner_test.go` 的 `TestLevel1Suite` 等按文件名排在 `v2_conformance_golden_test.go` 之前执行，因此 regen 写入发生在 runner 比较**之后**，runner 当次报 `v2 golden drifted`（exit=1），但 golden 已写盘。随后不带 regen 的正常测试（`regress.sh test ./...`）全绿，确认那次失败纯属同一次 `go test` 内的测试执行次序，不是产物缺陷。

---

## ⑤ 承重突变实验（证明接通真的承重 `ps:blocks`）

**突变设计（语义突变，可编译，非删变量）**：把 `internal/presentation/spec_v2.go` 中 blocks 写入的守卫
`if len(blocks) == 0 {` 改成 `if true || len(blocks) == 0 {` —— 永远走「置 nil 并 return」，使 blocks 写入恒不生效，但代码仍可编译。

- 突变前 `spec_v2.go` sha256：`0547246af80d0cb5a85f48806a8fe286ba73336f9efd0dfd383cfc59442a5c20`
- 命令：`go test -count=1 -run 'TestV2IRGolden/crm' ./internal/compile/...`
- 结果：**变红** —
  ```
  --- FAIL: TestV2IRGolden/crm
      v2_ir_test.go:69: v2 IR golden drifted for crm/frontend.ir.v2.yaml
  ```
  （失败 diff 两侧正是 `blocks:` 段：golden 有、突变输出无。）
- 还原：把 `if true || …` 改回 `if len(blocks) == 0 {`，sha256 **复原为 `0547246af80d0cb5a85f48806a8fe286ba73336f9efd0dfd383cfc59442a5c20`**（与突变前一致）。
- 还原后重跑同一命令：**变绿** `ok github.com/Alan/SoftwareCompiler/internal/compile`。

**判别轴选择说明**：`internal/lower/testdata/ps-narrow-list-columns` 夹具**无 groups/blocks**，其 golden 只断言 pending（对 blocks 语义突变不敏感），故承重轴改用**确有 blocks 的 crm golden**（`internal/compile` 的 `TestV2IRGolden/crm`）。这是「有 blocks 载体」的输入所在轴。

**正向判据（blocks 真的投影出来，不是只改名单）**：`conformance/extensions/presentation.x6/input` 的 spec 声明了 form group（`presentation.yaml:31-34`）。用 regress 构建的 scc 编译该输入，`frontend.ir.v2.yaml` 的两个 form 页**都实际出现**：
```yaml
      blocks:
        - id: main
          type: field-group
          title: 基本信息
          fields:
            - tier
            - name
```
且 `pending:` 已由 4 项 PS 变为 3 项。**端到端**再用 `scc compile examples/crm --frontend vue-tdesign --pipeline v2` 渲染 `CustomerForm.vue`，`<template>` 内实际产出 `<t-collapse>`/`<t-collapse-panel header="基本信息">…<t-collapse-panel header="其它">`，字段落在各自面板内；`--frontend vue-cap` 同样产出。即 blocks 从 PS → tir2 → 视图模型 → 模板产物贯通。

---

## ⑥ 模板移植说明 + x6 golden 手工同步声明

**模板**：`templates/vue.v2/overlays/form.vue.jet` 与 `templates/vue-cap.v2/overlays/form.vue.jet` 的 blocks 段逐字移植自 v1 `templates/vue/overlays/form.vue.jet:84-94` / `templates/vue-cap/overlays/form.vue.jet:94-104`。两 target 差异仅在各自模板既有的周边结构（vue.v2 用 `.TransitionActions`/`jsStr(.Label)`，vue-cap.v2 用 `.Lifecycle`/`.Derives`），blocks 段本身两 target 一致。**未新增任何 CSS 类/样式**：`t-collapse`/`t-collapse-panel` 为 TDesign 组件，v1 已内建，故复用；既无需要也不得自创类名。

**x6 golden 手工同步声明**：
- 派工单 §1.6 点名的 `conformance/extensions/presentation.x6/expected/frontend.ir.v2.yaml` **在仓库中不存在**（实测：`find conformance/extensions/presentation.x6 -type f` 只有 v1 的 `expected/frontend.ir.yaml` 等 6 个文件，无任何 `.v2.yaml`）。可改域里那条路径对应一个不存在的文件，故无可同步对象（既不创建、也不伪造）。
- 真正存在、且**不被任何测试写入/比较**的 v2 孤儿 golden 是：`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml`。核实：`internal/conformance/runner.go:729-735` 对 x6 **只** `compare("backend.ir.v2.yaml")`（frontend 用的是 v1，见 `runner.go:738-754`）；`R9B1_REGEN_V2CONF` 的 `r9b1Samples`（`v2_conformance_golden_test.go:57-61`）只含 level1/level2-lifecycle/level2-unit-conversion 三个，**不含 x6**；无任何 WalkDir 遍历比较该目录（实测 grep 全仓无 `v2ir` 目录遍历比较器）。
- 该孤儿 golden 我已**按编译器实际输出手工同步**：用 regress 构建的 scc 编译 x6 input 取 `ir/frontend.ir.v2.yaml`，据其补齐两个 form 页的 `blocks:` 段并删除 `pending: - ps:blocks`；同步后 `diff` 确认与编译器输出**逐字节一致**（`diff … && echo IDENTICAL`）。
- ⚠️ **显式声明**：这份手工同步**只是「保持诚实」，不是门控**——该文件不被任何测试比较（对应仓库已登记的 `GAP-011`）。因此它即使漏改也不会让任何闸门变红；同步它是为了让这具孤儿 golden 不与实际编译产物说谎。

---

## ⑦ 残留（不得视作已解决）

1. **`internal/conformance/runner.go:738-746` 的解释注释已过时（域外，禁改）**：该段说 x6 的 frontend 投影留在 v1 是因为「field-group blocks，且 tir2 has no carrier for any of them (PageCol is Name/Label/Type only; Page has no Blocks field)」。本批之后，label/emphasis/form-order/blocks 都已有 tir2 载体，仅 **compose** 仍无（`PageCol.Format/Parts/CellExpr`）。即结论「x6.frontend_projection 留在 v1」可能仍成立（v2 对 x6 本就不比较 frontend），但其**陈述的理由已不成立**。`runner.go` 不在本批可改域，故未改；需 runner.go 的 owner 决定：是更新理由，还是真正把 x6.frontend_projection 迁到 v2（后者需 v2 也覆盖 compose 才对 v1 golden 有意义）。**这条不改会让一个已知为假的注释继续存在**。
2. **`ps:compose` / `ps:interaction` / `ps:overlay` 仍 pending**：按派工要求**刻意未动**。compose 需要 `tir2.PageCol` 新增 Format/Parts/CellExpr 载体，属后续切片。
3. **孤儿 golden 无门控（GAP-011）**：`internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml` 依然不被任何测试比较；本批仅手工同步其内容。这是既有登记缺口，未被本批关闭。
4. **负向名单解释注释的计数**：我把两处负向名单的注释从「three wired by A/B」改为「four wired by A/B/C」（名单字面零改动）。若 lead 认为负向区块应整体逐字冻结，这两处注释可回退（回退后注释将陈述一个已不成立的事实）。
5. **派工单 §2 可改域点名的 `conformance/extensions/presentation.x6/expected/frontend.ir.v2.yaml` 不存在**：无对象可改（不创建、不伪造）。见 §⑥。

### 未做的事（明确）
- 未改 `internal/conformance/targetlayer.go`（兄弟会话在途，工作区已是 `M`；我未看、未改、未暂存）。
- 未改 `internal/analytics/**` · `internal/projection/**` · `cmd/**` · `templates/vue/**` · `templates/vue-cap/**` · 三个 `PROGRESS-ARCHIVE-*.md` · `PROGRESS.md` · `DECISION-JOURNAL.md`。
- 未 commit（按要求留给 lead 代提）。

---

## 验证纪律记录

一律经 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`：

- `regress.sh build` → OK（产物 `/tmp/scc-regress/integrate-sc-mini-501/scc`）
- `regress.sh test ./internal/tir2/... ./internal/render/v2/... ./internal/presentation/... ./internal/compile/... ./internal/lower/... ./internal/conformance/...` → 6 包全 PASS
- `regress.sh test ./...` → `PASS ./... (20 packages ok, 0 FAIL)`
- `regress.sh conformance presentation.x6 analytics.x6` → PASS；**计数实测**：`presentation.x6 = 77 checks`、`analytics.x6 = 133 checks`（分别单独运行读取 `checks:` 行），与派工单基线**完全一致，无计数变化**。
- 额外端到端：`scc compile examples/crm --pipeline v2 --frontend vue-tdesign` 与 `--frontend vue-cap` 均成功渲染出 blocks 面板（见 §⑤）。

（注：`scc conformance --extension actions.x6` 在本机以 SIGTERM/137 结束，未纳入本批判断——它不在本批要求的两个扩展内，且可能涉及容器；不计入结论。）

---

## 结论

`ps:blocks` 已从 v1 移植到 v2：tir2 新增同形 `PageBlock` 载体、`ProjectV2` 用同源 `MaterializeBlocks` 写入、渲染视图模型与两个 v2 模板照 v1 范式接通；三处正向门禁名单 4→3、负向名单原样；四个 golden 入口全部归因到本批，承重突变（语义突变→crm 轴变红→还原 sha256 复原→变绿）证明该接通真的承重 blocks 语义。
