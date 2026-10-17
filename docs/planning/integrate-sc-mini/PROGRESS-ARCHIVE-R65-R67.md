# PROGRESS 归档 —— 轮次日志（§90–§93）+ 第六次拆分前的活状态原文

> 本文件是 `PROGRESS.md` 的**第六次拆分产物**（2026-10-15）。
> `## 90.` 起到原文件结尾 **逐字搬入、零改写**。
> 附录是拆分前的 §0、§2.1–§2.2、§3 **逐字原文**（当时已混入大量已闭合项与过期现在时）。活文件改为当前断点。
>
> ⛔ **新会话不要读本文件**。当前断点在 `PROGRESS.md` §0–§3 与 §94。
>
> **寻址**：`PROGRESS.md §90`…`§93` ⇒ 本文件。`§94` 及以后仍在 `PROGRESS.md`。
> `§86–§89` ⇒ `PROGRESS-ARCHIVE-R61-R64.md`。`§67–§85` ⇒ `PROGRESS-ARCHIVE-R48-R60.md`。

---

## 90. R65 轮次（2026-10-15）：按 `AGENTS-02` 分级并行派发三批 + 第五次拆分

> 判级依据 `AGENTS-02-decision-model.md` §4（A 自决 / B 攒批 / C 升级）；**派发前 lead 逐项复验了写进 prompt 的路径与前提**（全部存在，见表）。

### 90.1 本轮三批（文件域构成划分，全部闭合）

| 批 | 级 | 文件域 | 结果 |
|---|---|---|---|
| `s6a-stage-a` | 文档（A·自决） | `theory/INTERACTION.md` · `docs/rfcs/RFC-0011-*.md` ＋ 新增 `reports/S6a-A.md` | ✅ **S6a 阶段 A 落地**（`+156/−17`），5 点齐全 |
| `v1-residue` | 代码（A·自决） | `cmd/scc/main.go` · `internal/tir/tir.go` · `internal/pass/naming.go` ＋ 新增 `reports/R65-v1-residue.md` | ✅ 活误导 3 处 + 死代码 4 符号收口 |
| `s7b-brief` | 文档（**C 级升级材料**） | 仅新增 `reports/DECISION-R65-s7b-stage-b.md` | ✅ lead 复跑 `decisionfmt` = **OK / exit 0**（36 行，七段有序） |

### 90.2 🔴 关键发现：S6a 阶段 A **从未开工**（本轮补上）

- lead 派发前实测：`theory/INTERACTION.md` 中 `advisory` / `PatternInteraction` / `三分` **全部零命中**（Grep 工具）；该文件最后改动 = 提交 `92e3cad`（远早于整合阶段）。
- ⇒ 任务书规定「**阶段 A 修订理论文档 → 写完停下等人审 → 获批后写代码**」，而 §86.8.4 的「S6a 部分交付（批次 1/2 · 阶段 A 未接通）」**未点明阶段 A 本身从未启动**。这正是「待派发表会腐化」的又一实例。
- 本轮已补 5 点：§2.3.1 三分法 · §2.3.2 规则绑定类 `binding: <BIR constraint>` · §2.3.3 场景化规则判据 + advisory 4 条限制 · §9.5 `layout` 与 `split-pane` 分工 · 术语隔离（`InteractionRule` → `PatternInteraction`，**仅文档术语**）。三类关系各带正/反例。
- 🔴 **S6a 批次 1（interact）仍不能派**：阶段 A 已由 **D-37** 接受；同条明示本轮不派批次。Q1/Q4 号位留到派批次 1 时再裁。
- ⚠️ **lead 复核了 agent 的「已改名」断言**：`git grep` 实测 `internal/pattern/interaction.go:27` 类型名已是 `PatternInteraction`，**唯一残留 `InteractionRule` 在 `:23` 的注释里**（自述 `Renamed from InteractionRule on 2026-10-03 per ADR-0001 §9 D-pres-8`）⇒ **断言成立**。

### 90.3 `v1-residue`：活误导 3 处 + 死代码 4 符号（lead 复核并**精修 1 处**）

- 已收口：`cmd/scc/main.go` 的 usage `[--pipeline v1|v2]` · flag 说明尾句 `or v1 (full compile + render)` · `internal/tir/tir.go:8` 的「packages coexist behind the --pipeline switch」。
- 死代码：`internal/pass/naming.go` 的 `ToSnake` / `Pluralize` / `ResourcePath` / `Ensure` **零消费**（Grep 工具二次确认）⇒ 删除；`TableName` / `FKName` **保留**（消费者 `internal/pass/normalize.go:35,40`、`relation.go:24,29,63`）。
  ⚠️ 判此项时 lead 首次用**裸 `grep`** 得到「6 个符号全零消费」= **假阴性**（toybox shim 不支持 `\b`）；改用 **Grep 工具** 才得到正确结论（2 活 4 死）。§4「工具陷阱」再次应验。
- 🔴 **lead 精修（1 处，纠正 agent 版本）**：agent 把「**曾经断言**」的记录**写进面向用户的 `--help` 输出**，却把**错误拼写 `[--pipeline v1|v2]` 留在 Usage 首行** ⇒ 用户 `scc --help` **首行仍读到「v1 可选」**，活误导**未被消除**。
  ⇒ 纠正为：Usage / Flags 文本**改成正确且简洁**（`[--pipeline v2]`；「`"v2"` is the only accepted value」），历史记录**移入解析该 flag 的 `case` 旁的 Go 注释**（`cmd/scc/main.go:60-69`）。既满足 §5.8「记录而非删除」，又不让记录污染 help 输出。
  ⚠️ **口径声明**：`cmd/scc` 的 help 文本**无测试闸门** ⇒ 此项记为「已修但无门控」。
- **契约未被触碰**：`compile.Run` 的拒绝行为未改；lead 实跑 `scc compile … --pipeline v1` ⇒ `exit 1` + `unknown pipeline "v1": only "v2" is supported since the v1 pipeline was removed`；`TestCompilePipelineFlag`（`internal/compile/compile_test.go:35`）**未改**。

### 90.4 门禁（**lead 本仓根实跑**，⛔ 非采信自报）

- `go build ./...` **exit 0**；`gofmt -l`（本批 3 个 Go 文件）**空**。
- 🔴 **全量 `go test -count=1 ./...`：rc=0 · 20 包 `ok` · 0 `FAIL`**（另有 7 包 `no test files`）。
- ⚠️ **口径更正（本轮踩到，已沉淀）**：`regress.sh test` **不带参数只跑「变更包」**（本轮只跑 3 包）⇒ §4 的「批量/机械改动验收**必须含全量** `go test ./...`」**不能靠无参 `regress.sh test` 满足**；全量须显式 `go test -count=1 ./...`（或 `regress.sh all`）。

### 90.5 第五次拆分：§86–§89 → `PROGRESS-ARCHIVE-R61-R64.md`

- 本文件 **710 → 472 行**；§86–§89（**238 行**）**逐字搬入**新建归档，零丢失**脚本断言 4/4 PASS**（拼接还原 · `## ` 标题划分 · 字节数守恒 · 起止锚点）。
- §6 轮次索引补 **86–89** 四行；新增 **§6.3** 指向该归档；头部「`§` 引用落点对照」与 `PROGRESS-ARCHIVE-R48-R60.md:13` 的指针**同步更新**。
- ⚠️ 本次拆分使 §0 行号整体 **+1**（短暂产生过度引用：`DECISION-R65-s7b-stage-b.md` 原引 `PROGRESS.md:34` ⇒ lead 已按第五次拆分后口径改为 `:35` 并标注版本锚点）。§12「验行号同时验版本」再次应验。

### 90.6 提交与工作区归属（⚠️ 本 worktree 有兄弟会话同时写入）

- 本线已提交：`c95673e`（§89 补裁落盘 —— D-30 RFC-0022 `accepted` · D-31..D-34）。
- 🔴 **一处记录冲突（lead 未自行裁定，已上报 owner）**：工作区中 `docs/rfcs/RFC-0007-i18n-localization.md` 被改成 `Status: accepted`（含 §11 的 D5/D6/D7 与 locale 拼写 `zh_CN`；文件 mtime **05:36**），但 **D-28（已提交于 HEAD `38990aa`）** 与 `PROGRESS.md` §0/§2.1 逐字记「**RFC-0007 维持 `draft`**（S6b-B 继续冻结）」。
  ⇒ 两者**不可兼容**，且**无任何 D-xx 记录该翻转** ⇒ lead **未提交**该项，已 `git restore --staged`（**改动保留在工作区**，未丢失），**待 owner 澄清**（D-35 候选）。
  ⚠️ 分辨依据：D-28 提交时间 `03:16` **晚于**该文件改写时间 `05:36`？→ **否**（D-28 早于它）⇒ 因此本条**不能**用「时间是甲方」判，只能请 owner 明示。**这正是「不可采信未记录前提」的实例。**
  🔴 **补充证据（本轮找到，使该冲突更深）**：**已提交**的轮次记忆 `.workbuddy/memory/2026-10-15.md:130` 把 **R63 期** owner 裁决记成「C2 放行 · **RFC-0007 → `accepted`** · RFC-0022 → `accepted` · …」，而**同一文件** R64 段（`:205`）记「**RFC-0007 维持 draft** · RFC-0022 维持 proposed」⇒ **仓库内部记录本身自相矛盾**（R63 记「已批」→ R64 记「维持」→ R64 之后文件被改成 `accepted`）。⛔ **任何一方都不是「唯一真相」** ⇒ 本条**只能由 owner 一句话澄清**（`accepted` 则须补 D-35 并解锁 S6b-B；`draft` 则须回退该工作区改动）。
> 🔴 **2026-10-15 已澄清（D-35）**：owner 裁定正文在 §11，status = `accepted`。上面三段原文保留。阶段 B 不派。`KERN-023` / `024` / `025` 号位 drift 仍未裁。

- 兄弟会话在途（⛔ 本线不代提）：`internal/conformance/targetlayer.go`（+30 SIGKILL/OOM）· `.workbuddy/memory/2026-10-14.md` · `AGENTS.md` · `AGENTS-03-engineering-discipline.md`（后两者已 staged，非本线产物）。

### 90.7 本轮之后的**剩余待决**（⛔ 与 §3 表互为镜像）

> 🔴 **2026-10-15 补裁（§91）**：第 1、3 项已闭合。原文保留。

1. 🔴 **S7b 阶段 B** —— 简报已备（`reports/DECISION-R65-s7b-stage-b.md`：推荐**方案 ①** + 硬前置 **H1** fail-closed / **H2** 编译期 schema bundle；D3 给 4 个选项含代价列）⇒ **待 owner 批准**。**默认路径 = 不启动阶段 B**（`reports/S7b-A.md`）。
2. 🔴 **S6a 阶段 A 报告**（`reports/S6a-A.md`）⇒ **待 owner 人审**；通过后方可派批次 1（interact）→ 2（layout）→ 3（blocks）。🔴 **已裁（D-37）**：接受正文，不派批次。Q1/Q4 本次不开新号。
3. 🔴 **RFC-0007 状态记录冲突**（§90.6）⇒ 待 owner 澄清。
4. ✅ **已裁，不重复提交**：`§3 #8`（D-32）· RFC-0021 Q2（D-31）· once 开关（D-33）· 文档旧名（D-34）。
5. ⛔ **T2 target 通用性审计 24 条**：owner 原裁「**先完成能完成的工作后再考虑**」；本轮已把「能完成的」推进到**只剩 owner 审阅**（S6a 阶段 A + S7b 阶段 B）⇒ **是否解冻请 owner 明示**。

## 91. 补裁两项（2026-10-15）：RFC-0007 §11 · S7b 阶段 B

owner 原话两条：「S7b 按照你的建议，写入决策」；「RFC-0007 ， 裁定在 docs/rfcs/RFC-0007-i18n-localization.md 的 §11」。本轮只记账，不改编译器、不写 PHP、不派实现批。

| 项 | 裁决 | 落点 |
|---|---|---|
| RFC-0007 | 推翻 D-28 的「维持 `draft`」。Status = `accepted`。规范正文是 §11，本条不另写。阶段 B 不派。`KERN-023` / `024` / `025` 号位 drift 仍未裁，本条不改号位 | **D-35**；索引 `docs/rfcs/README.md` |
| S7b 阶段 B | 窄版方案 ②：Go 编译器出 SQL，PHP 包执行。本阶段 MySQL，SQLite 只测，PostgreSQL 以后再考虑。行级条件走谓词孔，JSON 只做槽位清单。宿主只读 `analytics.projection.json`。第一片以验收面为完成线，未覆盖形状拒绝执行。不派实现批 | **D-36**；`reports/DECISION-R65-s7b-stage-b.md` 的方案 ① 推荐失效，提问原文保留 |

**仍待裁**：RFC-0007 §11.10 第 6 行的号位 drift。T2 审计 24 条是否解冻（§3 #21）。S6a 阶段 A 已由 D-37 接受；Q1/Q4 留到派批次 1 时再裁。

## 92. R66 轮次（2026-10-15）：裁决收口 + §3 镜像补齐 + D-36 路线可行性侦察

> 两项裁决的**落盘**由并行的兄弟会话完成（`DECISION-JOURNAL` **D-35** / **D-36** + §91）；本线只做**独立核实、镜像补齐与派发**。

### 92.1 本线收口动作

| # | 动作 | 结果 |
|---|---|---|
| 1 | 独立核实 D-35 的落盘 | ✅ `docs/rfcs/RFC-0007-i18n-localization.md:5` = `accepted`；§11.10 表 7 行与 D-35 逐条对应（`:483-489`，其中第 2 行写「本轮不派阶段 B」、第 6 行写「号位 drift 未裁」） |
| 2 | **§3 表补 3 行（19–21）** | S6a 阶段 A 待审 · `KERN-023/024/025` 号位 drift · T2 是否解冻 —— ⛔ 此前这三项只散落在 §0 / §2.1 / §91，**违反 §88.7「待决清单必须以 §3 表逐行状态列为准」** |
| 3 | §0 陈旧陈述修正 | 「`internal/pass/naming.go` 4 个孤儿符号**是否仍为孤儿未核**」→ **已核并已处置**（2 活 / 4 死；4 个已随 `4a570bd` 删除） |
| 4 | 按 D-36 自陈的核实项派**只读**批 | `r66-s7b-narrow-feasibility`（见 §92.2） |

### 92.2 派发：`r66-s7b-narrow-feasibility`（只读 · A·自决）

- **为什么必须做**：D-36 第 3 条自陈「**这条若做不到，再回来裁要不要改 `sra-laravel` 的公开接口**」⇒ 该假设是整条路线的**承重点**，属 D-36 明文邀请的核实项。
- **为什么不是「实现批」**：⛔ 只读、只新增 1 份报告；不改 PHP、不新增 `packages/analytics-laravel`、不改 `internal/analytics/**`、不改 `sra-laravel` 公开接口 ⇒ **与 D-36 第 6 条「本轮不派实现批」不冲突**。
- 交付：`reports/R66-s7b-narrow-feasibility.md`；**stage-0 出口** = 承重假设不可行即**停手上报**，⛔ 不自行决定改接口。

### 92.3 本轮**未派**清单（逐条给理由，⛔ 不是遗漏）

| 项 | 为什么未派 |
|---|---|
| **S6b 阶段 B**（i18n） | **D-35 第 3 条**逐字「**本轮不派 S6b 阶段 B**」 |
| **S7b 窄版方案 ② 实现批** | **D-36 第 6 条**逐字「**本轮不派实现批**」；D-36「落地」段另禁改 `internal/analytics/sqlgen.go` |
| `KERN-023` / `024` / `025` 号位 | **D-35 第 3 条**「本条不补裁，也不改 `code-mapping.md`」⇒ 属 owner 项（§3 #20） |
| S6a 批次 1 / 2 / 3 | 阶段 A 已由 **D-37** 接受；同条明示**本轮不派**。Q1/Q4 号位留到派批次 1 时再裁 |
| T2 审计 24 条 | owner 原裁「先完成能完成的工作后再考虑」⇒ 解冻须 owner 明示（§3 #21） |

⇒ **结论**：本轮之后，计划侧**无任何「不需要 owner 输入」的实现批可派**。§3 #19 已由 D-37 闭合（接受正文、不派批次）。仍开放的是 §3 #20 / #21，加上 D-37 留下的 Q1/Q4 号位。⛔ 不要再翻 §91 之前的清单重推。

### 92.4 工作区归属（⚠️ 同一 worktree 两个会话并行）

- 本轮提交同时**代提**了兄弟会话对 **D-35 / D-36** 的落盘（`DECISION-JOURNAL.md` · `PROGRESS.md` §91 与 §0/§2.1 镜像 · `docs/rfcs/README.md` · `docs/rfcs/RFC-0007-i18n-localization.md` · `reports/DECISION-R63-owner-packet.md` · `reports/DECISION-R65-s7b-stage-b.md`）—— 理由：这些改动记录的是 **owner 本人的裁决**，本线已逐条独立核实（§92.1 第 1 项），且与其同在的文件正是本线本轮必须改的镜像文件。
- ⚠️ **教训（本轮新增）**：同一 worktree 两会话并行时，`git status` 里的 `M` **无法区分归属**；判定办法 = 读 diff 内容并与**对话里 owner 的原话**对照（而不是与「上一版清单」对照）。

## 93. 补裁一项（2026-10-15）：S6a 阶段 A

owner 原话：「好的，采纳你的建议，写入决策」。本轮只记账，不改 Go，不改 `patterns/interaction/conditional-reveal.yaml`，不派批次。

| 项 | 裁决 | 落点 |
|---|---|---|
| S6a 阶段 A | 接受 `reports/S6a-A.md` 正文。Q2：批次 1 把 `condition` 改成 `binding`，Kind 用五个规则绑定类。Q3：纯呈现类不另起 effect 枚举。Q5：用已有 `PRES-048`。Q6：ADR 让路给 `PAT-VAL-021`，不单开回注。Q1/Q4：本次不开新号。不派批次 1/2/3 | **D-37**；`code-mapping.md` 的 `PRES-048` 说明改为 S6a 批次 1 |

**仍待裁**：§3 #20 号位 drift。§3 #21 T2 审计是否解冻。S6a 的 Q1/Q4 留到派批次 1 时再裁。


---

# 附录 A. 第六次拆分前的 §0 原文

## 0. 30 秒速览（新会话先读这个）

| 项 | 状态 |
|---|---|
| **默认管线** | ✅ **已是 v2**（`cmd/scc/main.go:33` `pipeline := compile.PipelineV2`；v2 不是可选路径） |
| **主线 = S3d 切换本体** | 🟢 owner 已裁「**先补 v2 前端投影载体，再删 v1**」；切片 A（`5f72249`）· B（`45cdc4e`）· C（`81bc088`）· **D（`ps:compose`，`b1e8c5c`）已落地** ⇒ 七能力皆已接通；余 **`interaction`/`overlay`**（预存 v2 缺口，v1 亦未落地） |
| **`ps:*` 剩余** | v2 侧 pending **3 → 2**（D 去 `ps:compose`）；**剩 `interaction`/`overlay`（预存 v2 缺口，v1 亦未落地）** |
| **S3d 删除动作** | ✅ **owner 已裁（2026-10-14）**：**不放行现在删** —— **v1 冻结（⛔ 不再投入完善/修改）**；**等「可以放心删除」的条件逐项闭合后再删**（判据清单 = `reports/R57-delete-readiness.md`）。⇒ 当前工作 = 逐项闭合拦路石（见 §79）。🔴 **删除清单以 `reports/R55-delete-prec.md` §B-1 为准**（`internal/pass` 只删 **8 文件**；⛔ `S3d-cutover-plan.md §3.1` 的 24 文件版**会破 v2**） |
| **最近成果（R53–R56）** | ✅ 切片 A/B/C/D 全落地（`5f72249`/`45cdc4e`/`81bc088`/`b1e8c5c`）· 门控补强 `3e4a046`（孤儿 golden 接入比较 ⇒ **GAP-011「被比较」半关** + `ps:blocks` 渲染轴）· `9530462`（emitter 第 5 条 fail-closed）· `6db2dcb`（runner 注释纠错）· **`R54`（`e17cf7b`）= 真实模板轴门控**（blocks/compose）· ✅ **`R55` 三批**：`f425a7f`（删 v1 前置复验）· `7be3a08`（`§3 #6` 降级）· `d2a4583`+`071afce`（真模板轴扩至 stats/breakdowns/derive/地址列）· ✅ **`R56`（`79c8bfa`）= v1/v2 功能平价对账**（20 断言点 **9 已补 / 11 仍 v1**；**GAP-011 载体半已闭合**；🔴 **GAP-014 更强：6 条 `generated_target` 今天就是空账**） |
| **在途 agent** | ✅ **`R65` 三批亦已闭合**（`s6a-stage-a` · `v1-residue` · `s7b-brief`，见 §90.1）· ✅ **`R65` 补裁落盘（§91，兄弟会话）**· ✅ **`R61`–`R64` 十一批均闭合**：`R61`/`R62` 见 §86.8.1；**`R63` 三批见 §87.1**（`r63-owner-packet` · `r63-s3-audit` · `r63-active-raiser-gate`）；**`R64` 四批见 §88**（C2 合入 · S7a-2b 收尾 · RFC-0021 落盘 · S7b-A 停审 · O3/WIRE-014 复验）。⚠️ `internal/conformance/targetlayer.go` 仍是**兄弟会话**在途（`M`，+30 行 SIGKILL/OOM 处理；**C2 合入时已三方合并、逐字保留**）；`AGENTS.md`、`AGENTS-03-engineering-discipline.md` 亦为兄弟会话产 ⇒ 本线不代提 |
| **待裁项** | 见 **§3** · **§89** · `reports/DECISION-R63-owner-packet.md`「R64 裁决落盘」表。历史清单在 **§86.8.6** · **§88.6**。**owner 于 2026-10-15 已对原 7 项逐项裁决**（**C2 放行** · RFC-0007 / RFC-0022 转 `accepted` · **RFC-0021 §13 八问**（决策材料 `10-11` 即备好，`c3efce4`）· S7a-2b 两策略（§8.2/§8.3）· GAP-008 归档 · 遗留 #3/#4/#5/#8/#16）⇒ **已全部落盘**：C2 已合入 · RFC-0007 **维持** · RFC-0022 ~~维持~~ → **2026-10-15 已 `accepted`（D-30），实现批未派** · RFC-0021 八问已裁（**Q2 已补裁：接受并推迟，D-31**）· S7a-2b 收尾 · GAP-008 归档 · #3/#4/#5/#6/#16 闭合 · **#8 已裁：维持现状、不派批（D-32）**。**已闭合**：#1 · #2 · #7 · #9 · #11 · #12 · #15 · #17 · #18 · **#6 降级「低」**（`R55`）· **#13 已转执行且闭合**（B 批 + C1 已合主线 + **GAP-008 已归档**）· **#3/#4/#5/#6/#16 已裁闭合**（2026-10-15）· **#10 已裁 doc-only 退休**。🔴 **仍未闭合（见 §93）**：**RFC-0007 §11.10 第 6 行 `KERN-023`/`024`/`025` 号位 drift 未裁** · **T2 审计 24 条是否解冻（§3 #21）** · **S6a Q1/Q4 号位（D-37：派批次 1 前再裁，本次不开号）**。同日已闭合：**S6a 阶段 A 人审（D-37，不派批次）** · **S7b 阶段 B 路线（D-36，不派实现批）** · **RFC-0007 = `accepted`（D-35，推翻 D-28）**。同日已闭合：**#8**（D-32）· RFC-0021 **Q2**（D-31）· 文档旧名（D-34，不单开批）· once 版本戳 / `--force-skill`（D-33，不加） |
| **⛔ 本期不排期** | **Target 通用性审计 T2 = 24 条**（阻塞 3：`A-F1`/`B-P-01`/`B-P-02`，**全在共享层 / v2，不随 S3d 消失**）—— owner 裁「先完成能完成的工作后再考虑」（`reports/R47-audit-tagging.md`） |

🔴 **2026-10-15 更正（R63 复核 · 读本表时必读）**：本表的 **「S3d 删除动作」行** 与 **下方「下一步动作」段** 含 **R57 期的现在时措辞**，已与仓库不符 ——
`5a6c19b`（**2026-10-14 22:25**，S3d B 批 `delete v1 pipeline`，368 文件 / **−38233** 行）**已执行 v1 管线删除**，且是 HEAD 祖先。
实测 **GONE**：`templates/{vue,laravel,laravel-cap,vue-cap}`、`internal/render/pipeline`、`internal/tir2`、`internal/pass` 的 8 个 v1 文件（= `reports/R55-delete-prec.md` §B-1 清单）。
⇒ 见到「**不放行现在删**」「⛔ 闭合前不动删除」时，须知其为**删除执行之前的中间裁决**（原文按 §5 S2 保留，不作为当前指令）。
**残留（已核并已处置 —— §92.1）**：`internal/pass/naming.go` 曾有 4 个孤儿符号（`5a6c19b` **未触及**该文件，最后改动 = `f34dd92`）—— 本线用 **Grep 工具**核实为「**2 活 / 4 死**」（`TableName`/`FKName` 被 `internal/pass/normalize.go:35,40`、`relation.go:24,29,63` 消费；`ToSnake`/`Pluralize`/`ResourcePath`/`Ensure` 零消费），4 个死符号已随 **`4a570bd`** 删除。`internal/pass` **包仍在**（v2 复用 `BuildInputContract`/`RelationPass`/`ExpandPass`/`NormalizePass`）。详见 §87.3。

**下一步动作**（owner 裁后 · `R57`）：**v1 冻结** ⇒ 主线 = **逐项闭合「可以放心删除」的条件**，⛔ 闭合前不动删除。本轮已派两批：`r57-neg-v2-probe`（🔴 **关键实验**：切片 A–D 之后 v2 已读 `presentation.yaml`（`compile.go:303/314/355`）⇒ `runner.go:912` 那 **10 个负例在 v2 下是否仍变红** —— 若仍红，则 11 个钉在 v1 的断言点可**安全切换**，这是最大的不确定性）+ `r57-delete-readiness`（§78.4 三项判定审计 · GAP-014 四方案代价表 · **「放心删除」完整判据清单** · `internal/pass` 18 共享文件的 v1 孤儿复核）。仍待 owner 明示：① `crm-gin` T2 空洞（`gap.md:552`）② **`GAP-014` 的 6 条 `generated_target` 处置（§3 #15）** ③ `ps:interaction`/`ps:overlay` 是否纳入前置 ④ `baselines/` 是否随删。
🔴 **`R56` 新增放行前置**（§78.4）：`skipped = 0` 是**必要非充分**条件（既不 `recordPass` 也不 `recordSkip` 的检查对指标贡献 0）⇒ 须同时核 ① `skipped=0` ② **每一项都能找到 `recordPass` 的 `文件:行号`** ③ 该比较点**确实断言了它声称断言的属性**。
🔴 **`R56` 对 owner 提问的回答**（§78.7）：「v1 特性是否被 v2 涵盖」分三层——① 结构/管线层 **是**；② 能力层 **大部分是但非全部**（未涵盖：gin T2 · `ps:interaction`/`ps:overlay`（**v1 亦未落地**）· `render/pipeline` 与 `templates` 词条面**未逐条比对** + 已知 1 条反例 migration 索引 · `baselines/` 零消费者）；③ 验证层 **不是**（20 断言点 **11 仍走 v1**；6 条 `generated_target` 今天就是空账）。
🔴 **「A→B→C」定义已定**（§77.1 Q3）：A=翻默认（**已完成**）· B=删 v1（**单批**）· C=改名（单批）。⇒ **「⛔ 不得一次删完」的原意 = 不得把「翻默认+删代码+改名」合成一批**（`PROGRESS-ARCHIVE-R1-R5.md:1004` §16.2 原文），⛔ **不是把 D1–D4 拆三批**（旧表述已纠）。
🔴 **golden 重生成入口已由「四类」变「三类」**（§74.7）：`S3A3_REGEN_V2IR`（7 样本）· `R9B1_REGEN_V2CONF`（3）· `R17_REGEN_PS_NARROW`（1）—— ⛔ 已无孤儿 golden。

⚠️ **工作区纪律**：本 worktree **有兄弟会话同时写入** ⇒ 提交必须**路径限定**，⛔ 不用 `git add -A`、⛔ 不用 `--amend`。

---



---

# 附录 B. 第六次拆分前的 §2.1–§2.2 原文

## 2. 全局状态

### 2.1 任务表（22 个正式任务）

| 状态 | 任务 |
|---|---|
| ✅ 已交付（16） | S0-worktree、S0-adr、T0、S1、S2a、S2b、S3-0、S3a（全批次）、S3b（四套 target）、S3c、T12a、T12b、S4（A+B）、S5（A+B）、S5b（A+B-1..B-6）、S7c |
| 🔄 部分交付（5） | **S6a**（阶段 A 已接受，D-37；批次 1/2/3 未派。Q1/Q4 号位留到派批次 1 时再裁。`filter-bar`/`related-list` 未接通 —— 见 §86.8.4）· **S6b**（A ✅ / B 未派：RFC-0007 已 `accepted`，裁定在 §11，D-35）· **S6c**（~~RFC 已写完待审~~ → 2026-10-15 RFC-0022 已 `accepted`，实现批未派，D-30）· **S7a**（1/2a/切片 1 ✅ / 余项待裁）· **S3d**（B 批 + C1 ✅ / **C2 待放行**） |
| ✅ 后续批次 | 第 6 例架构违规修复（`f54b8fd`/`589f17a`）· T2 target 过滤机制（`6786858`/`0b939c7`）· S7a-1 全交付（`db1d818`）· GAP-006 全闭合 · `code-drift`/`s7a-2a` 落地（`43e1ed7`/`64cefac`/`db6f294`） |
| ⏳ 待派发（余量已很小） | ⚠️ **「migration 关键词索引」已于 `ceed555`（R25 批 `r25-migidx`）闭合 ⇒ 从本表移除**（`R58` 复核三证：① `git show HEAD:internal/lower/fields.go` 第 **81** 行有 `out.Indexes = append(out.Indexes, tir2.Index{Columns: []string{columnFor(f)}})` 生产者；② `reports/R25-migration-index.md` §三逐条归因 + §7.3 记「6 样例 40 表 0 不一致」；③ 报告 §八 文件清单 = `internal/lower/fields.go` + 10 golden）。⛔ 旧引用 `reports/S3b-laravel-cap.md:35` / `README.md:127` 的表述**已过期**。⚠️ 该报告 **§9 遗留一个从未登记**的 owner 待裁项（v2 模板是否补 `unique` 分支与索引名后缀）⇒ 已登记为 **§3 #16** · **v1 两模板「edit-only 组件缺失」同型缺陷**（legacy 线 + **v1 已冻结** ⇒ ⛔ 不派）· **gin `reset` inode 缺陷**（需 target 声明层决策；gin T2 `scenarios:false` ⇒ 修好也无可测效果，优先级降） |
| 🔒 阻塞在 owner | **S6b-B**（设计已批准，D-35；§11.10 写明本轮不派；`KERN-023`/`024`/`025` 号位 drift 未裁）· ~~**S6c**（`RFC-0022` 已 `proposed`，自述「待 owner 审阅」）~~ 🔴 **已推翻（D-30，2026-10-15）**：RFC-0022 已 `accepted`，审阅阻塞解除；实现批未派 · **S7a-2b**（余 `SKILL.md` once 策略 + catalog 字段表语义 ⇒ 已落 `OPEN-QUESTIONS.md` §8.2/§8.3）· **S7b**（路线已裁，D-36；实现批未派） |
| ⛔ owner 已裁不排期 | T2 target 通用性审计 24 条（见 §0 末行） |

### 2.2 当前断点（一句话）

**S3d 前置切片 A/B/C 已落地，v2 侧 `ps:*` pending 4→3** ⇒ 下一步 **切片 D = `ps:compose`**（⚠️ 唯一触 `wire.go`，**开工前必须先裁形态**——`recon-compose` 在途出证据）；**逐批串行**，⛔ 不得并行改 `tir2`。



---

# 附录 C. 第六次拆分前的 §3 原文

## 3. ⏳ 待 owner 裁决（**只列未闭合**；已闭合项见 §6 轮次索引）

> 判下一步时**只看本节**。新增待裁项一律追加在此，不再散落各轮次节。
> ⚠️ **本轮（`R61`）的合并裁决清单见 §86.8.6**。⛔ 本节 **#13 的「闭合前不动删除」已部分过时**：B 批（删 v1，`5a6c19b`）与 C1 改名（`a589e9d` + `fc6c2d3`）**均已合入主线**，余 **C2**（改名第二部分）**待放行**（已降 **B·攒批**）。

| # | 事项 | 性质 | 优先级 | 出处 |
|---|---|---|---|---|
| 1 | ✅ **已裁「补」**（在途批 `emitter-rule5`）：`cmd/agui-emit` 补第 5 条 fail-closed 规则（拦「非孪生带**合法** `compare_of`」），与产出端规则⑤ 对齐 | 已裁 | — | §72.4 #2 · §73.5 #5 |
| 2 | ✅ **已裁「接入一条比较」**（在途批 `gate-x6-render` 交付 1）。⚠️ 派工单点名的 `conformance/extensions/presentation.x6/expected/frontend.ir.v2.yaml` **不存在**；真孤儿 = `internal/compile/testdata/v2ir/conformance-presentation-x6/`（三产物俱全、无消费者） | 已裁 | — | §71.4 · §73.4 |
| 3 | **`PRES-040` 接线**（`order`/`limit` 族裸 error）：需 `Reserved→Active` 翻转（`analysis_codes_test.go:154` 强制）+ `sqlgen.go:1051` 子支**无对应码** ⇒ 并入即半截修。🔴 **已裁（owner 2026-10-15）：不接线** ⇒ 本条**闭合**（`order`/`limit` 族裸 error 作为**已知残留**保留，⛔ 不为此新开码位） | 跨域决策 | 中 | §66.4 #3 / §68.4 #2 |
| 4 | **值层闸门覆盖面**：① 只跑 **sqlite** 方言，`mysql` 未执行；② `sqlite3` 缺失环境 ⇒ **skip**（Reason 可见）—— 请裁「**skip vs fail**」🔴 **已裁（owner 2026-10-15）：维持 skip（Reason 可见）** ⇒ 本条**闭合**；残留口径（只跑 sqlite、`mysql` 未执行）继续在 §3.1 声明 | 口径裁决 | 中 | §65.5 #4/#5 |
| 5 | **`compare` 的 `previous` day/week 分支**无语料无单测 | 语料补充（⚠️ 会拖拽 §65.4 的 e2e 链）🔴 **已裁（owner 2026-10-15）：不补** ⇒ 本条**闭合**；该分支继续**无判别轴**（已知未覆盖） | 低 | §65.5 #3 |
| 6 | ⚠️ **已降级（`R55` `7be3a08` 取证）**：原述「v2 严于 v1」**过强** —— ① 分歧**只限 form 字段**（compose 两轨同基准，`spec_v2.go:79`）；② 该形态**零真实语料**（3 个已提交 PS + 全部内联 PS，命中 0）；③ 🔴 该形态在 **v1 完整 CLI 同样 `exit=1`**（渲染报 `field_init.` 空类型）⇒ **不存在「v1 端到端交付、v2 拒绝」的输入**；v1 的「通过」仅止于 `presentation.Project` 单点（`spec.go:466` 注入零值）。仍请 owner 确认**维持 v2 fail-closed**（lead 倾向维持；fail-closed 代价 = 0）🔴 **已裁（owner 2026-10-15）：维持 v2 fail-closed** ⇒ 本条**闭合** | 语义决策（已量化） | **低**（原「中」） | §70.5 #1 · §77.2 |
| 7 | ✅ **已裁并闭合**：形态 = 「**DP 输出 compose 所需要的列，前端进行组合装配**」（= 侦察形态 ① 的语义；⛔ 装配在前端、不预先烤成 target 语言字符串）。侦察另发现**第二阻塞点**：`templates/vue.v2/target.v2.yaml` 的 `language.types` 无 `compose` 词条 ⇒ `render/v2` 的 `TypeOf("compose")` 构建期失败（`vue-cap.v2` 是否同缺**未核**） | 形态已裁（~~施工单待派~~ 🔴 **已过期**：施工单已由**切片 D**落地，见 `b1e8c5c`——该提交给 `templates/vue.v2/target.v2.yaml` 与 `templates/vue-cap.v2/target.v2.yaml` 各补 `compose: string` 词条，即本条所述「第二阻塞点」） | 高 | §69.5 / §71.7 / §74.4 / §74.5 |
| 8 | **`O3` schema 漂移 5 点** · `WIRE-014` · ~~`SKILL.md` once 策略~~ 🔴 **已裁（owner 2026-10-15，D-32）：维持现状、不派批**。点 4 的收口方式已预决（下次改 schema 时删或标掉 `per` / `link_days` / `duration` 并加一致性闸门），本轮不执行 | 已裁 | 低 | `reports/R36-O3-consumer-design.md` §6 · D-32 · §89 |
| 8a | 🆕 **`SKILL.md` once 策略**：✅ **已裁并收尾**（owner 裁 once + 字段表不内联；`86dbe01`，SKILL.md 已入 `analytics.x6` artifact 集，比较点 `analytics_artifacts.go:135-136`）⇒ **闭合**。残留：once ⇒ 闭集漂移**不回流**已播种文件。🔴 **已裁（D-33）：不加版本戳、不加 `--force-skill`**；闭集变了就删掉该文件再编译 | 已闭合 | — | §88.2 · §89 |
| 8b | 🔴 **`O3` 5 点 + `WIRE-014`**：**已复验（R64，2026-10-15）** —— **5 点 + `WIRE-014` 今日全部仍 open**；逐点证据 / 影响面 / 可否上门控见 `reports/R64-o3-wire014-reverify.md`。其中仅 **#4 可上门控**（R36 §6.4 提议的「产出-声明一致性」闸门，今日缺）；**`WIRE-014` 定性 = 诊断码翻 Active 的语义变更（⛔ 非「漂移」）**，已被 §87 新增的 `Active⇒有 raiser` 闸门覆盖。🔴 **已裁（D-32，2026-10-15）：维持现状、不派批**。`WIRE-014` 继续 `Reserved`；不改 `agui-emit`；不重开 `link_days`。点 4 收口方式预决，碰到 schema 时再执行 | 已裁 | 低 | §88.4 · §89 |
| 9 | ✅ **已裁并闭合**（owner 裁「派小批纠错」；由 **lead 亲自改**，门控批式：`6db2dcb`）：`internal/conformance/runner.go` 的 `x6.frontend_projection` 理由注释已改写——载体缺口已闭合，留在 v1 现为「**与哪个 golden 比较**」的~~未决选择~~ 🔴 **已过期（2026-10-15 核查）**：该「与哪个 golden 比较」取舍已由 `#12`（`r60-b` `765de7a`）裁定——`x6.frontend_projection` 改用 v2 frontend golden（**GAP-011 已闭合**；`GAP-011` / §74.8）；另 v1 侧已随 `5a6c19b`（S3d B 批）删除，`compile.LowerOnly` 不再存在。历史理由原文保留备查，并补一句防误读（v1 侧 `compile.LowerOnly` 走 v1 pass 路径，同样不跑 `wire.Wire`） | 已闭合 | — | §73.5 #1 · §74.8 |
| 10 | ✅ **已裁并闭合**（`3e4a046`）：`ps:blocks` 的**视图模型轴**已上门控（`TestRenderFrontendBlocksRenderPanel`）。原缺口 = lead 自设计突变（`context_frontend.go:780` 的 `if len(p.Blocks) > 0` → `if false && …`）下 20 包全绿而产物丢失全部 blocks 面板 | 已闭合 | — | §73.3 / §74.2 |
| 11 | ✅ **已裁「补」且已闭合**（`R54` `e17cf7b`）：新增 `TestRenderRealTemplateBlocksPanel` / `TestRenderRealTemplateComposeColumnCell`，**渲染穿过真实 `templates/vue.v2` / `vue-cap.v2`** 并断言真实模板产物（`ps:blocks`→`<t-collapse-panel header="基本信息">`；`ps:compose`→`=> h('span', …)`）。lead 独立复核（**换口径**突变）确认「真模板突变 ⇒ 仅新 gate 红、全仓仅 `internal/render/v2` FAIL」+ 四模板 sha256 还原 + 20 包绿。⚠️ **边界**：仅 blocks/compose 两分支；真模板其余分支（stats/breakdowns/derive/地址列 `cell:`）**仍无门控** | 已闭合 | — | §75.3 · §76 |
| 12 | 🆕 ⚠️ **`GAP-011` 只关了一半**：已关「孤儿 golden 被比较」；**仍 open** = `x6.frontend_projection` 是否从 v1 `compile.LowerOnly` 迁到 v2 frontend golden（`runner.go:738-754` 的语义取舍）。**`R58-A` 已把代价量化**（`reports/R58-a-gap014-gap011.md` §4）：v1 frontend golden 的 `source:` 块 **12 个**（`element:` 亦 12、`document:` 0）；切 v2 的**唯一可量化代价 = 逐元素 provenance 轴**（v2 IR 设计上「spelling-free」⇒ 等价物 **0**；其中 `:34` 是**唯一**记录「identity 列源自 `presentation.yaml` 而非 BIR」的溯源点）。**未发现任何「用户可见」且只有 v1 `source:` 轴能捕的缺陷**——漏掉的只是「值逐字节相同、仅溯源指针不同」的**接线回归**（属可维护性/溯源，非功能性）。语义覆盖面（compose/emphasis/label/form-order/blocks）在 v2 golden **全部可检出**（M1–M4 实测）⇒ **切换零语义损失**。✅ **已闭合（`r60-b` `765de7a`；runner.go:738-764 复用 `backendSample.compare("frontend.ir.v2.yaml")`；独立重跑 `conformance presentation.x6` 仍 77/0 skipped）** | 遗留口径声明 | 中 | §74.8 · §82.2 · §83 |
| 13 | ✅ **已裁（2026-10-14）⇒ 转执行路线**：owner 裁 —— **不放行现在删**；**v1 冻结**（⛔ 不再投入完善/修改）；**等「可以放心删除」的条件逐项闭合后再删**。**`R57` 已把拦路石量化**（判据总表见 **§80.4**）：**v1 侧删除结构已就绪**（R55 探针证），拦路石在「**v2 侧要补的 4 项**」＝ GAP-014 的 6 条（**5 可补 / 1 卡 GAP-012**）· GAP-013 的 10 条（**7 可原样切 v2，3 需处置**）· GAP-011 的 golden 取舍（**实验证可切且承重**）· GAP-008 gin T2 ⇒ **合计 3 项 owner 裁决 + 3 项可派发工程量**，另缺 `targets.x6` 今日实跑证据。⛔ 闭合前不动删除；删除清单以 `R55 §B-1` **8 文件版**为准 + `internal/pass/naming.go` 的 4 个孤儿符号 🔴 **已过期（2026-10-15 核查）**：①「**3 项可派发工程量**」已 **0 剩余**——GAP-014 6 条已闭合（`#17` `r60-a` `93e1694`）· GAP-013 10 条已闭合（`R59` `c123eb0`）· GAP-011 golden 取舍已闭合（`#12` `r60-b` `765de7a`）；②「**⛔ 闭合前不动删除**」已被推翻——v1 管线**已于 `5a6c19b`（S3d B 批）删除并合入主线**；仍 open 者仅 **GAP-008 gin T2**（hollow，§86.7，登记不阻断）。🔴 **已归档（owner 2026-10-15）**：`gap.md:553` 登记「已知缺口、不阻断删除」⇒ 本条**闭合** | 已裁（转执行） | **高** | §80.4 · §79 · §77.1 |
| 14 | 🆕 **B 批两处引用点取舍**：① `internal/conformance/{negativepatch.go,traceability_test.go}`（v1 夹具）**随 v1 删** 还是 **迁移为 v2 断言**（R48 §5.1 的「迁移后语义等价」**未验证**）；② `runner.go:757/912` 的 `compile.LowerOnly` 调用重指向或移除 —— ⚠️ **与 `GAP-011`（#12）的 `x6.frontend_projection` 取舍是同一问题**。`R56` 补充：① 10 个 `x6.negative.*` 删 v1 后**变红**（正确信号，⛔ 不得改写成「断言 v2 不报错」）；② `runner.go:757` 留 v1 **不是载体缺口**（载体已由切片 A–D 闭合，§78.3），只是 **golden 取舍未决** 🔴 **已过期（2026-10-15 核查）**：本行两项取舍随 **S3d B 批（删 v1，`5a6c19b`）**落地而失效——① v1 夹具**未整文件删**：`negativepatch.go` 去 v1-only 形状断言、保留 v2 断言，`traceability_test.go` 仅删 v1 绑定用例（文件仍在）；② `runner.go` 的 `compile.LowerOnly` 调用**已随 `compile.go` 删除**（B 批移除 `LowerOnly`/`ProjectionOnly`/`PipelineV1`）。 | 跨域决策 | 中 | §77.1 §B-2 · §78.2 |
| 15 | 🔴 **`GAP-014` 的 6 条 `generated_target` 处置**（`conformance/extensions/presentation.x6/manifest.yaml:25/33/39/43/49/56`，均 `type: generated_target` + `status: pass`）：`R56` 实测**具名断言消费者从未存在**（`testTypeGeneratedTarget` 仅 `internal/conformance/negativepatch.go:25` 定义、全仓零使用；6 个 id 中 5 个在 `*.go` 零命中）⇒ **「账面全绿而闸门从未建过」**；`manifest.yaml:20-23` 注释声称「the runner asserts them against goldens it compiles itself」= **stale**（须一并修）。**`R57` 已量化四方案**：**① 补具名断言 = 5 条可补**（`compose_column`/`emphasis`/`form_order`/`form_groups`/`backend_crop`，对应语义**已在 v2 golden 内**，无新载体）；**`data_projection.derived` 不可直接补**（golden 是分叉的基线形状 ⇒ 硬指向会把「从未建过」升级为「**建错语义**」，比现状更坏；须先解 GAP-012）；**② 降级 `status` = 零影响**（`manifestTest.Status`（`negativepatch.go:45`）**全仓无读取点**）；**③ `excluded:` = 死 YAML**（无效）；**④ 只修注释**不闭合缺口。⚠️ 补 `recordPass` 会**移动 conformance 计数**（`runner.go:176-179` 记的「下游读成回归」忌讳）⇒ 请裁取舍 🔴 **已过期（2026-10-15 核查）**：本项已由 **`#17`** 闭合——`93e1694`（`r60-a`）删 6 条死条目 + 修 stale 注释，`#17` 已对「四方案」重排（方案①「补具名断言」实测证为**冗余**）；**本条保留为历史记录**。 | 语义决策 | **高** | §80.2 · §78.3 · `gap.md:870-918` |
| 16 | 🆕 **R25 报告 §9 的未登记待裁项**（`R58` 复核时发现）：**v2 的 `templates/laravel.v2/overlays/migration.php.jet` 是否补 `unique` 分支与索引名后缀，以「结构对齐」v1 模板？**R25 当时判断**不补**（`reports/R25-migration-index.md` §9 逐条理由：v1 的 `unique`/名字分支**无生产者**（`internal/pass/lower.go:361` 不设 `Unique`/`Name`）⇒ 是**休眠/不可达模板分支**，v1 可观测行为本就是「无名、非唯一索引」；且 `tir2.Index` 无 `Name`/`Unique` 字段，补模板分支须先扩 IR，扩出的字段**无生产者** ⇒ 死代码、无法用会变红的闸门钉死）。⚠️ 若要「结构对齐」⇒ 须先**定义 v1 从未实现的命名/唯一规则**（**新语义决策**，非对齐）。**v1 已冻结 ⇒ 本项只在 v2 侧，不违冻结**。请裁「维持不补 / 补结构」🔴 **已裁（owner 2026-10-15）：维持不补** ⇒ 本条**闭合** | 语义决策 | 低 | `reports/R25-migration-index.md:258-269` |
| 17 | 🔴 **`R58-A` 对 `#15` 的实测更正**（2026-10-14）：6 条 `generated_target` **本身确是死注册**（实测 conformance 报告共 `77 checks`，这 6 个 id **0 命中**；`negativepatch.go:236`/`:906` 只筛 `positive_patch`/`negative_patch`），**但它们声称的语义今天 6/6 全部被别的活闸门钉住，无一条「零承重」**（逐条突变实测见 `reports/R58-a-gap014-gap011.md` §2：`compose_column`/`form_order`/`form_groups` = **红/红** · `emphasis` = **绿/红**（红在 v2 子测试） · `data_projection.derived` = 经 `positive_patch.p3_l2_read_keys_and_view_modes` 红 · `backend_crop` = 纯 golden 漂移红/红）。⇒ **GAP-014 的真实形态 = 「同一语义被重复/错位登记在死条目上」，不是「闸门从未建过」**（与 §3.1 的担忧方向相反）⇒ **最小改动 = 删这 6 条死条目（或改写成指向活闸门的指针），不需新增任何断言**。✅ **已闭合（`r60-a` `93e1694`；manifest.yaml 删 6 条 `generated_target` 死条目 + 修 :18-23 stale 注释；独立复核确认无 live 条目残留、计数锚点 77/0 skipped 保持）**（`#15` 的四方案据此重排：方案①「补具名断言」已被实测证为**冗余**；若保留 `type: generated_target` 字段则必须给 `negativepatch.go` 加消费者 + `recordPass`，否则永远是「0 recordPass、0 skip」的绿而空条目） | 语义决策 | 中 | §82.1 · §83 |
| 18 | 🆕 **`ps:interaction` / `ps:overlay` 纳入「可放心删除 v1」前置**。🔴 `R59-b`（只读 scoping，`reports/R59-b-ps-interaction-overlay.md`）**已闭合**：两手段 0 命中 ⇒ **v1 与 v2 均无能力承载体**（v1 无 `Pending` 字段/无语法/`Project` 无分支；唯一存在形态 = `lower.go:258-261` append 进 `frontend.Pending` 序列化进 `pending[]`）。⇒ **列为删除前置是范畴错误**（删 v1 不失去任何 interaction/overlay 行为——它本就不存在）。**建议：不纳入删除前置**；owner 二选一：① **退休**这两条 pending（`lower.go:258-261` + 两测试正向名单 `v2_ir_test.go:144`/`v2_conformance_golden_test.go:185`，`tasks/S6a` 待办）② 或**保留**但只在文档登记为「v2 新增能力 backlog」（不阻塞删除，与 §3 C 类一致）。⛔ `ps:interaction` 真要落地 = 新建 PS 语法+Expand+tir2 载体+模板+golden，规模 L（S6a），会推远删除时点 ✅ **owner 终裁「doc-only 退休」（`r60-c` 枚举 blast radius = 11 golden > 5 触发 stage-0 门禁，停报未改代码；保留 `lower.go:258-261` append 行为 harmless，仅在文档登记为「v2 新增能力 backlog / 非真实能力」，不阻塞删除）** | 范围裁决（已取证） | 中 | §82.4b · §83 |
| 19 | ✅ **已裁（D-37，2026-10-15）：接受阶段 A 正文，本轮不派批次 1/2/3。** Q2：批次 1 把 `patterns/interaction/conditional-reveal.yaml` 的 `condition` 改成 `binding`，Kind 用正文五个规则绑定类。Q3：纯呈现类不另起 effect 枚举。Q5：用已有 `PRES-048`，「S7a 落地」过期。Q6：ADR 让路给 `PAT-VAL-021`，不单开回注。Q1/Q4：本次不开新号，派批次 1 前若仍无可复用号再裁 | 已裁 | — | D-37 · §93 · `reports/S6a-A.md` |
| 20 | 🆕 **`KERN-023` / `KERN-024` / `KERN-025` 号位 drift 处置**（转 `reserved` 或修正 §4.2 映射行）。🔴 **D-35 第 3 条明示「仍未裁；本条不补裁，也不改 `code-mapping.md`」** | 语义决策（C 级） | 中 | `RFC-0007` §11.10 第 6 行（`:488`）· D-35 · §91 |
| 21 | 🆕 **T2 target 通用性审计 24 条是否解冻** —— owner 原裁「先完成能完成的工作后再考虑」；本轮「能完成的」已推进到只剩审阅 | 排期（C 级） | 中 | §0 末行 · §90.7 第 5 项 · §91 |

### 3.1 🔴 已登记但**不阻塞**的缺口（引用时须连带声明，⛔ 不得视作已解决）

| 缺口 | 声明要点 |
|---|---|
| **`PRES-069` 闸门「正常输入不可达」** | 孪生由编译器**按构造**正确产出 ⇒ 它是**防御闸门**；端到端只在产出端被改坏时触发（§72.3 的 A′ 用突变证明） |
| **`ps:form-order` 传播到 DP 的 `wire.views[].input_fields` 顺序** | 仅**顺序**、集合不变 ⇒ **新不变量**，已由 x6 断言钉住，**DP 消费方须知情**（§70.5 #3） |
| ~~**`ps:emphasis` 只有一条判别轴**~~ 🔴 **已由 `R58-A` 实测更正（2026-10-14）—— 原述已过时** | 原述「承重突变时 `TestV2IRGolden` **不红**（`examples/` 的 PS 无**普通列** emphasis；`crm` 那条挂在 **compose** 列）⇒ 只有 `ps-narrow` golden 钉住它」**不再成立**：`3e4a046`（R53）已把 `conformance-presentation-x6` 登记进 `TestV2IRGolden` 的样本表（`internal/compile/v2_ir_test.go:73`），而该夹具 `conformance/extensions/presentation.x6/input/presentation.yaml:20-22` **有普通列** `name` 的 `emphasis: secondary` ⇒ 实测（突变 M2：禁 `internal/presentation/spec_v2.go:151` 的 v2 普通列 emphasis）`TestV2IRGolden/conformance-presentation-x6` **红**。⇒ 判别轴今日 **≥3 条**（`examples/crm` 的 compose 列 + x6 的普通列 + v1 golden `runner.go:761`）。**教训**：本条是「判别轴会随语料登记而增加」的实例 —— 引用任何「只有 N 条轴」时须写明**核对提交** |
| **值层闸门「绿 ≠ 在管这件事」** | 基线平移的判别面见 §65.5 #2（已由 `R48-C` 补第二轴）；固定窗口是**有意设计**（`value_gate_test.go:82-84`） |
| **`twin_links.go` 给 `internal/analytics` 引入了 `internal/trace`** | 同包既有诊断经 `pres` 构造**不设 `Source`** ⇒ 风格分歧（§72.4 #3） |
| ~~**`TestActiveAnalysisCodesHaveARaisingSite` 名实不符**~~ ✅ **已闭合（`R63` `0dcc596`，2026-10-15）** | 原述保留：正文只校验「Reserved 码无 raiser」，**不校验**「Active 码有 raiser」⇒ 建议另开小批改名或补断言（§72.4 #4）。**闭合方式**＝补断言 + 正名：新增 `TestActiveAnalysisCodesHaveARaisingSite`，对每个 `StatusActive` 分析码断言存在**非「注册表行 / 本测试文件」**的 raiser 站点（复用既有 `scanCodeLiterals`，未另建扫描器）；旧函数（body 只查 Reserved）正名为 `TestReservedAnalysisCodesHaveNoRaisingSite`；`internal/diagnostic/codes.go` 逐字引用旧名的注释同步更新。突变承重：把无 raiser 的 `PRES-040` 临时翻成 `StatusActive` ⇒ 只有新断言变红、旧函数仍 PASS。⚠️ **强度上限**（批自陈，已采信）：扫描器含其它包的 `_test.go` ⇒ 仅排除「编号**从未被接线**」，**不证明**「存在非测试的生产调用点」（`reports/R63-active-raiser-gate.md`） |

---

