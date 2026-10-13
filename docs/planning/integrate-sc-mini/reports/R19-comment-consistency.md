# R19 — 三处「注释与代码矛盾」的注释恢复一致

> **范围：** 只改注释，不改行为。三处断言经逐条核实后重写。
> **改动面：** `schemas/presentation.spec.schema.yaml`、`internal/conformance/runner.go`、`internal/projection/projection.go`，且每一行改动都是注释行。

---

## 结论

三处注释确实与代码矛盾，且 lead 给的两条事实断言全部经我独立复核为真（`findView` 只有两个参数；`PipelineV1` 钉子仍在）。改完后 schema 解析结果与改前**逐字节相同**，全量测试与 conformance 均与基线一致。

⚠️ 一处需要补正 lead 的前提：缺陷 3 的原注释**不是整体失效，而是两半分别落在不同地方**——`AggregateViews`（基线路径）**至今仍**把同一个 slice 赋给两个名字。原注释因此不能说"已不成立"，只能说"对 PS 驱动路径不成立"。详见该节。

---

## 缺陷 1（🔴）：`schemas/presentation.spec.schema.yaml` — 三元组唯一性的活误导

### 改前原文（`:178-183`）

```
# A form must name its own read behaviour (see the `mode` property
# note). The one (entity, kind, mode) is the view's complete lookup
# key — the finder matches on all three, so a pair of form views for
# one entity that differs only by mode is two declarations competing
# for one screen, and the loser would be read and then discarded
# silently. Rejecting the pair makes the collision loud.
required: [mode]
```

### 依据（我亲自核实，非转述）

| 注释断言 | 核实结果 |
|---|---|
| "the finder matches on all three" | 🔴 **假**。`internal/presentation/spec.go:486`：`func findView(spec *Spec, entity, kind string) *View` —— 签名只有两个键，函数体（`:487-492`）只比较 `Entity` 与 `Kind`，**从不读 `Mode`**，命中即 `return` |
| "Rejecting the pair makes the collision loud" | 🔴 **假，且是危险的方向**。`conformance/extensions/presentation.x6/manifest.yaml:337-345` 的 case `data_projection.p3_l2_read_keys_and_view_modes` 刻意 patch 第二个 `Customer` form 视图（`mode: edit`），manifest `:326-328` 原文 *"The second view exists to make the answer a **union** rather than a copy"*，golden `:346-347` 钉 `expect_entity_read_keys: Customer: [level, name, tier]`（并集 3 项）。按该注释去拒绝，会让这条被 golden 钉住的正确行为失败 |
| 两个消费者的语义 | **不同，不能用同一条约束概括**。`findView`（`spec.go:486`，页面投影）取**第一个** ⇒ 第二个静默不可达；`DeriveV2FromPS`（`internal/projection/psdriven.go:116` 遍历 `ps.Views`、`:203` 第二个 `for _, v := range ps.Views`，`:149`/`:167` 分别 `appendUnique` 进 `c.list` / `c.get`）取**并集** ⇒ 两者都贡献 |

### 改后表述（`:178-209`）

要点，逐条对应上表：

1. `mode` 必需的**真实理由**（改后首句）：只有 `edit` 让表单成为 entity read 的消费者，未声明 mode ⇒ 编译器去猜 L2 `GetKeys` 契约。
2. **保留判断痕迹**：以 `⚠️` 段落显式记录"本注释曾断言 (entity, kind, mode) 是完整查找键、finder 三者全匹配、应拒绝同 mode 对"，并写明"两半都经与代码树核对、都是假的"，以及"保留而非删除的理由：正是那段推理让本要求读起来像唯一性约束——而它不是"。
3. **两个消费者各自的真实行为**，各带文件:行号：`findView`（spec.go:486）取首个、第二个静默不可达，明确写成"**那个消费者里的已知缺口，不是拒绝该声明的理由**"；`DeriveV2FromPS`（psdriven.go:116,203）走**每个**视图取并集，并点名 golden 用例与它的 `Customer: [level, name, tier]`，写明"拒绝该对会让已被 golden 认证的行为失败"。
4. 收尾：*"One consumer takes the first match, the other takes the union, so no single uniqueness rule can summarize both. `mode` is required for the read-contract reason above, which is independent of either."*

⛔ `required: [mode]`（`:210`）**未动** —— owner 裁决①。
⛔ `list` / `api` 分支对 `mode` 的禁止（`:168-173`、`:193-205`）未动 —— 那些表述仍与代码一致（`mode` 确为 form-only）。

### 核实方式

用 Read 工具逐字读了 `spec.go:486-493` 的签名与函数体、`manifest.yaml:318-351` 的 case 原文与 golden；用 Grep 在全仓核实 `findView` 的调用点，确认无任何调用方额外传 mode。

---

## 缺陷 2（🔴）：`internal/conformance/runner.go` — 已失效的理由

### 改前原文（`:956-963`）

```
// These cases assert v1's presentation-spec diagnostics (PRES-001…003),
// which run through runPasses — the v1 path. runV2 consumes no
// presentation.yaml at all (ps:overlay / ps:interaction are pending), so
// under v2 these inputs compile and the negatives stop being negatives.
// Pinned explicitly rather than left to the package default: the default
// is v2 since the A batch, and this family is the v1 presentation gate.
// Delete with the v1 pipeline (B batch) — this is one of the call sites
// that must be revisited there.
Pipeline: compile.PipelineV1,
```

### 依据

- **失效理由**：`internal/compile/compile.go:303` `presentation.LoadFromDir(opts.InputDir)` → `:307` `psDiags` 并入诊断 → `:308-310` `HasErrors` 即 `return` 失败。⇒ v2 **确实读** `presentation.yaml` 并 fail-fast（提交 `3688006`，owner R18 裁决，其说明见 `compile.go:293-302`）。
- **仍成立的部分（保留）**：`Pipeline: compile.PipelineV1` **钉子仍在**，现为 `runner.go:969`（改后）。这批负例确实仍走 v1。
- 默认值佐证：`cmd/scc/main.go:33` `pipeline := compile.PipelineV2`。

### 改后表述（`:956-968`）

删掉「runV2 consumes no presentation.yaml at all / under v2 these inputs compile and the negatives stop being negatives」这个**已失效的理由**，改为**正面陈述钉子的作用**：

> *"These negatives still walk v1 because THIS call site pins it, not because v2 could not reject the inputs: runV2 now loads presentation.yaml and fails the build on its diagnostics (internal/compile/compile.go:303-310, commit 3688006), so the two pipelines would both stop the build here — but by different routes, and these cases exist to pin v1's PRES-001…003 wording."*

并保留"钉子为何必须显式"的理由（默认已是 v2，未钉则悄悄不再走 `runPasses`）与 B 批删除 v1 时需复查此调用点的登记。

### 核实方式

Read 了 `runner.go:943-970` 确认 `PipelineV1` 钉子存在（**前提成立，故未触发停止条件**）；Grep + Read 了 `compile.go:284-322`；Grep `cmd/scc` 确认 `PipelineV2` 默认值。

⚠️ **同文件另一处 `consumes no` 未动**：`runner.go:775`（`x6.data_projection` golden 段）写的是 *"v2 emits an empty `views:` section precisely BECAUSE it consumes no PS"*。这是**关于 v2 的 L1 `views:` 段为空**的陈述（对应 `compile.go:289-291`「this wiring does NOT populate the DP's L1 `views:` section」），与缺陷 2 的「v2 不读 presentation.yaml」**不是同一断言，且仍然为真** ⇒ 按纪律「某处注释描述的设计仍然成立则保留」未改。

---

## 缺陷 3（⚠️）：`internal/projection/projection.go` — `GetKeys ≡ ListKeys`

### 改前原文（`:58-61`）

```
// S1 does not yet split on it: GetKeys ≡ ListKeys, so both take the union over
// every view (see AggregateViews). What S1 fixes is that the answer is recorded
// and consistent, so S3a's split is a change of how the aggregate is built
// rather than a re-derivation of what each view was.
```

### ⚠️ 对 lead 前提的补正

lead 说这段"现已不成立"。**精确的结论是：它对基线聚合路径仍然成立，只对 PS 驱动路径不成立。**

- `AggregateViews`（`internal/projection/entities.go:242`）**至今仍**是 `:271-275`：注释自称 *"S1 invariant: one set, two names"*，`ep.ListKeys = keys; ep.GetKeys = append([]string(nil), keys...)` —— 同一个 slice 赋给两个名字。**这行代码我没动也不该动**（不在改动面内）。
- 被 1c16e03 修掉的是**下游**的别名：`internal/lower/fields.go` 的 `readShape` 曾从**列表**键集派生 entity read。现 `:126-133` join `dp.ListKeys`、`:147-154` join `dp.GetKeys`，各自对同一物理索引，**两半已真正拆开**。

⇒ 所以原注释的问题不是"整段作废"，而是**它把基线聚合的性质当成了全局性质**，PS 驱动路径读到它会被误导。

### 改后表述（`:57-81`）

1. 原三句**原文保留**（逐字），但明确前置标记 `⚠️ Historical, kept because the reasoning is worth keeping.`，并加 *"read this next to the code before believing any of it"*。
2. 分列当前真实的两半：`AggregateViews`（entities.go:242）**仍不拆**、且仍描述本函数在无 presentation.yaml 路径上的调用者；`DeriveV2FromPS`（psdriven.go:85）**确实拆**，且拆分由 mode 门控（list 进 `ListKeys`，仅 EDIT form 进 `GetKeys`）。
3. 点明别名在 Lower 而非此处、已修（fields.go:126-133 / :147-154，提交 1c16e03），收尾：*"GetKeys ≡ ListKeys is a property of the baseline aggregation alone and must not be read as a statement about what a PS-driven projection emits."*

⛔ **未改 `internal/lower/fields.go`**（按指示）。

### 核实方式

Read 了 `fields.go:115-171`（两个 join + 其上方解释性注释）；Read 了 `entities.go:242-280`（确认 `:271-275` 仍是一个 slice 赋两名字）；Read 了 `psdriven.go:18-43`（拆分规则的权威表述）与 `:136-181`（`appendUnique` 进两个 consumption set）；Grep 全仓核实 `AggregateViews` 的调用点仅 `projection.go:242` 与 `entities_test.go`，**PS 驱动路径不走它**；`git show --stat 1c16e03` 核实该提交确实动了 `internal/lower/fields.go`。

---

## 验证证据

| 项 | 命令 | 结果 |
|---|---|---|
| 编译 | `go build ./...` | **exit 0**，输出 0 行 |
| 全量测试 | `go test -count=1 ./...` | **exit 0**，**FAIL = 0**，ok = 19 个包 |
| conformance（单跑，不带 `--level`） | `/tmp/scc-regress/integrate-sc-mini-501/scc conformance --extension presentation.x6` | **exit 0**；**T0 compiler: 77 passed, 0 skipped** ⇒ 与基线 **T0 77** 一致 |
| 改动面 | `git diff --stat` + 逐行过滤 | 3 个文件；**每一行改动都是注释行**（Go: `/usr/bin/grep -vE '^[+-][[:space:]]*//'` 无输出；YAML: `/usr/bin/grep -vE '^[+-][[:space:]]*#'` 无输出） |

**未执行项（口径必须写明）：**

- **conformance T1 target static = 0 passed, 0 skipped** ⇒ 未执行（需 `--level 2`，本项目已登记 4 次 npm/tdesign 间歇故障，**按纪律刻意不跑**）。
- **conformance T2 behavior = 0 passed, 0 skipped** ⇒ 未执行（同上）。
- **聚合裸跑 `scc conformance`（基线 T0 50）未跑** —— 本批只跑了单 extension 口径。
- 故本批 conformance 只覆盖 **presentation.x6 的 T0 77**，**未覆盖其余 extension 与 T1/T2**。未声称"N/M 通过"之外的任何完整性。
- 未跑仓库根的 `./scc`（陈旧二进制，会得假红）；用的是 `regress.sh build` 产出并**核实过 mtime 新于最后一次源文件编辑**（二进制 20:55:30 > 末次编辑 20:55:13）的二进制。

**schema 解析的结构性证明（注释改动理论上不改行为，但仍验证）：**

```
git show HEAD:schemas/presentation.spec.schema.yaml > /tmp/r19-schema-head.yaml
ruby -ryaml -rjson -e '... YAML.safe_load(两边) ...'
⇒ STRUCT_IDENTICAL（解析后结构逐字节相同）
```

即：改后 YAML 仍可被独立解析器（Ruby/Psych）解析，且**解析结果与改前逐字节相同** ⇒ 注释未改变任何被解析的约束。`required` 中 `"mode"` 出现 4 次，与改前一致。

---

## 未完成项 / 如实说明

1. **缺陷 3 我改写了 lead 的前提**（见该节）：不是"注释整体作废"，而是"基线路径仍成立、PS 路径不成立"。我按这个更精确的结论写注释，**没有**把 `AggregateViews` 描述成分裂的聚合器。
2. **`entities.go:271-275` 的 "one set, two names" 不变量仍在**，注释现在明确指向它。若 owner 认为该不变量本身已过期，那是**代码语义决策**，不在本批「只改注释」范围 ⇒ 未动，留给 lead 裁决。
3. **`runner.go:775` 的另一处 `consumes no PS` 未动** —— 经核实那句话说的是 v2 的 L1 `views:` 段为空（`compile.go:289-291` 支持），与缺陷 2 不是同一断言且仍为真。
4. 未跑 `--level 2` 与聚合 conformance（理由见上）。
5. 本批**未修改任何可执行逻辑**；未触碰 `internal/compile/compile.go`、`internal/presentation/`、`internal/prespec/`、`internal/lower/`、`internal/pattern/`、`cmd/scc/`、`docs/**`（除本报告新增文件外）。