# R50 切片 A —— v2 前端投影：接通 `ps:label` + `ps:form-order`

批次：`r50-projectv2-sliceA`（实现批）
仓库：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
分支：`integrate/sc-mini`，`HEAD=d208af5`（任务书写的 `867227c` 已前进到 `d208af5`；本批全部行号锚点已用 `git show HEAD:<file>` 复核）
方案依据：`docs/planning/integrate-sc-mini/reports/R49-v2-frontend-proj-plan.md`

**结论：切片完成，4 包 + 2 extension 全绿。** 唯一与任务书字面不符之处见 §5（`:88-102`「原样保留」在执行时被证伪，已按既有断言的自我表述「re-examined and attributed — not regenned」收窄，未放宽覆盖）。

---

## 1. 改动清单（工作区行号 / HEAD 锚点）

| 文件 | 类型 | 位置 |
|---|---|---|
| `internal/presentation/spec_v2.go` | **新增** | 新函数 `ProjectV2` / `projectListColumnsV2` / `projectFormV2`（整文件 96 行） |
| `internal/compile/compile.go` | 改 | `runV2` 内、`lower.Lower`（HEAD `:322`）之后、`wire.Wire`（HEAD `:339`）之前插入 `if found { presentation.ProjectV2(frontend, spec) }`（工作区 `:328-341`） |
| `internal/lower/lower.go` | 改 | ①注释 `ps:label`/`ps:form-order` 两条 bullet 改写并新增「DROPPED」小段（HEAD `:187`/`:190` 所在块）；②pending append（HEAD `:226-234`）删去 `ps:form-order`、`ps:label` 两行 |
| `internal/compile/v2_ir_test.go` | 改 | 前端 must-contain 名单（HEAD `:96-97`）同步删两条 → 5 条；后端 must-not 名单 **保持 7 条**（见 §5 说明） |
| `internal/conformance/v2_conformance_golden_test.go` | 改 | `psPending`（HEAD `:177-179`）收缩为 5 条；**新增** `psFrontendSide` 7 条专供后端 must-not 断言 |
| `internal/conformance/presentation_x6_ps_independence_test.go` | 改 | ①头注释 `:14-55` 重写；②frontend 断言（HEAD `:80-85`）由 `a != b` **反转为 `a == b`**；③DP/backend 段（HEAD `:93-105`）**拆分**（见 §5）；④新增 `decodeDPMap` helper + `reflect` import |
| `internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml` | 改 | 头注释 `:16-19` 改写（原文「v2 does not consume PS labels」已失效） |
| 11 个 golden | 重生成 | 见 §3 |

⛔ 未触碰：`templates/**`、`internal/tir2/**`、`internal/analytics/**`、`conformance/extensions/**`、既有报告正文、`internal/conformance/targetlayer.go`（工作区里它是兄弟会话的在途改动，本批零改）。

**零新增 tir2 字段** —— 载体 `tir2.PageCol.Label`、`tir2.Page.Fields` 均已存在，符合切片约束。

---

## 2. `ProjectV2` 规格（镜像 v1）

- 入口 `ProjectV2(frontend *tir2.Frontend, spec *Spec)`，纯叠加、**不重复校验**（v2 侧 PS 已是 build-fatal 门禁，`compile.go:303-310` 的 R18）。
- `projectListColumnsV2` 镜像 v1 `spec.go:425 projectListColumns` 的**普通列 label 覆写**（`:447-450`）。compose 列**跳过**：`tir2.PageCol` 无 `Format/Parts/CellExpr`，且 compose 列名匹配不到任何存储键会让 `wire.listRowFields` 报错——那是 `ps:compose`（切片 D）的事。
- `projectFormV2` 镜像 v1 `spec.go:458 projectForm` 的 `EffectiveFormFields` 重排（`:463-468`）。`ps:blocks` 部分不移植（`tir2.Page` 无 `Blocks`）。
- 数据源：`internal/prespec` 的 `ColSpec.Label`（`types.go:111`）、`EffectiveFormFields`（`form.go:4`）；复用同包 `findView`。

---

## 3. golden 变化逐条归因（10 v2ir + 1 lower）

`regress.sh regen v2ir` 不覆盖 conformance-3 与 lower-1，故分层 regen：
`S3A3_REGEN_V2IR=1`（compile 6 例）· `R9B1_REGEN_V2CONF=1`（conformance 3 例）· `R17_REGEN_PS_NARROW=1`（lower 1 例）· `conformance-presentation-x6` **无 regen 开关，按 R25 惯例手工重建**。

### 3.1 仅「pending 段少两行」（`ps:form-order` / `ps:label` 消失）—— 9 个前端 golden

`crm`、`led-erp`、`led-erp-full`、`lookup-demo`、`procurement`、`quote-to-cash`、`conformance-level1-quote-to-cash`、`conformance-level2-lifecycle`、`conformance-level2-unit-conversion`。

每个均为 `-2` 行，位置固定在 `pending:` 段。**归因：`lower.go` 的 pending append 是无条件的，与 fixture 是否 PS-bearing 无关。** 其 `backend.ir.v2.yaml`、`data.projection.yaml` **逐字节不变**（后端从不声明 `ps:*`；这些 fixture 的 wire `input_fields` 顺序无变化）。

### 3.2 真投影 —— `conformance-presentation-x6/frontend.ir.v2.yaml`（20 行）

| 变化 | 归因 |
|---|---|
| list 列 `name` 的 `label: 名称` → `客户名称` | `ps:label` 生效（PS `customer.list.default` 声明 `{name: name, label: 客户名称}`） |
| create 表单 fields `[name, tier]` → `[tier, name]` | `ps:form-order` 生效 |
| edit 表单 fields `[name, tier]` → `[tier, name]` | 同上（v1 `findView` 按 entity+kind 命中，create/edit 共用同一 form view，逐一镜像） |
| `pending:` 少 `ps:form-order`、`ps:label` 两行 | 见 §4 |

### 3.3 `conformance-presentation-x6/data.projection.yaml`（4 行）

`wire:` 段两个 form view 的 `input_fields` 顺序 `[name, tier]` → `[tier, name]`。**归因：`wire.Wire` 从 `frontend.Pages[].Fields` 构建 `input_fields`（`internal/projection/wire/wire.go:286-288`）。** 因为投影按指令排在 `wire.Wire` 之前，wire 读到的就是投影后的表单页⇒DP 的 L4 段随之变化。`entities:`（L2 键集）**不变**。详见 §5。

### 3.4 `internal/lower/testdata/ps-narrow-list-columns/golden/frontend.ir.v2.yaml`

Customer list 列 `name` `label: 名称` → `姓名`（PS `customer.list.default` 声明 `label: 姓名`）＋ pending 少两行。Order 页无 label/order 变化（PS 声明与 BIR 默认一致）。

### 3.5 `crm` 是否 PS-bearing —— **本轮已查明：是**

`examples/crm/presentation.yaml` **存在**（app `crm`，declares customer.list / customer.form / contact.list / contact.form）。但 `crm` 前端 golden **只**发生 §3.1 的 pending 两行变化，**无** label/order 实际投影，原因已逐条核对：

- `customer.list` 普通列 `phone` label `电话` —— 与 BIR 默认 `电话` 相同；
- `customer.form` groups `[name, phone] + [level]` → `EffectiveFormFields = [name, phone, level]` —— 与 BIR 顺序相同；
- `contact.list` 列 `name/email/customer` label 与 BIR 全部相同；
- `contact.form` fields `[name, email, customer]` —— 与 BIR 顺序相同；
- `customer.list` 的 `identity` compose 列不在本切片（`ps:compose`），故未 append。

**⇒ `crm` 是 PS-bearing，但其 PS 恰好复述 BIR 默认值，因此只受 pending 段影响。** 这一点任务书标为未确证，现确证。

---

## 4. `ps:*` 7 → 5 的证据

| 证据点 | 位置 | 内容 |
|---|---|---|
| 前端 golden pending 段 | 10 个 `frontend.ir.v2.yaml` | 由 `dp:l1 dp:l4 ps:blocks ps:compose ps:emphasis ps:form-order ps:interaction ps:label ps:overlay` 变为 `dp:l1 dp:l4 ps:blocks ps:compose ps:emphasis ps:interaction ps:overlay` |
| 产出源 | `internal/lower/lower.go:226` append | 删除 `"ps:form-order"`、`"ps:label"` 两行 |
| 正向门禁 | `TestPresentationX6V2ReadsPS`（反转后） | x6 with/without PS 的 `frontend.ir.v2.yaml` **必须不同** ⇒ 通过，证明两类事实确实进入前端 IR |
| 后端反向门禁 | `v2_ir_test.go` / `v2_conformance_golden_test.go` | 后端仍**不含** 7 条中任意 `ps:*`（本批保持 7 条反向名单，未放宽） |

后端 pending 的精确 15 条（`internal/compile/capabilities_probe_test.go:53-69`）**未受影响、未改动**：其 docstring `:37-52` 自述只登记后端 pending，`ps:*` 只挂 `Frontend.Pending`，`go test` 全绿佐证。

**真投影证明**：`conformance-presentation-x6`（§3.2）与 `ps-narrow`（§3.4）两个 PS-bearing 输入的前端 golden 出现 label 实际改写与 form 重排 —— 本切片不止改名单。

---

## 5. ⚠️ 与任务书字面不符的唯一一点（请 lead 裁决）

任务书要求 `presentation_x6_ps_independence_test.go` 的 `:88-102`（DP/backend 段）**「原样保留」**。执行后该段**变红**，原因已归因（§3.3）：投影按指令排在 `wire.Wire` 之前，`wire.Wire` 从投影后的 `frontend.Pages[].Fields` 构建 DP 的 `wire.views[].input_fields`（`wire.go:286-288`），故 x6 的 `data.projection.yaml` 的 **L4 `wire:` 段顺序**随 `ps:form-order` 变化。

该断言自身的错误信息即写明此情形应「re-examined and attributed — not regenned」，故按此办理——**拆分**而非删除或放宽：

- `backend.ir.v2.yaml`：保留「必须逐字节不变」（实测确实不变）。
- `data.projection.yaml`：改为两条更精确的断言：
  1. `entities:`（L2 键集）**必须相同**——原断言真正关心的「该 fixture 授予全字段 ⇒ 窄≡宽」性质，仍被钉死；
  2. `wire:`（L4）**必须不同**——否则说明 `ProjectV2` 没有排在 `wire.Wire` 之前（或没接线）。

净效果：覆盖**未减弱**（L2 稳定性 + 接线位置都被显式钉住），只是不再要求整文件字节相等。

**备选方案**：若 lead 坚持 `:88-102` 逐字保留 + DP 不变，唯一改法是把 `ProjectV2` 的调用点移到 `wire.Wire` **之后**（1 行）。代价：写出的 `frontend.ir.v2.yaml`（表单字段 PS 序）与 DP `wire.input_fields`（BIR 序）在**顺序上不一致**——wire 契约会描述一个未实际产出的前端。**我判定该不一致比 DP 变化更糟**（wire 契约应描述真实产出的前端），故选择保留「lower 之后、wire 之前」的显式位置指令并收窄断言。请 lead 确认。

---

## 6. 验收结果（`scc-lowcost-regress`）

| 命令 | 结果 |
|---|---|
| `regress.sh test ./internal/compile ./internal/lower ./internal/conformance ./internal/presentation` | **4/4 PASS** |
| `go test -count=1 ./internal/...`（额外加跑，防波及其他包） | **rc=0，0 FAIL** |
| `regress.sh conformance presentation.x6` | **PASS**（T0 compiler: **77 passed**, 0 skipped） |
| `regress.sh conformance analytics.x6` | **PASS**（T0 compiler: **133 passed**, 0 skipped） |

**正向判据**：反转后 `TestPresentationX6V2ReadsPS` 通过（x6 前端 IR 带/不带 PS **不等**）。反转前（HEAD 基线，`git stash` 实测）该测试亦 PASS——因为它当时断言的是「必须相同」。接通后旧断言的 `a != b` 分支会触发 error（即「旧断言变红」），反转后 `a == b` 分支转绿。语义链条完整。

---

## 7. 未完成 / 后续

- 本切片**不覆盖** `ps:compose` / `ps:emphasis` / `ps:blocks`（各需新增 tir2 字段与模板/适配器改动，见 R49 §6.3 的 B/C/D 批）。前端 pending 保留这 3 条 + `ps:interaction` / `ps:overlay`。
- `internal/presentation` 同时 import `tir` 与 `tir2`：**无循环依赖**（`tir2` 不 import 任何 internal 包，已 grep 验证），包结构无需改动。
- golden `conformance-presentation-x6` 无 regen 开关，本批按 R25 惯例手工重建（用 `scc compile` 产出覆盖三件 artifact），并由全套 `go test ./internal/...` 绿证实与 runner 产物一致。

---

## 8. 修正批 `r51-sliceA-failclosed` —— 封掉 v2 的静默零值路径

**批次**：`r51-sliceA-failclosed`（修正批，在 R50 未提交工作区之上做一处最小修正）
**结论**：缺陷确证、修正完成、红→绿完整。4 包 + 2 extension 全绿，**无 golden 变化**。

### 8.1 缺陷（R50 首次使其可达）

`projectFormV2` 用 `ordered = append(ordered, byName[name])` 重建 `page.Fields`；`byName` 是 `map[string]tir2.PageField`，**未知 name 返回零值**（空 `Name`）。v1 的引用校验 `PRES-002`（`spec.go:385-389`）位于 `Project` 内部，**v2 路径不跑**；v2 的 R18 门禁只做 PS **自身** 结构校验（`compile.go:303-311`），不含跨 BIR 引用校验。⇒ PS 声明一个不存在的表单字段名 ⇒ v2 **静默产出空字段、零诊断**。R50 之前 v2 完全忽略 PS，该路径不可达；R50 首次让它可达 ⇒ 本仓纪律中的「不报错的错误」（`R24-A` 先例）。对照 `projectListColumnsV2` 用 `if idx, ok := byName[...]; ok` ⇒ 安全；两处**不对称**。

### 8.2 修法（最小，复用族码 `PRES-002`，⛔ 未开新号位）

| 文件 | 改动 |
|---|---|
| `internal/presentation/spec_v2.go` | `ProjectV2` 签名改为返回 `[]diagnostic.Diagnostic`；`projectFormV2` 改为 fail-closed：某 `name` 不在 `byName` ⇒ 产出一条 `PRES-002`（消息逐字对齐 `spec.go:387`：`form view %q references unknown field %q`，`Location/ Source = view.ID / presentationViewSource(view.ID)`）并**跳过该名字**（不再追加零值）。新增 `fmt` / `diagnostic` import。 |
| `internal/compile/compile.go` | `if found { … }` 处收集返回值 → `check.Diagnostics = append(check.Diagnostics, presentation.ProjectV2(frontend, spec)...)` → 照抄 `:308-310` 门禁：`if diagnostic.HasErrors(...) { return &Result{...}, &diagnostic.Error{...} }`。 |
| `internal/compile/v2_ps_reference_test.go` | **新增** E1 正向断言。 |

`projectListColumnsV2` **保持 `if ok` 跳过不变**，并在代码注释写明不对称理由：v1 的列校验针对 **entity 字段**，而 v2 `page.Columns` 只含本页列 ⇒ 一个合法 entity 字段可能只是不在这页上，fail-closed 会误报；form 侧 `EffectiveFormFields` 是本页自身消费集，缺席即真损坏，故可 fail-closed。

### 8.3 E1 红/绿原文

用例：BIR（Customer + crud）+ PS 的 form view `fields: [tier, name, ghost]`（`ghost` 不存在）。断言 build 失败且产出 `PRES-002`，消息含 `references unknown field "ghost"` 与 `form view "customer.form.default"`。

**红态**（临时把接线还原为 `_ = presentation.ProjectV2(frontend, spec)`，跑 `go test -run TestV2PSUnknownFormFieldFailsClosed -v ./internal/compile/`）：

```
=== RUN   TestV2PSUnknownFormFieldFailsClosed
    v2_ps_reference_test.go:62: expected the v2 build to fail on a form view naming an unknown field; got success (diagnostics: [])
--- FAIL: TestV2PSUnknownFormFieldFailsClosed (0.01s)
```

（诊断为空 = 静默路径活体证据；随后已恢复 fail-closed 接线。）

**绿态**：

```
=== RUN   TestV2PSUnknownFormFieldFailsClosed
--- PASS: TestV2PSUnknownFormFieldFailsClosed (0.00s)
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/compile	0.463s
```

### 8.4 验收（`scc-lowcost-regress`）

| 命令 | 结果 |
|---|---|
| `regress.sh test ./internal/presentation ./internal/compile ./internal/lower ./internal/conformance` | **4/4 PASS** |
| `regress.sh conformance presentation.x6` | **PASS**（T0 compiler: **77 passed**, 0 skipped） |
| `regress.sh conformance analytics.x6` | **PASS**（T0 compiler: **133 passed**, 0 skipped） |

**无 golden 变化**（11 个 golden 逐字节不变）；`gofmt -l` 三个改动文件均干净。R50 §1 清单中的其余改动一律未动。
