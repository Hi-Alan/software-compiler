# 整合计划执行进度与交接（新会话从这里恢复）

> 用途：每轮派发后更新本文件，使新会话无需重读全部报告即可继续。
> 权威索引仍是 `README.md`；本文件只记**当前断点、在途 agent、待裁决项、下一轮建议**。
> **最后更新：2026-10-15（§89；D-31–D-34 补裁：Q2 接受并推迟 · #8 不派批 · once 不加开关 · 文档旧名不单开批。S7b 仍待裁）**

> 🔴 **第四次拆分（2026-10-15）：本文件 1381 → 496 行（163 KB → 56 KB）。内容零丢失、零改写，只搬家。**
>
> | 文件 | 覆盖 | 说明 |
> |---|---|---|
> | **本文件** | §0–§5（状态 · 纪律）· §6 轮次索引 · **§86 及以后原文** | 当前断点的**全部**上下文都在这里 |
> | `PROGRESS-ARCHIVE-R48-R60.md` | **轮次日志 §67–§85（R48–R60）** | 章节号**原样保留** |
> | `PROGRESS-ARCHIVE-R20-R47.md` | **轮次日志 §6–§66（R20–R47）** | 章节号**原样保留**；另含原 §6/§7（R16–R19 压缩摘要 + 历史节索引） |
> | `PROGRESS-ARCHIVE-R6-R17.md` | §6–§41（R6–R17 完整叙事） | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R1-R5.md` | R1–R5 | 章节号原样保留 |
>
> ⚠️ **`§` 引用落点对照（外部文档写「`PROGRESS.md §26.6`」时据此定位）**：
> **§0–§5** ⇒ 本文件；**§6–§66** ⇒ `PROGRESS-ARCHIVE-R20-R47.md`；**§16.x / §19** 等 R6–R17 语境 ⇒ `PROGRESS-ARCHIVE-R6-R17.md`；**§67–§85** ⇒ `PROGRESS-ARCHIVE-R48-R60.md`；**§86 及以后** ⇒ 本文件。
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
| **在途 agent** | ✅ **`R61`–`R64` 十一批均闭合**：`R61`/`R62` 见 §86.8.1；**`R63` 三批见 §87.1**（`r63-owner-packet` · `r63-s3-audit` · `r63-active-raiser-gate`）；**`R64` 四批见 §88**（C2 合入 · S7a-2b 收尾 · RFC-0021 落盘 · S7b-A 停审 · O3/WIRE-014 复验）。⚠️ `internal/conformance/targetlayer.go` 仍是**兄弟会话**在途（`M`，+30 行 SIGKILL/OOM 处理；**C2 合入时已三方合并、逐字保留**）；`AGENTS.md`、`AGENTS-03-engineering-discipline.md` 亦为兄弟会话产 ⇒ 本线不代提 |
| **待裁项** | 见 **§3** · **§89** · `reports/DECISION-R63-owner-packet.md`「R64 裁决落盘」表。历史清单在 **§86.8.6** · **§88.6**。**owner 于 2026-10-15 已对原 7 项逐项裁决**（**C2 放行** · RFC-0007 / RFC-0022 转 `accepted` · **RFC-0021 §13 八问**（决策材料 `10-11` 即备好，`c3efce4`）· S7a-2b 两策略（§8.2/§8.3）· GAP-008 归档 · 遗留 #3/#4/#5/#8/#16）⇒ **已全部落盘**：C2 已合入 · RFC-0007 **维持** · RFC-0022 ~~维持~~ → **2026-10-15 已 `accepted`（D-30），实现批未派** · RFC-0021 八问已裁（**Q2 已补裁：接受并推迟，D-31**）· S7a-2b 收尾 · GAP-008 归档 · #3/#4/#5/#6/#16 闭合 · **#8 已裁：维持现状、不派批（D-32）**。**已闭合**：#1 · #2 · #7 · #9 · #11 · #12 · #15 · #17 · #18 · **#6 降级「低」**（`R55`）· **#13 已转执行且闭合**（B 批 + C1 已合主线 + **GAP-008 已归档**）· **#3/#4/#5/#6/#16 已裁闭合**（2026-10-15）· **#10 已裁 doc-only 退休**。🔴 **仍未闭合（1 项）**：**S7b 阶段 B 待审**。同日已闭合：**#8**（D-32）· RFC-0021 **Q2**（D-31）· 文档旧名（D-34，不单开批）· once 版本戳 / `--force-skill`（D-33，不加） |
| **⛔ 本期不排期** | **Target 通用性审计 T2 = 24 条**（阻塞 3：`A-F1`/`B-P-01`/`B-P-02`，**全在共享层 / v2，不随 S3d 消失**）—— owner 裁「先完成能完成的工作后再考虑」（`reports/R47-audit-tagging.md`） |

🔴 **2026-10-15 更正（R63 复核 · 读本表时必读）**：本表的 **「S3d 删除动作」行** 与 **下方「下一步动作」段** 含 **R57 期的现在时措辞**，已与仓库不符 ——
`5a6c19b`（**2026-10-14 22:25**，S3d B 批 `delete v1 pipeline`，368 文件 / **−38233** 行）**已执行 v1 管线删除**，且是 HEAD 祖先。
实测 **GONE**：`templates/{vue,laravel,laravel-cap,vue-cap}`、`internal/render/pipeline`、`internal/tir2`、`internal/pass` 的 8 个 v1 文件（= `reports/R55-delete-prec.md` §B-1 清单）。
⇒ 见到「**不放行现在删**」「⛔ 闭合前不动删除」时，须知其为**删除执行之前的中间裁决**（原文按 §5 S2 保留，不作为当前指令）。
**残留**：`internal/pass/naming.go` 的 4 个孤儿符号（`5a6c19b` **未触及**该文件，最后改动 = `f34dd92`；是否仍为孤儿**未核**）。`internal/pass` **包仍在**（v2 复用 `BuildInputContract`/`RelationPass`/`ExpandPass`/`NormalizePass`）。详见 §87.3。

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
| ✅ 已交付（16） | S0-worktree、S0-adr、T0、S1、S2a、S2b、S3-0、S3a（全批次）、S3b（四套 target）、S3c、T12a、T12b、S4（A+B）、S5（A+B）、S5b（A+B-1..B-6）、S7c |
| 🔄 部分交付（5） | **S6a**（首批 `1cec514`；批次 1/2 · 阶段 A · `filter-bar`/`related-list` 未接通 —— 见 §86.8.4）· **S6b**（A ✅ / B 阻塞）· **S6c**（~~RFC 已写完待审~~ → 2026-10-15 RFC-0022 已 `accepted`，实现批未派，D-30）· **S7a**（1/2a/切片 1 ✅ / 余项待裁）· **S3d**（B 批 + C1 ✅ / **C2 待放行**） |
| ✅ 后续批次 | 第 6 例架构违规修复（`f54b8fd`/`589f17a`）· T2 target 过滤机制（`6786858`/`0b939c7`）· S7a-1 全交付（`db1d818`）· GAP-006 全闭合 · `code-drift`/`s7a-2a` 落地（`43e1ed7`/`64cefac`/`db6f294`） |
| ⏳ 待派发（余量已很小） | ⚠️ **「migration 关键词索引」已于 `ceed555`（R25 批 `r25-migidx`）闭合 ⇒ 从本表移除**（`R58` 复核三证：① `git show HEAD:internal/lower/fields.go` 第 **81** 行有 `out.Indexes = append(out.Indexes, tir2.Index{Columns: []string{columnFor(f)}})` 生产者；② `reports/R25-migration-index.md` §三逐条归因 + §7.3 记「6 样例 40 表 0 不一致」；③ 报告 §八 文件清单 = `internal/lower/fields.go` + 10 golden）。⛔ 旧引用 `reports/S3b-laravel-cap.md:35` / `README.md:127` 的表述**已过期**。⚠️ 该报告 **§9 遗留一个从未登记**的 owner 待裁项（v2 模板是否补 `unique` 分支与索引名后缀）⇒ 已登记为 **§3 #16** · **v1 两模板「edit-only 组件缺失」同型缺陷**（legacy 线 + **v1 已冻结** ⇒ ⛔ 不派）· **gin `reset` inode 缺陷**（需 target 声明层决策；gin T2 `scenarios:false` ⇒ 修好也无可测效果，优先级降） |
| 🔒 阻塞在 owner | **S6b-B**（i18n 阶段 B；`RFC-0007` 仍 `draft`，自述「待 owner 人审」）· ~~**S6c**（`RFC-0022` 已 `proposed`，自述「待 owner 审阅」）~~ 🔴 **已推翻（D-30，2026-10-15）**：RFC-0022 已 `accepted`，审阅阻塞解除；实现批未派 · **S7a-2b**（余 `SKILL.md` once 策略 + catalog 字段表语义 ⇒ 已落 `OPEN-QUESTIONS.md` §8.2/§8.3）· **S7b**（未开工，依赖 S7a 收尾；仓内无 `reports/S7b-A.md`） |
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

**批量改名 / 机械重命名（本条付出过代价，§86.8.2）**

- 验收**必须含全量 `go test ./...`**。C1 改名只跑 `go build` + 两个定向测试 ⇒ 把一个**自相矛盾的断言**漏进主线（`compile_test.go:62` required 与 `:67` forbidden 同含一个名字）。
- 机械字符串替换**无法区分**「作为新名被要求」与「作为旧名被禁止」的**同一字面量** ⇒ 改名前须专门枚举「同一字面量承担相反语义」的站点（测试的 required / forbidden 列表是典型形态）。

**判「某能力有无实现」**：⛔ 不得止于**按名字检索** —— 须追到**生产 / 消费 / 门控**三点（§86.8.4：检索域窄化到 `internal/prespec/` + `internal/presentation/`，漏掉 `internal/projection/wire/` 与 `templates/`，导致错判「批次 3 全未实现」）。同族既有教训：**同名 ≠ 同载体 · 加了字段 ≠ 接通 · golden 存在 ≠ 被比较**。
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

## 6. 轮次索引（§6–§85 → 归档；一行一节，供快速定位）

> **用途**：不读归档也能知道每节**做了什么**。需要原始论证（行号 / 实验输出 / 逐条复现）时，
> 按左列 `§` 号去对应归档**（§6–§66 ⇒ `PROGRESS-ARCHIVE-R20-R47.md`；§67–§85 ⇒ `PROGRESS-ARCHIVE-R48-R60.md`）**查 —— 章节号**原样保留**。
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
| 67 | ⏳ 第 48 轮（`R48`）派发记录 —— 三批并行 |
| 68 | ✅ 第 48 轮（`R48`）收口 —— 三批全交付 + owner 裁定 S3d 路线 |
| 69 | ✅ 第 49 轮（`R49`）收口 + 📌 第 50 轮（`R50`）派发 —— S3d 前置实现开工 |
| 70 | ✅ 第 50–51 轮（`R50`/`R51`）收口 —— S3d 前置**切片 A** 落地 |
| 71 | ✅ 第 50 轮（`R50`）**切片 B** 落地 —— v2 前端投影接通 `ps:emphasis` |
| 72 | ✅ 第 52 轮（`R52`）收口 —— owner 政策「成文契约但无消费者 ⇒ 补齐消费者」**首案落地** |
| 73 | ✅ 第 53 轮（`R53`）—— S3d 前置**切片 C** 落地（`ps:blocks`）+ 两条门控立项 |
| 74 | ✅ 第 53 轮（`R53`）· 第二段收口 —— 三批全交付（门控补强 · emitter 规则⑤ · compose 侦察） |
| 75 | ✅ 第 53 轮（`R53`）· 第三段 —— S3d 前置**切片 D** 落地（`ps:compose`，`b1e8c5c`） |
| 76 | ✅ 第 54 轮（`R54`）—— **真实模板轴门控**落地（`e17cf7b`） |
| 77 | ✅ 第 55 轮（`R55`）—— 三批收口（删 v1 前置复验 · `PRES-002` 基准量化 · 真模板轴扩展） |
| 78 | ✅ 第 56 轮（`R56`）—— **v1/v2 功能平价对账**（owner 直问「v1 特性是否已被 v2 涵盖」） |
| 79 | 🔄 第 57 轮（`R57`）—— owner 裁决「**v1 冻结 + 等放心条件闭合后再删**」+ 两批派发 |
| 80 | ✅ 第 57 轮（`R57`）收口 —— 探针实验 + 判据清单 |
| 81 | 🔄 第 58 轮（`R58`）派发 —— 两个**只读取证批**，为 owner 三项裁决补齐量化证据 |
| 82 | ✅ 第 58 轮（`R58`）收口 —— 两批只读取证 + owner 三项裁决 + 第 59 轮派发 |
| 83 | ✅ 第 59 轮（`R59`）收口 —— GAP-013 实现闭合 + ps scoping 结论 + lead 独立复核 |
| 84 | R60 全面收口 + B 批（删 v1）启动 |
| 85 | R60 B 批（删 v1）收口（`088fd0f`） |

### 6.1 R16–R19 的压缩摘要

原 `## 6.`（R16–R19 各批结论）与 `## 7.`（历史节索引）**已随本次拆分移入归档文件开头**。
⚠️ 其内部引用的 `§42–§52` 等号位**属已失效的旧编号**（与当前轮次日志同号不同节），⛔ 不要按它跳转。
R16–R19 的**有效结论**已并入本文件 **§5 十五条判据**。

### 6.2 R48–R85（S3d 相位 + v1 冻结/删除）

**§67–§85 原文已移入 `PROGRESS-ARCHIVE-R48-R60.md`**；本文件仅保留 **§86 及以后**（R60 C 批续写，在途）：
`§67` R48 派发 → `§68` R48 收口 + **owner 裁定 S3d 路线** → `§69` R49 收口 + R50 派发
→ `§70` **切片 A** 落地 → `§71` **切片 B** 落地 → `§72` **R52 收口**（owner 政策首案）。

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
