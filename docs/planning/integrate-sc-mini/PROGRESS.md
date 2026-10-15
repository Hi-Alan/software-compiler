# 整合计划执行进度与交接（新会话从这里恢复）

> 用途：每轮派发后更新本文件，使新会话无需重读全部报告即可继续。
> 权威索引仍是 `README.md`；本文件只记**当前断点、在途 agent、待裁决项、下一轮建议**。
> **最后更新：2026-10-14（主线到 §76；切片 A–D 全落地 + `R54` 真实模板轴门控已收口，下一步 v1 删除 D1–D4）**

> 🔴 **第三次拆分（2026-10-14 04:1x）：本文件 5094 → 682 行（482 KB → 64 KB）。内容零丢失、零改写，只搬家。**
>
> | 文件 | 覆盖 | 说明 |
> |---|---|---|
> | **本文件** | §0–§5（状态 · 纪律）· §6 轮次索引 · **§67–§72（R48–R52）原文** | 当前断点的**全部**上下文都在这里 |
> | `PROGRESS-ARCHIVE-R20-R47.md` | **轮次日志 §6–§66（R20–R47）** | 章节号**原样保留**；另含原 §6/§7（R16–R19 压缩摘要 + 历史节索引） |
> | `PROGRESS-ARCHIVE-R6-R17.md` | §6–§41（R6–R17 完整叙事） | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R1-R5.md` | R1–R5 | 章节号原样保留 |
>
> ⚠️ **`§` 引用落点对照（外部文档写「`PROGRESS.md §26.6`」时据此定位）**：
> **§0–§5** ⇒ 本文件；**§6–§66** ⇒ `PROGRESS-ARCHIVE-R20-R47.md`；**§16.x / §19** 等 R6–R17 语境 ⇒ `PROGRESS-ARCHIVE-R6-R17.md`；**§67–§72** ⇒ 本文件。
> ⚠️ **编号冲突（历史遗留，非本次引入）**：轮次日志的 `## 6.`…`## 66.` 与 `PROGRESS-ARCHIVE-R6-R17.md` 的 `## 6.`…`## 41.` **是两套互不相干的编号** ⇒ 按**语境**判断落点。
> ⛔ **新会话不要读归档**。§6「轮次索引」已给每节一行结论；只有要查原始论证（行号 / 实验输出）时才按号去归档。

---

## 0. 30 秒速览（新会话先读这个）

| 项 | 状态 |
|---|---|
| **默认管线** | ✅ **已是 v2**（`cmd/scc/main.go:33` `pipeline := compile.PipelineV2`；v2 不是可选路径） |
| **主线 = S3d 切换本体** | 🟢 owner 已裁「**先补 v2 前端投影载体，再删 v1**」；切片 A（`5f72249`）· B（`45cdc4e`）· C（`81bc088`）· **D（`ps:compose`，`b1e8c5c`）已落地** ⇒ 七能力皆已接通；余 **`interaction`/`overlay`**（预存 v2 缺口，v1 亦未落地） |
| **`ps:*` 剩余** | v2 侧 pending **3 → 2**（D 去 `ps:compose`）；**剩 `interaction`/`overlay`（预存 v2 缺口，v1 亦未落地）** |
| **S3d 删除动作** | ✅ **owner 已裁（2026-10-14）**：**不放行现在删** —— **v1 冻结（⛔ 不再投入完善/修改）**；**等「可以放心删除」的条件逐项闭合后再删**（判据清单 = `reports/R57-delete-readiness.md`）。⇒ 当前工作 = 逐项闭合拦路石（见 §79）。🔴 **删除清单以 `reports/R55-delete-prec.md` §B-1 为准**（`internal/pass` 只删 **8 文件**；⛔ `S3d-cutover-plan.md §3.1` 的 24 文件版**会破 v2**） |
| **最近成果（R53–R56）** | ✅ 切片 A/B/C/D 全落地（`5f72249`/`45cdc4e`/`81bc088`/`b1e8c5c`）· 门控补强 `3e4a046`（孤儿 golden 接入比较 ⇒ **GAP-011「被比较」半关** + `ps:blocks` 渲染轴）· `9530462`（emitter 第 5 条 fail-closed）· `6db2dcb`（runner 注释纠错）· **`R54`（`e17cf7b`）= 真实模板轴门控**（blocks/compose）· ✅ **`R55` 三批**：`f425a7f`（删 v1 前置复验）· `7be3a08`（`§3 #6` 降级）· `d2a4583`+`071afce`（真模板轴扩至 stats/breakdowns/derive/地址列）· ✅ **`R56`（`79c8bfa`）= v1/v2 功能平价对账**（20 断言点 **9 已补 / 11 仍 v1**；**GAP-011 载体半已闭合**；🔴 **GAP-014 更强：6 条 `generated_target` 今天就是空账**） |
| **在途 agent** | ✅ **`R59` 两批均已闭合**：`r59-a3-gap013-impl`（施工，`c123eb0`，GAP-013 闭）· `r59-b2-ps-interaction-overlay`（只读 scoping，`6332428`）。⚠️ `internal/conformance/targetlayer.go` 仍是**兄弟会话**长期在途（`M`），非本线产物 |
| **待裁项** | 见 **§3**。**已闭合**：#1 · #2 · #7 · #9 · #11 · **#6 已降级为「低」**（`R55` 量化：零真实语料 + v1 端到端同样失败）。**新增**：#13 **B 批放行**（高）· #14 B 批两处引用点取舍（中）· **#15 `GAP-014` 的 6 条 `generated_target` 处置**（高，`R56` 新增） |
| **⛔ 本期不排期** | **Target 通用性审计 T2 = 24 条**（阻塞 3：`A-F1`/`B-P-01`/`B-P-02`，**全在共享层 / v2，不随 S3d 消失**）—— owner 裁「先完成能完成的工作后再考虑」（`reports/R47-audit-tagging.md`） |

**下一步动作**（owner 裁后 · `R57`）：**v1 冻结** ⇒ 主线 = **逐项闭合「可以放心删除」的条件**，⛔ 闭合前不动删除。本轮已派两批：`r57-neg-v2-probe`（🔴 **关键实验**：切片 A–D 之后 v2 已读 `presentation.yaml`（`compile.go:303/314/355`）⇒ `runner.go:912` 那 **10 个负例在 v2 下是否仍变红** —— 若仍红，则 11 个钉在 v1 的断言点可**安全切换**，这是最大的不确定性）+ `r57-delete-readiness`（§78.4 三项判定审计 · GAP-014 四方案代价表 · **「放心删除」完整判据清单** · `internal/pass` 18 共享文件的 v1 孤儿复核）。仍待 owner 明示：① `crm-gin` T2 空洞（`gap.md:552`）② **`GAP-014` 的 6 条 `generated_target` 处置（§3 #15）** ③ `ps:interaction`/`ps:overlay` 是否纳入前置 ④ `baselines/` 是否随删。
🔴 **`R56` 新增放行前置**（§78.4）：`skipped = 0` 是**必要非充分**条件（既不 `recordPass` 也不 `recordSkip` 的检查对指标贡献 0）⇒ 须同时核 ① `skipped=0` ② **每一项都能找到 `recordPass` 的 `文件:行号`** ③ 该比较点**确实断言了它声称断言的属性**。
🔴 **`R56` 对 owner 提问的回答**（§78.7）：「v1 特性是否被 v2 涵盖」分三层——① 结构/管线层 **是**；② 能力层 **大部分是但非全部**（未涵盖：gin T2 · `ps:interaction`/`ps:overlay`（**v1 亦未落地**）· `render/pipeline` 与 `templates` 词条面**未逐条比对** + 已知 1 条反例 migration 索引 · `baselines/` 零消费者）；③ 验证层 **不是**（20 断言点 **11 仍走 v1**；6 条 `generated_target` 今天就是空账）。
🔴 **「A→B→C」定义已定**（§77.1 Q3）：A=翻默认（**已完成**）· B=删 v1（**单批**）· C=改名（单批）。⇒ **「⛔ 不得一次删完」的原意 = 不得把「翻默认+删代码+改名」合成一批**（`PROGRESS-ARCHIVE-R1-R5.md:1004` §16.2 原文），⛔ **不是把 D1–D4 拆三批**（旧表述已纠）。
🔴 **golden 重生成入口已由「四类」变「三类」**（§74.7）：`S3A3_REGEN_V2IR`（7 样本）· `R9B1_REGEN_V2CONF`（3）· `R17_REGEN_PS_NARROW`（1）—— ⛔ 已无孤儿 golden。

⚠️ **工作区纪律**：本 worktree **有兄弟会话同时写入** ⇒ 提交必须**路径限定**，⛔ 不用 `git add -A`、⛔ 不用 `--amend`。

---

## 1. 新会话恢复指令（照做即可）

1. 读本文件 **§0 速览** + **§2 全局状态** + **§3 待 owner 裁决**。
2. 读 `README.md` §3 任务表 + §4 执行纪律（纪律为强制，不重复抄在本文件）。
3. 用 `git log --oneline -15` 与 `git status --short` 确认在途 agent 是否已落地提交。
4. 按 §3 的裁决状态决定：裁决未闭合 → 先向 owner 要裁决；已闭合 → 按 §0 末尾「下一步动作」派发。
5. 派发 prompt 用 `README.md` §6 模板 + 本文件 **§4 纪律速查** + **§5 十五条判据**（都是强制内容）。
6. ⛔ **不要读三个归档文件**，除非明确要查某批次的历史细节或某个具体行号的原始论证。
7. ⚠️ **派发前逐项复验「§2.3 待派发表」与 §3 待裁项**（该表已腐化过两次）。

---

## 2. 全局状态

### 2.1 任务表（22 个正式任务）

| 状态 | 任务 |
|---|---|
| ✅ 已交付 | S0-worktree、S0-adr、T0、S1、S2a、S2b、S3-0、S3a（全批次）、S3c、T12a、T12b、S4（A+B）、S5（A+B）、S5b-B（B-1..B-6）、S6a、S7c |
| ✅ 后续批次 | 第 6 例架构违规修复（`f54b8fd`/`589f17a`）· T2 target 过滤机制（`6786858`/`0b939c7`）· S7a-1 全交付（`db1d818`）· GAP-006 全闭合 · `code-drift`/`s7a-2a` 落地（`43e1ed7`/`64cefac`/`db6f294`） |
| ⏳ 待派发（余量已很小） | ⚠️ **「migration 关键词索引」已于 `ceed555`（R25 批 `r25-migidx`）闭合 ⇒ 从本表移除**（`R58` 复核三证：① `git show HEAD:internal/lower/fields.go` 第 **81** 行有 `out.Indexes = append(out.Indexes, tir2.Index{Columns: []string{columnFor(f)}})` 生产者；② `reports/R25-migration-index.md` §三逐条归因 + §7.3 记「6 样例 40 表 0 不一致」；③ 报告 §八 文件清单 = `internal/lower/fields.go` + 10 golden）。⛔ 旧引用 `reports/S3b-laravel-cap.md:35` / `README.md:127` 的表述**已过期**。⚠️ 该报告 **§9 遗留一个从未登记**的 owner 待裁项（v2 模板是否补 `unique` 分支与索引名后缀）⇒ 已登记为 **§3 #16** · **v1 两模板「edit-only 组件缺失」同型缺陷**（legacy 线 + **v1 已冻结** ⇒ ⛔ 不派）· **gin `reset` inode 缺陷**（需 target 声明层决策；gin T2 `scenarios:false` ⇒ 修好也无可测效果，优先级降） |
| 🔒 阻塞在 owner | **S6b-B**（i18n 阶段 B，须先批 S6b-A；`RFC-0007` 仍 `draft`）· **S6c**（仅写 RFC，写完停）· **S7a-2b / S7b**（`cmd/agui-emit` 其余部分 + `catalog.json` + `SKILL.md` once 策略） |
| ⛔ owner 已裁不排期 | T2 target 通用性审计 24 条（见 §0 末行） |

### 2.2 当前断点（一句话）

**S3d 前置切片 A/B/C 已落地，v2 侧 `ps:*` pending 4→3** ⇒ 下一步 **切片 D = `ps:compose`**（⚠️ 唯一触 `wire.go`，**开工前必须先裁形态**——`recon-compose` 在途出证据）；**逐批串行**，⛔ 不得并行改 `tir2`。

### 2.3 ⚠️「待派发表」会腐化 —— 每次开新批次前必须逐项复验

- 该表**已腐化过两次**：一次拦下 2 个幽灵项，R20 那轮又划掉 4 项。
- 教训：**agent 的「没采到 ⇒ 不下结论」比硬凑结论正确**；但 **lead 必须复验 agent 的「没采到」**，
  否则**已修好的项会永远挂在待派发表上**。
- 复验手段：**两种独立手段**（Grep 工具 + `/usr/bin/grep -E`）+ 读 committed 文件 + `git log`。
- ⛔ **被 `head` / `-m` 截断的检索输出不得作为否定性结论依据**（实测踩坑：把「截断」读成「零命中」）。

---

## 3. ⏳ 待 owner 裁决（**只列未闭合**；已闭合项见 §6 轮次索引）

> 判下一步时**只看本节**。新增待裁项一律追加在此，不再散落各轮次节。

| # | 事项 | 性质 | 优先级 | 出处 |
|---|---|---|---|---|
| 1 | ✅ **已裁「补」**（在途批 `emitter-rule5`）：`cmd/agui-emit` 补第 5 条 fail-closed 规则（拦「非孪生带**合法** `compare_of`」），与产出端规则⑤ 对齐 | 已裁 | — | §72.4 #2 · §73.5 #5 |
| 2 | ✅ **已裁「接入一条比较」**（在途批 `gate-x6-render` 交付 1）。⚠️ 派工单点名的 `conformance/extensions/presentation.x6/expected/frontend.ir.v2.yaml` **不存在**；真孤儿 = `internal/compile/testdata/v2ir/conformance-presentation-x6/`（三产物俱全、无消费者） | 已裁 | — | §71.4 · §73.4 |
| 3 | **`PRES-040` 接线**（`order`/`limit` 族裸 error）：需 `Reserved→Active` 翻转（`analysis_codes_test.go:154` 强制）+ `sqlgen.go:1051` 子支**无对应码** ⇒ 并入即半截修 | 跨域决策 | 中 | §66.4 #3 / §68.4 #2 |
| 4 | **值层闸门覆盖面**：① 只跑 **sqlite** 方言，`mysql` 未执行；② `sqlite3` 缺失环境 ⇒ **skip**（Reason 可见）—— 请裁「**skip vs fail**」 | 口径裁决 | 中 | §65.5 #4/#5 |
| 5 | **`compare` 的 `previous` day/week 分支**无语料无单测 | 语料补充（⚠️ 会拖拽 §65.4 的 e2e 链） | 低 | §65.5 #3 |
| 6 | ⚠️ **已降级（`R55` `7be3a08` 取证）**：原述「v2 严于 v1」**过强** —— ① 分歧**只限 form 字段**（compose 两轨同基准，`spec_v2.go:79`）；② 该形态**零真实语料**（3 个已提交 PS + 全部内联 PS，命中 0）；③ 🔴 该形态在 **v1 完整 CLI 同样 `exit=1`**（渲染报 `field_init.` 空类型）⇒ **不存在「v1 端到端交付、v2 拒绝」的输入**；v1 的「通过」仅止于 `presentation.Project` 单点（`spec.go:466` 注入零值）。仍请 owner 确认**维持 v2 fail-closed**（lead 倾向维持；fail-closed 代价 = 0） | 语义决策（已量化） | **低**（原「中」） | §70.5 #1 · §77.2 |
| 7 | ✅ **已裁并闭合**：形态 = 「**DP 输出 compose 所需要的列，前端进行组合装配**」（= 侦察形态 ① 的语义；⛔ 装配在前端、不预先烤成 target 语言字符串）。侦察另发现**第二阻塞点**：`templates/vue.v2/target.v2.yaml` 的 `language.types` 无 `compose` 词条 ⇒ `render/v2` 的 `TypeOf("compose")` 构建期失败（`vue-cap.v2` 是否同缺**未核**） | 形态已裁（施工单待派） | 高 | §69.5 / §71.7 / §74.4 / §74.5 |
| 8 | **`O3` schema 漂移 5 点** · `WIRE-014` · `SKILL.md` once 策略 | 遗留 | 低 | `reports/R36-*.md` §6 |
| 9 | ✅ **已裁并闭合**（owner 裁「派小批纠错」；由 **lead 亲自改**，门控批式：`6db2dcb`）：`internal/conformance/runner.go` 的 `x6.frontend_projection` 理由注释已改写——载体缺口已闭合，留在 v1 现为「**与哪个 golden 比较**」的未决选择（`GAP-011` / §74.8），历史理由原文保留备查，并补一句防误读（v1 侧 `compile.LowerOnly` 走 v1 pass 路径，同样不跑 `wire.Wire`） | 已闭合 | — | §73.5 #1 · §74.8 |
| 10 | ✅ **已裁并闭合**（`3e4a046`）：`ps:blocks` 的**视图模型轴**已上门控（`TestRenderFrontendBlocksRenderPanel`）。原缺口 = lead 自设计突变（`context_frontend.go:780` 的 `if len(p.Blocks) > 0` → `if false && …`）下 20 包全绿而产物丢失全部 blocks 面板 | 已闭合 | — | §73.3 / §74.2 |
| 11 | ✅ **已裁「补」且已闭合**（`R54` `e17cf7b`）：新增 `TestRenderRealTemplateBlocksPanel` / `TestRenderRealTemplateComposeColumnCell`，**渲染穿过真实 `templates/vue.v2` / `vue-cap.v2`** 并断言真实模板产物（`ps:blocks`→`<t-collapse-panel header="基本信息">`；`ps:compose`→`=> h('span', …)`）。lead 独立复核（**换口径**突变）确认「真模板突变 ⇒ 仅新 gate 红、全仓仅 `internal/render/v2` FAIL」+ 四模板 sha256 还原 + 20 包绿。⚠️ **边界**：仅 blocks/compose 两分支；真模板其余分支（stats/breakdowns/derive/地址列 `cell:`）**仍无门控** | 已闭合 | — | §75.3 · §76 |
| 12 | 🆕 ⚠️ **`GAP-011` 只关了一半**：已关「孤儿 golden 被比较」；**仍 open** = `x6.frontend_projection` 是否从 v1 `compile.LowerOnly` 迁到 v2 frontend golden（`runner.go:738-754` 的语义取舍）。**`R58-A` 已把代价量化**（`reports/R58-a-gap014-gap011.md` §4）：v1 frontend golden 的 `source:` 块 **12 个**（`element:` 亦 12、`document:` 0）；切 v2 的**唯一可量化代价 = 逐元素 provenance 轴**（v2 IR 设计上「spelling-free」⇒ 等价物 **0**；其中 `:34` 是**唯一**记录「identity 列源自 `presentation.yaml` 而非 BIR」的溯源点）。**未发现任何「用户可见」且只有 v1 `source:` 轴能捕的缺陷**——漏掉的只是「值逐字节相同、仅溯源指针不同」的**接线回归**（属可维护性/溯源，非功能性）。语义覆盖面（compose/emphasis/label/form-order/blocks）在 v2 golden **全部可检出**（M1–M4 实测）⇒ **切换零语义损失**。✅ **已闭合（`r60-b` `765de7a`；runner.go:738-764 复用 `backendSample.compare("frontend.ir.v2.yaml")`；独立重跑 `conformance presentation.x6` 仍 77/0 skipped）** | 遗留口径声明 | 中 | §74.8 · §82.2 · §83 |
| 13 | ✅ **已裁（2026-10-14）⇒ 转执行路线**：owner 裁 —— **不放行现在删**；**v1 冻结**（⛔ 不再投入完善/修改）；**等「可以放心删除」的条件逐项闭合后再删**。**`R57` 已把拦路石量化**（判据总表见 **§80.4**）：**v1 侧删除结构已就绪**（R55 探针证），拦路石在「**v2 侧要补的 4 项**」＝ GAP-014 的 6 条（**5 可补 / 1 卡 GAP-012**）· GAP-013 的 10 条（**7 可原样切 v2，3 需处置**）· GAP-011 的 golden 取舍（**实验证可切且承重**）· GAP-008 gin T2 ⇒ **合计 3 项 owner 裁决 + 3 项可派发工程量**，另缺 `targets.x6` 今日实跑证据。⛔ 闭合前不动删除；删除清单以 `R55 §B-1` **8 文件版**为准 + `internal/pass/naming.go` 的 4 个孤儿符号 | 已裁（转执行） | **高** | §80.4 · §79 · §77.1 |
| 14 | 🆕 **B 批两处引用点取舍**：① `internal/conformance/{negativepatch.go,traceability_test.go}`（v1 夹具）**随 v1 删** 还是 **迁移为 v2 断言**（R48 §5.1 的「迁移后语义等价」**未验证**）；② `runner.go:757/912` 的 `compile.LowerOnly` 调用重指向或移除 —— ⚠️ **与 `GAP-011`（#12）的 `x6.frontend_projection` 取舍是同一问题**。`R56` 补充：① 10 个 `x6.negative.*` 删 v1 后**变红**（正确信号，⛔ 不得改写成「断言 v2 不报错」）；② `runner.go:757` 留 v1 **不是载体缺口**（载体已由切片 A–D 闭合，§78.3），只是 **golden 取舍未决** | 跨域决策 | 中 | §77.1 §B-2 · §78.2 |
| 15 | 🔴 **`GAP-014` 的 6 条 `generated_target` 处置**（`conformance/extensions/presentation.x6/manifest.yaml:25/33/39/43/49/56`，均 `type: generated_target` + `status: pass`）：`R56` 实测**具名断言消费者从未存在**（`testTypeGeneratedTarget` 仅 `internal/conformance/negativepatch.go:25` 定义、全仓零使用；6 个 id 中 5 个在 `*.go` 零命中）⇒ **「账面全绿而闸门从未建过」**；`manifest.yaml:20-23` 注释声称「the runner asserts them against goldens it compiles itself」= **stale**（须一并修）。**`R57` 已量化四方案**：**① 补具名断言 = 5 条可补**（`compose_column`/`emphasis`/`form_order`/`form_groups`/`backend_crop`，对应语义**已在 v2 golden 内**，无新载体）；**`data_projection.derived` 不可直接补**（golden 是分叉的基线形状 ⇒ 硬指向会把「从未建过」升级为「**建错语义**」，比现状更坏；须先解 GAP-012）；**② 降级 `status` = 零影响**（`manifestTest.Status`（`negativepatch.go:45`）**全仓无读取点**）；**③ `excluded:` = 死 YAML**（无效）；**④ 只修注释**不闭合缺口。⚠️ 补 `recordPass` 会**移动 conformance 计数**（`runner.go:176-179` 记的「下游读成回归」忌讳）⇒ 请裁取舍 | 语义决策 | **高** | §80.2 · §78.3 · `gap.md:870-918` |
| 16 | 🆕 **R25 报告 §9 的未登记待裁项**（`R58` 复核时发现）：**v2 的 `templates/laravel.v2/overlays/migration.php.jet` 是否补 `unique` 分支与索引名后缀，以「结构对齐」v1 模板？**R25 当时判断**不补**（`reports/R25-migration-index.md` §9 逐条理由：v1 的 `unique`/名字分支**无生产者**（`internal/pass/lower.go:361` 不设 `Unique`/`Name`）⇒ 是**休眠/不可达模板分支**，v1 可观测行为本就是「无名、非唯一索引」；且 `tir2.Index` 无 `Name`/`Unique` 字段，补模板分支须先扩 IR，扩出的字段**无生产者** ⇒ 死代码、无法用会变红的闸门钉死）。⚠️ 若要「结构对齐」⇒ 须先**定义 v1 从未实现的命名/唯一规则**（**新语义决策**，非对齐）。**v1 已冻结 ⇒ 本项只在 v2 侧，不违冻结**。请裁「维持不补 / 补结构」 | 语义决策 | 低 | `reports/R25-migration-index.md:258-269` |
| 17 | 🔴 **`R58-A` 对 `#15` 的实测更正**（2026-10-14）：6 条 `generated_target` **本身确是死注册**（实测 conformance 报告共 `77 checks`，这 6 个 id **0 命中**；`negativepatch.go:236`/`:906` 只筛 `positive_patch`/`negative_patch`），**但它们声称的语义今天 6/6 全部被别的活闸门钉住，无一条「零承重」**（逐条突变实测见 `reports/R58-a-gap014-gap011.md` §2：`compose_column`/`form_order`/`form_groups` = **红/红** · `emphasis` = **绿/红**（红在 v2 子测试） · `data_projection.derived` = 经 `positive_patch.p3_l2_read_keys_and_view_modes` 红 · `backend_crop` = 纯 golden 漂移红/红）。⇒ **GAP-014 的真实形态 = 「同一语义被重复/错位登记在死条目上」，不是「闸门从未建过」**（与 §3.1 的担忧方向相反）⇒ **最小改动 = 删这 6 条死条目（或改写成指向活闸门的指针），不需新增任何断言**。✅ **已闭合（`r60-a` `93e1694`；manifest.yaml 删 6 条 `generated_target` 死条目 + 修 :18-23 stale 注释；独立复核确认无 live 条目残留、计数锚点 77/0 skipped 保持）**（`#15` 的四方案据此重排：方案①「补具名断言」已被实测证为**冗余**；若保留 `type: generated_target` 字段则必须给 `negativepatch.go` 加消费者 + `recordPass`，否则永远是「0 recordPass、0 skip」的绿而空条目） | 语义决策 | 中 | §82.1 · §83 |
| 18 | 🆕 **`ps:interaction` / `ps:overlay` 纳入「可放心删除 v1」前置**。🔴 `R59-b`（只读 scoping，`reports/R59-b-ps-interaction-overlay.md`）**已闭合**：两手段 0 命中 ⇒ **v1 与 v2 均无能力承载体**（v1 无 `Pending` 字段/无语法/`Project` 无分支；唯一存在形态 = `lower.go:258-261` append 进 `frontend.Pending` 序列化进 `pending[]`）。⇒ **列为删除前置是范畴错误**（删 v1 不失去任何 interaction/overlay 行为——它本就不存在）。**建议：不纳入删除前置**；owner 二选一：① **退休**这两条 pending（`lower.go:258-261` + 两测试正向名单 `v2_ir_test.go:144`/`v2_conformance_golden_test.go:185`，`tasks/S6a` 待办）② 或**保留**但只在文档登记为「v2 新增能力 backlog」（不阻塞删除，与 §3 C 类一致）。⛔ `ps:interaction` 真要落地 = 新建 PS 语法+Expand+tir2 载体+模板+golden，规模 L（S6a），会推远删除时点 ✅ **owner 终裁「doc-only 退休」（`r60-c` 枚举 blast radius = 11 golden > 5 触发 stage-0 门禁，停报未改代码；保留 `lower.go:258-261` append 行为 harmless，仅在文档登记为「v2 新增能力 backlog / 非真实能力」，不阻塞删除）** | 范围裁决（已取证） | 中 | §82.4b · §83 |

### 3.1 🔴 已登记但**不阻塞**的缺口（引用时须连带声明，⛔ 不得视作已解决）

| 缺口 | 声明要点 |
|---|---|
| **`PRES-069` 闸门「正常输入不可达」** | 孪生由编译器**按构造**正确产出 ⇒ 它是**防御闸门**；端到端只在产出端被改坏时触发（§72.3 的 A′ 用突变证明） |
| **`ps:form-order` 传播到 DP 的 `wire.views[].input_fields` 顺序** | 仅**顺序**、集合不变 ⇒ **新不变量**，已由 x6 断言钉住，**DP 消费方须知情**（§70.5 #3） |
| ~~**`ps:emphasis` 只有一条判别轴**~~ 🔴 **已由 `R58-A` 实测更正（2026-10-14）—— 原述已过时** | 原述「承重突变时 `TestV2IRGolden` **不红**（`examples/` 的 PS 无**普通列** emphasis；`crm` 那条挂在 **compose** 列）⇒ 只有 `ps-narrow` golden 钉住它」**不再成立**：`3e4a046`（R53）已把 `conformance-presentation-x6` 登记进 `TestV2IRGolden` 的样本表（`internal/compile/v2_ir_test.go:73`），而该夹具 `conformance/extensions/presentation.x6/input/presentation.yaml:20-22` **有普通列** `name` 的 `emphasis: secondary` ⇒ 实测（突变 M2：禁 `internal/presentation/spec_v2.go:151` 的 v2 普通列 emphasis）`TestV2IRGolden/conformance-presentation-x6` **红**。⇒ 判别轴今日 **≥3 条**（`examples/crm` 的 compose 列 + x6 的普通列 + v1 golden `runner.go:761`）。**教训**：本条是「判别轴会随语料登记而增加」的实例 —— 引用任何「只有 N 条轴」时须写明**核对提交** |
| **值层闸门「绿 ≠ 在管这件事」** | 基线平移的判别面见 §65.5 #2（已由 `R48-C` 补第二轴）；固定窗口是**有意设计**（`value_gate_test.go:82-84`） |
| **`twin_links.go` 给 `internal/analytics` 引入了 `internal/trace`** | 同包既有诊断经 `pres` 构造**不设 `Source`** ⇒ 风格分歧（§72.4 #3） |
| **`TestActiveAnalysisCodesHaveARaisingSite` 名实不符** | 正文只校验「Reserved 码无 raiser」，**不校验**「Active 码有 raiser」⇒ 建议另开小批改名或补断言（§72.4 #4） |

---

## 4. 纪律速查（写进每个派发 prompt）

**低成本回归（强制）**：一律用
`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`
（`build` / `test [pkgs]` / `conformance <ext>` / `regen <kind>` / `all`），日志落 `/tmp/scc-regress/*.log`，
**只读一行摘要，禁止把 `go test ./...` 全量日志贴回上下文**。
⚠️ `regress.sh` 的 `REPO_ROOT` 从**脚本位置**向上找 `go.mod` ⇒ 在隔离 worktree 跑之前先把它 `cp` 到仓库根，用完删除。
⚠️ `conformance` **不带参数一个扩展都不跑**；裸 `--extension` 一次只吃一个；脚本内硬编码 `--level all`（不是单跑基线）。
⚠️ 仓库根 `./scc` 是**陈旧二进制** ⇒ 一切回归必须经 `regress.sh build` 的产物。

**验证硬规则**

- 登记任何「已保护 / 已覆盖」之前先**塞垃圾**，闸门必须变红。
- 承重证明必须用**语义突变**（改动后仍可编译）；**构建失败路径不构成承重证明**。
- 涉及框架 / 运行时行为的断言**必须容器实跑**，不得标「推断」。
- 新增闭集取值必须改变产物；负例先行；golden **先 diff 逐条归因再落盘**。
- **「闸门绿了」≠ 在管这件事**：给结论前读比较函数源码，确认「它断言的属性 = 我推理的属性」；
  **判别轴要数，不是闸门数要数**。
- **结论强度不得超过证据强度**：绝对量化词（都 / 必然 / 所有）是自检信号；静态阅读只支持「可能 / 倾向」。
- **「同名 ≠ 同载体」**：判某能力「在 X 侧有无载体」时，必须**追到消费点**（产物 / 模板 / golden），⛔ 不凭同名字段或注释下结论。
- **「加了字段」≠「接通」**：断言某契约「已接线」必须给出**消费点的 `文件:行号`**。
  **golden 存在 ≠ 被比较**：判一个 golden 是否在门控内，必须找到**比较点的 `文件:行号`**。

**本机陷阱**

- 裸 `grep`/`sed`/`find` 是 **toybox shim**（`grep --version` 自报 `toybox 0.8.13`）：BRE 不支持 `\|`/`\d`/`\>`，无 `-P`，
  **静默返回空 + exit 1（假阴性）**。一律用 **Grep 工具** 或 `/usr/bin/grep -E`。
  ⚠️ `git grep` **不支持 `\b`**（同样静默 0 命中）。
- **「没采到」≠「不存在」**：否定性结论必须**两种独立手段**复验并**报命中总数**；
  ⛔ 凡以 `head`/`-m` 截断的检索，其输出**不得**作为否定性结论依据。
- macOS `sed -i` 间歇失败 → 用 Edit 工具。
- 容器镜像白名单：`scc-acceptance-php:8.4`、`mysql:8.0`；**禁止 pull/build**；`--pull=never`；`--no-dev`；
  长命令拆短（可能 SIGTERM 137）。

**提交**：⛔ 禁止 `git add -A`；⛔ 禁止 `--amend`；`gofmt` 只跑自己改过的文件；
消息前缀 `feat(<主题>):` / `docs(<主题>):`；**用 `git commit -m "…" -- <精确路径>` 路径限定提交**。
⚠️ **提交信息 ≠ 内容**：以 commit message 作「已更新 X」的证据，必须同时 `git show --stat -- <path>` 核对。
⚠️ **号位先查映射表不查码表**；号段留空不动就是对的，⛔ 不为「号段连续」补空位。

**并行度（实测得出，非拍脑袋）**：同一 worktree 内并行**不超过 3 个**代码 agent；
**过多 agent 并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM**。
「启动即死 / 137 / 空输出」先**换执行通道**（后台 / 分片）区分环境与代码，⛔ 不就地重试。
⚠️ **域划分要按「改动会拖拽谁」切，不是按「文件在哪」切**（实测：analytics 语料扩容**必然**拖拽 e2e 链的 3 处）。
⚠️ **唯一可信判据是文件系统事实**：TaskList 状态、派发记录、提交信息都不是判据；
**agent 终止后其未提交改动不自动入库，lead 必须代提**。

---

## 5. 本轮（R16–R19）纪律速查 —— 十五条判据（**每条都付出过代价，不许丢**）

> 这 15 条是 R16–R19 的**判据与教训**。它们比任何单批的技术细节都值钱：
> 忘了就会按原样重犯。以下每条都带**具体证据（文件:行号 / 数字）**。

### 5.1 ⛔ 引用 conformance 数字必须写全口径

本项目至今**有 4 种 conformance 口径**。引用任何数字**必须同时写「取样扩展 + 单跑/聚合 + 是否带 level」**：

| 口径 | 命令 | 权威值 |
|---|---|---|
| **单跑** | `scc conformance --extension presentation.x6` | **T0 77**（0 skipped） |
| **聚合（裸，不带 `--extension`）** | `scc conformance` | **T0 50**（0 skipped / exit 0） |
| 聚合 + level | `scc conformance --level all` | **T0 50** |
| **重复 `--extension` 六扩展聚合** | 六次 `--extension` | **T0 194 / T1 3 / T2 13** |

⚠️ **四组数都对，只是口径不同**。两次 agent 各测一个数（`194/3/13` 与 `50`），
差异根源是**一个跑重复 `--extension` 六扩展、另一个跑裸 `scc conformance`**。
⚠️ lead 派发时把口径**给反了**（把「单跑」写成 50、把「聚合」写成 77），
**两个 agent 各自独立测出「lead 给反了」** ⇒ 这是一次可复用的自我纠错信号：
**当两个独立来源报出不同的基线数时，先怀疑「口径」而不是「谁错了」。**
（出处：`reports/R16-decision-dossier.md`、`reports/R16-page-columns-from-ps.md`）

### 5.2 ⛔ 仓库根的 `./scc` 是陈旧二进制 —— 直接跑会得到**假红**

⚠️⚠️ 仓库根目录的 `./scc` 二进制是**陈旧的**（`2026-10-11 08:58`，**早于 R14/R15/R16**）
⇒ 直接跑它会得到 **`CONF-001 golden mismatch` 假红**。
⇒ **必须用 `regress.sh build` 产出的 `/tmp/scc-regress/<repo>-<uid>/scc`**，
⛔ **不要跑仓库根的 `./scc`**。
⇒ 这是「**拿旧证据当现状**」的又一例（出处：`reports/R16-page-columns-from-ps.md`）。

### 5.3 ⛔ 结论强度不得超过证据强度

lead 曾写「缺省取 `create` 或 `edit` **都必然**对其中一页是错的」⇒ **实测不成立**。
⚠️ **绝对量化词（「都必然」「一定」「全部」）是自检信号** —— 若只有静态阅读支撑，就必须删掉该词。
⚠️ **反面价值同样要记**：agent 报「**我复现不出 50 这个数**（未找到能得出 50 的口径）」
**不是拆台，是有效证伪** —— 与 lead 那句是同一类错误（用比证据更强的措辞陈述结论）。
⇒ **agent 敢直接推翻 lead 的措辞、并给出反证数据，这是要保住的行为。**

### 5.4 ⛔「采到了 ≠ 采对了」——已两次踩坑

| # | 坑 | 修正 |
|---|---|---|
| 1 | 扫描 `data.projection*.yaml` 判断哪些实体 `GetKeys ≠ ListKeys` 时，**正则截断了每个键集末项**，误报 7 个文件 | 修正后才是 **0**。⚠️ 一个 off-by-one 的正则会给出**看似合理的错误答案**，而这个错误恰好支持「有 7 个文件受影响」的**有利结论** ⇒ **必须归因后再落盘** |
| 2 | 用 `find -name presentation.yaml` 扫描 PS 规格时，**漏了单行流式写法的 `wrong-bir-field.yaml`** | 用 `grep -rEn 'id:.*kind:\s*form'` **独立复现该漏报**并修正。⚠️ **同一个陷阱第二次出现** |

⇒ **采集脚本必须能被第二种手段独立复现**，否则「采到了」只是「脚本跑过了」。

### 5.5 ⛔「观察到一个消费者丢弃输入」≠「该输入非法」

lead 曾断言「一个 `(entity,kind,mode)` 最多一个 view」是**必须实现的唯一性约束**，
并写进 prompt ⇒ **agent 实测该约束会禁用一条已被 golden 钉住的正确行为，已回退**。

失败证据：`CONF-001 ...pres_proj_001: expected PRES-PROJ-001, got PRES-001`
⇒ 追到 `manifest.yaml:325-350` 的 `data_projection.p3_l2_read_keys_and_view_modes`，
其注释逐字写着 *"The second view exists to make the answer a **union** rather than a copy"*。

| 消费者 | 对「同 key 两个视图」的行为 | 合法性 |
|---|---|---|
| `findView`（页面投影 `spec.go:486`，唯一调用点 `spec.go:408`） | **取第一个** ⇒ 第二个**静默不可达** | 🔴 **确实静默** ⇒ **已知缺口，未修** |
| `DeriveV2FromPS`（L2 聚合 `psdriven.go:116/203`） | **取并集** ⇒ 两个都贡献 | ✅ **合法输入，被 golden 钉住** |

⇒ **落定表述（勿再简化为「唯一性约束」）**：两者语义不同，**不可用同一条唯一性约束概括**。
⇒ **方法论：设计任何「唯一性/合法性」约束前，必须先穷举消费者集合。**

### 5.6 ⛔ 断言「某契约已不成立」必须覆盖**所有路径**

lead 在 prompt 里写 `projection.go:58-60` 的注释「**现已不成立**」⇒ **agent 指出这过强**：
`internal/projection/entities.go:265-276` 的 `AggregateViews` **至今仍是**「one set, two names」，
且**是复制不是别名**（`ep.GetKeys = append([]string(nil), keys...)`）。

⇒ **精确结论**：`1c16e03` 修掉的是**下游 Lower 侧**的别名（`fields.go:147-154`），
**不是这个不变量**；原注释对「基线聚合路径」仍成立，只对「PS 驱动路径」不成立
⇒ **问题是它把基线性质当成了全局性质**。
⚠️ **这是 5.5 的镜像**：那次**漏了一个消费者**，这次**漏了一个路径**。

### 5.7 ⛔ lead 的错误断言会活成注释残骸 —— 而**活误导比过时代码注释更坏**

`schemas/presentation.spec.schema.yaml:179-183` 曾逐字写着：
*"The one (entity, kind, mode) is the view's **complete lookup key** — **the finder matches on all three** …
and the loser would be read and then **discarded silently**. **Rejecting the pair makes the collision loud.**"*

两处硬错误（lead 逐条核实）：
① 「the finder **matches on all three**」⇒ 🔴 **假**，`findView(spec *Spec, entity, kind string)` **只有两个参数，根本不读 `mode`**；
② 「Rejecting the pair makes the collision loud」⇒ 🔴 **已被实测证伪**（union 用例要求并集）。

⚠️ **来源是 lead 自己的指令**：`git log -S "complete lookup key" -- schemas/` ⇒ 该注释由 **`51f3312`** 引入，
而 **`51f3312` 正是照 lead 的错误断言执行的** ⇒ **写错 → 写进 prompt → agent 忠实实现 →
断言被证伪后代码回退了，但注释留在 schema 里**（它在 `schemas/`，lead 只禁改了 `spec.go`）。

⇒ **为什么是「活误导」**：它位于**可执行的 spec 文件**里，**读起来像已实施的设计**，
下一个人照它实施就会**重新引入被证伪的约束**。
⚠️ ⇒ **lead 的错误断言一旦进了代码注释，就会比代码活得久。**

### 5.8 ⛔ 活误导的正确修法是「**记录而非删除**」

`schemas/presentation.spec.schema.yaml:178+` 现在的写法（`e517f7c`，§51.1）：
⚠️ 原文改写为「⚠️ This comment **once asserted** … **Both halves were checked against the tree and are false.**
They are **recorded rather than deleted**, because it is that reasoning which makes this requirement
read as a uniqueness constraint — and it is not one」。

⇒ **不是删掉错误推理**（删了下一个人会重新发明它），
而是**保留它 + 标注已证伪 + 说明它为什么会误导**。
（已核实：三处误导短语**仅出现在这段「已证伪」记录里**，不再作为断言存在。）

### 5.9 ⛔ 派发前必须逐项复验「待派发表」

「待派发表」**本身会腐化**。本项目已因此派出幽灵任务：
**首轮拦下 2 项**（`PAT-WARN-004/005`+`KERN-026` 早已处置；i18n 悬空链接改法已被 RFC 指定），
**本轮又划掉 3 项**（见 §2.1）。
⇒ **开新批次前逐项复验，否则会派出重复劳动。**

### 5.10 ⛔ 防无效循环三件套（针对「agent 完成 ≠ agent 会停」）

每份派发 prompt 必须内置：
① **停止条件**（同一命令连续失败 3 次即停；需解冻禁改文件之外的大改即停；遇语义决策即停）；
② **明确告知 SIGTERM（exit 137）是本机环境问题、不是实现失败**，
并给出三条判据（① 进程是否存在 ② 日志/文件 mtime 与 size 是否变化 ③ 用非 shell 工具核实），
⛔ 明令「**不要反复重试 shell**」；
③ **lead 兜底**：代为提交报告 + 清理 worktree。

✅ **已验证生效**：R16 收尾阶段 shell 持续 SIGTERM，agent 按判据核实后判为环境问题，
改用 Read/Grep 完成取证且**未反复重试 shell** ⇒ lead 代提交 + 清理 worktree。
（历史先例：`sr-fix` 报告写完后仍重试 `targets.x6` 三次、日志全 0 字节 ⇒ 判定为循环而非工作。）

### 5.11 ⛔「代码违反了自己注释里声明的契约」是**可判定的客观依据**

`internal/lower/fields.go` 的 `readShape` 曾把 `GetKeys` **别名到 `ListKeys`**。
其函数头注释原文自称：*"… the lowering owns what each key physically is (column, type, computed
expression) and **never decides membership**."*
⇒ 旧代码 `GetKeys: append(nil, joined...)`（`joined` 来自 `dp.ListKeys`）
**正是「lowering 自己决定 membership」—— 代码违反了它自己声明的规则**。
⇒ **改法**：各自 join `dp.GetKeys` / `dp.ListKeys`（同一份 `byName` 物理索引），**不互相派生**。

⚠️ **这条判据值得推广**：它**不依赖 lead 猜作者意图**，比「我觉得应该这样」强得多。

### 5.12 ⛔ `psDiags` vs `pdiags`：**同名不同物**

`internal/compile/compile.go` 的 `LoadFromDir` 只有两个调用点：`:309`（`runV2`，原先丢弃 `_`）
与 `:607`（v1，捕获 `pdiags`）。
⚠️ **`:315` 起的 `pdiags` 已被另一个变量名占用** —— 它是 **`DeriveV2FromPS` 的 projection 派生返回**，
**不是 PS 校验诊断**。
⇒ R18 实现用 **`psDiags`**（`:312`），**未复用/覆盖** `:315` 的 `pdiags`。
⚠️ 派发时若不提前说，agent 很可能在改 `:309` 时踩到重定义或误用。

### 5.13 ⛔ 排查受影响夹具**不能只扫 `testdata/`**

R18 接上 v2 门控后，受影响夹具共 **2 处**：
① `internal/lower/testdata/ps-narrow-list-columns/input/presentation.yaml` 的 `order.form.default`
（夹具**自身注释**即写「the **edit** form grants `channel`」⇒ 取 `edit` 才保住区分力）；
② 🔴 **`internal/conformance/presentation_x6_ps_independence_test.go` 的内联 PS** 的 `customer.form.default`
⇒ **第 2 处不在 `testdata/` 目录** ⇒ **只按 `testdata/` 排查会漏掉它**。
⇒ **内联 PS（测试文件里内嵌的 PS 规格）是第二处来源，扫描时必须一并覆盖。**

### 5.14 ⛔ 不要用**关键词匹配**批量清理注释

`internal/conformance/runner.go:956-963` 与 `:775` **都含 "consumes no PS"**：
- `:956-963` 写「runV2 consumes no `presentation.yaml` at all」⇒ 接上门控后**字面不准确** ⇒ **已修**；
- `:775` 说的是 **v2 的 L1 `views:` 段为空**（由 `compile.go:289-291` 支持）⇒ **该断言仍为真** ⇒ **有意未改**。

⇒ **按关键词批量替换会把仍为真的表述一起改错。**
⇒ **本批判据不是「删掉过期注释」，而是「让每条注释与当前代码一致」**：
仍成立的设计**保留**；已推翻的断言**改写为「已推翻 + 出处」**。
⛔ **不得借机改行为**（只改注释与文档）。

### 5.15 ✅「无 `presentation.yaml` 不算错」——v2 门控的两侧边界之一

R18 接上 PS 校验诊断后，**两个边界都验了**（这是「门控不是空转」的另一半）：

| 输入 | 默认管线 `scc compile`（无 flag） |
|---|---|
| 无 `mode` 的 form 视图 | 🔴 R18 之前 **exit 0 静默接受** → ✅ R18 之后 **exit 1** `PRES-001 …form view requires mode (create\|edit)` |
| **整个 `presentation.yaml` 不存在** | ✅ **仍 exit 0** ⇒ **「无 PS 不算错」未被破坏** |

⚠️ 同批三态齐全（塞垃圾端到端）：合法 PS → exit 0；删 `mode` → exit 1 + PRES-001 且不发布输出目录；删整个 PS → exit 0。
⚠️ ⇒ **裁决① 现在在默认管线上真实生效**（这是 R16–R19 最重要的结果）。
⚠️ 另：`main.go:33` 默认 `PipelineV2`，但 `main.go:244` 的帮助文本写
`--pipeline Compiler pipeline: v1 (default, full compile + render) or v2` ⇒ **help 说 v1 是默认，代码是 v2**。

---

## 6. 轮次索引（§6–§66 → 归档；一行一节，供快速定位）

> **用途**：不读归档也能知道每节**做了什么**。需要原始论证（行号 / 实验输出 / 逐条复现）时，
> 按左列 `§` 号去 **`PROGRESS-ARCHIVE-R20-R47.md`** 查 —— 章节号**原样保留**。
> ⚠️ 本表由原节标题压缩而成，**未新增任何结论**；标题里的提交号与数字均照抄。
> ⛔ 涉及 `ps:*` / S3d 的关键结论**已提炼进 §0–§3**，不必回归档。

| § | 一句话（原节标题） |
|---|---|
| 6 | R20 复核：压缩完成（3103 → 454 行）+ agent 推翻 lead 3 处前提 |
| 7 | ✅ owner 裁决②：**`mode` 挂页面**（CapIR/PageCap），R21 派发 |
| 8 | ✅ R21 交付：`mode` 挂页面落地（168 行 golden 全为 `mode:`，**零翻转**） |
| 9 | 📋 丙 vs 丁 方案对比（owner 提问，lead 基于 sc-mini 源码取证） |
| 10 | 🔴 owner 产品语义澄清：**一个实体可有多 form** ⇒ §9 推论作废 |
| 11 | 🔴 owner 第二轮澄清 + `GetKeys` 并/交集的完整解释 |
| 12 | ✅ owner 第三轮裁决：**规则分层（PS 可加严）+ 路由按页面区分** |
| 13 | ✅ owner 裁决②诊断码新注册 + ❓ crud 是否该移入 PS |
| 14 | ✅ owner 裁决 §12.4#1：采用「**② PS 声明页面（只许引用既有端点）**」 |
| 15 | ✅ B1 交付（`0050304`，604 行，**零代码**）：PS 声明页面需要一条全新建页路径 |
| 16 | ✅ owner 第四轮裁决：**`path`+`api` 都声明** + 简化声明 + crud 页问题 |
| 17 | ✅ **待决事项汇总文档已建立**（供第三方顾问评审） |
| 18 | 🔄 R22 派发：三个批次并行 + 四问评审已落盘 |
| 19 | ✅ R22 收口：三批全部交付 + **探针推翻了本轮的设计前置** |
| 20 | 📋 R24 派发：三批并行，全部为「不受 owner 阻塞」的项 |
| 21 | ✅ R24-B 收口：**R5 成立，但它是「条件缺陷」** —— 只由 Q3-A 触发 |
| 22 | ✅ R24-A 收口：修「edit-only 实体 Form 组件缺失」—— **不报错的错误**已封 |
| 23 | ✅ R24-C 收口：F1/Q4 探针 —— **「按页身份」是 5 环链**，`paths.form` 只是链首 |
| 24 | 📋 R25 派发：三批并行 —— S7a-2b 收尾 + S3b 欠账 |
| 25 | 🔴 R25 **重派**：首轮派发**零产物** —— 「派发记录已提交」≠「agent 已启动」 |
| 26 | ✅ R25 收口：三批全部交付并代提；**lead 的两条登记被 agent 推翻** |
| 27 | 🔴 owner 裁决：N1 走路线 (A)「产出迁就消费者」 |
| 28 | r26-cap 取证收口：能力缺口**在本仓当前不可达**；端到端判据已找到可达形式 |
| 29 | r26-shape 收口：形态 1–8 全落地，**lead 逐项复现** |
| 30 | r26-e2e 收口：闸门已接活，并**逼出一处真实产物缺陷** |
| 31 | r27-temporal-scope 取证收口：**必须走 RFC**；v1 不支持 ⇒ 属「新增 Kernel 概念」 |
| 32 | r26-fix-col 收口：**lead 逐项独立复现**后代理提交；min/max 连带修已裁决 |
| 33 | T-A(`rfc-draft`) + T-0-emp(`runtime-evidence`) 收口 |
| 34 | RFC-0023 **已获 owner 接受** + T-B 派发 |
| 35 | `T-B` 收口 + **两项新建待裁** |
| 36 | 📌 派发记录：`T-C` / `T-D1` / `T-D2` 三批并行 |
| 37 | 🔴 lead **派发失误**：禁改域未构成「划分」⇒ 产生两不管空档 |
| 38 | `T-C` / `T-D1` / `T-D2` 收口 · 🔴 **并更正 §35 的一处采信错误** |
| 39 | 📌 派发记录：`T-E`（analytics 语料解禁） |
| 40 | N4 / N5 落地 + 本轮验证数字 + `T-E` 活性核实 |
| 41 | ✅ `T-E` 收口（analytics 语料时态解禁）· 基线 109 → **111** · 闸门覆盖缺口新发现 |
| 42 | N9 补跑完成（7 扩展全覆盖）· owner 三项裁决 · 新未决 **O1b** · 派发 T-G / T-H |
| 43 | ✅ `T-G` / `T-H` 收口 · **T-G 推翻 lead 前提（第 4 次）** · 决定性 A/B 实验 |
| 44 | ✅ `T-I` 收口（`exactly_codes`）· lead 独立复核 9 项 + 自设计两组注入 · 一致基线快照补齐 |
| 45 | 📌 owner 两项新裁决（T-F 拆分 · 词汇落点）+ 派发 `T-F1` |
| 46 | T-F 前置条件的**再取证** —— 两处「待办表」错误框定被纠正 |
| 47 | `T-F1` 验收 —— lead 独立复核（⛔ 不采信 agent 自述） |
| 48 | 只读产出收口（`R34` / `R36`）+ owner 本轮裁决 + 进度卫生修正 |
| 49 | 📌 派发记录：`T-F2`(`r37-tf2-per`) —— `per` lowering |
| 50 | ✅ `R38`(`o2-reporting`) 收口：**O2 是语料批次，不是结构问题**（🔴 更正 §46.6） |
| 51 | ✅ `R39`(`tf3-scout`) 收口：🔴 **否定「复用 `per` 设施」的假设** |
| 52 | ✅ `T-F2` 收口：`per` lowering 落地并通过（`analytics.x6` **113 → 115**） |
| 53 | 📌 派发记录：`T-F4`(`r40-tf4-per-grant`) —— measure 副字段的授权检查与 grant 登记 |
| 54 | ✅ `T-F4` 收口（⚠️ **agent 死于框架 socket 错误，工作已完成**） |
| 55 | 📌 派发记录：`T-F5`(`r41-tf5-authz-line`) —— 补齐 `requires` / 窗口锚点的**授权面** |
| 56 | ✅ `T-F5` 收口（🟢 通过；但复核出**一条残留缺口**与**一条口径限制**） |
| 57 | 📌 派发记录：`T-F3`(`r42-tf3-duration`) —— `duration` measure 的 lowering 与语料正例 |
| 58 | ✅ owner 裁决 `D-24`：「关联条件」不构成字段读取 |
| 59 | 🔴 owner 裁决 `D-25`：授权口径 = **Model O（仅输出才需授权）** ⇒ `T-F4`/`T-F5` **被回退** |
| 60 | ✅ `T-F3`(`duration`) 收口：🟢 独立复核通过；修正 1 处**错误注释**；登记 4 项缺口 |
| 61 | ✅ `T-F6` 收口（`6afed54`）；🔴 一处反转经 **owner 裁定 A** |
| 62 | 📌 owner 改向：下批优先 **S3d 切换本体** + `R44` 派发记录 |
| 63 | ✅ `R44` 三批收口：**S3d 的「v1 能力缺口」阻断已消解**；两条语料落地 + 语义突变实证 |
| 64 | ⏳ `R45` 派发记录 —— owner「依照你的建议，继续推进」⇒ 三批并行 |
| 65 | ✅ 第 45–46 轮收口（`R45` 三批 + `R46` 收口批）—— 含**跨批集成缺口**（域划分教训） |
| 66 | ✅ 第 47 轮收口（`R47` 两批）—— `§60.4-4` 落码 + **42 处违例逐条打标**（T1 18 / T2 24） |

### 6.1 R16–R19 的压缩摘要

原 `## 6.`（R16–R19 各批结论）与 `## 7.`（历史节索引）**已随本次拆分移入归档文件开头**。
⚠️ 其内部引用的 `§42–§52` 等号位**属已失效的旧编号**（与当前轮次日志同号不同节），⛔ 不要按它跳转。
R16–R19 的**有效结论**已并入本文件 **§5 十五条判据**。

### 6.2 R48–R52（S3d 相位）

**保留在本文件 §67–§72**（当前断点的直接上下文）：
`§67` R48 派发 → `§68` R48 收口 + **owner 裁定 S3d 路线** → `§69` R49 收口 + R50 派发
→ `§70` **切片 A** 落地 → `§71` **切片 B** 落地 → `§72` **R52 收口**（owner 政策首案）。

---

## §67 ⏳ 第 48 轮（`R48`）派发记录 —— 三批并行（2026-10-14 02:0x）

**开工锚点**：`HEAD = a693449`（R47 收口）。工作区在途：`internal/conformance/targetlayer.go`（`M`，**兄弟会话写入**，三批均禁触碰）+ `.workbuddy/skills/scc-lowcost-regress.zip`（skill 安装残留候选）。

### 67.1 本轮依据（`§66.5` 候选，按价值序，只取**不受 owner 阻塞**者）

| # | 事项 | 出处 | 本轮处置 |
|---|---|---|---|
| 1 | 残留 #2：fail-closed 诊断 `Location` 为空（可断言但**不可定位**） | §66.4 #2 | 批 `r48-sqlgen-location`（实现） |
| 2 | 残留 #4：T1 18 条「可删」仅**静态可达性**结论，未做构建验证 | §66.4 #4 | 批 `r48-s3d-deletability`（只读） |
| 3 | §65.6 #2：基线平移**只有文本 golden 一条判别轴** | §65.6 #2 | 批 `r48-valuegate-bound`（分阶段） |
| — | **S3d 切换本体（主线）** | §66.5 #1 | ⏸ **待 owner 放行**（见 67.3） |
| — | 残留 #3 `PRES-040` 接线 | §66.4 #3 | ⏸ **本轮未派**：需 `Reserved→Active` 翻转（`internal/diagnostic/analysis_codes_test.go:154` 强制）+ `sqlgen.go:1051` 子支**无对应码**（并入即半截修）⇒ 属 owner/跨域决策 |
| — | T2 三条阻塞（`A-F1`/`B-P-01`/`B-P-02`） | §66.3 | ⛔ owner 已裁「审计**本期不排期**」 |

### 67.2 三批任务书与域划分（**构成划分**：⛔ 无交集、⛔ 无无人认领空档）

| 批 | 类型 | 目标 | 唯一可改域 | ⛔ 禁改 |
|---|---|---|---|---|
| `r48-sqlgen-location` | 实现 | 把 measure 的 spec 路径穿进 `GenerateSQL`，使两条诊断（`PRES-064`/`PRES-066`）带**非空 Location**；断言升级 + E1 受控突变 | `internal/analytics/**` + 新建 `reports/R48-sqlgen-location.md` | `internal/conformance/**`（含 `targetlayer.go`）、`conformance/extensions/**`、`cmd/**` |
| `r48-s3d-deletability` | 只读 | `git worktree add --detach /tmp` 实删 D1–D4 → `go build`/`test` 记录**断链点**；判定 `ps:*` 七条 pending 是否**阻断**切换 | 仅新建 `reports/R48-s3d-deletability.md` + `/tmp` scratch | 主 worktree 内一切被追踪文件 |
| `r48-valuegate-bound` | 实现（分阶段） | 值层闸门按**每条查询的 `bound`** 绑定 `:from`/`:to`（阶段 0 受控实验判可行性；不可行则**只交报告**） | `internal/conformance/**`（**排除** `targetlayer.go`）、`scripts/**` + 新建 `reports/R48-valuegate-bound.md` | `internal/analytics/**`、`cmd/**`、`conformance/extensions/**` |

### 67.3 本轮唯一的 owner 闸门：**S3d 切换本体放行**

- `R45-tir-scope` 已销掉头号**类型依赖**风险；`R47-audit-tagging` 已给 42 条 T1/T2 划分。
- `R44-s3d-gate-dossier.md:29` 复核：**4 个裁决点中前 3 项已被修复批实质闭合、第 4 项（`crm-gin` T2 空洞）按设计不阻断**；真正的闸门是 **B5(时序) + B6(在途文件) + B7(切换动作的显式确认)**。
- ⚠️ 唯一**未定**的是**能力平价**：X6 前端投影 `presentation.Project` 是 v1 唯一落地实现，v2 侧 `ps:*` 七条仍 pending ⇒ 切到 v2 后**列格式/强调/表单排序/分块可能整段缺失**（`R45-tir-scope.md:256`，**倾向性提示，非已确证阻断**）。
- ⇒ 待 `r48-s3d-deletability` 交付后，向 owner 提交**完整决策包**（含 `ps:*` 阻断性判定）。
- ⚠️ 切换动作按 **A→B→C 三批**推进，⛔ **不得一次删完**。

### 67.4 三批共同停止条件（防无效循环）

- 只读批 ≤ 40 调用、实现批 ≤ 45–50；接近上限**先落报告**（含已确证 + 未完成清单）再结束。
- 凡「必须跨出唯一可改域」⇒ **停下**，只交取证 + 最小方案 + 影响面。
- 检索一律 Grep 工具 / `/usr/bin/grep`（⛔ 裸 `grep` 是 toybox shim，`\|` **静默假阴性**）；⛔ 截断输出不得作否定性结论依据。
- 回归一律走 `scc-lowcost-regress` 的 `regress.sh`（**只读一行摘要**）；⛔ 不用仓库根陈旧 `./scc`。

---

## §68 ✅ 第 48 轮（`R48`）收口 —— 三批全交付 + owner 裁定 S3d 路线

**开工锚点** `HEAD = a693449` → **收工** `45bf81d`（三次**路径限定**提交）。
⚠️ 全程回避兄弟会话在途的 `internal/conformance/targetlayer.go`（收工时仍为 `M`，**非本轮产物**）。

### 68.1 三批结果与 lead 独立复核（⛔ 未采信 agent 自述）

| 批 | 提交 | agent 自述 | 我的独立复核 |
|---|---|---|---|
| `r48-sqlgen-location` | `42a5daa` | 两条诊断补非空 `Location`；E1a/E1b 双红 | ✅ 亲验 `validate.go:50` 路径范式 + `safeQueryID:285/346` 守卫在位；断言 `sqlgen_test.go:776` 由「命中码」升级为「**码 + location 精确匹配**，空串直接 false」（**严格更强，未放宽**）；`regress.sh test ./internal/analytics` PASS；golden 零改动 |
| `r48-s3d-deletability` | `c5f5395` | D1–D4 构建实测可删；T1 18 条无隐藏依赖；`ps:*` 二次复核 | ✅ 亲验 `tir/types.go:320/328/337/343-346` vs `tir2/frontend.go:22/61` 载体漂移；`render/pipeline` 唯一代码 importer = `compile.go:23`；**并拦下 agent 初版 §4 的定性错误**（见 68.2） |
| `r48-valuegate-bound` | `45bf81d` | 阶段 0 = 不可行；续批 seed 扩容 + 按 bound 重绑定 | ✅ **自设计 E1 复现**：突变 `analytics.json:660` `months:-2→-3` ⇒ `TestValueGateCommittedSQLExecutesToCommittedResults` **红**（`visits_vs_prev_prev: row 0 differs`）+ 文本 golden 红；还原 sha256 `3f18f129…` **复原**；`analytics.x6` PASS（133）；`test ./internal/conformance` PASS |

### 68.2 🔴 本轮最有价值的一条：**否定性初判被拦下，改为真结论**

`r48-s3d-deletability` **初版 §4** 称「删除 v1 ⇒ 5 条 `ps:*` 能力回归，因 v2 无载体」。我没有采信，因：
- 该 agent **自己**把「影响面未量化」列为未完成项 #3；
- **我亲读发现矛盾**：`internal/projection/projection.go:239` 读 `col.Emphasis`、`:287` 读 `col.Parts`（v2 侧），与 `internal/lower/lower.go:184` 注释「no Format/Parts/CellExpr, so there is **no carrier**」冲突。
⇒ 派回原 agent **精确量化**「默认 v2 管线当前是否已产出该能力」，二次复核（**我已逐条复核**）：
- `projection.go` 的 `col` 是 **PS spec 类型**（用于 `PRES-PROJ-002` 诊断守卫与 DP L2 读键集）；`DeriveV2FromPS:85` 返回 `*Projection`（**后端读形状**），**不写任何 tir2 前端字段** ⇒ 与 `lower.go:184` **不矛盾**；
- **硬判据**：v2 golden `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml` columns 仅 `{name,label,type}`、无 format/emphasis/cell_expr；pending 列 **7 条 `ps:*` 全 pending**；`internal/conformance/presentation_x6_ps_independence_test.go:56 TestPresentationX6V2ReadsPS` 断言 v2 前端 IR 带/不带 PS **逐字节相同**；
- `conformance/extensions/presentation.x6/manifest.yaml:9-17` **逐字**「Every … case declares `pipeline: v1`」+ 10 处 `pipeline: v1`。
⇒ **正确定性**：5 条（`compose/emphasis/label/form-order/blocks`）= **真 S3d 回归**；2 条（`interaction/overlay`）= **预存 v2 缺口**（删 v1 零影响）。
⇒ 🔴 **教训（新）**：agent 的「X 会使能力回归」类结论，**必须追问影响面是否已量化**；本仓存在 `projection.go` 这种「**同名字段、不同层**」的陷阱 ⇒ **同名 ≠ 同载体**。

### 68.3 ✅ owner 裁定（2026-10-14）：S3d 走「**先补 v2 载体，再删 v1**」

依据：`R45-tir-scope`（类型依赖已销）+ `R48-B`（可删性已构建验证）+ `presentation.x6` 跑 v1 的实证。
⇒ **先补 v2 前端投影载体**（`ps:compose/emphasis/label/form-order/blocks`），**之后**才执行 D1–D4 删除（⛔ 仍按 A→B→C 分批，**不得一次删完**）。

### 68.4 残留登记（⛔ 不得视作已解决）

| # | 缺口 | 状态 |
|---|---|---|
| 1 | `ps:*` 5 条移植的**严重度/可见影响面**未量化（只比对 IR/golden，未做 v2 模板层渲染取证） | 🆕 待实现批顺带量化 |
| 2 | `PRES-040`（order/limit 族）**仍未接线**：需 `Reserved→Active` 翻转（`analysis_codes_test.go:154` 强制）+ `sqlgen.go:1051` 子支无对应码 | 沿用 §66.4 #3 |
| 3 | `R47-audit-tagging` 的 T1 为静态结论 | ✅ **本轮由 `R48-B` 构建验证销项** |
| 4 | §65.5 #2 基线平移**单轴判别** | ✅ **本轮由 `R48-C` 闭合**（值层新增第二条判别轴） |
| 5 | `compare` 的 `previous` **day/week 分支**无语料无单测（B 自报） | 沿用 §65.5 #3 |
| 6 | 值层闸门只覆盖 **sqlite** 方言，`mysql` 未执行 | 沿用 §65.5 #4 |
| 7 | `sqlite3` 缺失环境 ⇒ 值层 **skip**（Reason 可见）—— 待 owner 裁「skip vs fail」 | 沿用 §65.5 #5 |

### 68.5 📌 R49 派发记录（两批**只读**并行，2026-10-14 02:5x）

**开工锚点** `HEAD = 45bf81d`。两批均只新建报告，域互斥，且与 §68.3 的实现批不冲突。

| 批 | 类型 | 目标 | 唯一可改域 |
|---|---|---|---|
| `r49-v2-frontend-proj-plan` | 只读侦察 | 产出「X6 前端投影从 v1 `presentation.Project` 移植到 v2」的**精确实现方案**：tir2 载体字段、PS→tir2 接线落点、v2 模板消费点、**必须被推翻的门禁/断言**（`capabilities_probe_test.go` 的 15 项 pending 计数 + `TestPresentationX6V2ReadsPS` 的 PS-blind 断言）、golden 重生成范围、最小切片顺序 | 新建 `reports/R49-v2-frontend-proj-plan.md` |
| `r49-agui-emit-compare-of` | 只读验证 | 销 `D-26 重开条件 3`：**实机**验证 `cmd/agui-emit` 消费者「只认 `compare_of`」+ 零 schema 扩张（含反证突变，须还原 `analytics.json` sha256） | 新建 `reports/R49-agui-emit-compare-of.md` |

⚠️ 本批**刻意未派**：`compare` 的 day/week 分支语料（会拖拽 §65.4 的 e2e 链，且刚由 `R48-C` 复位）、`PRES-040` 接线（属 owner 域）。

### 68.6 下一步（候选，按价值序）

1. 收 `R49` 两批 → 独立复核 → 合成**实现批规格** → 派 S3d **前置实现批**（tir2 载体 + 接线 + 门禁替换 + golden 重生成）。
2. 载体落地后执行 D1–D4 删除（A→B→C 分批）。
3. 残留 #1（严重度量化）/ #5（day/week 语料）/ #6（mysql 方言值层）/ #2（`PRES-040`）。

---

## §69 ✅ 第 49 轮（`R49`）收口 + 📌 第 50 轮（`R50`）派发 —— S3d 前置实现开工

**开工锚点** `HEAD = 45bf81d` → `R49` 收工 `a512940`。两批**只读**，均只新建报告。

### 69.1 R49 两批结果与 lead 独立复核（⛔ 未采信自述）

| 批 | 提交 | agent 自述 | 我的独立复核 |
|---|---|---|---|
| `r49-agui-emit-compare-of` | `87e2ea9` | 实机验证 `cmd/agui-emit`；输出与 committed `events_all.ndjson` 逐字节相同 | ✅ **我独立复现**：`agui-emit -contract …/analytics.json -results …/results.json` ⇒ 输出 sha256 `5397a15e378da0bfa22a5e48943d9ed0b9e965f82a36d4c2b78f4079ffe563ed`，与 golden **逐字节相同**（`diff` 无差异）；`analytics.json` sha256 `3f18f129…` 未变（反证突变已还原） |
| `r49-v2-frontend-proj-plan` | `a512940` | tir2 载体 / 接线 / 门禁 / golden 全清单 | ✅ 亲验 tir2 无 `PageBlock`（零命中）· `compile.go:322/:339` · v2ir golden **恰 10 个** · `v2_ir_test.go:96/108` 双名单 · `v2_conformance_golden_test.go:179`（**在 `internal/conformance/`**，纠正 agent 路径笔误） |

### 69.2 🔴 `D-26` 重开条件 3 **已销**，且结论比原命题更强

原命题「`cmd/agui-emit` 只认 `compare_of`」被**实机否定**：消费者**根本不读** `generated`/`compare_of`（`main.go` 的 `query` 无对应字段）；孪生被正确处理靠的是**结构信封**（`id` → `queryId`、`params` → `analytics.params`、`columns` → `analytics.columns`/`row`）。
⇒ **零 schema 扩张成立且有余**（连那两键都不参与发射映射）；三孪生 `bound` 平移与 `D-26 判据②` 一致（`visits_vs_prev_prev` `-2/-1`、`visits_year_ago_prev` `-12/-11`、`deals_year_ago_prev` `years:-1`/anchor）。
⚠️ **副作用登记（待裁）**：`generated`/`compare_of` 属**成文契约但当前无消费者**（与 `analytics.schema.json:64-72` 一致）⇒ 若长期无消费者，应裁「保留为契约元数据」还是「移除以避免被误认为已接线」。

### 69.3 🔴 lead prompt 笔误被 agent 纠正（**已采纳**）

我在 `R49` 派发信里称「`capabilities_probe_test.go` 的 15 项 pending 含 7 条 `ps:*` ⇒ 须改计数」。agent 纠正：该名单是**后端** pending，其 docstring `:39-52` 逐字「deliberately unaffected by the Presentation-Spec entries … registered on `Frontend.Pending` only」。
✅ **我复核采纳**：`wantProbePending` 15 项内**确无** `ps:`（4 处 `ps:` 全在注释）⇒ **该测试不动**。
⇒ 同 `MEMORY.md §4`：agent 会纠正 lead 的 prompt 笔误 —— **写进 prompt 的路径/断言必须先自核**。

### 69.4 📌 `R50` 派发（切片 A，实现批）

**开工锚点** `HEAD = a512940`。批 `r50-projectv2-sliceA`：接通 **`ps:label` + `ps:form-order`**（载体已存在：`tir2.PageCol.Label`、`tir2.Page.Fields`）⇒ **本切片零新 tir2 字段、零模板影响**。
- 交付：`presentation.ProjectV2` 投影入口 + `compile.go runV2` 接线（`lower.Lower:322` 后、`wire.Wire:339` 前）+ 门禁收缩（`ps:*` **7 → 5**）+ 11 个 golden 重生成（10 v2ir + 1 `internal/lower/testdata/ps-narrow-list-columns`）**逐条归因**。
- 唯一可改域：`internal/presentation/**` · `internal/compile/**` · `internal/lower/**` · `internal/conformance/**`（⛔ 排除 `targetlayer.go`）+ 新建 `reports/R50-projectv2-sliceA.md`。
- ⛔ 禁改：`templates/**` · `internal/tir2/**` · `internal/analytics/**` · `conformance/extensions/**`。
- **正向判据**：反转后的 `TestPresentationX6V2ReadsPS` 必须在接通后能捕获「v2 不读 PS」；且**至少一个 PS-bearing 输入**的 golden 须显示 label/order 的**实际投影**（否则＝只改名单没接通 ⇒ 如实报告）。
- ⚠️ 必查：`crm` 输入是否 PS-bearing（决定其 golden 是否只受 pending 段影响）。

### 69.5 后续切片（方案批建议，⛔ 逐批串行，不得并行改 `tir2`）

B = `ps:emphasis`（`tir2.PageCol.Emphasis`，新字段）· C = `ps:blocks`（`tir2.Page.Blocks` + 新 `PageBlock` + 两个 v2 `form.vue.jet` 新增 Blocks 段）· D = `ps:compose`（⚠️ **唯一触 `wire.go`**，风险最高：`wire.go:407-425` 的 `listRowFields` 会把 compose 列判成非法列）。
⇒ 全部完成后 `ps:*` 仅剩 `ps:interaction` / `ps:overlay`（**预存 v2 缺口**，v1 亦未落地）。**至此方可执行 D1–D4 删除（A→B→C 分批）**。

---

## §70 ✅ 第 50–51 轮（`R50`/`R51`）收口 —— S3d 前置**切片 A** 落地

**开工锚点** `HEAD = a512940` → **收工** `5f72249`（一次路径限定提交，21 files）。
⚠️ 全程排除兄弟会话在途的 `internal/conformance/targetlayer.go`（收工时仍 `M`）。

### 70.1 交付内容
- 新增 `internal/presentation/spec_v2.go` `ProjectV2`：v2 侧前端投影入口，接通 **`ps:label`**（list 列 Label 覆写）+ **`ps:form-order`**（form 字段重排）；compose 列**显式跳过**（tir2 无载体，强塞会 trip `wire.listRowFields`）。本切片**零新增 tir2 字段、零模板影响**。
- 接线：`compile.go` 的 `runV2` 内、`lower.Lower` 之后、`wire.Wire` 之前。
- 门禁收缩（⛔ 无删除/无放宽）：`v2_ir_test.go` 前端名单 / `v2_conformance_golden_test.go:179 psPending` / `lower.go` pending 各去掉两条 ⇒ **v2 侧 `ps:*` 7 → 5**。
- `presentation_x6_ps_independence_test.go` 的 PS-blind 断言**反转**为「必须随 PS 变化」，DP 断言**拆为更精确两条**（L2 `entities` 必须相同 / L4 `wire` 必须不同）。
- golden 12 个（10 frontend + 1 x6 `data.projection` + 1 lower/ps-narrow）**逐条归因**。

### 70.2 lead 独立复核（⛔ 未采信自述）
| 复核项 | 结果 |
|---|---|
| 4 包 `regress.sh test` | ✅ 我亲跑 PASS |
| `presentation.x6` / `analytics.x6` | ✅ **77 / 133**，与改前一致（我读日志原文，⛔ 非转述） |
| `ps-narrow` 输入夹具 | ✅ 改动**纯注释**（未改夹具语义） |
| x6 `data.projection.yaml` | ✅ 仅 `input_fields` **顺序**交换，字段集合不变 |
| 新断言性质 | ✅ **正向钉住**（backend 字节不变 + DP L2 DeepEqual + DP L4 必不同），⛔ 非放宽 |
| E1 测试内容 | ✅ 断言**具体码 + 消息**（`PRES-002` + `references unknown field "ghost"`），⛔ 非「不崩」 |

### 70.3 排序裁决（lead 确认 agent 的选择）
「`ProjectV2` 在 `wire.Wire` **之前**」成立：DP 的 `wire.views[].input_fields` 由前端表单页 Fields 构建（`wire.go:286-288`），而表单序现已由 PS 治理 ⇒ 让 DP 描述「编译器实际发射的前端」比保留 BIR 序更自洽。备选（置于 `wire.Wire` 之后）会造成前端字段序与 wire 声明不一致，确实更差。

### 70.4 🔴 lead 拦下的新增「不报错的错误」，已由 `R51` 封口
- **缺陷**：`projectFormV2` 对未知字段名 `byName[name]` 取**零值** ⇒ 把**空名 `PageField`** 静默塞进 `page.Fields`；而 `PRES-002` 的引用校验在 `spec.go:374-400`，**位于 v1 `Project` 内部**，v2 的 R18 门禁只跑 `validateStructure`（PS 自身结构），**不含**跨 BIR 引用校验。**R50 之前 v2 完全忽略 PS ⇒ 该路径不可达，是本切片首次让它可达。**
- **修法**：`ProjectV2` 改**返回 `[]diagnostic.Diagnostic`**，复用**族码 `PRES-002`**（⛔ 不开新号位；消息**逐字对齐** `spec.go:387`）并 **skip** 该名；`compile.go` 接线处镜像 R18 门禁 `HasErrors` ⇒ **build 失败**（依据 owner R18 裁决原话「CLI 默认管线不得编译一份已判非法的 PS」）。
- **lead 独立承重证明（自设计语义突变，⛔ 未沿用 agent 口径）**：把新检查改成**恒假但可编译**（`if !ok && false`）⇒ `TestV2PSUnknownFormFieldFailsClosed` **红**，症状＝修复前原貌 `got success (diagnostics: [])` ⇒ **修法承重**；还原后 `spec_v2.go` sha256 复原。
  ⚠️ 过程留痕：首次突变用 `if false` 造成**编译失败**（`ok` 未使用）——按 MEMORY §2 #15，**构建失败路径不构成承重证明**，故重做为语义突变。

### 70.5 残留登记（⛔ 不得视作已解决）
| # | 缺口 | 状态 |
|---|---|---|
| 1 | 🔴 **校验基准可能严于 v1**：v2 的引用校验以 **`page.Fields`** 为基准，v1 以 **实体字段集**（`spec.go:377 known[view.Entity]`）为基准。若 PS 合法引用一个**该页不含但实体有**的字段，v2 现报 PRES-002（v1 会通过，并在 `projectForm` 里伪造零值）。⛔ 需域/owner 裁「哪个基准为准」；倾向 fail-closed（宁可响亮报错也不伪造），但须登记 | 🆕 |
| 2 | `ps:*` 剩余的 `compose/emphasis/blocks` 未接通；`interaction/overlay` 为**预存 v2 缺口** | 后续切片 |
| 3 | 🔴 **`ps:form-order` 经 `wire.Wire` 传导到 DP 的 `input_fields` 顺序**（仅顺序，集合不变）⇒ 新不变量；已由 x6 断言钉住，须让 DP 消费方知情 | 🆕 |
| 4 | `D-26` 副作用：`generated`/`compare_of` 属**成文契约但当前无消费者** | 沿用 §69.2 |

### 70.6 下一步
切片 **B = `ps:emphasis`**（需在 `tir2.PageCol` 新增 `Emphasis`）→ **C = `ps:blocks`**（`Page.Blocks` + 新 `PageBlock` + 两个 v2 `form.vue.jet` 新增 Blocks 段）→ **D = `ps:compose`**（⚠️ 唯一触 `wire.go`，风险最高）。⛔ **逐批串行**（不得并行改 `tir2`）。全部完成后 `ps:*` 仅剩 2 条预存缺口 ⇒ 方可执行 v1 的 D1–D4 删除（A→B→C 分批）。

---

## §71 ✅ 第 50 轮（`R50`）**切片 B** 落地 —— v2 前端投影接通 `ps:emphasis`

**开工锚点** `HEAD = 35f49a8` → **收工** `45cdc4e`（一次路径限定提交，20 files）。
⚠️ 全程排除兄弟会话在途的 `internal/conformance/targetlayer.go`（收工时仍 `M`）。

### 71.1 交付内容
- `tir2.PageCol` 新增 `Emphasis`（`internal/tir2/frontend.go`）；渲染视图模型 `ListColumnView`（`internal/render/v2/context_frontend.go:247`）透传，填充点 `:560`。
- 两个 v2 列表模板（`templates/vue.v2/overlays/list.vue.jet:23`、`templates/vue-cap.v2/overlays/list.vue.jet:19`）在普通列渲染 `{{ if .Emphasis }}, className: 'em-{{ .Emphasis }}'{{ end }}`；CSS 类 `em-primary/secondary/muted/status` **两模板本已内建**（本批未新增）。
- `presentation.ProjectV2` 的 `projectListColumnsV2` 增加 emphasis 覆写；**保持 `if ok` 跳过语义不变**（列不在本页 ≠ 非法）；compose 列仍归切片 D。
- 门禁收缩（无删除/无放宽）：`lower.go` 前端 pending / `v2_ir_test.go:100` 正向名单 / `v2_conformance_golden_test.go:181 psPending` 各去 `ps:emphasis` ⇒ v2 侧 `ps:*` **6 → 5**（余 2 条预存缺口 `interaction`/`overlay`）。两处「后端必须不声明前端侧 pending」的**负向名单保持全 7 条不动**。

### 71.2 lead 独立复核
| 复核项 | 结果 |
|---|---|
| 全仓 `go test ./...` | ✅ **20 包全绿**（我亲跑） |
| `presentation.x6` / `analytics.x6` | ✅ **77 passed / 0 skipped** 与 **133 checks**（我读日志原文，⛔ 非转述；与改前一致） |
| golden 归因 | ✅ 9 个前端**各恰少一行** `- ps:emphasis`；ps-narrow **4 增 1 删**（4 列 emphasis + 1 pending）；backend/data.projection **逐字节不变** |
| 真模板端到端 | ✅ 用 v2 target 实渲染：`OrderList.vue` `code→em-primary`/`note→em-muted`；`CustomerList.vue` `name→em-primary`/`phone→em-secondary`；cap 模板同 |
| 承重自证 | ✅ 自设计**语义突变**（emphasis 赋值改恒不生效）⇒ `TestPSNarrowListColumnsGolden` **红**；还原后 sha256 `bb0ad916…` 复原 |

### 71.3 🔴 新发现：本能力仅被**一条轴**钉住
承重自证时 `TestV2IRGolden` **不红** —— 因 `examples/` 的 PS 无**普通列** emphasis（`crm` 那条挂在 **compose** 列 `identity` 上，归切片 D）。⇒ `ps:emphasis` 的判别面只有 `ps-narrow` golden **一条轴**（同族于 `MEMORY §2 #16`「判别轴要数，不是闸门数要数」）。

### 71.4 🔴 新发现：`conformance-presentation-x6/frontend.ir.v2.yaml` 是**未被任何测试比较**的 golden
`runner.go:739-748` 逐字：`x6.frontend_projection` **留在 v1**（`compile.LowerOnly` 对 `expected/frontend.ir.yaml`），v2 前端 golden 因「绿且空」而**刻意不比较**（登记为 `GAP-011`）。全仓检索确认无任何测试消费该文件。⇒ 本批按**编译器实际输出**同步它（`name` 列 + `emphasis: secondary`，pending − `ps:emphasis`），**但这是「同步」不是「门控」**。**残留**：该 golden 应二选一——**删除**或**接入一条比较**，不得继续躺着误导。

### 71.5 切片 B 的 agent 中途终止（环境）
派发的 `sliceB-emphasis` agent 在 **4m21s** 后「完成」但**无报告、无提交**，工作区只留未提交改动（本机已知的「启动即死/空输出」形态，见 `MEMORY §4`）。lead 直接接管收口：代码改动**完整正确**（含两处负向名单保全），golden 只重生成了一半（`S3A3_REGEN_V2IR` 覆盖 6 个 examples），lead 补跑 `R9B1_REGEN_V2CONF`（3 个 conformance）、`R17_REGEN_PS_NARROW`（ps-narrow），并单独处理 x6。⇒ **教训**：`ps:*` 类切片的 golden 有**四类重生成入口**，⛔ 不是一个 `regress.sh regen v2ir` 能覆盖的。

### 71.6 🔴 owner 新裁决（**政策级**）：成文契约但无消费者 ⇒ **参考其他项目补齐消费者**
针对 §69.2 / §70.5#4 登记的残留「`generated`/`compare_of` 属成文契约但无消费者」，owner 裁定：**补齐消费者**（⛔ 不是删契约），且**参考其他项目** —— 兄弟仓 `sc-mini` 有同族更完整契约（主查询 `compare:{kind,baseline_id}` + 孪生 `compare_of` + 运行期 `analyticsexec/contract.go`）。⇒ 派 `R52` 只读侦察+方案批（`compare-consumer-recon`），产出 `reports/R52-agui-emit-compare-consumer-plan.md`。

### 71.7 下一步
`R52` 方案回来后 → 实现批（在 `cmd/agui-emit` 补齐消费者，含承重判据）→ 再回到 S3d 前置切片 **C = `ps:blocks`** → **D = `ps:compose`** → v1 删除 D1–D4。⛔ 切片 C/D 仍**逐批串行**（不得并行改 `tir2`）。

---

## §72 ✅ 第 52 轮（`R52`）收口 —— owner 政策「成文契约但无消费者 ⇒ 补齐消费者」**首案落地**

**开工锚点** `HEAD = 8101f7e` → **收工** `a87516c`（三次提交：`0b7a2db` 侦察报告 / `f115305` Part A / `a87516c` Part B）。
⚠️ 全程排除兄弟会话在途的 `internal/conformance/targetlayer.go`（收工时仍 `M`）。

### 72.1 交付
- `reports/R52-agui-emit-compare-consumer-plan.md`（287 行跨仓侦察 + 方案）。
- **Part A**（`f115305`）：`internal/diagnostic/codes.go:290` 的 `PRES-069` **`StatusReserved → StatusActive`**（数号位/meaning/Namespace 均不动；未碰 `PRES-067` 的故意留空）；新增 `internal/analytics/twin_links.go` 的 `ValidateTwinLinks`（**5 条规则**，族级码 `PRES-069` + 具体消息：① generated 无 `compare_of` ② `compare_of` 不在 manifest ③ 自指 ④ 两孪生同主 ⑤ 非孪生带 `compare_of`）；接线在 `cmd/scc/analytics.go` 的 `GenerateSQL` 之后、**写任何产物之前**（`fatal` ⇒ exit 1，非法 manifest 不落盘）。
- **Part B**（`a87516c`）：`cmd/agui-emit/main.go` 的 `query` 加 `Generated`/`CompareOf`（**零 schema 扩张**）；新增 `comparePairs`（**4 条 fail-closed 规则**）；`emit` 在发射前解析、出错即 return（exit≠0、零事件）；`analytics.columns` 事件注解 —— 孪生 `generated:true`+`compareOf`、主查询 `baselineOf`（**由孪生反推**，⛔ 非 `_prev` 后缀假设）；`internal/conformance/agui_e2e_test.go` 新增 `checkComparePairingRules` + resident self-proof；`events_all.ndjson` 重生成（6 行）。

### 72.2 🔴 侦察关键反证（决定方案形态）
**无成熟「双向」消费者可移植**：sc-mini 的主→孪生回指键 `compare:{kind,baseline_id}` **按构造即死**（`internal/pass/analytics.go:32` 按值 append `qp` 早于 `:40-43` 改局部 `qp.Compare`；实跑 IR golden 逐字节相同且**无该键**）⇒ 改判为「基于本仓现有**单向** `compare_of` **首次实现**」。真消费者只在 sc-mini：`internal/analyticspublish/publish.go:77-80`（读 `Generated` 报 `PRES-069`）+ `examples/agent-analytics/envelope.py:527-544`（`compare_of` 配对孪生↔主并断言维度键对齐）。
**Part A 不是新造**：`PRES-069` 本仓**早已预留**且 meaning 逐字覆盖该语义 ⇒ 本批是它的**转正**。

### 72.3 lead 独立复核（⛔ 全部自跑，未采信自述）
| 复核项 | 结果 |
|---|---|
| 两次提交文件清单 | ✅ 各 4 文件，⛔ **无 `targetlayer.go`** |
| 全仓 `go test ./...` | ✅ **20 包 0 FAIL**（我亲跑） |
| conformance 计数 | ✅ `analytics.x6` **133** · `presentation.x6` **77**（我跑 skill 脚本读日志原文） |
| **F2（「以前不读/现在读」）** | ✅ **我自建对照**：用 `git worktree add --detach`（⛔ 非 stash）在 `0b7a2db` 构建旧 emitter ⇒ 旧版对 dangling 契约 **exit 0 且输出与 clean 逐字节相同**（sha `5397a15e…`）；新版 **exit 1 / stdout 0 字节 / stderr 命名该 id** |
| golden 一致性 | ✅ 我独立构建的新 emitter 输出与 committed `events_all.ndjson` **逐字节相同**；归因 = 3 主 `baselineOf` + 3 孪生 `compareOf` + 3 `generated`（其余 51 行不变） |
| **承重突变 A**（自设计，⛔ 未沿用 agent 口径） | ✅ 禁 `twin_links.go` 规则⑤ ⇒ `TestValidateTwinLinksNonTwinWithBaseline` **红**（`returned 0 diagnostic(s), want exactly 1`）；还原 sha 一致 |
| **承重突变 A′（端到端接线证明）** | ✅ 把产出端 `compile.go:526` 写成悬空 id ⇒ `scc analytics` **exit 1**、报 3 条 `PRES-069 at queries[…]`、**`analytics.json` 未落盘**；还原 sha 一致 |
| **承重突变 B**（自设计） | ✅ 禁 `main.go` 悬空检查 ⇒ 对 dangling 契约**恢复 exit 0**（输出 11478 B）⇒ 该检查是新行为唯一来源；还原 sha 一致 |

### 72.4 残留登记（⛔ 不得视作已解决）
| # | 缺口 | 建议 |
|---|---|---|
| 1 | **Part A 的闸门无「正常输入可达」触发面**：孪生由编译器**按构造**正确产出 ⇒ 端到端只有产出端被改坏时才触发（72.3 A′ 即用突变证明）。⇒ 它是**防御闸门**，不是行为闸门 | 接受（闸门的本意）；但引用时须声明「正常输入不可达」 |
| 2 | **emitter 4 规则 vs 产出端 5 规则的不对称**：`comparePairs` 不拦「非孪生带合法 compare_of」，会**静默不标注**。该形态已被 Part A 规则⑤ 在源头拦截 ⇒ 正常 manifest 不可达；但**手写契约**可达 | 可选补第 5 条（一行、风险低）；本批**未加**（R52 报告 S2 原文即 4 条） |
| 3 | `twin_links.go` **首次给 `internal/analytics` 引入 `internal/trace` 依赖**（`Source = trace.DocumentElement(DefaultFilename)`）；同包既有诊断经 `pres` 构造**不设 `Source`** | 风格分歧；若倾向包内一致可撤该行（lead 的 prompt 里「照抄同包写法」与「带 Source」自相矛盾，agent 已如实指出） |
| 4 | `TestActiveAnalysisCodesHaveARaisingSite` **名实不符**：正文只校验「Reserved 码无 raiser」，并不校验「Active 码有 raiser」（注释却如此声称） | 超本批范围；建议另开小批改名或补断言 |
| 5 | schema 扩张**必要性判定 = 本批不扩张**（两键早已在 `analytics.schema.json:65-72` 声明；`compareOf`/`baselineOf` 是**事件 value 内键**，事件无 schema 校验器；未加 `kind`/`baseline_id`/新事件名） | 记录在案 |

### 72.5 下一步
回到 S3d 前置切片：**C = `ps:blocks`**（`tir2.Page.Blocks` + 新 `PageBlock` + 两个 v2 `form.vue.jet` 新增 Blocks 段）→ **D = `ps:compose`**（⚠️ 唯一触 `wire.go`，风险最高）。⛔ **逐批串行**（不得并行改 `tir2`）。另 §71.4 残留「x6 `frontend.ir.v2.yaml` 未被任何测试比较」待处置（删或接比较）。

---

## §73 ✅ 第 53 轮（`R53`）—— S3d 前置**切片 C** 落地（`ps:blocks`）+ 两条门控立项（2026-10-14）

**开工锚点** `HEAD = 619e94b` → **收工** `81bc088`（**一次路径限定提交，21 files**：20 改 + 1 新建报告）。
⚠️ 全程排除兄弟会话在途的 `internal/conformance/targetlayer.go`（收工时仍 `M`，**未入提交**）。

### 73.1 交付
- **载体**：`internal/tir2/frontend.go` 新增 `PageBlock` struct（与 v1 `tir.PageBlock` **逐字同形**：`ID`/`Type`/`Title`/`Fields` + 同 yaml tag）+ `Page.Blocks []PageBlock`。⛔ `PageCol` 一字未改（切片 B 的 `Emphasis` 原样）。
- **投影**：`internal/presentation/spec_v2.go` 的 `ProjectV2` 增加 blocks 覆写，数据源与 v1 **同源**（`MaterializeBlocks`：`spec.go:337` → `internal/prespec/form.go:23`），空则置 nil。
- **渲染视图模型**：`internal/render/v2/context_frontend.go` 新增 `HasBlocks` / `Blocks []FormBlockView`（`:183-184`）+ `FormBlockView`（`:317-326`）+ `buildFormPageContext` 内填充（`:775-809`；reveal 字段仍跳过、有块时**不**产出扁平 `WidgetsBody`——v1 配方）。
- **模板**：`templates/vue.v2/overlays/form.vue.jet`、`templates/vue-cap.v2/overlays/form.vue.jet` 各 **+10 行**，照 v1 移植 `t-collapse`/`t-collapse-panel` 分组面板。**未新增任何 CSS 类**（TDesign 组件 v1 已内建）。
- **门禁收缩**：三处**正向**名单由 4 项 → **3 项**（去掉 `ps:blocks`）：`internal/lower/lower.go` 的 append 列表 · `internal/compile/v2_ir_test.go` · `internal/conformance/v2_conformance_golden_test.go` 的 `psPending`。⛔ 两处**负向名单仍各 7 项**（「后端 IR 永不声明前端侧 pending」保持全强度；仅解释注释里的 A/B→A/B/C 计数同步）。
- **golden**：四类入口全部处理 —— `S3A3_REGEN_V2IR`（6 个 `examples/`）· `R9B1_REGEN_V2CONF`（3 个 `conformance-*`）· `R17_REGEN_PS_NARROW`（ps-narrow）· **孤儿 golden 手工同步**（见 73.4）。前二类中 3 个样本仅 `pending:` 删一行；`crm` 与 x6 各新增 2 页 `blocks:` 段。

### 73.2 lead 独立复核（⛔ 全部自跑，未采信自述）
| 复核项 | 结果 |
|---|---|
| 三处**正向**名单 | ✅ 我读原文：各 **3 项**（`ps:compose`/`ps:interaction`/`ps:overlay`） |
| 两处**负向**名单 | ✅ 我读原文：各 **7 项**，list literal 一字未动 |
| tir2 载体形状 | ✅ 与 `internal/tir/types.go:350-355` **逐字同形**（我逐字段/yaml tag 比对） |
| 全仓 `regress.sh test ./...` | ✅ **20 包 0 FAIL**（我亲跑） |
| `conformance presentation.x6 analytics.x6` | ✅ PASS。⚠️ **口径**：脚本输出 `checks: 160` 与 `T0 compiler: 160 passed, 0 skipped`（⛔ 这两数是**两扩展合跑**口径，**不是** §71 的「77 + 133」分扩展单跑口径的算术和，不可混用）。本次 diff **未触碰** `conformance/extensions/**` ⇒ 计数结构性不变 |
| **产物级验证**（「文本 golden 通过 ≠ 产物可执行」） | ✅ 我构建后实编译：`scc compile examples/crm -o /tmp/c53 --pipeline v2 --frontend vue-tdesign` ⇒ `frontend/src/views/CustomerForm.vue:58` 实际产出 `<t-collapse-panel header="基本信息">`、`:68` 产 `header="其它"` |
| **承重证明（我自设计，⛔ 未沿用 agent 口径）** | ✅ 见 73.3 —— 换轴突变，撞出**新缺口** |

### 73.3 🔴 lead 换轴突变 ⇒ 发现「`ps:blocks` 的渲染轴**没有任何门控**」
- **agent 的突变（我复核采纳）**：`spec_v2.go` 的 blocks 守卫改恒不生效（`if true || len(blocks) == 0`）⇒ `TestV2IRGolden/crm` **变红**（**IR 轴**）；还原后 sha256 复原。
- **我的独立突变（**换轴**，同 `MEMORY §2 #16`「判别轴要数，不是闸门数要数」）**：把 `internal/render/v2/context_frontend.go:780` 的 `if len(p.Blocks) > 0 {` 语义突变为 `if false && len(p.Blocks) > 0 {`（**仍可编译**）⇒
  - `regress.sh test ./...` **20 包全绿、0 FAIL**；而
  - **产物真的坏了**：`t-collapse-panel` 的命中文件数 **1 → 0**（blocks 面板整段消失）。
  ⇒ 即 **渲染轴无门控**（与 §71.3 的 `ps:emphasis` 登记**同族**）。还原后 `context_frontend.go` sha256 `fc47ffca…` **复原**，且实编译产物与突变前 **逐字节一致**（`diff -r` 无差异）。
- ⇒ **已立项**（owner 裁「补门控」）：在途批 `gate-x6-render` 交付 2 = 为渲染轴补一条「**在 §73.3 这条精确突变下必须变红**」的门控。

### 73.4 🔴 agent 纠正了 lead 的 prompt 路径笔误（**已采纳**）
- 我在派工单里点名「`conformance/extensions/presentation.x6/expected/frontend.ir.v2.yaml`」——**该文件不存在**（我 `ls` 复核：该目录只有 v1 的 `backend.ir.yaml`/`frontend.ir.yaml` 等 6 个文件，**无任何 `.v2.yaml`**）。
- 真正存在、且**不被任何测试写入或比较**的 v2 孤儿 golden 是：`internal/compile/testdata/v2ir/conformance-presentation-x6/`（`backend.ir.v2.yaml` + `frontend.ir.v2.yaml` + `data.projection.yaml` 三产物俱全，**零消费者**，登记 `GAP-011`）。
- 同 `MEMORY §4`「**lead 写进 prompt 的路径必须先自核**」——**本次我又踩了一次**。
- ⇒ **已立项**（owner 裁「接入一条比较」）：在途批 `gate-x6-render` 交付 1 把该孤儿接入真实比较。

### 73.5 残留登记（⛔ 不得视作已解决）
| # | 缺口 | 处置 |
|---|---|---|
| 1 | 🔴 **`internal/conformance/runner.go:738-746` 的注释已过时**：其理由是「x6 的 frontend 投影留在 v1，因 blocks 无 tir2 载体（`PageCol` 只有 Name/Label/Type；`Page` 无 Blocks）」——切片 C 后**该理由已假**（label/emphasis/form-order/blocks 均已接通，仅 compose 无）。「留在 v1」这个**结论**可能仍成立，但**陈述的理由不成立** | 域外，**待裁**（见 §3 #9） |
| 2 | **`ps:blocks` 渲染轴无门控**（73.3 实测） | 已立项（在途 `gate-x6-render` 交付 2） |
| 3 | **孤儿 golden 无门控（`GAP-011`）** | 已立项（在途 `gate-x6-render` 交付 1） |
| 4 | `ps:compose` / `ps:interaction` / `ps:overlay` 仍 pending | compose 形态**待 owner 终裁**（`recon-compose` 在途）；后两条为**预存 v2 缺口**（v1 亦未落地） |
| 5 | `cmd/agui-emit` 第 5 条规则缺失（§72.4 #2） | 已裁「补」，在途 `emitter-rule5` |

### 73.6 下一步（新会话照此续做）
1. **等 `recon-compose` 报告** ⇒ **请 owner 终裁切片 D 形态** ⇒ 派切片 **D = `ps:compose`**（⚠️ **唯一触 `wire.go`/`listRowFields`**，风险最高；**逐批串行**，⛔ 不得与其它 `tir2` 改动并行）。
2. `gate-x6-render` / `emitter-rule5` 回来后：lead **独立复核**（含产物级验证）→ 路径限定代提 → 收口记入 §74。
3. §3 待裁项 #9（`runner.go` 过时注释）请 owner 裁「是否派小批」。
4. 全部收口后 ⇒ 执行 v1 删除 **D1–D4**（**A→B→C 分批**，⛔ 不得一次删完）。

---

## §74 ✅ 第 53 轮（`R53`）· 第二段收口 —— 三批全交付（门控补强 · emitter 规则⑤ · compose 侦察）

**开工锚点** `HEAD = 81bc088` → **收工** `9530462`（两次路径限定提交）。⚠️ `internal/conformance/targetlayer.go`（兄弟会话在途）全程排除。

### 74.1 交付
| 批 | 提交 | 交付 |
|---|---|---|
| `gate-x6-render` | **`3e4a046`** | ① `TestV2IRGolden` 样本表由 `[]string` 泛化为 `{name,inputDir}`，纳入 `conformance-presentation-x6`（input = `conformance/extensions/presentation.x6/input`，golden = `testdata/v2ir/conformance-presentation-x6`）⇒ **孤儿 golden 首次被比较**；② 新增 `TestRenderFrontendBlocksRenderPanel`（`internal/render/v2/pipeline_frontend_test.go`）：断言 PS 声明的 form block 渲染为带标题面板**且抑制扁平 widget 列表**。报告 `reports/R53-gate-holes.md` |
| `emitter-rule5` | **`9530462`** | `comparePairs` **第 5 条** fail-closed：非 `generated` 却带 `compare_of` ⇒ 报错 / exit≠0 / **零事件**（与产出端 `ValidateTwinLinks` 规则⑤ 同形；⛔ 未新增诊断码、未扩张 schema）；`internal/conformance/agui_e2e_test.go` 新增 `TestAguiE2EGateGoesRedOnNonTwinCompareOf`（`:768`）。报告 `reports/R53-emitter-rule5.md` |
| `recon-compose`（只读） | 未提交（报告） | `reports/R53-compose-v2-recon.md`（218 行）—— 见 74.4 |

### 74.2 lead 独立复核（⛔ 三次独立实验，全部自跑，未采信自述）
| 实验 | 设计（我的，⛔ 非沿用 agent 口径） | 结果 |
|---|---|---|
| **A. 门控是否活着**（塞垃圾纪律） | 往孤儿 golden 注入垃圾行 `# CORRUPTION PROBE R53` | ✅ `TestV2IRGolden/conformance-presentation-x6` **变红**（`v2_ir_test.go:105: v2 IR golden drifted`）⇒ 门控真的在管这件事 |
| **B. 重生成入口是否覆盖它** | 注入垃圾 → `S3A3_REGEN_V2IR=1 go test -run TestV2IRGolden ./internal/compile/` | ✅ 三个产物哈希与注入前**逐字节一致**（`diff` 无差异）、`git status` 零改动 ⇒ agent 的「regen 覆盖 x6」claim 成立 |
| **C. emitter 新规则是否**双向**有效** | 把新检查改成**过度触发**（`if q.CompareOf != "" \|\| true`，仍可编译）——检验它**不误伤合法输入** | ✅ `./cmd/...` 与 `./internal/conformance/...` **大量变红**，含两条**正向轴**：`TestComparePairsRules/well_formed_resolves_both_directions`（合法孪生被误拒）与 `TestEmitAnnotatesComparePairs`（合法契约 exit 1）⇒ 门控**双向**成立；还原后全仓 **20 包复绿** |
| 全仓回归 | `regress.sh test ./...` | ✅ **20 包 0 FAIL**（改前/改后各一次我亲跑） |
| 语料不变 | `git status --short internal/conformance/testdata` | ✅ 零改动 ⇒ committed `events_all.ndjson` 逐字节未变（与 agent 自述一致） |

### 74.3 🔴 lead 第四次独立突变（真实模板轴）⇒ **模板轴仍无门控**（新缺口）
- **设计的突变**：把**真实模板** `templates/vue.v2/overlays/form.vue.jet:102` 的 `header="{{ .Title }}"` 改成 `header="{{ .ID }}"`（语义突变、可编译）。
- **结果**：`regress.sh test ./...` **20 包全绿 0 FAIL** ⇒ **真实 `.jet` 模板文件仍不受任何门控**。
- ⇒ 与 `gate-x6-render` 报告 §4 残留 #3 **独立互证**（它自述「本批门控验证的是 render/v2 视图模型→模板链路（合成 fixture target），对**真实** `templates/vue.v2/` / `vue-cap.v2/` 的 `<t-collapse-panel>` 输出**未**新增端到端断言；本批**不**主张『真实产物轴已上闸门』」）。
- ⇒ **`ps:blocks` 的判别轴清点（三轴）**：**IR 轴** ✅ 有门控（`TestV2IRGolden/{crm,conformance-presentation-x6}`）· **视图模型轴** ✅ 有门控（`TestRenderFrontendBlocksRenderPanel`，合成 fixture）· **真实模板轴** ❌ **无门控**（本轮实测）。同族 `MEMORY §2 #16`「**判别轴要数，不是闸门数要数**」。
- 还原：`cp` 回备份，sha256 `45a2d2eb…` 复原，`git status templates/` 零改动。

### 74.4 🔴 `recon-compose` 关键结论（切片 D 的裁决输入）
- **根因 A1–A6 全部证实**：v1 管线 `runPasses`（`compile.go:619-677`）**完全不调用 `wire.Wire`**；全仓生产代码唯一调用点是 v2 的 `compile.go:366`（两种独立手段复验）⇒ **v1 的 compose 列从未进入任何 list-row 键推导，是历史事实（v1 无 wire 阶段）而非设计**。
- **侦察另发现我未预见的第二阻塞点**：`render/v2/context_frontend.go:575-576` 的 `TypeOf("compose")` 会**构建期失败** —— 因 `templates/vue.v2/target.v2.yaml:40-56` 的 `language.types` **无 `compose` 词条**（`vue-cap.v2` 是否同缺**未核**）。
- **纠错两条（我已采纳）**：① 我派工单里的 `HEAD=619e94b` 在报告产生时已过期（切片 C 已提交）；② `reports/R48-s3d-deletability.md:167` 称孤儿 golden 被 `runner.go:1182-1187` 断言 —— **被证伪**（该常量唯一用途在 `:729`；runner 只比较 backend `:733` 与 data.projection `:782`）。
- **报告 §D 列 8 条未验证项**（含 ①/② 差别所需的边界夹具需新造、`vue-cap.v2` types 未核、R17 golden 是否波及）。

### 74.5 📌 owner 本轮两项新裁决（2026-10-14）
1. **切片 D 形态** = 「**DP 输出 compose 所需要的列，前端进行组合装配**」⇒ 即侦察形态 **①** 的语义（`listRowFields` 按 `Parts` 派生 compose 所需键，保住 fail-closed），**且**装配发生在**前端**（⛔ 不是在 DP 里、⛔ 也不是预先烤成 target 语言字符串）。
2. **文档 vs 实现张力** = **「登记不裁」**（见 74.6），切片 D 不因此阻塞。

### 74.6 📌 已登记（DECISION-JOURNAL，⛔ 不裁）
**张力**：`00-decisions.md:175-181` 称「PS 不再作为 Lower 之后的 overlay」，而 `ProjectV2` 实际就落在 `lower.Lower` **之后**（`compile.go:348`，R50 落地）。⇒ 已按 owner 指示**登记进 `DECISION-JOURNAL.md`**，⛔ 本批不裁、不改文档、不改实现。

### 74.7 🔴 规则更新：「`ps:*` 类切片的 golden 重生成入口」由**四类**变**三类**
R53 把 `conformance-presentation-x6` 并入 `TestV2IRGolden` 之后：
1. **`S3A3_REGEN_V2IR`** —— 现在覆盖 **7 个**样本（6 个 `examples/` + `conformance-presentation-x6`）
2. **`R9B1_REGEN_V2CONF`** —— 3 个 `conformance-level*`
3. **`R17_REGEN_PS_NARROW`** —— `internal/lower/testdata/ps-narrow-list-columns`

⛔ **不再有「无任何测试写的孤儿 golden」**（`GAP-011` 的「被比较」这一半已关）。⇒ 派 `ps:*` 批时按**三类**列出即可。

### 74.8 ⚠️ `GAP-011` 的**关闭口径**（⛔ 不得当作整体关闭）
- **已关**：「孤儿 golden 被任何测试比较」这一半（74.1 ①）。
- **仍 open**：`x6.frontend_projection` 是否应从 v1 `compile.LowerOnly` 迁到 v2 frontend golden（即 `runner.go:738-754` 的**语义取舍**），且其**过时注释**（§73.5 #1）未改。

### 74.9 下一步
1. **派切片 D = `ps:compose`**（形态已裁，见 74.5 —— 待 lead 把形态落成**可执行的施工单**）。
2. 待裁：§3 #9（`runner.go` 过时注释是否派小批）· §3 新增「**真实模板轴无门控**」是否补门控。
3. 全部收口后 ⇒ 执行 v1 删除 **D1–D4**（A→B→C 分批）。

---

## §75 ✅ 第 53 轮（`R53`）· 第三段 —— S3d 前置**切片 D** 落地（`ps:compose`，`b1e8c5c`）

**开工锚点** `HEAD = 9530462` → **收工** `b1e8c5c`（**一次路径限定提交，26 文件**）。⚠️ `internal/conformance/targetlayer.go`（**兄弟会话**在途，SIGKILL/137 OOM 诊断）全程**排除、未碰、未入库**。

### 75.1 交付（`b1e8c5c`）
形态按 owner 裁（§74.5）：**载体照搬 v1（含 `CellExpr`）+ DP 输出 compose 所需列 + 前端装配**。链路四段：
1. **载体** — `internal/tir2/frontend.go` 的 `PageCol` 追加 `Format/Parts/CellExpr`（**逐字照搬** v1 `tir.PageCol` 的名与 yaml tag；⛔ 不加 v1 的 `Source`；既有字段序未动，`Emphasis` 仍在其原位）。
2. **投影** — `internal/presentation/spec_v2.go`：`ProjectV2` 先建 `known`（每实体累计所有页 `Fields`+`Columns`，与 v1 `spec.go:354-369` 同构）→ `projectListColumnsV2(page, view, entityFields)` 对 `compose` 列逐 `part` 校验，未知 ⇒ 发 **`PRES-002`**（复用族码，消息与 `spec.go:394` 对齐；**整列跳过**，⛔ 不塞零值、⛔ 不开新号位）；合法 ⇒ `CellExpr: cellExpr(cs.Format, cs.Parts)`（复用同包 `spec.go:519`，⛔ 未复制第二份）。
3. **DP** — `internal/projection/wire/wire.go` 的 `listRowFields` 抽出 `addField(f)`（字段本体 + money `_currency`/quantity `_unit` 卫星键），新增 `if col.Type == "compose"` 分支**按 `Parts` 派生行键** —— 与 L2 `viewConsumptionSet` **同一条规则**（compose 贡献 `Parts`、不贡献列名）。**fail-closed 未放宽**：part 既非存储字段又无对应 L2 键时仍报错。
4. **渲染 + 词汇表 + 模板** — `render/v2` 视图模型 `ListColumnView.CellExpr`（填充点 `context_frontend.go:586`）；**两个** target 词汇表各加 `compose: string`（供 `TypeOf` 覆盖契约解析）；**两个真实** `overlays/list.vue.jet` 追加 `, cell: (h…) => h('span', {{ .CellExpr }})`（逐字移植 v1）。⛔ 无新增 CSS。

### 75.2 lead 独立复核（⛔ 未采信自述）
| 项 | 我的动作 | 结果 |
|---|---|---|
| 提交面 | `git status` 逐文件核 | ✅ 26 文件；`targetlayer.go` 与 `scc-lowcost-regress.zip` **零入库** |
| 门禁收缩 | 三处**正向**名单 | ✅ 均由 **3 → 2**（`ps:interaction`/`ps:overlay`）；`lower.go` 与两测试一致 |
| 负向名单 | 两处**字面** | ✅ **各 7 项零改动**（`ps:compose` **仍在其内**：已接通的是**前端**侧，后端 IR 依旧不得声明） |
| golden | `git diff` 逐文件核 | ✅ x6/crm 各 **+9/-1**（新增 `identity` compose 列 + pending 删一行）；其余仅 pending −1；**无第三类行** |
| 词汇表 | 两 target yaml | ✅ `compose: string` 就位，消费点 = `render/v2` 的 `TypeOf` 覆盖循环 |
| **DP 正轴承重**（🔴 我自设计） | **保留 fail-closed、只断「键贡献」**：`wire.go` 的 `addField(pf)` → `_ = pf`（仍可编译） | ✅ 三子测试 **2 红 1 绿** —— 正例（`sku` 只可能来自 compose 派生）**红** · part-非存储字段（`ghost`）**绿**（纯存在性 fail-closed 未碰）· part-L2 未携带（`note`）**红** ⇒ 突变**精准切断「键贡献」轴**而两条 fail-closed 分支原样；还原后 `git diff` 只剩切片 D 合法改动、测试复绿 |
| 全仓回归 | `regress.sh test ./...` | ✅ **20 包 0 FAIL**（改前/改后各一次我亲跑） |

### 75.3 `ps:compose` 判别轴清点（四轴，⛔ 沿用「判别轴要数」）
- **IR 轴** ✅ 有门控：`TestV2IRGolden/{crm,conformance-presentation-x6}`（golden 变红→重生成即证）。
- **视图模型/渲染轴** ✅ 有门控：本批新增 `TestRenderFrontendComposeColumnCell`（合成 fixture target）。
- **DP 轴** ✅ 有门控（**新类别**）：本批新增 `TestWireListRowComposeColumnKeys`（边界夹具，正例含 `sku`）+ 🔴 **lead 自设计突变证明其承重**（§75.2 末行）。
- **真实模板轴** ❌ **仍无门控**（与 `ps:blocks` 同病，§74.3 / §3 #11）⇒ 已就此派 **`R54` 收口批**（⚠️ 该路正是本批修改的真实 `list.vue.jet`/`form.vue.jet`，故必须**在本批之后**）。

### 75.4 残留（⛔ 不得视作已解决）
1. **x6/crm 的 DP `row_fields` 对「按 `Parts` 派生」不敏感**：其 compose `Parts` 恰被普通列覆盖 ⇒ 两份 `data.projection.yaml` **不变**；DP 承重目前**只由 `wire` 单测边界夹具**证明，**产物级 DP golden 无法区分**（agent 诚实声明）⇒ 若日后要产物级 DP 判别，需新增「compose part 不被任何列展示」的 conformance/示例夹具。
2. **`runner.go` 的 `x6.frontend_projection` 过时注释**：已由 lead 于 **`6db2dcb`** 改写（载体缺口已闭；留下现为「与哪个 golden 比较」的未决选择）⇒ §3 #9 已闭合。
3. **`GAP-011` 仍只关一半**（§74.8 不变）。
4. **`internal/conformance/targetlayer.go`** 兄弟会话在途，本批**未碰、未入库**。

### 75.5 下一步
1. **`R54` 真实模板轴门控**（已派、在途；须在切片 D 之后 —— 因 D 修改了真实模板本身）。
2. `R54` 收口后 ⇒ 清 §3 剩余待裁项 ⇒ 执行 v1 删除 **D1–D4**（A→B→C 分批，⛔ 不得一次删完）。
3. ⚠️ 诚实标注：`R54` 若**阶段 0 不可行**（真实 target 无法渲染 fixture IR）则如实记负结果，⛔ 不得改真实模板或削弱 fixture 强求变红。

---

## §76 ✅ 第 54 轮（`R54`）—— **真实模板轴门控**落地（`e17cf7b`）

**开工锚点** `HEAD = 52a1ec5` → **收工** `e17cf7b`（**唯一路径限定提交，2 文件**：新增测试 + 报告）。⚠️ `internal/conformance/targetlayer.go`（兄弟会话在途）与 `.zip` 全程**排除**。

### 76.1 交付
新增 `internal/render/v2/pipeline_frontend_realtemplate_test.go`（**唯一生产改动，纯测试**）：
- `TestRenderRealTemplateBlocksPanel` —— `ps:blocks` 真模板轴，**覆盖 `vue.v2` + `vue-cap.v2`**：经 `loadFrontendFixture(t, ../../../templates/<name>)` 用 fixture IR 渲染**真实** target，断言真实 `form.vue.jet` 产出 `<t-collapse-panel header="基本信息">`（块 `Title`）**且不得**出现 `header="main"`（块 `ID`）。
- `TestRenderRealTemplateComposeColumnCell` —— `ps:compose` 真模板轴，**覆盖两 target**：断言真实 `list.vue.jet` 产出 `=> h('span', row.name + ' · ' + row.level)`。

机制**复用既有 helper、未自造**：`loadFrontendFixture`（`pipeline_frontend_test.go:192`）→ `LoadTarget`/`New`/`SetWire`；IR = `fixtureFrontend()` + `fixtureFrontendBackend()` + `fixtureWire()`；输出按真实 `target.v2.yaml:76-81` 路径读回。

### 76.2 lead 独立复核（⛔ 未采信自述；🔴 **我刻意换了口径**）
| 项 | agent 口径 | **我的口径（不同）** | 结果 |
|---|---|---|---|
| 阶段 0 可行 | `regress.sh test -r TestRenderRealTemplate` PASS | 亲跑基线 `go test -run TestRenderRealTemplate` | ✅ PASS（真实 target 能用 fixture IR 完整渲染，**未改真模板/未弱化 fixture**） |
| blocks 红 | 真 `form.vue.jet` `.Title` → `.ID` | **`{{- if .HasBlocks }}` → `{{- if false }}`** | ✅ 仅 `TestRenderRealTemplateBlocksPanel/vue.v2` 变红、**compose gate 仍绿**（隔离干净） |
| compose 红 | 真 `list.vue.jet` `{{ if .CellExpr }}` → `{{ if false }}` | **整段删除 `, cell: … h('span', …)` 片段** | ✅ 仅 `TestRenderRealTemplateComposeColumnCell/vue.v2` 变红、**blocks gate 仍绿** |
| 全仓口径 | 变异下 `19 ok, 3 FAIL`，`^FAIL` 仅 `internal/render/v2` | 变异下 `go test ./...` | ✅ **19 包 ok、唯一 FAIL = `internal/render/v2`**，包内唯一红 = 新 gate ⇒ 真模板**此前不承重、现在承重** |
| 恢复 | 四模板 sha256 复原 | 亲跑 `git checkout` + `shasum -a 256` | ✅ 四哈希**逐一回到基线**、`git status -- templates/` 空 |
| 最终绿 | `regress.sh test ./...` PASS | 亲跑 | ✅ **20 包 0 FAIL** |

🔴 **我自己的一条教训（记入）**：首次突变我写成 `{{- if false }}{{/* … */}}`，该 `.jet` 引擎**不接受 `{{/* */}}` 注释** ⇒ `parsing command: unexpected token '/'` ⇒ **两个** gate 同时红（**解析错，非语义**）。⇒ 改用纯语义突变 `{{- if false }}` 才得干净隔离。**教训：变异必须「可解析/可编译」，否则红是假象**（同族 `MEMORY §2 #15`「删臂 ≠ 语义突变」）。

### 76.3 ⚠️ 任务书勘误（**lead 派工路径/行号未自核**，agent 纠正）
- 相对路径：我写 `filepath.Join("..","..","templates",…)` —— **少一层**；包目录 `internal/render/v2` 上溯**三层**才是 repo 根，正确为 `../../../templates/<name>`。
- 行号：我写 `vue.v2 form.vue.jet:102` / `list.vue.jet:24`；实际 **`:103` / `:23`**（`vue-cap.v2` 为 `:95` / `:19`）。行号源自 §74.3 的**转述**（二手，`MEMORY §2 #13`）。
⇒ 又一次印证 `MEMORY §4`「**lead 写进 prompt 的路径/行号必须先自核**」。本批因在任务书里给了「**按内容定位、不按行号**」的指示，故未致返工。

### 76.4 边界（⛔ 不得外推）
真模板轴**仅** `ps:blocks` / `ps:compose` 两条分支上门控；真模板的**其它分支**（stats / breakdowns / derive / 地址列 `cell:`）**仍在真模板轴上无门控**（超本批范围，已在报告 §7 登记）。

### 76.5 下一步
1. **S3d 剩余**：`ps:interaction` / `ps:overlay`（**预存 v2 缺口，v1 亦未落地**）—— 是否纳入 S3d 前置需 owner 定。
2. 清 §3 剩余待裁项（如 #6 校验基准「page.Fields vs 实体字段集」）。
3. 执行 v1 删除 **D1–D4**（A→B→C 分批，⛔ 不得一次删完）。



---

## §77 ✅ 第 55 轮（`R55`）—— 三批收口（删 v1 前置复验 · `PRES-002` 基准量化 · 真模板轴扩展）

**开工锚点** `HEAD = 07d8d02`；批次代号 `r55-*`，全部路径限定提交，⚠️ `internal/conformance/targetlayer.go`（兄弟会话在途 `M`）与 `.zip` 全程**排除**。

🔴 **派发策略（lead）—— ⛔ 故意未派删除批**：落回仓库事实后发现三处硬伤：① `S3d-cutover-plan.md §5` 的 6 项前置门撰写于 **2026-10-11**，状态未更新（`MEMORY §2 #13`「前置条件有保质期」）；② 🔴「**A→B→C**」存在**编号歧义**；③ `R48-s3d-deletability.md` 全部实测锚点 `a693449` 已落后 HEAD 多轮（R49–R54 动过 `wire.go`/`tir2`/v2 载体）。删除**不可逆** ⇒ 本轮 = **2 只读取证 + 1 纯测试**（零风险、零域冲突）。

### 77.1 批 A `r55-delete-prec` ⇒ `f425a7f`（`reports/R55-delete-prec.md`）

**Q1 六项前置门今日状态**：**已闭合 2 · 仍未闭合 4 · 前提已失效 0**。
- ✅ **#1 已闭合**：v2 闭集机制级负例 4 条俱在（`closedset_v2_mechanism_test.go:38/67/93/115`），`47e5d25` 为 HEAD 祖先（`git merge-base --is-ancestor` 通过）。
- ✅ **#6 已闭合**：`internal/pattern/merge.go`（`0511476`）与 `conformance/targets.yaml`（`94d035f`）均已入库、工作区干净，二者均为 HEAD 祖先。⇒ 计划里「同域」的担忧**不成立**（`merge.go` 在 `internal/pattern/`，B 批不触及）。
- 🔴 **#2 仍未闭合，但已登记「不阻断」**：`conformance/targets.yaml:71-78`（`scenarios:false` + `required:true`；⚠️ 计划写的 `:40-47` **已漂移**）· `targetlayer.go:180` 仍 `if entry.Scenarios`（整块 T2 不执行、pass/skip 皆不记）· **`gap.md:552` = GAP-008「open（已登记，不阻断 S3d）」** · `R44-s3d-gate-dossier.md:29` 复核「按设计不阻断」⇒ **卡 owner（须明示）**。
- 🔴 **#3/#5 仍未闭合 = 缺「今日」实跑证据**：最近有档锚点是 `7a9b00a`（`DECISION-JOURNAL.md:188`：T0 50/T1 20/T2 15，0 skipped），距 HEAD **82 个提交**，其间切片 A–D 改了 v2 前端投影 ⇒ **当时的绿不构成今日的绿**；本批**未跑**（`targets.x6` 含真实 Laravel 构建，~1h18m）。
- **#4 部分闭合**：「回归 = 0」有档（`S3b-laravel.md:105` 等）；**「待补缺口」未全关** —— `S3b-laravel-cap.md:35` 的 **migration 关键词索引**仍在 `PROGRESS.md:63` 待派发表。

**Q2 断链复验（探针 `go build` 实测 @`07d8d02`）**：**D1/D2/D3/D4 全部仍成立**，且 **R49–R54 未给 v1 面新增任何消费者**（三手段复验：`internal/tir` 外部面恒 **8**、`internal/render/pipeline` 恒 **1**）。
| 面 | 探针结果 | 行号漂移 |
|---|---|---|
| D1 `render/pipeline` | `D1_EXIT=1`，唯一外部 importer 仍 `compile.go:23` | 无 |
| D2 `pass` 8 文件 | `D2_EXIT=1`，5 断点**全在 v1 路径** | `130/578/588/592/628` → **`130/611/621/625/661`**（`runPasses` 抽为独立函数使然） |
| D3 `internal/tir` | `D3_EXIT=1`，首断点仍 `pass/documentflow_lower.go:8` | 级联层部分漂移（`compile.go:58-59`→**`:61-62`**；`runner.go:747/902`→**`:757/912`**） |
| D4 v1 模板 4 目录 | **`D4_EXIT=0`**（零输出） | 无（仍 96+100+59+64 = **319 文件**） |

🔴 **Q2 新发现 —— 拦下一个「照抄会破 v2」的硬错误**：`S3d-cutover-plan.md §3.1` 的 **`internal/pass (24)` 删除清单与仓库事实冲突**。`internal/pass` 是**混合包**，不是 v1 包：**8 个 v1 专属 + 18 个共享**（`ls internal/pass/*.go` 实测 **26** 个 `.go`；⚠️ agent 报告 §79 写「8 + **22** 个共享」是**笔误**，我已按 `ls` 纠正为 **18**）。关键证据（**我已独立核实**）：`compile.go:266` 的 `pass.BuildInputContract` **在 `runV2` 内**（`runV2` = `:239`–（`:538` 前）；`git show HEAD:internal/compile/compile.go | grep -n '^func '` 实测）⇒ **照抄 24 清单删会破 v2**。**必须采用 R48/R45 的 8 文件清单**。同族误诊：计划 §3.2 说 `cmd/scc/analytics.go:15` 要「删 `internal/pass` import」——**实测它只用共享符号 `BuildInputContract`，本批无需改动**（`conformance/{runner,analytics,analytics_artifacts}.go` 同理）。
> 补充独立证据（我另跑）：`compile.Check`/`compile.Normalize` **不是 v1 专属** —— 它们被 `cmd/scc/main.go:113/125/158` + `conformance/runner.go`（**12 处**）+ `conformance/{analytics,analytics_artifacts}.go` 大量消费 ⇒ `pass.{RelationPass,ExpandPass,NormalizePass}` 必须保留。这**支持** 8 文件清单。

**Q3 消歧（🔴 推翻 lead 旧表述）**：定义出自 **`PROGRESS-ARCHIVE-R1-R5.md:1004` §16.2**，原文逐字：
> 「**为什么不能一次删完**：… 一次批里同时做「**翻默认 + 删代码 + 改名**」，任一环出问题都无法定位是哪一步造成的。」
⇒ **A = 翻默认管线（已完成）· B = 删 v1（单批）· C = 改名（单批）**；「⛔ **不得一次删完**」= **不得把 B 与 C 合并成一批**，⛔ **不是把 D1–D4 拆成三批** —— ⚠️ **我此前在派发说明里的解读有误，此处纠正**。（另：`R44-s3d-gate-dossier.md:169` 有**另一套映射**且顺序相反，已被计划取代；`R8-B-batch-decision.md:88` 的 A/B/C 是「三选一选项标签」，完全不同用法。）

### 77.2 批 B `r55-pres002-basis` ⇒ `7be3a08`（`reports/R55-pres002-basis.md`）—— **`§3 #6` 严重性降级**

行号我已独立核实：v1 基准 = `known[view.Entity]`（**实体级**并集：`spec.go:354-369` 构造 / `:380` 取值 / `:385-389` 校验）；v2 基准 = 本页 `page.Fields`（`spec_v2.go:173-176` 建 `byName` / `:181-191` 报 `PRES-002` 并 skip）。

**三条实质修正（原表述因此过强）**：① 分歧**只限 form 字段**（compose 两轨同基准 `spec_v2.go:79`）；② 该形态**零真实语料**（3 个已提交 `presentation.yaml` + 全部内联 PS，三种独立手段复验）；③ 🔴 该形态在 **v1 完整 CLI 同样 `exit=1`**（渲染报 `field_init.` 空类型）⇒ **不存在「v1 能端到端交付、v2 却拒绝」的输入**；v1 的「通过」**仅止于 `presentation.Project` 单点**（`spec.go:466` 注入零值 `tir.PageField{}`）。⇒ **fail-closed 代价 = 0**。

🔴 **lead 纠正 agent 一处提法（`MEMORY §2 #10`「给结论前先读比较函数源码」的同族）**：报告把「**普通列** v2 比 v1 更松」（`spec_v2.go:147` 静默跳过 vs `spec.go:397` 报错）列为「待 owner 裁的**口径不一致**」。**核源码后不成立** —— `spec_v2.go:103-111` **逐字**写明该不对称是**有意设计**：v1 的列校验拿**实体字段集**，而 v2 的 `page.Columns` 只装**本页实际显示的列**，合法实体字段可能不在本页 ⇒ fail-closed 会把「本页不显示」误报成错误。⇒ **是有文档的设计差异，不是缺口**，不进「统一口径」待裁项。

### 77.3 批 C `r55-realtemplate-rest` ⇒ `d2a4583` + `071afce`（`reports/R55-realtemplate-rest.md` + 测试）

- **交付**：真模板轴 **4 新 gate**（两 target `vue.v2`+`vue-cap.v2`）：`TestRenderRealTemplateListStats` / `ListBreakdowns` / `FormDerive` / `AddressColumnCell`。断言**具体到产物字面量**（`<div class="stat-bar">`、`const bd_by_state_label = '状态'`、`await deriveCustomer(Number(id.value), action)`、`{ key: 'lead', label: '线索' }`）+ **负向断言**（地址列**不得**出现 `row.name_line1`）。
- **承重证明**：4 gate 各做一次**可解析**语义突变（`{{ if X }}` → `{{ if false }}`，规避 R54 踩过的 `{{/* */}}` 解析坑）⇒ 目标 gate 红、**其余 gate 全绿**（隔离成立）；四模板 sha256 回基线；**20 包 0 FAIL**。
- ⚠️ **边界（lead 认可并登记，⛔ 不得外推）**：`derive` 的 `vue-cap` 分支是**直接设 IR 触达真实模板分支**（因 `templates/vue-cap.v2/target.v2.yaml` 声明该 lowering **未 landed**）⇒ **不证明生产链路会产出**（同族 `MEMORY §8`「模板文件 ≠ 视图模型」）。真模板轴现覆盖 **6 条**（R54 的 blocks/compose + 本批 4 条）；`list` 的 `HasSelection`/`CollectionActions`/`RowCommands`/行级前置门/`Emphasis` **仍无门控**。

### 77.4 下一步（⛔ 需 owner 放行才能动 B 批）
1. 🔴 **请 owner 放行 B 批（删 v1，单批，不可逆）** —— 前置门已复验，清单已修正为 **8 文件版**（§77.1 新发现）。
2. **B 批两处引用点取舍**（§3 #14）：`negativepatch`/`traceability_test` 随删 vs 迁移为 v2 断言；`runner.go:757/912` 的 `compile.LowerOnly`（**与 `GAP-011` 同源**）。
3. `crm-gin` T2 空洞（`gap.md:552` 已登记「不阻断」）须 owner **明示**；`ps:interaction`/`ps:overlay` 是否纳入 S3d 前置。
4. 若需补前置门 #3/#5 的今日证据：`regress.sh conformance targets.x6`（~1h18m，需容器）。
5. **可选补取证（本批未覆盖的空白）**：`internal/pass` 其余 18 文件里是否有「只被 v1 路径消费」的**孤儿**（8 文件清单只保证「构建不断」，**不保证「v1 全清」**；Go 不报包内无引用）。
6. **B 批本身的未验项（动手时的判据）**：组合删除后 **v2 产物是否逐字节一致**、删除后 **conformance 是否全绿** —— 本批只测了「单面删除的构建断点」。

---

## §78 ✅ 第 56 轮（`R56`）—— **v1/v2 功能平价对账**（owner 直问「v1 特性是否已被 v2 涵盖」）

**背景**：owner 直接提问「v1 具备的特性和功能都已经被 v2 涵盖或替代了吗？」。落回仓库事实后发现**没有**权威矩阵——最接近的 `reports/R8-v1-deletion-closure.md` 是 **A 批时代 @`8159049`** 的量化（已过 R9–R55）⇒ 派 `r56-v1v2-parity`（只读取证）补这份缺失的矩阵。
**交付**：`79c8bfa`（仅 1 文件：`reports/R56-v1v2-parity.md`，268 行）。

### 78.1 结论三分层

| 层 | 判定 | 依据 |
|---|---|---|
| ① **结构/管线替代** | ✅ **成立** | 默认管线已翻 v2（`cmd/scc/main.go:33`）；v1 D1–D4 可独立删（R55 探针）；v2 链（`internal/lower`/`tir2`/`render/v2`/`pattern`）独立完整 |
| ② **能力覆盖** | ⚠️ **大部分覆盖，非全部** | **`internal/pass` 4 个 v1 文件的 4 项语义均已迁入 v2**（`lower.go`→`internal/lower/lower.go`；`documentflow_lower.go`→`internal/lower/documentflow.go`；`field_expand.go`→`internal/lower/composite.go`；`multicompany_lower.go`→`internal/lower/endpoint.go:78-81`）。receipt 硬编码 hook（`documentflow_lower.go:126`）**无 v2 同名载体**，但功能由 **RFC-0021 声明式 accumulate effect** 替代（`92fce5c`，消费点 `internal/render/v2/context_actions.go:294-315`）⇒ ✅ 能力等效替代（范围更宽）。**仍缺**：gin T2 空洞（GAP-008）· `ps:interaction`/`ps:overlay` 两项 pending · **render/pipeline 与 templates 词条「未逐条比对」** |
| ③ **验证覆盖** | ⚠️ **部分** | R8 的 20 断言点：**9 已补 v2 / 11 仍走 v1**（§78.2） |

**v1 `tir` 33 个专属类型**：**32 个有 v2 分组对应物**，仅 `TransitionHook` 无同名载体（功能由 RFC-0021 替代）。

### 78.2 🔴 Q2 —— R8 的 20 断言点今日账目（**9 已补 / 11 仍 v1**）

- **已补 v2 的 9 个**（`runner.go:163` 注释逐字「**Replaces the v1 `compile.LowerOnly`**」）：`positive.backend_projection`(`:183`) · `positive.frontend_projection`(`:187`) · `level2.backend_projection`(`:325`) · `level2.frontend_projection`(`:329`) · `level2.procurement`(`:442`) · `level2.unit_conversion`(`:512`) · `level2.lifecycle`(`:582`) · `x6.backend_projection`(`:736`) · `x6.data_projection`(`:795`)——全部走 `runV2Sample` + v2 golden（`:1229-1272`）。
- **仍走 v1 的 11 个**：`x6.frontend_projection`（`runner.go:757` `compile.LowerOnly`；**留 v1 是 golden 取舍未决**，非载体缺口）+ 10 个 `x6.negative.*`（`runner.go:912` + `:879-890` 内联表）。
- ⚠️ **唯一语义分叉点**：`positive.backend_projection` 的 `source:` 追溯轴（level-1 后端 golden **198 处**）**无 v2 等价物**（`runner.go:166-170` 自述）——本批**未量化**该轴损失面。
- **无「不可判定」项**：20 点今日均有确定归属。

### 78.3 GAP-011 / 013 / 014 重估（登记于 2026-10-12；此后切片 A–D 已落地）

- ✅ **GAP-011 的「载体缺失」半已闭合**：5 类语义（compose / emphasis / label 覆盖 / 表单顺序 / blocks）**今日均到达 v2 frontend IR** —— `internal/compile/testdata/v2ir/conformance-presentation-x6/frontend.ir.v2.yaml` 逐字含 `type: compose` + `format`/`parts`/`cell_expr`（`:24-30`）、`emphasis`（`:18`/`:25`）、`blocks`（`:48`/`:72`）；**lead 独立核实该 golden 内容成立**。仍 open 的**只是** `x6.frontend_projection` 的 golden 取舍（§3 #12，低）。
- ⚠️ **GAP-013 仍成立**（形态未变）：10 负例今日完整且在拦；删 v1 后 `:912` 被删 ⇒ **变红**（**正确信号**；源码 `:857-877` 明写「become RED when v1 is deleted」，⛔ 拒绝改写成「断言 v2 不报错」）。
- 🔴 **GAP-014 = 比原命题更强的发现（本轮最大价值）**：那 6 条 `generated_target` 的**具名断言消费者从未存在**——
  - `internal/conformance/negativepatch.go:25` 定义 `testTypeGeneratedTarget = "generated_target"`，**全仓零使用点**（`loadPositivePatchCases:236` 只筛 `testTypePositivePatch`）；
  - **lead 独立复核（比 agent 更精确）**：6 个 id 中 **5 个在 `*.go` 里零命中**，仅 `presentation.compose_column` 出现在 `negativepatch_test.go:391`（manifest 加载器**夹具**，非断言）；
  - 🔴 **而 `conformance/extensions/presentation.x6/manifest.yaml:20-23` 的注释逐字声称「the runner asserts them against goldens it compiles itself」** ⇒ **注释制造了「已被断言」的假象，具名映射并不存在**（注释 stale，须一并修）；
  - ⇒ 形态判定：这 6 条**既不 `recordPass` 也不 `recordSkip`** ⇒ **「账面全绿而闸门从未建过」**（比 GAP-014 原文「闸门消失但账面全绿」更强：不是删 v1 才消失，是**今天就不存在**）。

### 78.4 📌 `skipped = 0` 是**必要非充分**条件（本轮方法论结论，写入纪律）

`00-decisions.md:215`「切换必需验证 skipped 必须为零」。但 `SkippedCheck{Check,Reason,Required}`（`internal/conformance/action_vocab.go`）**只统计被显式 `recordSkip` 的检查** ⇒ **一个既不 pass 也不 skip 的检查对指标贡献 0**（GAP-008 的 gin T2、GAP-014 的 6 条）⇒ **该指标无法区分「全部执行且通过」与「部分从未执行」**。
⇒ **验证「切换必需项」须同时核三项**：① `skipped = 0` ② **每一项都能找到 `recordPass` 的 `文件:行号`** ③ 该 `recordPass` 的比较点**确实断言了它声称断言的属性**。

### 78.5 ⚠️ 本批明确「未做」（⛔ 不得外推）

1. **`internal/render/pipeline`（v1 11 非测试文件）的逐分支能力比对未做** —— 只给结构对照（v2 按 emitter `go.go`/`js.go`/`php.go` + `context_*.go` 分解，结构超集）⇒ **「v2 覆盖 v1 全部渲染能力」未确证**。
2. **4 套 v1 target vs 5 套 v2 target 的词条逐条比对未做** ⇒ **「v2 严格覆盖 v1 能力面」未确证**；且**已知一条反例**：`templates/laravel-cap` 的 **migration 关键词索引在 v2 模板丢失**（`PROGRESS.md:63` 待派发）。
3. **`targets.x6` / acceptance 未跑**（遵纪律；~1h18m + 容器 + 137 风险）⇒ Q4 的 #1/#2/#3/#5 今日状态只能记「**无今日证据**」。
4. `baselines/`（`baselines/led-erp-handwritten/**`）**今日零 Go/脚本消费者**（唯一引用是 `shared/acceptance/led-erp-otc.yaml:92` 注释）⇒ 是否删除**卡 owner**（R44 §5 决策 3）。

### 78.6 lead 独立复核（⛔ 未采信自述）

| 复核项 | 结果 |
|---|---|
| 提交卫生 | ✅ `79c8bfa` **仅 1 文件**（报告 268 行）；`targetlayer.go` 仍 `M` **未被触碰** |
| 「9 已补 v2」 | ✅ `runner.go:163` 注释逐字「Replaces the v1 `compile.LowerOnly`」+ `runV2Sample` 调用 |
| 「11 仍走 v1」 | ✅ `runner.go:757`（x6.frontend）+ `:912`（10 negative）确仍调 `compile.LowerOnly` |
| **GAP-014 零消费者** | ✅ **两种独立手段一致**（Grep 工具 + `/usr/bin/grep -rnE`）；且我**比 agent 更精确**：5/6 个 id 在 Go 里**零命中** |
| GAP-011 载体已闭合 | ✅ v2 golden 逐字含 compose/emphasis/blocks（行号见 §78.3） |
| 🔴 反向发现 | `manifest.yaml:20-23` 注释声称「runner asserts them against goldens it compiles itself」⇒ **与「零消费者」直接矛盾**，注释为 stale |

### 78.7 对 owner 提问的直接回答

**「v1 具备的特性和功能都已被 v2 涵盖或替代了吗？」—— 分三层，答案不同**：
- **① 结构/管线层：是**（v2 已是唯一默认管线，v1 无外部消费者，可独立删除）。
- **② 能力层：大部分是，但不是全部** —— 4 项 pass 语义 + 33 个 `tir` 类型（32 有对应物）均已迁入；**未涵盖**的是 gin T2（预存）· `ps:interaction`/`ps:overlay`（**v1 亦未落地**，不构成「v1 被替代」）· **`render/pipeline` 与 `templates` 词条面「未逐条比对」**（+ 已知 1 条反例 migration 索引）· `baselines/` 零消费者。
- **③ 验证层：不是** —— 20 断言点中 **11 个仍走 v1**（删 v1 即消失或变红）；**6 条 `generated_target` 今天就是空账**。

### 78.8 下一步

1. 🔴 **GAP-014 的 6 条 `generated_target` 处置** → 新增待裁项 **§3 #15**；manifest `:20-23` stale 注释须一并修。
2. B 批放行仍需 owner 明示（§3 #13）；本批**新增**放行前置：**§78.4 的三项判定**须逐项过一遍。
3. 可选补取证：`render/pipeline` 与 `templates` 的**逐分支 / 逐词条**能力比对（本批未做，是「未涵盖」清单里的唯一未量化项）。

---

## §79 🔄 第 57 轮（`R57`）—— owner 裁决「**v1 冻结 + 等放心条件闭合后再删**」+ 两批派发（2026-10-14）

### 79.1 owner 裁决（本轮直接指令）

> 「v1 不需要继续完善和修改，但当可以放心删除 v1 时再删除。」

**判读（写入纪律）**：
1. 🔴 **v1 冻结**：⛔ 不再向 v1 投入任何「完善 / 修改」—— 含 `internal/tir` · `internal/pass` 的 v1 8 文件 · `internal/render/pipeline` · `templates/{laravel,laravel-cap,vue,vue-cap}`。
2. ✅ **允许且必要**：**在 v2 侧补齐断言** / 让 v1 断言**迁移后仍有承重** —— 这**不是**「完善 v1」，而是「为删除做准备」。
3. ⛔ **删除动作不放行**（撤回 §3 #13 原「请放行」的请示）⇒ 改为**先闭合「放心」条件**，再删。
4. 「不放心」的具体来源见 §3 #13 的拦路石表。

### 79.2 本轮派发（2 批，零域冲突）

| 批 | 性质 | 核心任务 |
|---|---|---|
| `r57-neg-v2-probe` | **探针实验**（改动只在 `/tmp` 隔离副本；主 worktree 零写入） | 🔴 **实验 A（关键）**：把 `runner.go:912` 驱动的 10 个 `x6.negative.*` 改指 **v2 入口**，实测**是否仍变红**（即 v2 的 PS 载入+校验是否产生同样的 `PRES-001/002/003`/`PRES-PROJ-001`）。**背景**：切片 A–D 后 **v2 已读 `presentation.yaml`**（`compile.go:303/314/355`）⇒ GAP-011/013 的原前提「v2 不读 PS、10 负例静默」**可能已失效**。**实验 B**：`x6.frontend_projection`（`:757`）切 v2 golden + **承重突变**验证 |
| `r57-delete-readiness` | **只读取证** | Q1 **§78.4 三项判定审计**（「切换必需验证」逐项核 `recordPass` 的 `文件:行号` + 比较点）· Q2 **GAP-014 四方案代价表**（补断言 / 降级 `status` / `excluded:`（⚠️ 先核 `extensionManifest` 能否解析该键）/ 只修 stale 注释）· Q3 **「可以放心删除 v1」完整判据清单**（分三类：v1 侧要删的 / v2 侧要补的 / 两边都欠的）· Q4 `internal/pass` 另外 18 个共享文件里是否有**只被 v1 消费的孤儿**（R55 §77.4 #5 的未覆盖项） |

### 79.3 ⚠️ 为什么先做「实验 A」而不是直接补 v2 断言

`R56` 只证了「10 个负例今天靠 **v1** `compile.LowerOnly` 在拦」（`runner.go:912`），**从未测过**「改指 v2 后它们会怎样」。而切片 A–D 把 `presentation.LoadFromDir` / `ProjectV2` 接进了 `runV2` ⇒ **v2 现在会执行 PS 载入与结构校验**，那 10 个负例期望的 `PRES-001/002/003`/`PRES-PROJ-001` **可能本来就会在 v2 下产生**。
- 若**仍变红** ⇒ 这 10 个（+ `x6.frontend_projection`）只需**改指向**，**11 个断言点即可安全切换**，GAP-013 在 v1 删除前就闭合（且⛔ 不改写断言、不降标准 ⇒ 合规于 GAP-013 的禁令）。
- 若**某例不变红** ⇒ 逐例定性「v2 为什么不产生该码」，那部分才需**在 v2 侧补校验**（属「v2 侧要补的」，不是「完善 v1」）。
⇒ 这是**用一次实验替代一整批猜测**，且**必须在 v1 在位时做**（删掉 v1 就失去对照）。

### 79.4 下一步

1. 两批回来后 lead **独立复核**（换口径，⛔ 不采信自述）⇒ 收口到 `§80`。
2. 按 `R57-delete-readiness` 的判据清单把拦路石**逐项标 `已闭合 / 可派发 / 卡 owner`**，再向 owner 请示。
3. 仍待 owner 明示：① `crm-gin` T2 空洞（`gap.md:552`）② **GAP-014 的 6 条处置（§3 #15）** ③ `ps:interaction`/`ps:overlay` 是否纳入前置 ④ `baselines/` 是否随删。

---

## §80 ✅ 第 57 轮（`R57`）收口 —— 探针实验 + 判据清单（2026-10-14）

### 80.1 批 A `r57-neg-v2-probe`（探针实验）⇒ `7df64b8`（`reports/R57-neg-v2-probe.md`）

**实验 A（关键）**：10 个 `x6.negative.*` 改指 v2 入口（`compile.Run` + `PipelineV2`，因 `runV2` 是私有且无 `LowerOnly` 的 v2 版）后逐例实跑（探针测试 + runner 两级）：

| 结果 | 例数 | 例 |
|---|---|---|
| ✅ **仍产生期望码** | **7** | `unknown-field`/`duplicate-view`/`wrong-bir-field`/`invalid-emphasis`/`format-parts-mismatch`/`duplicate-group-field`/`groups-fields-mismatch` |
| ❌ **v2 静默（零诊断、exit 0、发布输出）** | **2** | `wrong-app`（`PRES-003` 无 v2 生产者）· `wrong-entity`（`ProjectV2` 遍历 `frontend.Pages`，**无 page 的实体从不被访问**） |
| ⚠️ **红但码不同** | **1** | `restricted-field`：v2 报 **`PRES-002`**（`spec_v2.go:183` 表单字段校验）而非期望的 `PRES-PROJ-001`（唯一生产者在 v1 `projection/projection.go:220`） |

- ⛔ **直接把 `runner.go:912` 换成 v2 入口 NOT GREEN**（3 例失败）⇒ **不存在「只改指向」就闭合 GAP-013 的改动**。
- 🔴 **推翻一个旧前提**：`runner.go:852-855` 的注释仍写「v2 静默是因为 **`runV2` never opens presentation.yaml**」—— **今日不成立**。`compile.go:303` 的 `presentation.LoadFromDir` 在 `runV2` 内运行，`:307-310` 令 PS 诊断**构建致命**，`:355` 的 `ProjectV2` 还做页面字段交叉校验。**这正是 7/10 恢复变红的原因**（同族：`gap.md` GAP-011 的「v2 管线根本不读 `presentation.yaml`」亦已过期）。

**实验 B**：`x6.frontend_projection`（`runner.go:757`）切 v2 golden **可行且承重** —— 最小 diff = `:757-763` 换成 `backendSample.compare("frontend.ir.v2.yaml")`（复用 `:729` 已算好的 v2 样本）⇒ `presentation.x6` 整套 **PASS**；**承重证明**：env 门控禁用 `compile.go:355` 的 `ProjectV2` ⇒ 该断言**变红**（`v2 golden drifted for frontend.ir.v2.yaml`），撤除突变回绿（双向可复现，隔离性已核）。

### 80.2 批 B `r57-delete-readiness`（只读取证）⇒ `ed32be2`（`reports/R57-delete-readiness.md`）

- **Q1 三项判定审计（13 项，独立回源码核 `recordPass`/`recordSkip` 调用点）**：**② 为「无」的 4 处** = **B**（S3-0 行为矩阵 = 人审文档，无 Go 载体）· **C**（acceptance 用脚本退出码，不在 Go `recordPass` 计数内）· **D**（`crm-gin` T2，`scenarios:false` ⇒ 整块不进入）· **G**（6 条 `generated_target`）。其中 **D 与 G 是「数字上满足 skipped=0 但断言根本不存在」**（同型「绿而空」）；**删 v1 后变红** 2 项（E4 `x6.frontend_projection` · F 10 条 `x6.negative.*`）；**③ 存疑** 2 项（E4 断言的是 **v1 产物** · E5 断言的是 **v2 基线**而非 v1 PS 授予并集）。
- **Q2 GAP-014 四方案代价**：**① 补具名断言 —— 5 条可补**（`compose_column`/`emphasis`/`form_order`/`form_groups`/`backend_crop`，对应语义**已在 v2 golden 内**，无新载体）；**`data_projection.derived` 不可直接补**（golden 是分叉的基线形状 ⇒ 硬指向会把「闸门从未建过」升级为「闸门建错语义」，**比现状更坏**）。⚠️ 补 `recordPass` 会**移动 conformance 计数**，须权衡 `runner.go:176-179` 记的「下游读成回归」忌讳。**② 降级 `status` = 零影响**（`manifestTest.Status`（`negativepatch.go:45`）**全仓无读取点**）。**③ `excluded:` = 死 YAML**。**④ 只修注释**不闭合缺口。
- **Q4 孤儿复核**：**整文件孤儿 0**；**孤儿符号 4 个**（全在 `internal/pass/naming.go`，均为转发 `internal/naming` 的薄壳）：`ToSnake`（消费者仅 `documentflow_lower.go:255/275`，**v1**）· `ResourcePath`（消费者仅 `pass/lower.go:254` + `render/pipeline/crud_frontend.go:207`，**均 v1**）⇒ **删 v1 后变死**；`Pluralize` · `Ensure` ⇒ **今日已零消费**。

### 80.3 lead 独立复核（⛔ 未采信自述）

| 复核项 | 结果 |
|---|---|
| 提交卫生 | ✅ `7df64b8`（仅报告 201 行）· `ed32be2`（仅报告）；`targetlayer.go` 仍 `M` **未被触碰** |
| `wrong-app` 静默归因 | ✅ `spec.go:346` 确为 `PRES-003` **唯一生产者**，且落在 v1 `Project` 内 |
| `wrong-entity` 静默归因 | ✅ `spec_v2.go:72-83`：`for i := range frontend.Pages` + `findView` 返回 `nil` 即 `continue` ⇒ **无 page 的实体从不被访问** |
| `restricted-field` 改码 | ✅ `PRES-PROJ-001` 生产者仅 `internal/projection/projection.go:220`（v1 `Derive` 路径；`psdriven.go:135` 注释自述「reported by Derive」）；`spec_v2.go:181-191` 报的确是 `PRES-002` |
| `runV2` 内 PS 接线 | ✅ `compile.go:303` `LoadFromDir` + `:308-310` 致命门 + `:355` `ProjectV2` |
| `naming.go` 4 孤儿符号 | ✅ **两种手段一致**（`grep -rn '\b<sym>('` + `pass/naming.go` 逐函数核）；转发壳性质确认 |
| `Status` 无消费者 | ✅ `.Status` 命中全在 `scenario.go`/`targetruntime.go` 的 **HTTP status**（不同结构体）；`yaml:"status"` 仅 `negativepatch.go:45` 一处 |

### 80.4 📋 「可以放心删除 v1」判据总表（**本轮主交付**）

**结论：v1 侧删除本身结构已就绪（R55 探针 `go build` 已证）⇒ 拦路石不在「删得掉」，而在「删完之后哪些语义无闸门且不变红」**。

| 类 | 项 | 今日状态 | 谁能闭合 |
|---|---|---|---|
| **A. v2 侧要补（真拦路石，4 项）** | **GAP-014 的 6 条 `generated_target`** | 5 条可补（golden 已含语义）；`data_projection.derived` 卡 GAP-012 | **5 条 = 可派发** · **1 条 = 卡 owner** |
| | **GAP-013 的 10 条负例** | **7 条可原样切 v2**；2 条需 v2 补生产者（`PRES-003` app 名比较 / 未知实体校验）；1 条需 v2 补 `PRES-PROJ-001`（或接受改码 `PRES-002`） | **可派发**（v2 侧补 3 个生产者）· 或 **卡 owner**（若选「显式排除」） |
| | **GAP-011 `x6.frontend_projection`** | **实验证可切 v2 golden 且承重** | **卡 owner**（切 vs 保留 v1；代价 = 失去 v1 golden 的 `source:` 追溯轴断言，该轴 v2 无等价物、**未量化**） |
| | **GAP-008 `crm-gin` T2 空洞** | `scenarios:false` ⇒ 整块不执行、不记录 | **卡 owner**（是否接受为已登记；`gap.md:552` 记「不阻断」） |
| **B. 可派发工程量（不卡 owner）** | 5 条具名断言（GAP-014 方案①）· v2 侧补 3 个诊断生产者 · **2 处 stale 注释**（`runner.go:852-855` 的「v2 never opens presentation.yaml」**已被 `R57` 实测推翻** · `manifest.yaml:20-23` 的「runner asserts them against goldens it compiles itself」）· `internal/pass/naming.go` 的 **4 个孤儿符号**（删 v1 时一并清） | — | 可派发 |
| **C. 两边都欠（⛔ 不构成拦路石）** | `ps:interaction` / `ps:overlay` | `internal/lower/lower.go:259-260` 注释逐字「the pre-existing registration, kept」⇒ **v1 亦未落地** | 不阻塞 |
| **D. 仍缺今日实跑证据** | `targets.x6` / acceptance（~1h18m，需容器）· S3-0 行为矩阵 | 「无今日证据」（`R55` §Q1 #3/#5） | 可派发（耗时） |

### 80.5 下一步（请示 owner）

**删除时点 = 3 项 owner 裁决 + 3 项可派发工程量闭合之后**：
1. **owner 裁 3 项**：① `GAP-011` 的 `x6.frontend_projection` 切 v2 golden（实验已证可行且承重）vs 保留 v1；② `GAP-013` 的 3 例处置（**v2 补生产者** vs **显式排除** —— ⚠️ 后者须用**真正生效**的机制，`excluded:` 已证是死 YAML）；③ `GAP-008` `crm-gin` T2 是否接受为已登记 + `GAP-014` 的 `data_projection.derived` 语义（与 GAP-012 同源）。
2. **可派发 2 批**（⛔ 均不碰 v1，合规于 v1 冻结）：① 补 5 条具名断言 + 2 处 stale 注释；② v2 侧补 3 个诊断生产者（`PRES-003` app 名比较 / 未知实体校验 / `PRES-PROJ-001`）—— 若 owner 选「补」。
3. **可选**：补跑 `targets.x6` 今日证据。
4. 上述闭合后 ⇒ 执行 B 批（删 v1，清单以 `R55 §B-1` **8 文件版**为准；⚠️ `internal/pass/naming.go` 的 4 个孤儿符号须一并处置）。

---

## §81 🔄 第 58 轮（`R58`）派发 —— 两个**只读取证批**，为 owner 三项裁决补齐量化证据（2026-10-14）

### 81.1 本轮前提：v1 冻结已生效 ⇒ 可派发面 = 「v2 侧补齐 + 取证」

`R57`（§80）收口后，拦路石已全部量化到「**3 项 owner 裁决 + 3 项可派发工程量**」（`§80.4` / `§80.5`）。
本轮**先做取证再施工**：因为三项裁决里有两项的代价**至今未量化**，盲派施工会浪费 agent 工时。

### 81.2 🔴 派发前的「待派发表」复验 —— 命中 1 项腐化（§2.3 第三次）

| 项 | 复验手段（两种独立） | 结论 |
|---|---|---|
| **「S3b 欠账：migration 关键词索引」**（原 `§2.1` 待派发） | ① `git show HEAD:internal/lower/fields.go \| grep -n Indexes` ⇒ 第 **81** 行有 `tir2.Index{Columns: …}` 生产者；② `git log -S 'tir2.Index{Columns' -- internal/lower/fields.go` ⇒ **`ceed555`**；③ 读 `reports/R25-migration-index.md`（§三逐条归因 / §7.3「40 表 0 不一致」/ §八 文件清单） | ✅ **已闭合 ⇒ 从待派发表移除**（⛔ 旧引用 `S3b-laravel-cap.md:35` 与 `README.md:127` 已过期） |

**同批复验发现**：R25 报告 **§9 有一个从未登记的 owner 待裁项**（v2 模板是否补 `unique` 分支与索引名后缀）⇒ 已登记为 **§3 #16**。

### 81.3 本轮派发（2 批，**均只读**，故零域冲突、主 worktree 零写入）

| 批 | 性质 | 核心任务 | 服务的裁决 |
|---|---|---|---|
| `r58-a-gap014-gap011` | **只读取证**（突变实验在 `git worktree add --detach /tmp/r58a` 内） | **A（核心）**：6 条 `generated_target` 声称的语义，**今天到底被哪条断言钉住** —— 逐条给「载体 file:line + 比较点 file:line + **语义突变实测**（红/绿）+ 结论（已承重/零承重/不可补）」。🔴 针对 `PROGRESS §3.1` 的警告（`ps:emphasis` 承重突变时 `TestV2IRGolden` 不红）判「**语义在 golden 里 ≠ 有会变红的闸门**」。**B**：量化 `GAP-011` 的代价（v1 frontend golden 的 `source:` 块**出现次数** + 它唯一断言的信息 + 「切 v2 会漏掉哪类真实缺陷」）⇒ §80.4 记该项**「未量化」** | **§3 #15**（GAP-014）· **§3 #12/#14**（GAP-011） |
| `r58-b-gap013-producers` | **只读取证**（施工单 + 影响面，⛔ 不改码） | 对 `wrong-app` / `wrong-entity` / `restricted-field` 三例逐例给：① 确切插入点（file:line + 现有相邻片段）② **号位取舍**（查映射表确认 `PRES-003`/`PRES-PROJ-001` 的 Reserved/Active 与 raiser + `analysis_codes_test.go:154` 的翻转强制）③ **影响面**（哪些 golden/语料需重生成 + 三类 regen env 名 + **conformance 计数会不会移动**）④ **独立复核**「`excluded:` 是死 YAML」并找他真正生效的排除机制 ⑤ 两条路的**可执行施工单** | **§3 #13**（GAP-013） |

### 81.4 为什么这两批是「只读」而不是直接施工

1. **三项裁决的代价未量化**：`GAP-011` 的 `source:` 轴代价 =「未量化」（§80.4）；`GAP-014` 的 5 条「语义已在 v2 golden 内」是**前一轮的静态结论**，而 §3.1 已记载一条**反例**（`ps:emphasis` 突变不红）⇒ 必须先实测「会不会变红」才能定「补断言是不是白补」。
2. **纪律匹配**：台账 §2 第 18 条同族② —— 「只读批的**否定结论**价值不打折 ⇒ 派实现批时给**阶段 0 不可行即停**的出口」。本轮把出口前置成整批性质。
3. **`v1 冻结`**：本轮⛔ 不碰任何 v1 文件；突变实验全部在**隔离副本**内做 ⇒ 合规。

### 81.5 反循环设计（写进两个 prompt 的硬约束）

- 每批声明**停止条件**（任务项全部给出结论 + 报告写完即停，不深挖相邻议题）。
- 单条任务 **15–20 分钟无实质进展即跳过并如实登记**；整批上限 **45–50 分钟**。
- ⛔ 「构建失败不构成承重证明」；⛔ 不为凑结论反复重试。
- 报告上限 200–250 行；对 main 只回 **≤30 行摘要**（含关键 file:line）⇒ **root 上下文保持简短**。

### 81.6 下一步

1. 两批只读报告回来后 ⇒ lead **换口径独立复核**（⛔ 不采信自述）⇒ 收口到 **§82**。
2. 按复核结果把 `§80.4 B` 的可派发工程量**逐项转施工单**（⚠️ 施工前先取 owner 的 3 项裁决）：
   - 5 条具名断言（若 R58-A 判「零承重」）——⚠️ `recordPass` 会移动 conformance 计数（`runner.go:176-179` 的既有忌讳），须先定「新增 check ID」还是「折入既有 check ID」。
   - v2 侧补 3 个诊断生产者（若 owner 选「补」）。
   - 2 处 stale 注释（`runner.go:852-855`「v2 never opens presentation.yaml」**已被 `R57` 实测推翻** · `manifest.yaml:20-23`「runner asserts them against goldens it compiles itself」）。
3. 施工闭合后再跑 `targets.x6` / acceptance **今日证据**（否则证据会被后续改动再次作废）。

---

## §82 ✅ 第 58 轮（`R58`）收口 —— 两批只读取证 + owner 三项裁决 + 第 59 轮派发（2026-10-14）

### 82.1 批 A `r58-a-gap014-gap011`（只读取证）⇒ `reports/R58-a-gap014-gap011.md`

**核心翻转（与 §80.4 的预期相反）**：`GAP-014` 的 6 条 `generated_target` **条目本身**确是死注册（实测 77 checks 中这 6 个 id **0 命中**），**但它们声称的语义今天 6/6 全部被别的活闸门钉住，无一条「零承重」**：

| 语义 | 比较点 | 突变实测 |
|---|---|---|
| `compose_column` / `form_order` / `form_groups` | v1 `runner.go:761` + v2 `v2_ir_test.go:104` | **红/红**（共享 helper 一改两闸门同红） |
| `emphasis` | 同上 | **绿/红**（红在 `TestV2IRGolden/conformance-presentation-x6`） |
| `data_projection.derived` | `x6.positive_patch…p3_l2_read_keys_and_view_modes`（`negativepatch.go:353/:513`） | **红/绿**（红在该 positive_patch） |
| `backend_crop` | v2 `backend.ir.v2.yaml:70-71` | **红/红**（纯 golden 漂移） |

⇒ **形态 = 「同一语义被重复/错位登记在死条目上」，不是「闸门从未建过」** ⇒ 最小改动 = **删这 6 条死条目**（或改写成指向活闸门的指针），**不需新增任何断言**。已登记为 **§3 #17**。
🔴 **同时更正 §3.1**：`ps:emphasis`「只有一条判别轴」**已过时**（`3e4a046` 把 x6 样本登记进 `TestV2IRGolden`，且该 PS 有**普通列** emphasis）⇒ 判别轴今日 **≥3 条**。
**`GAP-011` 代价量化（§80.4 记的「未量化」至此闭合）**：切 v2 的**唯一可量化代价 = 12 个 `source:` 溯源块 / 1 个唯一 PS 溯源点（`expected/frontend.ir.yaml:34`）/ 0 个 v2 等价物**；**未发现用户可见且只有 v1 `source:` 轴能捕的缺陷** ⇒ **切换零语义损失**。已更新 **§3 #12**。

### 82.2 lead 独立复核（⛔ 未采信自述，换口径）

| 复核项 | 手段（与 agent 不同口径） | 结果 |
|---|---|---|
| `conformance-presentation-x6` 是否真被登记进 `TestV2IRGolden` | 直接读 `internal/compile/v2_ir_test.go` | ✅ `:63` `samples := []v2GoldenSample{` … `:73` `name: "conformance-presentation-x6"` |
| 该夹具是否真有**普通列** emphasis | 读 `conformance/extensions/presentation.x6/input/presentation.yaml:13-22` | ✅ `customer.list.default` 的 `- name: name`（**无 `kind: compose`**）带 `emphasis: secondary`；相邻 `identity` 列才是 `kind: compose` ⇒ §3.1 原述确已失效 |
| `PRES-003`/`PRES-PROJ-001` 的号位状态 | 直接读 `internal/diagnostic/codes.go:240-241` | ✅ 两码均 `StatusActive` ⇒ **确认无需 `Reserved→Active` 翻转**（派发 prompt 原述「翻转强制」不成立，agent 已正确纠正 = lead prompt 笔误） |
| 6 个死 id 的「零命中」 | `/usr/bin/grep -rl <id> --include='*.go'` 逐个跑 | ✅ `form_order`/`form_groups`/`backend_crop` = **0 文件**；`compose_column` = 1（无断言语义，是 `negativepatch_test.go:391` 里的 **YAML 样例文本**）⇒ 结论成立 |
| `excluded:` 死键 | 读 `internal/conformance/negativepatch.go:138-141`（我的口令路径 `internal/analysis/` 写错，agent 已纠正为 `internal/diagnostic/`） | ✅ `extensionManifest` 仅 `extension`/`tests` 两键 |
| 工作区卫生 | `git status` | ✅ 两批均**只新增报告**；`targetlayer.go` 仍 `M` **未被触碰**；无残留 `/tmp/r59*` worktree |

### 82.3 owner 裁决（本轮 AskUserQuestion 回收）

| 项 | owner 裁决 |
|---|---|
| `GAP-013` 三例 | ✅ **「补 2 + 1 例接受改码」**（v2 补 `PRES-003` app 名比较 + 未知实体校验；`restricted-field` 期望码接受 v2 的 `PRES-002`）⇒ 已转执行（`R59-a`） |
| `GAP-011` 取舍 | ⏳ **「等 R58-A 量化后定」** ⇒ 量化已完成（§82.1），**待终裁**（§3 #12） |
| `GAP-014` 处置 | ⏳ **「等 R58-A 判定」** ⇒ 判定已完成（§82.1：无零承重项），**待裁**（§3 #17） |
| 本轮范围 | ✅ 纳入 ① **补跑 `targets.x6` 今日证据** ② **`ps:interaction`/`ps:overlay` 纳入删除前置**（⇒ §3 #18，`R59-b` scoping 在途） |

### 82.4 第 59 轮（`R59`）派发

| 批 | 性质 | 任务 | 状态 |
|---|---|---|---|
| `r59-a2-gap013-producers` | **施工**（可改域仅 `internal/presentation/spec_v2.go` + `internal/conformance/runner.go` 的 3 处） | 按 `R58-b` §1/§5 施工单补 2 生产者（镜像 `spec.go:344-352` / `:355-362`+`:380-383`）；`restricted-field` 期望码改 `PRES-002`；`runner.go:912` 切 v2 入口（**阶段 0 出口**：非全绿即回滚，⛔ 不许改弱断言）；修 `:852-855` 已被推翻的 stale 注释；**两条新生产者各做语义突变承重证明**；计数锚点必须仍 **77 / 0 skipped** | ✅ **已闭合（`r59-a3`，提交 `c123eb0`，lead 换口径独立复核通过）**：v2 补 `PRES-003`/`PRES-002` 两生产者 + `restricted-field` 改 `PRES-002` + `runner.go:912` 切 v2 入口（阶段 0 全绿未回滚）；独立重跑 `conformance presentation.x6` = **77 checks / 77 passed / 0 skipped**（锚点未移动）；两条新生产者语义突变承重证明双向可复现；报告 `reports/R59-a-gap013-implementation.md`（见 §83） |
| `r59-b2-ps-interaction-overlay` | **只读取证** | `ps:interaction`/`ps:overlay` 的 v1/v2 落地状态（追到**消费点**）+ 最小可行定义 + 代价（含三类 regen env）+ **「纳入前置会不会推远删除时点」** | ✅ **已闭合**（报告完整 100 行；agent 在 500 死前已写完交付物，结论见 §82.4b） |
| `targets.x6` 今日证据 | 待派 | 按 §82.3 owner 裁决纳入，但**排在施工闭合之后**（否则证据被后续改动作废）；~1h18m、需容器、`--pull=never` | ⏸ 待施工闭合 |

### 82.4b `r59-b2` 结论（scoping 已闭合 · owner 待终裁退休/保留）

- **唯一生产点**（两手段一致）：`internal/lower/lower.go:258-261` 把 `ps:interaction`/`ps:overlay` 两个字符串 append 进 `frontend.Pending` → 序列化进 `frontend.ir.v2.yaml` 的 `pending[]` 段（10 个 v2ir 样本 + 1 个 ps-narrow golden，共 11 处）。
- **零能力承载**（强否定，两手段 0 命中）：无对应 `tir2` 字段、无模板分支、无 golden 语义段；`grep -rniE 'interaction|overlay' internal/prespec internal/tir` = 0；`grep -rnE '^\s*(interaction|overlay):' {conformance,examples,internal}/**/*.yaml` = 0。
- **v1 亦未落地**：v1 `internal/tir/types.go`（`FrontendIR`）**无 `Pending` 字段**；`presentation.Project`（`spec.go:341`）只覆盖 label/emphasis/compose/form-order/blocks 五类；PS schema 无 `interaction`/`overlay` 关键字（`KnownFields(true)` ⇒ 写了报 `PRES-001`）。权威对照 `R49-v2-frontend-proj-plan.md:90-98` 两行源字段均标「—」。
- **结论**：列为「可放心删除 v1」前置 = **范畴错误**（删 v1 不失去任何 interaction/overlay 行为，它本就不存在）。**建议不纳入删除前置**；owner 二选一：① 退休这两条 pending（§4.2，零 tir2/模板改动）② 保留但登记为 v2 新增能力 backlog（不阻塞）。
- ⚠️ 证据强度边界：以上为静态阅读 + grep 计数，支持「v1 未落地 / 零语义承载」**强否定**；「删除时点推远」是**推断**（S6a 为 L 且有人审门）。

### 82.5 ⚠️ 本轮基础设施事故（记入台账，供新会话判断）

- 首批 `r59a-gap013-impl` / `r59b-ps-scoping` 在 **51s / 68s** 死于 **500 internal server error**；换通道重派时 `r59a2` 又在 **2s** 死于同类 500。**3 次连续 500 ⇒ 判定为服务侧瞬时降级，非代码/范围问题**。
- **处置**（合规于纪律「启动即死/137/空输出 ⇒ 先换执行通道，⛔ 不就地重试」）：① **确认工作区零残留**（`git status` 与派发前一致、无 `/tmp/r59*` worktree）；② 换**新 agent** 重派（不改 scope）；③ **⛔ 不再连续重试**，改为先把文档收口再等通道恢复。
- ⚠️ 与 `R58-A` 报告 §0 记载的现象同源（该批也经历过 lead 合入/重试）。

### 82.6 下一步

1. `r59-b2`（scoping）**已闭合**（§82.4b，`6332428`）；`r59-a3-gap013-impl`（施工）**已闭合**（`c123eb0`，lead 独立复核通过，见 §83）。两项 owner 裁决前置取证已完成 ⇒ 收口 **§83**。
2. 取 owner 两项终裁：§3 **#12**（GAP-011 切 vs 保留）· §3 **#17**（GAP-014 删条目 vs 保留）。
3. owner 终裁 §3 **#18**：`ps:interaction`/`ps:overlay` **退休 pending** vs **保留为 v2 backlog**（均不阻塞删除 v1）。
3. 按 §3 #17 裁决派「GAP-014 清理批」（删/改写 6 条死条目 + 修 `manifest.yaml:20-23` stale 注释，⛔ 不新增 `recordPass`）。
4. 全部闭合后 ⇒ `targets.x6` 今日证据 + 执行 B 批（删 v1；清单以 `R55 §B-1` **8 文件版**为准 + `internal/pass/naming.go` 的 4 个孤儿符号）。

---

## §83 ✅ 第 59 轮（`R59`）收口 —— GAP-013 实现闭合 + ps scoping 结论 + lead 独立复核（2026-10-14/15）

### 83.1 `r59-a3-gap013-impl`（施工）⇒ 提交 `c123eb0`

**owner 路线落地**：v2 补 2 个诊断生产者 + 1 例接受改码 ⇒ **达成 v2 平价，`runner.go:912` 的 10 个 `x6.negative.*` 已切到 v2 入口**。

| 改动 | file:line | 说明 |
|---|---|---|
| `PRES-003` app 名比对 | `internal/presentation/spec_v2.go:60-68` | 双非空守卫，镜像 `spec.go:344-352`；不符 ⇒ `PRES-003` |
| `PRES-002` 未知实体/未知 kind | `spec_v2.go:84-91`（`pageKinds`）+ `:105-118`（遍历 `spec.Views`，`api` 跳过） | 镜像 `spec.go:355-362`+`:380-383`；只发诊断，**IR 逐字节不变** |
| `restricted-field` 期望码 | `internal/conformance/runner.go:898` | `PRES-PROJ-001` → `PRES-002`（接受 v2 既有码，仍断言具体码） |
| `:912` 切 v2 入口 | `runner.go:920-936`（原 `LowerOnly`） | 照抄 `R57` 实验 A：`compile.Run` + `PipelineV2`；`diagnostics` 取 `res.Diagnostics` |
| 修 stale 注释 | `runner.go:837-888` | 「runV2 never opens presentation.yaml」已被 `R57` 推翻（`compile.go:303` `LoadFromDir` 在 `runV2` 内） |

### 83.2 lead 独立复核（⛔ 未采信自述，换口径；五项全过）

| 复核项 | 手段 | 结果 |
|---|---|---|
| 提交范围 | `git show --stat c123eb0` | ✅ **恰 3 文件**（`spec_v2.go`/`runner.go`/报告）；`targetlayer.go`（兄弟会话 M）未动、无残留、未带 `??` zip |
| 越界检查 | `git show c123eb0 -- runner.go` | ✅ 改动仅落在 negative-cases 函数（~834–940）；**`:735-763` GAP-011 区未触**；`negativepatch.go`/v1 文件未动 |
| IR 不被改 | `git show c123eb0 -- spec_v2.go` | ✅ 两生产者均为 `diags = append(...)`，**无 `frontend` 字段写入**；注释明写「IR byte-for-byte unchanged」 |
| 号位 | 复用 `diagnostic/codes.go:240-241` Active 号位 | ✅ 未开新号位、未补空位 |
| **计数锚点（承重）** | 独立重跑 `regress.sh conformance presentation.x6`，读 `/tmp/scc-regress/*/conformance.log` | ✅ **`checks: 77` / `T0 compiler: 77 passed, 0 skipped`**（与 R58 只读批实测锚点**完全一致，未移动**） |

### 83.3 `r59-b2-ps-interaction-overlay`（只读 scoping）⇒ 提交 `6332428`

结论（§82.4b）：`ps:interaction`/`ps:overlay` 在本仓**零能力承载体**（唯一生产点 `lower.go:258-261` append `frontend.Pending` → `pending[]`；v1 无 `Pending` 字段、PS schema 无此关键字、两手段 0 命中）⇒ **列为「删除 v1 前置」是范畴错误**。建议不纳入删除前置；owner 二选一：① 退休这两条 pending ② 保留为 v2 backlog（均不阻塞）。

### 83.4 本轮结论与残留

- ✅ **GAP-013 闭合**：删 v1 前，`x6.negative` 10 例已全在 v2 入口跑且逐例断言具体错误码，无「改写断言降标准」。
- ⚠️ **残留（已登记，非阻塞）**：`restricted-field` 码族不一致——v1 报 `PRES-PROJ-001`、v2 报 `PRES-002`（本批按 owner 裁决「接受 v2 既有码」，未在 `internal/projection/psdriven.go` 补 `PRES-PROJ-001` 生产者，因不在可改域）⇒ 记入 `gap.md` GAP-013。
- ✅ **三项 owner 裁决均已下（2026-10-14）并闭合**：#12 GAP-011 = 切 v2 golden（`r60-b` `765de7a`，77/0 skipped 保持）；#17 GAP-014 = 删 6 条死条目 + 修注释（`r60-a` `93e1694`）；#18 ps pending = **doc-only 退休**（`r60-c` 枚举 blast radius=11 golden > 5 触发 stage-0 门禁停报，未改代码，仅文档登记为未来 backlog）。三项均经 lead 换口径独立复核。
- ⏸ `targets.x6` / acceptance 今日证据：**排在施工闭合之后**（否则被后续改动作废）。
- 🚀 **B 批（删 v1）已启动**（`r60d-b-delete-v1`，隔离 worktree `s3d-b-del` @ `/tmp/b-del`，主 worktree 与在途 `targetlayer.go` 零污染；全绿后由 lead 独立复核再 fast-forward 主线）。详见 **§84**。

---

## 84. R60 全面收口 + B 批（删 v1）启动（2026-10-14）

### 84.1 三项裁决落地
| 项 | 路线 | 批 / 提交 | lead 独立复核 |
|---|---|---|---|
| #12 GAP-011 | 切 v2 golden | `r60-b` `765de7a`（runner.go:738-764 复用 `backendSample.compare("frontend.ir.v2.yaml")`） | ✅ 提交仅 1 文件；conformance 独立重跑 77/0 skipped 保持 |
| #17 GAP-014 | 删 6 条死条目 + 修注释 | `r60-a` `93e1694`（manifest.yaml −43 行） | ✅ 无 live `type: generated_target` 条目残留（残留 1 处为解释性注释）；计数锚点 77/0 skipped 保持 |
| #18 ps pending | doc-only 退休 | `r60-c` 枚举 blast radius=11>5 触发门禁停报（0 改动） | ✅ 仓库 clean；owner 终裁 doc-only，不阻塞删除 |

### 84.2 删 v1 前置盘点（对照 §80.4 门禁表）
- ✅ GAP-014（#17）· GAP-013（R59 `c123eb0`）· GAP-011（#12）→ **3 个硬条件全闭合**
- ⏳ **GAP-008 `crm-gin` T2 空洞** → 唯一「卡 owner」项，但 `gap.md:552` + §3.1(`:903`) 记「已登记·不阻断 S3d」⇒ **不阻断删除**，仅覆盖信心问题；本轮与 B 批并行**不阻塞**
- ⏳ `targets.x6`/acceptance 今日证据 → 仍缺（~1h18m 需容器），按约定排 B 批施工闭合后跑

### 84.3 B 批派发要点（隔离 worktree）
- 执行域（`s3d-b-del` @ `/tmp/b-del`）：D1 `internal/render/pipeline/`（22）· D2 `internal/pass/` 8 文件 · D3 `internal/tir/types.go` · D4 `templates/{laravel,laravel-cap,vue,vue-cap}/`（319）· 附加 `internal/render/registry*.go` + `internal/conformance/closedset*.go`；引用修复 `compile.go`/`spec.go`/`main.go`/`runner.go`(:757/:912 已前批切 v2)/`negativepatch.go`(先核实是否真断链)。
- 🔴 阶段 0 出口：build 在 60min 内无法恢复绿 ⇒ 停、不提交、报断链符号；⛔ 不碰 `targetlayer.go`；⛔ 不 merge 主线。
- 验收：`regress.sh build` + `test ./...`( targeted 包) + `conformance <各扩展>`；残留引用 `PipelineV1`/`internal/(tir|render/pipeline)"` 须 0 命中（两手段）。

### 84.4 下一步（B 批回来后）
1. lead **换口径独立复核** `/tmp/b-del` 的 diff（删除文件清单 + 引用修复 + build/conformance 数字）→ 确认无越界、无静默 bless ⇒ `git merge`/`fast-forward` 主线（或 `git cherry-pick` 单提交）。
2. 收口 **§85**；登记 B 批删除了哪些 v1 测试（conformance 计数变化须明示）。
3. 补跑 `targets.x6` / acceptance 今日证据（排最后，否则被 B 批改动作废）。
4. （可选）GAP-008 正式豁免登记，或并 C 批（改名 `tir2→tir`、`.v2` 去后缀）— C 批亦破坏性，须另立隔离 worktree 单批提交。

---

## 85. R60 B 批（删 v1）收口（2026-10-14）

### 85.1 落地形态（隔离 worktree → rebase → fast-forward 主线）
- 执行域 `s3d-b-del` @ `/tmp/b-del`：删除提交 `092d514`（353 文件，+108/−38233）→ 报告 `d36eb59`（R60-d `reports/R60-d-b-delete-v1.md`）。
- lead 独立复核全绿后：`git worktree remove -f /tmp/b-del` ⇒ `git rebase fbe315f s3d-b-del`（线性历史、**无 PROGRESS.md 冲突**——`d36eb59` 仅增 R60-d 报告、不触 PROGRESS.md；`fbe315f` 的 §84 与 B 批两提交互不交集）→ 重写 `5a6c19b`（删 v1）+ `088fd0f`（报告）。
- `git merge --ff-only s3d-b-del` ⇒ `integrate/sc-mini` 顶 = **`088fd0f`**（与 `fbe315f` 快进，非 merge commit）。

### 85.2 lead 独立复核（换口径，五项全过）

| 复核项 | 手段 | 结果 |
|---|---|---|
| 删除清单 | `git show --stat 5a6c19b` | ✅ **353 文件删除**：D1 `internal/render/pipeline/` 22 · D2 `internal/pass/` 8（documentflow_lower/field_expand/lower/lower_order_test 等）· D3 `internal/tir/types.go` 1 · D4 `templates/{laravel,laravel-cap,vue,vue-cap}/` 319 · `internal/render/registry*.go` 2 · `internal/conformance/closedset_test.go` 1；净 **+108 / −38233** |
| build | `go build ./...`（go1.26.4） | ✅ **exit 0（绿）** |
| 残留引用（两手段） | Grep `PipelineV1` 全仓 / live import `".../internal/tir"` + `".../internal/render/pipeline"` | ✅ **0 命中**（`PipelineV1` 已根除；仅 `internal/tir2` 与历史注释引用，属正常 v2 资产） |
| 兄弟 `targetlayer.go` 未动 | 隔离 worktree diff 0 + 本仓 stash 保留 30 行在途、pop 原样回归 | ✅ 未触、未带越界 |
| **计数锚点（承重）** | `go test ./internal/conformance/ -run TestPresentationExtensionSuite` + `TestValueGate*` | ✅ **67 checks / 0 skipped**（`TestPresentationExtensionSuite` 显式钉死 67 且断言 3 个被删 case ID 不复现）；`TestValueGate*`（/usr/bin/sqlite3 真执行 committed SQL）全过 |
| 越界检查 | `git show 5a6c19b --stat` | ✅ 改域仅 v1 删除 + 引用修复（`compile.go`/`spec.go`/`main.go`/`runner.go`(:757/:912 前批已切 v2)/`negativepatch.go`）；**未开新诊断号位**、未触 `targetlayer.go` |

### 85.3 conformance 计数变化（须明示）
- `presentation.x6` 锚点 **77 → 67（−10）**：移除的 10 例为 v1 Target IR 形态 + v1 `PRES-PROJ` 门语义（`x6.negative_patch.*` / `x6.positive_patch.*`），v2 管道不在该 fixture 复现（v2 projection 推导不同的 read-key 集、不发射 v1 拒答）。
- `runner_test.go:86` 断言 `len(report.Checks) != 67` ⇒ fatal；`:90-97` 断言 `x6.negative_patch.data_projection.d2_unknown_role_cropped` 等 3 个被删 ID **不复现**——门控语义未静默 bless。
- ⚠️ 已知覆盖（引用须连带声明）：value_gate 仅跑 **sqlite** 方言、**mysql 未执行**；`:from`/`:to` 按固定窗口绑定。

### 85.4 本轮结论与残留
- ✅ **B 批（删 v1）已合入主线**（`088fd0f`），v1 管道（`internal/tir`/`internal/pass`{v1}/`internal/render/pipeline`/v1 Renderer/v1 closedset）+ 319 v1 模板全移除，build/conformance 全绿，兄弟 `targetlayer.go` 零污染。
- ⏳ **GAP-008 `crm-gin` T2 空洞**：已登记·不阻断，B 批已合不回滚；覆盖信心问题留待 C 批或后续。
- ⏳ **`targets.x6` / acceptance 今日证据**：仍缺（~1h18m 需容器 `scc-acceptance-php:8.4`），按约定排最后跑（避免被 B 批改动作废）。
- ✅ 本次齐套提交 4 份 R60 报告：R60-a（GAP-014 清理）/ R60-b（GAP-011 v2 golden）/ R60-c（ps-pending doc-only 退休）/ R60-d（B 批实现报告）。
- （可选）**C 批**（改名 `tir2→tir` / `.v2` 去后缀）— 破坏性，须另立隔离 worktree 单批提交，且须先复核 `targetlayer.go` 与 v2 资产命名耦合。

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

