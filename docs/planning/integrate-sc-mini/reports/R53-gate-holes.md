# R53-gate-holes：两处「有 golden / 有产物、但无闸门」的接入报告

- **在途批**：`gate-x6-render`（worktree `integrate-sc-mini`，分支 `integrate/sc-mini`，HEAD=`81bc088`）
- **owner 裁决**：两处均裁「接入一条比较（补门控）」，⛔ 不改产品代码语义
- **交付域**：`internal/compile/v2_ir_test.go` · `internal/render/v2/**`（仅测试）· 本报告
- **结论强度约束**：本报告只陈述被命令输出直接证明的事实；凡未实测者标注「未实测」。

---

## 0. 摘要（两条门控）

| # | 位置 | 之前 | 现在 | 能变红的突变 |
|---|---|---|---|---|
| 交付 1 | 孤儿 golden `testdata/v2ir/conformance-presentation-x6/`（三产物） | 无任何测试比较其 **frontend.ir.v2.yaml**（GAP-011） | 纳入 `TestV2IRGolden` 的样本表，三产物逐字节比较 + 进入 `S3A3_REGEN_V2IR=1` 重生成路径 | `internal/presentation/spec_v2.go` 的 emphasis 覆写 → `if false &&` |
| 交付 2 | `ps:blocks` 的**渲染轴** | 只有 IR golden 一条判别轴；渲染轴无门控 | 新增 `TestRenderFrontendBlocksRenderPanel`（`internal/render/v2/pipeline_frontend_test.go`） | `internal/render/v2/context_frontend.go:780` 的 `if len(p.Blocks) > 0` → `if false && …` |

两条交付**独立完成，无未完成项**。正常态全仓 `regress.sh test ./...` = **20 包 ok，0 FAIL**。

---

## 1. 交付 1：孤儿 golden `conformance-presentation-x6` 接入比较

### 1.1 事实复核（复验 lead 的核实，逐条）

1. `internal/compile/testdata/v2ir/conformance-presentation-x6/` 下三产物齐全：
   `backend.ir.v2.yaml`(3439B) / `data.projection.yaml`(3599B) / `frontend.ir.v2.yaml`(1658B)（`ls -la` 确认）。
2. 该目录**不被** `TestV2IRGolden` 覆盖：改前样本表是 6 个 `examples/` 名
   （`crm, led-erp, lookup-demo, quote-to-cash, procurement, led-erp-full`）。
3. 该目录**不被** `r9b1Samples`（`internal/conformance/v2_conformance_golden_test.go`）覆盖：它只有
   `conformance-level1-quote-to-cash` / `conformance-level2-lifecycle` / `conformance-level2-unit-conversion`。
4. `internal/conformance/runner.go` 对 x6 的 v2 比较只覆盖 **backend**（`:733`）与 **data.projection**（`:782`）；
   **frontend** 走 `:747-753` 的 v1 `compile.LowerOnly`（`:738-746` 注释自陈）。即
   `frontend.ir.v2.yaml` 是唯一无消费者的孤儿。（交叉印证：`reports/R53-compose-v2-recon.md:176-177`
   独立得出同结论。）故 runner 已比较 backend/DP ⇒ 本交付对二者是**第二路比较器**，对 **frontend** 是**首个**。
5. 输入目录是 `conformance/extensions/presentation.x6/input`（`examples/<name>` 之外）。
6. ✅ 复验：「`conformance/extensions/presentation.x6/expected/` 下**没有** `frontend.ir.v2.yaml`，只有 v1 的
   `frontend.ir.yaml`」——`ls` 确认，未创建该文件（也未去找）。

### 1.2 逐字节一致性证明（验收判据 1）

用构建好的 `scc`（`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build` 产出）实编译该输入：

```
/tmp/scc-regress/integrate-sc-mini-501/scc compile conformance/extensions/presentation.x6/input -o <tmp> --pipeline v2
```

对 `internal/compile/testdata/v2ir/conformance-presentation-x6/<artifact>` 与 `<tmp>/ir/<artifact>` 逐个 `diff -q`：

| artifact | 结果 | 当前编译器输出 sha256 |
|---|---|---|
| `backend.ir.v2.yaml` | **IDENTICAL** | `eb4d880c7ff0b0be0af4eb6c2aca7379e98ae24a2e39fc2b40e3a7e8fef1cb4e` |
| `frontend.ir.v2.yaml` | **IDENTICAL** | `80b55eae587b5e3650fc320b981fae45dc03bcb5744cd08f0bb983e5dd3fcf05` |
| `data.projection.yaml` | **IDENTICAL** | `796a5b15d68b82c44d31835955d746f93f220c4fd4361586857e04f345b90766` |

**结论**：golden 与当前编译器输出**逐字节一致**，三件均无漂移，无需归因、无需重生成刷新。

### 1.3 实现（最小泛化，不新增语义）

`internal/compile/v2_ir_test.go`：
- 把样本表从 `[]string` 泛化为 `[]v2GoldenSample{name, inputDir}`；
- 加 `v2ExampleSample(name)` 助手承载原 6 例（`inputDir = ../../examples/<name>`），**行为不变**；
- 新增第 7 例：`{name: "conformance-presentation-x6", inputDir: ../../conformance/extensions/presentation.x6/input}`。

放在**同一个循环**（而非第二个表）的理由：`TestV2IRGolden` 的循环体同时提供 **逐字节比较** 与
**`S3A3_REGEN_V2IR=1` 重生成路径**二事。并置第二个表要么复制循环（重生成路径各自维护），要么只接比较不接重生成
——后者正是本批要消灭的「只比较不能重生成」半吊子；泛化一处表结构即可两者兼得。

既有结构断言对该样本自动成立（已实测非跳过，见 §1.6）：DP 三 section 齐全（该 golden
`views: []` / `entities:` / `wire:` 均在）、frontend pending 含
`dp:l1/dp:l4/ps:compose/ps:interaction/ps:overlay`、backend pending 不含任何 `ps:*`。

### 1.4 重生成路径覆盖证明（验收判据 1 的「重生成轨」）

用一次**篡改→regen→核对 sha256**证明该样本真的在 `S3A3_REGEN_V2IR=1` 轨上：记录三产物 sha256（§1.2 表）
→ `printf 'CORRUPTED-BY-REGN-TEST\n' > …/backend.ir.v2.yaml`（sha256 变为
`0333205bee46c13bcb78acac1761009d125d53400301fd9dfee1d5a49bc4ae6e`）→
`S3A3_REGEN_V2IR=1 go test -count=1 ./internal/compile/ -run 'TestV2IRGolden/conformance-presentation-x6'`（exit 0）
→ 三产物 sha256 **逐一复原**至原值，`git status --short -- <golden dir>` **空**（无漂移）。

**结论**：该目录在重生成轨上被写入，且写回内容与原 golden 逐字节相同（故也再证 §1.2）。

### 1.5 语义突变使其变红（验收判据 2）

**突变点选择理由**：需选一处「只影响样本表中 **x6**、不影响 6 个 `examples/` 样本」的语义。
`examples/crm/presentation.yaml` 的 list 侧只有一个 **compose** 列（`projectListColumnsV2` 显式跳过）与一个
**仅 label** 的普通列 `phone`，**无 plain-column emphasis 覆写**；而 x6 输入的普通列 `name` 带
`emphasis: secondary`。⇒ emphasis 覆写是唯一只命中 x6 的现成突变点。

**突变**（`internal/presentation/spec_v2.go`，`projectListColumnsV2`）：

```go
// 原：  if cs.Emphasis != "" {
// 突变：if false && cs.Emphasis != "" {
```

**记录**：

| 项 | 值 |
|---|---|
| `spec_v2.go` 突变前 sha256 | `0547246af80d0cb5a85f48806a8fe286ba73336f9efd0dfd383cfc59442a5c20` |
| 命令 | `go test -count=1 ./internal/compile/ -run 'TestV2IRGolden' -v` |
| 突变后 sha256 | `093d65e615b815af1037479620df5e763ec8d1e9f78ccd1fbcd08fc3c92f94f4` |
| 结果 | **红**（exit 1） |
| 失败行 | `v2 IR golden drifted for conformance-presentation-x6/frontend.ir.v2.yaml`，`got` 侧缺 `emphasis: secondary` |

突变下**逐子测试**结果（关键：6 个 `examples/` 样本全 PASS，**仅 x6 红**）：

```
    --- PASS: TestV2IRGolden/crm              --- PASS: TestV2IRGolden/lookup-demo
    --- PASS: TestV2IRGolden/led-erp          --- PASS: TestV2IRGolden/quote-to-cash
    --- PASS: TestV2IRGolden/procurement      --- PASS: TestV2IRGolden/led-erp-full
    --- FAIL: TestV2IRGolden/conformance-presentation-x6
```

**这同时证明了两件事**：(a) 门控真的在管这件事（可变红）；(b) 变红的**正是**本次新接入的 x6 比较
——原有 6 例不catch此突变，故 x6 条目是**承重**的，而非冗余。

**还原**：`git checkout -- internal/presentation/spec_v2.go` → sha256 复原为
`0547246af80d0cb5a85f48806a8fe286ba73336f9efd0dfd383cfc59442a5c20`，`git status` 该文件为空；
重跑 `TestV2IRGolden` → **绿**（exit 0）。

### 1.6 执行确证（验收判据 3 的「非 skip」）

`TestV2IRGolden` 含 **7 个子测试**且全部 RUN：`crm, led-erp, lookup-demo, quote-to-cash, procurement,
led-erp-full, conformance-presentation-x6`（`-v` 输出 `=== RUN` 齐全，x6 子测试 PASS 0.00s）。
经 harness 点名：`regress.sh test -r 'TestV2IRGolden|TestRenderFrontendBlocksRenderPanel'` → PASS（非 skip）。

---

## 2. 交付 2：`ps:blocks` 的渲染轴门控

### 2.1 复现 lead 的缺口陈述

`internal/render/v2/context_frontend.go:780` 为 `if len(p.Blocks) > 0 {`：成立时逐块
`composeFrontendFieldKind(..., "widgets", ...)` 生成 `ctx.Blocks`、`ctx.HasBlocks=true`，且**不**写 `WidgetsBody`；
否则走 `else` 输出扁平 `WidgetsBody`。真实 v2 模板（`templates/vue.v2/overlays/form.vue.jet:100-110`）只在
`{{ if .HasBlocks }}` 内输出 `<t-collapse-panel header="{{ .Title }}">`。故把 `:780` 突变为
`if false && len(p.Blocks) > 0` 后，真实产物 `t-collapse-panel` 整段消失而 `go test ./...` 全绿 —— 因为
**没有任何渲染测试**构造带 `tir2.PageBlock` 的 form 页并检查产物（`internal/render/v2/*_test.go` 对
`\.Blocks|HasBlocks` 零命中，见 §3）。

### 2.2 实现（不改产品代码，仅新增测试）

`internal/render/v2/pipeline_frontend_test.go` 新增：
- `blocksFixtureTemplates()`：**复制** `frontendFixtureTemplates` 后仅覆写 `form.vue.jet`，
  使其镜像真实模板的 blocks 分支：
  `blocks[{{ if .HasBlocks }}{{ range .Blocks }}panel({{ .Title }})[{{ .Body }}];{{ end }}{{ end }}]`。
  **复制而非改共享 fixture** —— 其余前端测试继续断言原扁平形态，零波及。
- `TestRenderFrontendBlocksRenderPanel`：复用 `fixtureFrontend()`，给两张 form 页各挂一个
  `tir2.PageBlock{ID:"main", Type:"field-group", Title:"基本信息", Fields:[name,budget]}`，
  `RenderFrontend` 后读 `frontend/src/views/CustomerForm.vue`，断言：
  1. `panel(基本信息)[Wstring:name` 出现（声明 block ⇒ 渲染出**带标题且带字段**的面板）；
  2. `Wmoney:budget` 落在面板内；
  3. `widgets[Wstring:name` **不**出现（blocks 生效时扁平 widget 列表必须被抑制）。

第 1、3 条正是 `if false &&` 突变会破坏的两半（面板段空、字段回落扁平列表）。

### 2.3 突变 → 红 → 还原（验收判据）

| 项 | 值 |
|---|---|
| `context_frontend.go` 突变前 sha256 | `fc47ffcaee534e87b512f89862d797fee135b415a464dc94cef006a44dd695f5` |
| 突变 | `if len(p.Blocks) > 0 {` → `if false && len(p.Blocks) > 0 {`（仍可编译） |
| 突变后 sha256 | `f683995c814715868f48c434469c6e676c5c0b78f98ceafda66a52867e0a90aa` |
| 命令 | `go test -count=1 ./internal/render/v2/ -run 'TestRenderFrontendBlocksRenderPanel' -v` |
| 正常态 | **绿**（exit 0，`--- PASS` 0.00s） |
| 突变态 | **红**（exit 1）：`pipeline_frontend_test.go:316: a PS-declared form block must render its panel with the block's fields` |
| 突变态整包 `./internal/render/v2/` | **仅**本报新增测试 FAIL，其余全 PASS（`--- FAIL: TestRenderFrontendBlocksRenderPanel` 为唯一 FAIL 行） |
| 还原 | `git checkout -- internal/render/v2/context_frontend.go` → sha256 复原为 `fc47ffca…d695f5`，`git status` 该文件为空；重跑 → **绿** |

**结论**：渲染轴门控在 lead 给的同一条精确突变下变红，且是本包唯一红；正常态绿。**未**硬造恒绿假门控。

### 2.4 未完成项

无。渲染测试 harness（`writeFixtureTarget` + `loadFrontendFixture` + `NewWriter`）足以拿到完整 form 页产物的
字节，无需改产品代码或新增导出符号、亦无需触碰 `context_frontend.go`。

---

## 3. 验证纪律与证据

- 全部测试经 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh` 或直接 `go test`（点名）执行；
  日志落 `/tmp/scc-regress/*.log`，仅回读摘要/失败行。
- **正常态全仓**：`regress.sh test ./...` → `PASS  ./... (20 packages ok, 0 FAIL)`。
- **点名非 skip**：`regress.sh test -r 'TestV2IRGolden|TestRenderFrontendBlocksRenderPanel'` → PASS。
- **承重证明**均为语义突变（非构建失败）：交付 1 用 `spec_v2.go` emphasis 覆写失效；交付 2 用 lead 指定突变。
- 未删除/放宽任何既有断言；未改任何产品代码的持久语义（两处突变均已还原、sha256 复原、`git status` 干净）。
- **「没采到 ≠ 不存在」复验**：孤儿判定经 `ls` + 通读 `TestV2IRGolden` / `r9b1Samples` / `runner.go:729-782`，
  并以 `reports/R53-compose-v2-recon.md:176-177` 独立佐证；渲染轴零门控以 Grep 工具与 `/usr/bin/grep -rn`
  两次独立确认（`internal/render/v2/*_test.go` 对 `\.Blocks|HasBlocks` 零命中）。

---

## 4. 待裁残留（⛔ 不在本批可改域，仅记录）

1. **`internal/conformance/runner.go:738-746` 注释已过时**。其立论是「tir2 没有这些载体
   （`PageCol` 仅 Name/Label/Type；`Page` 无 Blocks）」——R50 slice A/B/C 之后该立论已**假**。
   本批之后，`x6.frontend_projection` 是否应从 v1 `compile.LowerOnly` 迁到 v2 frontend golden，
   需 owner 重新裁决。⛔ `runner.go` 不在本批可改域，本批**未**改其一个字节。
2. **`GAP-011` 的关闭口径**。本批只关闭「孤儿 golden 被比较」这一半；「`x6.frontend_projection`
   v1↔v2 的语义取舍」仍 open。本批**不**主张 GAP-011 整体关闭。
3. **交付 2 的覆盖边界**：本批门控验证的是 **render/v2 视图模型→模板** 链路（合成 fixture target），
   对**真实 `templates/vue.v2/` / `vue-cap.v2/`** 的 `<t-collapse-panel>` 输出**未**新增端到端断言。
   本批**不**主张「真实产物轴已上闸门」。

---

## 5. 改动文件清单（`git status --short` 精确摘录，仅本批）

```
 M internal/compile/v2_ir_test.go
 M internal/render/v2/pipeline_frontend_test.go
?? docs/planning/integrate-sc-mini/reports/R53-gate-holes.md
```

（`internal/compile/testdata/v2ir/conformance-presentation-x6/*` **零改动**：逐字节一致，重生成写回亦同字节。）

工作区中**其它**改动（`.workbuddy/memory/*`、`cmd/agui-emit/main.go`、`internal/conformance/agui_e2e_test.go`、
`internal/conformance/targetlayer.go`、`reports/R53-compose-v2-recon.md`、`reports/R53-emitter-rule5.md`）
属**其它会话/队友**，本批**未**触碰、未暂存、未提交。

**未自行 commit**（按派工由 lead 代提）。
