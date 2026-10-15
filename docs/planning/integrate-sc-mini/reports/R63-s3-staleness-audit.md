# R63 — `PROGRESS.md` §3 决策表「状态列 ↔ 处理列 ↔ 仓库事实」三方自洽核查

> 批次：`r63-s3-staleness-audit`（文档 agent，只读仓库 + 只写 `PROGRESS.md` §3 表区与本报告）。
> 依据：`AGENTS-02-decision-model.md` **§5 S2**（注释/理由被证伪 ⇒ 改写为「已推翻/已过期 + 出处」，⛔ 不删原述）· **§5 S7/S8**（修状态行；派发前逐项复验，失效的当场划掉）。
> 纪律：一切 `文件:行号` 以 **committed 版本**核实（`git show HEAD:<file>`）；否定性结论至少两种独立手段 + 报命中总数；裸 `grep`（toybox shim）未使用。

---

## 1. 基线 SHA + 核查范围

- **基线 SHA**：`eb5b4584aed239840403243f24b1d8f72d4f75a6`（`git rev-parse HEAD`；与派发值 `eb5b458` 一致）。
- **§3 表区实际行号**（核查前 = 核查后，本批改动均为**行内追加**，未增删行、未移位）：
  - §3 标题：`:86`
  - §3 前导 blockquote：`:88–:89`
  - 表头：`:91–:92`
  - **决策表数据行：`:93`（#1）→ `:110`（#18）**，共 **18 行**
  - §3.1 标题：`:112`（表区止于 `:110`，`:111` 为分隔空行）
- **文件域越界自查**：本批 `git status` 中除 `PROGRESS.md` 外被改动的文件（`internal/conformance/targetlayer.go`、`.workbuddy/memory/2026-10-14.md`、`internal/diagnostic/analysis_codes_test.go`、`reports/DECISION-R63-*`、`reports/R63-active-raiser-gate.md`）**均非本 agent 产物**（兄弟会话/并行 agent 在途）⇒ ⛔ 未读未碰。

---

## 2. 逐行三方对照表

**列义**：状态列 = 事项单元格首的状态标记；处理列 = 「性质」列取值；仓库事实 = committed 证据。

| # | 状态列 | 处理列（性质） | 仓库事实（证据） | 判定 |
|---|---|---|---|---|
| 1 | ✅ 已裁「补」 | 已裁 | emitter 第 5 条 fail-closed 规则**已落地** `9530462`（`cmd/agui-emit/main.go` + report `R53-emitter-rule5.md`）⇒ 事项内「**在途批** `emitter-rule5`」已失效 | 状态/处理自洽；**次级陈旧**（「在途批」标签） |
| 2 | ✅ 已裁「接入一条比较」 | 已裁 | 孤儿 v2 golden 接入比较**已落地** `3e4a046`（`internal/compile/v2_ir_test.go` + `internal/render/v2/pipeline_frontend_test.go`）；且事项内点名的 `expected/frontend.ir.v2.yaml` 已被 C1 改名为 `expected/frontend.ir.yaml`（`git ls-files` / `ls` 双手段均只命中 `frontend.ir.yaml`）⇒ 「**在途批** `gate-x6-render`」失效 | 状态/处理自洽；**次级陈旧**（「在途批」+ 文件名 post-C1） |
| 3 | （无） | 跨域决策 | **open**；事项无「lead 倾向 / 建议」⇒ 无默认 | 自洽（open，**无默认**） |
| 4 | （无） | 口径裁决 | **open**；要求裁「skip vs fail」，**未给默认** | 自洽（open，**无默认**） |
| 5 | （无） | 语料补充 | **open**；无默认 | 自洽（open，**无默认**） |
| 6 | ⚠️ 已降级（`R55` `7be3a08`） | 语义决策（已量化） | **open**；事项明写「**lead 倾向维持**；fail-closed 代价 = 0」⇒ **有默认** | 自洽（open，有默认） |
| **7** | ✅ **已裁并闭合** | 形态已裁（~~施工单待派~~ 🔴 **已过期**） | 处理列原写「施工单**待派**」，但施工单**已由切片 D 落地**：`b1e8c5c`（"R53 S3d-D: wire ps:compose into the v2 frontend projection"）的 `git show --stat` **真含** `templates/vue.v2/target.v2.yaml`（+9）与 `templates/vue-cap.v2/target.v2.yaml`（+5），且 `git show b1e8c5c -- <两个 target.v2.yaml>` 实含 `+  compose: string` 词条 ⇒ 正是本条所述「第二阻塞点」；§0 `:29`/`:30` 亦记 D 已落地、v2 pending 3→2 | **陈旧 ⇒ 已修** |
| 8 | （无） | 遗留 | **open**；无默认 | 自洽（open，**无默认**） |
| 9 | ✅ 已裁并闭合（`6db2dcb`） | 已闭合 | `6db2dcb` 真实（`internal/conformance/runner.go`，19+/9−）；但事项尾部「留在 v1 现为『与哪个 golden 比较』的**未决选择**（`GAP-011`）」**已被 `#12`（`765de7a`）裁定**——现 `runner.go` 含「GAP-011 closed (2026-10-14): frontend projection now compared on the v2 golden」注释 + `backendSample.compare("frontend.ir.yaml")`（`git show HEAD:internal/conformance/runner.go`，`sed -n 735,770p`） | **陈旧 ⇒ 已修** |
| 10 | ✅ 已裁并闭合（`3e4a046`） | 已闭合 | `3e4a046` 真实，其 `internal/render/v2/pipeline_frontend_test.go` 实含 `+func TestRenderFrontendBlocksRenderPanel` | 自洽 |
| 11 | ✅ 已裁「补」且已闭合（`e17cf7b`） | 已闭合 | `e17cf7b` 真实，其 `..._realtemplate_test.go` 实含 `+func TestRenderRealTemplateBlocksPanel` 与 `+func TestRenderRealTemplateComposeColumnCell`；`templates/vue.v2`/`vue-cap.v2` 现存 | 自洽（边界：仅 blocks/compose，行内已注明） |
| 12 | 🆕 ⚠️「GAP-011 **只关了一半**」…（同行尾 ✅ 已闭合） | 遗留口径声明 | `765de7a` 真实（`internal/conformance/runner.go`），其实含 `+ backendSample.compare("frontend.ir.v2.yaml")`（C1 后已改名 `frontend.ir.yaml`）；闭合成真 | **边界**：行首「只关了一半」已过时，但**同行尾部已含 `✅ 已闭合`**（自身已更正）⇒ 未编辑，见 §6 |
| **13** | ✅ 已裁（转执行） | 已裁（转执行） | 事项尾「**合计 3 项 owner 裁决 + 3 项可派发工程量**」与「**⛔ 闭合前不动删除**」均被仓库推翻：① GAP-014 6 条 → **已闭合** `#17`/`r60-a` `93e1694`（`manifest.yaml` 12+/43−，删 6 条 `type: generated_target`）② GAP-013 10 条 → **已闭合** `R59` `c123eb0`（10 例 `x6.negative.*` 切 v2，77/0 skipped；`d8c60c3` 明记 close）③ GAP-011 golden 取舍 → **已闭合** `#12`/`r60-b` `765de7a`；④ **仅 GAP-008 gin T2 仍 open**（hollow，§86.7 `:522`，登记不阻断）。另「闭合前不动删除」已被推翻：v1 管线**已于 `5a6c19b`（S3d B 批）删除并合入主线** | **陈旧 ⇒ 已修** |
| **14** | 🆕 | 跨域决策 | 事项两项取舍均随 **S3d B 批（`5a6c19b`）**执行而失效：① `5a6c19b` 提交信息明记「negativepatch.go (drop v1-only shape assertions, keep v2 …)、Traceability … tir-bound spec_test/traceability_test cases」⇒ 夹具**未整文件删**（`traceability_test.go` 现存，见 `git ls-tree HEAD internal/conformance/`）；② `git show HEAD:internal/compile/compile.go` 无 `func LowerOnly`/`PipelineV1`，`runner.go` 亦无 `compile.LowerOnly` 调用（仅注释） | **陈旧 ⇒ 已修** |
| **15** | 🔴 | 语义决策 | 事项尾「⇒ **请裁取舍**」已由 **`#17`** 闭合：`#17` 明写「✅ 已闭合（`r60-a` `93e1694`）」且「（`#15` 的四方案据此重排：方案①…证为**冗余**）」 | **陈旧 ⇒ 已修** |
| 16 | 🆕 | 语义决策 | **open**；事项明写「`R25` 当时判断**不补**」+ 请裁「维持不补 / 补结构」⇒ **有默认（维持不补）** | 自洽（open，有默认） |
| 17 | 🔴 | 语义决策 | `93e1694` 真实（删 6 条死条目 + 修 `:18-23` stale 注释）；行内已含 `✅ 已闭合` | 自洽 |
| 18 | 🆕 | 范围裁决（已取证） | r60-c 证据 `6332428`（R59-b scoping）+ `e8c471d`（#18 → doc-only retirement，blast radius 11>5 门控）；行内已含 owner 终裁 | 自洽 |

**汇总**：核查 18 行；判定 **陈旧 5 行**（#7/#9/#13/#14/#15）、**次级陈旧/边界 3 行**（#1/#2/#12）、**自洽 10 行**、存疑 0 行（见 §6）。

---

## 3. 改动清单（本批实际改动 `PROGRESS.md` 5 行）

> 改动形式一律为**行内追加**：保留原措辞 + 追加 `🔴 已过期` 标记 + 事实 + 出处（依 §5 S2「⛔ 不删原述」）。**未增删行、未改编号、未重排、未动判据/证据列的既有 `文件:行号`**。因此 **改动前后行号相同**。

| 行（前=后） | 编号 | 改动性质 | 依据 | 关键证据 |
|---|---|---|---|---|
| `:99` | #7 | 处理列「形态已裁（施工单待派）」→ 追加 `~~施工单待派~~ 🔴 已过期：施工单已由切片 D 落地，见 `b1e8c5c`…` | §5 S2 | `b1e8c5c` stat 含两 `target.v2.yaml`；diff 含 `compose: string` |
| `:101` | #9 | 事项尾「未决选择（GAP-011）」→ 追加 `~~未决选择~~ 🔴 已过期：已由 #12（765de7a）裁定…` | §5 S2/S7 | `runner.go` 现含「GAP-011 closed」注释 + `compare("frontend.ir.yaml")` |
| `:105` | #13 | 事项尾「3 项可派发工程量 / ⛔ 闭合前不动删除」→ 追加 `🔴 已过期：3 项可派发工程量已 0 剩余（93e1694 / c123eb0 / 765de7a）；v1 已于 5a6c19b 删除并合入主线；仅 GAP-008 仍 open` | §5 S2/S8 | `93e1694`/`c123eb0`/`765de7a`/`5a6c19b` |
| `:106` | #14 | 事项尾「只是 golden 取舍未决」→ 追加 `🔴 已过期：随 S3d B 批（5a6c19b）失效——夹具未整文件删 / compile.LowerOnly 已删` | §5 S2/S8 | `5a6c19b` 提交信息；`compile.go` 无 `LowerOnly` |
| `:107` | #15 | 事项尾「⇒ 请裁取舍」→ 追加 `🔴 已过期：已由 #17 闭合（93e1694）…本条保留为历史记录` | §5 S2/S8 | `#17` 行内 `✅ 已闭合`；`93e1694` |

**未编辑的次级陈旧（仅供 lead 决定，见 §6）**：#1 `:93`、#2 `:94` 的「在途批 …」标签；#12 `:104` 行首「只关了一半」。

---

## 4. 反方向抽查结果（3 行「已闭合」真实性）

抽查原则：`git show --stat <SHA>` 的**文件名**须与行内**描述**相符（提交信息 ≠ 内容，故看 stat + diff 内容）。

| 抽查 | 编号 | 声称的 SHA | 仓库事实 | 结论 |
|---|---|---|---|---|
| 1 | #10 | `3e4a046` | stat：`internal/compile/v2_ir_test.go`、`internal/render/v2/pipeline_frontend_test.go`、report；diff 实含 `+func TestRenderFrontendBlocksRenderPanel`（与描述「`ps:blocks` 视图模型轴已上门控」相符） | ✅ **属实** |
| 2 | #11 | `e17cf7b`（R54） | stat：`.../pipeline_frontend_realtemplate_test.go`、report；diff 实含 `+func TestRenderRealTemplateBlocksPanel` 与 `+func TestRenderRealTemplateComposeColumnCell`（与描述「渲染穿过真实 `templates/vue.v2`/`vue-cap.v2`」相符） | ✅ **属实** |
| 3 | #17 | `93e1694`（r60-a） | stat：仅 `conformance/extensions/presentation.x6/manifest.yaml`（12+/43−）；diff 实含 **6 行 `- type: generated_target`** 与 `:15`/`:20` 注释改写（与描述「删 6 条死条目 + 修 stale 注释」相符） | ✅ **属实** |

⇒ **未发现「已闭合」名不副实者**。3 行的 SHA 均真实存在且内容与描述相符。

---

## 5. 「无默认 ⇒ 下一轮必须显式问」清单

对仍 **open** 的行逐项核其「处理列是否已隐含默认」（依 §6.1 D4/D5 精神：有推荐/默认者无需强问）。

| 编号 | 是否 open | 处理列是否隐含默认 | 判 |
|---|---|---|---|
| #3 | open | ❌ 无（仅述「并入即半截修」，无 lead 倾向/建议） | **无默认 ⇒ 必须显式问** |
| #4 | open | ❌ 无（请裁「skip vs fail」，未给默认） | **无默认 ⇒ 必须显式问** |
| #5 | open | ❌ 无 | **无默认 ⇒ 必须显式问** |
| #6 | open | ✅ 有（「lead 倾向维持」；代价 = 0） | 有默认，可走默认 |
| #8 | open | ❌ 无 | **无默认 ⇒ 必须显式问** |
| #16 | open | ✅ 有（「`R25` 判断不补」/「维持不补」） | 有默认，可走默认 |

⇒ **「无默认 ⇒ 必须显式问」= { #3, #4, #5, #8 }**（4 项）。

⚠️ 交叉对照：`§86.8.6 g`（`:593`）已把 **#3 / #4 / #5 / #16 / #8** 列为 owner 待问遗留 ⇒ 本表与之一致（差异仅在 #16——它**有默认**，故不进「无默认」集，但仍属 owner 待问）。#6（有默认）不在 §86.8.6 g 名单。

---

## 6. 未核实 / 存疑项（如实列，⛔ 不猜）

1. **#1 / #2 的「在途批」标签（`:93`/`:94`）**：`emitter-rule5`→`9530462`、`gate-x6-render`→`3e4a046` **均已落地**，故「在途批」措辞与仓库矛盾。**但该措辞落在「事项」列、非「处理列」，且状态列（`已裁`）本身正确** ⇒ 依「只改与仓库事实矛盾的『处理』类措辞」**未编辑**，供 lead 决定是否同步化为「（已落地：`9530462`/`3e4a046`）」。
2. **#2 点名的 `expected/frontend.ir.v2.yaml`（`:94`）**：C1（`a589e9d`）已把 IR golden 改名 `*.ir.v2.yaml → *.ir.yaml` ⇒ 该文件名今日不存在（`git ls-files` 与 `ls` 双手段均只命中 `frontend.ir.yaml`）。该断言在**当时**为真，属历史记录 ⇒ 未编辑，仅登记。
3. **#12 行首「GAP-011 只关了一半」（`:104`）**：与**同行尾部** `✅ 已闭合（r60-b 765de7a）` 并存 ⇒ 行内已自我更正；且其「`runner.go:738-764` 复用 `backendSample.compare("frontend.ir.v2.yaml")`」的**文件名亦被 C1 改名**（今为 `frontend.ir.yaml`）。因**同一单元格内已含闭合成真 + 文件名属历史记录**，未编辑，仅登记。
4. **#9 尾句「v1 侧 `compile.LowerOnly` 走 v1 pass 路径」（`:101`）**：随 `5a6c19b` 删 v1，`compile.LowerOnly` 已不存在。本批仅在追加标记中一句点明（未改写该历史描述）。
5. **越域重大发现（⛔ 未改，仅上报）**：`§0` 两处与本批查得的仓库事实直接矛盾 ——
   - `§0 :31`「S3d 删除动作 … **不放行现在删**」与 `§0 :37`「⛔ 闭合前不动删除」**已被推翻**：v1 管线**已于 `5a6c19b`（S3d batch B: delete v1 pipeline）删除**（`git merge-base --is-ancestor 5a6c19b HEAD` = **YES**；working tree 中 `templates/vue`、`templates/laravel`、`internal/render/pipeline`、`internal/render/registry.go` **均 GONE**）。
   - `§0 :34` 把 **#15 列为「已闭合」**，但 #15 行首原为 🔴（现已由本批追加闭合并引用标记）。
   - ⛔ 因 `§0` 在本 agent 文件域之外，**未改动**；建议 lead 另派一批或以本报告为据同步 `§0 :31`/`:37`（v1 已删）、核对 `§0 :34` 的 #15。
6. **#16 的 `internal/pass/lower.go:361`（`:108`）已成悬空引用**：`internal/pass/lower.go` **已 GONE**（`5a6c19b` 删 `internal/pass` 8 文件；本报告用 `[ -e ]` 点验 = GONE）⇒ 该证据引用指向**已删除的文件**。依「⛔ 不动判据/证据列里已有的 `文件:行号`」**未编辑**，仅登记。不影响 #16 判定（open + 有默认）。

---

## 附：本批未做的动作（边界声明）

- ⛔ 未 `git add` / `git commit`（lead 统一提交）。
- ⛔ 未改 `§0–§2`、`§4`、`§86` 及以后、任何归档文件、任何 `.go`。
- ⛔ 未读未碰兄弟会话在途文件（`internal/conformance/targetlayer.go`、`.workbuddy/memory/2026-10-14.md`）与并行 agent 的 `reports/DECISION-R63-*`、`reports/R63-active-raiser-gate.md`。
