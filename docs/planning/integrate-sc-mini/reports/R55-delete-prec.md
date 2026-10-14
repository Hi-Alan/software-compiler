# R55 只读取证：v1 删除（D1–D4）前置门复验

- **批次代号**：`r55-delete-prec`（只读取证；主 worktree 除本文件外零写入）
- **开工 HEAD**：`07d8d02`（`docs(R54): record the real-template gate (§76) and close §3 #11`）
- **收工 HEAD**：`071afce`（⚠️ **本批期间兄弟会话提交了 2 个提交**，见 §锚点；已核实不引入 v1 消费者）
- **分支**：`integrate/sc-mini`
- **工作区在途**：`M internal/conformance/targetlayer.go`（**兄弟会话，非本线产物，全程未触碰、未提交**）+ `?? .workbuddy/skills/scc-lowcost-regress.zip`
- **本批写入物**：仅本文件。

---

## 结论速览

| 问 | 一句话结论 |
|---|---|
| **Q1** | §5 六项前置项中 **#1、#6 已闭合**；**#2 仍未闭合（卡 owner，但已有「不阻断 S3d」登记）**；**#3/#4/#5 仍未闭合（卡工程量：需实跑 `targets.x6` / acceptance，本批未跑）**。无一项「前提已失效」。 |
| **Q2** | D1/D2/D3/D4 的断链结构**与 R48 一致**（行号漂移已更新）；**R49–R54 未给 v1 面新增任何消费者**（tir 外部面恒 8、pipeline 外部面恒 1，两手段复验）。🔴 **但发现 `S3d-cutover-plan.md` §3.1 的 `internal/pass (24)` 删除清单与本仓库事实冲突**：`internal/pass` 是可整删的 **8 文件**（R48/R45），**24 版会连带删掉 v2 在用的共享符号**（`compile.go:266` 的 `pass.BuildInputContract` 在 `runV2` 内）⇒ **照抄计划清单删会破 v2**。 |
| **Q3** | `PROGRESS.md §70.6` 的「A→B→C」与 `S3d-cutover-plan.md` 的「A→B→C」**是同一套编号**（源自归档 §16.2：**A=翻默认管线、B=删 v1、C=改名**）。§70.6 的「D1–D4 删除（A→B→C 分批）」是**松散的指代**，**不是把删除拆成三批**（两套文档**都没有**把删除拆为 A/B/C 的定义）。可执行方案见 §Q3（B=删 v1 单批、C=改名单批；A 已完成）。 |

---

## Q1 —— `S3d-cutover-plan.md` §5 六项前置门的今日状态

> 判定口径：`已闭合` / `仍未闭合` / `前提已失效（当时描述的事实今天不存在）`。
> ⛔ 未转述计划原文；每项均落到今日仓库事实（`文件:行号` + commit）。

| # | 前置项（计划 §5） | **今日状态** | 判据（今日 `文件:行号` / commit） | 卡 owner / 卡工程量 |
|---|---|---|---|---|
| **1** | 闭集机制级负例移植（4 条） | ✅ **已闭合** | `internal/conformance/closedset_v2_mechanism_test.go:38/67/93/115` 四个 v2 入口负例俱在（`TestV2ClosedSetCoverageRejectsInertValue`/`…RejectsIndistinguishableSiblings`/`…ReportsInjectFailure`/`…ValidatesInput`）；commit `47e5d25` 为 **HEAD 祖先**（`git merge-base --is-ancestor` 通过）。v1 侧 `closedset_test.go:72/90/110` 仍调 v1 `CheckClosedSetCoverage`（待 B 批删） | — |
| **2** | `crm-gin` 的 T2 空洞裁决 | 🔴 **仍未闭合**（漏洞仍在；已有「不阻断」登记，**待 owner 明示**） | ① `conformance/targets.yaml:71-78`：`crm-gin` `scenarios: false`(:76) + `required: true`(:78)（⚠️ 计划写的 `:40-47` 已漂移，今日为 `:71-78`）；② `internal/conformance/targetlayer.go:180`（HEAD 版本）仍为 `if entry.Scenarios {` ⇒ 整块 T2 不执行、**pass/skip 皆不记**；③ `gap.md:552` 已登记 **GAP-008「open（已登记，不阻断 S3d）」**；④ `R44-s3d-gate-dossier.md:29` 复核「按设计不阻断」。**兄弟会话在途的 `targetlayer.go` 改动（`isSIGKILL`/OOM 诊断，见其 diff）与 `if entry.Scenarios` 无关**，不触及本项 | **卡 owner**（需语义裁决：是否把「`required:true` 但 T2 永不执行」的条目作为已接受的登记；或反过来把 gin T2 纳入 S3d 前置） |
| **3** | T12a 的 T1/T2 在四套 target 产物上实际执行（`tasks/S3d-pipeline-cutover.md:19`） | 🔴 **仍未闭合**（无「今日」实跑证据） | 机制在：`conformance/targets.yaml` 的 `crm`(:23 `scenarios:true`/`:27 required:true) 与 `crm-cap`(:93/:95) 两条目覆盖 laravel/vue-tdesign、laravel-cap/vue-cap；`targets.x6` 为 Go 内注册扩展（`runner.go:231` `if requestedExtensions["targets.x6"]` → `runTargetsLayer`）。**最近一次有档的实跑锚点是 `7a9b00a`（2026-10-13，`DECISION-JOURNAL.md:188`：T0 50/T1 20/T2 15，0 skipped），距 HEAD `:82` 个提交**，其间切片 A–D 改了 v2 前端投影（`compile.go` 新增 `presentation.ProjectV2`）⇒ **当时的绿不构成今日的绿**。本批**未跑**（见 §未完成） | **卡工程量**（需实跑 `regress.sh conformance targets.x6`，含真实 Laravel 构建，历史记录 ~1h18m） |
| **4** | S3b 各报告 v1/v2 产物 diff「回归数 = 0」，「待补缺口」全关闭或经豁免（`tasks/S3d-pipeline-cutover.md:18`） | 🔴 **仍未闭合（部分闭合）** | 「回归 = 0」这一半有档且未失效：`S3b-laravel.md:105`、`S3b-vue.md:68/83/93` 均记「回归 = 0」。**「待补缺口」未全关闭**：`S3b-laravel-cap.md:35` 的 **migration 关键词索引** 仍在 `PROGRESS.md:63` 的「⏳ 待派发」表上（v2 模板丢索引名）。原报告里的前端待补缺口（identity 列 / collapse 块）已由切片 B/C/D 实质消解 | **卡工程量**（migration 索引可派发）+ 一条**卡 owner**（`ps:interaction`/`ps:overlay` 是否豁免，见 §Q2 与 `PROGRESS.md:36`） |
| **5** | S3-0 行为矩阵每项有 T12a 实际通过证据（`tasks/S3d-pipeline-cutover.md:31`） | 🔴 **仍未闭合** | 矩阵/裁决在 `reports/S3-0-decisions.md`（D7 见 `:401-409`：T12a 要求「四套 target 必需 T1/T2 全执行且 skipped 为零」，**无执行入口则该闸门不可判定**）；「每项有 T12a 实际通过证据」需 `targets.x6`/acceptance 实跑产出，与 #3 同源。本批**未跑** | **卡工程量**（同 #3，需实跑） |
| **6** | `internal/pattern/merge.go` 与 `conformance/targets.yaml` 的并行改动落地 | ✅ **已闭合** | 两文件**均已入库且工作区干净**（`git status --short` 仅 `targetlayer.go` + `.zip`）。`internal/pattern/merge.go` 最新提交 `0511476`「fix(pattern): carry the ownership decision through the pattern merge」（2026-10-11 20:03）；`conformance/targets.yaml` 最新提交 `94d035f`「docs(s3d): gin T2 空洞的可见化与登记」（2026-10-11 20:10）。二者**均为 HEAD 祖先**。补充：`merge.go` 在 `internal/pattern/`，**B 批删 `internal/pass` 不触及 `internal/pattern`** ⇒ 计划里「同域」的担忧不成立 | — |

> 三态汇总：**已闭合 2（#1、#6）· 仍未闭合 4（#2/#3/#4/#5）· 前提已失效 0**。

---

## Q2 —— D1–D4 断链清单是否仍成立

> 锚点说明：R48 全部实测以 `a693449` 为锚。本批复验的静态锚点为 **`07d8d02`**；构建探针在 `/tmp/scc-s3d-probe-r55`（`git worktree add --detach 07d8d02`）实跑。兄弟会话随后把 HEAD 推到 `071afce`，**差量 `07d8d02..071afce` 仅触碰 `docs/…/R55-realtemplate-rest.md` + `internal/render/v2/pipeline_frontend_realtemplate_test.go`，无新增 v1 import**（`git diff 07d8d02..071afce -- '*.go' | grep 'internal/(tir|pass|render/pipeline)"'` 零命中）⇒ 下表结论对 `071afce` 同样成立。

| 面 | R48 原结论@`a693449` | **今日复验@`07d8d02`（探针实跑）** | 差异 |
|---|---|---|---|
| **D1** `internal/render/pipeline/` | 可独立删除；唯一真实 importer = `compile.go:23`；其余 6 处为注释 | ✅ **仍成立**。探针 `rm -rf internal/render/pipeline && go build ./...` → `D1_EXIT=1`，断点 `internal/compile/compile.go:23:2: no required module provides package …/internal/render/pipeline`。import 精确面（带闭合引号）外部 importer **恰 1（`compile.go`）**，其余 8 命中全在目录自身 `_test.go` | 行号**未漂移**（仍 `:23`）；外部 importer 数**仍为 1** |
| **D2** `internal/pass/` v1 8 文件 | 可独立删除；断点全在 `compile.go` v1 路径 | ✅ **仍成立**。探针删 8 文件（`lower/documentflow_lower/field_expand/multicompany_lower.go` + 4 `_test.go`）→ `D2_EXIT=1`，5 断点：**`compile.go:130:87 / 611:65 / 621:55 / 625:43`（`pass.LowerOptions`）+ `:661:33`（`pass.LowerToTargetPass`）**，**全在 v1 路径**。共享文件（`input_contract.go`/`normalize.go`/`relation.go`…）保留后**构建的 v2 侧不受影响** | 行号**漂移**：R48 `130/578/588/592/628` → 今日 `130/611/621/625/661`（`runPasses` 抽为独立函数使然）；**断链集合不变** |
| **D3** `internal/tir/` | 不可独立删除，需连带搬迁；首个断点 = `pass/documentflow_lower.go:8` | ✅ **仍成立**。探针 `rm -rf internal/tir && go build ./...` → `D3_EXIT=1`，首断点 `internal/pass/documentflow_lower.go:8:2`。级联各层今日仍存在（见下表） | 首断点**未漂移**；级联层行号部分漂移（见下） |
| **D4** v1 模板 4 目录 | 可独立删除且构建零影响 | ✅ **仍成立**。探针 `rm -rf templates/{laravel,laravel-cap,vue,vue-cap} && go build ./...` → **`D4_EXIT=0`**（零输出）；目录仍为 96+100+59+64 = **319 文件**（与 R48/§16.2 一致） | 无差异 |

### D3 级联链（L1–L3）今日行号

| 层 | R48 原锚点@`a693449` | **今日锚点@`07d8d02`** | 符号 |
|---|---|---|---|
| L1 | `internal/pass/{documentflow_lower,field_expand,lower,multicompany_lower}.go`（import） | 同（4 文件，import 行 `documentflow_lower.go:8` 等） | `tir.*`（= D2，同批删） |
| L1 | `internal/render/pipeline/*.go`、`render/registry.go` | `internal/render/pipeline/{crud_backend,crud_backend_vm,crud_frontend,engine,ops,renderer}.go`；`internal/render/registry.go`（import tir） | `tir.*`（= D1 / registry 同批删） |
| L1 | `presentation/spec.go:26`（import） | **`internal/presentation/spec.go:26`（未漂移）** | `tir.FrontendIR` |
| L2 | `compile.go:58-59` | **`internal/compile/compile.go:61-62`**（`Backend *tir.BackendIR` / `Frontend *tir.FrontendIR`） | `Result` 字段 |
| L2 | `compile.go` v1 函数 `:578/588/592/628` | **`compile.go:605`（`LowerOnly`）/`:610`（`LowerOnlyWithTargets`）/`:620`（`ProjectionOnly`）/`:625`（`runPasses`）** | `tir.BackendIR/FrontendIR` |
| L3 | `conformance/negativepatch.go:17` + `:454/660/765/840/847/856/864` | **`negativepatch.go:17`（未漂移）**；引用点 `:454/660/765/787/840/847/856/864` | `tir.*` v1 夹具 |
| L3 | `conformance/runner.go:747/902` | **`runner.go:757`（`_, frontend, err := compile.LowerOnly(inputDir)`）+ `:912`（`_, _, lowerErr := compile.LowerOnly(caseDir)`）** | `compile.LowerOnly` |
| L3 | `conformance/traceability_test.go`（import） | 同（import tir） | v1 测试 |
| L3 | `cmd/scc/main.go:99-102`、`:221-222` | **`cmd/scc/main.go:99-102`（`res.Backend/Frontend` 打印分支，未漂移）**；`BackendNames/FrontendNames` 调用点在 v1 分支内 | v1 IR / registry |

> **关键判据复述**：以上断链**无一发生在 v2 包**（`render/v2`/`lower`/`projection`/`pattern`/`tir2`）。与 R48 §1.3 一致。

### 🔴 重点：R49–R54 是否给 v1 面新增消费者？

**结论：未新增。** 两种独立手段复验：

| 目标 v1 包 | 手段 A（Grep 工具，ripgrep） | 手段 B（`/usr/bin/grep -rlnE '"…/internal/<pkg>"'`） | 命中总数 | 外部依赖面（去掉三目录自身） |
|---|---|---|---|---|
| `internal/tir` | 28 文件 | 28 文件（逐文件一致） | **28** | **8**（`compile/compile.go`、`compile/x6_test.go`、`conformance/negativepatch.go`、`conformance/traceability_test.go`、`presentation/spec.go`、`presentation/spec_test.go`、`render/registry.go`、`render/registry_test.go`）——**与 R45/R48 完全一致，无新增** |
| `internal/render/pipeline` | 唯一外部 importer = `compile/compile.go` | 同 | 9（= compile.go + 目录自身 8 `_test.go`） | **1**（`compile.go:23`）——**与 R48 一致** |
| `internal/pass` | 14 importer | 同 | 14 | 见下（**是共享包，importer 增删不等于 v1 消费者**） |

**第三种独立手段（提交历史）**：`git diff --name-only a693449..HEAD -- '*.go'` 与「v1 包 importer 名单」求交集，**仅命中 `internal/compile/compile.go`、`internal/conformance/runner.go` 两个文件**；逐一核对其差量——`runner.go` 仅改了**注释**（含一行提到 `compile.LowerOnly` 的说明文字，非新代码依赖），`compile.go` 只在 `runV2` 内新增 `presentation.ProjectV2(...)`（v2 侧）+ 注释。⇒ **R49–R54 未在 v1 面新增任何消费者。**

**⚠️ `internal/pass` 的正确口径（本批新增发现）**：`internal/pass` **是可整删的 v1 专属 8 文件 + 22 个共享文件**的混合包，**不是 v1 包**。全部 14 个外部 importer 用的都是**共享符号**：
- `pass.BuildInputContract`（`input_contract.go`）—— `compile.go:266`（**在 `runV2` 内**）、`cmd/scc/analytics.go:105`、`conformance/analytics.go:129`、`conformance/analytics_artifacts.go:224`、`compile/input_contract_test.go:46/50`、`analytics/pipeline_test.go:97/157`、`analytics/catalog_test.go:55`、`compile/psapionly_regression_test.go:255`
- `pass.NormalizePass`（`normalize.go`）—— `conformance/runner.go:140`
- `pass.RelationPass`/`pass.ExpandPass`（`relation.go`/`expand.go`）—— `compile.go:556/562`（`Check` 函数内）

**没有任何外部 importer 使用 `pass.LowerOptions` / `pass.LowerToTargetPass`**（这两个只在 `lower.go`，即 D2 文件）。⇒ 新增的两个 pass-test importer（`analytics/catalog_test.go` 来自 `21903f4`、`compile/psapionly_regression_test.go` 来自 `ba649c1`）**不是 v1 消费者**。

### 🔴 计划 §3.1 的 `internal/pass (24)` 删除清单与仓库事实冲突（须在动手前修正）

- `S3d-cutover-plan.md` §3.1 列出 `internal/pass` **24 个文件**（含 `input_contract.go`/`normalize.go`/`relation.go`/`expand.go`/`contract.go`/`actions.go`/`naming.go`/`service.go`/`reporting.go`/`documentflow_contract.go` 等共享文件），并给出「46 = 1 + 24 + 21」的合计。
- **但 `internal/pass` 目录共 26 个 `.go`**（`ls internal/pass/*.go`），计划的 24 = 26 − `bridge_bir.go` − `lower_temporal_test.go`；即**计划几乎列了整包**。
- **探针旁证**：`rm -f internal/pass/*.go && go build ./...` → `PASSALL_EXIT=1`，断点 `internal/compile/compile.go:17:2: no required module provides package …/internal/pass`（即 **v2 在用的共享包被删光后编译不过**）。
- **R45 §5 / R48 §1.2 的正确清单 = 8 文件**（`lower.go`+`documentflow_lower.go`+`field_expand.go`+`multicompany_lower.go` + 4 个对应 `_test.go`），且探针实测**删除这 8 个后断链点全在 v1 路径、v2 不受影响**。
- ⇒ **必须采用 R48/R45 的 8 文件清单**；照抄计划 §3.1 删 24 文件会**破 v2**。同理，计划 §3.2「引用点修复」里点名 `cmd/scc/analytics.go:15`「删 `internal/pass` import / 改用 v2 等价物」是**误诊**：它用的是共享 `BuildInputContract`，**无需修改**（`conformance/{runner,analytics,analytics_artifacts}.go` 同理）。

### D1–D4 × R48 原结论 × 今日复验 × 差异（汇总）

| 面 | R48 原结论 | 今日复验 | 差异 |
|---|---|---|---|
| D1 pipeline | 可独立删（唯一 importer `compile.go:23`） | **成立** | 无（行号同） |
| D2 pass 8 文件 | 可独立删（断点全在 v1） | **成立** | 行号漂移，断链集合同 |
| D3 tir | 需连带搬迁（首断点 `pass/documentflow_lower.go:8`） | **成立** | 首断点同；级联行号部分漂移 |
| D4 模板 4 目录 | 可独立删 + 构建零影响 | **成立**（`D4_EXIT=0`） | 无 |
| **计划 §3.1 pass 清单** | R48 = **8 文件** | 🔴 **计划文本 = 24 文件，冲突** | **须以 8 文件为准**（新增发现） |

---

## Q3 —— 「A→B→C 分批」的确切含义（消歧）

### 判定：**同一套编号**，§70.6 是松散指代

**证据**：仓库内「A→B→C」有**多处用法**，但**只有两处给出了定义**，且其中一处（R44）已被计划取代：

| 出处 | A / B / C 的定义 | 性质 |
|---|---|---|
| **`PROGRESS-ARCHIVE-R1-R5.md:1004` §16.2**（原始定义） | **A** = `--pipeline` 默认改 v2（不删任何东西）；**B** = 删 v1 三个目录；**C** = 改名（`tir2→tir` + 5 个 `templates/*.v2`） | **三阶段序列**，`A→B→C` 串行 |
| **`reports/S3d-cutover-plan.md:1` 标题 + §1–§6** | 与 §16.2 **逐条一致**（其 §0 自述「裁决背景：`PROGRESS.md` §16.2」） | 同上（计划文档） |
| `reports/R44-s3d-gate-dossier.md:169` §3 | **A** = 命名规范化；**B** = CLI/默认管线收敛；**C** = 删除 v1 资产 + 并名 | ⚠️ **另一套映射**，且**顺序相反**（先改名后删除）；已被计划取代 |
| `R8-B-batch-decision.md:88` §3 | A/B/C = **三个「候选口径」（三选一）**，非序列 | ⚠️ 完全不同的用法（选项标签） |

- **`PROGRESS.md:70.6`（及 `:30/:36/:495/:523/:563/:607/:739/:798/:838/:877` 同族）** 写「…方可执行 v1 的 D1–D4 删除（**A→B→C 分批**）」。
- 由于 **A 批（翻默认）在 `PROGRESS.md:27` 已记为完成**（`cmd/scc/main.go:33` = `compile.PipelineV2`），这句**只能是**对 §16.2/计划那套编号的**松散指代**（意即「按 A→B→C 的顺序推进 S3d」），**不能**读成「把 D1–D4 删除本身拆成 A/B/C 三批」——**两套有定义的文档都没有把「删除」拆成三批**（§16.2 里删除 = B **单批**；R44 里删除 = C **单批**）。
- ⇒ **唯一的、可执行的判读**：**A 已完成**；**下一步 = B（删 v1，单批）**，验收后再 **C（改名，单批）**。`PROGRESS.md` 反复出现的「⛔ 不得一次删完」= **不得把 A/B/C 合并成一次提交**（A 既已完成，即「不得把 B 与 C 合并」）。

### 可执行分批方案（以仓库事实为准，修正计划 §3.1 的 over-scope）

> 编号沿用 §16.2/计划：**A（已完成）→ B → C**。以下给出 B、C 两批的 {逐文件清单 / 引用点修复 / 验收命令 / 回滚点 / 预计断链点}。

#### B 批：删 v1（单批，破坏性）

**B-1 逐文件删除清单**（⛔ 逐文件 `git rm`，⛔ 禁 `rm -rf internal/pass` 之类通配；动前用 `git rm --dry-run` 复核条数）

- **D3 `internal/tir/`（1）**：`internal/tir/types.go`
- **D2 `internal/pass/` v1 8 文件**（= R48/R45 清单，**非计划的 24**）：
  `internal/pass/lower.go`·`documentflow_lower.go`·`field_expand.go`·`multicompany_lower.go`·`documentflow_lower_test.go`·`lower_order_test.go`·`lower_temporal_test.go`·`multicompany_lower_test.go`
- **D1 `internal/render/pipeline/`（22）**：目录内全部 `.go`（`context.go`/`crud_backend.go`/`crud_backend_vm.go`/`crud_frontend.go`/`discover.go`/`engine.go`/`globals.go`/`manifest.go`/`ops.go`/`paths.go`/`renderer.go` + 11 个 `_test.go`）
- **D4 v1 模板（319 文件）**：`templates/{laravel(96),laravel-cap(100),vue(59),vue-cap(64)}/`
- **同批附加（D1–D4 之外，删 D1/D3 后悬空）**：
  - `internal/render/registry.go` + `internal/render/registry_test.go`（v1 `Renderer` 接口）——⚠️ `internal/render` 顶层其余文件（`engine.go`/`overlay_registry.go`）被 v2 使用，**只删这两个文件，不删包**
  - `internal/conformance/closedset.go` 的 `CheckClosedSetCoverage`（`closedset.go:40`，v1 入口）+ **整文件删 `internal/conformance/closedset_test.go`**（它走 v1 管线）

**B-2 引用点修复**（改而不删的文件）

| 文件 | 处理 | 今日锚点 |
|---|---|---|
| `internal/compile/compile.go` | 删 `internal/tir`(:25) + `internal/render/pipeline`(:23) import；删 `Result.Backend/Frontend` 字段；删 `LowerOnly`/`LowerOnlyWithTargets`/`ProjectionOnly`/`runPasses`/`deriveProjection`。⛔ **保留** 共享 `pass.BuildInputContract`(:266)/`RelationPass`(:556)/`ExpandPass`(:562)/`NormalizePass`(:597) | `:23/25/61-62/130/605/610/620/625/661` |
| `internal/presentation/spec.go` | 删 `internal/tir` import + `Project`/`projectListColumns`/`projectForm`（`tir.` 仅在这三处） | import `:26` |
| `internal/conformance/{negativepatch.go,traceability_test.go}` | v1 夹具，删 D3 后断链 ⇒ **二选一：随 v1 删 / 迁移为 v2 断言**（⚠️ R48 §5.1 声明「迁移后语义等价」**未验证**） | `negativepatch.go:17/454/660/765/840/847/856/864` |
| `internal/conformance/runner.go` | 两处 `compile.LowerOnly` 调用需重指向或移除（⚠️ 与 `GAP-011` 悬而未决的 `x6.frontend_projection` 语义取舍**同一问题**） | `:757`、`:912` |
| `cmd/scc/main.go` | 删 v1 IR 打印分支 + registry 名调用 | `:99-102`、`BackendNames/FrontendNames` 调用点 |
| `internal/compile/x6_test.go`、`internal/presentation/spec_test.go`、`internal/analytics/pipeline_test.go` | ⚠️ 逐个确认：只有 import `internal/tir` 的会断（`x6_test.go`/`spec_test.go`）；`pipeline_test.go` 用共享 `BuildInputContract` **不断** | — |
| `cmd/scc/analytics.go`、`internal/conformance/{analytics,analytics_artifacts}.go`、`internal/compile/input_contract_test.go` | ⚠️ **计划 §3.2 点名要改，但实测它们只用共享符号（`BuildInputContract`）⇒ 本批无需改动** | — |

**B-3 验收命令**（一律走 `regress.sh`，⛔ 不用仓库根陈旧 `./scc`；并发隔离 `SCC_CACHE=/tmp/scc-regress/r55-delete-prec`）
```
regress.sh build                         # go build ./... && go vet，退出 0
regress.sh test ./...                    # 无新增失败（对照 S0 测试名清单）
regress.sh conformance <各扩展>           # 全扩展逐数不降、必需 skipped 为零
# v1 残留引用（两手段）
/usr/bin/grep -rnE 'PipelineV1' --include='*.go' .
/usr/bin/grep -rnE 'internal/(tir|render/pipeline)"' --include='*.go' .   # tir 留待 C 批并名
# 产物一致：删前快照 vs 删后重生成 v2，逐字节 diff -r
```

**B-4 回滚点**：❌ 破坏性删除 ⇒ 动手前**必做** R48/计划 §4 的 WT 外快照（四套 target × v1/v2 + SHA256 清单 + 生成命令；⛔ 备份目录不得作编译输出目录），并记录完整 SHA/分支；恢复用 `git checkout -b s3d-recovery <SHA>` 或 `git revert`，⛔ 禁 `git reset --hard`。

**B-5 预计断链点**（探针实测 @`07d8d02`）：`compile.go:23`（pipeline）/ `compile.go:130,611,621,625,661`（pass v1）/ `pass/documentflow_lower.go:8`（tir）/ `compile.go:61-62,605,610,620`（tir 级联）——**全部在 v1 路径**；`D4` 单独删 **`go build` = 0**。

#### C 批：改名（单批，破坏性；**不是机械改名**）

- **C-1 改名映射**：`internal/tir2/` → `internal/tir/`；`templates/{gin,laravel,laravel-cap,vue,vue-cap}.v2/` → 同名去 `.v2`（**5 个目录**，⚠️ 任务书 `:48` 只列 4 个，漏 `gin.v2`）；各目录内 `target.v2.yaml` → `target.yaml`。
- **C-2 协议同步（关键）**：`internal/render/v2/discover.go:29`（`strings.HasSuffix(d.Name(), ".v2")`）与 `internal/render/v2/target.go:60`（`const manifestName = "target.v2.yaml"`）**必须同步改**，否则 `Discover` 跳过全部目录、所有 target 消失。全局 import 修正（`internal/tir2` 外部依赖面按 R45 §6.1 记 **47 文件**）。
- **C-3 待 owner 裁决项**：① 是否纳入 `internal/render/v2`→`internal/render`（R44 提过，计划 §6.1 **未列**）；② 改名后需**再**做一次 v2 产物逐字节比对（任务书 `:55`）。
- **C-4 验收**：同 B-3 全部 + 任务书 `:53` 的 `grep -E 'pipeline v1|tir2|\.v2'` 无命中（⛔ 正则在实施时以任务书为准）；回滚点同 B（改名亦不可逆，需同时回退发现协议）。

> ⚠️ **B、C 均为破坏性且不可逆**；`PROGRESS` 的「不得一次删完」在本判读下 = **B 与 C 分两次提交，各自跑全量验收**。

---

## 未完成 / 不可判定项（如实声明，⛔ 不得写成已达成）

1. **Q1 #3/#5 的「今日实跑证据」缺失**：本批**未跑** `regress.sh conformance targets.x6`（历史 ~1h18m、依赖容器；本机并发环境有 SIGTERM/137 风险）与 acceptance。⇒ #3/#5 的今日状态只能记为「无今日证据」。**#4 的 migration 索引缺口**同理未验证是否已修（仅据 `PROGRESS.md:63` 的待派发表判断为「未派发」）。
2. **Q2 的 D1/D2/D3/D4 判定为「构建/静态」强度**：D1/D4/D2/D3 的「可删」由探针 `go build` 支撑（已确证）；但**组合删除后 v2 产物是否逐字节一致**、以及**删除后 conformance 全绿**本批**未验**（属 B 批动手时的判据）。
3. **`negativepatch.go`/`runner.go` 的 v1 夹具「能否真实迁移到 v2」未判定**：与 R48 §5.1 同——只证「不迁移则断链」，**未证「迁移后语义等价」**。
4. **`internal/conformance/targetlayer.go` 兄弟会话在途改动**：本批只**读**其 diff（OOM/SIGKILL 诊断），**未触碰、未提交**，也**未评估**其最终形态对 §5 #2 的影响（当前判断为「与 `if entry.Scenarios` 无关」）。
5. **`ps:interaction`/`ps:overlay` 是否纳入 S3d 前置 = 未裁决**（`PROGRESS.md:36` / `:875` 明列为待 owner 定）；本批不裁。
6. **Q3 的 R44 §3 方案是否已被正式废弃 = 未明示**：本批据「计划自述以 §16.2 为背景 + 计划晚于 R44 + A 批已完成」**倾向**判定 R44 映射已被取代，**但无一份文档显式声明 R44 §3 作废**。

---

## 锚点

- **收工 HEAD（本文件撰写时）**：`071afcec97b2d9b07bed31a05c3d34d7f9bccd62`（`docs(R55): record the delivered commit sha in the anchor`）。
- **本批静态/探针锚点**：`07d8d02a3fe81338c3ecd663f8283671edd8b215`（开工 HEAD）。**本批期间 HEAD 被兄弟会话推进 2 个提交**：`d2a4583`（`test(render): gate remaining real-template branches…`）、`071afce`；差量仅 `docs/…/R55-realtemplate-rest.md` + `internal/render/v2/pipeline_frontend_realtemplate_test.go`，**无新增 v1 import**（已核）。
- **对照实验生命周期**：`git worktree add --detach /tmp/scc-s3d-probe-r55 07d8d02` → 实验 → `git worktree remove --force /tmp/scc-s3d-probe-r55`（**已删除；探针退出时 `git status --porcelain` 为空**）。⛔ 全程未用 `git stash` / `git checkout <commit> -- <dir>`。
- **构建探针原始结果**（probe @`07d8d02`，`go1.26.4 darwin/arm64` 环境）：基线 `go build ./...` = 0；`D4_EXIT=0`；`D1_EXIT=1`（`compile.go:23`）；`D2_EXIT=1`（`compile.go:130/611/621/625/661`）；`D3_EXIT=1`（`pass/documentflow_lower.go:8`）；整删 pass 旁证 `PASSALL_EXIT=1`（`compile.go:17`）。
- **关键 `文件:行号` 版本锚点表（@`07d8d02`，除注明外）**：
  - `cmd/scc/main.go:33`（`pipeline := compile.PipelineV2`）
  - `internal/compile/compile.go:23`（pipeline import）/`:25`（tir import）/`:61-62`（`Result.Backend/Frontend`）/`:88-90`（默认 v2）/`:130,611,621,625,661`（pass v1 断点）/`:266`（`pass.BuildInputContract`，**在 `runV2` 内**）/`:556/562/597`（共享 pass）/`:605/610/620/625`（v1 函数返回 `*tir.*IR`）
  - `internal/pass/documentflow_lower.go:8`（tir import，D3 首断点）
  - `internal/presentation/spec.go:26`（tir import）
  - `internal/render/registry.go`（v1 `Renderer`，import tir）
  - `internal/conformance/negativepatch.go:17/454/660/765/787/840/847/856/864`；`traceability_test.go`（tir import）
  - `internal/conformance/runner.go:231`（`targets.x6` 分派）/`:757/912`（`compile.LowerOnly`）
  - `internal/conformance/targetlayer.go:180`（`if entry.Scenarios`，**HEAD 版本**）
  - `internal/conformance/closedset.go:40`（v1 入口 `CheckClosedSetCoverage`）/`:52`（v2 入口）
  - `internal/conformance/closedset_v2_mechanism_test.go:38/67/93/115`
  - `conformance/targets.yaml:71-78`（`crm-gin`：`:76 scenarios:false` / `:78 required:true`）/`:23/:27`（crm）/`:93/:95`（crm-cap）
  - `internal/render/v2/discover.go:29`（`.v2` 后缀）· `internal/render/v2/target.go:60`（`manifestName`）
  - `gap.md:552`（GAP-008 open/不阻断）·`:708`（GAP-011）· `docs/planning/integrate-sc-mini/PROGRESS.md:27/:30/:36/:63` · `reports/S3d-cutover-plan.md:277-282`（§5）· `PROGRESS-ARCHIVE-R1-R5.md:1004`（§16.2）
- **本批写入物**：本文件（`docs/planning/integrate-sc-mini/reports/R55-delete-prec.md`）——唯一。
