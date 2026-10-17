# PROGRESS 归档 —— 轮次日志（R61–R64，§86–§89）

> 本文件是 `PROGRESS.md` 的**第五次拆分产物**（2026-10-15）；共 254 行，其中轮次叙事 **238 行**逐字搬入。
> 拆出范围为原 `PROGRESS.md` 中 `## 86. 续派发：T1/T2 收口 + C 批按 AGENTS-02 拆分` 起的全部轮次叙事，**逐字保留、零改写**。
>
> ⚠️ **编号须知**：本文件的 `## N.`（§86–§89）取自**原文件既有编号**，本次拆分**未重编号、未重排**，以保 `§` 引用可原样寻址。
>
> ⛔ **新会话不要读本文件**：`PROGRESS.md` §6「轮次索引」已给每节一行结论；
> 只有要查**原始论证（行号 / 实验输出 / 逐条复现）**时才按号进来。
>
> **寻址关系**：外部文档写「`PROGRESS.md §86`…`§89`」这类引用 ⇒ 指向本文件；
> `§67–§85` ⇒ `PROGRESS-ARCHIVE-R48-R60.md`；`§6–§66` ⇒ `PROGRESS-ARCHIVE-R20-R47.md`；
> **`§90–§93` ⇒ `PROGRESS-ARCHIVE-R65-R67.md`；`§94` 及以后仍在 `PROGRESS.md`。**

---

## 86. 续派发：T1/T2 收口 + C 批按 AGENTS-02 拆分（2026-10-15）

> 决策框架：`AGENTS-02-decision-model.md`（§4 A/B/C 分级；自决须 `[自决]` 留痕；不可逆/契约变更须升级）。

### 86.1 决策分级（AGENTS-02 §4）

| 项 | 级 | 理由 | 落点 |
|---|---|---|---|
| T1 C 批改名影响面侦察（只读） | **A·自决** | 只读、可逆、不改契约 | `[自决]` 报告 `T1-c-batch-rename-scope.md`（62 文件 import `tir2` / 27 个 `.v2` 产物 / 612 符号替换） |
| T2 `targets.x6`/acceptance 容器证据 | **A·自决** | 只读证据、可逆、`--pull=never` 不改源码 | `[自决]` 后台 agent 跑中 → `T2-targets-x6-acceptance-evidence.md`（docker 可用、`scc-acceptance-php:8.4` 镜像在） |
| C1 `tir2→tir` + `*.ir.v2.yaml` golden 改名 | **A·自决** | 隔离 worktree 可逆、不触 §2 不变量、闸门兜底（`go build` + `TestPresentationExtensionSuite` 67/0 + `TestValueGate`）；**不碰兄弟 `targetlayer.go`** | 本轮回派（隔离 worktree `/tmp/c1-rename`，stage-0 门禁，build 红→停报不循环） |
| C2 `target.v2.yaml` + 模板目录 + `discover.go:29`/`target.go:60` + `targetlayer.go` | **B·攒批** | 🔴 阻塞于兄弟会话在途 `targetlayer.go`（T1 R3）；不阻塞 T1/T2/C1 | 落 `OPEN-QUESTIONS.md` §8，兄弟合入/释放后派发 |

### 86.2 C 批拆分依据（T1 侦察 §5.4/§6 R1–R3）
- **C1 机械部分**：包路径 `internal/tir2`→`internal/tir`（56 import 站点 + 8 `package tir2` 声明）+ 612 处 `tir2.X`→`tir.X` + 27 个 `*.ir.v2.yaml` golden 去 `.v2`（同步 `compile.go:282,285` 写出侧、`runner.go:1172` `v2Artifacts`、§4.3 比对串）。**不含** `target.v2.yaml`/模板目录/`discover.go:29`/`target.go:60`/`action_vocab.go` 拼接/`targetlayer.go` ⇒ 与兄弟零冲突。
- **C2 耦合部分**：`discover.go:29`（`.v2` 后缀发现模板目录）+ `target.go:60`（`manifestName`）是「编译过但运行时全灭」陷阱（R1/R2），须随 `target.v2.yaml`/模板目录改名同步改；且 `targetlayer.go:27,155` 在兄弟在途 ⇒ **必须兄弟先释放**。

### 86.3 本轮动作
- ✅ T1 完成（只读，零改动）。
- 🟢 T2 后台运行中（docker 容器实跑 acceptance；stage-0：容器起不来/harness 找不到→停报）。
- 🚀 **C1 派发**（A·自决）：隔离 worktree `c1-rename` @ `/tmp/c1-rename`，机械改名 + stage-0 门禁；build 红→停报前 20 错、不循环、不扩范围；完成后 lead `rebase+ff` 合主线（同 B 批流程）。
- ⏳ C2 登记 `OPEN-QUESTIONS.md` §8（B 级），待兄弟会话释放 `targetlayer.go`。
- ⏳ T3 PROGRESS.md 压缩（§9 零丢失）defer 至 T1/T2/C1 回报后。

### 86.4 成本控制（按 `scc-lowcost-regress` 纪律，本会话未安装该技能 ⇒ 手动）
- subagent 只跑目标测试：`go build ./...` + `TestPresentationExtensionSuite` + `TestValueGate.*`，**不跑全量**；只回 3 行摘要；lead **不读报告全文**（只引路径）。
- 并行 ≤2 代码 agent（T2 后台 + C1 后台）；root 上下文保持简短。

### 86.5 续会话复核（2026-10-15 续）：背景 agent 被压缩截断 + C2 阻塞强度修正

- ⚠️ **上轮后台 agent（C1/T2）被上下文压缩截断**：`/tmp/c1-rename` worktree 干净停在 base `35436ac`（rename 未开始），`T2-targets-x6-acceptance-evidence.md` 未生成。本轮回**重新派发** C1（#11）+ T2（#13）为独立后台 agent，prompt 自包含、stage-0 门禁、build 红即停不循环。
- 🔬 **独立复核修正 C2 阻塞强度**（推翻 T1 R3 的 `:155` 论断）：`rg 'target\.v2\.yaml' internal/conformance/targetlayer.go` 实测 —— 该文件**仅 line 27 注释**引用 `target.v2.yaml`，**无 `:155` 引用**（T1 报告 §4.4/§5.4 行号已过时）。兄弟在途 +30 行是 **SIGKILL/OOM 处理**（`actions.x6` 137 事故），与 `target.v2.yaml` 无关，且不触及 line 27 注释。
  ⇒ C2 改 `targetlayer.go` 的 `target.v2.yaml` 引用仅需动 line 27 一处注释，与兄弟在途改动冲突面极小；C2「无法独立完成」由**硬阻塞降级为弱协调**——仍建议兄弟合入后再派（免工作区噪声），但已非机制性阻塞。
- C1 与 `targetlayer.go` 零交集（C1 不 import 也不改 `target.v2.yaml`），可独立闭环。

### 86.6 本轮收口（2026-10-15 续）：C1 合主线 + T2 证据到位 + GAP-008 推翻

- ✅ **C1 完成并合主线**：`internal/tir2`→`internal/tir` + `*.ir.v2.yaml`→`*.ir.yaml`（机械改名，A·自决）。
  - commits：`a589e9d`（改名主体）+ `fc6c2d3`（followup：`tir2.go`→`tir.go` 消除文件名残留）。
  - **lead 独立复验 stage-0 全绿**（在 `/tmp/c1-rename` 复跑，非信 subagent 自报）：`go build ./...` rc=0；`TestPresentationExtensionSuite` ok（67/0）；`TestValueGate.*` ok；`rg 'tir2'` 内容零命中；`ir.v2.yaml` 零命中（仅报告文档 `reports/C1-rename-tir2-to-tir.md` 文件名含 tir2，代码零残留）。
  - 合并：`git merge --ff-only c1-rename`（同 B 批流程；stash 保护兄弟在途 `targetlayer.go`/AGENTS.md/`.workbuddy/memory/2026-10-14.md` 后回放）。main 现 @ `fc6c2d3`。
  - 未碰（均属 C2）：`target.v2.yaml` / `templates/*.v2` / `targetlayer.go` / `discover.go:29` / `target.go:60` / `action_vocab.go` `.v2` 拼接。
- ✅ **T2 证据到位（GAP-008 推翻）**：`targets.x6` 价值闸门 PASS + `TestPresentationExtensionSuite` 67/0（在 `/tmp/t2-acc` 基线 `35436ac` 复跑）。
  - **GAP-008 `Scenarios` 分支非空心**：`internal/conformance/targetlayer.go:196-280` 有真实逻辑，经 `conformance/targets.yaml` 6× `scenarios: true` 接线，测试覆盖 `t2_target_filter_test.go:203`。原「GAP-008 空心」假说**不成立** ⇒ GAP-008 可结案（非缺口）。
  - ⚠️ T2 在基线 `35436ac` 复跑、未含 C1 改名；C1 改名后上述闸门 lead 已独立复验仍绿。
- 🟢 **C2 阻塞降级确认**：`targetlayer.go` 仅 line 27 注释引用 `target.v2.yaml`（无 `:155`），兄弟在途 +30 行为 SIGKILL/OOM（与 `target.v2.yaml` 无关）。C2 与兄弟冲突面极小，由硬阻塞降为弱协调；仍建议兄弟合入 `targetlayer.go` 后派发（免工作区噪声），解锁后须含真实模板渲染测试兜底 R1/R2。
- ⏳ **T3** PROGRESS.md §67–§85 压缩（§9 零丢失脚本断言）defer 至 C2 落地后。
- 📌 兄弟在途未提交（非本线产物，lead 不代提）：`targetlayer.go`（+30 SIGKILL/OOM）、`AGENTS.md`、`.workbuddy/memory/2026-10-14.md`。

### 86.7 更正：GAP-008 仍为 hollow（实跑证据推翻 §86.6 的静态误判）

- ⚠️ **§86.6 的「GAP-008 推翻（非空心）」论断错误，特此更正**：该结论来自 `t2-accept-agent` 的**静态代码 inspect**（仅见 `targetlayer.go:196-280` 有 `Scenarios` 逻辑 + `conformance/targets.yaml` 多处 `scenarios: true` + `t2_target_filter_test.go:203`），**误将「部分条目 `scenarios:true` 有真实逻辑」推广为「GAP-008（crm-gin）非空心」**。GAP-008 特指 **`crm-gin` 条目**，而该条目 `scenarios: false`。
- ✅ **实跑证据（权威，supersede 静态 inspect）**：`general-purpose-2` 从当前源码（含兄弟在途 `targetlayer.go`）重建 `./scc` 后实跑 `scc conformance --extension targets.x6`（docker `scc-acceptance-php:8.4`，`--pull=never`），报告 `reports/T2-targets-x6-acceptance-evidence.md`：
  - EXIT=0；T0 50/0、T1 20/0、T2 **15/0**、全局 **skipped=0**。
  - `crm-gin` 仅 `t1.*`/`t1.once_abi.crm-gin` 实际执行通过；**`grep -c 't2.behavior.crm-gin' = 0`** ⇒ 其 T2 行为层覆盖为零。
  - 机制链（file:line 已独立复核）：`conformance/targets.yaml:76` `crm-gin: scenarios: false` → `internal/conformance/targetlayer.go:181` `if entry.Scenarios { runEntryScenarios(...) }` 条件假 → 整块 T2 不进入，既不 `recordPass` 也不 `recordSkip`。
  - 该 `scenarios: false` 在 `targets.yaml:35-70` 注释中被**显式登记为 GAP-008**（two independent causes；翻转前置 3 步，提前翻转变 required-skipped 红）。
- **结论**：GAP-008 **保持 open / hollow**（「绿而空」），与 `gap.md:552` / `PROGRESS §3.1 #2` 定性逐字一致。删除 v1 管线后将失去在 gin 上做行为回归的手段——owner 批准 S3d 切换时须知晓 T2 全绿/零 skipped 的表象**不含 gin 行为回归能力**。GAP-008 **不阻断 S3d**（已登记）。
- 🔬 **过程教训（记入续会话纪律）**：GAP-008 类「hollow」缺口只能由**真实 `scc conformance` 运行**证实/证伪；静态 inspect「某些条目 `scenarios:true`」不足且易误判（crm vs crm-gin 范围混淆）。lead 未对 `t2-accept-agent` 静态结论做实跑独立核实即采信，已纠正；今后 T2 类证据以实跑为准。
- C1/C2 不受此更正影响：C1 改名未触 `targetlayer.go`/conformance 分发逻辑；C2 阻塞降级结论（§8.1）不变。

---

### 86.8 本轮收口（2026-10-15 · R61/R62）：C1 遗留红测试清偿 + C2 改名取证 + 状态对齐

> 决策框架：`AGENTS-02-decision-model.md`（§4 A/B/C 分级；自决须 `[自决]` 留痕）。
> ⚠️ **行号锚点**：§86.8.2 引用的 `internal/compile/compile_test.go:*` 行号对应**修复前**版本（`b18282f`）；`r62` 提交 `6a87e889` 之后该文件已行号偏移。其余引用行号对应当前 HEAD。

**86.8.1 本轮 4 批（全部闭合）**

| 批 | 级别 | 结果 |
|---|---|---|
| `progress-compress` | A·自决 | ✅ **第四次拆分**：本文件 1381 → **516 行**（163 → 56 KB）；§67–§85（885 行）原样移入新建 `PROGRESS-ARCHIVE-R48-R60.md`（901 行含 header）。零丢失**脚本断言 3/3 PASS** |
| `tasks-audit` | 只读 + A·自决改文档 | ✅ 裁定 README §3 与 §2.1 的状态冲突（**README 过期**，错点 `:133/:135/:136/:148` 逐行点名）；README 状态对齐（+20/−14）；修 1 处失效相对链接；`OPEN-QUESTIONS.md` 新增 **§8.2/§8.3**（S7a-2b 两项策略按 §6.1 七段落 B 级攒批，`decisionfmt` 分节校验 OK/exit 0） |
| `c2-rename` | **B·攒批**（原派发判 A，采独立盘点意见后降级） | ✅ C2 改名落地（隔离树 `/tmp/c2-rename`，提交 `648f217` + `3204cdb`）；**未 merge 主线** |
| `r62-compile-fix` | A·自决（§5 S6） | ✅ 修复 C1 引入的红测试（提交 `6a87e889`）；归因实测坐实；全量 `go test ./...` **20 包 ok / 0 FAIL** |

**86.8.2 🔴 发现 1：主线曾有 1 个红测试，由 C1 机械改名副作用引入（已修复）**

- **现象**：`go test ./internal/compile/ -run TestCompilePipelineFlag` → `compile_test.go:69: v2 IR-only output must not contain ir/backend.ir.yaml`。
- **机制**：`compile_test.go:62`「要求产物含」列表与 `:67`「禁止产物含」列表**同含** `ir/backend.ir.yaml` / `ir/frontend.ir.yaml` ⇒ 逻辑互斥。**C1 前**（`35436ac`）`:62` 要求 `ir/backend.ir.v2.yaml`、`:67` 禁止 `ir/backend.ir.yaml` ⇒ 不重叠；C1（`a589e9d`）对该文件只改 `1 insertion, 2 deletions`（**只命中含 `.v2` 字面量的 required 两处**），forbidden 的旧名不含 `.v2` 故未被替换 ⇒ **改名后它变成了新名** ⇒ 与 required 重叠。`:88` 的第二处 forbidden 同样中招（修好 `:69` 后接着红）。
  🔴 **机制性教训**：**机械字符串替换无法区分「作为新名被要求」与「作为旧名被禁止」的同一字面量。**
- **归因实测坐实**：C1 前隔离工作树（`35436ac`）实跑该测试 → **EXIT=0（绿）** ⇒ 「C1 引入」成立。
- **修复**（`6a87e889`，仅 `compile_test.go`）：两处 forbidden 各删两项 IR 文件名（保留 `backend`/`frontend` 目录名项），**补新断言** `filepath.Glob(v2out/ir/*.ir.v2.yaml)` 必须为空。
- **突变验证两轮**：A（写入侧产物名改回 `.v2`）⇒ 红于 `:64`（required 缺失）；B（保留正确名 + 额外写游离 `backend.ir.v2.yaml`）⇒ **红于 `:86`（新 glob 断言）** ⇒ 新断言**确承重**。两轮均还原复绿。
- ⚠️ **口径漏洞（本条最值钱）**：C1 的验收口径（§86.1 记：`go build` + `TestPresentationExtensionSuite` 67/0 + `TestValueGate`）**不含全量 `go test ./...`** ⇒ 该红被漏检并随 C1 合入主线。**沉淀规则见 §4**。

**86.8.3 🔴 发现 2：C2 改名面的承重闸门已实测坐实（两轮对照）**

- 在**不改任何 Go 代码**的前提下：(a) 5 个 target 目录 `target.yaml` 全部反向改回 `target.v2.yaml`；(b) 单点把 `templates/laravel/target.yaml` 反向改名。两轮结论**一致**：
  - `scc conformance --extension presentation.x6` **红**（`CONF-001 … read templates/laravel/target.yaml: no such file or directory`）；
  - **真实模板渲染门禁红**（单点轮 15 顶层测试 FAIL / 17 PASS；代表 `TestRenderFrontendActionCallersConsumeWirePaths`、`TestRenderFrontendListColumnsAreTheDeclaredShape`）；
  - `go build ./...` 与 `TestValueGate` **仍绿**（编译期不感知资产名）。
- ⇒ 这是 **R1/R2「编译过但运行时全灭」陷阱的可复现实例**，且**已被现有真实模板闸门捕获** ⇒ R1/R2 在 C2 面上**已有门控覆盖**。
- **判级**：`AGENTS-02:75`（§4「可逆」第 2 条）逐字把「`target.v2.yaml` 词汇表」列为**对外契约** ⇒ 触该条 ⇒ **降 B·攒批**。⛔ 保留说明：C1 同类改名曾按 A 执行并被接受，本次判 B 是规则收紧的结果，**不代表 C1 有误**。
- **放行落点**：`reports/DECISION-R61-c2-rename-go.md`（§6.1 七段，`decisionfmt` 校验 **OK / exit 0**）。C2 停在隔离树，**未 merge**。

**86.8.4 S6a 完成度：复核推翻「批次 3 全未实现」，但裁定不变（部分交付）**

- `tasks-audit` 初判「`stat-bar`/`breakdown-table`/`filter-bar`/`related-list` 全仓无实现」；**lead 独立复核推翻该表述**（`wire.go` 有生产者、`templates/vue.v2`+`vue-cap.v2` 的 `list.vue.jet` 有渲染）。
- 重裁（追**生产 / 消费 / 门控**三点，均带 `文件:行号`）：

| 块 | 生产 | 消费 | 门控 | 判定 |
|---|---|---|---|---|
| `stat-bar` | `wire.go` `attachReporting`（条件：entity 有 reporting 且 `view.Stats==nil`） | `vue.v2` + `vue-cap.v2` `list.vue.jet` | `TestRenderRealTemplateListStats`（`pipeline_frontend_realtemplate_test.go:200`）+ 单测 | **已接通** |
| `breakdown-table` | 同上（条件：`rep.Breakdowns` 非空） | 同上 | `TestRenderRealTemplateListBreakdowns`（同文件 `:228`） | **已接通** |
| `filter-bar` | 无 | 无 | 无 | **未实现** |
| `related-list` | 无 | 无 | 无 | **未实现** |

- 🔴 **归因更正**：`stat-bar`/`breakdown-table` 由 **S4-B reporting** 落地，**非 S6a 批次** ⇒ **S6a 重新裁定仍为「部分交付」**（未接通：批次 1/2 · 阶段 A · filter-bar/related-list）。README 计数**维持 16/5/1（≈73%）**。
- ⚠️ **教训（第二条沉淀）**：判「某能力有无实现」**不得止于按名字检索** —— 须追到**生产 / 消费 / 门控**三点。本次错判成因 = 检索域窄化到 `internal/prespec/` + `internal/presentation/`，漏掉 `internal/projection/wire/` 与 `templates/`。同族既有教训：「同名 ≠ 同载体」「加了字段 ≠ 接通」「golden 存在 ≠ 被比较」。**沉淀规则见 §4**。
- 错判**未删除**，在 `reports/R61-remaining-tasks-audit.md` §7.6 改写为「已推翻 + 出处」（§7.3/§7.4/§7.5 均加标记）。

**86.8.5 顺手修（§5 S2 / S7）**

- `internal/projection/wire/wire.go`：`Stats` 与 `Breakdowns` 两处注释原述（「the v2 compiler derives no stats data yet」/「No v2 producer yet (S4)」）**已被 S4-B 证伪** ⇒ 改写为「🔴 已推翻 + 出处」（⛔ 未删原述；⛔ 不引入自指行号，改引函数名与测试名）。
- `README.md:130` 失效相对链接（3 级 `../../../rfcs/`）⇒ 修为 2 级，与 `:125` 先例一致。

**86.8.6 待 owner 裁决（合并更新；细目见 `OPEN-QUESTIONS.md`）**

| # | 事项 | 依据 |
|---|---|---|
| a | **C2 改名放行**（`DECISION-R61-c2-rename-go.md`，七段齐全已校验） | §3 #13 收尾 |
| b | **RFC-0007 → `accepted`**（解锁 S6b-B 实现） | RFC-0007 自述「待 owner 人审」；`draft` 已复核 |
| c | **RFC-0022 → `accepted`**（S6c 本体已写完，等审阅） | RFC-0022 自述「待 owner 审阅」；`proposed` 已复核 |
| d | **RFC-0021 §13 的 8 个开放问题** —— 决策材料 `RFC-0021-decision-brief.md` **2026-10-11 即已备好**（`c3efce4`），至今未裁 | 独立发现；属积压 |
| e | **S7a-2b 两项策略**（`SKILL.md` once 策略 · catalog 字段表语义） | `OPEN-QUESTIONS.md` §8.2/§8.3（B 级攒批） |
| f | **GAP-008 归档**（crm-gin T2 hollow，已登记不阻断） | §86.7 |
| g | 遗留：`PRES-040` 接线（#3）· 值层闸门 skip vs fail（#4）· `compare` 语料（#5）· v2 migration `unique` 分支（#16）· `O3` schema 漂移（#8） | §3 |

**86.8.7 遗留 / 下一步**

- ⏳ **C1 遗留面 followup 批**（据 `c2-rename` 报告）：① 模板非 Go 面 `tir2.` 注释残留（约 10 文件）；② markdown/docs 面旧名残留（约 414 处）；③ Go 内 `.v2 IR` 语义短语。均**不影响产物**。
- ⏳ **C2 未 merge**：其基线 `b71f9ea`，主线已前进（`b18282f` → `r62` 提交）⇒ 放行后须 rebase 并重跑门禁再合。
- ✅ **主线现为全绿**（`go test ./...` 20 包 ok / 0 FAIL）。
- ⏳ T2 类证据今后以**实跑**为准（§86.7 教训）。

---

## 87. R63 轮次：owner 决策包 + §3 陈旧核查 + Active⇒raiser 闸门（2026-10-15）

**87.1 本轮三批（文件域构成划分，均不触碰兄弟在途文件）**

| 批 | 类型 | 文件域 | 结果 |
|---|---|---|---|
| `r63-owner-packet` | 文档（C 级升级材料） | 仅新增 `reports/DECISION-R63-*.md` ×3 | 两份 §6 七段简报（RFC-0007 / RFC-0022 转 `accepted`）**均过 `decisionfmt`（OK / exit 0）** ＋ 单页 owner 待决索引（**12 项**） |
| `r63-s3-audit` | 文档（A·自决 §5 S2/S7/S8） | `PROGRESS.md` §3 表 ＋ 新增报告 | 核查 18 行：陈旧 **5**（#7/#9/#13/#14/#15）已按「~~原述~~ ＋ 🔴 已过期 ＋ 出处」标注；「无默认 ⇒ 须显式问」= **#3 · #4 · #5 · #8** |
| `r63-active-raiser-gate` | 代码（A·自决） | `internal/diagnostic/analysis_codes_test.go` ＋ 新增报告 | 补 `Active ⇒ 有 raiser` 断言；门禁 20 包 ok；一行语义突变实证承重 |

**87.2 「名实不符」缺口已闭合（lead 追加处置）**
- 批 3 只**半修**：新增 `...ActiveHalf`，而旧函数 `TestActiveAnalysisCodesHaveARaisingSite`（body 只查 Reserved）**原样留着** ⇒ 变成「名字对的做错事、名字错的做对事」，比修前更难读 ⇒ **缺口未闭合，只是被绕开**。
- ⇒ lead 当场**正名**：旧 → `TestReservedAnalysisCodesHaveNoRaisingSite`；新 → `TestActiveAnalysisCodesHaveARaisingSite`；并同步改 `codes.go:259-267` 逐字引用旧名的注释。
- 复核：`ActiveHalf` 零残留 · `gofmt` 空 · `build` exit 0 · 两方向 PASS · **全量 20 包 ok / 0 FAIL**。
- 🔴 **闸门真实强度须连带声明**（批 3 主动声明，予以采信）：`scanCodeLiterals` 扫**任意非 lockstep 的 Go 文件**（**含其它包的 `_test.go`**）⇒ 本闸门排除的是「**编号从未被任何地方接线**」，**不能**证明「存在**非测试的生产**调用点」。注释不计入（scanner 只取 `ast.BasicLit` 的 STRING）。属「绿 ≠ 在管这件事」。

**87.3 本轮推翻的旧陈述（lead 独立核实）**
- 🔴 **v1 管线删除已执行**：`5a6c19b`（**2026-10-14 22:25**，S3d B 批 `delete v1 pipeline`，368 文件 / **−38233** 行）是 HEAD 祖先。实测 **GONE**：`templates/{vue,laravel,laravel-cap,vue-cap}`、`internal/render/pipeline`、`internal/tir2`、`internal/pass` 的 8 个 v1 文件（= `R55-delete-prec.md` §B-1 清单）。
- ⇒ §0「S3d 删除动作」行的「**不放行现在删**……等条件闭合后再删」与 §86.8.7 的「⛔ 闭合前不动删除」是 **R57 期中间裁决的现在时措辞**，已与仓库不符（§0 已加更正段，原文按 §5 S2 保留）。
- **残留**：`internal/pass/naming.go` 的 4 个孤儿符号 —— `5a6c19b` **未触及**该文件（最后改动 = `f34dd92`）；**是否仍为孤儿未核**。`internal/pass` **包仍在**（v2 复用其 `BuildInputContract`/`RelationPass`/`ExpandPass`/`NormalizePass`）。

**87.4 本轮结论（一句话）**
计划侧**代码工作只剩 S7b（未开工）**；其余全部压在 owner 决策后，已合并为**单页索引 12 项**（`reports/DECISION-R63-owner-packet.md`），其中 **2 份已具备 §6 七段简报**（RFC-0007 / RFC-0022），**C2 已有简报**。⇒ 下一轮若无 owner 放行，**无「A 级 ＋ 有闸门」的实现批可派**。

**87.5 in-flight / 未提交**
- 兄弟会话长期在途（非本线，lead 不代提）：`internal/conformance/targetlayer.go`（＋30 SIGKILL/OOM）、`.workbuddy/memory/2026-10-14.md`。
- `C2` 隔离树 `/tmp/c2-rename`（HEAD `3204cdb`）按 `DECISION-R61-c2-rename-go.md` **D5 默认 = 不合入**，保留待放行。
---

## 88. R64 轮次：owner 裁决全量落盘 —— C2 合入 · S7a-2b 收尾 · S7b-A · RFC-0021 八问（2026-10-15）

### 88.1 C2 改名**已合入主线**（`37c2d2b` + `e806ebb`）

- **rebase**：隔离树 `/tmp/c2-rename` 把 C2 两提交（原 `648f217`/`3204cdb`，基线 `b71f9ea`）rebase 到当时主线 `2b7c3c9` ⇒ `37c2d2b`（改名）+ `e806ebb`（报告/判级更正）。无冲突。
- 🔴 **一处必须记的合入障碍**：C2 与**兄弟会话**改到了**同一个文件** `internal/conformance/targetlayer.go`（C2 改 1 行注释 `target.v2.yaml`→`target.yaml`；兄弟会话 +30 行 SIGKILL/OOM 报错改善，**一直未提交**）。
  ⇒ `git merge --ff-only` **正确地**拒绝（`Your local changes … would be overwritten`）—— 拒绝本身保证没破坏任何东西。
  ⇒ 处置（**不丢对方工作**）：先把兄弟会话的工作副内容存 `/tmp`，取三方版本后 `git merge-file -p sib base new` 做**三方合并**再落回。校验：`git diff --stat` 仍是 `30 insertions(+)`（逐字等于合入前）、`"syscall"` 导入与 `isSIGKILL` 均在、**0 冲突标记**、C2 的注释改名同时生效（`internal/conformance/targetlayer.go:27`）。
- **合入后主线门禁（本仓根实跑）**：`go build ./...` exit 0 · `regress.sh conformance presentation.x6` **PASS** · `TestValueGate` **ok** · **真实模板门禁 32 PASS / 0 FAIL** · **全量 `go test ./...` = 20 包 ok / 0 FAIL**。
- ⏳ **未做（按 owner「文档旧名另批」）**：C1/C2 的**非产物面**旧名残留 —— markdown 面 `.v2`（`docs/**` 约 414、`gap.md` 9、`AGENTS-02:75` 对外契约清单 2）与模板内 `tir2.` 注释（约 10 个 `templates/*/target.yaml`、`registry.yaml`、`*.jet`）⇒ **登记为独立 doc 批**，⛔ 不影响产物、不阻塞。🔴 **已裁（D-34）**：不单开该批；碰到这些文件时再改。

### 88.2 S7a-2b **收尾完成**（`86dbe01`）

- owner 两裁决落地：**skill = once**（`cmd/scc/analytics.go` 的 once writer，已存在即不重写）· **字段表不内联进 skill**（由运行时按 subject 读 `catalog.json`）。
- 新增 `internal/analytics/skill.go`（`BuildSkill` / `SkillRelPath`）+ golden `conformance/extensions/analytics.x6/expected/.agents/skills/analytics_x6-analytics/SKILL.md`。
- **接线（⛔「加了字段 ≠ 接通」）**：SKILL.md **纳入 `analytics.x6` artifact 集** ⇒ 消费点 `internal/conformance/analytics_artifacts.go:135-136`（`produced[skillRel]`）、**比较点存在**；e2e 链自查**未被拖拽**（`testdata/agui-e2e/` 不 walk `expected/`）。
- **门禁**：`analytics.x6` PASS **T0 134 / 0 skipped**（基线 88 = R22 期旧口径；语料扩容 `0f7c42b` 记 121→133，本批 +1）· 确定性 `diff -r` **identical** · **全量 27 包 / 20 ok / 0 FAIL** · `gofmt` 空。
- **突变三轴**（均还原复绿）：内容轴 ⇒ `1 artifact(s) differ … SKILL.md:37`；once 轴 ⇒ `TestWriteAnalyticsSkillOncePreservesTamperedFile` FAIL；泄漏轴 ⇒ `TestAnalyticsSkillNamesNoForbiddenField` FAIL（`remark`）。⚠️ 已如实声明：内容轴**不能**让 once 轴测试变红（两轴正交）。
- **已知代价（未决）**：once ⇒ 闭集词汇漂移**不回流**已播种文件（是否加版本戳 / `--force-skill` 待裁）；任务书「检测 `analytics.session.yaml`」触发条件属 S7b，未实现。🔴 **已裁（D-33）**：不加版本戳、不加 `--force-skill`；闭集变了，删掉该文件再编译。`analytics.session.yaml` 仍属 S7b。

### 88.3 RFC-0021 **八问裁决已落盘**（`docs/rfcs/RFC-0021-accumulating-effect.md` §14 + `DECISION-JOURNAL.md` D-27/28/29）

- 裁决：**Q1 只开 transition**（command 宿主登记推迟）· **Q8 必须加分区 scope（MUST）+ 须经 T2 跨角色场景验证** · **Q3–Q7 按简报默认**（逐问已写出默认内容：Q3 只 `{add}` / Q4 只原子增量、不加目标行锁 / Q5 确认「舍入归 target」/ Q6 实现批同批改样例 / Q7 不处理并登记）。
- 🔴 **Q2 未被 owner 话术点名**（owner 只点了 Q1、Q8、Q3–Q7）⇒ 记录为「**未明示 ⇒ 待 owner 确认**」，⛔ **未静默归入「按默认」**；已在 §14 表与 D-27 单列。
- RFC `front-matter` **status 保持 `draft`**（依据 owner「本轮不实现」）；§13 原文**逐字未改**（`diff` 断言 PASS）。
- 配套登记：**D-28** RFC-0007 维持 `draft`（S6b-B 继续冻结）· **D-29** RFC-0022 维持 `proposed`（S6c 后续代码不派；**本体已完成，停止点 ≠ 未完成**）。

### 88.4 `O3` / `WIRE-014` **已复验** + **GAP-008 已归档**（`reports/R64-o3-wire014-reverify.md`）

- 出处 `reports/R36-O3-consumer-design.md` §6（`:262`；5 点 = `:264-268`）。**复验结论：5 点 + `WIRE-014` 今日全部仍 open**（逐点证据 / 影响面 / 能否上门控见报告）。
- `WIRE-014` **定性修正**：它是**诊断码翻 Active 的语义变更**，⛔ **不是「漂移」**；`internal/diagnostic/codes.go:305` 仍 `StatusReserved` 且**无 raiser** ⇒ 今天翻 Active 会被 §87 新增的 `Active⇒有 raiser` 闸门**挡住**（能变红才算接活）。
- 5 点中**仅 #4 可上门控**（R36 §6.4 提议的「产出-声明一致性」闸门，今日缺）；#1/#2/#3/#5 属政策/范围或依赖仓外源。
- **GAP-008 归档**：`gap.md:550` 原条目 + **`:553` 归档标记**（owner 裁决 2026-10-15「登记为已知缺口，不阻断删除」；**原述保留**）。
- ⛔ 本轮**只复验未裁** ⇒ `§3 #8` 保持 open，**待 owner 再裁**。

### 88.5 S7b **阶段 A 报告已交付并停审**（`reports/S7b-A.md`，424 行）

- 5 点全覆盖；**推荐方案 ①**（PHP 重实现请求时部分；硬条件 H1 fail-closed 移植 + H2 新增编译期 schema bundle）。
- 实测数字：WT `internal/analytics` 非测试 **4,435 行**；SC runtime 非测试 **858 行**；SC `scc` 二进制 **6.84 MB**；跨语言 golden 设计目标 **≥53** 用例（源 `SC/examples/agent-analytics/golden` **真实存在**）。
- 🔴 **实测缺口**：该 golden 的**结果行只覆盖 3 个 query** ⇒ 报告已给补齐方案（⛔ 不得据此认为验收集已齐备）。
- ⛔ 按任务书**停下等人审**；**阶段 B 需 owner 先批准方案**。

### 88.6 本轮之后的**剩余待决**（⛔ 与 §3 表 / `DECISION-R63-owner-packet.md` 互为镜像）

> 🔴 **2026-10-15 补裁（§89，D-31–D-34）**：下面第 1、2、4、5 项已闭合。第 3 项 S7b 阶段 B 仍待裁。原文保留。

1. **`§3 #8` 的 `O3` 5 点 + `WIRE-014`**：已复验，**待裁**。
2. **RFC-0021 `Q2`（重放保护）**：**未明示**，待确认（其余 7 问已裁）。
3. **S7b 阶段 B**：待审 `reports/S7b-A.md` 并批准方案。
4. **文档旧名批**（C1/C2 followup，不影响产物）。
5. **once 的代价**：闭集漂移不回流 ⇒ 是否加版本戳 / `--force-skill`。

### 88.7 本轮沉淀的纪律

- 🔴 **两个会话改同一文件时的合入方法**：`ff` 被拒不等于无法合入 —— 解法是**保存对方工作副内容 → `git merge-file` 三方合并 → 逐字核对结果**（`git diff --stat` 与合入前逐字相同 + 0 冲突标记 + 双方改动都在）。⛔ **不得** `stash` / `git checkout --` 直接处置对方未提交的工作；备份必须先落到 `/tmp`。
- 🔴 **汇总「待决清单」必须以 §3 表逐行状态列为准**，⛔ 不以「上一版清单」为输入（实测：R63 索引 12 项漏列 §3 #5/#8，第三次核对才发现）。
- 🔴 **「once」类语义必须给可观测定义**：判据不是「代码里有 `if exists 就跳过`」，而是「**预先写入被篡改的文件 → 跑一遍 → 断言文件保持被篡改内容**」——能变红才算接活。

## 89. 补裁四项（2026-10-15）：Q2 · #8 · once 开关 · 文档旧名

owner 原话：「其余事项按照你的建议，写入到决策」。S7b 不在本批。本轮只记账，不改代码、不改 schema、不扫文档。

| 项 | 裁决 | 落点 |
|---|---|---|
| RFC-0021 Q2 | 接受「重试即重复累加」并推迟。开放 command 宿主前必须先有重放保护。本轮不实现 | **D-31**；`RFC-0021` §14 Q2 行 |
| §3 #8 `O3` 五点 + `WIRE-014` | 维持现状，不派批。接受测试为唯一消费者；不改 `agui-emit`；不重开 `link_days`；`WIRE-014` 继续 `Reserved`。下次改 `analytics.schema.json` 列属性时，删掉或标掉 `per` / `link_days` / `duration`，并加产出-声明一致性闸门 | **D-32** |
| once 的代价 | 不加版本戳，不加 `--force-skill`。闭集变了，删掉该 `SKILL.md` 再编译 | **D-33** |
| 文档旧名 | 不单开一批。碰到那些文件时再改 | **D-34** |

**仍待裁**：S7b 阶段 B（`reports/S7b-A.md`）。架构讨论未写入本条。
