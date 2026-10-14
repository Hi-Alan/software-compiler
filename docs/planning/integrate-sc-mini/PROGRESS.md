# 整合计划执行进度与交接（新会话从这里恢复）

> 用途：每轮派发后更新本文件，使新会话无需重读全部报告即可继续。  
> 权威索引仍是 `README.md`；本文件只记**当前断点、在途 agent、待裁决项、下一轮建议**。  
> 最后更新：2026-10-14 04:0x（**主线到 §72：R50 切片 A/B 落地（`ps:*` 6→5）；owner 政策「成文契约但无消费者 ⇒ 参考其他项目补齐消费者」首案完成 —— `PRES-069` 由 Reserved **转正** + `cmd/agui-emit` 消费 `compare_of`（`f115305`/`a87516c`）。S3d 下一步 = 切片 C/D**）

> 🔴 **文件已二次拆分（2026-10-12 21:0x）**：本文件从 3103 行压到约 660 行。  
> §6–§41 的历史叙事（1912 行）移至 **`PROGRESS-ARCHIVE-R6-R17.md`**，
> **章节号原样保留**，`gap.md` 等外部文档的 `§16.x` 引用仍然有效。  
> R1–R5 的更早叙事在 **`PROGRESS-ARCHIVE-R1-R5.md`**（同样章节号原样）。  
> **新会话不要读归档文件** —— 那是纯历史负载，不是当前状态。  
> ⚠️ 本轮 §42–§52 **保留在本文件但已压缩**：派发单全文与 agent 报告的逐条复述被去掉，
> 只留**结论 + 关键证据（文件:行号）+ 未完成项 + 可执行纪律**；
> 被去掉的过程细节**全部在 `reports/R16*.md` … `reports/R19*.md` 里**（每节有一行链接）。

---

## 0. 30 秒速览（新会话先读这个）

> **最后更新：2026-10-14 03:0x（R48 收口 · R49 在途）**

| 项 | 状态 |
|---|---|
| **默认管线** | ✅ **已是 v2**（`cmd/scc/main.go:33` `pipeline := compile.PipelineV2`，v2 不是可选路径） |
| **最近成果** | ✅ **R48 三批全交付**（`42a5daa` / `c5f5395` / `45bf81d`）：fail-closed 诊断补 `Location` · **S3d 可删性构建验证完成** · 值层闸门补**基线平移第二判别轴**（`§65.5 #2` 闭合） |
| **主线：S3d 切换本体** | 🟢 **技术前置已全部清偿**；owner 已裁「**先补 v2 前端投影载体，再删 v1**」⇒ 当前卡在**载体实现**（`R49` 侦察批在途产方案） |
| **S3d 后的删除动作** | ⏸ **按 A→B→C 分批，⛔ 不得一次删完**；D1–D4 逐面清单见 `reports/R48-s3d-deletability.md` |
| **在途 agent** | 🔄 `r49-v2-frontend-proj-plan`（只读侦察）· `r49-agui-emit-compare-of`（只读验证），2026-10-14 02:5x 派发 |
| **待裁项（当前）** | `PRES-040` 接线（需 `Reserved→Active`）· 值层 `sqlite3` 缺失时 **skip vs fail**（§65.5 #5）· `O3` schema 漂移 5 点（R36 §6）· `compare` 主查询回指键形态（R34 §3.4）· `WIRE-014` / `SKILL.md` once |
| **⛔ 本期不排期** | **Target 通用性审计 T2=24 条**（含 3 条阻塞 `A-F1`/`B-P-01`/`B-P-02`）—— owner 裁「先完成能完成的工作后再考虑」（`reports/R47-audit-tagging.md`） |

**下一步动作**：收 `R49` 两批 → lead 逐项独立复核（⛔ 不采信自述）→ 合成**实现批规格**（tir2 载体 + PS→tir2 接线 + 门禁断言替换 + golden 重生成）→ 派实现批 → **载体落地后才删 v1**。

⚠️ **工作区纪律**：本 worktree 可能有**兄弟会话同时写入**（本轮在途 `internal/conformance/targetlayer.go`）⇒ 提交必须**路径限定**，⛔ 不用 `git add -A`、⛔ 不用 `--amend`。

---

## 1. 新会话恢复指令（照做即可）

1. 读本文件 **§0 速览** + **§2 全局状态** + **§3 待 owner 裁决**。
2. 读 `README.md` §3 任务表 + §4 执行纪律（纪律为强制，不重复抄在本文件）。
3. 用 `git log --oneline -15` 与 `git status --short` 确认在途 agent 是否已落地提交。
4. 按 §3 的裁决状态决定：裁决未闭合 → 先向 owner 要裁决；已闭合 → 按 §3 末尾的「下一轮建议」派发。
5. 派发 prompt 用 `README.md` §6 模板 + 本文件 §6 纪律速查 + §4 本轮纪律（都是强制内容）。
6. ⛔ **不要读 `PROGRESS-ARCHIVE-R1-R5.md` 与 `PROGRESS-ARCHIVE-R6-R17.md`**，
   除非明确要查那些批次的历史细节或某个具体行号的原始论证。
7. ⚠️ **派发前逐项复验「§2 待派发表」**（该表已腐化过两次，见下）。

---

## 2. 全局状态（按任务表 22 个正式任务）

| 状态 | 任务 |
|---|---|
| ✅ 已交付 | S0-worktree、S0-adr、T0、S1、S2a、S2b、S3-0、S3a（全批次）、S3c、T12a、T12b、S4（A+B）、S5（A+B）、S5b-B（B-1..B-6）、S6a、S7c |
| ✅ 后续批次 | 第 6 例架构违规修复（`f54b8fd`/`589f17a`）、T2 target 过滤机制（`6786858`/`0b939c7`）、S7a-1 全交付（`db1d818`）、GAP-006 全闭合、`code-drift`/`s7a-2a` 落地（`43e1ed7`/`64cefac`/`db6f294`） |
| ⏳ 待派发 | S6b-B（i18n 阶段 B，需先 owner 批准 S6b-A）、S7a-2b 余项（`cmd/agui-emit` + 24 负例迁移 + `SKILL.md` + `WIRE-014`，其中 `SKILL.md` 的 once 策略在 owner 待裁列表）、S7b、**gin `reset` inode 缺陷修复**（需 target 声明层决策，且 gin T2 `scenarios:false` ⇒ 修好也无可测效果，优先级降）、**S3b 欠账：migration 关键词索引**（已具体化为 v2 模板丢索引名，见 §24.1）、**v1 两模板「edit-only 组件缺失」同型缺陷**（legacy 线，排期判断见 §20.2） |
| 🔒 待 owner 裁决 | **决策点②（`mode` 挂页面 vs 只挂视图）** + S3-0 矩阵 14 项逐档口径 + C 批 `gin.v2` 改名追认 + §41.10 遗留（`mode` 缺省口径 / `tir2.Page.Mode` 投影时机） |

关键路径：**决策点②裁决 → `mode` 挂页面四步接线 → 「一视图两页」真修法** 与 **S7a-2 → S7b** 两条。

### 2.1 ⚠️「待派发表」核实结果（2026-10-12 21:0x，**双手段复验**）

⚠️ **这张表已腐化过两次**（§42.1 记录 lead 派发前拦下 2 个幽灵项）。
⇒ **每次开新批次前必须逐项复验表内各项是否仍真实存在**，否则会派出幽灵任务。

| 原列待派发项 | 核实结论（2026-10-12 21:0x） | 复验手段 |
|---|---|---|
| ~~`PAT-WARN-004/005` + `KERN-026`~~ | ✅ **已处置，划掉**（2026-10-12 首次核实）。code-drift 批三条全判「暂不迁移」，**未注册任何码**（`43e1ed7`/`64cefac`；依据 `reports/code-drift-resolution.md:16-18`）。`internal/diagnostic/` 下 `PAT-WARN-` **零命中** | Grep 工具 · `/usr/bin/grep -rn` · `git log --grep` |
| **i18n §3.2 悬空链接** | 🟡 **仍真实存在**，从「待派发」移入本表并标注为**纯文档一行改**：`docs/patterns/i18n.md:43` 写「候选比较见 RFC-0007 §4 A.1」，该锚点在 RFC 原稿中**不存在**。**目标锚点 `§11.6` 已存在**（`docs/rfcs/RFC-0007-i18n-localization.md:394`），且该处原文自注「本节即其应指向的位置（修链接需改 `docs/patterns/i18n.md`，不在本批文件归属内）」⇒ **改法已由 RFC 指定，只差执行** | 读 `i18n.md:43` 原文 · 读 `RFC-0007:394-396` 原文 · `grep -nE '^#+ '` 枚举 RFC 全部标题（**确认无 A.1**：`§4` 下只有 A/B/C 三个 `###`，无 `A.1` 子节） |
| ~~**S3b 收尾批（SR-01/02）**~~ | 🔴 **SR-01/02 部分已处置，划掉**（2026-10-12 本轮核实）。`sr-fix` 批已完成：把 cap 的 C1/C2/C3/C5 移植进 `templates/laravel.v2/overlays/methods/list.php.jet`（该文件 mtime 2026-10-10 20:45；`:4` `SearchColumns`、`:28/:44` `QueryMaps`、`:35/:37` `whereIn`、`:48` `orderBy` 全部在位），落地于 `8c49c72`；实跑 M1 **7/10 → 9/10**，`SR-01`/`SR-02` 转绿（证据 `reports/evidence/v2-led-erp-m1.sr-fix.spec-report.json`，`executed:10`；叙述见 `S3D-PROGRESS.md` §3/§4.1） | 读 `S3D-PROGRESS.md:126/133-144` · `git show --name-only 8c49c72`（含 `templates/laravel.v2/overlays/methods/list.php.jet`）· `/usr/bin/grep -n` 读模板 8 处关键行 |
| S3b 收尾批的**另一半**（migration 关键词索引） | 🟡 **仍真实存在**，但从「SR-01/02」拆出单列。`reports/S3b-laravel-cap.md:35` 明写「migration 的关键词索引尚待 lowering 后续收尾；记录为待补缺口，不以预期改进消除」，`README.md:127` 同样记「migration 关键词索引待 lowering 收尾」⇒ **未被任何批次消解** | 读 `S3b-laravel-cap.md:35` · 读 `README.md:127` · `/usr/bin/grep -rn '关键词索引'` 命中仅 3 处（**全是待办记录，无实现**） |
| S6b-B（i18n 阶段 B） | 🟡 **仍存在，但阻塞在 owner**：S6b-A 已交付（`reports/S6b-A.md`，阶段 A 验收 4 点自证）；`RFC-0007` Status 字段写 `draft`，§11 为「**待 owner 人审**」⇒ 阶段 B 代码批**必须等 A 获批**（任务书 `tasks/S6b-i18n.md` 明令「写完停下等人审」） | 读 `reports/S6b-A.md` §9 · 读 `RFC-0007` 头部 Status/Updated 字段 · 读 `tasks/S6b-i18n.md:3` |
| S6c（仅 RFC） | 🟡 **仍真实存在**：`tasks/S6c-remaining-bir-concepts.md` 存在，性质「只写 RFC，**写完停下等人审**。不写代码」，对象是 Scopes / ViaChain / 序关系三个剩余 BIR 概念。`reports/` 下**无任何 S6c 交付报告** | `ls reports/` 枚举（**无 S6c 报告**）· 读任务书头部（依赖 S4、S5b；规模中） |
| S7a-2b（`catalog.json` + `agui-emit` + `SKILL.md`） | 🟡 **仍真实存在**：`cmd/` 下**只有 `scc` 与 `sra-golden`，无 `agui-emit`**；`cmd/scc/analytics.go:37-41` 的 scope 注释自陈「`catalog.json`、the agui emitter、and the per-app SKILL.md are still S7a-2/S7a-3」；`reports/S7a-1.md:163-167` 三项仍是 `[ ]` 未勾选 | `ls cmd/` · 读 `analytics.go:37-41` · 读 `S7a-1.md:163-167` · `/usr/bin/grep -rn 'agui-emit'`（**代码侧零命中，全是文档/任务书提及**） |
| S7b（PHP 运行时） | 🟡 **仍真实存在**：`tasks/S7b-analytics-laravel-runtime.md` 存在，依赖 S7a、T12a；`reports/` 下**无 S7b 交付报告** ⇒ 阻塞在 S7a-2b 之后 | `ls reports/` 枚举（**无 S7b 报告**）· 读 `tasks/S7b-*.md:1-5` |
| **PS 接入 v2** | ✅ **已处置，划掉**（2026-10-12 本轮核实）。已分四批落地：R12 L2 由 PS 驱动（`aadfbaa` 等）、R16 v2 list 列改由 PS 派生（`1c16e03`）、R17 `mode` 强制声明（`51f3312`）、R18 v2 接上 PS 校验诊断门控（`3688006`）。⚠️ **残留的是 pending 而非「未接入」**：`internal/lower/lower.go:227-235` 的 `ps:*` **七条 pending 一条未删**（`ps:blocks`/`ps:compose`/`ps:emphasis`/`ps:form-order`/`ps:interaction`/`ps:label`/`ps:overlay`），由 `internal/compile/capabilities_probe_test.go` 与 `v2_ir_test.go:96` 精确钉住 ⇒ **转入 §3「待 owner 裁决」第4 项** | 读 `lower.go:218-236` · 读 `capabilities_probe_test.go:38-56`（注释逐条列出七条名）· 读 `v2_ir_test.go:96-108` · `git log --oneline --grep='PS 接入'` |
| **gin `reset` inode 缺陷** | 🟡 **仍真实存在**，但**定位行号已漂移**（原记 `target.v2.yaml:283-285`，**现为 `:314-316`**）。`templates/gin.v2/target.v2.yaml:314-316` 仍是 `- run: rm -f app.db` + `- run: ./sccapp -check -db app.db` ⇒ `rm` 换 inode 后服务仍持旧句柄。⚠️ **需 owner/lead 定调三条候选修法**（重启服务 / truncate-in-place / `sqlite3` 清表），修好前 gin T2 无法真实执行 | 读 `target.v2.yaml:310-317` · `/usr/bin/grep -n 'reset'` 命中 `:278`(注释)`:314`(声明) · `git log --oneline -- templates/gin.v2/target.v2.yaml`（**近 4 次提交均未触碰 reset 段**） |
| ~~**`templates/gin.v2/overlays/handler.go.jet:259` 引用不存在的字段**~~ | ✅ **已处置，划掉**（lead 于 R20 收尾时定性，见下） | lead 亲跑 `/usr/bin/grep -n 'Guards'` **命中 `:256` / `:259`** ⇒ 该项**确实存在过**；但 `:259` 现读 `{{ .Kind }}`（非旧的 `{{ .Name }}`），已由 **`35c8a1f` `fix(gin): 模板读 tir2.Guard 的 .Name，改为 .Kind`** 修复 |

⚠️ **本轮的核实缺口已由 lead 闭合**：`r18` 压缩 agent 报「`/usr/bin/grep` 未命中 ⇒ 不下结论」
（**遵守「没采到≠ 不存在」，判断正确**）；**lead 用同一手段复核时命中了**
⇒ **那不是「不存在」，而是 agent 那次检索确实没采到**（可能路径/参数差异）。
**结论**：`handler.go.jet:259` 曾读 `tir2.Guard.Name`（该字段当时不存在），
已由 `35c8a1f` 改为读 `.Kind` ⇒ **缺陷已闭合**。
⚠️ ⚠️ **本项目第N 次「没采到 ≠ 不存在」的实证**——
**agent 的「不下结论」比硬凑一个结论正确；但 lead 必须复验agent 的「没采到」**，
否则**已修好的项会永远挂在待派发表上**。

⇒ **教训（两次同型）**：「待派发表」本身会腐化。**每次开新批次前必须逐项复验**。
本轮共划掉 **4 项**（`PAT-WARN-004/005`+`KERN-026`、`S3b 收尾批 SR-01/02 部分、
`PS 接入 v2`、**`handler.go.jet` Guards（lead 补）**），
把 **1 项拆成两半**（S3b 收尾批 = SR-01/02 ✅ + migration 关键词索引 🟡），
**1 项改标注并挪位**（gin reset inode：行号漂移 `:283-285` → `:314-316`）。

---

## 3. ⏳ 待 owner 裁决（汇总散落各处的裁决项）

> 本节是**新增的汇总节**：原先散在 §4（旧 S3d 表）、§17.8、§19.4、§24.4、§40.4、§41.10、
> §47.6、§49.7、§50.6、§51.5 的裁决项，**全部收拢到一处**。
> ⛔ 判下一步时**只看本节**，不要再翻历史节。

> ⚠️ **2026-10-14 状态更正**：§3.1（`mode` 挂页面）**已由 §45/§47 裁决①闭合**（采纳方案丙：强制声明、不许缺省）。
> **当前唯一的结构性 owner 闸门已迁至 §68.3**（S3d 路线，已裁「先补 v2 载体再删 v1」）。
> §3.2 表内多数条目已闭合（见各行「状态」列），⛔ **只看未闭合者**；新增待裁项以 **§0 速览「待裁项」行**为准。

### 3.1 🔴 当前唯一阻塞项：决策点② —— `mode` 挂 CapIR/PageCap 还是只挂 PS 视图

**一句话**：lead 推荐 **挂页面**（CapIR/PageCap → `tir2.Page`），三条硬依据：
① **sc-mini 就是挂在页面上**（`tir.Page.Mode` 存在，**6+ 处消费**）⇒ v1 等价要求如此；
② **PS 视图侧已经无能为力** —— 一个视图服务两页，**视图层根本没有「哪一页」的概念**；
③ **`tir2.Page.Mode` 字段已存在**（注释 `Not emitted yet`）⇒ **产物端就绪，只缺来源端赋值**。

**决定性证据（sc-mini 的 6+ 处消费，均 lead 亲读）**：
`pass/wire_readshape.go:106`（`modeByID[v.ViewID] != capir.ModeEdit` ⇒ 决定是否计入实体读）、
`pass/crosscheck.go:251`（`page.Mode != capir.ModeEdit` ⇒ crosscheck 分流）、
`pass/crosscheck.go:306`（`v.Kind == capir.ViewForm && v.Mode == capir.ModeCreate` ⇒ write_only 语义）、
`pass/wire.go:110`（`p.Mode == ModeEdit && hasAction(...)` ⇒ 按页决定是否要 get 端点）、
`pass/wire.go:357/364/371`（三处按 `p.Mode` 分流）、
`pass/expand.go:191` + `lower_frontend.go:255/332`（⇒ write_only 字段投影）。
⚠️ 常量 `capir.ModeCreate/ModeEdit` **本身就定义在 CapIR 层**（`sc-mini/internal/capir/types.go:27-28`）。

**🔴 为什么「继续只挂 PS 视图」走不通（表达能力问题，不是偏好）**：
① `prespec.View`（`types.go:19-31`）**连 `Path` 字段都没有** ⇒ 无法表达「我服务 create 页」；
② `findView`（`spec.go:486`）**只有两个参数**（`entity, kind`）⇒ 两个视图时第二个**静默不可达**；
③ **不能用唯一性约束绕开** —— `manifest.yaml:325-350` 的 union 用例**刻意声明两个同 mode 视图并要求取并集**；
④ 🔴 **`internal/projection/wire` 完全不 import prespec**，`isEditForm(page *tir2.Page)` 签名里没有 spec
⇒ **wire 永远拿不到 mode** ⇒ `isEditForm` 只能继续按路径猜。

⚠️ **裁决「挂页面」**也**不解决**「一视图两页」（`crud.go:104/120/130` 一个实体仍生成 `/create` 与 `/:id/edit` 两页），
只是**让它变得可见** ⇒ **需连带裁「方案丙」或「方案丁」**，否则做完仍不对。
⚠️ **`isEditForm` 改读 `page.Mode` 必须与 CapIR 改动同批**（§4 纪律 8）。

### 3.2 🟡 其余待裁决 / 待定性项

| # | 事项 | 性质 | 优先级 | 出处 |
|---|---|---|---|---|
| 1 | **S3-0 矩阵 14 项逐档口径** | 🟡 口径裁决（未推进） | 中 | §2 表历史 |
| 2 | **C 批 `gin.v2` 改名追认** | 🟡 与 S3d 切换绑定 | 中 | §2 表历史 |
| 3 | **§41.10 遗留①：`mode` 缺省 = `edit` 是否认可** | 🟡 **已被 §45/§47 实质回答**（裁决①采纳方案丙：**强制声明，不许有缺省**）⇒ **此项已被后续裁决覆盖，建议关闭** | 低 | §41.10 / 裁决① |
| 4 | **`ps:*` 七条 pending 一条未删**（`lower.go:227-235`） | 🟡 **不阻塞**，是显式登记的缺口 | 中 | §30.2 / §44.7 / §46.7 |
| 5 | ~~`handler.go.jet` 的 `.Endpoint.Guards` / `.Name` 是否仍失效~~ | ✅ **已闭合（lead 补）**：`:259` 现读 `{{ .Kind }}`，由 `35c8a1f` 修复 ⇒ **不再是待裁决项** | — |
| 6 | **`entities.go:271-275` 的「one set, two names」不变量是否过期** | 🔴 代码语义决策（随输入形态而变，非恒真）。⛔ **依赖 #1 裁决**，不要先改 | 高（但须等 #1） | §51.3 |
| 7 | ~~**`main.go:244` help 文本漂移**（写 `v1 (default…)`，实为 v2）~~ | ✅ **已闭合（R23-B 核实：幽灵项）**：`:244` 现文已是 `v2 (default; …) or v1`，与 `:33` 一致；**已在 R18 批改掉**（`reports/R18-v2-ps-gate.md:86-95`）⇒ 见 §19.5 | — | §47.3 / §47.6#3 |
| 8 | 🔴 **`crm-gin` 的 T2 空洞**（旧 §4 裁决点 5） | ✅ **已决定维持 GAP-008 登记不阻断**，但**闸门结构上看不见它**：`conformance/targets.yaml:40-47` 声明 `required: true` 却 `scenarios: false` ⇒ gin's T2 **一个场景都没跑**，且 `internal/conformance/targetlayer.go:180` 的 `if entry.Scenarios` 使它**连 skipped 都不记**。⚠️ **阻塞 gin T2 真实执行的前置是 §2.1 的 `reset` inode 缺陷** | 中 | 旧 §4 #5（`gap.md:554` 引作「§16.3 发现的第五个裁决点」） |
| 9 | **`Z01–Z13` 保持 pending + 探针锁定** | ✅ **维持 pending，不因切换扩大范围**。探针已锁：`internal/compile/capabilities_probe_test.go` 的 `wantProbePending` 断言 pending **精确 15 项**（本轮已复核在位）。`pattern:*` 类属 S5b/S6a 承接的新增能力 | 低（已闭合，防回退） | 旧 §4 #4（`PROGRESS-ARCHIVE-R1-R5.md` §4 表） |
| 10 | **S3d 切换本体的其余 3 个旧裁决点已实质闭合** | ✅ **无需裁决**，保留供追溯：① v1 能力缺口（RC-02/RB-02/SR-01/SR-02 四项回归分别由 `92fce5c`/`b18c741`/`6402737`/`8c49c72` 闭合，GAP-006 全闭合，双轨 acceptance `8 通过 0 失败 0 skipped` EXIT=0）；② ownership merge 丢字段（`0511476` + `4168f76`，`merge.go:216-243` 在 `OwnershipField != ""` 块内携带两字段并对冲突 fail-closed，6 份 v2 golden + 2 份 CapIR golden 已 regen 且逐行归因零漂移）；③ KERN-015/016 号位 drift 已归零（`43e1ed7`/`64cefab`，BIR-013 改「暂不迁移」因 `bir.Entity` 无 `role` 字段、BIR-021 改指既有 `KERN-003`，**零新注册码**）。⚠️ ② 的修复过程中 **lead 给的判据 6 前提是错的**（漏了 level-2 与 examples 两个样例），由 agent 实测推翻 | 低（已闭合） | 旧 §4 #1–#3 |

### 3.3 📋 下一轮建议（owner 裁决后的批次顺序）

| 步 | 内容 | 性质 |
|---|---|---|
| 1 | **CapIR 加字段**（`capir.PageCap.Mode`）+ `crud.go` 三构造点赋值（`:104/:120/:130`） | **纯结构事实，无产品语义** |
| 2 | **lowering 一行赋值**（`tir2.Page.Mode` 字段已存在，`tir2/frontend.go:18-31`） | 机械接线 |
| 3 | **`isEditForm` 改读 `page.Mode`** ⇒ 收敛为单一 mode 载体 | ⛔ 必须与第 1 步同批或紧随 |
| 4 | ⚠️ **第 3 步之后**才处理「一视图两页」的真修法（方案丙：同 `(entity,kind)` 两个视图 + `findView` 按三元组取，⛔ 必须先解决 union 用例冲突；或方案丁：PS 加 `path` 维度） | 需产品语义裁决 |
| 5 | **最后**才是 `entities.go:271-275` 的不变量（依赖第 1 项裁决） | 语义决策 |
| — | 并行可做：`main.go:244` help 文本、`i18n.md:43` 悬空链接、`runner.go` 与 `projection.go` 的残留注释 | 纯文档/一行改 |

---

## 4. 纪律速查（写进每个派发 prompt）

**低成本回归（强制）**：一律用  
`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini/.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`  
（`build` / `test [pkgs]` / `conformance <ext>` / `regen <kind>` / `all`），日志落 `/tmp/scc-regress/*.log`，  
**只读一行摘要，禁止把 `go test ./...` 全量日志贴回上下文**。

**验证硬规则**

- 登记任何「已保护/已覆盖」之前先**塞垃圾**，闸门必须变红（已有先例：`conformance/level-2/procurement/expected/backend.ir.yaml` 从未被比较）。
- 涉及框架/运行时行为的断言**必须容器实跑**，不得标「推断」。
- 新增闭集取值必须改变产物；负例先行；golden 先 diff 逐条归因再落盘。

**本机陷阱**

- 无 `rg`；BSD grep 不支持 `\|` 与 `\b`，**静默返回 0**（假阴性）。用 `grep -E` 或 Grep 工具。  
  **否定性结论必须两种独立手段复验**（已两次把 owner 决策建立在错误前提上）。
- macOS `sed -i` 间歇失败 → 用 Edit 工具或 `perl -pi -e`。
- 容器镜像白名单：`scc-acceptance-php:8.4`、`mysql:8.0`；**禁止 pull/build**；`--pull=never`；`--no-dev`；长命令拆短（可能 SIGTERM 137）。

**提交**：禁止 `git add -A`；`gofmt` 只跑自己改过的文件；消息前缀 `feat(<主题>):` / `docs(<主题>):`。

**并行度（实测得出，非拍脑袋）**：同一 worktree 内并行**不超过 3 个**代码 agent；
**过多 agent 并行跑 docker/conformance 会触发本机 shell 全端口 SIGTERM**。
纯文档任务（S6b-A/S6c）**不占额度**。（先例：R3 同日并行 3 个 = 实测上限；§5 表同此结论。）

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

## 6. R16–R19 各批结论（R16–R19 = §42–§52 的压缩版）

> 每批只留**结论 + 关键证据（文件:行号）+ 未完成项**。
> **派发单全文与 agent 报告的逐条复述已去掉**，全部在 `reports/` 里 ⇒ 按需点开，⛔ 不要复制回本文件。

### 6.1 R16（§42–§44）：两批并行交付 —— 页面列改由 PS 派生 + `mode` 缺省取证

**交付**：`r16-pagecol`（`1c16e03` 代码 + `3bada87` 报告 `reports/R16-page-columns-from-ps.md`）、
`r16-dossier`（`69d0823` + `c848a58`，报告 `reports/R16-decision-dossier.md`）。

| 结论 | 关键证据 |
|---|---|
| ✅ **验收判据达成：跨检按构造通过，且校验方零改动** | `git diff c948f53..HEAD -- internal/projection/wire/wire.go` **完全为空**；`wire.go:397` fail-fast 原样在位；`runner.go`/`merge.go` 零改动 |
| ✅ **采纳方案：在 lowering 处按 L2 收窄**，不把 `Project` 接进 v2 | 否掉三条备选（复用 `Project` 要给 `tir2.PageCol` 加字段；新增 `ProjectV2` 会把「只追加不收窄」的缺陷形态照抄一遍） |
| ⚠️ **两个设计细节** | ① 判定跑在 `responseKeys` **展开上而非逻辑名**（否则部分携带的复合列会过了收窄再死在跨检上）；② `page.ListColumns` 保留为「顺序与候选集」来源 —— **收窄是过滤不是替换**（替换会改顺序 ⇒ golden 变动而归因不清） |
| ⚠️ **`readShape` 别名已修** | 见 §5.11（代码违反了自己注释声明的契约） |
| ✅ **`TestPresentationX6V2IsPSIndependent` 新增** | R16 最高价值产出 |
| 🔴 **`r16-dossier` 推翻 lead 4 条前提**（lead 已复核，**4 条全部成立**） | ① 闸门在 `psdriven.go:164` + `prespec/types.go:57-62`，**`wire_readshape.go:106` 在本仓不存在**；② form 视图是 **11 处 / 7 文件**（x6 另有 **10 个 negative 夹具** + manifest 里 **4 个内联 patch 视图**）；③ 阻塞① 是**对象错了一层**（`tir2.Page.Mode` 早已存在，注释 `Not emitted yet`）；④ **有四个 mode 载体**，新增 `ProjectedView.Mode`（`projection.go:67`，语义 `list\|get`，**与 `create\|edit` 同名不同义**） |
| 🔴 **分歧不可表达且静默** | 一个 form 视图 ⇒ 两个页面（`crud.go:119-138`）；`findView` 取第一个 ⇒ 第二个**静默不可达**；`codes.go:241-328` 的 `PRES-PROJ-001..008` **无一覆盖** mode/path 不一致；wire 包**完全不 import prespec** |
| 🔴 **lead §42.5「都必然错」被实测推翻** | L2 `GetKeys` 聚合**遍历全部视图**（`psdriven.go:116,205`）⇒ 两个视图的**并集与单视图完全相同**；端到端实测插第二个视图后产物**完全不变** ⇒ 应收窄为「**两个选项在树上都不产生错产物**」 |
| 🔴 **更硬的根因** | **`prespec.View` 连 `Path` 字段都没有**（`prespec/types.go:19-31` 只有 `ID/Entity/Kind/Mode/Columns/Fields/Groups/Blocks/Includes`）⇒ **per-page mode 不是「没实现」，是「无法表达」** |

**R16 未完成项**：`§41.7` 未闭合（v2 仍不过 `presentation.Project`；`ps:*` **七条 pending 一条未删**）；
列的**顺序**与 **Label 覆盖**仍是 BIR 的；`projection.go:58-60` 注释「GetKeys ≡ ListKeys」**已过时未改**（⚠️ agent 警告下一个人会照它重新引入别名）；
`probe1/probe3` 未固化成 testdata 夹具（见 R17）；未跑容器级 PHP/MySQL 验收（合理，未触碰运行时）。

### 6.2 R17（§45–§47）：裁决① 落地 —— `mode` 强制声明 + CI 级 golden 证据

**交付**：`r17-evidence`（`1c12cfb` + `3b0316e`，报告 `reports/R17-column-evidence.md`）、
`r17-modemandatory`（`51f3312`，报告 `reports/R17-mode-mandatory.md`）。

| 结论 | 关键证据 |
|---|---|
| ✅ **裁决①落地**：schema 加 `required:[mode]` + **移除 `default: edit`**；`validateStructure` 新增缺 `mode` 报错、**复用 `PRES-001`，未新注册码**；**11 处 form 视图补 `mode`**；`negative/` 下 **4 个夹具必须补**（否则改因「缺 mode」而红、**掩盖各自本来的失败原因**） | 取值**一律 `edit`** 的依据：`EffectiveMode` 旧缺省本就是 `edit` ⇒ **零语义变化、golden 零 diff** |
| ✅ **`EffectiveMode` 保留**（agent 判断，lead 认可） | 强制声明后空值分支对**已校验**规格不可达，但 `prespec` 是**无 IR 依赖的可移植包**，projection 与 v2 直调构造 `View{}` ⇒ 删它会让**任何跳过校验的调用方** `PrefillsEntity` **静默翻转为 false**（比现在更危险） |
| ✅ **夹具设计：判别列 + 对照组** | `internal/lower/testdata/ps-narrow-list-columns/`：`Order` BIR `[code,note,channel]` vs PS 授予 `[code,note]`（**判别列 `channel`**）；`Customer` 全授予（**对照组**）。⚠️ **对照组不可省** —— 没有它，「删光所有列」这种实现也能让夹具通过 |
| ✅ **4 次塞垃圾全部变红** | ① 门控加 `&& false` ⇒ 编译失败 `wire: page /orders reads key "channel"…`；② `GetKeys` 别名回 `ListKeys` ⇒ golden 漂移；③ golden 塞垃圾 ⇒ `golden drifted`；④ 🔴 **把 PS 加宽到授予 `channel`** ⇒ 3 测试全红（含夹具自检 `no entity … discriminates`）。**注入④ 最高价值**：挡的是「**夹具重新变不敏感 ⇒ 闸门悄悄变空**」这个失效模式本身 |
| ✅ **`TestPSNarrowFixtureStaysDiscriminating` 读夹具自己的 BIR 声明 + 编译产物**，⛔ **不读重述的常量** | **这是防「闸门空转」的正解**（常量会随夹具漂移、就不再是断言） |
| ⚠️ **agent 对 lead 预期的一处重要修正** | lead 预期「破坏列门控 ⇒ golden 字节漂移」⇒ **实际形态不同**：门控与跨检读**同一个载体** `dp.ListKeys` ⇒ **「门控失效」结构上必然表现为「跨检报错」**。⇒ **证据形式与预期不符时，收敛到能证明的那句话，比硬凑符合预期更重要**（字节漂移证据实际来自注入②③） |
| ⚠️ **agent 补正的 lead 事实错误** | **`crud.go:113` 的 `e.ListCols` 来自实体级 `list_columns`**（`internal/pass/expand.go:136` → `HostEntityFrom`），⛔ **不是 `crud` pattern 的 params**；实体不声明时它为空 ⇒ 若按 lead 的错误理解造夹具，会造出「BIR 列为空 ⇒ 无判别列」的**废夹具** |
| 🔴 **门控在默认管线上是空的**（§47.3 lead 实测升级） | R18 之前：`scc compile --pipeline v1` **失败**（`PRES-001 …`）vs `scc compile`（**默认**）**成功 exit 0**。⚠️ `cmd/scc/main.go:33` 是 `pipeline := compile.PipelineV2` ⇒ **v2 是默认值，不是可选路径**。⛔ **不是本批引入的缺陷**（`compile.go:303-308` 注释自陈是既有缺口）⇒ 但**使 owner 的裁决在默认路径上暂不生效** |
| ⚠️ **agent 拒绝留下假闸门**（判断正确） | 写好的负例 `negative/duplicate-view-key.yaml` 因无法接线已删除，理由：「留在 `negative/` 下无人读取会**看起来像闸门实际不是**，**留假闸门比留缺口更糟**」。⚠️ **接线做不到是两扇门被 lead 文件域关上了**：负例需注册进 `runner.go:869` 的**字面量切片**（lead 禁改 `runner.go`）；改用 manifest 新用例又属「重构夹具结构」⇒ **这是 lead 的约束设计有缺口，不是 agent 的问题** |

### 6.3 R18（§48–§49）：v2 接上 PS 校验诊断 —— **裁决① 已在默认管线真实生效**

**交付**：`r18-v2gate`（`3688006`，5 文件；报告 `reports/R18-v2-ps-gate.md`）。

| 结论 | 关键证据 |
|---|---|
| ✅ **lead 独立复现缺口真的关上了** | 隔离副本 `/tmp/r18-verify` @ `3688006`，用**同一个 mode-less form 的 PS**：R18 之前 **exit 0 静默接受** → R18 之后 **exit 1** `PRES-001 …form view requires mode (create\|edit)` |
| ✅ **exit code 顾虑实测不成立** | `runner.go:950-964` 的 `runInvalidInputNoPublish` **显式钉 `Pipeline: PipelineV1`** ⇒ 那批负例**从不经过 `runV2`** ⇒ v2 门控对其退出码**物理上不可能有影响** ⇒ 当年 `compile.go:288-308` 注释里「会改动 conformance 已记录的 exit code」的顾虑**在当前代码状态下不成立** |
| ⚠️ **`:309` 的丢弃是有意设计，不是忘记** | `compile.go:288-308` 原文自陈：*"Two things this wiring **deliberately does NOT do** … because they are **separate decisions with their own blast radius** … **it IS a hole, and it is now the one that matters, so it is recorded rather than left to be rediscovered.**"* |
| ✅ **旧注释被同步改写而非删掉留矛盾** | `:288-308` 改写为「PS **is** a build-fatal gate on the v2 path（owner's R18 ruling）」并说明「无 PS 仍非致命」的理由 ⇒ **代码与注释一致** |
| ⚠️ **agent 的结论强度自我限定正确**（值得肯定） | 它明确写「**仅覆盖本次实测的两条 T0 口径，未跑 `--level 2`**」，并指出若将来负例改走 v2 计数「**会**」变且那是预期的 ⇒ ⛔ **没有把「实测不变」吹成「任何配置下都不变」** |
| ⚠️ **R18 残留（未越界，已登记）** | ① 🔴 `runner.go:956-963` 注释现已过期（**必须修的**，见 §5.14）；② `prespec.EffectiveMode()` 缺省分支已成**死路径**（**可延后**，非矛盾）⇒ **不应混为一批** |

### 6.4 R19（§50–§51）：注释一致性小批 —— **三处注释恢复一致，零行为变更**

**交付**：`r18-constraintdoc`（`2a75a7f`，**3 个 `.md`，零代码**；报告 `reports/R18-constraint-wording.md`）、
`r19-commentfix`（`e517f7c`，4 文件；报告 `reports/R19-comment-consistency.md`）。

| 结论 | 关键证据 |
|---|---|
| ✅ **每行 diff 都是注释行** | `git diff \| grep -vE '^[+-][[:space:]]*(//\|#)'` **输出为空**；`go build` exit 0；`go test -count=1 ./...` **19 ok / 0 FAIL / exit 0**；conformance 单跑 **T0 77 = 基线**；`required: [mode]` **保留未动** |
| ✅ **活误导已按「记录而非删除」修正** | 见 §5.8 |
| ⚠️ **agent 纠正 lead 对缺陷 3 的前提**（本批最有价值） | 见 §5.6（`entities.go:265-276` 仍是「one set, two names」，**是复制不是别名**） |
| ⚠️ **一处有意未改** | 见 §5.14（`runner.go:775` 的 "consumes no PS" 仍为真） |
| 🔴 **`r18-constraintdoc` 修正了 6 处位置** | `PROGRESS.md` §45.3/§45.1/§45.4/§47.2 + `.workbuddy/memory/2026-10-12.md:165`（⚠️ **tracked 文件，lead 的 prompt 只写了 `docs/**` ⇒ 差点漏掉**）。⚠️ **双手段检索一致**（Grep 工具 + `/usr/bin/grep -rn -E`）+ **「已知位置反查」自证手段能采到**；agent 另诚实区分了 `corpus/*`、`theory/*`、`docs/rfcs/*` 里的**同形词无关命中** |
| ⚠️ **`ProjectedView.Mode` 与 `prespec.View.Mode` 同名不同义** | `projection.go:67` 是 `list\|get`，`prespec.View.Mode` 是 `create\|edit` ⇒ ⚠️ **「让 `isEditForm` 读 `page.Mode`」若不加区分，极易把两者混用** |
| ⚠️ **3 处行号漂移已校正**（本节论证全靠行号定位） | `spec.go:472`→`:486`、`spec.go:394`→`:408`、`lower/frontend.go:41`→`:51` |

### 6.5 R16–R19 全局未完成项（**新会话的真正待办**）

| # | 事项 | 性质 | 出处 |
|---|---|---|---|
| 1 | ⛔ **决策点②**（`mode` 挂页面 vs 只挂视图） | 🔴 **阻塞项**，见 §3.1 + §3.3 批次顺序 | §50.6 / §51.5 |
| 2 | **「一视图两页」的真修法**（方案丙/丁） | 🔴 依赖 #1 | §52.5 |
| 3 | `entities.go:271-275` 的「one set, two names」不变量是否过期 | 🔴 **依赖 #1**，⛔ 不要先改 | §51.3 |
| 4 | `ps:*` 七条 pending 一条未删（`lower.go:227-235`） | 🟡 显式登记的缺口，不阻塞 | §30.2 |
| 5 | ~~`main.go:244` help 文本漂移（说 v1 默认，实为 v2）~~ | ✅ **幽灵项**（R23-B 核实，`lead` 亲验）⇒ **关闭**，见 §19.5 | — |
| 6 | ~~`docs/patterns/i18n.md:43` 悬空链接 → 应指 `RFC-0007 §11.6`~~ | ✅ **已修**（R23-B，单行改动，`lead` 亲验 `git diff`）⇒ **关闭**，见 §19.5 | — |
| 7 | `runner.go:956-963` 过期注释 | ✅ **已在 R19 修掉**（`e517f7c`）⇒ **本项关闭** | §49.5#1 |
| 8 | `projection.go:58-60` 的 `GetKeys ≡ ListKeys` 注释 | ⚠️ **R19 已改写**（按 §5.6 的收窄表述）⇒ 关闭 | §44.7#3 |

---

## 7. 历史节索引（已移出本文件，**章节号原样保留**）

| 归档文件 | 覆盖章节 | 行数 |
|---|---|---|
| `PROGRESS-ARCHIVE-R1-R5.md` | R1–R5（§3.x / §16 等） | ~2400 |
| `PROGRESS-ARCHIVE-R6-R17.md` | **§6–§41**（R6/R7/R8/R11/R12/R13/R14/R15 的完整叙事） | 1953 |

⚠️ **需要查具体行号的原始论证时**（例如「§43.5 那条口径是怎么测的」），去归档文件按章节号找 ——
**章节号没有变**，`## 17.` 仍是 `## 17.`。
⛔ 除此之外**不要读归档**。
---

## 6. R20 复核：压缩完成（**3103 → 454 行**）+ agent 推翻 lead 3 处前提

> 提交 `7257854`（3 个 `.md`，**未动任何代码**）。报告 `reports/R20-progress-compress.md`。
> **lead 已独立复核**：`PROGRESS.md` **454 行**（≤700 ✅）· 归档 **1953 行**（§6–§41 原文，**章节号原样**）·
> **15 条要素逐条 `grep` 全部命中**（§5.1–§5.15）。

### 6.1 ✅ 归档约定（照2026-10-11 的先例）

| 文件 | 内容 | 行数 |
|---|---|---|
| `PROGRESS.md` | **当前断点**（§0 速览 · §2 状态 · §3 待裁决 · §4 纪律 · §5 本轮 15 条纪律 · §6 本节） | **454** |
| `PROGRESS-ARCHIVE-R6-R17.md` | **§6–§41**（R6/R7/R8/R11/R12/R13/R14/R15 完整叙事） | 1953 |
| `PROGRESS-ARCHIVE-R1-R5.md` | R1–R5（既有） | ~2400 |

⚠️ **章节号原样保留**（`## 17.` 仍是 `## 17.`）⇒ `gap.md` 等外部文档的 `§16.x` 引用仍有效。
⚠️ §5 每条纪律都标了**原节号**，可双向定位。

### 6.2 ⚠️ **agent 推翻的 lead 3 处前提**（lead 全部采纳）

| # | lead 前提 | 实测 | lead 判断 |
|---|---|---|---|
| 1 | 行数 **2965** | **3103** | ✅ 我给的是**压缩前**的数字，它数的是**压缩前一刻**（含我随后追加的 §52）⇒ **lead 的数字本身没错，但我给的时候已过时** |
| 2 | ⚠️ **完全未提及 §52**（138 行，最新提交 `e5be959`） | **§52 存在**，且是**当前唯一待裁决项（决策点②）的完整证据链** | 🔴 **lead 犯的是时序错误**：我**先派发压缩、后写 §52** ⇒ agent 读到的是我没预见的版本。**它选择保留并提炼进 §3.1，是对的** |
| 3 | 「§3–§5 不要保留」 | ⚠️ **§4/§5 含仍有效事实**（gin T2 空洞 `targets.yaml:40-47` + `targetlayer.go:180`、Z01–Z13 探针锁定、ownership merge `0511476`/`4168f76`、并行度 ≤3 实测纪律、gin reset 三条候选修法） | ✅ **agent 选择「不删内容、改提炼」是对的**——直接删会**丢事实**。lead 的字面要求**过宽**，它**超出字面要求保护了内容**，判断正确 |

⚠️ **判据意义**：**#2 是「lead 的顺序错误」而非「agent 读错」**——
⇒ **派发压缩/重组类任务时，必须先冻结内容再派**，否则 agent 会遇到 lead 自己制造的意外版本。
⚠️ **#3 又一次证明「不要照字面执行会丢事实的指令」**（同 §47.2/§51.2 的模式：lead 的一次推断，
三次分别漏了消费者、路径、和「字面 vs 事实」的边界）。

### 6.3 ✅ §2 待派发表：**本轮划掉 4 项**（比 lead 预估多 1 项）

| 划掉项 | 依据 |
|---|---|
| `PAT-WARN-004/005`+`KERN-026` | 上轮已处置（code-drift 批） |
| **S3b 收尾批 SR-01/02 部分** | 🆕 agent 新发现：`sr-fix` 批已完成于 `8c49c72`，模板 8 处关键行在位，M1 **7/10 → 9/10** |
| **PS 接入 v2** | 🆕 agent 新发现：R12/R16/R17/R18 **四批已落地** ⇒ 残留是 `ps:*` 七条 **pending**（`lower.go:227-235`，由 `capabilities_probe_test.go` 精确钉住）**而非「未接入」** ⇒ 已转入 §3 第 4 项 |
| **`handler.go.jet` Guards** | 🆕 **lead 补**（见 §6.4） |

⚠️ **拆 1 项**：`S3b 收尾批` = SR-01/02 ✅ + **migration 关键词索引 🟡 仍待补**
（`reports/S3b-laravel-cap.md:35` + `README.md:127`，grep 3 处全是待办无实现）。
⚠️ **改 1 项**：`gin reset inode` **行号漂移** `:283-285` → **`:314-316`**（近 4 次提交均未碰该段）。

### 6.4 ✅✅ **lead 闭合 agent 诚实登记的「未定性」项**（本节最重要）

agent 报：`/usr/bin/grep -n 'Guards' templates/gin.v2/overlays/handler.go.jet` **未命中**
⇒ 按「没采到 ≠ 不存在」**拒绝下结论**，把缺口诚实登记并交下一轮。**判断正确。**

**lead 用同一手段复验⇒ 命中了**：`:256` `{{- if .Endpoint.Guards }}`、`:259` `{{ .Kind }}`。
⇒ **结论**：`handler.go.jet:259` 曾读 `tir2.Guard.Name`（当时不存在的字段），
**已由 `35c8a1f` `fix(gin): 模板读 tir2.Guard 的 .Name，改为 .Kind` 修复**
⇒ **缺陷早已闭合，但旧 §5 表没更新**（又一个腐化实例）。

⚠️ ⚠️ **本项目第 N 次「没采到 ≠ 不存在」的实证，且这次两面都成立**：
- **agent 侧**：「没采到就不下结论」**正确**（对比 lead 曾因此派过幽灵任务）
- **lead 侧**：**必须复验 agent 的「没采到」**——
  否则**已修好的项会永远挂在待派发表上**，成为下一轮的噪声源。
⇒ **推广**：**否定性结论要两段复审**——先确认「确实没有」，再确认「检索手段本身有效」。

### 6.5 ⏳ 仍未完成（agent 如实登记）

1. §3.2 #10 里 `92fce5c`/`b18c741`/`6402737` 三个提交号系**从旧 §4 原文转录**，
   agent 只复核了 `8c49c72` ⇒ 要严格可核需逐个核。
2. `handler.go.jet` 的定性 ——✅ **已由 lead 闭合**（§6.4）。

---

## 7. ✅ owner 裁决②：**`mode` 挂页面**（CapIR/PageCap），R21 派发（2026-10-12 21:15）

> **裁决**：`mode` 挂页面（`capir.PageCap.Mode` → `tir2.Page.Mode`），**不采用**「只挂 PS 视图」。
> ⛔ **本裁决不包含「一视图两页」的真修法**（§52.5 的丙/丁）—— owner 裁定按 §52.8 的
> **5 步顺序**推进，**第 4 步另需产品语义裁决**。

### 7.1 ✅ lead 派发前核实的 5 条事实（决定实现方式）

| # | 事实（lead 亲读） | 对实现的含义 |
|---|---|---|
| 1 | 🔴 **`tir2.Page.Mode` 的 tag 是 `yaml:"mode,omitempty"`**（`tir2/frontend.go:27`） | ⚠️ **`omitempty` 不救你**——一旦填值，**每个 form 页的 golden 都会多一行 `mode:`** ⇒ **产物必变**，这是**预期**而非回归 |
| 2 | **`tir2.Page{}` 全仓唯一构造点**是 `internal/lower/frontend.go:51` 的 `lowerPage` | ⇒ **赋值点唯一**，接线只有一行 |
| 3 | **`capir.PageCap{}` 生产构造点共 4 处**：`crud.go:104/120/130` + **`search.go:171`** | ⚠️ **不止 3 处**——`search.go:171` 是第4 处，**lead 此前漏计**，已在 prompt 中更正 |
| 4 | **`isEditForm` 只有一个调用方**：`internal/projection/wire/wire.go:501` | ⇒ 改判定的影响面封闭 |
| 5 | **43 个 golden 文件含 `kind: form`**（其中 10+ 个是 v2 golden） | ⇒ **golden 变化面较大**，必须**逐个归因**，⛔ 不得整体 regen 了事 |

⚠️ **事实 3 是 lead 的错**：§52.8 与 §50.3 都写「`crud.go` 三个构造点」，
**漏了 `internal/pattern/search.go:171`** ⇒ 已在本节更正并写进 R21 prompt。

### 7.2 🔴 一个必须在裁决里说清的后果（**owner 已知悉**）

**挂页面 ⇒ `mode` 会出现在 v2 golden 里**（事实 1）。
⇒ 这**不是**「顺手加个字段」，而是**产物形态变化**。
⚠️ 但它是**正确的方向**：sc-mini 的 `tir.Page.Mode`（`json:"mode,omitempty"`）**同样会序列化**，
且 sc-mini 有 6+ 处消费它 ⇒ **产物里没有这个字段，target 就无从消费**。

⚠️ **因此 R21 的判据必须包含**：**逐个 golden 归因**（每个 form 页恰好多一行 `mode:`，
且**取值与该页路径一致**——`/create` 页得 `create`、`/:id/edit` 页得 `edit`）。
⛔ **若出现「`/create` 页拿到 `edit`」⇒ 立即停下报告**，那是取值逻辑错了。

### 7.3 📋 R21 派发（1 个 agent，单批完成 §52.8 的第 1–3 步）

**为什么合成一批而不是三批**：`isEditForm` 改读 `page.Mode` **依赖** CapIR 新字段
⇒ §52.8#3 已警告「必须同批，否则 wire 会读一个还不存在的字段」。
⇒ **第 1、2、3 步必须同批**，第 4 步（丙/丁）另批。

| 步 | 内容 | 文件 |
|---|---|---|
| 1 | `capir.PageCap` 加 `Mode` 字段 + **4 个**生产构造点赋值 | `internal/capir/types.go`、`internal/pattern/crud.go`、`internal/pattern/search.go` |
| 2 | `lowerPage` 一行赋值 | `internal/lower/frontend.go:51` |
| 3 | `isEditForm` 改读 `page.Mode`（收敛为单一来源） | `internal/projection/wire/wire.go` |

⚠️ **⛔ 本批不做**：§52.5 的丙/丁（一视图两页）、`entities.go:271-275` 的不变量。
⚠️ **⛔ 本批不改**：`internal/presentation/`、`internal/prespec/`、`schemas/`、
`internal/compile/compile.go`、`internal/conformance/runner.go`。

---

## 8. ✅ R21 交付：`mode` 挂页面落地（**168 行 golden 全为 `mode:`，零翻转**）

> 提交 `308a7e1`（代码）→ `69c9a02`（golden）→ `1e244a2`（报告）。报告 `reports/R21-mode-on-page.md`。
> **lead 已逐条独立复核**（非采信）：build exit 0 · `go test -count=1 ./...`
> **exit 0 / 19 ok / 0 FAIL / 7 无测试** · conformance **单跑 77 / 聚合裸跑 50，均与基线一致**。

### 8.1 ✅ 三步落地（§52.8 第 1–3 步）

| 步 | 实现 | 位置 |
|---|---|---|
| 1 | `capir.PageCap` 加 `Mode` + 常量对 `ModeCreate/ModeEdit` | `internal/capir/types.go:863`（常量 `:848-849`） |
| 1 | **4 个**构造点赋值：`crud.go` list 页**不填**、`/create`→`create`、`/:id/edit`→`edit`；**`search.go` 是 list 页 ⇒ 不填** | `internal/pattern/crud.go`、`internal/pattern/search.go` |
| 2 | 一行贯通 | `internal/lower/frontend.go:53` |
| 3 | `isEditForm` 改读 `page.Mode == "edit"`，**停止按路径反推** | `internal/projection/wire/wire.go:553` |

⚠️ **常量定义在 `capir` 包**——与 sc-mini（`~/Projects/sc-mini/internal/capir/types.go:27-28`）**同构**。

### 8.2 ✅ **golden 逐文件归因（lead 独立复核：结论成立）**

lead 用**独立手段**复核：
- `git show 69c9a02 --stat` ⇒ **20 files changed, 168 insertions(+), 0 deletions**
- ⚠️ **过滤掉所有非 `mode:` 的新增行⇒ 输出为空** ⇒ **168 行全部是 `mode: create|edit`**
- **0 处list 页带 mode**：抽样 `crm` 确认 `/customers`（list）无 `mode`，而 `/customers/create` → `mode: create`、
  `/customers/:id/edit` → `mode: edit` ⇒ **取值与路径处处一致**
- agent 的分层归因：CapIR `capability.ir.yaml` 8 文件/56 项 + v2 `frontend.ir.v2.yaml` 12 文件/112 项 = **168**
- ⚠️ **v1 `frontend.ir.yaml` 9 个确未触碰**（lead 复核：golden 提交里无此类文件；
  且 `internal/tir/types.go` 的 v1 `tir.Page` **确实无 `Mode` 字段** ⇒ agent 的依据成立）

⇒ **「产物必变」的预测成立，且变化形态完全符合预期**（§7.2 的判断被证实）。

### 8.3 ⚠️ **agent 推翻 lead 前提④：判定翻转 = 0，不是「两页都变false」**

lead 在 prompt 里写「`/create` 页的判定**会从 true 翻成 false**，这是行为变更」⇒ **错**。

**lead 已独立复现**（写了一个 3 行 Go 程序实测）：
```
/customers/create        contains(:id)=false
/customers/:id/edit      contains(:id)=true
/quotes/edit             contains(:id)=false
```
⇒ **`/create` 本就不含 `:id` ⇒ 旧实现判它 `create`，从未误判为 edit**
⇒ **两个载体恒一致，翻转数 = 0，wire 产物与诊断逐字节不变**。

⚠️ **agent 的双重复验值得称道**：① 换独立写法重算同集合⇒同样 0；
② **反向对照**：同一判别跑在**人为交换**的副本上⇒**报出 2 处不符**
⇒ **证明它「有能力变红」**，不是恒真。

⚠️ **lead 的错误来源**：我凭「crud 生成两个 form 页」推出「两个都是 edit」——
**没验路径串是否真的含 `:id``**。⇒ **与 §7.1 事实4 同型：又是没实测就下判断。**
⇒ **推广：凡「行为会翻转」的预测，必须先跑一次最小探针确认旧行为，
不要靠「结构上应该怎样」推。**

### 8.4 ✅ 空 `page.Mode` 的处理（agent 判断，lead 认可）

判「**非 edit**」，并在注释里写明**双向代价**（lead 已读原文）：
- 当成 `create` ⇒ **丢掉 edit 预填**（静默丢失一次活的读）
- 当成 `edit` ⇒ **凭空引入 GET `/:id` 消费者**
⇒ 「**两者都不安全 ⇒ 老实的读法是「未声明 ⇒ 非 edit」+ 注释说明为什么**」
⛔ **未改成显式报错**（行为变更需owner 裁决）—— 判断正确。

⚠️ 唯一真实触发处是 `wire_test.go` 手工构造的夹具（不走 Lower）
⇒ agent **补上了夹具本该声明的 `mode`**，而**不是绕过空值逻辑** —— 两者区别很关键。

### 8.5✅ 判别力注入 3 处，**红在不同位置**

| 注入 | 红点 |
|---|---|
| `==`→`!=` | `wire_test.go:177`（create 的 POST submit） |
| `&& false` 恒假 | **`wire_test.go:196`**（edit 的 detail 预填，**与①不同行**） |
| **生产者侧** `crud.go` 交换 create/edit | **4 个包变红** |

⚠️ 3 次全部还原，与 HEAD **零差异**。

### 8.6⚠️ agent 自查出的**两次「采到了 ≠ 采对了」**（本项目第 3、4 次）

1. **扫描器第 2 版静默采到 0 个页面**（假阴性）——
   ⚠️ **「0 错」看起来像「通过」** ⇒ agent 加了 `entries==0 ⇒ 返回2` 的**硬失败自检**。
2. **第 3 版才发现 `tir2.Page` 首字段是 `Derives`**——
   带 `derives` 的页以 `- derives:` 开头，**`kind:` 行没有短横** ⇒ 初版解析漏掉这类页。
3. ✅ **扫描器先自证后使用**：4 份已知样本（原件/ 交换取值 / list 加 mode / 删 form 的 mode）
   要求给出 **4 种互不相同**的结果，实测做到。
⚠️ **另排除一处假阳性**：扫描器最初报 9 个 v1 `frontend.ir.yaml`「缺 mode」——
agent **两段复审**（① 提交清单无此文件 ② 通读 v1 `Page` 结构体确认无 `Mode`）⇒ **判为假阳性**。
（**这正是记忆 §22「否定性结论要两段复审」的应用**。）

### 8.7 ⏳ 未完成项（agent 如实登记）

| # | 事项 | 性质 |
|---|---|---|
| 1 | ⛔ **「一视图两页」未修**（按文件域）：`findView` 仍是 `(entity,kind)` 匹配，两页仍命中同一视图 | **等owner 裁丙/丁** |
| 2 | ⛔ 空 `page.Mode` 未改为显式报错 | 行为变更，需 owner |
| 3 | ⚠️ **未加「form 页必须声明 mode」的校验**：当前空值**仅靠注释约束、无闸门** | 需先确认不打脸 `registry_merge_test.go` 等按纪律未改的夹具 |
| 4 | ⚠️ **未加「mode 与路径必须一致」的测试断言**：本批只证明「当前一致」，**没钉住** | 要等第 1 项（PS mode 与 route 可分开）才成立 |

⚠️ **第 3 项是本批最值得注意的缺口**：**门控缺失**，当前靠约定而非闸门。
⇒ 但它**不能在本批补**（会打脸按纪律未改的夹具）⇒ **应作为下一批的独立任务**。

---

## 9. 📋 丙 vs 丁 方案对比（owner 21:41 提问，lead 基于 sc-mini 源码取证）

> ⚠️ **本节推翻了我在 §52.5 对两方案的描述**——当时我写「sc-mini 的常量在 CapIR、页面是落点」
> 就以为丁（`path`）也可行。**读完 sc-mini 全链后发现：sc-mini 只实现了丙，且它根本不需要丁。**

### 9.1 🔴 决定性事实：**sc-mini 只有丙，没有丁**

| # | 事实（lead 亲读 sc-mini） | 位置 |
|---|---|---|
| 1 | **视图 ID 本身就是 mode 化的**：`viewID(entity, kind, mode)` ⇒ `customer.form.create` / `customer.form.edit` | `internal/pass/expand.go:499-505` |
| 2 | **视图来源是 `registry.PageIntent{Kind, Mode}`**，**不是 PS** | `internal/registry/types.go:227-230` · `expand.go:164-179` |
| 3 | 🔴 **sc-mini 根本没有 `findView`** ⇒ **不存在「PS 视图匹配到页面」这个问题** | `grep 'func findView'` 在 `~/Projects/sc-mini/internal/` **零命中** |
| 4 | **wire 层按 `ViewID` 分流**，而 ViewID **含 mode** ⇒ **天然区分 create/edit** | `wire_readshape.go:106` `modeByID[v.ViewID]` · `tir/frontend.go:339` |
| 5 | sc-mini 的 `capir.View` **同时有 `Mode` 和 `Path`** | `capir/types.go:130-142` |

⚠️ **第 3 条是本节的关键**：**sc-mini 没有「一视图两页」这个问题**，
因为它的**视图就是页面**（视图从 registry 的 `PageIntent` 展开，一 intent 一 view 一 page），
**PS 从不参与页面选择**。

⇒ **丙是 sc-mini 的既有形态；丁是我方自己发明的形态，sc-mini 里没有对应物。**

### 9.2 ✅ 两个方案的本质差异（一句话）

| | **丙**（`findView` 按 `(entity,kind,mode)` 取） | **丁**（PS 加 `path`，`findView` 按 `(entity,kind,path)` 取） |
|---|---|---|
| **本质** | **给视图加一个「它服务哪类页面」的标签** | **给视图加一个「它是哪个 URL」的标签** |

⚠️ **关键洞察**：`path` 在 sc-mini 里**已经是 `capir.View` 的字段**（`:136`），
**但它在 sc-mini 里是「页面自己的地址」，不是「视图的匹配键」**
⇒ **sc-mini 从不用 path 找视图，因为不需要**。

### 9.3 📋 逐维度对比

| 维度 | **丙** | **丁** |
|---|---|---|
| **sc-mini 同构** | ✅ **完全同构**（`viewID` 含 mode、`modeByID[ViewID]` 分流） | ❌ **sc-mini 无此形态** |
| 与 R21 的衔接 | ✅ R21 已把 `mode` 落到 `tir2.Page` ⇒ **「按 mode 找视图」有事实基础** | ⚠️ `page.Mode` 有，但**页面 path 早已有**（`Page.Path`）⇒ 也能匹配 |
| 改动面 | `prespec/types.go`（View 加 `Mode` 的**语义**）+ `presentation/spec.go:486` `findView` + schema | `prespec/types.go`（**加 `Path` 字段**）+ `presentation/spec.go:486` + schema + **viewID 约定** |
| schema 改动 | `mode` 已存在且必填（R17 落地）⇒ **可能只改 `findView`** | ⚠️ **必须新增 `path` 属性 + 与 `mode` 的关系规则**（能否共存？） |
| 与 union 用例的冲突 | 🔴 **冲突**（§9.4 详述） | ⚠️ 冲突面**较小**（union 用例的两个视图**没声明 path** ⇒ 需定「无 path 时怎么办」） |
| **多视图的能力上限** | ✅ 一个实体最多 **2 个 form 视图**（create/edit）+ 任意 list | ✅ **任意多个**（同一 entity+kind 可声明不同 path 的多个视图） |
| 表达「一视图多页」 | ❌ 不能（一个 mode 一个视图） | ❌ **也不能**（一个 path 一个视图） |
| 判别键的稳定性 | ✅ **语义稳定**（create/edit 不随 URL 改而变） | ⚠️ **绑死 URL** ⇒ 改路由就要改 PS |
| 与 `PageIntent` 的关系 | ✅ **正是 sc-mini 的 `PageIntent.Kind+Mode`** ⇒ 与 registry 层天然对齐 | ❌ registry 层**没有 path 概念** ⇒ 引入第三套词汇 |

### 9.4 🔴 丙的真代价：**必须先解决与 union 用例的冲突**（§47.2 已证过一次）

`conformance/extensions/presentation.x6/manifest.yaml:325-350` 的用例
`data_projection.p3_l2_read_keys_and_view_modes` **刻意声明两个同 `(entity,kind,mode)` 的视图**：
- `customer.form.default`（`mode: edit`, `fields:[name]`）
- `customer.form.level`（`mode: edit`, `fields:[level,name]`）
⇒ golden `expect_entity_read_keys: Customer: [level, name, tier]` **要求两者取并集**。

⚠️ **丙的 `findView` 若按 `(entity,kind,mode)` 取第一个**，这两个视图**在页面投影侧会互相遮蔽**
⇒ **union 用例的 L2 断言仍会过**（`DeriveV2FromPS` 取并集，§47.2 已确认），
但**页面投影侧的行为被静默改变**。

⇒ **这不是「丙不可行」，而是「丙需要明确：同 mode 多视图时，页面投影取哪个」**。
⚠️ **而这个问题的正确答案恰恰是「不应该有两个同 mode 的视图」**——
即 `manifest.yaml:330` 那个 union 用例的**设计前提**（一个视图服务两个页面）**本身要被推翻**。
⇒ **丙的真成本 = 改那条 golden 用例的意图**（属产品语义），**不是改几行代码**。

### 9.5 ✅ lead 的推荐：**丙**，但**必须连带裁「一个视图服务两个页面」这个前提**

**理由（三条，按权重）**：
1. **sc-mini 同构**（§9.1#1/#4）⇒ `00-decisions.md:200` 的 v1 等价要求；
2. **判别键语义稳定**（§9.3）—— `create|edit` 是**产品语义**，
   而 `path` 是**实现细节**（路由重构就要改 PS）；
3. **R21 已经把 `mode` 落到页面**（§8）⇒ 丙是**顺着刚做完的事继续**，
   而丁要**另建一套 path 词汇**。

⚠️ **但丙不是「改几行」**：它的核心成本是**推翻 `manifest.yaml:325-350` 那条 union 用例的产品意图**
⇒ **需要 owner 先回答一个产品问题**：

> **是否接受「一个 `(entity, kind, mode)` 只能有一个视图」这条约束？**
> - **接受** ⇒ 丙落地，那条 union 用例要**改为两个不同 mode 的视图**（或改其断言意图）。
> - **不接受** ⇒ **丙和丁都做不到**（丁也要求一个 path 一个视图），
>   真正的解是**允许一个视图服务多个页面**（即在 `projectForm` 时对两个页面分别应用同一视图），
>   而那**本来就已经是现状**（`findView` 取第一个，两个页面拿到同一份 fields）——
>   ⚠️ **换句话说：若接受「一视图两页」，则丙/丁都不必做，只需把「静默」变成「显式声明的既定行为」。**

### 9.6 ⚠️ lead 推翻的自己的 §52.5 描述

§52.5 我写「丙 = `findView` 按 `(entity,kind,mode)` 取 / 丁 = PS 增加 `path` 维度」，
并把它们并列成「两种候选修法」。

**读完 sc-mini 全链后修正**：
- ✅ **丙 = sc-mini 的既有形态**（`viewID` 就是这么构造的）；
- ⚠️ **丁 = 我方发明**，**sc-mini 无对应物**，且它引入的 `path` 词汇在 registry 层没有对应概念
  （`PageIntent` 只有 `Kind`+`Mode`，`registry/types.go:227-230`）
⇒ **把它们并列成「对等的两方案」是我表述不当**；实际是「一个同构方案 vs 一个自创方案」。

⚠️ **这与 §43.2/§51.2 是同一类失误的第三次**：lead 给出并列选项时，
**没有先确认每个选项都有基线支持**。
⇒ **推广：给 owner 列「候选方案」时，必须标注每个方案「有基线同构 / 自创」，
否则并列会暗示它们等价。**

---

## 10. 🔴 owner 产品语义澄清：**一个实体可有多 form（同 mode 不同字段/规则）** ⇒ §9 推论作废

> owner 21:55 澄清：**「一个实体可以有多个页面、多个 form。form1/form2 可能是 create，
> form3/form4 可能是 edit，字段不同或数据验证规则等有不同之处。」**
> ⚠️ **这条澄清推翻了 §9.5 的推论**⇒ **「一个 `(entity,kind,mode)` 只能有一个视图」不成立。**

### 10.1 ✅ lead 核实：**本仓已有承载「同一 form 内不同字段」的机制**

| 机制 | 位置 | 作用 |
|---|---|---|
| **`Groups []FieldGroup`** | `internal/prespec/types.go:27`（`FieldGroup{ID,Title,Fields}` `:74-78`） | **同一视图内的字段分组**（分区/折叠） |
| **`Blocks []BlockSpec`** | `internal/prespec/types.go:28`（`BlockSpec{ID,Type,Title,Fields}` `:81-86`） | **可移植页面区块**，注释原文 *"a portable page block (v0: field-group only)"* |

⇒ **已由 `projectForm`消费**（`presentation/spec.go:337` `MaterializeBlocks` → 物化进 `page.Blocks`）。

⚠️ ⇒ **「form1/form2 字段不同」有两种可能载体，需 owner 区分**：

| 解释 | 载体 | 是否需新机制 |
|---|---|---|
| **甲：同一个 form 页内的不同分区** | ✅ **已有**：`Groups` / `Blocks` | **不需要** |
| **乙：多个独立页面，各有自己的字段集** | 🔴 **需要新机制**（见 §10.2） | **需要** |

### 10.2 🔴 真空1：**PS 视图没有「数据验证规则」载体**（lead 实测，`grep -iE 'valid|rule'`）

| 层 | 有无校验规则 | 证据 |
|---|---|---|
| **PS 视图（`prespec.View`）** | 🔴 **无** | `types.go:19-31` 只有 `Columns/Fields/Groups/Blocks/Includes`；全文 grep `valid|rule` **零命中** |
| **BIR 字段级** | ✅ 有 `required` | `business.ir.yaml` 的 `required: true` |
| **sc-mini** | ✅ 有，但**不在 View 上** | `capir/types.go:93/194` 字段级 `Required`；`tir/backend.go:57` `Guards`（跨字段规则）、`:475` `TransitionRule` |

⇒ **owner 说的「数据验证规则不同」目前无处表达**——
`required` 是**字段级、BIR 级**，**不能按 form 区分**。

### 10.3 ⚠️ 这对§9（丙丁）的直接后果

**§9.5 我推论「若接受一视图两页，丙/丁都不必做」——此推论作废。**
理由：owner 明确**「多个 form、字段或规则不同」**⇒
**「一个 `(entity,kind,mode)` 一个视图」被明确否定** ⇒ **丙不可行**（它要求唯一）。

⇒ **重新评估**：

| 方案 | §9 的判断 | **§10 后修正** |
|---|---|---|
| **丙**（按 `(entity,kind,mode)` 取） | 🟡 推荐 | 🔴 **不可行**（与 owner 语义直接冲突） |
| **丁**（按 `path` 取） | ⚠️ 自创 | 🟡 **反而更接近**（多页面 ⇒ 多 path ⇒ 天然可区分） |
| **戊（新增）** | — | 🔴 **必需**：视图需要一个「我服务哪个页面」的判别键 |

⚠️ ⇒ **判别键不能是 `(entity,kind,mode)`（不够），只能是「页面身份」** ⇒ `path` 或其等价物。

### 10.4 ⏳ 需 owner 澄清的三个问题（**决定下一步，且不是 agent 能自决的**）

| # | 问题 | 为什么必须先答 |
|---|---|---|
| **1** | **form1/form2 是「同一页面的不同分区」还是「两个独立页面」？** | 前者用**已有的 `Groups`/`Blocks`** 即可；后者需要**新的判别键 + 多页面支持** |
| **2** | **「数据验证规则不同」指什么？** ① 字段必填性不同？② 值域/格式（如手机号 vs 邮箱）？③ 跨字段规则？④ 提交端点不同？ | 🔴 **PS 视图层完全无载体**（§10.2）⇒ 任何一种都要**新增 schema 面 + 校验 + 渲染** |
| **3** | **多个 form 视图若都贡献 `GetKeys`，L2 该取并集还是交集？** | ⚠️ 若取交集 ⇒ 只被 form1 用的字段会被裁掉；若取并集 ⇒ 现状（§47.2 的 union 用例语义） |

⚠️ **Q3 最关键**：它决定 `manifest.yaml:325-350` 那条 union 用例的**意图是否正确**
⇒ **owner 说「多个 form 各有字段」时，那条用例要求「取并集」在语义上是合理的**，
⛔ **不该被当作「待推翻的错误」**（这是 §9.4 的判断修正）。

---

## 11. 🔴 owner 第二轮澄清 + `GetKeys` 并/交集的完整解释（22:04）

### 11.1 ✅ owner 澄清（**这是重大架构扩展，不是小修**）

**form1/form2 是两个独立页面**；页面中需要有**独立的验证、交互定义**，
是对 **BIR 中验证和交互的补充，使其更加严格或更方便**；
验证**既有单一字段的也有跨字段的**，owner 列举的 4 种（必填性 / 值域格式 / 跨字段规则 / 提交端点）
**都需要，且还不够丰富**。

⚠️ ⇒ 这确认了：**页面是多个、视图是多个、规则是页面级独立的一套**。
⇒ **§10.4 Q1 已答（独立页面）· Q2 已答（4 种 + 更多）**；**只剩 Q3（并/交集）待答**，即本节。

### 11.2 🔴 `GetKeys` 的权威语义（**决定 Q3 的答案**）

**`internal/tir2/tir2.go:207-213` 原文**：
```go
// ReadShape is one entity's response key set (the api_resource carrier).
type ReadShape struct {
    // ListKeys are the keys a collection response carries; GetKeys the keys
    // an item response carries. ...
    ListKeys []ReadKey `yaml:"list_keys"`
    GetKeys  []ReadKey `yaml:"get_keys"`
```

⇒ **关键**：`GetKeys` **不是「form 的字段集」**，而是
**「`GET /entity/:id` 这个 item 响应携带的键」**——它是 **API 响应契约**。

**消费方实测（lead 亲查，共4 处）**：

| # | 消费方 | 用法 | 含义 |
|---|---|---|---|
| 1 | `internal/projection/wire/wire.go:501-514` | `edit && hasAction(get)` ⇒ 给 edit 页挂 `Source{Name:"detail", Method:"GET", Path:"/:id"}` | **edit form 预fill 时读哪个端点** |
| 2 | `internal/lower/fields.go:147-154` | `readShape` join `dp.GetKeys` ⇒ 产出 `ReadShape.GetKeys` | **进 v2 产物** |
| 3 | `internal/render/v2/context.go:397` | `joinWireKeys(ent.Name, rs.GetKeys, ent.ReadShape.GetKeys)` ⇒ `WireGetKeys` | **渲染时知道 detail 响应带什么** |
| 4 | `internal/render/v2/onceabi.go:180-195` | ⚠️ **`ListKeys` 与 `GetKeys` 求并集**后抽 ABI | **overlay ABI 取两者并** |

⇒ ⚠️ **第 4 处很关键**：ABI 层**已经是并集**⇒ **并/交集之争不影响 ABI**，
只影响 **detail 响应实际带哪些键**（第 1、3 处）。

### 11.3 ✅ 因此 Q3 的答案取决于**一个产品问题**，不是技术偏好

**并集的后果**：任何 edit form 提到的字段，**都会出现在 `GET /:id` 的响应里**。
⇒ form1 用 `{name, phone}`、form3 用 `{name, level}` ⇒ detail 响应 = `{name, phone, level}`。

**交集的后果**：只有**所有** edit form 都提到的字段才进 detail 响应。
⇒ 上例 detail 响应 = `{name}` ⇒ **form3 要预填 `level` 时，线上读不到 ⇒ 静默失败**。

⚠️ **lead 的判断：必须取并集**，三条理由：

1. 🔴 **交集会产生静默失败**：某个字段**可能只被一个 form 预填**。
   若取交集，那个字段在 detail 响应里缺失 ⇒ **form 渲染空白，但没有任何报错**
   ⇒ **这正是本项目最贵的失败模式**（「一个不报错的错误不需要维护者同意就能造成损害」）。
   注释 `wire.go:504-507` 已写明该失败形态：
   *"the form renders blanks where the wire is silent"*。
2. **「item 响应」的定义就是并集**：它描述的是**端点能返回什么**，
   而非**某一个 form 需要什么** ⇒ 取交集会让 `GetKeys` **不再是响应契约，而是「所有 form 的公约数」**
   ⇒ **与 `tir2.go:209` 的定义冲突**。
3. **与 sc-mini 一致**：sc-mini 的 `addGet` 对每个 `ViewForm`(edit) **逐个 appendUnique**
   ⇒ **天然就是并集**。

⚠️ **并集的唯一代价**：`GetKeys` 可能**宽于任一单独 form 所需**
⇒ 但这是**API 响应契约该有的样子**（一个端点的响应不因调用方而变）。

### 11.4 ⚠️ 由此得出的一个**重要推论**：owner 的多 form 场景**与并集天然相容**

owner 说「form3/form4 是 edit，字段不同」⇒
**并集恰好保证「每个 form 都能预填到它自己声明的字段」**
⇒ **既不需要「每个 form 一个端点」，也不需要按 form 切分响应。**

⚠️ ⇒ **但这带来一个新问题**（需 owner 确认，见 §11.5）：
**同一实体若有多个 edit form 且字段不同，用户如何区分它们？**
⇒ 路由决定（`/customers/basic/edit` vs `/customers/advanced/edit`）⇒ **再次指向「页面身份」判别键**。

### 11.5 ⏳ 仍需 owner 确认（**两个新问题，由本轮澄清引出**）

| # | 问题 | 为什么重要 |
|---|---|---|
| **1** | 🔴 **验证/交互规则放在哪一层？**① BIR 增强（新 pattern/能力）② PS 视图字段（新 schema 面）③ **两者分层**（BIR 定「实体固有约束」、PS 定「本页面加强/放宽」） | ⚠️ owner 说「**补充 BIR**、使其**更严格或更方便**」⇒ 暗示**PS 不能放松 BIR 的硬约束**（否则数据完整性失守）⇒ **强烈倾向 ③ 分层**，需 owner 确认 |
| **2** | **多个 edit form 的路由如何区分？**（`/customers/basic/edit`？tab？还是同一页不同 block？） | ⇒ 决定判别键是 `path` 还是别的（§10.3） |

⚠️ **Q1 是本轮最大的架构问题**：它决定**要不要新增一整套 PS schema 面 + 校验 + 渲染**，
工作量比「mode 挂页面」大一个数量级。

---

## 12. ✅ owner 第三轮裁决：**规则分层（PS 可加严）+ 路由按页面区分**

> owner 22:11 裁决两条：① **分层**——「假设 BIR 没有规定字段 a 必填，但**在 form1 可以要求字段 a 必填**；
> 即 **PS 可以有更多约束**，两者分层」；② **路由按页面区分**——
> `customers/1/edit` 与 `customers/1/addressEdit` **是不同的页面**；
> **同一页面内多个 form 无需不同路由，PS 自行通过 block 或 tab 安排**。

### 12.1 🔴 裁决①的**架构含义**：PS 约束是 **BIR 约束的加严**，不是另起一套

| 项 | 含义 |
|---|---|
| **PS 只能加严，不能放松** | BIR 说 a 必填 ⇒ 所有页面必填；PS 只能**再加**约束，不能减 |
| **分层含义** | BIR = **实体级不变量**（数据完整性底线）；PS = **本页面级的加强** |
| **违反时的诊断归属** | BIR 违反 ⇒ `PAT-VAL-*` 系列；PS 违反 ⇒ 新诊断码（**待定，见 §12.4**） |

⚠️ **这与 owner 的措辞精确吻合**：「假设 BIR **没有规定** a 必填，但**在 form1 可以要求** a 必填」
⇒ **PS 的约束集 ⊇ BIR 的约束集**（对同一页面而言）。

### 12.2 🔴 lead核实：**BIR 侧已有成熟的约束载体**（大幅降低分层成本）

`internal/bir/types.go:253-270` `Constraint`：
```go
type Constraint struct {
    Name, Kind, Target, Expression, Message string
    On       []string
    Require  *ConstraintPredicate   // 闭集谓词形式
}
```
⚠️ **`Kind` 是闭集三值**：`validation | invariant | precondition`。
⚠️ **`ConstraintPredicate` 已有 10 个闭集算子**（注释原文：*"sc-mini's ten operators"*）：
`is_empty / is_not_empty / equals / not_equals / is_true / is_false / one_of /
ref_is_sentinel / greater_than / less_than`
⇒ **`required`（必填性）= `is_not_empty`** ⇒ **owner 举的第一个例子已有现成表达**。

⇒ **重大成本修正**：分层**不需要新造谓词系统**，只需
「把 BIR 的 `Constraint` 语法**复用**到 PS 层」+「加**合并与冲突检测**」。

### 12.3 ⚠️ 裁决②的**架构含义**：**判别键只能是页面身份（path）**

- **独立页面 ⇒ 不同路由** ⇒ `customers/1/edit` 与 `customers/1/addressEdit` **是两个页面**
- **同页多 form ⇒ 不需不同路由**，由 **PS 的 block / tab** 安排（`Blocks` 已存在，`types.go:28`）

⇒ **这直接定了 §10.3 悬而未决的「判别键」**：
**`path`**（或等价的页面身份）⇒ **丁方向成立，且丙确认作废**。

⚠️ **但有一个架构障碍必须说清**（下一批要解决）：
`internal/prespec/types.go:16` 原文：页面 *"derived from CapIR/Pattern, **never from this spec**"*
⇒ **当前 PS 不能声明页面**，页面只由 `crud` pattern 生成固定的
`/X/create` 与 `/X/:id/edit` **两个**。
⇒ **要支持 `customers/1/addressEdit`，必须先解决「谁生成这个页面」**
⇒ 🔴 **这是本轮最大的架构缺口**（见 §12.4#1）。

### 12.4 ⏳ 待 owner 确认（本轮引出，**两个都是架构级**）

| # | 问题 | 为什么必须先答 |
|---|---|---|
| **1** | 🔴 **「额外页面」由谁生成？** ① 扩充 `crud` pattern 的 `page_intents`（registry 层）② **让 PS 声明页面**（改「PS 不产页面」这条设计）③ 每个业务 form 写一个 pattern | ⚠️ **①②③ 的成本差一个数量级**：① 最小但受限于 pattern 数量；② 最灵活但**推翻本项目一条设计原则**；③ 最重 |
| **2** | **PS 约束的诊断码归属**：① 复用 `PAT-VAL-*` ② 新注册 `PS-VAL-*` ③ 用既有 `PRES-*`（但 `PRES` 是**呈现结构**语义，**混用会污染**） | ⛔ **不得新注册永不 raise 的 Active 码**（本项目纪律）；且需先有§12.4#1 的页面机制才能 raise |

⚠️ **#1 是阻塞项**：**页面不存在 ⇒ PS 约束无处附着 ⇒ §12.4#2 也无从谈起。**
⇒ **建议按序裁决**，⛔ 不要并行派发（否则会重演「为不存在的载体造检查」）。

### 12.5 ✅ lead 的下一步建议（**分三批，每批有独立验收**）

| 批 | 内容 | 为什么这个顺序 |
|---|---|---|
| **B1** | **裁决 §12.4#1**（页面生成机制）⇒ **不动代码**，出一份**方案对比 + 成本估算** | 该问题的答案决定后续全部形态；**先裁决再动手** |
| **B2** | 实现「**PS 约束可加严 BIR**」的 schema + 校验（复用 `ConstraintPredicate` 的 10 算子） | 依赖 B1 的页面机制，但**约束语法本身可独立设计** |
| **B3** | 同页多 form 的 **block / tab 表达**（`Blocks` 已有，需确认 tab 是否要新载体） | 依赖 B1 |

⚠️ **不建议现在派 B2/B3**：**载体尚不存在**，先写约束语法会重演本项目
「为不存在的载体造检查 ⇒ 闸门空转」的已知失败模式（判据三第4 条）。

---

## 13. ✅ owner 裁决②诊断码新注册 + ❓ **crud 是否该移入 PS**（lead 分析）

> owner 22:17：① **PS 约束的诊断码新注册**；② 反问：**「crud 是不是应该移到 PS 中
> 作为快速声明的一套页面的方式？」**

### 13.1 ✅ 裁决①：PS 约束诊断码**新注册** ⇒ 后续需登记号位

⚠️ **但受本项目一条纪律约束**（§12.4#2已列）：
**⛔ 不得注册「永不 raise 的 Active 码」** ⇒ **必须先有页面载体（§12.4#1）才能注册**，
否则就是「登记了但永远不触发」⇒ **spec 里列它为证据 = 假证据**（判据三第 4 条）。
⇒ **诊断码注册应与 §12.4#1 同批**，⛔ 不单独派。

### 13.2 🔴 owner 反问的答案：**不该整体移，但「页面声明」这一件事确实该移**

**决定性事实（lead 亲读 `internal/pattern/crud.go:76-168`）**：
`CrudPattern.Expand` **一次生成四样东西**：

| # | 产物 | 行号 | 性质 |
|---|---|---|---|
| 1 | **`Endpoints`**（`rest_resource` + 5 动词） | `:146-152` | 🔴 **API 契约** |
| 2 | **`APIs`**（前端 API client 条目，`/api/<resource>`） | `:153-157` | 🔴 **API 契约** |
| 3 | **`Menus`**（导航项） | `:158-162` | 🟡 呈现 |
| 4 | **`Pages`**（list/create/edit 三页） | `:163` | 🟢 **纯呈现** |

⚠️ **只有第 4 项是纯呈现**。前两项是**后端接口契约**。

**而 PS 层的定位（`prespec/types.go:16` 原文）**：
页面 *"derived from CapIR/Pattern, **never from this spec**"*
⇒ **PS 在设计上就不产生页面，也不产生端点。**

⇒ **结论一**：**crud 不能整体移入 PS**——否则 PS 要开始生成
`Endpoints`/`APIs`，**那是 API 契约，不是呈现**，会让PS 从「产品设计层」越权成「接口定义层」。

**结论二**：但**「额外页面由谁声明」这件事，确实该给 PS 一个位置**
——只是它只能是**「从既有端点派生页面」**，不能是「PS 自己造端点」。

### 13.3 ✅ 三者的真正区别（**不是「谁声明」，是「谁拥有什么」**）

| 候选 | PS 能声明什么 | 是否越权 | 关键风险 |
|---|---|---|---|
| **①扩 crud 的 `page_intents`** | pattern 参数里加 `[{name: addressEdit, kind: form, mode: edit}]` | ✅ 不越权 | ⚠️ **每个业务 form 都要改 pattern 定义** ⇒ pattern 数量膨胀 |
| **② PS 声明页面（但只许引用既有端点）** | 视图加 `page: /customers/:id/addressEdit`，**端点仍来自 CapIR** | ✅ **不越权** | ⚠️ **需校验「该 path 有对应端点吗」** |
| **③ 每个 form 一个 pattern** | — | ✅ 不越权 | 🔴 最重 |

⇒ **lead 推荐 ②**，理由：
1. **不越权**（页面是呈现，PS 就是呈现层）⇒ **与「PS 不产端点」这条设计并存**
2. **业务 form 由业务方在 PS 里写**，⛔ 不必为每个 form 扩 pattern（pattern 是**可复用的业务模式**，不是**页面清单**）
3. ⚠️ **必须加一条校验**：`page` 声明的 path 若无对应端点 ⇒ **报错**，
   ⛔ 否则会造出「指向不存在 API 的页面」= **又一个静默失败**

### 13.4 ⚠️ **但②有一个必须先解决的前置**（lead 实测发现）

`prespec.View` **现在连 `Path` 字段都没有**（`types.go:19-31`）⇒ 必须新增
⚠️ 而 **`kind: api` 的视图至今在全仓 0 实例**（lead 实测：`grep -rn 'kind: api'`
在 `conformance/` 与 `examples/` **零命中**；只有 `psdriven.go:168` 的 `case "api"` 有代码支持）
⇒ 🔴 **「api 视图」是一个有代码、无实例、未被验证的能力**
⚠️ **这意味着 `kind: api` 这条路径本身缺少回归保护**——
⚠️ **在依赖它之前，应先给它一个 conformance 用例**（否则「API 声明」整条面是无验证的）。

### 13.5 ✅ lead 的完整建议（**含执行顺序**）

| 序 | 内容 | 理由 |
|---|---|---|
| **1** | **owner 裁 §12.4#1**（我推荐 **②**：「PS 声明页面，但只许引用既有端点」） | 决定后续全部形态 |
| **2** | 给 **`kind: api` 补一个 conformance 用例** | ⚠️ 它现在是**有代码、零实例、零回归保护**；要依赖它必须先钉住 |
| **3** | 同批实现：`prespec.View` 加 `Page` + **「path 无对应端点 ⇒ 报错」**的校验 + 诊断码注册（§13.1） | ⛔ 诊断码注册必须与实现同批（纪律） |
| **4** | 才做 PS 约束分层（复用 BIR 的 `ConstraintPredicate` 10 算子，§12.2） | 依赖载体存在 |

⚠️ **⛔ 不建议做的事**：把 crud **整体**移入 PS（越权），
或为每个业务 form **新增 pattern**（pattern 会被业务页面清单污染）。

---

## 14. ✅ owner 裁决 §12.4#1：**采用「② PS 声明页面（只许引用既有端点）」**（22:46）

### 14.1 🔴✅ lead 派发前核实：**这个选择的成本比预估低得多**（关键发现）

**页面找端点靠的是 `page.API`，不是 `page.Path`**（lead 亲读 `wire.go:235-266`）：

```go
baseByAPI := map[string]string{}
for _, api := range frontend.APIs {
    baseByAPI[api.Name] = api.Base      // ← APICap 清单（来自 CapIR/Pattern）
    baseByEntity[api.Entity] = api.Base
}
…
base, ok := baseByAPI[page.API]          // :258
if !ok {
    // "The page names an API client no APICap declares: the two faces
    //  (page.API, frontend.APIs) diverged. That is a declarable input
    //  state — WIRE-001, not a crash."                :260-263
```

⚠️ **三个由此得出的结论**：

| # | 结论 | 依据 |
|---|---|---|
| 1 | ✅ **「只许引用既有端点」这条约束**在本仓**已是既有语义**（`page.API` 必须命中 `APICap`） | `wire.go:258-263`，且未命中**已经报 WIRE-001** |
| 2 | ✅ **PS 声明的页面天然满足它** ⇒ **⛔ 不需要新增「path 有对应端点」的校验**（§13.3 的风险 3 **消解**） | PS 页面只要**复用某个 `APICap.Name`** 即可 |
| 3 | ⚠️ **但 PS 侧需要新载体**：`prespec.View` **既无 `Path` 也无 `API` 字段** | `types.go:19-31` |

⇒ **§13.3 提的「必须加校验」其实已有等价物**——⚠️ 这是我上一节的**过度设计**，
已修正：**不要重复造一个检查**（本项目铁律：不要注册永不 raise 的码/ 不要造重复闸门）。

### 14.2 ⚠️ **但仍有一个真实的设计问题**（lead 核实后提出）

页面 `path` 与端点 `base` 是**两套东西**：

| | 形态 |
|---|---|
| 页面 path | `/customers` · `/customers/create` · `/customers/:id/edit` |
| 端点 base（APICap.Base） | `/api/customers` |

⇒ 所以「PS 声明页面」时，**`path` 与 `api` 要不要都声明？**
- 只声明 `api` ⇒ 能挂端点，但**没有页面身份**（`path` 为空 ⇒ 无法区分 `/edit` 与 `/addressEdit`）
- 声明 `path` + `api` ⇒ 完整，但 `path` 目前**无消费方**（R21 后 `tir2.Page.Path` 只用于 `isEditForm`，而该判定已改读 `Mode`）

⇒ ⚠️ **这是 B1 要定的第一个设计点**，我不预设答案。

### 14.3 ✅ B1 已派发（**只做设计 + 成本，不写实现**）

| 项 | 内容 |
|---|---|
| **产出** | `prespec.View` 的 `page`/`api` 字段设计 · 校验清单 · **新诊断码的号位建议**（⛔ 不注册） · 改动文件清单 · 成本估算 · 对既有 20 个 form 页的**回归影响预估** |
| **⛔ 不写代码** | ⚠️ 载体尚不存在时先写实现 ⇒ 重演「为不存在的载体造检查 ⇒ 闸门空转」 |
| **前置** | ⚠️ `kind: api` 视图**全仓 0 实例**（§13.4）⇒ B1 须**同时给出「补它的 conformance 用例」方案** |

⇒ **本批的验收信号**（**可证伪**）：owner 能据此回答
「改哪几个文件、加几个诊断码、既有产物会变几处」，**而不是**「需要更多调研」。

---

## 15. ✅ B1 交付（`0050304`，604 行，零代码）：**PS 声明页面需要一条全新建页路径**

> **lead 已逐条独立复核**：`git show --stat` ⇒ **1 file / 604 insertions**，**零 `.go`/`.yaml`**。
> ⚠️ **agent 推翻 lead 事实 4 —— lead 复核后确认成立**（见 §15.2）。

### 15.1 🔴 D2 的答案（**决定改动量级**）：**当前没有任何「新增页面」路径，必须新增**

三处建页点**全部以 `capir.PageCap` 为输入**：
`internal/lower/frontend.go:30` · `internal/pattern/merge.go:123` · `internal/pass/lower.go:163`
⇒ `lowerFrontend` 遍历 `ec.Pages`，而 `Lower` 签名**没有 spec 参数**、`lower` 包**不 import prespec**
⇒ ⚠️ 且 `presentation.Project` 是 v1 `tir.FrontendIR` 的**改写器**（`for i := range frontend.Pages`）
⇒ **只能改、不能增**。

⇒ **这不是「加个字段」，是「加一条建页通道」。**

**推荐落点：lower 侧扩 `Lower` 签名**（agent 实测依据）：
- `prespec` **已在 `lower` 的传递依赖里**（`go list -deps`）⇒ **不破架构门**
- **`Lower` 调用点只有 1 处**（`compile.go:322`），`internal/lower/*_test.go` **0 处**调用
⇒ ⚠️ **agent 初稿担心的「波及全部测试」不成立，已自行更正。**

### 15.2 ⚠️ **agent 推翻 lead 事实 4 —— lead 复核后确认成立**（第4 处lead 前提错误）

lead 在 §14.1 写「**R21 后 `tir2.Page.Path` 几乎无消费方**」⇒ **错**。

**lead 已亲读 `internal/render/v2/context_frontend.go:406-415`**：
```go
case "form":
    // One form component per entity, built from the create page (the
    // v1 recipe); the edit page's field set is identical and its
    // route is registered by the routes overlay.
    if p.Path != "" && !strings.Contains(p.Path, "/create") {
        continue                     // 🔴 **渲染层仍按 path 判定 create/edit**
    }
    if formSeen[p.Entity] {
        continue                     // 🔴 **按 entity 去重：第二个 form 页直接丢弃**
    }
```
⇒ **R21 只把 wire 层挪到了 `Mode`，渲染层没跟上。**
⇒ **`path` 不是装饰字段**（agent 的 D1 表态正确）：`wire.go:268` 把它设为 `ViewShape.ViewID`，
`context_frontend.go:537/570` 据此反查 wire 契约。

### 15.3🔴🔴 **本批最重要的发现：「每实体恰好两条 form 路由」被写死在三处**

| # | 位置 | 硬编码内容（lead 已亲读） |
|---|---|---|
| 1 | `internal/pattern/crud.go:118-138` | 生成 `/create` 与 `/:id/edit` **两个** form 页 |
| 2 | 🔴 `internal/render/v2/context_frontend.go:410-415` | **按 entity 去重**（`formSeen`）⇒ 第二个 form 页 `continue`；且用 `strings.Contains(p.Path,"/create")` 判create |
| 3 | 🔴 **`templates/vue.v2/overlays/scc_routes.ts.jet:11-12`** | `{ path: '{{ .Path }}/create', …}` / `{ path: '{{ .Path }}/:id/edit', …}` —— **路由表是模板字面量，不读 `tir2.Page` 任何字段** |

⚠️ **lead 补充核实**：第3 处**有 4 个副本**（agent 只提了 2 个 `.v2` 的）：
`templates/{vue,vue.v2,vue-cap,vue-cap.v2}/overlays/scc_routes.ts.jet`
⇒ `.v2` 两份**逐字节相同**（md5 `b4c378…`）；v1 两份**各不相同**（`1f6d86…` / `5674bf…`）
⇒ ⚠️ **改 v2 必须同步改两份 `.v2`**，否则 v1/v2 行为分叉（本项目 R16 已登记过同类分叉风险）。

⇒ **🔴 后果（agent 的核心判断，lead 认同）**：
**不改第 2、3 处⇒ 新页面「有组件、无路由」，而编译仍然成功**
⇒ **这就是本项目「闸门空转 / 一个不报错的错误」的完整形态**：
新页面静默丢失，用户拿到的是**编译成功但功能缺失**的产物。

### 15.4 ✅ D1 推荐（agent，lead 未预设）

**候选 A**：`prespec.View` 加 **`path` + `api` 两个可选字段**（`omitempty`），只接 v2。
⛔ **候选 B（只加 `api`）否决**：与 `Mode` 语义重复，且无法表达路由名。
⚠️ **`path` 不是装饰字段**（依据见 §15.2）。

### 15.5 ⚠️ D6：**既有产物的变化（诚实登记，含一个未测项）**

| 面 | 预估 | 说明 |
|---|---|---|
| **frontend IR** | **预期 0 页变** | 11 个 golden / 156 页实测；`path`/`api` 为 `omitempty`，既有 3 个 PS fixture 不带 |
| ⚠️ **前端渲染 golden** | 🔴 **会变，但变多少本批给不出** | agent **未做探针** ⇒ ⛔ **拒绝编数字**（这是正确行为） |

⚠️ **lead 定性**：D6 的「0 变化」是**静态推演，非实测**（零实现代码 ⇒ 没跑任何测试）
⇒ **该风险必须在实现批用「塞垃圾」实测**，⛔ 不能拿本批的预估当结论。

### 15.6 ⏳ 待owner 裁（本批新增/遗留）

| # | 问题 | lead 建议 |
|---|---|---|
| 1 | **D1 选 A 还是 B** | **A**（B 与 `Mode` 重复且无法表达路由名） |
| 2 | **`path` 是否只允许 `kind: form`？** | 🟡 **倾向「是」**（list 页已有 `path`，form 是新增）⇒ 但需 owner 定 |
| 3 | **诊断码**：agent 只建议 `PRES-004` **一条**，且**仅在选 A 时有raise 点** | ⚠️ 选 B 则依纪律**不得建议**（无 raise 点 = 永不 raise 的码） |
| 4 | 🔴 **实现批的验收信号** | ⚠️ **必须包含「塞垃圾」**：新增一个 `addressEdit` 页 ⇒ **组件与路由都要出现**，缺一即红 |

### 15.7 ⚠️ agent 的两个自查发现（**本项目「采到了≠采对了」的第 5、6 次**）

1. Go 的 **`filepath.Glob` 的 `**` 不递归** ⇒ 第一版计数程序**静默返回 0 条**。
2. `/usr/bin/grep -cE "^    - kind:"` 把 **152** 当页数，实际 **156**
   ⇒ `led-erp*` 有 **4 个带 `derives` 的页，`kind:` 行无短横**
   ⇒ ⚠️ **正是我在 prompt 里提示过的那个陷阱，它自己踩中了** ⇒ 已用 yaml 解析器复核。

⚠️⇒ **值得记**：**lead 在 prompt 里预警过的陷阱，agent 仍会踩中**——
⇒ **预警能降低概率，但不能替代 agent 的自检机制**（它最终用 yaml 解析器复核是对的）。

---

## 16. ✅ owner 第四轮裁决（23:12）：**`path`+`api` 都声明** + 简化声明 + crud 页问题

### 16.1 ✅ 裁决①**确认 lead 的第 4 处前提错误**（`Path` 有消费方）

owner 原话：**「`tir2.Page.Path` 会在构建前端路由时消费」**⇒ **与 B1 的纠正一致**（§15.2）。
⚠️⇒ **§14.1 事实 4 正式作废**，`path` **不是装饰字段**。

**lead 补充核实（消费点全景）**：

| 消费点 | 位置 | 用法 |
|---|---|---|
| **路由生成** | `context_frontend.go:314-320` | `if p.Kind != "list" { continue }` ⇒ `ctx.Routes = append(…, FrontRouteView{Entity, Path})` |
| 落地页 | `:321` | `ctx.LandingPath = ctx.Routes[0].Path` |
| 🔴 **create/edit 判定** | `:410` | `strings.Contains(p.Path, "/create")` |
| **wire契约反查** | `:537/570` | 据 `Path` 反查 wire |

⚠️ **注意 `:314-317` 只收`list` 页** ⇒ **`.Routes` 里没有 form 页**（见 §16.3）。

### 16.2 ✅ 裁决②：**`path` 与 `api` 都声明**，公共 api 允许简化，专用 api 由 DP 实现

owner 原话：**「『PS 声明页面』时，path 和 api 应都声明，若 api 公用的，允许简化声明；
也可由 data projection 具体实现专用 api」**

⇒ **这是对 B1 的 D1 推荐 A 的确认**，并补了两条细则：

| # | 细则 | 含义 |
|---|---|---|
| 1 | **`path` + `api` 都声明** | ⛔ 不接受「只声明 api」（B1 已否决B，owner 确认） |
| 2 | **api 公用 ⇒ 允许简化声明** | ⚠️ 「简化」的**具体形态未定** ⇒ 见 §16.4 Q1 |
| 3 | **专用 api 由 DP 实现** | 🔴 **这是新的架构授权**：`capir.APICap` 当前**由 crud pattern 生成**（`crud.go:153-157`）；「DP 实现专用 api」意味着 **APICap 可能改由 DP 侧产出** ⇒ **需明确是「DP 补充」还是「DP 成为唯一来源」**（见 §16.4 Q2） |

### 16.3 🔴 lead 核实：**crud 页「简化声明」的机制障碍已定位**（回答 owner 第三问）

**完整机制（lead 逐环读原文）**：

```
context_frontend.go:314-317   if p.Kind != "list" { continue }   ⇒ .Routes 只收 list 页
        ↓
templates/vue.v2/overlays/scc_routes.ts.jet:9-12
        {{- range .Routes }}                          ← 每个 list 页展开 3 条路由
          { path: '{{ .Path }}',          →List }
          { path: '{{ .Path }}/create',   →Form }
          { path: '{{ .Path }}/:id/edit', →Form }     ← 🔴 **模板字面量，不读任何页面字段**
        {{- end }}
```

⚠️⇒ **决定性事实**：**模板从「一个 list 页」展开出「三条路由」**，
而 **`.Routes` 里根本没有 form 页的信息** ⇒
⇒ **模板层完全不知道 `/addressEdit` 这种页的存在**。

⇒ **所以 owner 第三问的答案是**：

| 问题 | 答案 |
|---|---|
| **crud 页能否用 PS 简化声明？** | ✅ **能，且必须**——因为若PS 要声明 `/customers/:id/addressEdit`，**模板必须从「展开」改成「逐页枚举」** ⇒ **那时所有页面（含 crud 生成的 list/create/edit）都必须能被 PS 看见或被某种方式表达** |
| 🔴 **但代价是** | **模板从「每个 list 页 ⇒ 固定 3 条」改成「每个页面 ⇒ 1 条」** ⇒⚠️ **form 页的 path 必须进 `.Routes`（或新的载体）**，而现在 `Kind != "list"` 的页**被 `:314` 排除** |

⚠️ ⇒ **「简化声明」的真正含义**：不是「PS 可以少写」，而是
**「crud 生成的页面由编译器补全、PS 只声明额外的」** ⇒ **需要一个「哪些页面由 PS 额外提供」的清单**。

### 16.4 ⏳ 待 owner 澄清（本轮引出）

| # | 问题 | 为什么必须先答 |
|---|---|---|
| **1** | **「api 公用 ⇒ 简化声明」的具体形态？** ① `api` 可省略，由编译器按 `entity` 推导 ② `api` 必填但可用枚举（如 `default`）③ 其他 | ⚠️ 决定 schema 是否需要「推导规则」——**而推导规则就是新的隐式约定**（本项目对隐式约定敏感） |
| **2** | 🔴 **「专用 api 由 DP 实现」是「补充」还是「成为唯一来源」？** | ⚠️ 若成为唯一来源 ⇒ **crud 不再生成 `APIs`（`crud.go:153-157`）** ⇒ **改动面比owner 设想的大**；若只是补充 ⇒ crud 仍生成默认的 |
| **3** | ⚠️ **PS 是否需要声明「crud 已生成的那些页」？** 还是**只声明额外的**？ | 决定「简化」是**语法糖**还是**两套并存**（⚠️ 两套并存 = 本项目最怕的「同名不同源」） |

⚠️ **#3 最重要**：若 PS 声明的页面与 crud 生成的页面**都能进同一个 `frontend.Pages`**，
则须回答「**同一 `(entity,kind,mode,path)` 声明两次怎么办**」——
⛔ **不能靠「后写覆盖前写」**（那是静默失败）。

---

## 17. ✅ **待决事项汇总文档已建立**（供第三方顾问评审）

> **文件**：`docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md`（**自包含**，外部顾问无需读本文件）
> ⚠️ **用途**：owner 需借助**其他人/其他模型**给建议 ⇒ 该文档必须**不依赖本会话上下文**。

### 17.1 ✅ 文档结构（7 节）

| 节 | 内容 | 为何需要 |
|---|---|---|
| §0 | 一页纸摘要 | 顾问先看这节就够判断是否值得细读 |
| §1 | **已裁定的部分**（`mode` 挂页面 ✅ / 验证分层 ✅ / `GetKeys` 并集 ✅） | ⚠️ **避免顾问重复讨论已定事项** |
| §2 | ⏳ **Q1–Q4 四个待决问题**（各带选项、代价、判据） | 评审主体 |
| §3 | **已知风险 R1–R4** | 让顾问看到我们的盲区 |
| §4 | **项目纪律 7 条** | ⚠️ 让顾问**据此判断我们的方案是否合规**（如「不得削弱已有检查」） |
| §5 | **sc-mini 的做法** | 顾问若熟悉基线可直接对照 |
| §6 | **本项目的纠错记录**（lead 被推翻 4 次） | ⚠️ **让顾问知道我们的结论可信度**，并邀请他们指出我们的推理断点 |

### 17.2 ⏳ 四个待决问题（**请外部顾问重点评审 Q1 与 Q3**）

| # | 问题 | 分歧点 |
|---|---|---|
| **Q1** | `context_frontend.go:410` 仍按 `path` 判 create/edit，**是否改读 `Mode`**？ | 与 wire 层统一 vs 留下第二处判定 |
| **Q2** | 「api 公用 ⇒ 简化声明」的**具体形态**（省略+推导 / 枚举值 / 全显式） | ⚠️ 推导规则 = **新的隐式约定** |
| **Q3** 🔴 | **「专用 api 由 DP 实现」= 补充，还是唯一来源？** | ⚠️ **后者要改 `crud.go:153-157`，改动面差一个数量级** |
| **Q4** ⚠️ | **crud 页与 PS 页并存**的规则 + **重复声明**如何处理 | ⛔ 不能靠「后写覆盖前写」（静默失败） |

### 17.3 ✅ lead 对文档做了**逐条引用校验**（外部评审，错误代价高）

⚠️ **发现并修正 1 处行号错误**：`Constraint` 结构体我写 `types.go:253`，
**实测 `:260`** ⇒ 已改；`ConstraintPredicate` 实测 `:275`（文档写 `:274`）⇒ 已改。
⇒ **其余引用逐条通过**：`sc-mini/tir/frontend.go:43`（`Page.Mode`）✓、
`sc-mini/pass/expand.go:499`（`viewID`）✓、`wire.go:553`（`isEditForm`）✓、
`prespec/types.go:16`（*"never from this spec"*）✓、`crud.go:153-157`（`APIs`）✓、
`psdriven.go:168`（`case "api"`）✓、`entities.go:271-275`（one set two names）✓、
`lower.go:227-235`（`ps:*` 七条）✓。

⚠️⇒ **本项目纪律 §6（「否定性结论要两段复审」）的延伸**：
**对外文档的每个 `文件:行号` 都要亲自 `sed -n` 验一次**——
文档会被**没读过代码的人**当权威，错的行号会直接摧毁可信度。

---

## 18. 🔄 R22 派发（2026-10-12 23:4x）：三个批次并行 + 四问评审已落盘

**基线**：`fc9c384`（工作区另有一处 `.workbuddy/memory/MEMORY.md` 精简，未提交）。
**在途 agent**：`r22-probe` · `r22-s7a2b` · `r22-s6c`（**3 个，已达本项目实测的并行上限**）。

### 18.1 ✅ OPEN-QUESTIONS 四问评审已交付（**零代码**）

> **报告**：`reports/R22-open-questions-review.md`（**新会话读它，不要读本文档推演**）

| 问题 | 结论一句话 | 性质 |
|---|---|---|
| **Q1** | ⚠️ **A 与 B 都不选** —— `Mode` 只有 `create\|edit` 两值，**两个 edit 页它区分不了** ⇒ 改读 `Mode` 仍然丢页。正解：**页面身份改为 `Path`**（一页一组件），`Mode` 退化为「是否预填读」 | **选项集缺失** |
| **Q2** | 选 **B（必填 + 枚举哨兵）**；否决 A 的硬理由是**架构方向错**（推导默认 api 名须复刻 `resourcePath()`，而它在 `pattern` 包、PS 在 `prespec` 包 ⇒ PS 层拿不到 target 命名约定） | 可裁 |
| **Q3** | 🔴 **伪二选一** —— 当前 DP 读契约是 **per-entity**（`entities.go:65-68` 唯一键是 `Entity`），**无 per-api 维度**。须先回答「**专用 api 专在哪里**」：不同字段集 ⇒ DP 缺维度（新问题）；只是不同 Base ⇒ **不属于 DP** | **需 owner 产品语义** |
| **Q4** | ✅ **规则已在代码里**：`merge.go:108-124` 按 **`Path`** 去重 · 不同形报 `PAT-CONFLICT-001` · 同形容字段。⛔ **不要新造校验** | 零新代码 |

**引用核实**：OPEN-QUESTIONS.md 的 7 处 `文件:行号` **逐条准确，未发现错误**
（与 §6 记录的「lead 被推翻 4 次」不同，本次是支持性结论）。

### 18.2 🆕 新发现的风险 R5–R7（OPEN-QUESTIONS §3 的 R1–R4 之外）

| # | 风险 | 依据 | 状态 |
|---|---|---|---|
| **R5** | 🔴 选 Q3-A 时 `baseByEntity` **静默覆盖**：`merge.go:83` 的 API 去重键是 **`Name`**（不是 Entity）⇒ 同实体不同名的第二个 `APICap` **被 merger 接受**，再被 `wire.go:239` `baseByEntity[api.Entity] = api.Base` 覆盖（消费点 `wire.go:463`） | `wire.go:236/239` + `merge.go:83` | ⚠️ **静态阅读，未实测**（按纪律只能作「可能/倾向」） |
| **R6** | 路由模板有**两份逐字节相同**的副本（`vue.v2` + `vue-cap.v2`）⇒ 一旦有意分叉，传递覆盖失效（与记忆 §10 的 `action_controller.php.jet` 同构） | B1 §D2.5 | 事实 |
| **R7** | `Q1/Q4` 都依赖 `.Routes` 从「list 专属」改为「逐页枚举」，而该改动的渲染 diff **仍未做探针** | B1 §D6.2 自认「最大风险点，无实测」 | 🔄 **R22-A 正在测** |

### 18.3 📋 R22 三个批次（**都在飞，未提交，由 lead 统一提交**）

| 批次 | 任务 | 交付物 | 文件域 |
|---|---|---|---|
| **R22-A** `r22-probe` | 「页面枚举化」渲染回归**探针** —— 在**隔离 worktree `/tmp/r22-probe`** 里改 `context_frontend.go:406-421`（组件去重→按 path）+ `:314-323`（路由载体）+ 两份 `scc_routes.ts.jet`（逐页枚举），实测既有产物真实 diff | `reports/R22-page-enumeration-probe.md` | 隔离副本，**代码不进仓库** |
| **R22-B** `r22-s7a2b` | **S7a-2b 切片 1**：`catalog.json` 投影（来源=业务可查询字段+主体授权，⛔ 不从 ReadShape 截取；闭集与 S4 reporting 共用不复制） | `reports/R22-s7a2b-catalog.md` | `internal/analytics*`、`cmd/scc` |
| **R22-C** `r22-s6c` | **S6c**：Scopes / ViaChain / 序关系 的 RFC（**纯文档零代码**，三类标注：已有明文 / 需新定义 / 需 owner 裁） | `docs/rfcs/RFC-00NN` + `reports/R22-s6c.md` |

#### 18.3.1 ✅ R22-C 已交付（2026-10-12 23:5x，**lead 已核实产出存在**）

| 项 | 内容 |
|---|---|
| 产出 | `docs/rfcs/RFC-0022-remaining-bir-concepts.md`（**460 行**，Status=proposed）· `reports/R22-s6c.md`（88 行） |
| 编号 | ✅ **正确**：`docs/rfcs/` 现有最大为 **0021**（且 0020/0021 各有两个文件）⇒ 取 0022，未冲突 |
| 一行结论 | 三个概念**都不进 BIR 原语**：Scopes 行集落 search 编译期 `slices`、时间窗归 `reporting.ranges`；ViaChain 落 `reporting.dimensions[].via`（结构化引用非 CEL，深度 ≤4 仅 many-to-one）；序关系**建议**落 CEL constraint |
| 三类标注 | ✅ 已有明文 **14** · 🆕 需本 RFC 新定义 **8** · ⏳ 需 owner 裁 **3**（RFC §6 有汇总表） |
| ⏳ 待裁（RFC 侧） | ① `search.slices` 与运行时 `saved_views` 是替换还是并存（RFC-0020 §8 措辞 vs `search.yaml:97-163` 冲突）② 序关系 CEL 是否需扩类型环境（现仅 `bool\|int\|string`，date 落 string 比较，**字典序正确性未实测**）③ 未接 CEL runtime 的 target 上求值路径是否须显式声明（**GAP-006 同型**）④ CEL vs 闭集 consequent 的确认 |
| ⚠️ agent 对任务书的事实纠正 | 称「ViaChain 在 dimension/filter/display 中被引用」**不成立**：声称唯一消费点是 `sc-mini/internal/analytics/types.go:163` 的 `Dimension.Via`，filter 无 via 位。⇒ **本项 lead 尚未复核**，⛔ 不得当既成事实引用（agent 自述「不改变裁决」） |
| ⚠️ 另一纠正 | 「父项目 BIR 83 行」指**父项目原状**（`/Users/edo/Projects/software-compiler/internal/bir/types.go`=83 行）；**本 worktree 的 `internal/bir/types.go`=289 行**（已含 RFC-0017/0019/0020/0021 集成）⇒ 引用须区分两种状态 | `docs/rfcs`、`docs/planning` |

⚠️ **R22-A 的关键技术约束（lead 已实测，勿丢）**：`regress.sh` 的 `REPO_ROOT` 是**从脚本自身位置
向上找 `go.mod`**（不看 cwd），且 `BIN_DIR = /tmp/scc-regress/$(basename $REPO_ROOT)-$(id -u)`
（`:77`）。⇒ 探针**必须先把脚本复制进隔离副本**，否则会去改 **MAIN 的 golden**。

### 18.4 ⏳ 待 owner 裁决（R22 引出，**只有第 2 条阻塞关键路径**）

| # | 事项 | 为什么必须先答 |
|---|---|---|
| 1 | **「专用 api 专在哪里」**（不同字段集 vs 只是不同 Base path） | 🔴 **阻塞 Q3**。答「字段集」⇒ DP 要加维度；答「只是 Base」⇒ 不属于 DP |
| 2 | **页面声明的载体**：与 `views:` 共用（一载体两语义）还是**另起一段**（如顶层 `pages:`） | 决定 Q4 是「靠校验抓重复」还是「结构上不可能重复」 |
| 3 | Q2 哨兵值的最终形态 | 依赖第 1 条 |

### 18.5 📋 下一轮建议

| 序 | 动作 | 备注 |
|---|---|---|
| 1 | **收 R22 三批**：审报告 → 逐一核实 agent claims（尤其 R22-A 的实测数字）→ `git commit -m "…" -- <paths>` 代提 | ⛔ 不用 `git add -A` |
| 2 | **按 R22-A 的实测结果裁 Q1/Q4**（那时才有实测支撑，此前都是推演） | 探针是唯一能降不确定性的低成本手段 |
| 3 | 向 owner 取 §18.4 的三条裁决 | 第 1、2 条阻塞关键路径 |
| 4 | （可选）可用 **R22-A 的隔离副本**构造「同实体两个 api」夹具，实测 **R5** 的静默覆盖 | ⚠️ 否则 R5 永远停在「静态阅读」 |
| 5 | 🡒 廉价清账（各一行，可合并成一个小批）：`main.go:244` help 文本漂移（写 `v1 (default…)`，实为 v2）· `docs/patterns/i18n.md:43` 悬空链接（应指 `RFC-0007 §11.6`，改法已由 RFC 指定） | 来自 §6.5 未完成项 #5/#6 |

---

## 19. ✅ R22 收口（2026-10-13 00:0x）：三批全部交付 + 探针推翻了本轮的设计前置

**基线**：`fc9c384`。**三批均未提交**，待 lead 统一代提。**在途 agent**：无。

### 19.1 🔴 R22-A 探针（**最重要**）：`reports/R22-page-enumeration-probe.md`

**一句话**：在本仓**现有全部 10 份 v2 语料**（每个实体恰好 create+edit）上，「逐页枚举」后
**路由条目与 `.vue` 组件数量/内容完全不变**，唯一变化是 `scc_routes.ts` 多出 N 条**重复 import（非法 TS）**
⇒ **naive 的逐页枚举是错的实现**；它真正修好的场景（实体只有 create 无 update）**在本仓语料里一个都没有**。

| 口径（**已写全三要素**） | 前 → 后 |
|---|---|
| v2 frontend **IR** golden（`regress.sh regen v2ir` + `git diff --stat`） | **0 个 golden 变化** |
| 渲染产物（`scc compile examples/<ex> --frontend vue-tdesign\|vue-cap`） | `.vue` **逐字节相同**（`diff -rq` 全空）；路由数组**逐字节相同**；仅 `scc_routes.ts` **+N 条重复 import** |
| conformance **单跑 · `presentation.x6` · 不带 `--level`**（基线 77） | **77 → 77**，0 skipped，rc=0 |
| 合成侧子集（Customer/Contact 去掉 `update`） | 旧 = 10 条路由含 **2 条悬空 `/:id/edit`**；新 = 8 条 = IR 7 页 |

#### 🔴 由此得到的两条**改变决策**的事实

| # | 事实 | 依据 | 影响 |
|---|---|---|---|
| **F1** | **组件命名是「第 4 处硬编码」**：`templates/vue.v2/target.v2.yaml:66`（`vue-cap.v2:81`）为 `form: "src/views/{{ .Entity }}Form.vue"` ⇒ **按实体命名**。同实体第 2 个 form 页**静默覆盖**前一个，且产生重复 import，而 `scc compile` **仍 rc=0** | ✅ **lead 已亲自核实两处行号** | ⚠️ **Q4 的真障碍不在 form 上下文，在组件命名**。要「一页一组件」必须改 `paths.form` —— 即 B1 的三处之外**还有第 4 处** |
| **F2** | **潜在既有缺陷**：crud 的 `actions:` 子集排除 `update` 时，`crud.go:130-140` **不生成 edit 页**，但路由模板**仍字面量发 `/:id/edit`** ⇒ **悬空路由**。`crud.go:116-118` 的注释自陈「page surface converges with the verb subset」—— **模板没跟上** | 探针合成实测（旧=10 条路由含 2 条悬空） | ✅ **真实缺陷 + 零语料覆盖** ⇒ 见 §19.4 的 R23 派发 |

#### ✅ Q1 / Q4 的实测含义（**此前全是静态推演**）

| 问题 | 实测结论 |
|---|---|
| **Q1** | ✅ **证实 lead 评审**：`tir2.Page.Mode` 确实存在且被填充（v2ir golden 有 14 行 `mode:`），值域**仅 `create\|edit`** ⇒ 对「1 create + 1 edit」够用，但**无法区分同实体两条 edit 页**，**不能作页枚举/去重键**。唯一产生正确结果的键是 **`Path`** |
| **Q4** | ⚠️ **共存风险定位被修正**：不在 form 上下文（探针已证明那部分逐字节不变），而在 **组件命名（F1）** |

⚠️ 探针的诚实登记：未跑 T1/typecheck、未跑 `targets.x6`、未跑全量 `go test`；
「重复 import = 非法 TS」是静态判断未实跑；Q4 的 PS 并存**未构造 PS 输入**实测。

#### 🔴 一个工具缺陷（**lead 已核实**）

`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh:265` = `local args=(conformance --level all)`
⇒ **脚本硬编码 `--level all`**，它打印的数字**不是**记忆 §8 的单跑基线（77/67/51/79），
且违反本项目「conformance 口径必须写全三要素」的纪律。
⚠️ **已实测后果**：R22-A 的 agent 被迫**绕开脚本直调二进制**才拿到基线 77。
⇒ **建议**（⛔ 本会话未擅改用户的 skill）：给该行加一条**只读不改行为**的打印
（把实际命令与 level 打进摘要行），或让 `--level` 可透传。**在修好前，所有派发 prompt 都必须写明这一边界。**

### 19.2 ✅ R22-B：`catalog.json` 投影（`reports/R22-s7a2b-catalog.md`）

| 项 | 内容 |
|---|---|
| 产出 | `internal/analytics/catalog.go` · `internal/analytics/catalog_test.go` · `conformance/extensions/analytics.x6/expected/catalog.json`（**2455 字节**）· 改 `cmd/scc/analytics.go`、`internal/conformance/analytics_artifacts.go`、`analytics_artifact_test.go` |
| 验收 | conformance **单跑 · `analytics.x6`** T0 **87 → 88**（+1）· `analytics_artifacts.go:128-146` 由存在性检查**升级为逐字节断言** |
| 判别力 | ✅ **3 次塞垃圾全部变红**：①去 `json` tag → `catalog.json 非法 JSON / 缺字段` ②`WithheldFields` 置空 → 授权裁剪未生效 ③额外写文件 → 集合断言报错 |
| ✅ **闭集未复制**（本项目硬约束） | **lead 已独立复核**：`/usr/bin/grep -nE '"(count\|sum\|avg\|min\|max\|median)"' internal/analytics/catalog.go` ⇒ **rc=1，命中 0 处** ⇒ catalog **不复制** S4 reporting 的聚合闭集 ✅ |
| 如实登记的缺口 | ①`analytics.json` 的 `rejected_fields`（`sqlgen.go:168`，**既有**）与 catalog 新 `withheld_fields` 存在术语张力，⛔ **未动**（动它会改 4 份既有 golden，属另一批决策）②catalog 只覆盖单实体，跨实体 catalog 未定义 |
| ⏳ 引出 2 条待 owner 裁 | ① catalog 字段集口径：**仅可查询字段** vs **全部字段 + 授权标记**（现按任务书取前者）② `SKILL.md` 的 once vs 覆盖策略 |

### 19.3 ✅ R22-C：S6c RFC（见 §18.3.1）

### 19.4 📋 R23 派发（1 个批次）—— 由 F2 **触发**，非本批预设

**为什么现在做**：F2 是**探针实测发现的真实缺陷，且零语料覆盖**；
同时它能**种下 Q4 工作唯一缺的护栏** —— 一个「form 页数 ≠ 每实体 2 页」的真实语料。

**批次 `r23-routeconverge`**：让路由表与 verb 子集收敛（修 F2），并**不改组件命名**（F1 属 Q4 决策）。

| 项 | 内容 |
|---|---|
| 目标 | 路由条目数 == 实际页面数；⛔ **不引入重复 import**（这是 R22-A 证伪的 naive 做法） |
| 夹具 | 新增 BIR/PS 语料：crud 实体 `actions:` 排除 `update`（及另一例排除 `create`）⇒ 首个「form 页数 ≠ 2」的语料 |
| 断言 | 路由表中**不存在**指向不存在页面的 `/:id/edit`；**且必须能塞垃圾变红** |
| 回归 | 既有 10 份语料的路由表**逐字节不变**（R22-A 已给出基线：quote-to-cash 22 行 / led-erp-full 40 行 / crm 10 行） |
| 范围外 | ⛔ 不改 `paths.form`（F1）· ⛔ 不改 `views:`/`api` 语义（Q2/Q3）· ⛔ 不动 PS 页面声明（Q4） |

### 19.5 ✅ R23-B `r23-minor` 已交付（`reports/R23-minor-cleanup.md`）—— **一项已腐化，一项真修**

| 项 | 结果 | **lead 独立核实** |
|---|---|---|
| 1. `cmd/scc/main.go` help 文本漂移 | 🔴 **前提已过期 —— 本批未改（判断正确）**。`:244` 现文已是 `--pipeline  Compiler pipeline: v2 (default; …) or v1`，与 `:33` `compile.PipelineV2` **一致，无矛盾**。溯源：该文本**已在 R18 批改掉**（`reports/R18-v2-ps-gate.md:86-95`） | ✅ **已亲验**：`sed -n '240,248p' cmd/scc/main.go` 见上；`/usr/bin/grep -nE 'v1 \(default\|v1 default' cmd/scc/main.go` ⇒ **rc=1（命中 0）** |
| 2. `docs/patterns/i18n.md:43` 悬空链接 | ✅ **真实存在，已修**：`[RFC-0007 §4 A.1]` → `[RFC-0007 §11.6]`，链接路径与整句其余文字**逐字不变**，格式与同文件其它链接一致 | ✅ **已亲验** `git diff`：**单行改动**（`-§4 A.1` / `+§11.6`）；`sed -n '43p'` 现状正确 |

⇒ **本项已从 §6.5 未完成项 #5 / #6 关闭。**

#### 🔴 又一次「待派发表腐化」（本项目第 N 次，同型）

⚠️ **与 §2.1 记的 `handler.go.jet:259` 腐化完全同型**：
> **已修好的项会永远挂在待派发表上**，因为「修好」这件事**不会反向通知表**。

⇒ **纪律强化**：开新批次前逐项复验「待派发表」**不是一次性的**，
而是**每次**都要做；且复验的判据是**仓库当前内容**，⛔ 不是表内自述。
⚠️ 本轮一共 2 项，**1 项（50%）是幽灵项** —— 与 §42.1 的「2/7 是幽灵项」同一量级。
⛔ **不要照表派发。**

### 19.6 ✅ R23-A `r23-routeconverge` 已交付（`reports/R23-route-converge.md`）—— 修 F2

**一行结论**：v2 路由模板此前对每个 list 页**无条件**发 `/create` 与 `/:id/edit`；
把「该实体是否真有 create/edit 页」从 `fe.Pages` 推导（用 `tir2.Page.Mode`）带进 `FrontRouteView` 后，
两份 v2 模板**按页存在性发路由**（Form import 同步收敛）。

| 项 | 结果 | **lead 独立核实** |
|---|---|---|
| 改动 | `internal/render/v2/context_frontend.go`（`FrontRouteView` 加 `HasCreate/HasEdit`；从 `fe.Pages` 推导）· 两份 `scc_routes.ts.jet`（import/create/edit 三处 gate） | ✅ diffstat 相符 |
| 两份模板一致 | 改后 md5 **均为 `86d0833bc0a0f77d24cc8280d0324507`** | ✅ **亲验 md5 相同** |
| 夹具（**首个「form 页数 ≠ 2」语料**） | `internal/compile/testdata/frontendroutes/route-converge/business.ir.yaml`（Order 排除 `update` / Ticket 排除 `create` / Catalog 仅 list） | ✅ 存在（2563 B） |
| 断言 | `internal/compile/frontend_routes_test.go` 的 `TestFrontendRoutesConvergeWithPages`（142 行） | ✅ **已通读**：断言**路由表内容**（既断言存在、也断言**不存在**），且**先自证夹具是真负例**（读降级后的 IR 页集，`Catalog` list-only 防恒真）⇒ **不是**「编译成功」式恒真断言 |
| 1. 先证伪 | 改动前新测试红，贴出 pre-fix 路由含 **4 条悬空**（`/orders/:id/edit`、`/tickets/create`、`/catalogs/create`、`/catalogs/:id/edit`）+ 悬空 `CatalogForm` import | 报告内 |
| 2. 既有语料不变 | 自称 **17/17 输入 old==new md5**；点名 crm **10** / quote-to-cash **22** / led-erp-full **40** 条 | ⚠️ **口径待补**（见下）；但三个数字与 **R22-A 的独立测量完全一致** ⇒ **两次独立测量互证** |
| 3. 判别力注入 | 注入 A（`HasEdit` 恒真）红 · 注入 B（模板改 `if true`）红，均已还原复绿 | 报告内 |
| 4. 包测试 | `regress.sh test ./internal/render/v2 ./internal/compile` 两包 PASS | ✅ **lead 亲跑** `go test -run TestFrontendRoutesConvergeWithPages ./internal/compile` ⇒ `ok 0.385s` |
| 5. conformance | 单跑 · `presentation.x6` · 无 `--level`（**绕开脚本直调二进制**）：**T0 77 passed, 0 skipped** | ✅ 与基线 77 一致 |

**只登记不修的缺口（agent 如实登记，正确）**：
1. ⚠️ **edit-only 实体的 Form 组件缺失（Q4 同源，第 5 处硬编码）**：Ticket 有 `/:id/edit` 路由与 `TicketForm` import，
   但**不产出 `TicketForm.vue`**（`buildFrontendPageContexts` 只从 `/create` 页建组件，`context_frontend.go:409` 起 + `:437` 守卫）
   ⇒ **路由层已收敛，组件层是另一条尚未收敛的线**。
2. ⚠️ **v1 侧 2 个模板（`templates/vue`、`templates/vue-cap`）同一缺陷**：agent 用**两种手段**复验（静态无 create/edit 条件 + `--pipeline v1` 实测同一探针，
   vue-tdesign 与 vue-cap 均产出悬空）⇒ **已登记的既有缺陷**。
3. `conformance/level-2/crud-search` 在 old/new 下**都**编译失败（`actions.search_list` 未注册）⇒ **与本批无关**（已实测存在该目录）。

#### ⚠️ 两条必须记录的口径/流程问题

| # | 问题 |
|---|---|
| **口径未写全** | R22-A 称「**10** 份 v2 语料」，R23-A 称「**17/17** 输入」，**lead 实测** `internal/compile/testdata/*/` = 7 目录 + `conformance/extensions/*/input` = 6 ⇒ **13**；全仓 `business.ir.yaml` 共 **61** 份。⇒ **两者的取样全集都没写出来**，数字不可比。⚠️ 这正是记忆 §8/§13/§18 记录的「口径缺失」形态的**第五次**。⛔ 后续引用「N/M 通过」必须写明**取样全集**。 |
| **未声明的产物** | 工作区出现 `reports/R23-open-questions-review.md`（12.7 KB，mtime 23:50），**不在任何 agent 的声明清单内**（R22 三批与 R23 两批的清单都没有它）。⇒ **本项目第 N 次「不在自己改动清单里的差异」**。lead **已通读并采纳其修正**（见 §19.7），但**流程缺口必须记录**：agent 产出未声明文件会让 lead 的提交清单不可信。 |

### 19.7 ✅ **lead 接受二次评审对本评审的修正**（R22 §0 表述过宽）

`reports/R23-open-questions-review.md` 指出 R22 的核心前提有误。**lead 已独立复验，修正成立**：

| lead 原表述（R22） | 复核结果 |
|---|---|
| 「**Q2 与 Q4 的答案已存在于代码中**」 | 🔴 **过宽，修正**。*规则*确实存在（`merge.go:108-124` 按 `Path` 去重、`merge.go:82-93` 按 `Name` 去重 API），**但 PS 页到不了它** —— 全仓 `capir.PageCap{}` 字面量**只在** `crud.go:104/120/131` 与 `search.go:175`（非测试）；`capir.APICap{}` **只在** `crud.go:153` 与 `search.go:161`；`prespec.View`（`types.go:19-31`）**没有 `Path`、也没有 `api` 字段**。⇒ **「PS→PageCap 生成器」不存在**（与 B1 §D2.1 一致，但 R22 未复述这一依赖）。 |
| Q4「去重键=Path 的规则已在代码里」 | ⚠️ 需限定：那是**pattern 间 / 同产物多次 merge** 的规则；**PS 页面当前进不了那一步**。 |
| Q2「哨兵解析点=`lowerPage`」 | ⚠️ 需限定：`lowerPage` 今天只是把 **crud 生成的 `APICap` 透传**；**PS 视图没有 `api` 字段可填**。 |

✅ **它同时复验并确认了 R22 的 R5**（`wire.go:235-240` 的 `baseByEntity` 静默覆盖 + `merge.go:83` 按 `Name` 去重）**属实**。

⇒ **结论收窄为**：**在动手 Q1–Q4 之前，必须先建「PS→PageCap 生成器」并给 `prespec.View` 加 `Path`/`api` 字段**；
否则 Q1–Q4 的讨论是空中楼阁。⚠️ 这一条应并入 §18.4 的待 owner 裁决一并陈述。

---

## 20. 📋 R24 派发（2026-10-13 00:1x）：三批并行，**全部为「不受 owner 阻塞」的项**

**基线**：`b32821d`，工作区干净（仅未跟踪 `.workbuddy/skills/scc-lowcost-regress*`）。
**在途 agent**：`r24a-editonly` · `r24b-r5probe` · `r24c-q4probe`（**3 个，达本项目实测并行上限**）。

### 20.1 🔴 lead 复验 R23-A 登记的三项「未修缺口」⇒ **又一项是幽灵项**

| R23-A 登记项 | lead 独立复验 | 处置 |
|---|---|---|
| **#1** edit-only 实体的 Form 组件缺失 | ✅ **真实缺陷**。`internal/render/v2/context_frontend.go:437` 的 `/create` 守卫 + `:440` `formSeen` 去重 ⇒ 无 create 页的实体**不产出组件**；而 `:340-342` 的 `HasEdit` 推导已让两份 v2 路由模板发 `/:id/edit` 路由 **+ `XxxForm` import** ⇒ **rc=0 的「不报错的错误」** | 🚀 **派 R24-A** |
| **#2** v1 两模板（`templates/vue`、`templates/vue-cap`）同一缺陷 | ✅ 真实（R23-A 用两种手段复验过），但属 **legacy 线**：`--pipeline` 默认已是 v2 | ⏳ **待派发表保留，本轮不派**（理由见 §20.2） |
| **#3** `conformance/level-2/crud-search` 编译失败（`actions.search_list` 未注册） | ❌ **幽灵项**。`conformance/level-2/COVERAGE.md` 已**明文登记**：该项是 **CapIR-only** 闸门，且「`search` 的 actions 在 Laravel overlay registry 未注册」= **RFC-0016 §9 F1（S3b）已登记项** | ✅ **关闭** |

⚠️ ⇒ **「待派发表腐化」的第 3 次**（§2.1 的 `handler.go.jet:259`、§19.5 的两项同型）：
**一个项不会因为「已被写进文档」而自动从待办表上消失。**
⇒ 纪律再强化：**开新批次前逐项复验，判据是仓库当前内容（含 `COVERAGE.md` 这类"已登记说明"），⛔ 不是表内自述。**

### 20.2 为什么不派 v1 那一项（#2）

三条理由，均为**可复核事实**：
1. `--pipeline` 默认值已是 v2（`cmd/scc/main.go` 的 help 当前文本 `v2 (default; …)`）。
2. `internal/compile/testdata/` 下 7 个目录**全是 v2**（`v2ir`/`v2rel`/`v2authz`/`v2capabilities`/`v2documentflow`/`inputcontract`/`frontendroutes`）⇒ v1 的渲染 golden 不在该族，回归成本与取样口径都要另立。
3. 本批并行名额只有 3，而 #1（同型缺陷，v2 线）与 R5 取证、Q4 取证**离计划主线更近**。

⚠️ **但这不是「v1 不需要修」** —— 它是**排期**判断，不是结论判断。若 owner 要求 v1 等价，须另派并另立 v1 取样口径。

### 20.3 三批的任务与验收

| 批次 | 任务 | 关键验收 |
|---|---|---|
| **R24-A** `r24a-editonly` | 修 #1：让「form 组件集合」与「form 页集合」收敛（**优先 create 页，无 create 页时用该实体第一个 form 页**） | ① 改动前新断言**必须红** ② **2 个突变注入各变红** ③ 既有语料产物**逐字节不变**（**须写全取样全集**） ④ conformance **单跑 `presentation.x6`**（直接调二进制，不带 `--level`） ⑤ ⛔ 范围外：`paths.form`（F1）、模板、`.Routes` 收集范围、PS/CapIR、v1 |
| **R24-B** `r24b-r5probe` | 把 §18.2 **R5** 从「静态阅读」升级为**实测**：`merge.go` 的 API 去重键是 `Name` ⇒ 同实体不同 `Name` 的两个 `APICap` 是否被接受？`wire.go:239` 的 `baseByEntity` 覆盖**是否静默**？`wire.go:463` 消费是否**可观察**？ | 三问各自给**实跑**答案 + 可复现命令 + 原始输出；⛔ 不改语义、⛔ **不加诊断码**（Q3 未裁，定策略=越权）；**结论若推翻 lead 必须给反证数据** |
| **R24-C** `r24c-q4probe` | **隔离 worktree** 探针：① 改 `paths.form` 按页身份命名后既有 v2 语料的**产物 diff 成本** ② 该改动**是否足以**让「同实体两条 form 页」端到端成立（路由/组件/import 三环一致、无重复 import、合法 TS）③ 合成语料上的**判别力**（旧做法必须失败） | 隔离路径 + 检出 SHA + 恢复核验三连；**取样全集**必须写全；⛔ **代码不进仓库**；⛔ 不裁 Q4 |

**共同的 Prompt 硬约束**（三批一致，来自本项目已实测的踩坑）：
`scc-lowcost-regress` skill 优先 · `regress.sh:265` 硬编码 `--level all`（**单跑基线须直调二进制**）· 仓库根 `./scc` 是**陈旧二进制**（假红）· toybox shim 的 `grep` **静默返回空** · conformance 口径**三要素** · 断言必须**塞垃圾变红** · ⛔ 不用 `git add -A` / `--amend` · ⛔ 不跑 `--level 2` · **逃生门**：需 owner 决策或前提矛盾时**立即停止并如实报告**，不硬凑能跑的实现。

### 20.4 ⏳ 本轮**不派**的事 —— 全部因 owner 未裁（**这是关键路径**）

| 未派项 | 为什么不能先做 |
|---|---|
| **Q1–Q4 本体** | §18.4 三条待裁 + §19.7 收窄结论（先建「PS→PageCap 生成器」） |
| 🔴 **「PS→PageCap 生成器」** | **lead 本轮复验后认为：它也不能先单独做。** 理由：要让「PS 声明的任意 `path` 页面」**端到端可用**，除生成器外还必须同时解决 ① **F1**（`paths.form` 按 `Entity` 命名 ⇒ 同实体第 2 页**静默覆盖**，`templates/vue.v2/target.v2.yaml:66` / `vue-cap.v2:81`）② **`.Routes` 只收 `list` 页**（`context_frontend.go:324`）。**这两条都落在 owner 未裁的 Q1/Q4 上** ⇒ 先建生成器只会造出**「有页面、无路由」**这一类新的「不报错的错误」<br>⇒ 因此 **R24-C 先出探针把 F1 的成本与充分性测出来**，再请 owner 一次性裁 |
| **PS 校验规则载体**（§10.2「真空 1」） | 方向已定（PS 只能加严），但「具体设计待决」= owner |
| **v1 渲染线缺陷（#2）** | 排期判断（见 §20.2），非结论 |

### 20.5 📋 下一轮建议

| 序 | 动作 |
|---|---|
| 1 | 收 R24 三批 → 审报告 → **逐一核实 agent claims**（尤其 R24-C 的 diff 数字与 R24-A 的突变注入）→ `git commit -m "…" -- <paths>` 代提（⛔ 不用 `git add -A`） |
| 2 | 把 §19.7 的收窄结论 + §20.4 的「生成器不能单独先做」**并入给 owner 的裁决请求**（这两条改变了 Q1–Q4 的顺序） |
| 3 | 向 owner 取 §18.4 三条 + §16.4 三条裁决（**这是打通关键路径的唯一手段**） |
| 4 | 视 R24-B 结果：若 R5 成立 ⇒ 需为 Q3-A 增设护栏（属新决策，不自行实施） |

---

## 21. ✅ R24-B 收口（2026-10-13 00:2x）：**R5 成立，但它是「条件缺陷」** —— 只由 Q3-A 触发

**交付**：`docs/planning/integrate-sc-mini/reports/R24-B-r5-two-api.md`（**生产代码 0 改动**，探针只在 `/tmp/r24b-r5` 隔离副本跑，已清理）

### 21.1 一行结论

**R5 成立**（Q1 接受 = 是 · Q2 静默 = 是 · Q3 可观察 = 是），
⚠️ **但触发它的输入形态（同实体两条不同 `Name` 的 api）在当前内建 pattern 下不可构造**。

| 问 | 实测答案 | 证据 |
|---|---|---|
| **Q1 是否接受** | ✅ **是**。`merge.go:83` `key := incoming.Name` ⇒ 两条不同 `Name` 落入不同 key，各自 append。实跑 `len(merged.APIs)==2`、`err=nil` | 断言 `len!=2` 即 Fatal ⇒ **有咬合力** |
| **Q2 是否静默** | ✅ **是**。merge 层 `err=nil`、无诊断；`merge.go:630` 对 api 仅校验 `Name!="" && Entity==实体`；覆盖点 `wire.go:239` 是纯 map 赋值 ⇒ **无任何护栏** | 原始输出 |
| **Q3 是否可观察** | ✅ **是**。`baseByEntity` 唯一消费点 `wire.go:463`（`formSources`，`:454`）。**仅调换 `frontend.APIs` 顺序，`lookup_category` 的 GET Path 即翻转** ⇒ last-writer-wins on `Entity` | ⚠️ 见 §21.3 的限定 |

### 21.2 🔴 关键反查：触发对**不可能来自内建 pattern**

| 生成方 | 事实 | 后果 |
|---|---|---|
| `crud` | `crud.go:101` `apiName := path`；`crud.go:153-156` `Base: "/api/"+path` | 同实体的 crud/search api **必然同名同 Base** ⇒ 被正常按 `Name` 去重（`registry_merge_test.go:150-169` 已锁此行为） |
| `search` | `search.go:162-164` 同为 `Name: path` / `Base: "/api/"+path` | 同上 |

⇒ **R5 是一个「条件缺陷」**：**它不是当前系统的 bug，而是 Q3-A 裁决一旦落地就会被激活的缺陷**。
⚠️ 这改变了 §18.2 的表述 —— 原文把它列为「新发现的风险」，未说明「需 Q3-A 为前提」。

### 21.3 ⚠️ 两条必须记录的限定（lead 复核后加）

| # | 限定 | 说明 |
|---|---|---|
| **1** | **wire 侧探针是「日志型」，不是「断言型」** | `TestR24B_BaseByEntityLastWriterWins` 全文**没有任何断言**，只有 `t.Logf` ⇒ 它的「判别力」靠**人读日志对比**，不构成闸门。（merge 侧探针**有** `len!=2` 的 Fatal 断言，那个有咬合力。）agent 对此**如实登记**（§5 末、§126 行），属正确行为，但引用时不得说成「两次双向断言」。 |
| **2** | agent 报的 `WIRE-001` **不是覆盖点的冲突诊断** | 本批夹具里「胜出」的 base 恰好无后端路由 ⇒ 触发的是 `wire.go:325` 的**下游**路由交叉检查。⚠️ **若两候选 base 都能匹配路由，则连这条都没有** ⇒ 覆盖过程**确实零提示**。agent 已主动区分，未混淆。 |

### 21.4 ✅ lead 独立核实（本轮已做）

| 项 | 结果 |
|---|---|
| 5 处行号（`merge.go:83`、`wire.go:236/239/463/454`） | ✅ **逐字准确，无漂移**（`sed -n` 亲验） |
| 主树卫生 | ✅ `git worktree list` 无 `/tmp/r24b-r5` 残留；`git status` 只多出该报告 1 个文件 |
| 证据形态 | ✅ 探针**源码内嵌报告 §8** ⇒ 隔离副本回收后仍可复现 |
| 纪律遵守 | ✅ **拒绝**把「钉住当前行为」写成 PASS 的验收测试（与 §6/§17 纪律一致） |

### 21.5 📌 对 owner 裁 Q3 的直接含义（**这改变了 Q3 的表述方式**）

| 若选 | 后果 |
|---|---|
| **Q3-A**（DP 补充专用 api） | 🔴 **必须先为 `baseByEntity` 增设护栏**，否则「同实体两 api」会让 lookup 路径**依赖声明顺序**且**零提示**。⚠️ 这是**新决策**（加护栏 = 加诊断码），**lead 不自行实施** |
| **Q3-B**（DP 为唯一来源） | R5 场景**不会出现**（本路径不涉及 DP 追加 api） |

⇒ ⚠️ **建议向 owner 陈述时改为**：「Q3-A 与 Q3-B 的差别不只是『两套并存 vs 改 crud』，
还多一条 —— **选 A 就欠一笔护栏债**」。

---

## 22. ✅ R24-A 收口（2026-10-13 00:3x）：修「edit-only 实体 Form 组件缺失」—— **不报错的错误**已封

**交付**：`docs/planning/integrate-sc-mini/reports/R24-A-edit-only-form.md`（260 行）
**状态**：⚠️ **代码改动仍在工作区，未提交**（等 R24-C 结束后由 lead 批量代提）

### 22.1 改动（lead 已亲读 diff）

| 文件 | 改动 |
|---|---|
| `internal/render/v2/context_frontend.go` | `:423-441` 新增 `formSource` **预扫描**（每实体选一个 form 页：**优先 create，否则第一个 form 页**）；`:452-460` 把旧的 `strings.Contains(p.Path, "/create")` 路径守卫替换为 `if formSource[p.Entity] != p { continue }`；`:461` 的 `formSeen` 去重**保留未绕过** |
| `internal/compile/frontend_routes_test.go` | `:124` 新增 `TestFrontendFormComponentsConvergeWithPages`（+ `regexp` import） |

✅ **改动的质量点**：新守卫**不再依赖路径字面量 `"/create"`**，而改用「页面身份指针相等」——
这**顺带减少了本项目的一处硬编码**（与 Q1 关心的 `:410` 同类问题方向一致，但**未擅自动 Q1**）。

### 22.2 ✅ lead 独立核实（本轮已做，非转述）

| 项 | 结果 |
|---|---|
| 新测试**我自己跑过** | `go test -run 'TestFrontendFormComponents\|TestFrontendRoutesConvergeWithPages' ./internal/compile` ⇒ **rc=0，两测试 PASS**（0.305s） |
| 断言的**判别力**（亲读 `frontend_routes_test.go:124-183`） | ✅ **有咬合力**：① 正向 `OrderForm.vue`/`TicketForm.vue` 必须存在 ② **反向** `CatalogForm.vue` **必须不存在**（防恒真）③ **import ↔ 文件 双向不变量**（`scc_routes.ts` 里每个 `@/views/*.vue` import 必须在盘上）④ 断言 `TicketForm.vue` 内容含 `const isEdit = computed(() => !!id.value)` 与 edit 提交路径 |
| 突变残留 | ✅ `grep -rn 'MUTATION' internal/render/v2 internal/compile` ⇒ **无残留** |
| **取样全集**（我亲自数） | ✅ `examples/*`=**6** · `level-1/*/input`=**1** · `level-2/*/input`=**5** · `extensions/*/input`=**6** ⇒ **18**，与报告**逐数相符** |

### 22.3 回归与 conformance（口径三要素**已写全**）

| 面 | 结果 |
|---|---|
| **取样全集** | `examples/*`(6) + `conformance/level-1/*/input`(1) + `conformance/level-2/*/input`(5) + `conformance/extensions/*/input`(6) = **18 输入**，枚举法=「目录内有 `business.ir.yaml`」；**含全部 conformance 输入**；**不含 v1 语料**（v1 模板本批零改动） |
| **对比法** | 以 `git show HEAD:…` 临时还原后构建 **`scc-old`** 与本批 **`scc-new`**，**两次二进制 `diff -q` 确认不同**（⇒ 修复确已编入，**规避了「陈旧二进制假红」**） |
| 产物 diff | **same=34（17 输入 × 2 前端目标）· diff=0 · rcdiff=0 · bothfail=2**。逐树 `diff -rq` 为空 ⇒ **产物逐字节不变** |
| **bothfail=2** | `conformance/level-2/crud-search/input` 在 old/new 下**都** rc=1 ⇒ ✅ **与 §20.1 的结论一致**（该输入是 **CapIR-only** 已登记闸门，非本批引入） |
| 旁证 | `regress.sh regen v2ir` 后 `git status`/`git diff --stat -- internal/compile/testdata/v2ir` **均空** |
| 包级 | `go test ./internal/... -count=1` ⇒ rc=0，18 包 ok |
| **conformance** | **直调二进制**（绕开 `regress.sh:265` 硬编码）：**单跑 · `presentation.x6` · 不带 `--level`** ⇒ **T0 = 77 passed, 0 skipped** · T1=0 · T2=0 · rc=0 ⇒ ✅ **与 R23 基线 77 一致** |

### 22.4 ✅ 逃生门评估（题面要求）—— **未触发**，且给了证据

题面要求：「若组件内容烘进 mode 特定信息 ⇒ create/edit 不能共用 ⇒ 停止」。
agent 的结论与依据：`form.vue.jet` 由**路由 id 运行时推导** `isEdit`；`api.ts.jet` 对每实体**无条件**导出 create/update；wire 按页组装 form view
⇒ **create/edit 共用组件成立**。⚠️ lead 侧旁证：新测试 `:177` 正是在断言 `isEdit = computed(...)` 存在 ⇒ **该结论有断言支撑，非仅静态主张**。

### 22.5 ⚠️ agent **修正了 lead 的一处设计**（本项目第 N 次「agent 守纪律」）

| lead 在 prompt 里给的 | agent 的实测结论 |
|---|---|
| 突变注入 ② 之二选：「无 create 时**取最后一个 form 页**」**或**「恒不取」 | 🔴 **「取最后一个」在本域不可判别**：`crud.go:104-140` 对每个实体**最多产出一个 edit 页** ⇒ edit-only 实体的 form 页集合**恒为单元素**，「第一个 = 最后一个」⇒ 任何 crud 夹具都区分不出 |

⇒ agent **改用「恒不取」**做注入 ②（实测变红），并把这条**如实写进报告 §4 的「诚实说明」**。
✅ **这是合格范式**（「推翻 + 反证 + 换一个仍有判别力的注入」），⛔ 不是偷懒。
⚠️ 也说明：**lead 的 prompt 预警/建议不能替代 agent 的自检**（§15.7 同型第 3 次）。

### 22.6 未触碰（agent 声明，lead 已核 `git status`）

`templates/**` · v1 模板（`templates/vue`、`templates/vue-cap`）· PS/CapIR/prespec · `PROGRESS.md`。
⛔ 未 `commit` / 未 `add`。

---

## 23. ✅ R24-C 收口（2026-10-13 00:3x）：F1/Q4 探针 —— **「按页身份」是 5 环链，`paths.form` 只是链首**

**交付**：`reports/R24-C-q4-f1-probe.md`（305 行）+ **lead 补录** `reports/R24-C-appendix-probe-source.md`（**探针源码固化**，见 §23.5）
**环境**：隔离副本 `/tmp/r24c-q4probe`（变体 B，5 文件）· `/tmp/r24c-baseline`（HEAD 对照）· 均 @ `b32821d`
**状态**：⛔ **代码不进仓库**（探针产品）· ⛔ **不裁 Q4**

### 23.1 问 1（成本）：数字与口径

| 要素 | 口径 |
|---|---|
| **取样全集** | 全仓 **61** 份 `business.ir.yaml`（排除 `testdata/v2ir` 的 10 份 golden）✅ **lead 亲数 = 61，一致** |
| **可渲染子集** | `--pipeline v2` 下 **rc=0 且有 `frontend/src/views/`** 的 **32** 份（29 份是负例夹具，本就失败；`level-2/crud-search` 亦失败但属**既有**） |
| **是否含 v1 / conformance 输入** | 不含 v1；**含**全部 conformance 输入 |

| 变体 | 组件总数 | form 组件 | 路由 path 集合 | 重复 import | 结论 |
|---|---|---|---|---|---|
| **A：只改 `paths.form`** | 190 → 190 | 94 → 94（**全部改名**，**内容逐字节相同**） | 32/32 **逐字节不变** | **94 处悬空 import** | 🔴 **纯破坏性**：不增组件、不改路由，只让 import 全部指向不存在的文件，而 `scc compile` **仍 rc=0** |
| **B：五环一起改** | 190 → **284** | 94 → **188** | 32/32 **逐条不变** | **0** | ✅ 结构一致性（route 组件 ⊆ import 标识符 · import 标识符 == 文件名 · import 文件存在）= **0 错误 / 32 语料** |

**conformance**：**单跑 · `presentation.x6` · 不带 `--level`**（直调二进制）⇒ **T0 = 77** —— 与基线一致（`presentation.x6` 校验 IR，不经路由渲染路径）。

### 23.2 问 2（充分性）：**不足** —— 缺的是**整条 5 环链**（这是本批最有价值的产出）

| # | 环 | 位置（**b32821d 行号**） | 不改的后果 |
|---|---|---|---|
| **1** | 表单上下文**按实体去重** + `/create` 守卫 | `context_frontend.go:437`（`!strings.Contains(p.Path,"/create")`）· `:440-443`（`formSeen[p.Entity]`） | 每实体**只建 1 个** form 上下文 ⇒ 第 2 个 form 页**永不渲染** |
| **2** | 路由载体**不含 form 页 path** | `context_frontend.go:324`（`Kind != "list"` 跳过）· `:323-346`（`FrontRouteView` 只有 `HasCreate/HasEdit` 两个布尔） | **无法表达**「第 3 个 form 页」 |
| **3** | 路由模板**字面量** | `templates/vue.v2/overlays/scc_routes.ts.jet:13-14`（`/create`）· `:16-17`（`/:id/edit`） | 任意 form 页 path 在模板层**不可表达**（R23-A 只加了 gate，**未**改成逐页枚举） |
| **4** | **F1：组件命名按实体** | `templates/vue.v2/target.v2.yaml:66` · `vue-cap.v2:81` = `form: "src/views/{{ .Entity }}Form.vue"` | 同实体第 2 页**同槽** ⇒ 静默覆盖 |
| **5** | **`.jet` import 名是独立硬编码** | `scc_routes.ts.jet:5` = `import {{ .Entity }}Form from '@/views/{{ .Entity }}Form.vue'` | 🔴 **组件文件名由 `paths.form` 决定、import 由 `.jet` 决定 ⇒ 两者不同源**（改一个必悬空）。✅ **lead 亲验成立** |

🔴 **lead 补记的两条机制**（R24-C 发现，我已 `sed -n` 复核）：
- `internal/render/v2/emit.go:31-36` 的 `Writer.Write` = `MkdirAll` + `os.WriteFile` ⇒ **同名静默覆盖，无存在性检查**。
- `pipeline.go` 的 `emitOverlay`：非 `Once` overlay 走 `Write`（覆盖）；`Once` 走 `WriteOnce` 且 `_ = created`
  ⇒ **「是否新写了文件」这个信号被算出来然后丢弃**。⇒ 护栏其实**近在手边**（信号已存在），只是没被消费。

### 23.3 问 3（判别力）：旧做法**必须失败**，失败形态 = **静默缺失**

合成语料（**直接构造 `tir2`**，用**真实 `templates/vue.v2`** 渲染）：实体 `Customer` = list + create + `/:id/edit` + **`/:id/addressEdit`**。

| 做法 | 产物 |
|---|---|
| **HEAD（旧）** | views 只有 `CustomerForm.vue`（1 个）；路由只到 `/:id/edit` ⇒ **`/addressEdit` 在「路由 / 组件 / import」三环上同时消失，渲染无任何报错（测试 PASS）** |
| **变体 B（新）** | 3 个 form 组件 + 3 条 form 路由 + 3 条 import，**一一对应，0 重复 import** |

⚠️ **三种失败形态的统一命名**（agent 给出，lead 认同）：
**重复 import（R22-A 的 naive 枚举）/ 组件静默覆盖（F1）/ 静默缺失（HEAD）** ——
**三者都属「编译成功、功能缺失」，没有一种是报错的。**

✅ **两种独立手段互证 `Mode` 不足以做页键**：本批合成语料里**两条 edit 页 `Mode` 同为 `edit`**（R22-A 用 v2ir golden 语料得到同一结论）⇒ **页身份的唯一可用键是 `Path`**。

### 23.4 ⚠️ 与 R24-A 的**并发交互**（lead 必须登记，否则引用会错）

R24-C 的基线是 **`b32821d`**，而 R24-A **并发改了 MAIN 的 `context_frontend.go`** ⇒ 引用时必须区分：

| R24-C 记的环 1 | MAIN 现状（R24-A 之后） |
|---|---|
| `:437` 的 `/create` 守卫 | ✅ **已被 R24-A 删除**，改为 `formSource[p.Entity] != p` |
| `:440-443` `formSeen[p.Entity]` 去重 | ⚠️ **仍在**（R24-A 有意保留「一实体一组件」）⇒ **环 1 的实质（每实体一个组件）在 MAIN 依然成立** |

⇒ 结论：**R24-A 只闭合了环 1 的「edit-only 实体」分支，未闭合 5 环链**（本批 R24-C 测的 `paths.form` / 环 2/3/5 全部未动）。
⚠️ **且 §23.1 的「12 + 2 个断言失败」口径是 `b32821d`**：R24-A 落地后有新增断言（`TestFrontendFormComponentsConvergeWithPages` 也编码了命名/去重）⇒ **若 Q4 落地，该数字须重测**。

### 23.5 ✅ lead 独立复核 + 一处补录

| 项 | 结果 |
|---|---|
| 全仓 `business.ir.yaml` = **61** | ✅ 亲数一致 |
| `.jet:5` import 独立硬编码 | ✅ 亲验成立（见 §23.2 环 5） |
| `.jet:13-17` 路由字面量 | ✅ 亲验成立 |
| `emit.go` 静默覆盖 + `_ = created` | ✅ 亲验成立（见 §23.2 补记） |
| **⛔ 报告未内嵌探针源码** | 🔴 **已补录**：`reports/R24-C-appendix-probe-source.md`（变体 B 的完整 diff + 合成测试源码 + 复现命令）。**理由**：Q4 的成本数字全靠该探针，而它只在 `/tmp` ⇒ 一旦回收即**不可复现**。（R24-B 已内嵌，R24-C 未内嵌 ⇒ 两批口径不一致，已补齐） |

### 23.6 未解决项（agent 如实登记，lead 认同）

1. **未定「PS 页与 crud 页同 `(entity,kind,path)` 并存」的裁决规则**（报错 / 覆盖 / 显式标记）—— 属 Q4，**未构造 PS 输入**（PS 进不了 PageCap）。
2. **未设计「页 → (组件, import, 路由)」完整性闸门** —— 本批**只证缺陷、未装闸门**（按纪律：无闸门即不可宣称已覆盖）。
3. **端到端仍缺「PS→PageCap/Page 生成器」** ⇒ 与 §19.7 一致：**真实流水线无法复现第 3 条 form 页**。
4. **`Mode` 的全仓消费点未穷举**（本批只确认它不足以做页键）。
5. **变体 B 会让断言失败（12+2，口径 `b32821d`），未改任何断言** —— 其更新属**实现批**。

### 23.7 📌 由此得到**给 owner 的最终决策陈述**（替代 §20.4 的临时判断）

| 问题 | 现在可以给出的**带证据**的陈述 |
|---|---|
| **Q4 的成本** | 「改 `paths.form`」不是一个改动，而是**一条 5 环链**。**只动链首是纯破坏性**（实测：94 处悬空 import、0 收益）。整链落地的代价已量化：**组件 94→188、views 190→284、路由 path 集合不变、0 重复 import**，外加 **12+2 个断言需更新** |
| **Q1 的答案** | ✅ **`Path` 是页身份的唯一可用键**（两种独立手段互证）；`Mode` 只够做 create/edit 二值辅助 |
| **§19.7 的顺序结论** | ✅ **加强且被证实**：先建生成器不够 —— 必须**同时**动 5 环，否则只会造出**「静默缺失」**这一类新的不报错错误（本批已实测该形态） |
| **一个近在手边的护栏** | `WriteOnce` 已经把「是否新写文件」算出来了，却 `_ = created` 丢掉 ⇒ **重建「页 → (组件,import,路由)」完整性闸门的成本低于预期** |

---

## 24. 📋 R25 派发（2026-10-13 01:0x）：三批并行 —— S7a-2b 收尾 + S3b 欠账，**全部不受 owner 阻塞**

**基线（lead 亲测）**：`c729e08`，工作区干净（仅未跟踪 skill 自身）；`regress.sh build` ok ·
`go test ./...` **19 包 ok / 0 FAIL** · `conformance analytics.x6` PASS · `conformance presentation.x6` PASS。
**在途 agent**：`r25-agui` · `r25-neg` · `r25-migidx`（3 个，达实测并行上限；文件域互不重叠）。

### 24.1 🔴 派发前复验「待派发表」⇒ **第 4 次腐化：S6c 已交付**

| 原列项 | 核实结论（2026-10-13 01:0x） | 手段 |
|---|---|---|
| ~~**S6c（仅 RFC）**~~ | ✅ **已交付，划掉**。`docs/rfcs/RFC-0022-remaining-bir-concepts.md` + `reports/R22-s6c.md` 在位，提交 `7126d0f` | `ls docs/rfcs/` · `ls reports/ \| grep -i s6c` · `git log --oneline` |
| **S7a-2b** | 🟡 **拆分后部分完成**：切片1 `catalog.json` 已交付（`21903f8`，analytics.x6 T0 87→88，3 次注入全红）。余 4 项：**`cmd/agui-emit`**（目标3，`ls cmd/` 只有 `scc`/`sra-golden` ⇒ 真实）、**24 负例迁移**（目标6①，⚠️ **原证据「`analytics.x6/` 下无 `negative/` 目录」是无效证据 —— 该目录缺失本就是正确状态；有效判据是「24 个 `acceptance/*.yaml` 未迁移」，见 §25.6** ⇒ 真实）、`SKILL.md`（目标5，once 策略在 §19.7 owner 待裁列表 ⇒ **本轮不派**）、`WIRE-014` 翻 Active（结构化 `Rejection` → 诊断码，语义变更 ⇒ **本轮不派**） | `ls cmd/` · `ls conformance/extensions/analytics.x6/` · 读 `reports/R22-s7a2b-catalog.md` §5.2/§5.3 · 读 `reports/S7a-1.md` §6 |
| **S6b-B** | 🟡 仍阻塞在 owner（RFC-0007 `Status: draft`，任务书明令「写完停下等人审」） | 任务书头部 |
| **S7b** | 🟡 仍阻塞在 S7a-2b 完成后 | 任务书依赖行 |
| **gin `reset` inode** | 🟡 仍真实（`templates/gin.v2/target.v2.yaml:314-316`）；但 `conformance/targets.yaml:40-47` 声明 `scenarios: false` ⇒ gin T2 **一个场景都不跑**，修好也**无可测效果**；三条修法（重启服务/truncate/清表）需 target 层设计 ⇒ **维持待派，优先级降** | `sed -n '314,316p'` · 读 `targets.yaml:40-47` |
| **migration 关键词索引** | 🟡 **仍真实，且已具体化**（lead 双模板逐行对照）：v1 `templates/laravel/overlays/migration.php.jet:18` 发 `$table->index([列...]{{ if .Name }}, '{{ .Name }}'{{ end }})`；v2 `templates/laravel.v2/overlays/migration.php.jet:18` **只有列数组、无名**，且列源是否与「关键词搜索消费的列」同源未经证明 | 逐行读两份 `migration.php.jet` |
| ~~**i18n §3.2 悬空链接**~~ | ✅ **已修**（`2f3180a`，R23-B）⇒ 划掉 | `git log --oneline -- docs/patterns/i18n.md` |
| ~~**R19 残留注释一致性 2 处**~~ | ✅ **已修**（`e517f7c`）⇒ 划掉 | §6.5 #7/#8 |
| **v1 两模板同型缺陷** | 🟡 排期判断（§20.2 三条理由维持） | — |

⚠️ ⇒ **「待派发表腐化」第 4 次**（前 3 次：§2.1 的 `handler.go.jet:259`、§19.5 两项、§20.1 的 `crud-search` 幽灵项）。
**纪律再确认**：判据是仓库当前内容（含 `COVERAGE.md`/git log 这类「已登记说明」），⛔ 不是表内自述。

### 24.2 三批任务与文件域

| 批次 | 任务 | 文件域（可改 / 禁改） |
|---|---|---|
| **`r25-agui`** | S7a-2b 目标3：移植 `cmd/agui-emit`（⛔ 不得依赖 `internal/`，`go list -deps` 为证）+ `analytics.json` JSON Schema + 事件序列 golden 回归（任务书目标6第三句） | 可改：`cmd/agui-emit/**`（新）、schema 新文件、新测试。禁改：`internal/**`、`templates/**`、既有 golden、`PROGRESS.md` |
| **`r25-neg`** | S7a-2b 目标6①：sc-mini 24 个 acceptance 负例 → **`analytics.x6/manifest.yaml` 内联 `negative_patch`**（⚠️ **原写「新建 `negative/` 目录」是 lead 措辞错误，已由 agent 纠正，见 §25.6**），**逐个真实触发期望码**（码号按 `code-mapping.md` S2a 映射，⛔ 不凭相似度猜） | 可改：该扩展 `manifest.yaml` + 该扩展 `input/**`（按需新增夹具）+ 必要测试。禁改：`internal/**`、`cmd/**`、`templates/**`、**既有** `input/`+`expected/` 正例依赖、`PROGRESS.md` |
| **`r25-migidx`** | S3b 欠账：v2 migration 关键词索引补全。先取证（v1 索引列源 vs v2 现状是否同源），再对齐；索引名规则与 v1 一致；产物变化落 golden 逐条归因 | 可改：`internal/lower/**` 或 `internal/tir2/**`（按取证定，紧贴需求）、`templates/laravel.v2/overlays/migration.php.jet`、相关测试与 golden。禁改：`templates/laravel.v2` 其他文件、`cmd/**`、`conformance/**`、v1 模板、`PROGRESS.md` |

### 24.3 三批共同的硬约束（已写进各 prompt）

`scc-lowcost-regress` skill 优先 · `regress.sh:265` 硬编码 `--level all`（单跑基线须直调二进制）· 仓库根 `./scc` 陈旧（假红）· toybox shim 的 grep 静默返回空（否定性结论两段复审）· conformance 口径三要素 + 「N/M 通过」必写取样全集 · 断言必须塞垃圾变红 · 结论强度不超过证据强度 · 「采到了 ≠ 采对了」· ⛔ 不 `git add`/`commit`/`add -A`/`--amend`（留给 lead 代提）· 防无效循环三件套（停止条件 / SIGTERM 137 三条判据且⛔不反复重试 shell / lead 兜底）· 逃生门（遇 owner 决策或前提矛盾立即停止如实报告）。

### 24.4 ⏳ 本轮**不派**的事（全部有理由，⛔ 不是遗漏）

| 未派项 | 理由 |
|---|---|
| `SKILL.md` once 策略 | 在 §19.7 owner 待裁列表中；R22 批已给推荐（once，字段表不内联），**等 owner 一句话即可派** |
| `WIRE-014` 翻 Active | 结构化 `Rejection` → 诊断码是语义变更，且 S3c 明记「随 PS 接入启用」 |
| gin `reset` inode | 无可测效果 + 需 target 层设计（§24.1） |
| v1 两模板同型缺陷 | 排期判断（§20.2） |
| `entities.go` 不变量（§51.3） | 决策点②已裁决⇒依赖解除，但属**代码语义决策**，需专职小批 + lead 先框定问题 |
| 「页→(组件,import,路由)」完整性闸门（R24-C #2） | 与 Q4 结构强耦合（Q4 落地时模板改逐页枚举，闸门须同批重设计）⇒ **列为 Q4 实现批的必含项**，R24-C 的合成语料已备好 |
| Q1–Q4 本体 / PS→PageCap 生成器 | owner 未裁（§19.7 + §20.4 + §23.7 已备齐带证据的决策陈述） |

### 24.5 📋 下一轮建议

1. 收 R25 三批 → **逐项独立核实 agent claims**（尤其 `r25-agui` 的 deps 检查与 golden、`r25-neg` 的「24 = N+M+K」对账、`r25-migidx` 的 golden 归因）→ `git commit -m "…" -- <paths>` 代提。
2. S7a-2b 余项（`SKILL.md` + `WIRE-014`）待 owner 一句话后立小批；S7a 全清后 **S7b 解锁**。
3. 把 §23.7 三行带证据陈述 + §21.5 的「选 A 欠护栏债」汇总成给 owner 的裁决请求（Q1–Q4）。

---

## 25. 🔴 R25 **重派**（2026-10-13 01:3x）：首轮派发**零产物** —— 「派发记录已提交」≠「agent 已启动」

### 25.1 发现（新会话 lead 用**文件系统事实**核实）

§24 的派发记录已于 `768e630`（01:08）**提交**，但 21 分钟后（01:29）逐项核实 ⇒ **三批 agent 零产物**：

| 判据 | 期望（若 agent 跑过） | 实测 |
|---|---|---|
| `ls cmd/` | 出现 `agui-emit/` | 仅 `scc`/`sra-golden` |
| `ls conformance/extensions/analytics.x6/` | 出现 `negative/` | 仅 `expected/`+`input/`+`manifest.yaml` |
| `ls reports/ \| grep -i r25` | 出现 R25-* 报告 | **零命中**（最新是 00:28 的 R24-C） |
| `ls /tmp/ \| grep -E 'r25\|scc'` | 出现 r25-* 隔离副本 | 最新的 r2x 目录是 00:23 的 `r24c-*` |
| `git status --short` | 有 agent 半成品 | **干净**（仅未跟踪 skill 自身） |

⇒ **判定：首轮 agent 未落地执行**（非「跑得慢」，无任何中间痕迹）。

### 25.2 🔴 由此新增第六条纪律（本项目已撞 1 次）

**「lead 把派发计划写进文档并提交」不等于「agent 真的启动了」。**
⇒ 新会话接手时，⛔ **不得以文档里的「在途 agent」列表为完成判据**；
✅ 必须以 25.1 那张表的**四类文件系统事实**逐项验证（产物目录 · 报告 mtime · 隔离副本 · `git status`）。
⚠️ 该纪律与 §7（TaskList 不可作完成判据）**同源**，但对象不同：前者防「agent 虚报完成」，本条防「lead 虚报派发」。
**共性**：**唯一可信的判据是文件系统事实，不是任何进程/任务清单的自述。**

### 25.3 派发前复验（**第 5 次，全部成立**）

除 §24.1 已列各项外，本轮**新增一条取证**（lead 双模板逐行对照的加强版）：

| 项 | 结论 |
|---|---|
| `SC/cmd/agui-emit/main.go` | ✅ 存在，**5964 B** |
| `SC/examples/agent-analytics/acceptance/*.yaml` | ✅ **恰 24 个**（`wc -l` 亲数） |
| v2 `migration.php.jet:18` | ✅ 只有列数组、**无索引名** |
| ~~🔴 **新增**：v2 是否缺 `unique` 分支~~ | 🔴 **该项已被 `r25-migidx` 推翻 + `lead` 亲验，见 §25.8.3**。原写法「v1 `:15-19` 有 `unique`/`index` 两分支，v2 只有 index ⇒ 比原登记多一项缺口」**是错的**：v1 的 unique/命名分支**也是死分支**（v1 lowering 从不设 `tir.Index.Unique`/`Name`）。⇒ **模板文本差异 ≠ 功能缺口** |

### 25.4 重派（三批，文件域互不重叠）

批次代号与任务域**沿用 §24.2**，prompt 已按上面 §25.2 的新纪律与 §25.3 的新取证重写（并要求 agent 在报告中自证「已真实产出」的证据链）。

| 批次 | 任务 | 文件域 |
|---|---|---|
| `r25-agui` | 移植 `cmd/agui-emit` + `analytics.json` JSON Schema + 事件序列 golden | 可改 `cmd/agui-emit/**`、schema、新测试；禁改 `internal/**`/`templates/**`/既有 golden |
| `r25-neg` | 24 个 acceptance 负例 → **`analytics.x6/manifest.yaml` 内联 `negative_patch`**（⛔ **不建** `negative/` 目录，理由见 §25.6） | 可改该扩展 `manifest.yaml` + 该扩展 `input/**`（按需新增夹具）；禁改 `internal/**`/`cmd/**`/`templates/**`/**既有** `expected/**` |
| `r25-migidx` | S3b 欠账：v2 migration 索引对齐（**先取证四问**，不同源则停下） | 可改 `templates/laravel.v2/overlays/migration.php.jet`+（按取证）`internal/lower`/`internal/tir2`+golden；禁改 v1 模板 |

### 25.5 📌 下一轮首要动作

1. **先按 §25.1 的四类事实核实三批是否真实产出**（⛔ 不要因为「已写了派发记录」就默认在跑）。
2. 再逐项独立核实 agent claims（`r25-agui` 的 `go list -deps` 全文 · `r25-neg` 的「24 = N+M+K」对账 · `r25-migidx` 的 golden 逐条归因）→ `git commit -m "…" -- <paths>` 代提。
3. 若三批再次零产物 ⇒ **停止重试**，改为向 owner 报告「本环境下 subagent 派发不可用」，并给出 lead 亲自执行的降级方案。

### 25.6 ⚠️ `r25-neg` 开工 10 分钟内**推翻 lead 的 prompt**（成立，已采纳）——「诊断依据」被误读成「目标形态」

**agent 报的前提冲突**：我指定「负例目标目录 `conformance/extensions/analytics.x6/negative/`（新建）+ manifest 接线」，
agent 核查后指出**该目录在本仓没有消费点**，内联 `negative_patch` 才是唯一现行范式。

**lead 独立复验（三条命令，非转述）**：

| # | 命令 | 输出 |
|---|---|---|
| 1 | `ls -d conformance/extensions/*/negative` | **仅 `presentation.x6/negative`** ⇒ 全仓唯一，是遗留特例 |
| 2 | 读 `internal/conformance/negativepatch.go:132-135` | `extensionManifest{Extension, Tests}` ⇒ **只有两个键，无目录机制** |
| 3 | 逐扩展 `grep -c negative_patch` | analytics **26** · reporting 28 · actions 20 · service 16 · wire 1 · presentation 3 |

⇒ **`negative/` 目录没有任何 reader**（唯一读它的 `runPresentationNegativeCases` 走的是 presentation 专用**硬编码切片**，非 manifest 驱动）。
建该目录 = **造一个没有 runner 读的「死注册目录」**，正是 `runner.go:855` 注释警告的反模式。

🔴 **错误根源（lead 自省）**：§24.1 把「`analytics.x6/` 下无 `negative/` 目录」**当作「该工作未做」的证据**，
我在写 §24.2 与派发 prompt 时，把这个**诊断依据**误读成了**目标形态**。
⇒ **有效判据是「24 个 `acceptance/*.yaml` 未迁移」**；「目录不存在」本身**不构成**缺口证据（它缺失才是对的）。

📌 **由此新增第九条纪律（本项目已撞 1 次）**：
**「用来证明缺口存在的证据」与「修复后的目标形态」是两种东西，⛔ 不可互相转写。**
⇒ 派发 prompt 里凡出现「新建 X 目录 / 新增 Y 文件」这类**形态规定**，必须能回答：
**「谁读它？」**（给出消费点 `文件:行号`）。答不上来 ⇒ 该形态规定是我**臆造的**，应改为「按仓库既有范式落地，并把范式写在 prompt 里」。

✅ **agent 的表现是合格范式**：**推翻 + 反证 + 更强的可执行方案**（照 `negative_patch` 落地），
且在获得裁决前**已继续推进逐条映射**（⛔ 未空等，也⛔ 未擅自建目录）。
⚠️ 反过来看：**若 agent 照抄我的 prompt 建了那个目录，这次交付会是「看起来完成了」的负价值** —— 与 §22.5 同型（lead 的建议不能替代 agent 自检）。

**已在本文档就地修正**：§24.1（该行证据标注为无效）· §24.2（`r25-neg` 行改为 `negative_patch`）· §25.4（同）。
**要求 agent 把本次纠偏写入其报告**（否则下轮仍会传播同一错误）。

### 25.7 ✅ `r25-agui` 交付（01:38）+ 🔴 **新缺口：`analytics.json` 同名不同形**（待裁）

**交付物（8 项，全部留在工作区未提交）**：`cmd/agui-emit/{main.go(5964B),analytics.schema.json(7615B),emit_test.go(6387B)}` ·
`cmd/agui-emit/testdata/{contract.json,results.json,golden/*.ndjson×3}` ·
报告 `reports/R25-agui-emit.md`（24132 B，自包含）。

**lead 独立复核（非转述）**：

| 项 | 复核结果 |
|---|---|
| **验收硬项**：不依赖本仓 `internal/` | ✅ `go list -deps ./cmd/agui-emit \| /usr/bin/grep -cE '^github\.com/Alan/SoftwareCompiler/internal/'` ⇒ **0**；总 68 行；直接 import 仅 6 项**全 stdlib**（encoding/json, flag, fmt, os, sort, strings）。**判定成立** |
| `main.go` 与 sc-mini 源**逐字节相同** | ✅ 两处均 5964 B（agent 自报 diff 零差异） |
| golden 判别力 | ✅ agent 做了**两处真实注入**（污染 golden 一字节 / 源侧改事件名）均变红后复原，并另设 2 条常驻「自证会红」测试防真空闸门 |
| 未 add / 未 commit | ✅ `git status` 中 `cmd/agui-emit/` 与报告均为 `??` |

#### 🔴 新缺口：`analytics.json` 在本仓与 emitter 之间**同名不同形**

agent 按纪律 10 报的前提冲突，**lead 已亲验两条锚点**：

| 侧 | 形状 | 证据 |
|---|---|---|
| **本仓产出**（`scc analytics`，S7a-2a 已交付） | 顶层 `{app, spec_version, subject, dialects, queries, ...}` | `conformance/extensions/analytics.x6/expected/analytics.json:2-9` |
| **emitter 消费**（sc-mini 6-4 契约） | `queries[].{id,label,params,columns}`；`columns[].role` ∈ `dim`/`measure`；`bound` 由 `main.go:179` 的 `compactBound(v)` **自算** | `cmd/agui-emit/main.go:32-52,179` |

**实测后果（agent 报）**：本仓 `expected/analytics.json` 对该 schema **INVALID（73 error）**；把本仓产出喂给 emitter ⇒ **exit 0 但静默降级**（`role=dimension` 不被识别、`params` 丢 `layout/bound`）⇒ **又一处 fail-open 缝**（与 §4 已登记的「静默」同族）。

⇒ **已发取证指令**（⛔ 只取证、不改码）：要求输出三张表 ——
**表1 纯拼写差异**（可纯映射）/ **表2 信息缺失**（本仓**无该语义**）/ **表3 本仓有而 emitter 不用**，
并按「表2 是否为空」二选一裁决：
- 表 2 为空 ⇒ **(b) 纯适配**（改 emitter，属实现细节，**不需 owner 裁**）；
- 表 2 非空 ⇒ **(a) 契约变更**（改本仓产出契约 = 产品决策，**需 owner 裁**）。
⚠️ 「本仓缺某语义」是否定性结论 ⇒ 强制**两种独立手段**复验。
⛔ 取证期间**不许**为「看起来对齐」而改产出或 emitter（防「改 spec 让缺陷消失」）。

#### ⚠️ 本批**部分达成**项（agent 如实登记，lead 认同）

1. **任务书目标 6 第三句「事件序列 golden 迁入 T0」只做到一半**：本轮做成的是 **Go golden 测试**（T0 同层、target 无关），**未挂到 `conformance/extensions/analytics.x6`** —— 因 `conformance/**` 与 `internal/conformance/**` 均在**禁改域**。⇒ 属**部分达成**，⛔ 不得记为「已保护」；登记为**后续小批**（需扩 `analytics.x6` 或 `internal/conformance` 的授权）。
2. 测试**从「权威结果行 JSON」起比**，未覆盖上游 `dump_results.py→sqlite3→envelope` ⇒ 覆盖面窄于 sc-mini `run.sh`。
3. 未跑全量 conformance / `go test ./...`。
4. **报告未跑 T1/T2**。

#### 📌 环境观察（lead 记录，非缺陷）

`r25-agui` 报「`analytics.x6` conformance FAIL 是**他人在途**所致」⇒ ✅ **判断正确**：`git status` 显示 `internal/lower/fields.go` + **10 个 v2ir golden** 正被 `r25-migidx` 修改（属其正常取证后改动）。**不记到 `r25-agui` 批**。
⚠️ 但这**带来一个核实义务**：`r25-migidx` 的产物变化含 **10 个 `backend.ir.v2.yaml`**，收口时须**逐条归因**，⛔ 不得整体接受。

---

## 26. ✅ R25 收口（2026-10-13 01:5x）：三批全部交付并代提；**lead 的两条登记被 agent 推翻**

### 26.1 交付与提交（lead 逐项复核后分三批代提）

| commit | 批次 | 内容 | 规模 |
|---|---|---|---|
| **`ceed555`** | `r25-migidx` | `internal/lower/fields.go`(+14) + 11 个 golden（10 v2ir + 1 ps-narrow）+ 报告 | 12 files, +412 |
| **`d09de03`** | `r25-neg` | `analytics.x6/manifest.yaml`(+292，**纯新增 21 条 `negative_patch`**) + 报告 | 2 files, +597 |
| **`eec591b`** | `r25-agui` | `cmd/agui-emit/**`(8 文件) + 报告 | 9 files, +1466 |

⚠️ **报告文件是未跟踪态** ⇒ `git commit -- <path>` 报 `pathspec did not match`，**必须先 `git add`**（本轮 lead 踩过一次，记入工具陷阱）。

### 26.2 ✅ lead 独立复核（**全部为亲跑，非转述**）

| # | 复核项 | 结果 |
|---|---|---|
| 1 | **迁移索引等价（最强证据）** | lead 亲编译 `examples/crm` 的 v1 vs v2（laravel），`diff -rq` 迁移目录 ⇒ **SAME**；两侧索引行同为 `index(['name'])`×2 + `index(['status'])` |
| 2 | `r25-neg` 的 T0 数字 | lead 亲 build 二进制 + **单跑 `--extension analytics.x6`（不带 `--level`）** ⇒ **T0 109 passed, 0 skipped** —— 与 agent 自报**逐数一致**（基线 88 + 21） |
| 3 | `r25-agui` 验收硬项 | `go list -deps ./cmd/agui-emit \| grep -cE '^github\.com/Alan/SoftwareCompiler/internal/'` ⇒ **0**；直接 import 仅 6 项全 stdlib |
| 4 | **叠加态**（三批改动首次合并）关键包测试 | `go test ./cmd/... ./internal/lower/... ./internal/conformance/... ./internal/compile/... ./internal/analytics/...` ⇒ **全 ok**（含 `cmd/agui-emit` 3.09s） |
| 5 | 裸聚合 conformance | T0 **50** passed —— 与既有基线一致 ⇒ **新增 21 条负例只进 `analytics.x6` 口径，未污染其它口径** |
| 6 | 改动性质 | `manifest.yaml` **+292/−0**、`fields.go` **+14/−0**、golden 全为插入 ⇒ **无删除行**，未破坏既有 26 条负例 |
| 7 | 工作区对账 | 提交后仅剩 `.workbuddy/skills/scc-lowcost-regress.zip`（已定性：分发包不入库）⇒ **无未定性文件** |

### 26.3 🔴 lead 的两条登记被 agent 推翻（均成立，已就地修正）

| # | lead 原登记 | agent 推翻结论 + lead 亲验 | 性质 |
|---|---|---|---|
| 1 | §25.3「v2 **连 unique 分支也没有** ⇒ 比原登记多一项缺口」 | ❌ **错**。v1 `pass/lower.go:361` = `tir.Index{Columns: [...]}` —— **只设 Columns，从不设 `Unique`/`Name`**；v1 真实产物 `output/` 也确认**无命名索引、无 unique**（`baselines/*handwritten*` 里的 `$table->unique` 是**手写 baseline**，不是编译器产物）⇒ **v1 的 unique/命名分支是死分支** | **模板文本差异 ≠ 功能缺口** |
| 2 | §24.1「v2 模板**只有列数组、无名**」 | ⚠️ **表述失准**。真缺口深一层：**`tir2.Entity.Indexes` 全仓 Go 代码从无生产者**（`internal/lower/fields.go:81` 是本次**新增**的唯一生产者）⇒ v2 迁移**一行索引都不输出**，不是「输出但丢名字」 | **从模板文本推断的缺口 ≠ 数据层缺口** |
| 3 | lead 在给 `r25-agui` 的信里写「`bound` 由 emitter **自算**」 | ❌ **错**。`main.go:178` 实为 `if v, ok := p["bound"]; ok { item["bound"] = compactBound(v) }` ⇒ **从 JSON 读**，`compactBound` 只做规范化。lead 当时只 grep 到 `:179` 的赋值行、漏看 `:178` 的条件行 | **「采到了 ≠ 采对了」第 N 次** |

⇒ **共性**：三条**全部**是 lead **用单一手段/局部文本**下结论。⚠️ 其中 #1 被 lead 写进了 §25.3 与派发 prompt，agent 仍**正确查证并否证**（合格范式：推翻 + 反证 + 更强结论）。

### 26.4 🔴 `r25-agui` 取证的结论：需 **owner 裁决**（新缺口升级）

`analytics.json` 在本仓产出与 emitter 消费之间**同名不同形**，且**不可适配**必须改一端：

| 层 | 缺什么 | 决定性证据（agent 实测，lead 已复核 `main.go:178` 与 `sqlgen.go:357`） |
|---|---|---|
| **表 1** 命名/结构差异 | `dim` vs `dimension`、顶层 `queries` 层、`SQLParam` 结构 | 可由 **emitter 单方适配** |
| **表 2** 🔴 **语义缺失** | 报告 §6 表：本仓 `params[]` = `{name,kind,window,value?}`；sc-mini = `{name,kind,layout,bound{anchor,years?,months?,days?}}` ⇒ **无 `layout`、无 `bound`**。<br>✅ **lead 亲验其中一半**：`internal/analytics/sqlgen.go:355-362` 的 `windowPredicates` 把逐边信息**只写进 SQL**（`col >= from AND col < to`），注释**逐字**写明「What the manifest records is **WHICH window** the bound is」⇒ **`bound` 确只有「哪个窗口」粒度、无逐边 `from`/`to`**。<br>⚠️ **`layout` 的「零产出」仅由报告 §6 表支撑，lead 未独立取证** —— 待裁前如需强证据须补 | ⛔ **不可由 emitter 适配** —— 本仓 `analytics.json` 不含该语义 |
| **表 3** 本仓有而 emitter 不用 | `spec_version/subject/dialects/catalog/rejected` | 不影响裁决 |

🔴 **实测后果**：把本仓 manifest 喂给 emitter ⇒ **exit 0 且静默降级**（缺的 key 跳过、`dimension` 不匹配 ⇒ 降级为原样输出）—— **又一处 fail-open 缝**，且**不报错**（与本项目最贵的失败形态同族）。

**三条候选（需 owner 选一）**：
- **(a) 改本仓产出**：`sqlgen.go` 补 `layout` + 逐边 `bound`（`SQLParam` 加结构字段，`windowPredicates` 把逐边信息写进 param）⇒ 改的是**分析轨产出契约**；
- **(b) 改写 emitter**：语义变更（需批准），且**做不到 100% 等价** —— 逐边 bound 与 layout**在本仓产出里不存在**，只能降级；
- **(c) 加适配器**：新增一层，仍**补不出**不存在的语义 ⇒ 无法绕过 (a)。

⇒ **lead 判断**：**(a) 是唯一能真正对齐的路径**；但它是**产品契约变更**（决定 AG-UI 事件能否正确表达窗口参数），**⛔ 不由 lead 自裁**，已升级 owner（见 §26.6）。

### 26.4bis 🔴 lead 补充取证（2026-10-13 02:5x）：表 2 **大幅收缩**，(c) **升格为可行**

§26.4 与报告 §10.4 的「表 2 非空 ⇒ 不可适配」结论，**经 lead 亲自复核两侧实现后被推翻**。真正的问题不是「本仓缺语义」，而是「**目标优先级冲突**」。

| # | 报告 §10.2 原判 | lead 复核结论 | 证据（两侧对照，均为 lead 亲读） |
|---|---|---|---|
| 2.2 | 逐边 `bound`「需一条 manifest **未声明**的约定」 | ❌ **推翻：不是约定，是纯函数** | 本仓 `internal/lower/reporting.go:115-148` `reportingWindowBounds` 与 sc-mini `internal/pass/lower_backend.go:938-969` `windowBounds` **逐分支同构**（rolling / day / week / month / year / all / offset 双边位移；连「月不是 30 天，不可折成日数」的理由注释都同源）；类型 `tir2.Bound{Anchor,Years,Months,Days}` 本仓**已存在** |
| 2.3 | 单标量 `offset` vs 三轴「需书面映射」 | ❌ **推翻：两窗口模型同构** | 本仓 `period` 闭集 `day\|week\|month\|year\|all`（`internal/pattern/reporting.go:119`）与 sc-mini anchor 闭集（`internal/tir/backend.go:404-421`）**逐一对应**；`all` 双方都用**空 Bound** 表达（`reporting.go:133` ↔ `lower_backend.go:956`）；三轴增量由 `shiftBound(period, offset)` 算出，本仓已有同一份 |
| 2.1 | `layout`「全仓零产出、**刻意不记**」 | ⚠️ **半推翻：可由 `kind` 推导** | sc-mini `paramLayout(kind)`（`internal/pass/analytics.go:397-402`）= `datetime ? LayoutDateTime : LayoutDate`；本仓窗口参数的 `kind` **恒为 `"date"`**（唯一生产点 `internal/analytics/sqlgen.go:361-362`）⇒ `layout` **恒为 `"2006-01-02"`**，是**常量**而非缺失 |
| 2.4 | 列 `label` 可推导 | ✅ 一致（本仓无需改） | sc-mini 侧列 label 恒等于 name |
| §10.3 | `rows` vs `keys` 曾列为「表示差异」 | ✅ **可无损映射** | sc-mini `rows[]` 只取 **`dims[0]`** 的 enum/boolean 闭集、且 `Label := Key`（`internal/pass/analytics.go:405-436` `dimensionRowsForDim`/`closedSetRows`）；本仓列级 `keys` 是其**超集** ⇒ 取首维即可 |

⇒ **连带推翻两句话**：「**(a) 是唯一能真正对齐的路径**」与「**(c) 适配器补不出不存在的语义**」。**(c) 现证明是纯函数转换，无损，且不牺牲任何既有目标** —— 它只需 ① `role` 改名 ② 调本仓**既有的** `reportingWindowBounds` 算 `bound` ③ `kind` → `layout` 常量 ④ 首维 `keys` → `rows`。

🔴 **因此 N1 的真正内容应改写为「目标优先级」**（三条路线，代价互斥）：

| 路线 | 做法 | 牺牲什么 |
|---|---|---|
| **(A) 产出迁就消费者** | analytics 轨复用 `reportingWindowBounds` 并把结果写进 `params[].bound`，同时改 role/rows/顶层键 | 本仓 analytics 契约整体改为 sc-mini 命名；`analytics.x6` 既有 expected golden 与 `internal/conformance/analytics_artifacts.go:111` 的产物比较**全部需重生成**；本仓独有语义（`rejected_fields`/`catalog.json`/`subject`）在 sc-mini 契约里**无处安放**（表 3） |
| **(B) 消费者迁就产出** | 只改 emitter 读取层 | **破坏 `tasks/S7a-analytics-compile.md` 的「逐字节移植」验收项**（r25-agui 的硬项是 `diff` 零差异） |
| **(C) 中间适配器** | emitter 前做一层纯转换（复用 `reportingWindowBounds`） | **不牺牲任何既有目标**；代价是**多一层** + 需定住处（`cmd/` vs `scripts/`）；emitter 仍是逐字节移植 |

⚠️ **(a)「能否彻底解决」的三条硬约束**（与选哪条路线无关，必须另行满足）：

1. 🔴 **端到端从未跑过** —— 唯一能称「彻底」的判据是 `本仓 compile → analytics.json → agui-emit → 事件序列` 与 sc-mini 权威**事件 golden**（`/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/events/`）逐字节一致。现有 golden 测试是**从手工 fixture 起的**（`r25-agui` 自陈），**没走本仓编译器** ⇒ **形状对齐 ≠ 事件正确**。
2. 🔴 **「运行时谁算 from/to」在本仓是空白** —— 本仓 `windowPredicates` 只发 `:from`/`:to` 占位符 + `Window` 指针（`internal/analytics/sqlgen.go:355-363`），**全仓无运行时消费点**把 `window` 求值成具体日期（唯一同类计算在 `internal/lower/reporting.go`，服务于 reporting 轨而非 analytics 轨）。⇒ 属既有「**零消费**」族；(A)/(B)/(C) 都必须回答它。
3. ⚠️ `layout` 推导依赖 sc-mini 的 `datetime` 分支；本仓**无 datetime 窗口参数** ⇒ 映射**当前是全函数**，但日后若新增 datetime 参数，须**同时**补 layout（登记为迁移义务）。


### 26.5 ⚠️ 本批**部分达成**项（如实登记，⛔ 不得记为「已保护」）

| # | 项 | 状态 |
|---|---|---|
| 1 | 任务书目标 6 第三句「事件序列 golden 迁入 T0」 | 🟡 **只做到一半**：已做成 **Go golden 测试**（T0 同层、target 无关），**未挂到 `conformance/extensions/analytics.x6`**（该目录及 `internal/conformance/**` 在禁改域）⇒ 登记为**后续小批** |
| 2 | `r25-migidx` 跨 target 副作用 | ⚠️ **已登记**：lowering 被 `laravel.v2`/`laravel-cap.v2`/`gin.v2` **共用** ⇒ cap v2 迁移也开始输出索引（agent 已验 `examples/crm --backend laravel-cap` 三表与 v1 cap **SAME**）；**gin v2 无 golden ⇒ 无 golden 变化、亦无闸门** ⇒ 须在报告中留痕 |
| 3 | 🔴 **3 条 K 的真实身份**（报告 §1/§5#1 原文，lead 已核） | 🟡 `pres-040-bad-order` → **PRES-040**（码已 `StatusReserved`，本仓**无 raiser**；要接活须在 `internal/analytics` 落地 order/limit 校验 ⇒ **本批禁区**）；`pres-wire-001-sensitive` + `pres-wire-001-write-only` → **WIRE-014**（`StatusReserved`；S7a-1 把授权拒绝做成**结构化 `Rejection`** 而非诊断码）<br>⚠️ **与 §24.4「WIRE-014 翻 Active 未派」直接联动** —— `codes.go:297-303` 明写「S7a-2 把它翻 Active」，**是 owner 裁决的语义变更** ⇒ 3 条 K **不是本批能解**，随 WIRE-014 一并待裁。✅ **无静默**（未加条目，xfail 提示可见） |
| 4 | 🔴 **21 条 N 中的 5 条并非逐字复现源违例**（报告 §4，**须防被误读为 1:1**） | 🟡 3 条**同码换违例**：`pres-033-bad-name`（本仓 id 校验只查**重复**、无正则 ⇒ 改用撞名臂）· `pres-036-bad-agg`（`median` 已进闭集成合法值 ⇒ 改用 `median_distinct`）· `pres-039-bad-date-field`（本仓**不可声明任何 date/datetime 字段**，`bir/validate.go:14` 的 `allowedFieldTypes` 无此二型 ⇒ 改用 integer 字段）。另 2 条非码级：`pres-061-bad-correlate` 换实体（源 `Deal` → 本仓 `Visit`）；bucket 三条**共生 PRES-044**（断言自己的码，共生不影响） |
| 5 | T1/T2 层 | ⛔ 三批均**未跑**（`composer install`/`npm build`）；`r25-neg` 用 T0 等效断言替代（未新增 T1） |
| 6 | 基线取材（`r25-neg` 自陈，lead **已补上**） | ⚠️ 报告 §5#3 如实登记「批前 **88** 是在**被染红的主树**上测得、批后 **109** 在主树」⇒ 两次测量**非同一挂载点**。**lead 已亲手闭合此缺口**：在**整洁主树**上重新 build + 单跑 ⇒ **T0 109**（§26.2 #2） |

🔴 **lead 自省（本轮第 4 条错误，性质最严重）**：本表初稿中我曾写入
「4 条迁移夹具（spec-presentation / observability / pres-x6 / security）无 `business.ir.yaml` ⇒ 无对象」，
以及「3 条 K = `pres-052/054/056`」—— **两条在 `r25-neg` 报告中均无对应表述，是 lead 凭印象臆造的**。
还有**第三条**：§26.4 初稿写「`sqlgen.go:357` 注释**明确** `layout` 是 presentation 的业务」——
**该引用在 `R25-agui-emit.md` 中不存在**（报告 §6 只给五维对照表）。lead 把「**自己亲验过的** window 注释」
与「**未取证的** layout 结论」**拼成了一条看起来有两重证据的句子**。
⇒ **已删除 / 已按报告原文更正**。教训：**写「agent 报告了 X」之前必须回到报告文件核对原文**；
这与 §26.3 的三条同源（用单一手段/局部印象下结论），但更危险 —— 前三条是**误读证据**，本条是**凭空生成证据**。
⇒ 新增纪律：**lead 在文档里转述 agent 结论时，必须能指出该结论在报告中的章节号**（无法指出 ⇒ ⛔ 不得写入）。

### 26.6 📌 给 owner 的裁决请求（本轮新增 1 项，累计）

| # | 决策项 | 备齐的带证据陈述 | 阻塞什么 |
|---|---|---|---|
| **N1（本轮新增，**内容已改写**）** | ⚠️ **要裁的是「目标优先级」，不是「谁缺字段」**（见 §26.4bis）：**(A)** 产出迁就 sc-mini 契约 · **(B)** emitter 不再逐字节 · **(C)** 适配器（**现证明无损可行，lead 倾向此路**） | 主证据：`reports/R25-agui-emit.md` §6 + §10.1–10.4；**补充取证 §26.4bis**（两侧 `windowBounds` **逐分支同构** = `internal/lower/reporting.go:115-148` ↔ sc-mini `lower_backend.go:938-969`；`layout`、`rows` 均可推导） | **S7a-2b 的真正收口**；选定路线后须**同批**补端到端事件 golden 回归（§26.4bis 约束 1）与运行时求值点（约束 2） |
| Q1–Q4 | 页身份/CapIR 挂载/`paths.form` 五环链 | §23.7 三行带证据陈述 + §21.5 | 前端多 form 页 |
| — | `SKILL.md` once 策略 | §24.1 + R22 批推荐（once，字段表不内联） | S7a-2b 最后一小项 |
| — | `WIRE-014` 翻 Active | 语义变更，S3c 记「随 PS 接入启用」 | — |

### 26.7 工具陷阱（本轮新增 3 条）

1. **`git commit -- <path>` 不能提交未跟踪文件** ⇒ 报 `pathspec did not match any file(s) known to git`；**须先 `git add`**。本轮 lead 踩 1 次。
2. **`cat -A` 在本机 BSD `cat` 不可用**（`illegal option -- A`）⇒ 想看行尾/不可见字符需换手段。
3. 🔴 **Edit/Write 工具在本仓会触发 markdown 格式化器**：实测一次「2 行替换」被落成**整文件重排**（表格列宽对齐 + 行尾空白归一 + 补空行，`74 行` diff）⇒ 违反「改动面紧贴需求」，且会掩盖真实改动。
   **判据**：提交前必看 `git diff --numstat`；若插入/删除行数**远大于**自己改的行数 ⇒ 已污染。
   **处置**：`git reset HEAD~1 && git checkout -- <file>` 回退，改用 **python 精确字符串替换**（`count()==1` 断言 + `replace`）落改动——本机实测该路径**不触发**格式化。

### 26.8 下一轮建议（按优先级）

1. **把改写的 N1 发 owner**：要裁的是**目标优先级**（§26.4bis 三路线），**不是**「谁缺字段」。lead 倾向 **(C)**（唯一不牺牲既有目标的路线），但须先定适配器住处与回答「运行时谁算 `from/to`」（§26.4bis 约束 2）。
2. 若 N1 选 (a)：立**小批**改 `internal/analytics/sqlgen.go`（`SQLParam` 加逐边 + layout），**同批**把 emitter 挂到 `analytics.x6`（§26.5 #1），并补 `gin.v2` 的 migration golden 闸门（§26.5 #2）。
3. 3 条 K（真实身份 `PRES-040` ×1 + `WIRE-014` ×2，见 §26.5 #3）与 §24.4「WIRE-014 翻 Active」**联动待裁**；另须注意 21 条 N 里有 **5 条是同码换违例**（§26.5 #4），⛔ 不得被读成 1:1 迁移。
4. S7a-2b 仅剩 `SKILL.md`（等 owner 一句话）⇒ 清完即 **S7b 解锁**。


## 27. 🔴 owner 裁决：N1 走路线 (A)「产出迁就消费者」（2026-10-13 03:0x）

### 27.1 裁决内容

owner 明确：**(A) 产出迁就消费者**；并附加前提「reporting 轨的实现可能不够灵活强大，需要把 sc-mini 的引入进来」。

### 27.2 lead 对前提的取证（**前提一半不成立，但指向了正确的问题**）

| owner 前提 | 取证结果 | 证据 |
|---|---|---|
| reporting 轨窗口实现「不够灵活强大」 | ❌ **不成立**：两侧**逐行同构**，`shiftBound` **逐字符相同** | 本仓 `internal/lower/reporting.go:115-166` ↔ sc-mini `internal/pass/lower_backend.go:938-993`；`shiftBound` 分支体（`Days += offset` / `Days += 7*offset` / `Months += offset` / `Years += offset`）两边一致 |
| 需要把 sc-mini 的引入进来 | ✅ **成立，但落点在产出层而非窗口函数**：本仓 `analytics.json` 是 sc-mini 契约的**真子集** | 见 §27.3 |

⇒ **两项结论**：① 窗口求值**不引入** sc-mini 的版本（产物会完全相同）；但按 owner 指示，算法应在 **analytics 轨内自持**，⛔ **不跨轨 import reporting 的类型/函数**（`tir2.Bound` + `reportingWindowBounds` 属 reporting 词汇，analytics 现有 `WindowIR`——跨轨耦合正是本仓架构原则要避免的）。② 真正要「引入」的是 **sc-mini analytics 轨的产出能力**（§27.3 缺口）。

### 27.3 权威目标形态（sc-mini 实际产出物，非文档转述）

来源：`/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/analytics.json`（27 查询，实测键频次）：

| 层 | 键（出现次数） |
|---|---|
| 顶层 | **仅 `queries`**（无 `app`/`spec_version`/`subject`/`dialects`/`rejected_fields`） |
| query | `id`27 · `label`27 · **`file`27** · **`date_column`27** · `columns`27 · `params`25 · `limit`20 · `order`16（**数组 `[{name,desc}]`**）· **`rows`9** · `generated`1 · `compare_of`1 |
| column | `name`43 · **`role`43（`dim`\|`measure`）** · **`label`43** · `agg`28 · `bucket`1 · `per`2 · `link_days`1 · `duration`3 |
| param | `name`50 · `kind`50 · **`layout`50** · **`bound`50**（`{anchor, years?/months?/days?}`，零值省略；实测 `from={anchor:month,months:-1}` / `to={anchor:month}` = `windowBounds`+`shiftBound` 的产物） |
| row | `key`25 · `label`25（`label == key`，`pass/analytics.go:424-436`） |

### 27.4 本仓缺口分类（**决定批次划分**）

| # | 目标字段 | 本仓现状 | 类别 |
|---|---|---|---|
| 1 | query `date_column` | **有数据不发射**：`QueryIR.DateField`（`analytics/compile.go:44`，默认 `created_at`） | 形态 |
| 2 | column `label` | 无列级 label；sc-mini 侧恒等于 `name`（43/43） | 形态（可推导） |
| 3 | column `bucket` | **有数据不发射**：`DimensionIR.Bucket`（`compile.go:~58`） | 形态 |
| 4 | column `role` | `dimension` → 需 `dim` | 形态 |
| 5 | query `file` | 本仓是 `files`(**map** dialect→path) → 需单值 `sql/<id>.sql` | 形态 |
| 6 | query `order` | 本仓**字符串** → 需数组 | 形态 |
| 7 | query `rows` | 本仓是**列级 `keys`** → 需 query 级 `rows[{key,label}]`（取 `dims[0]`） | 形态 |
| 8 | param `layout`+`bound` | 本仓 `window`（单边、共享）→ 需逐边 `bound`（求值算法两侧同构，可自持实现） | 形态 |
| 9 | 顶层 `{queries}` only | 本仓多 5 个独有键 | ⚠️ **有意超集**，见 §27.5 |
| 10 | column `per`/`link_days`/`duration` | ⚠️ **待取证**：本仓是否有对应语义来源 | **能力待判** |
| 11 | query `generated`/`compare_of` | ⚠️ **待取证**：本仓 `CompareIR`（`compile.go:47`）存在但清单不表达 | **能力待判** |
| 12 | 27 查询 vs 本仓语料查询数 | 本仓语料 = `conformance/extensions/analytics.x6/input/{business.ir.yaml,analysis.yaml}`，与 sc-mini `examples/agent-analytics/` **非同一语料** | ⚠️ 端到端判据的前提 |

### 27.5 ⚠️ 顶层独有字段的处理（**不由 agent 自裁**）

严格按契约，顶层应为 `{queries:[...]}`。但本仓 5 个独有键里 **`rejected_fields` 是授权拒绝留痕**（属既有「重要语义」，见 §9）。⇒ **本批不删**，作为**有意超集**登记；schema 校验的剩余 error 须**逐条归因**（「有意超集」vs「能力缺口」），⛔ **不得为凑 schema 通过而删除语义字段、也不得放宽 schema**（那是「改断言掩盖缺陷」）。

### 27.6 派发（2 批，文件域不重叠）

| 批次 | 任务 | 文件域 |
|---|---|---|
| **`r26-shape`** | 形态改造：补齐 §27.4 的 1–8 项，使本仓产出可被 `cmd/agui-emit` 正确消费；重生成 `analytics.x6` expected | 可改 `internal/analytics/**` + 该扩展 `expected/`；⛔ 禁改 `cmd/**`、`templates/**`、schema、`internal/lower/**` |
| **`r26-cap`** | **纯取证**：判定 §27.4 的 10–12 项属「形态缺口」还是「能力缺口」，给出本仓语义来源 `文件:行号` 或「需 port sc-mini 的哪一段」 | ⛔ **只写报告**，不动任何代码 |

**延后**（依赖 `r26-shape`）：`r26-e2e` = 端到端闸门（`本仓 compile → analytics.json → agui-emit → 事件序列`，与 sc-mini 权威 events 比对）+ 把 emitter 挂进 T0。

### 27.7 判据（⛔ 不得用「schema 通过」代替）

1. **主判据**：改造后本仓产出的 `analytics.json` 喂给 `cmd/agui-emit`，其输出与「同一份数据用 sc-mini 契约产出喂同一 emitter」**语义一致**；`role` 不再是 `dimension`、`params` 不再丢 `layout`/`bound`。
2. schema 的 error 数（现 **73**）必须给出**改造后的数与逐条归因**。
3. 闸门活性：所有新增断言须**塞垃圾验证会变红**。
4. 凡「N/M 通过」须写**取样全集**；conformance 须写**口径三要素**。


## 28. r26-cap 取证收口（2026-10-13 03:1x）：能力缺口**在本仓当前不可达**；端到端判据已找到可达形式

报告：`reports/R26-analytics-capability.md`（纯取证，未动代码）。**lead 已独立核实其载荷最重的一条**。

### 28.1 三问结论（lead 复验后采信）

| 项 | sc-mini 侧 | 本仓 | 判定 |
|---|---|---|---|
| column `per` | `Measure.Per` | 语言与 IR **都在**：`analytics/types.go:240`、`compile.go:125/324`，校验码 **PRES-064 Active**（`codes.go:286`）；**但 lowering 拒发**：`analytics/sqlgen.go:249-255` 对 `m.Per!=""` 直接 `return error`（注释「S7a-2 pending」） | **能力缺口（lowering 半成品）** |
| column `link_days` | `ExistRequire.LinkDays` | 同上：`types.go:107/113-116`、`compile.go:107/501-503`，**PRES-065 Active**；**lowering 拒发** `sqlgen.go:261-267` | **能力缺口（lowering 半成品）** |
| column `duration` | `SelectCol.Duration` | 语言层**表达不了**：`types.go:236-242` 的 `Measure` 无该字段；`duration` 全仓只出现在两枚 **Reserved** 码（`codes.go:288/289`） | **能力缺口（全缺）** |
| query `generated`/`compare_of` | 环比孪生 | `CompareIR` 只承载 kind（`compile.go:48/139-142`）；**不产出孪生**（`compile.go:227` 每条声明只 append 一个）；`_prev` 仅见于 `validate.go:582` 的**假设性**校验 | **能力缺口（不产出）** |

⚠️ 报告已区分「**语料不出现**」与「**语言表达不了**」——只有 `duration` 属后者（④.3 双手段复验）。

### 28.2 🔴 lead 独立核实：能力缺口为何**当前不可达**

- **BIR 无 temporal 类型**：`internal/bir/validate.go:14-27` 的 `allowedFieldTypes` = `string/enum/reference/integer/boolean/principal/decimal/money/quantity/address` —— **无 `date`/`datetime`**。⇒ 本仓**无法声明任何日期字段**；窗口只能锚在托管时间戳（`pattern/reporting.go:125` `created_at`/`updated_at`）。
- 本仓语料**自己写明了这件事**：`conformance/extensions/analytics.x6/input/analysis.yaml:7-9` 注释「No query declares date_field or a bucket dimension: BIR 0.3 has no …; those shapes are unreachable from a real BIR」。
- ⚠️ 连带发现：`pattern/reporting.go:115` 定义 `temporalFieldTypes = {date, datetime}` —— **判据测试的是 BIR 永远声明不出的类型** ⇒ 该分支在本仓**不可达**。
  - 🔴 **本行与上一行均已于 2026-10-13 20:3x 实测过期**（订正见 **§50.2**）：`T-B`(`9f2a6fe`) 落地 BIR 0.5 后，`internal/bir/validate.go:30-31` 已有 `"date": true, "datetime": true` ⇒ `:2210` 的「BIR 无 temporal 类型」与 `:2212` 的「不可达」**均不再成立**；且该分支的时态正臂**已被单测执行**（`internal/pattern/reporting_test.go:26`/`:58`/`:68`）。⛔ 保留原文以追溯历史判断，**以 §50.2 为准**。

### 28.3 裁决（lead，非 owner 级）

**§27.4 的第 10/11 项：登记为「暂不派」**，理由三条：
1. 本仓语料**不触发**这些形态（5 条查询无 per/link/compare/duration 声明）；
2. 即使派发也**无法验证**——没有可达的语料能触发（要触发须先有 BIR temporal 类型系统）；
3. 该前置（BIR temporal 类型）是**横跨 BIR/pattern/lowering 的新语义**，属 owner 级 ⇒ **另立 N2 待裁**（见 §28.5），⛔ 不塞进本批。

### 28.4 🔴 端到端判据：已找到**可达的强形式**（替代「逐字节一致」）

**「逐字节一致」确认不可达**（lead 复验）：两侧**不是同一应用** —— 本仓 5 查询 `visits_by_status`/`scoped_total`/`visits_by_customer_level`/`visits_by_priority`/`customer_stats` vs sc-mini 27 查询 `visits_by_state`/`visits_total`/…，**仅 1 个 id 重合**；实体 2 vs 4；BIR 0.2 vs 0.1。

✅ **可达的替代判据（lead 新取证）**：sc-mini 的验收 stub **断言是查询无关的**——
- `agui_stub.sh:91`：`params` 里必须存在 `name == "from"` 且**含 `bound`**；
- `agui_stub.sh:110-117`：⚠️ **lead 于 03:3x 自纠**（见 §30.2）——该段 `has_dim` 断言**只存在于 `if mode == "--scalar":` 分支内**，内容是「**标量流不得含 dim 列**」；**不存在**「有 dim 列的流必须含 role==dim」。该意向的正主是**消费者契约** `cmd/agui-emit/analytics.schema.json:127`（`enum ["dim","measure"]`）；
- `agui_stub.sh:127`：`sys.exit(1 if failed else 0)`。

⇒ **可用「消费者自己的验收断言」验收本仓产出**（强于「结构合法」）。且它**天然把改造前的 fail-open 变红**：改造前 `role="dimension"` ⇒ `:110` 失败、`params` 无 `bound` ⇒ `:91` 失败。**这正是把静默降级转成红色闸门。**

**`r26-e2e` 规格（延后，依赖 `r26-shape`）**：`本仓 compile 语料 → 新形态 analytics.json + 结果行 → cmd/agui-emit → NDJSON` ⇒ 用 `agui_stub.sh` 的三条断言验收；**必须先证明改造前的产出在这三条断言下变红**（即闸门接活），再证明改造后转绿。

### 28.5 📌 新增待裁项 N2（登记，不阻塞本批）

| # | 决策项 | 证据 | 阻塞什么 |
|---|---|---|---|
| **N2** | **是否为 BIR 引入 temporal 类型（date/datetime）** | `internal/bir/validate.go:14-27` 无该类型；语料自注 `analysis.yaml:7-9`；连带 `pattern/reporting.go:115` 的 `temporalFieldTypes` 分支不可达；sc-mini 的 compare/link/duration/bucket **大多锚在日期字段上** | 「分析轨能力对齐」的**总前置**；不裁则 `per`/`link_days`/`compare`/`duration`/bucket 维度**全部不可达**（§27.4 #10/#11 无从验证） |

⚠️ 另一条独立缺陷（登记，属 S7a-2 欠账）：**PRES-064/PRES-065 是 `StatusActive`，语言也接受 `per`/`link`，但 lowering 直接 `return error`** ⇒ 使用者声明后拿到的是**内部错误**而非可读诊断。与「零消费」同族（声明可用、实际不可用）。


## 29. r26-shape 收口（2026-10-13 03:2x）：形态 1–8 全落地，**lead 逐项复现**

提交 **`55978a7`**（5 文件 +858/−71）：`internal/analytics/sqlgen.go`(+164/−24) · **新增 `internal/analytics/window.go`**(133) · `sqlgen_test.go`(+101/−12) · `expected/analytics.json`(+102/−35) · 报告 358 行。

### 29.1 lead 亲验（非转述）

| 复现项 | agent 自报 | lead 实测 | 手段 |
|---|---|---|---|
| 形态 8/8 | 全落地 | ✅ `role` = **dim×3 / measure×6**；param 键 `layout`10+`bound`10；`rows`3 条；`order` 为数组；`file`+`files` 并存；`date_column`×5；列级 `label`×9 | python 直接读产出 golden |
| 跨轨依赖 | 「不 import lower」 | ✅ `go list -deps ./internal/analytics \| grep -c internal/lower` = **0** | 亲自跑 |
| 编译/测试 | 未明报 | ✅ `go build ./...` rc=0；`go test ./internal/analytics/...` ok | 亲自跑 |
| conformance | T0 **109** | ✅ 单跑 `analytics.x6` = **T0 109 passed, 0 skipped**；**裸聚合 50**（与既有基线一致 ⇒ 未污染其它口径） | 直调自建二进制、不带 `--level` |
| schema error | 73 → **19** | ✅ **19**（自建 jsonschema 校验器复算：`additionalProperties` 13 + 3 个值参数各缺 2 个 `required`） | 亲自跑 |
| 闸门活性 | 6 次注入变红 | ✅ 抽查最强的一条：把 golden 首个 `role:"dim"` 塞成 `"GARBAGE"` ⇒ `CONF-001 … first difference at analytics.json:25 / golden: "GARBAGE" / generated: "dim"`；复原后 **109 绿** | 亲自注入 + 复原 |

### 29.2 agent 自查出的一处**恒真断言**（值得单列）

其自报：注入 C1（`file` 路径）**首轮未变红**，根因是该断言用**被测函数自己**算期望值（`q.File != ManifestFileName(q.ID)`）⇒ **同义反复**；改为字面量期望后正常变红。
⇒ 与既有纪律同源（**断言不得用被测物自证**），本轮新增一例，已在该批内修复。

### 29.3 如实登记的遗留（**均超形态层，本批未做**）

| # | 项 | 性质 |
|---|---|---|
| 1 | 19 条 schema error 里 **9 条**根因是「**本仓 params 混装窗口参数与值参数**」——契约只建模窗口 param（`name/kind/layout/bound`），值参数（`value`）无位可放 | 🔴 **结构性差异**：拆开 = 改 SQL 绑定契约 ⇒ **另立 N3 待裁**（见 §29.4） |
| 2 | `period: all` 本仓仍发 `from`/`to`（空 bound），sc-mini **不发** | 本仓语料无 `all` ⇒ 未修；属形态层边界 |
| 3 | `file = "sql/<id>.sql"` 是**名义路径**：本仓实际产出双方言 `sql/<id>.<dialect>.sql`，真实宿主须配合 `files`(map) 选方言 | 语义边界，须在消费侧说明 |
| 4 | 列级 `bucket` 已实现但 **golden 里不出现**（语料无 bucket 维度，因 BIR 无 temporal，见 §28.2）⇒ 「实现但**未被语料行使**」 | ⚠️ 不得记为「已保护」 |
| 5 | `actions.x6` 扩展单跑在本机反复 SIGTERM（日志 size 固定 249B）⇒ **环境未能执行**；已核实其不依赖 `internal/analytics` | 环境限制 |

### 29.4 📌 新增待裁项 N3

| # | 决策项 | 证据 | 影响 |
|---|---|---|---|
| **N3** | **是否拆分本仓 params 的「窗口参数」与「值参数」**（契约只建模前者） | `expected/analytics.json` 19 条 schema error 中 9 条源于此；本仓 `SQLParam{Name,Kind,Window,Value}` 共用一个数组 | 拆开 = 改 **SQL 绑定契约**（`:from`/`:to` 与 `:pN` 的声明方式），动到 `internal/analytics/sqlgen.go` 的绑定与消费侧寻址 ⇒ owner 级 |

### 29.5 下一步

**`r26-e2e` 已派发**：端到端闸门 = `本仓编译语料 → 新形态 analytics.json + 结果行 → cmd/agui-emit → NDJSON` ⇒ 用 **sc-mini 自己的 stub 断言**（`agui_stub.sh:91` / `:110-117` / `:127`）验收；须含 ① **常驻自证**（测试内变异 `role`/`bound` ⇒ 检查器必报错）② 历史证据（`a626d7e` 的改造前 manifest 喂同一断言 ⇒ 变红）；并须保持 emitter 逐字节与 `go list -deps` 纯度 0。


## 30. r26-e2e 收口（2026-10-13 03:4x）：闸门已接活，并**逼出一处真实产物缺陷**

提交 **`1297e8a`**（6 文件 +1420）：`internal/conformance/agui_e2e_test.go`(780) · `testdata/agui-e2e/{results.json,gen_results.py,events_all.ndjson,events_scalar_customer_stats.ndjson}` · 报告 471 行。

### 30.1 lead 亲验

| 项 | 结果 |
|---|---|
| 常驻测试 | ✅ `go test ./internal/conformance/ -run Agui` → **7 PASS + 1 SKIP**（SKIP = 需 `AGUI_E2E_PRE_SHAPE_MANIFEST` 的 opt-in 历史证据测试），含 2 条**自证会红**（`...GateGoesRedOnRoleMutation` / `...GateGoesRedOnMissingBound`） |
| 历史证据（未常驻） | agent 报：`a626d7e` 的**改造前** manifest 喂同一断言 ⇒ 5×`params 无 from.bound` + 3×`role=dimension` **全红** |
| 消费者真 stub 对照 | agent 报：新产出跑 `agui_stub.sh` **rc=0 全 PASS**；旧产出 emitter **rc=0（静默）** 而 stub **rc=1** ⇒ **fail-open 缝被实测钉住** |
| 依赖纯度 | ✅ `go list -deps ./cmd/agui-emit` 的本仓 internal 命中 = **0** |
| 逐字节移植件 | ✅ `diff cmd/agui-emit/main.go` 与 sc-mini 源**无输出** |
| conformance | ✅ 单跑 `analytics.x6` = **T0 109**（与基线一致） |

### 30.2 🔴 lead 自纠：我把 `agui_stub.sh` 的断言**读错了**（第 5 类错误）

- **我的错**：§28.4 与派发 prompt 里写「`agui_stub.sh:110-117`：**有 dim 列的流必须含 `role == "dim"`**」。
- **源码原文**（lead 亲自 `sed -n '80,127p'` 逐行读）：`has_dim` 那段**只在 `if mode == "--scalar":`（`:102`）分支内**，且断言是 `bad("标量流不应含 dim 列")` —— 是「标量流**不得**含 dim」，**不是**「dim 流必须含 dim」。
- **根因**：我当时用 `/usr/bin/grep -nE "dim|bound|layout|FAIL|assert|exit"` 抽行，**该 grep 没命中 `if mode == "--scalar":` 这一行** ⇒ 我把**分支内**的断言当成了**全局**断言。
- ⚠️ agent **正确地报告了这一偏差**并改了归因（把「dim 流必须 role==dim」挂到**消费者自己的契约** `analytics.schema.json:127`），**未擅自放宽断言**（合格范式：**更正 lead 的引用 + 给出更强归属**）。
- ⇒ **新纪律**：⛔ **grep 片段不得单独作为语义证据**；引用 `if`/`switch` 分支内的行为**必须给出分支条件上下文**。这与「采到了 ≠ 采对了」同族，但形态是**丢控制流上下文**（比丢字段更隐蔽）。

### 30.3 🔴 闸门立刻抓到真实产物缺陷（**闸门价值实证**）

`count_distinct` 作用在**引用字段**上时产出**逻辑字段名**而非物理列名：

| 证据 | 内容 |
|---|---|
| 产出物 | `expected/sql/customer_stats.sqlite.sql:3` / `.mysql.sql:3` = `COUNT(DISTINCT visits.customer)` —— **该查询无任何 JOIN**，`visits.customer` 列不存在 |
| 语料 | `input/analysis.yaml:59-65`：`entity: Visit`，`measures: [- {name: customers, agg: count_distinct, field: customer}]`；`Visit.customer` 是 `reference, target: Customer`（`business.ir.yaml:43`） |
| 物理列名约定 | `internal/pass/normalize.go:9-10`：`FieldColumn`：`Contact.customer → customer_id` |
| **本仓自身在 dimension 路径是对的**（对照） | `expected/sql/visits_by_customer_level.sqlite.sql:6` = `LEFT JOIN customers ON visits.customer_id = customers.id` |
| **sc-mini 权威产出**（对照） | `/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/sql/visit_customers_this_month.sql:3` = `COUNT(DISTINCT customer_id)` |

⇒ 真实 schema 上必然 `no such column: customer`；而 **T0（文本比对）与 T2（未跑）都抓不到** ⇒ 属「**闸门绿但产物坏**」的负价值类。已派 **`r26-fix-col`**：
① 修根因（对齐本轨**已有**的物理列解析，⛔ 不新造规则、⛔ 不改表限定词风格）；② **真列集可执行证明**（⛔ 不许手加列）；
③ 🔴 **必须拆掉 `r26-e2e` 为让语句可执行而在 fixture 里同时声明 `customer` 与 `customer_id` 两列的权宜**，否则闸门会继续瞎；
④ 同类扫描（其它 agg 作用在引用字段上是否同病，⛔ 只修这一条、其余登记）。

### 30.4 N2 裁决已下达：**给 BIR 引入 temporal 类型**

owner 明确「BIR 引入 temporal 类型（date/datetime）」。⚠️ 这是**横跨多层的规范级新语义**（`internal/bir` 类型闭集 → enrichment 列名 → tir2 → lower → SQL 类型 per dialect → migration 模板 → 前端控件 → analytics 的 `date_field`/bucket/`per`/`link_days`/compare 解禁 → conformance 语料）。
⇒ 按本仓惯例（新语义须先立 RFC）**先派纯取证** `r27-temporal-scope`，五问：① 规范/版本权威位置 + 是否必须走 RFC ② **影响面逐层清单**（含 sqlite 无原生日期类型怎么处理）③ 「已存在但不可达」代码清单 ④ 🔴 **v1 等价性：v1 是否支持日期字段**（若 v1 支持而 v2 不支持 ⇒ 这是**回归、属补齐而非新增**，结论与代价完全不同）⑤ 决策点清单（date/datetime 取舍、时区、各 dialect 物理类型、required/默认、与 `created_at` 关系、bucket 粒度是否同时解禁）。

### 30.5 待裁清单（累计）

| # | 决策项 | 状态 |
|---|---|---|
| **N2** | BIR temporal 类型 | ✅ **已裁**（引入）⇒ 取证中（`r27-temporal-scope`） |
| **N3** | 是否拆分 params 的窗口参数与值参数 | ⏳ 待裁（9 条 schema error 的根因） |
| 旧 | Q1–Q4 · `WIRE-014` 翻 Active · `SKILL.md` once 策略 | ⏳ 待裁 |


## 31. r27-temporal-scope 取证收口（2026-10-13 04:0x）：**必须走 RFC**；v1 不支持 ⇒ 属「新增 Kernel 概念」

报告：`reports/R27-temporal-scope.md`（363 行，唯一新增文件，未动任何代码）。

### 31.1 🔴 「必须走 RFC」—— lead 亲验三条独立依据（全部成立）

| 依据 | 原文 |
|---|---|
| `spec/02-kernel.md:85` | `date` / `datetime` → **Unspecified（0.4 候选）** ⇒ 是 Kernel 字段类型表里的**未定义项** |
| `spec/appendix-b-open-decisions.md:32` | **G14「时态数据模型」= pending**（`Kernel 标记 vs temporal Pattern vs 域限制`，02-kernel / 01-scope，P1） |
| `spec/08-versioning-and-evolution.md` §4.1 | RFC **MUST**：① Kernel 新概念 ⑥ **appendix-b 中登记的任何开放决策** ⇒ **单凭 G14 就触发 RFC** |

⇒ **结论**：引入 temporal **不是「加个枚举值」**，而是**改 Kernel 的概念面**，必须先立 RFC。⛔ 不得直接改 `allowedFieldTypes`。

### 31.2 🔴 v1 等价性（最关键一问）的结论

- **v1（父项目）不支持声明日期字段**：`internal/bir/validate.go` 的类型闭集无 date；`spec/02-kernel.md:85` 标 Unspecified；`baselines/**` 中 `$table->date` / `->date(` / `dateTime` **零命中**。
  ⇒ **属「新增 Kernel 概念」**（不是 v2 回归），流程上必须走 RFC。
- ⚠️ **但被整合的 sc-mini 支持**：`/Users/edo/Projects/sc-mini/internal/bir/field_types.go:41-42` 有 `date`/`datetime`，且带完整元数据
  `{JSON: "string", Temporal: true, Orderable: true, Widget: "date"/"datetime"}`（lead 亲验原文）。
  ⇒ **动机上**是「补齐 sc-mini 分析轨」（其 compare/link/bucket/date_field 多锚在日期）。
- ⇒ **RFC 的 Motivation 必须同时写这两句**（流程=新增概念；动机=补齐被整合项目），否则后人会误判为「v2 漏做」。

### 31.3 ⚠️ 两处更正 lead 前提（agent 报的逃生门，**均成立，lead 采信**）

1. **`per` / `compare` 不是 temporal 门控**：`per` 是 **reference 字段子查询**缺口（`analytics/validate.go` 要求 per 为 reference）；`compare` 是**窗口二绑定**缺口（锚可为 `created_at`）。二者属 **S7a-2 独立缺口** ⇒ **解禁 temporal 不会自动解除它们**。真正 temporal 门控的是：`date_field` 声明 · bucket 维度 · `duration` · `link_days` · export 的 `scope.range.field`。
2. **行号漂移（新纪律）**：lead 引的 `sqlgen.go:249-255 / 261-267` 是 **HEAD 快照**；agent 读到的是**含 `r26-fix-col` 未提交改动**的工作区 ⇒ 现为 `:326 / :332 / :338`（lead 复核 `S7a-2 pending` 确实落在 326/332/338/822）。
   ⇒ **纪律**：⛔ 引用行号必须**带 commit 或工作区状态限定**；**当有批次正在改同一文件时，行号不可作为跨批共享的稳定引用**（应以**函数名/错误串**定位）。

### 31.4 影响面要点（报告 §3 十层表的摘要）

| 面 | 结论 |
|---|---|
| **最大新增面** | **前端控件**：`templates/vue.v2` / `vue-cap.v2` 的 registry 四表（widgets/field_init/field_setup/field_mount）**无 date**、`fields/` 下无 date 目录 |
| 次大 | **SQL 存储词汇**：三个 backend target 的 `column_types` 均无 date |
| sqlite 无原生日期类型 | **本仓已有先例 = `TEXT`**（`templates/gin.v2/target.v2.yaml:63-65,81`：`timestamp: TEXT`，字典序=时间序）；sc-mini 亦映 TEXT |
| **无需改** | `internal/pass` 列名解析（非引用映射自身）· `internal/tir2`（承载 BIR 名，spelling-free）· CEL（date 走 default→string） |
| ⚠️ **会静默降级、必须修** | 3 处 `default→string`：`pass/lower.go` · `lower/endpoint.go` · `render/pipeline/crud_backend_vm.go` |
| 「已写但不可达」 | **≥11 处**（`pattern/reporting.go` ×4 · `analytics/snapshot.go` · `analytics/validate.go` ×4 · `pattern/importexport.go` · `lower/reporting.go` ×2）⇒ 引入后**自动复活** |

### 31.5 建议批次切分（报告 §7）

**串行**：`T-A` 立 RFC → `T-B` BIR 层（`allowedFieldTypes` + schema + 门控；⚠️ **必须同改**，否则 `schema_consistency_test.go` 红）。
**可并行（只依赖 T-B）**：`T-C` lowering 贯通 · `T-D1` backend 三 target 词汇 · `T-D2` 前端两 target 控件。
**依赖**：`T-E` analytics 解禁（语料依赖 T-D1）· `T-F` duration/link 词汇（**建议另批**）。
**最小闭环候选**：仅 `date` + 仅 bucket + 仅 `gin.v2`（sqlite TEXT 先例现成、bucket 词汇现成）。
**现有 golden 预期不变**（现有语料无 date 声明；唯一「类型不支持」负例断言的是 `float`）；但**闭集纪律**要求新类型补 conformance 覆盖注册（当前 `closedset_v2_test.go` 无 field-type 注册）。

### 31.6 待 owner 拍板的决策点（报告 §5 九项，已就该轮选四项提问）

D1 date/datetime 取舍 · D2 时区（沿用「IR 只记算术、时区归 target」）· D3 date 是否含时刻 · D4 各 dialect 物理类型（MySQL DATE/DATETIME 未起库实测，属推断）· D5 required/默认值 · D6 与托管 `created_at` 关系 · D7 bucket 粒度是否同时解禁 · D8 版本号（0.4 已被 RFC-0017 占用 ⇒ 建议 0.5）· D9 `duration`/`link_days` 是否同批。

---

## 32. r26-fix-col 收口（2026-10-13 04:4x）：**lead 逐项独立复现**后代理提交；min/max 连带修已裁决

提交：**`b1e2d24`**（7 文件：`internal/analytics/{compile.go,sqlgen.go,sqlgen_test.go}` · `conformance/.../customer_stats.{mysql,sqlite}.sql` · `internal/conformance/testdata/agui-e2e/gen_results.py` · `reports/R26-fix-countdistinct.md`）。
报告：`reports/R26-fix-countdistinct.md`（602 行）。工作区改动由 **lead 代提**（agent 未提交，符合纪律）。

### 32.1 缺陷与根因（**已提交 golden 内即含此缺陷**）

`analytics` 轨**解析物理表名与 JOIN 外键列，却从不解析度量自身的物理列**。引用字段度量原样携带**逻辑名** ⇒ 真实 schema 上 `no such column: visits.customer`。
关键：该缺陷此前**所有闸门无感**（编译过、渲染过、形态全对），因为 fixture 里**同时声明了 `customer` 与 `customer_id` 两列**（上一批 `r26-e2e` 自述的权宜）。

### 32.2 🔴 lead 独立复现（**六项，全部亲自跑出，非转述**）

| # | 复现项 | lead 实测 |
|---|---|---|
| 1 | 构建 + 单跑 T0 | `go build` OK；`conformance --extension analytics.x6` → **checks: 109 / T0 109 passed, 0 skipped** |
| 2 | 裸跑 | `conformance` → **checks: 50 / T0 50 passed** |
| 3 | 真列集可执行证明 | 仅含物理列 schema 上：**PRE-FIX(HEAD) `FAIL OperationalError: no such column: visits.customer`**；**POST-FIX OK rows=[(0,0)]**（空表，关键是无错） |
| 4 | 闸门活性 | 在 `columnFor` 注入 `return f.Name` ⇒ 断言**变红**（三层全命中，含 `MeasureIR.Column = "customer", want "customer_id"`）；还原后 `ok` |
| 5 | 权宜对照实验 | 拆权宜 + 旧SQL → **红**（`no such column: visits.customer`）；**HEAD 版 gen（含权宜）+ 旧SQL → 绿**（`{"...","customer_stats": 1}`）⇒ **证实权宜确实掩盖了缺陷** |
| 6 | 四扩展 checks | `presentation.x6` **77** · `wire.x6` **51** · `reporting.x6` **79** · `service.x6` **67** —— 与报告一致 |

`go test ./internal/analytics/ -run TestReferenceMeasure` → `ok`；`go test ./internal/conformance/ -count=1` → `ok`（4.925s）。

### 32.3 裁决：`min`/`max` 被「连带修好」—— **批准，不要求特判**

agent 主动上报此点并请示（报告 §6.3），其依据经 lead 核验**均成立**：

- `internal/analytics/validate.go:437-461` 的 `switch m.Agg` **确无 min/max 分支**（lead 亲读）⇒ 无类型闸门 ⇒ 引用字段**可达**；
- `catalog.json` 的 `spec_vocabulary.agg = [avg,count,count_distinct,max,median,min,sum]`（**无 `first`**）；`numeric_field_types` **不含 `reference`** ⇒ `sum/avg/median` 不可达（lead 亲读）。
- 语料实测：`agg:` 仅 `avg`×1 / `count`×3 / `count_distinct`×1 / `sum`×1，**min/max 零出现** ⇒ 连带修**零 golden 变动**（lead 亲测）。

⇒ **裁决**：批准「修共享根因、不加 `agg` 特判」。理由：若只为 `count_distinct` 生效而加特判，等于**同一列在不同 agg 下拼法不同**，正是 `columnFor` 这个单点存在所要防止的 drift；且与 JOIN 侧 / `lower.columnFor` 三方同源的原则冲突。

### 32.4 如实登记的遗留（**本批未修，另批**）

| # | 位置 | 现象 | 可达性 | 证据强度 |
|---|---|---|---|---|
| T1 | `sqlgen.go:714` `b.predicate(columnRef(b.table, f.Field), f)` | **度量 filter 字段**未解析（引用字段 filter 会渲染 `visits.customer = :p0`） | 可达（`validate.go:509-529` 放过引用字段 equals/one_of） | 代码路径 + 验证器读证；**未实测** |
| T2 | `sqlgen.go:652/660/662` `columnRef(d.Owner/d.Host, d.Field)` | **via 维度**落在引用字段上未解析 | 本语料不可达（`Customer` 无引用字段） | 仅代码路径；**未实测** |

⚠️ **与 32.1 同族**：T1/T2 均是「逻辑名当物理列名」，只是落在 filter / via 维度上。**下一批须实测反例**（构造可达语料），不可仅凭代码路径断言。

### 32.5 其余对账

- **取样全集**：`analytics.x6/expected/` 12 文件（10 逐字节不变 + `customer_stats.{sqlite,mysql}.sql` 唯一允许变动）；其它扩展逐扩展单跑全绿（`actions.x6` **未跑**，本机已知 SIGTERM —— 故「全扩展不变」的取样**不含**它）。
- **闭集纪律**：`first` 不在 `spec_vocabulary.agg` 内 ⇒ lead 旧清单里的 `first` **在本仓不可声明**（已从待办移除）。
- **未跟踪文件对账（§17 纪律）**：`?? .workbuddy/skills/scc-lowcost-regress.zip`（8009 B，2026-10-09）经查为 `.workbuddy/skills/scc-lowcost-regress/` 的**打包副本**（3 条目：SKILL.md / references/golden-conformance.md / scripts/regress.sh），**早于本批**，属安装残留 ⇒ **定性：不提交、不删除**（非本批产物，亦非交付物）。

### 32.6 📌 派发（N1 路线 A 的后续：temporal RFC 关键路径）

owner 四项裁决（本轮已取）：**date + datetime** · **全 target（三 backend + 两前端）** · **bucket 同批解禁** · **duration/link_days/per/compare 全部另批**。

派发 **2 批并行**（文件域不重叠）：

| 批次 | 内容 | 文件域 | 依赖 |
|---|---|---|---|
### 32.6bis 🔴 流程事实（**lead 实证，推翻报告 §7 的 T-A 划法**）

派发前 lead 用 `git log` 实证了 RFC 的生命周期与**文件域**，结论**修正了报告 §7 对 T-A 的划法**：

| 阶段 | 提交 | 文件域 |
|---|---|---|
| **draft** | `9170afb` | `docs/rfcs/RFC-0017-*.md` + `docs/rfcs/README.md` + 报告 —— **⛔ 不含 `spec/`、`schemas/`** |
| **accept** | `df10091` | RFC 状态 + `docs/rfcs/README.md` + 跨 RFC 更正 —— **⛔ 仍不含 `spec/`、`schemas/`** |
| **实现批** | `63731f8` | **`spec/02-kernel.md` + `schemas/*.yaml` 同批** + 报告 |

⇒ **裁决**：`spec/` 正文与 `schemas/` 归属**实现批**，**不进 draft 批**。报告的 T-A 方案（draft 同批改 `spec/02-kernel.md:85` + G14 + level-2-profile）**与本仓实证范式不符**，已更正。
⇒ 因此 T-A 的 **Spec impact 节必须内联「逐字 before/after 文本」**，供实现批照抄落地。
⇒ 📌 **同源纪律（新增）**：**派发 T-A 前必须回答「这批的文件域边界是本仓既有范式，还是我的推测」**——本次若照报告派发，会把 `spec/` 正文提前于 accept 落库，且与实现批冲突。

### 32.7 📌 派发记录（**⚠️ 记录已写 ≠ agent 已启动**，须另以文件系统事实核验）

派发 **2 批并行**（文件域不重叠）：

| 批次 | agent | 内容 | 文件域 | 依赖 |
|---|---|---|---|---|
| **`T-A`** | `r27b-rfc-draft` | 立 `docs/rfcs/RFC-0023-bir-temporal-types.md`（最高现有 RFC=0022）+ `docs/rfcs/README.md` 加一行 + 报告 | 仅 `docs/rfcs/` + `docs/planning/.../reports/` | 无（关键路径） |
| **`T-0-emp`** | `r27c-runtime-evidence` | 纯取证：E1 MySQL `DATE`/`DATETIME`/`TIMESTAMP` 起库实测 · E2 SQLite `TEXT` 字典序=时间序**反例搜索** · E3 PHP 侧日期比较 | 仅新增报告 + `/tmp` | 无 |

- ⛔ **T-B（`allowedFieldTypes` + `schemas/`）不得在 T-A 被 owner 接受前启动**。
- ⚠️ RFC 须含 `spec/08` §4.2 九节 + §6 Kernel 三条附加（语料证据计数 / 「为何不能是 Pattern」/ 模型外扩展占比）。
- ⚠️ 「`regress.sh conformance <ext>`」**不是**单跑基线（`:265` 硬编码 `--level all`）—— 派发 prompt 已写明此边界。
- 📌 **U5（CEL date 比较端到端）已移出本批**：其前置是 `date` 可声明，而后者被 T-B 门控 ⇒ 端到端验证属实现期，本批**不假称可做**（报告 U5 亦自述「未做端到端 CEL golden 验证」）。

---

## 33. T-A(`r27b-rfc-draft`) + T-0-emp(`r27c-runtime-evidence`) 收口（2026-10-13 04:0x）

提交：**`ae3def6`**（R27c 报告）· **`e102628`**（RFC-0023 + README）· **`e2c97a7`**（§6.7 证据边界加固）。
两批均**纯文档/取证**：`spec/**`、`schemas/**`、`internal/**`、`templates/**`、`conformance/**`、`cmd/**` **零触碰**（`git status` 实证）。

### 33.1 🔴 `r27c` 三问**全部实测**（无「未测」项）；lead 逐条独立复现

环境：docker 29.4.0；**mysql:8.0 = 8.0.46**（`--pull=never`，**本轮成功启动**，未复现 OrbStack 限制）；`scc-acceptance-php:8.4` = **PHP 8.4.26**；sqlite **3.50.4**。

| # | agent 结论 | **lead 独立复现** |
|---|---|---|
| E1 | DATE 列收下带时刻值**静默截断**（严格模式亦然） | ✅ `sql_mode` 含 `STRICT_TRANS_TABLES`；插入仍成功；`SHOW WARNINGS` = **Level `Note` / Code `1292`** |
| E1 | date 字面量上界漏同日 | ✅ `dt <= '2026-01-05'` 仅命中 `00:00:00`，**漏同日 `09:30:00`**；半开区间 `[05,06)` 两行均中 |
| E2 | 字典序=时间序**非无条件**成立 | ✅ 两反例均复现：`d <= '2026-01-05'` 漏 `09:00:00`/`23:59:59`、`d = '2026-01-05'` 只命中纯日期；`'…T09:00:00+08:00'`(=01:00Z) 字典序**排在** `'…T02:00:00Z'`(=02:00Z) **之后**（与时间序相反） |
| E3 | PHP 逐字节字符串比较 | ✅ PHP 8.4.26：`'2026-01-05' <=> '2026-01-05 09:00:00'` = **−1**；`(int)'2026-01-05'` = **2026**；`is_numeric` = false；`json_encode` 精确往返、类型 `string` |

### 33.2 归因校准（**lead 依 `r27b` 的精确归因与 R27 原文核对后采信**）

| 对象 | 性质 |
|---|---|
| **`templates/gin.v2/target.v2.yaml:63-65` 注释自身** | **未被推翻** —— 它限定在「the storage stamp format」，是**有条件**陈述 |
| **`R27 §3` 的推论**（第 14 行 → 第 25 行）（第 14 行「ISO-8601 存储下字符串字典序 = 时间序」→ 第 25 行「**date 可同法**」） | **被修正** —— 该外推缺附加条件（须「单列 + 单一 layout」；date-only 与 datetime 混入同列会破序/漏行） |
| **RFC-0023 原稿** | **未引用**该注释作无条件保证（只把 `timestamp: TEXT` 当 `TEXT` 先例的锚）⇒ `r27c` 对 RFC 是**加固**，不是推翻 |
| **「严格模式会拒绝 DATETIME→DATE」这一隐含前提** | **被推翻** —— 实为**静默截断**（Note 1292，行仍插入）。RFC §6.7 已写死规范措辞约束：**MUST NOT** 写「严格模式拒绝」，只能写「静默截断」 |

### 33.3 🔴 `r27b` 的新发现（**R27 未点明**）：版本门控陷阱 —— lead 亲验成立

| 位置 | 事实（lead 实读） |
|---|---|
| `internal/bir/field_types.go:259-273` | `validateFieldTypeParams` **先**判 `if !compositeFieldTypes[f.Type] { …; return }`。`date`/`datetime` 非 composite ⇒ **早退**，`:275` 的版本检查**永不执行** |
| `internal/bir/validate.go:187-191` | 旧门控**只在 `doc.Version == "0.1"`** 生效，且消息硬编码「requires version 0.2」 |

⇒ **后果**：实现批若**只**把 `date`/`datetime` 加进 `allowedFieldTypes`（`validate.go:14-26`），**`0.2`/`0.3`/`0.4` 文档也能声明 `type: date`** —— 新类型不被版本门控拦住。
⇒ RFC-0023 §6.6 已要求：新增门控「声明 date/datetime 的文档版本 MUST ≥ `0.5`」，**复用 `PROC-001` 号位**（不新增码）。
📌 与 §26「cap 骨架按需长出」同族：**闸门的存在 ≠ 闸门覆盖到新对象**。

### 33.4 §6.7 两条要求 —— **已由 `r27b` 加固为「防御性」定性**（lead 复读确认）

`r27b` 在收尾轮主动**删掉了超出证据的结论**（「违反任一条都会静默漏行」），改为逐条标注**证据边界** + 结尾「诚实交代」段：

| 层 | 强度 |
|---|---|
| 「**若**异形串进入列 / **若**发生混合形状比较 ⇒ 引擎上破序或漏行」 | ✅ **已实测**（R27c E1/E2/E3，lead 已复现） |
| 「编译器/Target **当前是否产生**这类输入或比较形状」 | ⚠️ **未测量**（R27c「仍未测」第 1 项） |

⇒ 两条 MUST 定性为**防御性规范约束（prevent）**，⛔ **不是**对既有缺陷的修复；读者 MUST NOT 读成「当前代码已有该 bug」。
1. **存储格式闭集**：时态列只接受编译器 layout（`date` = `2006-01-02`；`datetime` = `2006-01-02 15:04:05`，常量 `internal/analytics/window.go:122-123`），MUST 拒绝带 `T`/`Z`/偏移变体。**承载点留待裁决**。
2. **比较一律半开区间**：`[d, d+1day)`；目标代码 MUST NOT 用裸 `<=` 或 `=` 命中可能装有时刻的时态列。

### 33.5 lead 核实的其余锚点（全部成立）

- `spec/level-2-profile.md` **确有 §8 `Field Type System (0.3.0+)`**（`:109`）；`:20` 正是含 `date`/`datetime`（0.4 候选）的排除清单，**紧邻**要仿照的先例句（money/decimal/quantity/address since 0.3.0）。
- sc-mini `type: date` = **5 处 / 3 文件**（layout-showcase 1 · agent-analytics 2 · mini-crm 2）— 与报告一致。
- `docs/rfcs/README.md` diff **恰 1 行插入**、**无 reflow**；RFC 九节 + §10–13 齐备；状态 `draft`。
- ⚠️ **lead 自身复核**：`grep '^## '` 列 RFC 章节时**出现两个 `## 5. G14`**，初判为重复章节 —— 实为 §6.3 **代码块内的逐字 before/after 引文**（`sed` 读上下文后确认）⇒ **又一次印证「grep 片段不得单独作语义证据」**（§30.2 同族，方向相反）。

### 33.6 ⛔ 阻塞在 owner 的事项（**T-B 不得先行**）

| # | 待裁 | 说明 |
|---|---|---|
| 1 | **RFC-0023 是否 `accepted`** | 未接受前 ⛔ 不得动 `allowedFieldTypes` / `schemas/` / `spec/` 正文（`spec/08` §4.1） |
| 2 | D2 / D4 / D5 / D6 / D8 五处 **🟡 PROPOSED** | D2 沿用既有 UTC 裁决 · D4 SQLite`TEXT`+MySQL `DATE`/`DATETIME`（含 §6.7 两条） · D5 required 允许、默认 NULL 不自动填充 · D6 与系统时间戳**并存** · D8 版本 **`0.5`** |
| 3 | §6.6 门控形态 | 复用 `PROC-001` + 新门控（不新增诊断码）是否认可 |
| 4 | §6.7 要求 1 的**承载点** | BIR 值域校验 / 各 target 入参校验 / 留实现批 |

**接受后的批次顺序**（报告 §7；文件域已按 §32.6bis 修正）：`T-B`（`allowedFieldTypes` + `schemas/` + `spec/` 正文 + 版本门控，**同批**）→ 可并行 `T-C`（lowering 贯通）· `T-D1`（三 backend target 词汇）· `T-D2`（两前端 target 控件）→ `T-E`（analytics 解禁，依赖 T-D1）。
⚠️ `T-C` 须一并处理 R27 §3 记的 **3 处 `default→string` 静默降级**（`pass/lower.go` · `lower/endpoint.go` · `render/pipeline/crud_backend_vm.go`）。
⛔ **不得**照搬报告 §7 让 T-A 动 `spec/`（§32.6bis 已实证更正）。

---

## 34. RFC-0023 **已获 owner 接受**（2026-10-13 04:5x）+ T-B 派发

提交：**`2064252`**（accept 批：`docs/rfcs/RFC-0023-bir-temporal-types.md` + `docs/rfcs/README.md`）。

### 34.1 🔴 owner 四项裁决（全部与 RFC 建议一致）

| # | 裁决项 | **owner 结论** | 落地 |
|---|---|---|---|
| 1 | RFC-0023 处置 | **接受并启动 T-B** | RFC `Status` → **`accepted`**（新增 `Accepted` 行记录三项裁决） |
| 2 | D2 / D4 / D5 / D6 / D8 五处 🟡 | **一并批准** | 五处 🟡 PROPOSED → **✅ DECIDED**（∴ **D1–D9 九处现已全部为已决**，实测 `grep -c '✅ DECIDED'` = **9**） |
| 3 | §6.6 门控形态 | **复用 `PROC-001` + 新增门控**，⛔ 不新增诊断码 | §6.6 已注明「owner 2026-10-13 确认此形态」 |
| 4 | §6.7 要求 1 承载点 | **BIR 值域校验** | §6.7 已裁；⚠️ **但保留**「BIR 中**具体哪个构造**携带时态值（`default:` / CEL 字面量 / 查询参数值 / 其它）仍待实现批定位，**查不到消费者不得臆造校验面**」 |

⚠️ 裁决 4 的记录方式值得单列：owner 只裁了**承载层**，RFC/lead **均未**代为指定**具体构造** —— 这是 §3.9「形态规定须能回答『谁读它』」的正确执行（承载层是决策，具体形态是取证）。

### 34.2 accept 批的文件域（**§32.6bis 实证范式再次生效**）

只动 **RFC 文件 + `docs/rfcs/README.md`**（`2 files changed, 17 insertions(+), 14 deletions(-)`，README 仍为单行改动、无 reflow）。
⛔ **不含 `spec/`、`schemas/`** —— 与 `df10091`（RFC-0017 的 accept 批）完全同构；`spec/` 正文与 `schemas/` 由**实现批**同期落地（`63731f8` 范式）。

### 34.3 📌 派发 `T-B`（`t-b-bir-temporal`，实现批，关键路径）

**scope**：① `allowedFieldTypes` += `date`/`datetime`（`validate.go:14-26`）② **版本门控**（§6.6 陷阱的对治）③ `schemas/business.ir.schema.yaml`（版本枚举 `:18` += `"0.5"`；字段类型枚举 `:240` += 两类型）④ **`spec/` 正文四处逐字落地**（`02-kernel.md:85` · `appendix-b:32` 与 `:149-163` · `level-2-profile.md:17-24` 与 §8 `:109`）⑤ `0.5` 版本常量 + 正负例测试 ⑥ `closedset_v2_test.go` 的 field-type 闭集注册（最低优先，跑不完就如实报）

**派发 prompt 写死的硬要求（均来自本轮实证）**：
- 🔴 **门控必须证明可达**：新增负例（`0.4` 文档声明 `date` ⇒ `PROC-001`）后，**再注入垃圾确认它变红**，附失败原文；否则陷阱仍开。
- 🔴 **§6.7 要求 1：先定位消费者再动手**；查不到就如实报「**无 substrate**」（承载层已裁但 BIR 里没有承载构造）⇒ **不得臆造校验面**。此为**成功**结果。
- ⚠️ 基线口径**写全三要素**：单跑 `conformance --extension analytics.x6` = **109**（不带 `--level`）；裸跑 = **50**；⛔ **不用** `regress.sh conformance`（`:265` 硬编码 `--level all`，数字不同）；⛔ **不用**仓库根 `./scc`（陈旧二进制 ⇒ 假红）。
- ⛔ **禁改域**：3 处 `default→string` 静默降级（属 `T-C`）· `templates/**`（属 `T-D1`/`T-D2`）· analytics 语料（属 `T-E`）· `duration`/`link_days`/`per`/`compare`。
- ⛔ 不 `git add`/`commit`，改动留工作区由 lead 代提。

### 34.4 📌 过程事实：团队已随会话清理，「继续已完成的 agent」不可靠

lead 试图以 `SendMessage` 续用 `r27b-rfc-draft` 做 accept 批更新，返回：
> `Recipient "r27b-rfc-draft" was not yet registered when the message was sent`（`Known members at send time: team-lead`）

⇒ **不无限等待**，lead **亲执行** accept 批（改动小且信息完备；且若 `r27b` 稍后上线，其 `assert s.count(old)==1` 会**安全失败**而不会写坏文件）。
📌 与 §7「团队随会话自动清理 ⇒ prompt 自包含是硬要求」同源：**能亲执行的收尾工作不派发**。

### 34.5 下一步

`T-B` 交付 ⇒ lead 逐项复现（重点是**门控变红**与 **spec/schema 同步**）⇒ 再并行 `T-C`（lowering 贯通，含 3 处 `default→string`）· `T-D1`（三 backend `column_types`）· `T-D2`（两前端控件四件套）⇒ `T-E`（analytics 解禁，依赖 T-D1）。

---

## 35. `T-B` 收口（2026-10-13 05:0x）+ **两项新建待裁**

提交：**`9f2a6fe`**（T-B 实现批，**11 files, +640/−20**）· **`ec6f016`**（RFC 接受后一致性修正：补 errata（闭集注册移交 T-D1）+ §6 提议文本 `draft`→`accepted`）。
两批合并后 `git status` **仅** `?? .workbuddy/skills/scc-lowcost-regress.zip`（安装残留，§32.5 已定性：不提交不删除）。

### 35.1 lead 六项独立复现（全部成立）

**复查前先重建二进制**：`go build -o /tmp/scc-regress/integrate-sc-mini-501/scc ./cmd/scc`（HEAD = `ec6f016`，**2026-10-13 05:05**）。
⚠️ 复查时的旧二进制 mtime 为 `03:33`，**早于 `9f2a6fe`** ⇒ 若不重建就是拿旧产物验证新提交（本项目旧账：`./scc` 陈旧二进制 ⇒ 假红）。

| # | 复现项 | lead 实测 |
|---|---|---|
| 1 | 全量单元测试 | `go test ./...` **全绿**（末 40 行无 FAIL） |
| 2 | 6 个关键测试 | 4 个新增（`TestTemporalFieldTypesPositive` / `…VersionGate` / `…RejectsParams` / `TestBIR05SupersetKeepsExistingTypes`）+ `TestCapabilitiesRejectsParamTypeOutsideClosedSet` + `TestTemporalFieldType…` 相关 —— **全 PASS** |
| 3 | 🔴 **门控可达性（§6.6 陷阱的对治）** | 注入 `BIRVersion05 = "0.0"` ⇒ `TestTemporalFieldTypeVersionGate` **变红**；还原 ⇒ 绿。（**只有能变红的才算接活**） |
| 4 | 🔴 **真实编译器端到端探针** | `version: "0.4"` + `type: date` ⇒ 实报 `error PROC-001 at entities[0].fields[0].type: field type "date" requires Business IR version 0.5`；`version: "0.5"` ⇒ **通过**。⇒ 门控在**真编译器路径**上生效，不只在单元测试里生效 |
| 5 | 基线口径（三要素①单跑/裸跑） | 单跑 `conformance --extension analytics.x6` = **T0 109 passed / 0 skipped**；裸跑 `conformance` = **T0 50 passed** ⇒ **未移动**（与 §32.2 一致） |
| 6 | 唯一 golden 改动 | `conformance/level-1/negative/invalid-kernel/expected/diagnostics.json` 仅**版本列表消息** += `0.5`，**诊断条数不变** |

### 35.2 T-B **超出任务书但必要** —— 裁决：**批准，不拆分**

| 项 | agent 自述（R28 §8.2） | lead 逻辑推演核实 |
|---|---|---|
| 7 处等式枚举改 `versionAtLeast` | 「若只把 `0.5` 加进 `supportedVersions`，`money`/`quantity`/`address`/`decimal` 与 `units:`/`currencies:` 会被 **0.5 文档拒掉**」 | ✅ **成立**：旧条件 `version != "0.3" && version != "0.4"` 对 `"0.5"` 求值为 **True**（⇒ 误报「requires 0.3」拒绝 money）；`version == "0.4"` 对 `"0.5"` 为 **False**（⇒ units/currencies/scale 闸门**静默失效**） |

⇒ **裁决**：批准「一并修 7 处 + 加 `TestBIR05SupersetKeepsExistingTypes` 锁定」（**不拆分**）。理由：一个**加法式 MINOR** 若同时**收紧**旧能力，就是把「0.5 单点」变成静默回归；这两件事在语义上同一批，拆开就会出现「0.5 已发布但旧类型被拒」的中间态。

### 35.3 §6.7 要求 1 = **无 BIR substrate**（诚实发现；**未臆造校验面**）

owner 裁的承载层是「BIR 值域校验」。T-B **穷举**了 BIR 中可能携带值的构造并**逐条给出消费点 `文件:行号`**（R28 §6）：

| 候选构造 | 携带时态值？ | 消费点 |
|---|---|---|
| 字段 `default:` | ⛔ **构造不存在**（BIR `Field` 无该字段） | — |
| CEL 字面量 | ⛔ 仅 `TypeBool/TypeInt/TypeString`，**无日期字面量** | `internal/expression/expression.go:22-26` |
| seed / fixture 行数据 | ⛔ 编译期**从不摄入行** | `internal/bir/load.go` |
| `require.values` | ⛔ 投影为客户端**前置门**，**不写入列** | `internal/pass/contract.go:323-335` |
| reporting metric-filter `values` | ⚠️ **部分** —— 是**比较操作数**，不是存储值 | `internal/pattern/reporting.go:400-422` → `internal/lower/reporting.go:193` → `internal/render/v2/context_reporting.go:167-177` |

⇒ **结论**：要求 1 是「**列**只接受编译器 layout」，而 **BIR 里没有任何构造把值写进时态列** ⇒ 无可校验对象。
⇒ ⚠️ 唯一近邻（metric-filter 操作数）属**要求 2 的族**：要求 2 自身的推荐形态就用**日期形状的操作数**去比 **datetime 列**（`d >= '2026-01-05' AND d < '2026-01-06'`），**把要求 1 的逐字 layout 规则套上去会与要求 2 矛盾**。
⇒ 📌 **报法纪律**：这是 **成功**结果（派发 prompt 已写死「查不到就如实报无 substrate ⇒ **成功**」）。⛔ **不改为「造一个校验面」**。
⇒ **建议**：重指向 **target 入参校验面**（owner 本轮已排除在该批之外）或 **defer**。若坚持在 metric-filter 解析期强制，那是**新的规范决定**（每字段类型合法 layout 集合），须**先立规范**；且 layout 常量需**共享住处**——`internal/analytics` 导入 `internal/pattern`（`analytics/sqlgen.go:7`/`catalog.go:7`/`validate.go:9`）而**反向导入不存在**，BIR/pattern 侧连常量名都写不出。

### 35.4 §7 闭集注册：**真阻塞**（非半成品），已移交 `T-D1` 并记 errata

T-B 原型化 `closedset_v2_test.go` 的 `v2.field_type.temporal` 注册，**失败原文**：

```
closed set "v2.field_type.temporal": value date: action Item.create field probe:
  target laravel declares no action.cel_types entry for "date"
```

根因（lead 亲读代码确认）：v2 管线对**每个经 action 可达的字段**要求 target 词汇表给出 coercion 项 —— `CelScalar` = `internal/render/v2/target.go:529-531`；表在 `templates/laravel.v2/target.v2.yaml:170-182`、`templates/gin.v2/target.v2.yaml:183`。
`templates/**` **明确属 `T-D1`** ⇒ 注册是 **target 词汇表的后果**，不是 BIR 闭集的后果。
⇒ **RFC §7 把该注册放在 BIR 批，是划法错误**；`ec6f016` 已补 errata 移交 `T-D1`。T-B **删掉原型而非改探针绕开 action 面** —— 正确处置（绕开等于把闸门做空）。

### 35.5 🔴 新建待裁 **N4**：`docs/rfcs/README.md` 索引 drift（**不是 T-A 的错**）

lead 本轮改变检索方式（**同时枚举文件系统 + 索引表**，此前只 `ls docs/rfcs/`）后实测：

| 事实 | 证据 |
|---|---|
| README Index **不含 RFC-0018 / 0019 / 0020 / 0021 / 0022** | `grep -c "RFC-001[89]\|RFC-002[012]" docs/rfcs/README.md` = **0**；索引现呈 `…0017 → 0023` 跳号 |
| 其中 **0018 / 0019 / 0020 已是 `accepted`** | 三个文件 `Status` 行实测（0018/0019 owner 裁决 2026-10-05；0020 owner 审阅通过 2026-10-09） |
| **RFC-0016 文件 `accepted` 而 README 写 `draft`** | 文件头 `Status = accepted`；README `:30` = `draft` ⇒ **二态不一致** |
| 该 drift **早于本轮** | README 在本分支仅 8 次提交；`4723278` 的提交信息自称 "README status"，但其 `--stat` 里的 README 是 **`docs/planning/integrate-sc-mini/README.md`**，**未触碰 `docs/rfcs/README.md`** |
| 同号文件**不是**争用 | `RFC-0020-revision-ownership-ring.md` / `RFC-0021-decision-brief.md` 头部自称「**提案**」「**决策材料**」，明示**不修改** RFC 正文 ⇒ 非独立 RFC，无需入索引 |

⇒ **对 T-A 的定性**：T-A 被要求「加一行」，它就**只加一行、无 reflow**（§33.5 实测 diff 恰 1 行）——**执行正确**；问题是它**没有被要求对账索引本身**。属既有 drift 被新交付**暴露**，不是新交付引入。
⇒ **建议处置**（待裁）：**只**给 README Index 补齐 0018–0022 五行（状态取各文件自身 `Status`）+ 修正 RFC-0016 行 ⇒ 使索引与文件系统二态一致。⛔ 不为「号段好看」动任何 RFC 正文。⚠️ 与 memory §4「映射表有而码表无 = drift ⇒ 必须处置」**同族但方向相反**（**码表有而映射表无**）。

### 35.6 🔴 新建待裁 **N5**：`spec/03-rfc/0023-*` 与 `docs/rfcs/RFC-0023-*` **编号争用**

| 对象 | 事实（实测） |
|---|---|
| `spec/03-rfc/0023-pipeline-arch-review.md` | **第 1 行自称** `# RFC-0023: Pipeline Architecture Review — Dual IR 合规性与扩展管线审查`；引入提交 `8287ce2 docs(spec): RFC-0023 pipeline architecture review draft (unattributed)`；**全仓仅一处引用**（`workspace-closure-2026-10-08.md:63`），且该处记载其为「**无关草稿**……与 integrate-sc-mini 计划无关联」 |
| 命名空间 | 位于 **`spec/03-rfc/`**（该目录**仅此一个文件**，非第二条序号线），文件名**无 `RFC-` 前缀** ⇒ 不符合 `docs/rfcs/README.md:39`「新 RFC MUST 使用 `RFC-NNNN-<kebab-title>.md`」 |
| 本轮 `docs/rfcs/RFC-0023-bir-temporal-types.md` | `Status = accepted`，已入索引 |
| 非争用项（已排除） | `docs/RFC-0XXX-data-projection-interface.md` 头部自称 **`RFC-XXXX`**（占位，未主张任何数字）⇒ **不构成**争用 |

⇒ **处置选项**（lead 倾向 **(A)**，理由：**不为编号而改他人历史归档稿**）：
- **(A)** `docs/rfcs/README.md` 加一行脚注：`spec/03-rfc/0023-*` 是**未纳入本索引的历史草稿**，与本索引的 RFC-0023 **无关**。零改归档稿，仅消歧。
- **(B)** 改该草稿**标题一行**为「Pipeline Architecture Review（草案；非 RFC 编号）」⇒ 根除歧义，但**改动了他人归档稿**（`8287ce2` 的原意是**原地保留**）。
- **(C)** 移动 / 重命名文件到 `docs/planning/.../reports/` 或加后缀 ⇒ 动作最大，且同样改归档稿。

### 35.7 lead 自省（本轮两处，均属**方法**而非结论）

| # | 自省 | 对照纪律 |
|---|---|---|
| 1 | 我此前断言「最高现有 RFC = 0022」，依据是 `ls docs/rfcs/` —— **只枚举一个目录**。正确做法是**同时枚举文件系统与索引表**，因为「两者不一致」**本身就是发现**（本轮据此撞出 N4/N5） | §13「一个概念在多层各有载体，要穷举定义处」的**同族**：检索手段单一 ⇒ 结论上限低 |
| 2 | 我用 `grep '^## '` 列 RFC 章节时误判「重复 §5」，实为 §6.3 **代码块内的逐字引文** | §30.2「grep 片段不得单独作语义证据」**再次命中**（§33.5 已记同一次，此处补记定性） |

### 35.8 下一步（**owner 已批准**的批次顺序，见 §33.6/§34.5）

`T-C`（lowering 贯通，含 3 处 `default→string` 静默降级）· `T-D1`（三 backend **三层词汇表同批**：`language.types` + `storage.column_types` + `action.cel_types`，并落地 §35.4 的闭集注册）· `T-D2`（两前端 registry 四件套 + `fields/date/`）→ `T-E`（analytics 解禁，依赖 `T-D1`）。
⚠️ **派发前置（lead 本轮实测，必须写进 T-D1 prompt）**：五个 target = `gin.v2` / `laravel.v2` / `laravel-cap.v2`（**三张表齐全**）+ `vue.v2` / `vue-cap.v2`（**只有 `language.types`**，无 `column_types`/`cel_types`）。⇒ 前端 target 的 `language.types` **亦未声明** `date`/`datetime`（也**未**声明 `timestamp`/`bigint`）⇒ 「加两类型」的范围**不是三个 backend**，须先算清哪些 target 的哪张表要加。
⚠️ 另：`templates/laravel.v2/target.v2.yaml:165-167` 注释自称「LoadTarget rejects a cel_types table that does not declare exactly the declared types, **in both directions**」；`internal/render/v2/target.go:411-431` 的**代码注释 **与实现都表明**只有单向**（`cel_types` 的多余项 ⇒ load 期报错；**缺失**项 ⇒ 走 `CelScalar` 的**用期**失败，`target.go:525-531`）。⇒ 该 target 注释**过度声称**，属文档口径问题，**登记为 T-D1 的顺带核对项**（⛔ 不改校验行为）。

---

## 36. 📌 派发记录：`T-C` / `T-D1` / `T-D2` 三批并行（2026-10-13 05:2x）

> ⚠️ **本节只是「记录已写」，不是「agent 已启动」** —— 依据 §7 纪律，须另以**四类文件系统事实**核验：
> ① 产物/报告文件是否出现 ② 报告 mtime ③ 隔离副本 ④ `git status --short`。

| 批次 | agent | 内容 | 文件域（**允许**） | ⛔ 禁改域 |
|---|---|---|---|---|
| **`T-D1`** | `t-d1-target-vocab` | 5× target 的**三层词汇表**（`language.types` / `storage.column_types` / `action.cel_types`）+ **闭集注册**（`closedset_v2_test.go` 的 `v2.field_type.temporal`）+ 核对 `laravel.v2` 的过度声称注释 | `templates/*/target.v2.yaml` · `internal/conformance/closedset_v2_test.go` | `internal/bir/**` · `internal/pass/**` · `internal/lower/**` · `templates/*/overlays/**` · analytics 语料 |
| **`T-C`** | `t-c-lowering` | 3 处 `default→string` 静默降级（`internal/pass/lower.go` · `internal/lower/endpoint.go` · `internal/render/pipeline/crud_backend_vm.go`）**定位 + 定性 + fail-closed 修法** | 上述三文件 + 相关测试 | `templates/**` · `internal/bir/**` · `closedset_v2_test.go` · analytics 语料 |
| **`T-D2`** | `t-d2-frontend-registry` | 两前端 `overlays/registry.yaml` **四张表**（`widgets`/`field_init`/`field_setup`/`field_mount`）+ `fields/date/`·`fields/datetime/` 四件套 | `templates/vue.v2/overlays/**` · `templates/vue-cap.v2/overlays/**` | `templates/*/target.v2.yaml` · 三 backend `templates/**` · `internal/**`（只读）· analytics 语料 |

**三批共同写死的硬要求**（均来自本轮实证，见 §35 与 memory §22/§25/§29/§34）：
1. 🔴 **闸门必须先塞垃圾验证会变红**，并附**失败原文**。⛔ 「只读注释」不算证明。
2. 🔴 **基线口径写全三要素**：单跑 `conformance --extension analytics.x6` = **109**；裸跑 = **50**；⛔ **不带** `--level`；⛔ **不用** `regress.sh conformance`（`:265` 硬编码 `--level all`）；⛔ **不用**仓库根 `./scc`（陈旧 ⇒ 假红）；改完**必须重新 `go build`**（- 本轮实测旧二进制 mtime `03:33` 早于 `9f2a6fe` 的教训）。
3. 🔴 **禁改域逐批列明**，并在报告 §7 显式列「我**没**改什么」。
4. 🔴 报告 §8 必须分「**实测**」与「**仅静态阅读**」两栏（静态阅读上限 = 「倾向」）。
5. ⛔ 三批均**不 `git add` / `git commit`**，改动留工作区由 lead 代提。
6. 📌 **T-D2 的已知跨批依赖**（如实报告即可，属**成功**结果）：两前端 `target.v2.yaml` 的 `language.types` 当前**不含** `date`/`datetime`（也**不含** `timestamp`/`bigint`），该表归 `T-D1`；若闸门闭集取自 `language.types`，则 T-D2 端到端生效**须待 T-D1 落地** ⇒ 已要求 T-D2 ⛔ 越界改 `target.v2.yaml`。
7. 📌 **T-C 的架构约束**：`date` 的**物理存储类型换 target 就变** ⇒ ⛔ 不得在 Go 里硬编码；正确方向是**让边界不静默（fail-closed）**，⛔ 不是「再加一个硬编码分支」。⇒ 已要求 T-C 在报告里写出**否决过的方案与理由**。

---

## 37. 🔴 lead **派发失误**：禁改域未构成「划分」⇒ 产生两不管空档（2026-10-13 05:3x）

### 37.1 三批的**文件系统事实**（依 §7 纪律核验，非采信自述）

| 核验项 | 实测 |
|---|---|
| 报告 | `R29-TC-lowering.md`（05:22）· `R29-TD2-frontend-registry.md`（05:23）· `R29-TD1-target-vocab.md`（05:30）—— 三份均**已落盘** |
| 修改文件 | **13 个**（`M`）：`internal/conformance/closedset_v2_test.go` · `internal/lower/endpoint.go` · `internal/pass/lower.go` · `internal/render/pipeline/{backend_schema_guard_test.go,crud_backend_vm.go}` · `internal/render/v2/target.go` · `templates/{gin.v2,laravel-cap.v2,laravel.v2,vue-cap.v2,vue.v2}/target.v2.yaml` · `templates/{vue.v2,vue-cap.v2}/overlays/registry.yaml` |
| 新增 | `internal/lower/endpoint_temporal_test.go` · `internal/pass/lower_temporal_test.go` · `internal/render/pipeline/temporal_column_test.go` · `templates/{vue.v2,vue-cap.v2}/overlays/fields/{date,datetime}/` |
| `git diff --stat` | **13 files changed, +222/−19** |

### 37.2 🔴 失误本身：**两份禁改域互相矛盾，交集无人认领**

| 批次 | 我在 prompt 里写的禁改域 | 判给谁 |
|---|---|---|
| `T-D1` | 「`templates/*/overlays/**`（属 **T-D2**）」 | T-D2 |
| `T-D2` | 「`templates/gin.v2/**` · `templates/laravel.v2/**` · `templates/laravel-cap.v2/**`（属 **T-D1**）」 | T-D1 |
| ⇒ **交集** `templates/<backend>.v2/overlays/**` | **两处都说「不属于自己」** | **无人** |

**后果**：闭集注册真正需要的**后端 `columns` 片段**（`templates/<backend>.v2/overlays/columns/{date,datetime}.*.jet` + `registry.yaml` 的 `columns` 段）**无人有权创建**。
⇒ 两个 agent 都**正确地**按字面拒绝动它，并**都主动上报**了这个空档 —— 这是**正面行为**，⛔ 不得记成「agent 未完成」或「agent 越界」。
⇒ 📌 **新增纪律（memory §35）**：**多批并行的禁改域必须构成一个「划分」**；派发前必须把「本批可能被触及的文件全集」与各批的允许/禁改域做**交叉核对**，确保**没有任何交集同时落在两批的禁改域里**。
⚠️ 同源教训：这与 §25「文件域边界必须实证」是**两步**——§25 管「**每批的边界对不对**」，§35 管「**多批的边界合起来是否覆盖完备且互不重叠**」。

### 37.3 裁决：改派 **T-D1** 落后端 `columns`（**选项 2 变体**）

- **授权 T-D1** 落 `templates/{laravel.v2,laravel-cap.v2,gin.v2}/overlays/columns/{date,datetime}.*` + `registry.yaml` 的 `columns` 段。理由：① 它的**闭集闸门正需要它**（关键路径）② 它已有**实测过的补丁**与 `columns` 范式知识 ③ ⚠️ 要求 **`gin.v2` 按自己的既有范式落**（Go target，⛔ 不得照抄 PHP 的 `$table->date(...)`）。
- **T-D2 不再动任何文件**（已收工；多余往返 ⇒ 无效循环是本项目已多次实测的失败形态）。
- ⛔ **T-D1 不得碰** `templates/{vue.v2,vue-cap.v2}/overlays/**`（T-D2 已交付，重复改会互相覆盖）。

### 37.4 裁决：**v1 不在本批范围**（三条理由）

**不覆盖** `templates/laravel/**` · `templates/laravel-cap/**` · `templates/vue/**` · `templates/vue-cap/**`：
1. owner 裁的闭环是「**三 backend + 两前端**」= **5 个 v2 target**（`gin.v2`/`laravel.v2`/`laravel-cap.v2`/`vue.v2`/`vue-cap.v2`）；
2. v1 管线**已计划在 B 批删除**（T-C 报告引 `runner.go:964-968`）；
3. 现语料**零** `date` 声明 ⇒ v1 的失败（`crud_frontend.go:94-98` → `overlay_registry.go:189-205`；`templates/laravel/overlays/registry.yaml` 的 `columns.date`）是 **fail-closed 且当前不可达**，**不是静默**。
⇒ 如实登记为「**v1 未覆盖，属 fail-closed 能力缺口，随 v1 删除批次自然闭合**」（T-D1 与 T-D2 两批都各自独立登记了该风险，判定**成立但按设计接受**）。

### 37.5 🔴 T-D1 的两处发现：**闭集注册的阻塞有两道，任务书 §2.1 结论不完整**

| # | 阻塞 | 说明 |
|---|---|---|
| 1 | **后端 `columns` 片段缺失** | 即 §37.2 的空档 —— 我任务书只写了 `action.cel_types` 一道，**漏了这一道** |
| 2 | ⚠️ **前端也是硬依赖** | 探针走 `compileForCoverage` **同时渲染 BackendTarget + FrontendTarget** ⇒ 前端 `language.types` 缺 `date` 也是硬依赖（T-D1 已加：`vue.v2`/`vue-cap.v2` 各 **+6** 行） |

⇒ 这是对 lead 任务书 §2.1「当前 @HEAD **只**因 `templates/*/target.v2.yaml` 未声明而失败」的**更正**：结论**不完整**（只列出一半）。
⇒ 📌 **报法纪律再次生效**：agent 报「你的任务书与文件系统不符」是**在守纪律**，⛔ 不得因结论对自己不利而要求重确认。

### 37.6 T-C 的第 4 处（**R27 漏掉**）+ 修法定性

- 🔴 **新增第 4 处**：`internal/pass/lower.go` 的 `fieldConstraints`（**v1 兄弟路径**）—— 同一函数名/同一 `default → string 255` 形状，R27 §3 **只点了 3 处**。⇒ R27 的清单**不完整**，已更正。
- **修法**（lead 已**逐行审 diff**确认）：4 处的 `default` 一律从「**fabricate `string`**」改为「**carry the declared type through**」：
  - `internal/pass/lower.go:351` `col.Type = f.Type`（原 `"string"`）
  - `internal/render/pipeline/crud_backend_vm.go:370` `mc.Type = c.Type`（原 `"string"`）
  - `internal/lower/endpoint.go` 与 `internal/pass/lower.go` 的 `fieldConstraints` 各加 `case "date", "datetime":`（**inert**，与 `boolean` 同姿态），并给 `default` 加「防御性」注释
  - ⇒ 效果：未映射类型**不再被静默当成 text**，而是在渲染边界由 `Preflight("columns", …)` **loud fail**
  - ⇒ ✅ **符合最高架构原则**（物理拼法是 target 的决定）；✅ **fail-closed**；✅ 4 处注释都明确写了「the physical spelling is the target vocabulary's decision」
- ⚠️ **lead 专项审计**：T-C **修改了既有 guard 测试** `internal/render/pipeline/backend_schema_guard_test.go`（**±20 行**）—— 这是「改断言掩盖缺陷」的高危信号，故**先审 diff 再采信**。
  ⇒ 实测结论：改动**仅限文档注释**与 `documentedStringFallbacks["string"]` 的 **reason 文本**；`toMigTableCaseArms` 与**单向判据（schema ⊆ switch）本身未变**，map 仍**恰一个** `string` 条目 ⇒ **不是放宽断言**，属「修法改变了 default 语义，故同步其说明文本」。**采信**。

### 37.7 基线（**三批均报**，尚待在 §38 由 lead 复现）

单跑 `--extension analytics.x6` = **T0 109 / 0 skipped**（与 §35.1 一致）；裸跑 = **T0 50**。
⚠️ **T-D1 报 `go test ./...` 有 2 红**，根因是**它自己新增的 2 个闭集注册项**：后端 `columns` 片段缺失时**必然红** ⇒ 已派 T-D1 补 `columns`（§37.3）。**该红不是外部回归**，而是**新闸门的正确行为**。

### 37.8 本批新登记的独立待办（**不处理**）

| # | 项 | 说明 |
|---|---|---|
| **N6** | `templates/vue.v2/overlays/fields/integer/*` 与 `fields/string/*` **逐字节相同**，且 `integer` 在 `registry.yaml` **不引用**该目录（映射到 `fields/string/...`）⇒ **死目录**（v1 遗留）。`vue-cap.v2` 同。 | 属 **v1 遗留死物**，与 temporal 无关；**本批不动**（⛔ 不为「整洁」扩大范围）。登记待 v1 删除批次一并清理。 |

---

## 38. `T-C` / `T-D1` / `T-D2` 收口（2026-10-13 05:5x）· 🔴 **并更正 §35 的一处采信错误**

### 38.1 lead 独立复现（**不采信自述**）

| # | 复现项 | lead 实测 |
|---|---|---|
| 1 | 全量测试 | `go test -count=1 ./...`（**非缓存**，15s）⇒ **全绿** |
| 2 | 基线①单跑 | `/tmp/scc-regress/integrate-sc-mini-501/scc conformance --extension analytics.x6` ⇒ **T0 109 / 0 skipped**（**未移动**） |
| 3 | 基线②裸跑 | 同上不带 `--extension` ⇒ **T0 50 / 0 skipped**（**未移动**） |
| 4 | 后端 `columns` 片段 | **6 个已落**：`templates/gin.v2/overlays/columns/{date,datetime}.jet` · `templates/laravel.v2/.../{date,datetime}.php.jet` · `templates/laravel-cap.v2/.../{date,datetime}.php.jet` + 3× `registry.yaml` 的 `columns` 段 |

### 38.2 🔴 T-C 的三个新闸门 —— **lead 亲做注入实验**（三次均**变红**，三次均**精确还原**）

| 注入 | 变红的测试 | 失败原文（摘） | 还原核验 |
|---|---|---|---|
| `crud_backend_vm.go` `mc.Type = c.Type` → `"string"` | `TestToMigTableCarriesTemporalColumnType` | `toMigTable("date") = "string", want "date" (declared type carried through)` + `degraded the column to "string"`（date×2 / datetime×2 两断言全中） | `git diff --numstat` 回到 **+11/−1**，复跑 `ok` |
| `pass/lower.go` `col.Type = f.Type` → `"string"` | `TestBuildTableCarriesTemporalColumnType` | `column "visited_on" lowered to type "string", want "date" — a temporal type must not be silently degraded`（visited_on + checked_in_at） | 回到 **+27/−1** |
| 删 `case "date", "datetime":`（`fieldConstraints`） | `TestFieldConstraintsTemporalEmitNoStringClaim` | 3 条断言全中：`fieldConstraints(date) = [string Max:255], want no constraint` / `datetime` 同 / `required date constraints = [required, string]`（原为**该函数断言全中**） | 用备份还原，`lower.go.leadbak` 已删（`git status` 无残留），复跑 `ok` |

⇒ ✅ **三个闸门都是活的**。（本项目纪律：「**只有能变红的才算接活**」）

### 38.3 既有 guard 测试改动的**专项审计**（高风险信号 ⇒ 先审 diff 再采信）

`internal/render/pipeline/backend_schema_guard_test.go` 被 T-C 改了 **+12/−8**。**逐行审 diff** 结论：
**改动全部落在文档注释块**（`documentedStringFallbacks` 上方的说明）与 `documentedStringFallbacks["string"]` 的 **reason 文本**；
`toMigTableCaseArms`（判据本体）与**单向判据 `schema ⊆ switch`** **未变**，map 仍**恰一个** `string` 条目。
⇒ **不是放宽断言**，属「修法改变了 default 语义（`"string"` → `c.Type`），故同步其说明文本」。**采信**。

### 38.4 T-D1 的范式选择 —— lead 逐条核对（发现一处**不能照抄**的陷阱）

- ✅ `gin.v2` 用 **`.jet`**（Go/SQLite）：`date.jet` / `datetime.jet` 与 `timestamp.jet` **逐字节同形**（`, \n  {{ .Name }} TEXT{{ if .Nullable }}…NOT NULL…`）⇒ 符合 SQLite 无 date/time 存储类、RFC-0023 D4 裁 `TEXT`。
- ✅ `laravel.v2` / `laravel-cap.v2` 用 **`.php.jet`**：`$table->date('…')` / `$table->dateTime('…')`，形状与 `boolean.php.jet` / `integer.php.jet` **完全同形**（缩进 12 空格 + `{{ if .Nullable }}->nullable(){{ end }};`）。
- 🔴 **陷阱（若照抄 timestamp 会得到空片段）**：`templates/laravel.v2/overlays/columns/timestamp.php.jet` 实测是 **0 字节** —— 因为 Laravel 的 system timestamp 由 `templates/laravel.v2/overlays/migration.php.jet:13` 的 **表级** `$table->timestamps()` 承担，**不存在逐列片段**。
  ⇒ T-D1 **没有**照抄 `timestamp`，而选了 `boolean`/`integer` 范式 —— **正确**（照抄 timestamp 会让 `date`/`datetime` 渲染成**空片段**，即「闸门过了但产物缺列」这一最危险形态）。
  📌 与 memory §34「先数清谁有哪张表」**同族**：**同一个 target 内部，不同键的片段范式也可能不同** —— `registry.yaml` 的一张表里的键**未必同构**。
- ✅ `storage.column_types` 与 `columns` 片段**互相一致**：laravel `DATE`/`DATETIME` ↔ `$table->date()`/`dateTime()`；gin `TEXT` ↔ `TEXT`。

### 38.5 T-D2 的前端交付

两 target 各 **4 张表 × +2 行 = +8 行** + `overlays/fields/{date,datetime}/` 各 **4 文件**（合计 **16 个新文件**）。
- ✅ **仓内证据**：TDesign 由 `templates/vue.v2/skeleton/package.json:14`（`"tdesign-vue-next": "^1.13.0"`）与 `skeleton/src/main.ts:2-3` 证实。
- ⚠️ **外网文档（无仓内证据，登记为 evidence boundary）**：`t-date-picker` 这一**组件名与其 props 语义**（`enable-time-picker` / `format` / `value-type`）**全仓无先例**（实测 `grep` 只命中 T-D2 自己新增的两个文件）⇒ 属**推断**，本机**未做前端 typecheck**（`--level 2` 已知有 npm/tdesign 间歇故障，本项目登记 4 次）。
  ⇒ 登记为**待验证项**（**N7**）。
- ✅ 形态与 RFC-0023 §6.7 的**规范 layout 一致**：`date` = `YYYY-MM-DD` ↔ Go layout `2006-01-02`；`datetime` = `YYYY-MM-DD HH:mm:ss` ↔ `2006-01-02 15:04:05`。

### 38.6 🔴🔴 **T-B 回归（lead 亲测 + 单变量归因）：`service.x6` 的越界探针被 `datetime` 收编**

**发现经过**：lead 为验证 T-D2 的「表内缺键 ⇒ 编译失败」闸门而**注入垃圾**（删 `vue.v2` registry 的 `widgets.money`）跑六扩展聚合 —— 闸门**没红**，却撞出一条**无关的、早已存在的红**。

| 提交（隔离 worktree 检出） | `--extension service.x6` |
|---|---|
| `84cb832`（**T-B 之前**） | ✅ **T0 67 passed / 0 skipped** |
| **`9f2a6fe`（T-B 本身）** | 🔴 `conformance failed: CONF-001 service.x6.negative_patch.svc.019_param_type_outside_closed_set: expected CAP-019, got no diagnostics` |
| 当前工作树（T-B + T-C/D1/D2） | 🔴 同一 case，`negative case unexpectedly compiled` |
| 当前工作树 + **lead 一行修正** | ✅ **T0 67 passed / 0 skipped** |

**根因**：`conformance/extensions/service.x6/manifest.yaml:158` 的负例 `svc.019_param_type_outside_closed_set` **用 `datetime` 当「越界探针」**（`expect_codes: [CAP-019]`）。T-B 把 `date`/`datetime` 收进 `allowedFieldTypes` ⇒ 该探针**不再越界** ⇒ 补丁**编译成功** ⇒ 负例**假绿** ⇒ `CONF-001`。

⚠️ **T-B 只修了 Go 侧的同一个探针，漏了语料侧**：`internal/bir/capabilities_test.go:133` 的 `datetime` → `tensor` **已改**（其报告 §8.1 有记），但 `conformance/extensions/service.x6/manifest.yaml:158` **未改**。
⇒ **全仓复核**：`grep` 确认语料侧**仅此一处**用已被收编的类型当越界探针（其余为 `median_distinct`/`quarter`/`fortnight`/`biweekly`/`sliding`/`pdf`/`computed`，均仍越界）。

**修正（lead 亲执行，1 处）**：`value: datetime` → **`value: tensor`**（仍越界；与 T-B 在 Go 侧的选择一致），并把**原因**写进该 case 的 `description`。

### 38.7 🔴 **更正 §35.1 第 5 行与 §35.7 —— lead 此前的采信是错的**

§35.1 记「单跑 **109** / 裸跑 **50** 未移动」⇒ 采信了 T-B 的「**无 golden 因 `date`/`datetime` 变化**」。**该采信错误**：

| 口径 | 是否含 `service.x6` | 能否看见本回归 |
|---|---|---|
| 单跑 `--extension analytics.x6`（T-B 与 lead 都只用过这条） | ⛔ **不含** | ❌ **看不见** |
| 裸跑 `conformance`（50 条，无扩展） | ⛔ **不含** | ❌ **看不见** |
| 单跑 `--extension service.x6` | ✅ 含 | ✅ **看见了** |

⇒ **T-B 的「无 golden 变化」是取样不完整的假绿**；而 lead **照抄了同一口径**，等于**复制了它的盲区**。
⇒ 📌 **纪律（memory §37，本轮新增）**：**「给闭集加成员」时，必须全仓搜索该闭集成员的「越界探针」使用点**（Go 测试 **+ conformance manifest + examples + schema 负例**）；
   ⛔ 只改「当前测试」不算。⚠️ 本条的**反面同族**是 memory §29（「闸门存在 ≠ 闸门覆盖到新对象」）：§29 管「**新成员不被门控拦住**」，本条管「**旧探针因新成员失去越界性质 ⇒ 负例假绿**」。
⇒ 📌 **对 §16 的强化**：「凡『N/M 通过』必须写**取样全集**」在此再次命中 —— 这次不是「低估等价程度」，而是**漏检**（**假绿**，方向更危险）。
   ⚠️ **lead 自省**：我**明知** §16 与 §8 都要求「取样扩展」，却仍然只用了 T-B 给的两条口径、没有**换一条口径交叉验证**。⇒ **纪律：复现他人基线时，⛔ 不得沿用他人选定的取样；必须至少另换一条口径。**

### 38.8 本批新登记的待验证项

| # | 项 | 说明 |
|---|---|---|
| **N7** | 前端 `t-date-picker` 的**组件名与 props 语义**无仓内先例 | 仓内只证实 **TDesign 被使用**（`vue.v2/skeleton/package.json:14`）；组件 API 属**外网文档 ⇒ 推断**。本机未做前端 typecheck（`--level 2` 有已知 npm/tdesign 间歇故障）。⇒ 待有前端 typecheck 通道时验证；**不得**在文档里写成「已验证」。 |

### 38.9 提交序列（本轮末段）

| 提交 | 内容 |
|---|---|
| **`91b77f5`** | `feat(temporal): T-C/T-D1/T-D2 —— date/datetime 在 lowering 与 5 个 v2 target 上贯通`（**44 files**：17 `M` + 27 新增，含 3 份 R29 报告） |
| **`7cce721`** | `fix(conformance): svc.019 越界探针 datetime -> tensor`（§38.6 的 T-B 回归，**lead 亲修**） |
| **`f53be4b`** | `docs(planning): §38 收口 + 更正 §35 的采信错误` + memory §37–§40 |

⇒ 提交后 `git status --short` **仅** `?? .workbuddy/skills/scc-lowcost-regress.zip`（安装残留，§26 定性）。隔离 worktree `/tmp/r29-preTB`、`/tmp/r29-tb` **已 `git worktree remove --force` 清理**（`git worktree list` 已无它们）。

---

## 39. 📌 派发记录：`T-E`（analytics 语料解禁，依赖 `T-D1` ✓ 已满足）

> ⚠️ 同样：**本节只是「记录已写」**，须另以文件系统事实核验。

| 项 | 内容 |
|---|---|
| agent | `t-e-analytics-unblock` |
| **依据** | `conformance/extensions/analytics.x6/manifest.yaml:18-29` 与 `input/business.ir.yaml:22-27` **自述**：「`PRES-039/044/045` need a declarable date or datetime field and **BIR 0.3's allowedFieldTypes has neither**」⇒ **该缺口已由 RFC-0023 关闭** |
| **任务** | ① 语料升到 BIR `0.5` 并声明真实时态字段 ② **还原替代 / 清理 co-fire 说明**（`neg.pres-039/044/045/046`）③ 补**正例**时态 bucket（含 golden SQL）④ 头部注释更新 ⑤ `expected/analytics.json` / `catalog.json` 若变动须给出 **sc-mini 契约对应位置**（N1 路线 A：产出迁就消费者） |
| **文件域** | `conformance/extensions/analytics.x6/**` + 报告 |
| ⛔ **禁改域** | `link`/`within_days_before_close`/`compare`/`duration`/`per`（**owner 裁「全部另批」= T-F**）· `internal/**` 与 `templates/**`（**只读**；若判断必须改才能让时态 bucket 工作 ⇒ 停手报告，那是新一批）· 其它扩展语料（含 `reporting.x6` 的**同类** bucket 缺口 —— **只报告不动手**） |
| **硬要求** | ① `go build` 后用自己的二进制（⛔ 不用仓库根 `./scc`）② 改前基线 **109 / 裸跑 50**，**本批预期让 109 变动**，须给出新旧两个数字并说明属计划内 ③ **golden 每一处改动逐条给理由**，⛔ 绝不为变绿改断言 ④ ⛔ 不跑 `targets.x6`（单跑 ~47min）⑤ ⛔ 不 `git add`/`commit` |
| **⚠️ 已知连带** | 语料从 `0.2` 升 `0.5` 可能影响其它判据；且 **`analytics.x6 = 109` 被本项目多处文档当作基线** ⇒ 若变动，须在报告显著位置写出**新基线**（lead 收口时会同步更新各处引用） |


---

## 40. N4 / N5 落地 + 本轮验证数字 + `T-E` 活性核实（2026-10-13）

### 40.1 落地 owner 裁决 N4（`docs/rfcs/README.md`，提交 `cb5aaa0`）

| 动作 | 内容 |
|---|---|
| 修状态行 | `RFC-0016` 行 `draft` → **`accepted`**（依据：`RFC-0016-endpoint-identity-key.md:5` 自述 `` `accepted`（owner 批准 2026-10-04）· 批次 1+2 已实施 ``） |
| 补五行 | Index 在 `RFC-0017` 行之后、`RFC-0023` 行之前插入 `RFC-0018`–`RFC-0022` |

五行状态**逐条取自各文件自身 `Status` 行**（§14：不转述、亲自读）：

| RFC | 文件 `Status` 原文摘 | Index 写入 |
|---|---|---|
| RFC-0018 | `` `accepted`（owner 裁决 2026-10-05，裁决记录…） `` | `accepted` |
| RFC-0019 | `` `accepted`（owner 裁决 2026-10-05…；once 通配最小扩展获认可） `` | `accepted` |
| RFC-0020 | `` `accepted`（2026-10-09 owner 审阅通过：Q1–Q6 全部裁决…） `` | `accepted` |
| RFC-0021 | `` `draft`（待 owner 审阅；本 RFC 只做设计…） `` | `draft` |
| RFC-0022 | `` `proposed`（待 owner 审阅；本 RFC 只做落点裁决…） `` | `proposed` |

⇒ Index 的列语义是**生命周期状态**，故只写裸状态词（与既有 RFC-0001–0015 行一致）；日期 / 批次等细节留在各 RFC 正文，
⛔ **不复写到索引**（否则每份 RFC 有两个 drift 源）。

### 40.2 落地 owner 裁决 N5（编号争用消歧脚注）

Index 表下方加一段 blockquote，四条事实**逐条亲验**：

| 事实 | 证据 |
|---|---|
| 该文件**存在** | `spec/03-rfc/0023-pipeline-arch-review.md`（13012 B，mtime 2026-10-05 02:53） |
| **未归属** | 引入提交 `8287ce2`，提交标题含 `(unattributed)` |
| 内容**与整合计划无关** | 该草稿自身头部：`> **范围**: c7ca4aa..HEAD 全部 29 次提交`，为 sc-mini 侧管线架构审查 |
| 已有权威记为「无关草稿」 | `docs/planning/integrate-sc-mini/reports/workspace-closure-2026-10-08.md:63` 原文：「**spec/03-rfc/0023-pipeline-arch-review.md 为无关草稿**……与 integrate-sc-mini 计划无关联。」 |

⚠️ **路径勘误（§14 纪律本轮命中一次）**：上一轮摘要把该文件记为
`docs/planning/integrate-sc-mini/workspace-closure-2026-10-08.md`（**漏了 `reports/`**）⇒ 按该路径 `Read` / `Grep` 直接报 **ENOENT**。
**若照抄摘要写脚注，就会往权威文档里写进一个不存在的路径。** 实测存在的路径是
`docs/planning/integrate-sc-mini/reports/workspace-closure-2026-10-08.md`。
⇒ 📌 对 §14 的加强：**「内部文档的行号也必须验」应扩为「内部文档的行号与路径都必须验」**，且**摘要/转述不算验证**。

### 40.3 本轮验证数字（lead 亲跑）

**取样口径与全集**（§16 硬要求）：

| 口径 | 命令 | 结果 |
|---|---|---|
| 六扩展**聚合** | `conformance --extension {presentation,wire,reporting,service,analytics,actions}.x6` | **T0 216 / 0 skipped** · T1 3 / 0 · T2 13 / 0 |
| 单跑 `presentation.x6` | `conformance --extension presentation.x6` | T0 **77** / 0 |
| 单跑 `wire.x6` | 同上 | T0 **51** / 0 |
| 单跑 `reporting.x6` | 同上 | T0 **79** / 0 |
| 单跑 `service.x6` | 同上 | T0 **67** / 0 |
| 单跑 `analytics.x6` | 同上 | T0 **109** / 0 |
| 单跑 `actions.x6` | 同上 | ⏳ 本次运行**未采到**（后台任务当时仍在跑） |
| 单跑 `targets.x6` | 同上 | ⏳ **未跑**（单跑 ~47min，memory §15：一次批一条判据） |

**取样全集**：① 聚合口径 = 上列 **6 个** extension 的 manifest 条目（**不含** `targets.x6`）；
② 单跑口径 = `conformance/extensions/` 下**逐个**扩展目录，本次覆盖 7 个中的 **5** 个。
⇒ ⛔ **不得**把这 5 个数字读成「7 个扩展全绿」；`actions.x6` / `targets.x6` **状态未知**（memory §3.8：凡「N/M 通过」必须给未执行数）。

⚠️ **与 memory §16 表格的差异未归因**：§16 记「聚合（重复 `--extension` 六扩展）= T0 **194** / T1 3 / T2 13」，
本轮同口径得 **216**（T1/T2 不变，T0 **+22**）。**lead 未做单变量归因**（最可能的贡献者是 `d09de03` 迁入 analytics 24 条负例，
但 +22 ≠ 该提交的 +21，**差 1 条，不得硬凑**）⇒ 本条**只登记观测值，不写归因结论**（§12：结论强度不得超过证据强度）。

**二进制口径（重要）**：用的是 `/tmp/scc-regress/integrate-sc-mini-501/scc`（`regress.sh build` 产物），
⛔ 非仓库根 `./scc`（陈旧二进制，memory §8）。
⚠️ 该二进制 mtime = **05:46**，系 **`T-E` 在本轮运行途中重建**（`BIN_DIR` 按 `repo+uid` 共享，memory §8）。
**这不污染结论**：重建时刻（05:46）工作树的 `internal/**` 与 `templates/**` 已全部提交于 `91b77f5` / `7cce721`（05:43），
且 `T-E` 的禁改域明确含 `internal/**` + `templates/**`（**只读**）⇒ 该二进制与 HEAD 的 Go/模板面**等价**。
⚠️ 但须记：**共享 `BIN_DIR` 下「跑测途中被他人重建」是 memory §15 已登记的已知代价，本轮实测命中一次。**

### 40.4 `T-E` 活性核实（§7 四类文件系统事实）

> §7 纪律：⛔ 不得以文档里的「在途 agent」列表为判据；✅ 必须逐项验文件系统事实。

| 事实类别 | 观测 | 判定 |
|---|---|---|
| ① 工作目录 / 产物 | `/tmp/te-case`、`/tmp/te-s45`、`/tmp/te-scratch` 创建于 **05:47–05:48** | ✅ **在跑** |
| ② 报告 mtime | `reports/` 最新仍是 `R29-TD1-target-vocab.md`（05:37），**无** `R30-*` / `T-E` 报告 | ⏳ 未收口 |
| ③ 仓库改动 | `git status --short` **无** `conformance/extensions/analytics.x6/**` | ⏳ 未落盘 |
| ④ 二进制 | `/tmp/scc-regress/…/scc` **05:46 被重建**（非本任务所为 ⇒ 只能来自 `T-E` 的 build） | ✅ 在跑（间接证据） |

⇒ **结论：`T-E` 确已启动并在推进**（与 R25 首轮「三批零产物」不同）。
⚠️ 但**尚不可**按「已交付」处理；收口仍须等 ②③ 出现。

### 40.5 🔴 新发现 **N8**（**未经 owner 裁决，本批 ⛔ 未动手**）

`docs/rfcs/` 下存在**两个同号「伴随文档」**，与 N5 的**对象不同**：

| 文件 | 性质（**自述**，非 lead 推断） | 引入提交 |
|---|---|---|
| `RFC-0020-revision-ownership-ring.md` | 「RFC-0020 **修订提案**：ownership 的环归属 …… **本提案不改原文**，按项目惯例单独追加本文」 | `ac1eaad` |
| `RFC-0021-decision-brief.md` | 「RFC-0021 **决策材料** …… **决策辅助**，不修改 RFC-0021 正文，不实现任何代码」 | `c3efce4` |

- 二者**没有** `draft` / `review` / `accepted` 这类**生命周期** `Status` ⇒ 按 N4 的裁决口径（「状态取各文件自身 `Status`」）
  **不应**在 Index 单列行。**本批已按此执行**（未加行），此点无需再裁。
- 但读者在 `docs/rfcs/` 内会看到 **`RFC-0020` / `RFC-0021` 各出现两次** ⇒ 与 N5 属**同族问题、不同对象**：
  N5 = **异目录、内容无关**的草稿；N8 = **同目录、同号、有意为之**的伴随文档。
- ⇒ **待裁（N8）**：是否在 README 的 `## Authoring` 段补一句**惯例说明**
  （伴随文档以「编号-用途后缀」命名 · ⛔ 不单列索引行 · ⛔ 不占用 RFC 序号）。
  **lead 未擅自动手**——N5 的裁决对象是 `spec/03-rfc/0023-*`，⛔ **不得**据此把脚注扩张到新对象。

### 40.6 提交序列（本轮）

| 提交 | 内容 |
|---|---|
| **`fc34361`** | `docs(rfc): RFC-0023 落地 owner 二次裁决 —— §6.7 要求1 承载层改判 target 入参校验面 + Errata 之二（零回归证伪）+ U6` |
| **`cb5aaa0`** | `docs(rfcs): 落地 owner 裁决 N4+N5 —— Index 补齐 RFC-0018..0022 五行、修 RFC-0016 状态行、加 0023 编号争用消歧脚注` |

⇒ 提交后 `git status --short` **仅** `?? .workbuddy/skills/scc-lowcost-regress.zip`
（skill 安装残留，§26 已定性；mtime **2026-10-09**，**非本轮产生**，不属任何 agent 清单
⇒ 按 §17 定性为「**保留、不入库**」，且**本批 ⛔ 未把它加入索引**）。

### 40.7 本批新增待验证项

| # | 项 | 说明 |
|---|---|---|
| **N8** | 同号伴随文档的惯例说明 | 见 §40.5；**待 owner 裁决** |
| **N9** | `actions.x6` / `targets.x6` 单跑数字**未知** | 见 §40.3；⛔ 不得视为通过。`targets.x6` 与 T-D1 的 target 词汇改动**直接相关**（`language.types` / `storage.column_types` / `action.cel_types`），属**应当补跑**的一条 |


---

## 41. ✅ `T-E` 收口（analytics 语料时态解禁）· 基线 109 → **111** · 闸门覆盖缺口新发现

> **交付报告**：[`reports/R30-TE-analytics-unblock.md`](reports/R30-TE-analytics-unblock.md)。
> ⛔ 报告 = **待证声明**；下表全部是 **lead 亲跑/亲读的复现结果**（§3 纪律：以 repository 内容为准）。

### 41.1 lead 独立复现（逐条，非转述）

| # | T-E 的声明 | lead 复现方式 | 结果 |
|---|---|---|---|
| 1 | `go test ./...` 全绿 | `go test -count=1 ./...` | ✅ **21 个包 `ok`，0 FAIL** |
| 2 | 单跑 `analytics.x6` 109 → **111** | `scc conformance --extension analytics.x6`（自建二进制） | ✅ **T0 111 / 0 skipped** |
| 3 | 裸跑 **50 不变** | `scc conformance` | ✅ **T0 50 / 0 skipped** |
| 4 | 10 个既有 SQL golden **逐字节不变** | `git status --short` | ✅ 仅 `analytics.json` / `catalog.json` 变，`expected/sql/` 下 **无任何既有文件**被改 |
| 5 | 新增 2 个 `visits_by_month` SQL golden | `ls expected/sql/` | ✅ **12** 文件 = 6 查询 × 2 方言（原 10 + 新 2） |
| 6 | **111 的分解** `47 + 14 + 50` | 独立清点：`- id: ` 计数 / `ls expected/sql/` / 裸跑 | ✅ `47` 条 manifest 判据 + `14` 工件（**12** SQL + `analytics.json` + `catalog.json`）+ `50` 基础套件 = **111**（改前 = `47+12+50 = 109`）|
| 7 | `agui_e2e_test.go` 的查询数 pin `5 → 6` **不是放宽断言** | 独立清点 `input/analysis.yaml` 的 query | ✅ `grep -cE '^  - id: '` = **6**（`visits_by_status` / `scoped_total` / `visits_by_customer_level` / `visits_by_priority` / `customer_stats` / **`visits_by_month`**） ⇒ 语料**合法地**多了 1 个查询，pin 必须随动 |
| 8 | `events_all.ndjson` / `results.json` 重生成**纯增量** | `git diff` 逐行读 | ✅ 两文件**只增不改**：`events_all` +3 行（新查询的 columns/row/params）、`results.json` +6 行（`visits_by_month` 条目）；**无一行既有内容被改或删除** |
| 9 | `results.json` 的值真实 | 手算 seed | ✅ seed 6 条拜访中第 6 条 `visited_on=2025-12-31` 落在 `[2026-01-01, 2026-02-01)` 之外 ⇒ 窗内 5 条、桶 `2026-01` ⇒ 与重生成值 `{visit_count: 5, visited_on: "2026-01"}` 一致 |
| 10 | 新 golden 与 sc-mini 契约**逐字段相等** | **⚠️ lead 换了自己的取样**：直接读 `SC/examples/agent-analytics/golden/analytics.json` 的 `visits_by_month` **整个条目**逐键比对（未沿用 T-E 的比对脚本/行号） | ✅ 共有键 `id/label/file/date_column/order/params/columns` **逐字段相等**（含 `params` 两条 `bound{day,-179}` / `bound{day,1}`、`columns` 的 `role`/`bucket`/`agg`）；本仓多出 `entity/table/subject/files`（既有已知超集，memory §19），**sc-mini 侧没有本仓缺失的键** |
| 11 | 新 SQL 满足 RFC-0023 §6.7 要求 2（半开区间） | 读两个 golden | ✅ `WHERE visits.visited_on >= :from AND visits.visited_on < :to`；**无**裸 `<=` / `=` 命中时态列 |

### 41.2 🔴 lead 亲做「塞垃圾变红」——新增 golden 确**接活**（§3.4 / §5.1）

新增 golden 有「**从没被比较**」的风险（memory §3.4 实测过先例）。**lead 亲自注入**：

```
注入：visits_by_month.sqlite.sql 尾追一行 `-- GARBAGE INJECTED BY LEAD MUTATION TEST`
结果：conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:
        first difference at sql/visits_by_month.sqlite.sql:10
        golden:    -- GARBAGE INJECTED BY LEAD MUTATION TEST
        generated:
还原：sha256 90dd9e76e0a71d037bf3eed6185d3970da1499349ea9a6965b810b7b32f5eafb（注入前 == 还原后）
```

⇒ ✅ **该 golden 确实参与比较**，且失败信息**精确报出差异行**。⛔ 不是死 golden。

### 41.3 🔴 **lead 的一次错误推理及其更正**（自省，写入纪律）

我曾据「3 个 bucket case 现在 `pass`」推断「**co-fire 已被消除**」（理由：若多发了 PRES-044，负例会因诊断不匹配而失败）。
**该推理是错的**——它建立在一个我**没有验证过**的比较语义假设上。实测：

| 事实 | 位置 | 含义 |
|---|---|---|
| `runNegativePatchCase` 对 `expect_codes` 逐码 `hasDiagnosticCode` | `internal/conformance/negativepatch.go:954-958` | **包含**语义，**无**「不得有额外码」检查 |
| `hasDiagnosticCode` 只判「该码存在且为 error」 | `internal/conformance/runner.go:921-928` | 同上 |

⇒ **`negative_patch` 的通过/失败与 co-fire 完全无关**。我随后**改用真正能判定的手段**复现（见 41.4）。
⇒ 📌 **纪律**：**「某闸门绿了」只有在「该闸门确实断言了你关心的那件事」时才是证据**。
   与本项目既有 §29（「闸门存在 ≠ 闸门覆盖到新对象」）**同族**，但更隐蔽：§29 是**门没接上对象**，本条是**门接上了、但它断言的属性不是你推理的那个属性**。

### 41.4 lead 独立复现 co-fire 两变体（真实手段）

方法：把语料的 query0（`visits_by_status`）的维度字段分别改成 `status`(enum) / `visited_on`(date)，各加 `bucket: decade`，
用 `scc analytics <dir> -o <out>` 编译并数 PRES-044。
⚠️ **口径更正**：`scc compile` **不跑分析轨**（两变体都 0 条 PRES-044，是**假阴性**）⇒ 必须用 **`scc analytics`**。

| 变体 | query0 维度 | PRES-044 条数 | 诊断原文（实测） |
|---|---|---|---|
| **A**（**旧** patch 形态） | `{ field: status, bucket: decade }` | 🔴 **2** | ① `...dimensions[0].bucket: bucket "decade" is outside the closed set day\|month\|quarter\|week\|year`<br>② `...dimensions[0].field: bucket groups Visit.status (type enum); bucket applies only to date or datetime fields` |
| **B**（**新** patch 形态） | `{ field: visited_on, bucket: decade }` | ✅ **1** | 仅 ①（越界臂） |

⇒ ✅ **T-E 的 co-fire 结论独立成立**，与其报告 §8 表格**逐字一致**（含两条诊断的原文）。

### 41.5 🔴 **新发现的闸门覆盖缺口（N10，本轮最重要的一条）**

由 41.3 + 41.4 合成一个**必须裁决**的事实：

> 3 个 bucket case 把 patch 的 bucket 字段从 `status` 移到 `visited_on`（消除 co-fire），
> **但闸门在改前也 pass、改后也 pass** ⇒ 该改进**不被任何闸门保护**，随时可被无声回退。

**修法在仓内现成**：`absentCodes` 字段**已存在**，但只接在 `positivePatchCase` 上——
`internal/conformance/negativepatch.go:175`（`positivePatchCase.absentCodes`），
而 `negativePatchCase`（`:150-160`）**没有**该字段。⇒ 把 `absent_codes` 也接到 `negative_patch` 即可（**纯增性、opt-in**，不影响未声明它的既有 case）。

📌 本条与 §16 的关系：这是第三种「**闸门看着全绿但其实没在管这件事**」的形态 ——
① §29「门没接上新对象」② §37「探针因闭集扩容失去越界性质 ⇒ 负例假绿」③ **本条「门的断言语义比你以为的弱」**。

### 41.6 基线变更：单跑 `analytics.x6` **109 → 111**（新基线）

| 口径（三要素写全） | 值 |
|---|---|
| 单跑 `scc conformance --extension analytics.x6`（**不带** `--level`） | **T0 111 / 0 skipped**（新基线） |
| 裸跑 `scc conformance` | **T0 50 / 0 skipped**（未移动） |
| 二进制 | `go build -o /tmp/scc-regress/integrate-sc-mini-501/scc ./cmd/scc`，⛔ 非仓库根 `./scc` |

⚠️ **不追改历史**：`PROGRESS.md` 与各 `reports/R*.md` 中记录的 `109` 是**其测量时刻的真值**，⛔ **一律不改**。
但为避免误用，此处登记仍写 `109` 的**现存位置**：`PROGRESS.md:2014 · :2088 · :2251 · :2253 · :2294 · :2403 · :2573 · :2607 · :2705 · :2776 · :2794 · :2852 · :2896 · :2951`
（以及 `reports/` 下 9 份历史报告）。**需引用基线时，以本节为准。**

### 41.7 `T-E` 对任务书的三处更正（**全部成立**，lead 逐条复核）

| # | 任务书的说法 | T-E 的反证 | lead 复核 |
|---|---|---|---|
| ① | `neg.pres-044-bad-bucket` 的 description 含「PRES-044 also fires …」（任务书标 `:428-440`） | 该 case 的 description **没有**这句；引文正文在 `pres-045`（`:443`）与 `pres-046`（`:559`） | ✅ **成立**。`git show HEAD:…manifest.yaml \| sed -n '428,440p'` = 431 行是该 case 的 description，**无** co-fire 句；`sed -n '441,446p'` 证明引文在 **443** 行。⇒ 任务书 4 行中 **3 行的行号/归属需更正** |
| ② | 语料 `manifest.yaml:1` 的 `version: "0.2"` 应升到 0.5 | 它是 **conformance manifest 的 schema 版本**，与 BIR 文档版本无关（其余 5 个扩展同写 `0.2`/`0.1`） | ✅ **成立**。实测 `manifest.yaml:1-2` = `version: "0.2"` / `extension: analytics.x6`；本批**只升** `input/business.ir.yaml` |
| ③ | 任务书称「`expected/` 下 12 个文件此前是不变式」 | 实为 **10 SQL + `analytics.json` + `catalog.json` = 12** | ✅ **成立**；本批 `analytics.json`/`catalog.json` 变、10 个既有 SQL 不变、新增 2 个 ⇒ 现 **14** |

⇒ 📌 归因：**lead 的派发任务书错了 3 处**（⛔ 不记成 agent 偏差）。T-E 的更正**带反证数据**，符合「推翻 + 反证 + 更强结论」范式。

### 41.8 待裁决项（本轮更新）

| # | 项 | 状态 |
|---|---|---|
| **N8** | 同号伴随文档的惯例说明 | ✅ **owner 已裁「Authoring 段加惯例说明」** ⇒ 已落地（`docs/rfcs/README.md` `## Authoring` 的「伴随文档」小节） |
| **N10** | `negative_patch` 的 `expect_codes` 是**包含**语义 ⇒ 不检测 co-fire；`absent_codes` 只接在 `positive_patch` | 🔴 **待裁**：是否把 `absent_codes` 接到 `negative_patch`（修法现成、纯增性） |
| **N11** | 3 个 bucket case 的 co-fire 消除**不被闸门保护** | 🔴 **待裁**（依赖 N10）：N10 落地后给 `pres-045`/`pres-046` 补 `absent_codes: [PRES-044]` |
| **O1** | `internal/analytics/sqlgen.go:500` `layout := paramLayout("date")` **写死**；`paramLayout` 全仓**仅此一个调用者**（`grep -rn paramLayout internal/` 实测）⇒ `paramLayout("datetime")` 分支**不可达**（`window.go:128-133` 的 datetime 放宽形同未接线） | 🔴 **待裁**：window 边界参数是否须服从字段存储格式？（RFC-0023 §6.7 要求 1 的相关面）。lead **已亲验行号与调用者**，属真实缺口 |
| **O2** | `reporting.x6` 同类缺口（无时态字段 ⇒ 无 bucket/date_field 正例） | ⚠️ T-E **只报告不动手**（符合禁改域）；留待 reporting 批次 |
| **O3** | 5 处 `require.date_field: created_at` 中 3 处带 `link` | ⚠️ owner 已裁「另批」⇒ 归 **T-F** |
| **N9** | `actions.x6` / `targets.x6` 单跑数字未采到（`targets.x6` 与 T-D1 的 target 词汇改动**直接相关**） | 🔴 **仍应补跑** |

### 41.9 提交序列（本轮）

| 提交 | 内容 |
|---|---|
| **`fc34361`** | RFC-0023 落地 owner 二次裁决（§6.7 要求 1 承载层 + Errata 之二 + U6） |
| **`cb5aaa0`** | RFC 索引 N4 + N5 |
| **`b0105c2`** | PROGRESS §40 |
| **`22d2007`** | memory §14 扩展 + §8 表格标注 + 当日日志 |
| **`<本提交>`** | `feat(analytics): T-E 语料时态解禁（BIR 0.5 + visited_on 正例）+ N8 Authoring 惯例说明 + PROGRESS §41` |


---

## 42. N9 补跑完成（7 扩展全覆盖）· owner 三项裁决 · 新未决 **O1b** · 派发 T-G / T-H

### 42.1 ✅ N9 关闭：`actions.x6` / `targets.x6` 补跑结果

| 扩展 | 单跑 T0 | T1 | T2 | measured at |
|---|---|---|---|---|
| `presentation.x6` | **77** | — | — | HEAD `cb5aaa0` 期（**pre-T-E**） |
| `wire.x6` | **51** | — | — | 同上 |
| `reporting.x6` | **79** | — | — | 同上 |
| `service.x6` | **67** | — | — | 同上 |
| `analytics.x6` | **111** | — | — | HEAD `3372804`（**post-T-E**） |
| `actions.x6` | **83** | **3** | **13** | HEAD `7a9b00a` 期 |
| `targets.x6` | **50** | **20** | **15** | HEAD `7a9b00a` 期 |

全部 **0 skipped**、**exit=0**。

- ⚠️ **本表不是「同一提交上的一次性一致快照」**：前 4 行测于 pre-T-E，后 3 行测于 post-T-E。
  T-E 只改 `analytics.x6` 语料与 `internal/conformance` 的**测试数据**（⛔ 不是被测的 Go 代码）⇒ 前 4 行**预期不移动**，
  但**本轮未重新测量** —— 原因是 `T-G` 正在改 `analytics.x6/manifest.yaml`，**此刻测量会读到半成品**。
  ⇒ 一致快照待 `T-G`/`T-H` 落地后由 lead 统一重取（并写进 §43）。
  ⛔ **不得**把本表当成「一致性基线」引用。
- ✅ **`targets.x6` 的 `T1 = 20` 全过** 正是 N9 里最想要的那条判据：**T-D1 在 5 个 target 上新增 `date`/`datetime` 词汇
  未破坏 target static 验证**。
- ⏱️ `targets.x6` 单跑实测 **~1h18m**（其中含 `t1.target_verify.procurement.laravel.build_and_routes` 的**真实 Laravel 构建**）
  ⇒ 与 memory §15 的「一次批一条判据」一致；也说明这不是纯静态检查。

### 42.2 owner 的三项裁决（本轮）

| # | 问题 | 裁决 |
|---|---|---|
| **N10** | `negative_patch` 的 `expect_codes` 是**包含**语义 ⇒ 不检测 co-fire；是否把 `absent_codes` 接上去 | ✅ **字段接线 + 语料补断言** |
| **O1** | `windowPredicates` 把 `paramLayout("date")` 写死 ⇒ datetime 分支不可达，怎么处置 | ✅ **按字段类型取 layout** |
| — | 批次顺序 | ✅ **先 N10，再 T-F** |

### 42.3 🔴 新未决问题 **O1b**（owner 的 O1 裁决**只覆盖一半**）

| 锚点来源 | BIR 声明类型是否可得 | owner 的 O1 裁决是否有定义 |
|---|---|---|
| **显式 `date_field`**（如 `Visit.visited_on`） | ✅ 可得 —— 编译期用 `ent.Field(anchor).Type`（对照 `internal/analytics/validate.go:128-133`） | ✅ **有定义** ⇒ 本批可落地 |
| **系统锚点** `created_at` / `updated_at` | ⛔ **不可得** | 🔴 **无定义** ⇒ 见下 |

**系统锚点的事实链（逐条已亲验）**：
1. 闭集：`internal/pattern/reporting.go:125` = `var systemDateFields = map[string]bool{"created_at": true, "updated_at": true}`；
   访问器 `IsSystemDateField` 在 `internal/pattern/vocabulary.go:95`。
2. 接受点：`internal/analytics/validate.go:130-132` —— `anchor == "" ⇒ "created_at"`，且 **`IsSystemDateField(anchor)` 为真时直接 `return nil`**，**根本不查实体字段** ⇒ 无从读类型。
3. 默认常量：`internal/analytics/compile.go:373` `const SystemDateAnchor = "created_at"`。
4. 它们**只在 lowering 层**被定型：`internal/pass/lower.go:368` 与 `:459` 的 `tir.Column{Name: "created_at", Type: "timestamp", …}` ⇒ 该类型**不在 BIR 分析轨的类型词汇里**（分析轨的类型判据是 `pattern.TemporalFieldTypes()` = `date` / `datetime`）。

⚠️ **影响面（若把系统锚点判为 `datetime`）**：所有**未声明 `date_field`** 的查询，其 `analytics.json` 的
`params[].kind` / `layout` 会由 `date` / `2006-01-02` 变为 `datetime` / `2006-01-02 15:04:05`；
而 sc-mini 权威 golden 的对应值正是 `"kind": "date"`, `"layout": "2006-01-02"` ⇒ 属**契约值变更**（N1 路线 A 下即产出与消费者契约相抵）。
在 `analytics.x6` 语料里，6 个查询中有 **5 个**走系统锚点。

⇒ **lead 处置**：本批（`T-H`）**只做有定义的那一半**（显式锚点按类型取 layout），系统锚点**保持现状**
（`Kind:"date"` / `Layout:"2006-01-02"`），并在其报告里登记 **O1b**。⛔ **不臆定**其类型。

### 42.4 派发记录：`T-G` / `T-H`（并行；文件域互斥）

> ⚠️ 同 §36/§39：**本节只是「记录已写」**，须另以文件系统事实核验（§7）。

| 项 | **`T-G`** | **`T-H`** |
|---|---|---|
| agent | `t-g-absent-codes` | `t-h-param-layout` |
| 任务 | ① 给 YAML entry 加 `absent_codes` ② `negativePatchCase` 加 `absentCodes` ③ 接上判定循环（**谓词与同 case 的 `expect_codes` 对称** = `hasDiagnosticCode`，error 级）④ `pres-045`/`pres-046` 各加 `absent_codes: [PRES-044]` | 把显式 `date_field` 的 BIR 类型接到 `windowPredicates`，`Layout` 走 `paramLayout(type)`、`Kind` 随之 |
| **关键实验** | ① 恢复 co-fire（删 `field → visited_on` patch）⇒ **必须变红**（贴逐字失败原文）② 还原 ⇒ 回绿 ③ 注入不存在的码 `PRES-999` ⇒ **应保持绿**（无反假阳性） | ① 回退成 `paramLayout("date")` ⇒ 新测试**必须变红** ② 还原 ⇒ 回绿 |
| 文件域 | `internal/conformance/**` + `conformance/extensions/analytics.x6/manifest.yaml` + 报告 | `internal/analytics/**` + 报告 |
| ⛔ 禁改域 | `internal/analytics/**` · `templates/**` · 其它扩展语料 · `analytics.x6/expected/**` · `internal/conformance/testdata/**` | **全部** `conformance/**` · `internal/conformance/**` · `templates/**` · `internal/bir/**` · `internal/pass/**` · `internal/lower/**` · `internal/render/**` · `internal/pattern/**` |
| 报告 | `reports/R31-TG-negativepatch-absent.md` | `reports/R31-TH-param-layout.md` |
| 二进制 | `/tmp/scc-tg/scc`（**独立**） | `/tmp/scc-th/scc`（**独立**） |

📌 **本轮吸取的教训直接落进派发**：上一轮实测到「两批共享 `BIN_DIR` ⇒ 我方跑测途中被对方 `regress.sh build` 重建」
（§40.3）⇒ 本批**明确要求各自独立 `BIN_DIR`**，⛔ 不再共用 `/tmp/scc-regress/<repo>-<uid>/scc`。

⚠️ **仍未保护的一条**（`T-G` 报告中须如实登记，lead 已在其 prompt 中要求）：`neg.pres-044-bad-bucket` 的
「**恰好一条** PRES-044」**无法**用 `absent_codes` 表达（它自己就 expect `PRES-044`）⇒ 需**计数型**断言（本批不做）。
⇒ 登记为 **N12**。

### 42.5 待办/待裁（本轮更新）

| # | 项 | 状态 |
|---|---|---|
| **N9** | `actions.x6` / `targets.x6` 单跑数字 | ✅ **已关闭**（见 §42.1） |
| **N10** | `absent_codes` 接到 `negative_patch` | 🔄 **已裁并派发**（`T-G`） |
| **N11** | 3 个 bucket case 的 co-fire 消除不被闸门保护 | 🔄 **随 `N10` 落地**（`pres-045`/`pres-046`） |
| **N12** | `pres-044` 的「恰好一条 PRES-044」仍无保护（需计数型断言） | 🔴 **新登记，待裁** |
| **O1** | window layout 按字段类型取 | 🔄 **已裁并派发**（`T-H`） |
| **O1b** | **系统锚点**（`created_at`/`updated_at`）无 BIR 声明类型 ⇒ O1 裁决在此**无定义** | 🔴 **新登记，待裁**（见 §42.3） |
| **T-F** | `duration` / `link_days` / `per` / `compare`（owner 裁「另批」） | ⏳ **待 `T-G` 收口后派**（与 `T-G` 同改 `analytics.x6` 语料 ⇒ **不可并行**） |
| **O2** | `reporting.x6` 缺时态正例（T-E 只报告） | ⏳ 留待 reporting 批次 |


---

## 43. ✅ `T-G` / `T-H` 收口 · **T-G 推翻 lead 前提（第 4 次）** · 决定性 A/B 实验

> 两批均**未 `git add`/`commit`**（按派发要求），由 lead 代提。以下**全部**是 lead 亲跑/亲读的复现结果（§3 纪律）。

### 43.1 `T-H`（window 参数 layout 按 BIR 类型）—— lead 独立复核 8 项

| # | 检查 | lead 的做法 | 结果 |
|---|---|---|---|
| 1 | diff 审读 | 逐行读 `internal/analytics/compile.go` / `sqlgen.go` | ✅ `dateFieldKind` 精确镜像 `validateDateField` 的系统锚点边界（`anchor=="" \|\| pattern.IsSystemDateField ⇒ ""`）；`compileRequire` 改用 **require 自己的**实体视图取字段（锚点在 require 的表上）—— 两处判断都对 |
| 2 | 隔离测试 | `go test -count=1 ./internal/analytics/...` | ✅ 绿 |
| 3 | 四条断言 | `go test -v -run TestWindowLayoutFollowsAnchorType` | ✅ `date`→`date`/`2006-01-02`；`datetime`→`datetime`/`2006-01-02 15:04:05`；**系统锚点→仍 `date`**（O1b 边界守住）；**`require` 第二调用点**→`datetime` |
| 4 | **注入实验（lead 亲做）** | 把 `kind := anchorKind` 注入成 `kind := "date"` | ✅ **FAIL**，且日志显示**只有** datetime / require-datetime 两例翻成 `date`、date/system 两例仍绿 ⇒ 断言**确具区分力**。sha256 `82ae434f…6e28` 注入前==还原后；还原后回绿 |
| 5 | golden 零改动 | `git status --short -- conformance/extensions/analytics.x6/expected/` | ✅ 空 |
| 6 | **契约面（用 lead 自己的二进制）** | `scc analytics …/input -o … --backend laravel --subject finance` 重生成**全部**产出并逐字节比对 | ✅ **14/14 IDENTICAL**（`analytics.json`、`catalog.json`、12 个 SQL） |
| 7 | 未扩键 | **lead 自己写的**递归键路径脚本 + 泄漏检索 | ✅ `42 == 42`、`equal: True`、双向差集皆空；`DateFieldKind` 在**全部产物**中不存在；两处 struct 字段均标 `json:"-" yaml:"-"` |
| 8 | O1b 影响面清单 | 逐个验路径存在性 + 独立清点系统锚点 | ✅ T-H 列的 3 个文件**全部存在**；系统锚点 query **5/6**（独立数出） |

⚠️ **lead 派发文字一处不准**（归因 lead，⛔ 不记成 agent 偏差）：我在 prompt 里引的「sc-mini 权威 golden
`examples/agent-analytics/golden/analytics.json`」位于 **sc-mini 仓库**（`/Users/edo/Projects/sc-mini/…`），**不在本工作树**；
本仓自己的 golden 是 `conformance/extensions/analytics.x6/expected/analytics.json`。T-H 主动指出并用了正确的比对对象。

### 43.2 🔴 `T-G` **推翻了 lead 的前提**（本项目第 4 次「agent 更正 lead」，且这次推翻的是**机制**）

**我派发时写的前提**：在 `runNegativePatchCase`（`internal/conformance/negativepatch.go`）里接上 `absent_codes` 即可。
**T-G 的反证**：`analytics.x6` 的负例**不走** `runNegativePatchCase`，而由**独立 runner** `RunAnalyticsNegativeCases`
（`internal/conformance/analytics.go:43`）执行，它**只查 `expectCodes`、从不读 `absentCodes`** ⇒ **只接共享 runner 会让断言静默失效。**
T-G 因此把新断言抽成 helper `assertDiagnosticCodesAbsent`，**同时接到两个 runner**。

**lead 的独立验证（不止采信报告）**：

| 验证 | 我的做法 | 结果 |
|---|---|---|
| 结构 | `grep -rn RunNegativePatchCases` + 读 `negativepatch.go:865-883` | ✅ 共享 runner 是 `RunNegativePatchCases`（`:872`）；其调用点 `actions.go:53` 与 `runner.go:623/638/665/801`；**`analytics.go:17-63` 自带注释「Why it is separate from RunNegativePatchCases」** ⇒ T-G 的机制描述成立 |
| 语料面 | `ls conformance/extensions/` | ✅ **只有 6 个目录**（actions/analytics/presentation/reporting/service/wire）；**`targets.x6` 不是目录**，是 Go 内注册的扩展（`runner.go:104` 白名单 + `:230` 派发到 `targetlayer.go`）⇒ T-G 的「扩展计数 6」成立，我 §42.1 的「`conformance/extensions/` 下逐个扩展目录（7 个）」**措辞不准，此处更正** |
| 改动面 | `git diff -- conformance/extensions/analytics.x6/manifest.yaml` | ✅ **精确只加 2 行**：`neg.pres-045-bucket-no-window` 与 `neg.pres-046-compare-bucket` 各 `absent_codes: [PRES-044]`；`pres-044-bad-bucket` **未动**（与派发一致） |
| 零 schema 变化 | `grep -n "AbsentCodes" negativepatch.go` + 查 diff 是否新增该字段 | ✅ `entry.AbsentCodes` **本批前已存在**（`:53`）；diff 里**只有接线** `absentCodes: entry.AbsentCodes` ⇒ 「零 schema 变化」成立 |
| 单测含判别用例 | 读 `negativepatch_test.go` 新测试 | ✅ 5 个用例含 **`warning severity is not counted as present`** ⇒ 恰好钉住「为何用 `hasDiagnosticCode` 而非 `hasDiagnostic`」这个易错点 |

### 43.3 🔴 **lead 自己设计的决定性 A/B 实验（(d)，T-G 未做）**

T-G 的实验 (a)(b)(c) 只证明「断言会变红 / 会回绿 / 不假阳性」，**不证明「`analytics.go` 那条接线是生效点」**（若共享 runner 其实也管用，结论会不同）。
⇒ 我做了受控对照，**同一份 co-fire 注入**，只切换 `analytics.go` 的接线：

| 组 | `analytics.go` 接线 | manifest 注入 | 结果 |
|---|---|---|---|
| A（= 实验 (a)） | ✅ 接上 | 恢复 co-fire（删 `field → visited_on`） | 🔴 **`CONF-001 analytics.x6.negative_patch.neg.pres-045-bucket-no-window: case neg.pres-045-bucket-no-window: expected no PRES-044, got PRES-045, PRES-044`** |
| B（= 我的 (d)） | ⛔ 摘掉（`_ = tc.absentCodes`） | **同一**注入 | ✅ **111 passed / 0 skipped**（断言失效） |

⇒ **结论：`analytics.go` 才是生效点；只接共享 runner 确实会让新断言静默失效。** T-G 的更正**由受控 A/B 证实**，⛔ 不是采纳其自述。
两个文件均按 sha256 精确还原（`analytics.go` = `c7579f59…a47b`，`manifest` = `96f075bb…413d`），还原后 **111/0**。

**其余三个实验（lead 逐字复现，与 T-G 报告一致）**：
- (a) 红：`…expected no PRES-044, got PRES-045, PRES-044`（与 T-G 逐字相同）
- (b) 还原：sha256 `96f075bb098ffd33ebc183ce512a45259a8447775a0a3406a90df43955b5413d` 与改前一致 ⇒ 回绿 **111/0**
- (c) 注入不存在的码 `absent_codes: [PRES-999]` ⇒ **保持 111/0**（无反假阳性）

### 43.4 全量口径（lead 亲跑）

| 口径 | 结果 |
|---|---|
| `go test -count=1 ./...`（含两批改动） | ✅ **20 个包 `ok`，0 FAIL**（含 `internal/conformance` 12.8s） |
| 单跑 `conformance --extension analytics.x6` | ✅ **T0 111 / 0 skipped** |
| 裸跑 `conformance` | ✅ **T0 50 / 0 skipped** |
| 向后兼容（5 个语料扩展逐个复跑） | ✅ `presentation 77` · `wire 51` · `reporting 79` · `service 67`（**与改动前逐数一致**）；⚠️ `actions.x6` **见 §43.5** |
| 契约面 | ✅ 14/14 产出逐字节等于 golden（§43.1 #6） |

⚠️ **一致基线快照仍未取全**（§42.1 的承诺）：`actions.x6` 与 `targets.x6` 未在本提交上重测，**六扩展聚合亦未重测**
⇒ 待 §43.5 的 `actions.x6` 完成后补齐，⛔ 不得先用 §42.1 的旧值代替。

### 43.5 ⚠️ 环境缺陷：`actions.x6` 在**前台**通道启动即死（如实报告）

实测：`scc conformance --extension actions.x6` 在**前台**执行 ⇒ **输出为空 + exit=137（SIGTERM）**；
加 `--level 1` 同样 137；而**后台通道**下它**正常运行**（日志持续增长）。
⇒ **不是本批代码问题**（同一二进制、同一命令，仅执行通道不同），属 memory §7 已登记的本机 SIGTERM 现象。
⇒ 处置：改用后台通道复跑，结果记入 §44。⛔ **在此之前不得声称 `actions.x6` 已验非回归**（它走共享 runner，`actions.go:53`）。
📌 **纪律（新增）**：**前台 137 + 空输出**这类「启动即死」现象，应先用**换执行通道**（后台 / 分片）区分「本机 SIGTERM」与「代码崩溃」，
⛔ 不要把 137 直接当成被测物的失败。

### 43.6 未达成项（如实登记，⛔ 不得写成已保护）

| # | 项 | 说明 |
|---|---|---|
| **N12** | `neg.pres-044-bad-bucket` 的「**恰好一条** PRES-044」仍无保护 | `absent_codes` 无法表达**计数**（该 case 自身就 expect `PRES-044`：实测 `status` 时发 2 条、`visited_on` 时发 1 条）。需**计数型**断言（如 `exactly_codes`）。⇒ **待裁** |
| — | 共享 runner 的新路径**当前无语料经过** | 其它 5 个语料扩展的 manifest **未声明** `absent_codes` ⇒ 该路径仅由单测覆盖（T-G 已如实登记） |
| — | `actions.x6` / `targets.x6` 本提交上的非回归 | 见 §43.5（`actions.x6`）/ §43.4 警告（`targets.x6`） |

### 43.7 提交序列（本轮）

| 提交 | 内容 |
|---|---|
| **`abb0c64`** | `feat(conformance): T-G —— absent_codes 接到两个 negative runner（共享 + analytics 独立 runner）；pres-045/046 补 PRES-044 缺席断言` |
| **`9878c4c`** | `fix(analytics): T-H —— window 参数 kind/layout 按锚点 BIR 类型取（接上不可达的 datetime 分支）；系统锚点保持 date（O1b）` |
| **`b40301a`(docs) + `ddd4fef`(memory)** | `docs(planning): §43 两批收口 + T-G 推翻 lead 前提（决定性 A/B）+ actions.x6 前台 137 环境缺陷` + memory |


---

## 44. ✅ `T-I` 收口（`exactly_codes`）· lead 独立复核 9 项 + 自设计两组注入 · **一致基线快照补齐**

> `T-I` 未 `git add`/`commit`（按派发要求），由 lead 代提（`58f8a4d`）。以下**全部**是 lead 亲跑/亲读的结果。

### 44.1 lead 独立复核 9 项（⛔ 不采信自述）

| # | 检查 | lead 的做法 | 结果 |
|---|---|---|---|
| 1 | 改动面 | `git diff --numstat` | ✅ 4 文件、**+171 / −0**（1/10/65/95），全为只增，与 `T-I` 自报一致 |
| 2 | **终态哈希** | `shasum -a 256` 四文件对报告 | ✅ **四个逐位一致**：`negativepatch.go 09e635f7…5342` · `analytics.go c24e14d0…36ce` · `test 6ca0a7a0…a542` · `manifest 404f4bfb…f744` |
| 3 | manifest 改动面 | `git diff -U3` | ✅ **精确 +1 行**（`expect_codes: [PRES-044]` 之后加 `exactly_codes: {PRES-044: 1}`，`:445`）；`pres-045`(`:465`)/`pres-046`(`:587`) 的 `absent_codes` **未碰** |
| 4 | helper 谓词 | 读 diff | ✅ **error 级计数**（`diag.Severity == diagnostic.SeverityError`），与 `hasDiagnosticCode` 同码空间；`len(want)==0` **早退** ⇒ 未声明该键的 case **零影响** |
| 5 | 放置位置 | `grep -n` | ✅ 紧邻 `assertDiagnosticCodesAbsent`(`:1043`) 之后（新 helper 注释起 `:1052`、函数体 `:1084-1101`） |
| 6 | 两处接线 | `grep -n` | ✅ `runNegativePatchCase`(`:978`) **与** `RunAnalyticsNegativeCases`(`:80`) 都接；`analytics.go` 是 analytics 的**唯一生效点** |
| 7 | 依赖是否既有 | `grep -n "func sortedNames"` + 查 diff | ✅ `sortedNames`(`:738`) **既有**、diff 中无新增 ⇒ **非新造** |
| 8 | 单测判别力 | 读 diff | ✅ 10 子用例，含**两个** warning 级判别用例（`want 1 fails`/`want 0 passes`）⇒ 比 `T-G` 的单条**更强** |
| 9 | 报告行号可核 | 逐条 `grep -n` 比对 | ✅ **全部成立**（见 §44.4） |

### 44.2 🔴 lead 自己设计的两组注入（与 `T-I` **不同的注入值**，直击「静默忽略」）

二进制 `/tmp/scc-lead-exact/scc`（**lead 自建**）。基线 **111/0, exit=0**。

| 组 | 注入 | 期望 | 实测 |
|---|---|---|---|
| **L1** | `{PRES-044: 1}` → **`{PRES-044: 2}`** | 变红 | 🔴 `CONF-001 analytics.x6.negative_patch.neg.pres-044-bad-bucket: case neg.pres-044-bad-bucket: expected PRES-044: want 2, got 1 (all: PRES-044)`，exit=1 |
| **L2** | → **`{PRES-999: 1}`** | 变红 | 🔴 `… expected PRES-999: want 1, got 0 (all: PRES-044)`，exit=1 |
| 还原 | `cp` 回备份（两次） | sha256 复原 | ✅ **两次均 `404f4bfb…f744`**（与改前逐位一致），还原后复跑 **111/0** |

- **L1 证明**：`exactly_codes` 的**值真被读取**、真实计数 = **1**、断言在 analytics 路径上**运行**。
- **L2 证明（`T-I` 未做，且是其 (iii) 的更强版）**：map **真被解析**，且**任意码名都会被检查**
  ⇒ **「manifest 键被静默忽略」这一失效形态被直接排除**。
  依据：若该键被静默忽略，`{PRES-999: 1}` 会**保持绿**；实测**变红**。
  ⚠️ `T-I` 的 (iii) 只测了 `{PRES-999: 0}`（**保持绿**）—— 零值在「被忽略」与「被正确处理」两种实现下**同为绿**，
  ⇒ **非零计数才有判别力**。这条判据由 lead 补上。
- ⛔ 与 §43.3 同范式：**不接受 agent 自述的因果，只接受受控对照。**

### 44.3 ✅ 一致基线快照（**兑现 §42.1 / §43.4 的承诺**）

**全部测于工作区含 `T-I` 改动（= 提交 `58f8a4d` 内容）· 二进制 `/tmp/scc-lead-exact/scc`（lead 自建）· 2026-10-13 16:5x–17:0x。**

| 口径 | 结果 |
|---|---|
| 全量单测 `go test -count=1 ./...` | ✅ **20 个包 `ok`，0 行 `FAIL`** |
| 单跑 `analytics.x6` | ✅ **T0 111 / 0 skipped**，exit=0 |
| 裸跑 `conformance` | ✅ **T0 50 / 0 skipped**，exit=0 |
| 单跑 `presentation.x6` | ✅ T0 **77** / 0 |
| 单跑 `wire.x6` | ✅ T0 **51** / 0 |
| 单跑 `reporting.x6` | ✅ T0 **79** / 0 |
| 单跑 `service.x6` | ✅ T0 **67** / 0 |
| 单跑 `actions.x6`（**后台通道**） | ✅ **T0 83 / T1 3 / T2 13 / 0 skipped**，exit=0（**11m42s**） |
| 单跑 `targets.x6` | ⚠️ **未在本提交上重测**（单跑 ~1h18m，含真实 Laravel 构建） |
| 六扩展聚合（重复 `--extension`） | ⚠️ **未重测** |

- 前 7 行**与改动前逐数一致** ⇒ 向后兼容成立。
- **`actions.x6` 的非回归由 lead 独立确认**（它走的正是 `T-I` 修改的**共享 runner**）⇒ §43.5 的**前台 137 到此完全闭合**。
- 🔴 **仍未取全**：`targets.x6` 与六扩展聚合 ⇒ ⛔ **不得**声称「同一提交上的一致基线快照已取全」，
  也 ⛔ 不得引用 §42.1 的旧值充当本提交值。

### 44.4 报告行号逐条核对（§14：内部文档的**行号与路径**都必须验）

| 报告声明 | 实测 | 判定 |
|---|---|---|
| `manifestTest` 的 `ExactlyCodes` 现 `:54-59` | `:59` | ✅ |
| `negativePatchCase` 字段 `:159-165` | `:162` | ✅ |
| 接线 `:924-930` | `:927` | ✅ |
| 共享 runner 调用 `:972-978` | `:978` | ✅ |
| helper `:1052-1102` | 注释起 `:1052`、函数体 `:1084-1101` | ✅（`:1102` 是尾随空行，±1 不影响引用） |
| `analytics.go` `:70-83` | 接线 `:80` | ✅ |
| manifest `exactly_codes` `:445` | `:445` | ✅ **精确** |
| `pres-045` 的 `absent_codes` `:465` · `pres-046` `:587` | `:465` / `:587` | ✅ **精确** |

⚠️ **lead 自省（本轮一次「差点误报」）**：我初次核对时用 `id:` 作锚点检索，得 `:447`/`:568`，
一度判为「报告两处行号错误」。实际 `T-I` 引的是 **`absent_codes` 行**（`:465`/`:587`）——
**报告是对的，我的检索锚点错了。**
⇒ 与 §3.2「断言提到某对象先确认它存在」**同型**：**下「有错」的结论前，先确认自己检索的是同一个对象。**
（⛔ 未修报告：报告无需修，需修的是我的核对方法。）

### 44.5 独立复核 `T-G` 的 §43.6 登记（由 🅓转述 升为 🅒亲读+实测）

`T-G` 登记「其它 5 个语料扩展的 manifest **未声明** `absent_codes` ⇒ 共享 runner 该路径仅单测覆盖」。
lead 按 case 类型**逐条归类**实测（脚本按最近的前置 `type:` 行归属）：

| 扩展 | `absent_codes` 处 | 所属 case 类型 |
|---|---|---|
| `actions.x6` | 2（`:30` / `:506`） | **均 `positive_patch`** |
| `presentation.x6` | 4 声明 + 1 注释（`:128`/`:195`/`:277`/`:382`，注释 `:263`） | **均 `positive_patch`** |
| `service.x6` | 1（`:30`） | **`positive_patch`** |
| `analytics.x6` | 2（`:465` / `:587`） | **均 `negative_patch`**（`T-G` 新增，走**独立** runner） |

⇒ ✅ **`T-G` 登记成立**：**没有任何其它扩展的 `negative_patch` case 声明 `absent_codes`**。
⇒ 同法核实 `exactly_codes`：**全仓仅 1 处声明**（`analytics.x6:445`，`negative_patch`，走**独立** runner）
⇒ **共享 runner 的 `exactly_codes` 路径同样为语料未经过**，仅单测覆盖。
⛔ **不得**写成「两处 runner 均有语料经过」。

### 44.6 未达成项（如实登记，⛔ 不得写成已保护）

| # | 项 | 说明 |
|---|---|---|
| 1 | `targets.x6` 与**六扩展聚合**未在本提交上重测 | 见 §44.3 |
| 2 | 共享 runner 的 `absent_codes` / `exactly_codes` 路径**仍无语料经过** | 见 §44.5 |
| 3 | `exactly_codes` **不表达**码顺序/位置，且**非 exact-set** | `T-I` 报告 §6 已如实登记，属**有意取舍** |
| 4 | `{X:0}` 与 `absent_codes: [X]` **语义重叠**（等价性仅由单测钉住） | 当前无 case 同时用两种写法 ⇒ **无既存 drift**；但两种拼写并存（`absent_codes` **9** 处实际声明 vs `exactly_codes` **1** 处） |

### 44.7 提交序列（本轮）

| 提交 | 内容 |
|---|---|
| **`58f8a4d`** | `feat(conformance): T-I —— 新增计数型断言 exactly_codes（error 级计数，接共享 + analytics 独立两个 runner）；neg.pres-044 补 {PRES-044: 1}`（**4 files, +171/−0**） |
| **`a27b7d3`** | `docs(planning): §44 T-I 收口 + R32 报告 + DECISION-JOURNAL D-17/D-18 更新` |
| **`b15d9ac`** | `chore(memory): T-I 收口日志`（⚠️ 同时携带**兄弟会话**的审计日志段与 `MEMORY.md` 索引式压缩，见 §44.8） |

### 44.8 ⚠️ 跨会话写入的**实际发生**（§19 纪律首次被真实触发）

本轮实测：`docs/planning/integrate-sc-mini/reports/` 下出现 **4 份** 非本会话产物
（`target-genericity-audit-2026-10-13{,-A-core,-B-pattern,-C-render-template}.md`），
且 `.workbuddy/memory/MEMORY.md` 被**另一会话重写**（542 行 → **51 行**索引式）、`2026-10-13.md` 被追加其审计段。

| 处置 | 内容 |
|---|---|
| 定性 | ✅ 兄弟会话的「Target 通用性审计」（三路并行 + 其 lead 复验）；其自述与内容自洽 |
| 报告文件 | ⛔ **不纳入本会话提交**（路径限定提交，全程未触碰） |
| `MEMORY.md` 压缩 | ✅ **定性采纳** —— 实测其**保留了本会话新增的两条要点**（「兄弟会话同时写入」与「`DECISION-JOURNAL.md`」），且既有纪律（闸门绿≠在管 · 文件系统事实是唯一判据 · 决定性 A/B · toybox 陷阱 · 提交路径限定 …）**未丢失** |
| 披露 | 该 memory 改动由 `b15d9ac` 携带，但**提交信息显式标注其来源为兄弟会话**，⛔ 不据为己有 |


---

## 45. 📌 owner 两项新裁决（T-F 拆分 · 词汇落点）+ 派发 `T-F1`

### 45.1 🔴 派发前取证**推翻了「T-F 四项一批」的可行性**

`T-F`（`duration`/`link_days`/`per`/`compare`）源自 D-04「全部另批」。派发前逐项取证，四项**性质差异极大**：

| 项 | 语言层 | IR | 校验码 | lowering | 规模 |
|---|---|---|---|---|---|
| `per` | ✅ `analytics/types.go:240` | ✅ `compile.go:125` | `PRES-064` **Active** | ⛔ `sqlgen.go:322-328` 显式 `return error` | 中 |
| `link_days` | ✅ `types.go:107,113-116` · `:68` | ✅ `RequireIR.Link`（`compile.go:107,112-116`） | `PRES-065` **Active** | ⛔ `sqlgen.go:334-340` 显式 `return error` | 小-中（**缺 dialect 日期算术词汇**） |
| `duration` | ⛔ **`Measure` 无 `Duration` 字段**（`types.go:236-242`） | ⛔ 无 | 仅 **Reserved**（`PRES-066`/`PRES-068`，`codes.go:288-289`） | ⛔ 无 | **大**（跨语言+IR+校验+两 dialect 日期差词汇+median 内联） |
| `compare` | ✅（仅 `Kind`） | ✅ `CompareIR{Kind}`（`compile.go:139-142`） | — | ⛔ `sqlgen.go:329-333` 显式 `return error` | 中-大；**R26 登记「平移在本仓的落法未定」** |

⚠️ 另发现一条**架构边界**：`link_days` 与 `duration` 都需要新的 dialect 日期拼法，而 `internal/analytics/sqlgen.go:53-60`
的接口注释**逐字**规定本包「holds no engine vocabulary of its own / takes no dependency on the render package」⇒ **必须跨层**。

### 45.2 ✅ owner 两项裁决

| # | 问题 | 裁决 |
|---|---|---|
| **D-19** | T-F 四项如何派发 | ✅ **拆 3+1，先 `link_days`**（① `link_days` → ② `per` → ③ `duration`；`compare` 单列待前提澄清） |
| **D-20** | 新 dialect 日期算术词汇落在哪一层 | ✅ **`SQLVocabulary` 接口加方法 + target 侧实现**（⛔ 不在 `internal/analytics` 里拼引擎词法） |

⇒ 两条已补录进 `DECISION-JOURNAL.md`（D-19 / D-20，含**全部候选原文**与可证伪判据）。台账现为 **21** 条。

### 45.3 派发 `T-F1`（`t-f1-link-days`）

**关键取证（lead 亲验，行号测于 `94efb8c`）**，已写进 prompt：

| 事实 | 证据 |
|---|---|
| 拒绝点在 `sqlgen.go:334-340`；`per`/`compare` 的拒绝在 `:322-328`/`:329-333` | 逐行亲读（**保留后两处不动**） |
| `SQLVocabulary` 是**消费者侧接口**，仅 4 个方法 | `sqlgen.go:53-76` 亲读 |
| 实现范式 = `dialectSpelling`（**臂为空 = 构建失败**、未知 dialect 报错） | `internal/render/v2/target.go:585-599` 亲读 |
| 词汇表落点 = `templates/laravel.v2/target.v2.yaml` 的 `storage:` 段 | `internal/conformance/analytics_artifacts.go:59` `const artifactTargetName = "laravel"` 亲读 |
| 语义参考（⛔ 不可照抄拼法） | `internal/render/pipeline/analytics.go:366-401`，link 分支 `:374-381` |

**任务书要点**：① 接口加**恰好一个**方法（带 dialect + 缺省即失败契约）② `target.go` 复用 `dialectSpelling` ③ 加 vocab（sqlite+mysql 两臂）；
④ 替换 `:334-340` 的拒绝分支；⑤ **语料正例**并用 **`S7A2_REGEN_SQL` 重生成 golden**（⛔ 严禁手写），重生成后逐行审 diff 确认既有 SQL 逐字节未变。

**四个必做实验**：(i) 常态绿 + 报新计数 · **(ii) 🔴 缺省即失败**（删 `mysql` 臂 ⇒ **必须变红**，还原 sha256 复原；
⛔「能编译通过」不算接活）· (iii) 塞垃圾进新 golden ⇒ `CONF-001` 指出首个差异位置 · (iv) **架构合规自证**（`grep` dialect 命中数不应显著增加）。

**验收**：`go test` 全绿 · 单跑 analytics（基线 **111**，测于 `58f8a4d` 内容）· 裸跑 **50** ·
`presentation 77`/`wire 51`/`reporting 79`/`service 67` · `actions.x6` = `83/3/13`（⚠️ **前台 137 须改后台通道**）。
二进制 **`/tmp/scc-tf1/scc`**（独立）。⛔ 禁改 `internal/analytics/**` 其余文件、其它扩展语料、既有判定逻辑；
⛔ 不 `git add`/`commit`。报告 `reports/R33-TF1-link-days.md`。停止条件：四实验 + 验收 + 报告写完即停；
`PRES-062`/`PRES-063` 只登记不动手。

⚠️ **与兄弟会话的边界已写进 prompt**：其产物（`reports/target-genericity-audit-*.md` 与 `.workbuddy/memory/**`）⛔ 不触碰、不提交。

### 45.4 待办（本轮更新）

| # | 项 | 状态 |
|---|---|---|
| `T-F1` | `link_days` lowering + 日期算术词汇 | ✅ **完成并验收通过**（`dd82453` `/` `b49a9fb` `/` `832e74c`；lead 独立复核见 §47） |
| `T-F2` | `per` lowering | ⏳ 待 `T-F1` 收口 |
| `T-F3` | `duration` | ⏳ **原「需先裁 Reserved 码转正」前置不成立**（§46.1）；真实门待 `t-f-scout` 判（`Measure` 加字段是否属规范级新增） |
| `compare` | 孪生查询发射 | ⏳ **原「平移落法前提未定」已被实测推翻 = 前提已落地**（§46.2）；剩余缺口待 `t-f-scout` 逐项列 |
| `targets.x6` / 六扩展聚合 | 本提交上的重测 | ⏳ 未做（§44.3） |
| **O2** | `reporting.x6` 缺时态正例 | ⏳ 留待 reporting 批次。⚠️ **形态已重新定性（§46.6），⛔ 不可按「加一条正例」派发** |
| **O3**（新） | `analytics.schema.json` 声明的 4 个列属性（`per`/`bucket`/`link_days`/`duration`）**既无消费者也无校验器** | ⏳ 待裁（§47.4）；与 §46.6 的 schema 定性同源 |
| 旧待裁 | N3（params 拆分）· Q1–Q4 · `WIRE-014` 翻 Active · `SKILL.md` once 策略 | ⏳ |

## §46 T-F 前置条件的再取证 —— 两处「待办表」错误框定被纠正

> 起因：`T-F1` 在途时我复验 §45.4 待办表本身（纪律见 memory「派发前逐项复验『待派发』表本身」）。
> 结果：**两行的前置描述都不成立**。两处均为**基于二手文档（R26 报告 / S7a 号位表）的转述**，未落到仓库事实上验过。

### 46.1 🔴 `PRES-066`/`PRES-068` 的「Reserved 转正」**不是输入门**，是实现的**强制输出**

**§45.4 原表述**：`T-F3 | duration（含 PRES-066/PRES-068 转正）| ⏳ 需先裁 Reserved 码转正`
⇒ 该表述暗示存在一个**需要 owner 裁决的前置**。**实测不存在。**

证据链（三条，均已亲验）：

| # | 对象 | 逐字内容 |
|---|---|---|
| 1 | `internal/diagnostic/codes.go:259-267` | 「StatusActive = the code is raised somewhere; StatusReserved = the number is allocated and its meaning is fixed, **but nothing raises it yet**. So a code is Active exactly when a raising call site exists」 |
| 2 | `internal/diagnostic/analysis_codes_test.go:154-200` | `TestActiveAnalysisCodesHaveARaisingSite` —— 注释 `:155-160` 逐字：「What must not happen is a Reserved code gaining a raiser, because that is the drift PAT-RPT-028 exhibited」；实现 `:184-200` 扫全仓非测试 Go 源码，Reserved 码**出现即红**（只排除 `codes.go` 与本测试自身两处「命名而非 raise」的合法点） |
| 3 | `internal/diagnostic/codes.go:288-289` | `PRES-066` / `PRES-068` 当前均 `Status: StatusReserved` |

⇒ **逻辑闭合**：`duration` 一旦落地并 raise 这两码，`Status` **必须**同步改 `Active`，否则测试 2 变红。
⇒ 因此「转正」是**与实现同一次提交内的机械动作**，⛔ 不是独立裁决项。
⚠️ 精确边界：反过来仍成立 —— 「不加 raiser」的实现方式（如只做 lowering 不做校验）可以让它们保持 `Reserved`。但 `PRES-066` 的含义就是 duration 值的合法性校验，与 `duration` 落地同一件事。

### 46.2 🔴 `compare` 的「平移落法前提未定」**已落地**（R26 登记被实测推翻）

**§45.4 原表述**：`compare | 孪生查询发射 | ⏳ 需先澄清「平移落法」前提（R26 登记未定）`
**R26 报告原话**（`reports/R26-analytics-capability.md`）：
- `:100`：「本仓窗口模型是**单个** `WindowIR{...}`…发射时把**同一个** window 同时赋给 from/to…sc-mini 是**逐边** `Bound{anchor,years?,months?,days?}`。`applyCompareShift` 在 sc-mini 是直接改 `Bound.Months/-Years`——**本仓无此结构**」
- `:194`：「**`compare` 平移在本仓的具体落法未定**：取决于 `r26-shape` 是否落地「逐边 `bound`」」

**实测：该结构已存在，且是活代码。**

| 对象 | 内容 |
|---|---|
| `internal/analytics/window.go:33-40` | `type Bound struct { Anchor string; Years int; Months int; Days int }` —— **即 R26 说「本仓无此结构」的那个结构** |
| `internal/analytics/window.go:62-97` | `func windowBounds(w *WindowIR) (from, to Bound)` —— 返回**逐边两侧** |
| `internal/analytics/window.go:103-115` | `func shiftBound(b Bound, period string, offset int) Bound`，含 `b.Months += offset` / `b.Years += offset` —— **正是 sc-mini `applyCompareShift` 所改的字段** |
| `internal/analytics/sqlgen.go:504`（**HEAD 锚点**，`windowPredicates` 起 `:503`） | `from, to := windowBounds(win)` ⇒ **被真实消费** ⚠️ 工作区现为 `:502`（T-F1 在途改动使偏移 −2） |
| `internal/analytics/sqlgen.go`（**HEAD `:510-511`**） | `b.param(SQLParam{Name:"from", …, Bound: &from})` / `{Name:"to", …, Bound: &to}` —— 逐边各绑一个 |
| `internal/analytics/window.go:5-19` | 文件头逐字说明这是 reporting 轨 `reportingWindowBounds + shiftBound`（`internal/lower/reporting.go:115-166`）的**行为级移植**，且**故意自持不 import**（服从「不跨轨 import」约束） |

**另有一条自我印证**：`sqlgen.go`（**HEAD `:331` 起，块 `:329-333`**）的 `compare` 拒绝原文是
「a baseline twin needs a **second window binding**, which this batch does not emit (S7a-2 pending)」
⇒ 它要的正是 `windowBounds`/`shiftBound` 现在能提供的东西。

⇒ R26 `:194` 的「取决于 `r26-shape` 是否落地逐边 `bound`」这个条件 **已经满足** ⇒ 「前提未定」**不再成立**。
⚠️ 但这**不等于**「`compare` 可做」——它只推翻了一个**错误的前置描述**；剩余真实缺口待 `t-f-scout` 逐项列出（见 §46.3）。

### 46.3 派发 `t-f-scout`（只读）判真实前置

派发 `t-f-scout`（Explore，**只读**，与 `T-F1` 无文件冲突），问三件事：
1. **`duration` 的真实门**：给 `Measure`（`internal/analytics/types.go:236-242`）加字段是否为**规范级新增** ⇒ 是否须先立 RFC。判法：找 measure shape 被哪个 artifact 冻结（`schemas/**`、`*.schema.json`、`catalog.go` 闭集、规范文档）+ **找先例**（T-E 加 `date`/`datetime` 同为规范级新增，提交 `7a9b00a`；查 `git show --stat 7a9b00a` 与 RFC-0017/ADR-0001 反推既有范式）。
2. **`compare` 剩余缺口清单**：孪生克隆设施 · `applyCompareShift` 落点 · `generated`/`compare_of` 契约键落点 · 自 R26 报告后 `internal/analytics/` 的相关提交史。
3. **`PRES-069` 是否同受牵连**：`codes.go:290` 含义含「**generated**」⇒ 实现 compare 孪生查询是否必然给它加 raiser（即是否同受 §46.1 的强制约束）。

报告落 `reports/R34-TF-gate-scout.md`。

### 46.4 纪律沉淀

1. 🔴 **二手文档里的「前置条件」必须落回仓库事实验证**。本轮两处错误框定的**共同成因**：待办表是从 **R26 报告与 S7a 号位表转述**而来，而 R26 报告本身**声明的局限**正包含这两项（R26 `:194` 自称「未选路线」、`:195` 自称「未深查」）。
   ⇒ 与既有纪律同族但对象不同：既有「lead 转述 agent 结论必须指出章节号」，本条是「**转述的『前置』也必须指出它当前是否仍成立**」——**报告当时的正确描述，不等于今天仍正确**。
2. ✅ **「本仓无此结构」类否定结论会随其他批次落地而失效（过期）**。R26 说「本仓无逐边 `Bound`」当时为真；`r26-shape` 落地后即为假。
   ⇒ 凡引用**否定性**前置，必须附**复核日期/提交**；本次复核于 `46d73b5`。
3. ⚠️ 本轮**未做完**的部分已登记：`duration` 规范级判定与 `compare` 缺口清单**交由 `t-f-scout`**，我**未**先行下结论。

### 46.6 ⚠️ O2 的形态重新定性：**`reporting.x6` 可能根本没有「正例通道」**

复核 O2（「`reporting.x6` 缺时态正例」）时实测其结构与 `analytics.x6` **根本不同**：

| 扩展 | `git ls-tree HEAD -- conformance/extensions/<ext>/` 结果 |
|---|---|
| `analytics.x6` | `input/analysis.yaml` · `input/business.ir.yaml` · `manifest.yaml` · **`expected/analytics.json`** · **`expected/catalog.json`** · **`expected/sql/<query>.{mysql,sqlite}.sql`（12 个）** |
| `reporting.x6` | `input/business.ir.yaml` · `manifest.yaml` —— ⛔ **无 `expected/` 目录** |

且 `reporting.x6` 的 BIR 里**没有任何时态字段**（全仓 `type: date` 真声明只有 2 处，均在 `analytics.x6/input/business.ir.yaml:52` 及注释；`reporting.x6` 为 **0**）：

```text
$ git grep -n 'type: date' HEAD -- '*.yaml'
HEAD:conformance/extensions/analytics.x6/input/business.ir.yaml:52:      - { name: visited_on, type: date, label: 拜访日期 }
（其余 4 处命中在 patterns/registry/sequence.yaml，非业务实体字段）
```

`reporting.x6/manifest.yaml:104-113` 只有一条**负例** `rpt.008_date_field_not_temporal`（「date_field resolves but is an enum, not date/datetime」）。

🔴 **据此，O2 的正确形态尚未确定**，三种可能且互斥：
1. 若 `reporting.x6` **没有正例通道**（无 `expected/` ⇒ 只能靠 `manifest.yaml` 的 `expect_codes`/`absent_codes` 做负例）⇒ O2 **不是「加一条正例」**，而是「reporting 轨的正例判据该落在哪个 artifact 家族」这一**结构问题**（可能应落 `internal/compile/testdata/`）。
2. 若正例通道存在但在别处（如比照 `analytics.x6` 新增 `expected/`）⇒ 需先确认**谁读它**（消费点 `文件:行号`），否则就是臆造形态。
3. 若 `pattern/reporting.go` 的 `temporalFieldTypes` 分支确为**不可达**（`PROGRESS.md:2235` 曾如此登记）⇒ 缺的不只是语料，而是该分支在 reporting 轨是否本就无消费者。

⇒ ⛔ **派发 O2 前必须先回答「谁读 `reporting.x6` 的期望产物？」**（纪律：prompt 里的形态规定必须能回答「谁读它？」并给出消费点）。
⚠️ 本条**只登记、未动手、未下结论**；`t-f-scout` 未覆盖此问题（其任务限于 `duration`/`compare`/`PRES-069`）。

### 46.7 🔗 跨批次浮现的**同一失败形态**（第三次出现，建议命名）

| 批次 | 「闸门全绿」但实际零覆盖的分支 |
|---|---|
| §41（本轮前置） | 门的**断言语义比以为的弱**（`expect_codes` 是**包含**语义） |
| `T-F1`（本批） | `link_days` lowering —— 语料 `link_days` 计数 **0** ⇒ 「全绿」与「实现全坏」不可区分 |
| `O2`（本节） | reporting 轨 `temporalFieldTypes` 分支 —— 语料时态字段计数 **0** |

⇒ 共性：**判据存在 ≠ 判据覆盖到该对象**。三条独立证据指向同一条纪律：
**凡「某能力已实现」的 claim，必须同时给出该能力在判据侧的触发计数；计数为 0 ⇒ 该 claim 未被任何闸门保护。**
（与 memory §2.4「登记『已保护』前先塞垃圾」同族，但本条是**在 claim 侧**的自检：给结论时就得报出触发计数。）

### 46.5 🔴 纪律沉淀（本轮 lead 自省）：**核对文档行号必须以 `git show HEAD:<file>` 为准，⛔ 不得直接读工作区**

**本轮差点误报**：核 §46.1/§46.2 时我直接读了**工作区**的 `internal/analytics/sqlgen.go`，得到 `compare` 拒绝在 `:334-338`、`windowBounds` 在 `:502`，
与 D-19 表登记的 `compare` 在 `:329-333` **对不上** ⇒ 我一度判定「D-19 表三行行号全错，且我在台账里自称『三处 `return error` 逐行亲读』是虚报」。

**实测（`git show HEAD:...`）⇒ 文档是**对**的，错的是我的核对方法**：

| 对象 | HEAD（`46d73b5`）真实行号 | D-19 表登记 | 结论 |
|---|---|---|---|
| `per` 拒绝消息 | `:325`（块 `:322-328`） | `:322-328` | ✅ **一致** |
| `compare` 拒绝消息 | `:331`（块 `:329-333`） | `:329-333` | ✅ **一致** |
| `link_days` 拒绝消息 | `:338`（块 `:334-340`），原文「so this batch **refuses to spell it** (S7a-2 pending)」 | `:334-340` | ✅ **一致** |
| `windowBounds(win)` 调用 | `:504`（`windowPredicates` 起 `:503`） | — | 供 §46.2 用 |

**成因**：`T-F1` **正在同一工作树内改 `internal/analytics/sqlgen.go`**（它给 `SQLVocabulary` 加第 5 个方法 `LinkExpr`，`+5` 行；并**删掉** `link_days` 的拒绝块 ⇒ 净 `−2`）。
⇒ 工作区行号与 HEAD 已整体偏移：**HEAD `:334-340` 是 `link_days` 拒绝，工作区同区间却是 `compare` 拒绝**。

**判据（新增纪律）**：
1. 🔴 **核对内部文档里的行号时，必须用 `git show HEAD:<file> | grep -n`**，⛔ 不得直接 `Read`/`Grep` 工作区文件。**除非**先用 `git status --short -- <file>` 证实该文件**无在途改动**。
2. 写文档时，**行号所在的版本必须明示**（HEAD / 某提交 / 工作区）。本轮 §46.2 已回填 HEAD 锚点。
3. ⚠️ 与既有纪律的关系：§14「内部文档的行号也必须验」**成立**，但需补完 —— **验行号要同时验版本**。
   与 §44.4 的「差点误报」**同族不同因**：§44.4 是**检索锚点选错**（用 `id:` 去核 `absent_codes`），本条是**版本选错**。
   共性仍是那句：**下「有错」结论前，先确认自己检索的是同一个对象、同一个版本。**
4. ✅ 附带确认：本次误报**未造成任何文档改动**（我在写任何「纠正」之前先做了版本取证）。⇒ 这条纪律的实际价值是**避免一次反向污染**（把对的文档改错）。

## §47 `T-F1` 验收 —— lead 独立复核（⛔ 不采信 agent 自述）

> `T-F1`（`t-f1-link-days`）交付 `dd82453`（代码+fixture）· `b49a9fb`（R33 主报告）· `832e74c`（R33 补 §10/§11）。
> 下列每一项都是**我重跑/重读**的结果，不是转述。
> ⚠️ **我未使用 T-F1 的 `/tmp/scc-tf1/scc`**（建于 **16:26**，而 `dd82453` 提交于 **16:35** ⇒ 可能过期）。
> 我用 `go build -o /tmp/scc-verify/scc ./cmd/scc` **基于 committed 内容重建**（16:37）。

### 47.1 主判据：我用**自己设计的受控对照**复现，并补了 T-F1 未做的一层

| 组 | 注入的单一变量 | 结果 |
|---|---|---|
| 基线 | 无 | `conformance --extension analytics.x6` = **T0 113 / 0 skipped / exit=0** ✅ |
| **A/B-A（换变量）** | ⚠️ T-F1 测的是删 **mysql** 臂；**我删 sqlite 臂** | `exit=1`，原文 `conformance failed: CONF-001 analytics.x6.artifact: query visits_linked_prior: require on Visit: target laravel declares no **sqlite** spelling for storage.link entry "within_days_before_close"` ⇒ **同一注入点换变量得不同结果**，闸门**按臂**生效，⛔ 不是「任意损坏都失败」✅ |
| **A/B-B（语义突变 —— T-F1 没做的一层）** | 把 sqlite 臂的 `date({inner}) <= date({outer})` 改为 `<` ⇒ **SQL 仍然合法**，只是算术收窄一天 | `exit=1`，原文 `CONF-001 … 1 artifact(s) differ from their golden: first difference at sql/visits_linked_prior.sqlite.sql:5` + **golden/generated 逐字对照** ⇒ **golden 钉住的是算术语义，不只是「词汇存在与否」** ✅ |

⚠️ **A/B-B 是本批最有价值的一条**：它检验的正是本项目最高危的失败形态「**闸门绿但产物坏**」，而闸门**抓住了**。
⇒ 若只做 A/B-A（删臂 = 构建失败路径），无法区分「闸门在管算术」与「闸门只管词汇缺不缺」。

**还原核验**：模板 sha256 `25ca11074d74d78209b739dc46a0ddadee7754a8b7417c9e5ae8c83edf6b8805` —— 与 T-F1 报告的还原值**逐位一致**，且 A/B 后复绿 113 ✅。

### 47.2 纯增量与「唯一的移除」（逐文件 numstat 亲读）

| 文件 | numstat | 判定 |
|---|---|---|
| `expected/analytics.json` | **40/0** | ✅ 纯增量 |
| `expected/sql/visits_linked_prior.{sqlite,mysql}.sql` | **5/0** 各 | ✅ 新建 |
| `testdata/agui-e2e/results.json` | **5/0** | ✅ 纯增量 |
| `testdata/agui-e2e/events_all.ndjson` | **3/0** | ✅ 纯增量 |
| `internal/render/v2/target.go` | **24/0** | ✅ 纯增量 |
| `templates/laravel.v2/target.v2.yaml` | **18/0** | ✅ 纯增量 |
| `input/analysis.yaml` | **30/2** | ✅ **2 处删除经逐行审 = 纯注释改写**（`five queries` → `five of the six pre-link queries`），⛔ 未删任何既有查询/声明 |
| `internal/analytics/sqlgen.go` | **47/11** | ✅ 11 处删除 = **授权内的 link 拒绝分支** + `predicates` 签名适配（`[]string` → `([]string, error)`） |
| `internal/analytics/sqlgen_test.go` | **70/13** | ✅ 见下 |
| `internal/conformance/agui_e2e_test.go` | **2/2** | ✅ 仅 pin 两行 |
| `expected/catalog.json` | **未出现于改动清单** | ✅ = 未变 |

**`sqlgen_test.go` 的「移除」判定（本批唯一需要裁决的一处）**：移除的是 **pending 表里那条 `row-relative link` 断言**（它断言的正是本批要删的拒绝分支 ⇒ 保留必红），替换为 `linkSpec` + `TestRowRelativeLinkIsLoweredThroughTheVocabulary`（正向逐字 SQL）+ `TestLinkVocabularyFailsOnAnUndeclaredKindOrArm`。
⇒ **pending 负例断言 → 正向逐字断言 = 严格增强**，⛔ **不是放宽断言** ✅

**pin 判定**：`agui_e2e_test.go` 的 diff 恰好 **2/2** —— `! = 6` → `!= 7` 与消息 `want 6` → `want 7`。⛔ 无 `>=`、无删断言、无 `t.Skip` ⇒ **未放宽**，与 T-E 的 `5`→`6`（`7a9b00a`）**逐字同形** ✅

### 47.3 向后兼容与全量验收（我的重跑）

| 口径 | 实测 |
|---|---|
| `go test -count=1 ./...` | **ok=20 / FAIL=0** ✅ |
| 裸跑 `conformance` | **T0 50 / 0 skipped / exit=0** ✅ |
| `presentation.x6` | **77 / exit=0** ✅ |
| `wire.x6` | **51 / exit=0** ✅ |
| `reporting.x6` | **79 / exit=0** ✅ |
| `service.x6` | **67 / exit=0** ✅ |
| `analytics.x6` 单跑 | **113/0**（改前 111）✅ |
| `per`/`compare` 拒绝是否保留 | ✅ committed `sqlgen.go:330`（`declares per`）· `:336`（`declares compare`）**原样在** |

**D-20 的客观判据实测**（owner 裁「接口加方法 + target 侧实现」）：
```text
$ git show dd82453:internal/analytics/sqlgen.go | grep -n 'sqlite|mysql'
46:	DialectSQLite = "sqlite"
47:	DialectMySQL  = "mysql"
改前 (dd82453^) 计数 = 2 ; 改后 (dd82453) 计数 = 2   ⇒ 新增引擎词法 0 处 ✅
```
⇒ **零词法泄漏**，owner 的裁决正确落实。

**提交纪律**：`dd82453` = **11 files**（全部落在授权域内，零越界）· `b49a9fb`/`832e74c` 仅动 R33 ✅

### 47.4 🔴 lead 自纠：我给 `T-F1` 的一个前提是**错的**

我在补要求 9 里写：「`cmd/agui-emit/analytics.schema.json:142-145` 已声明 `link_days` 为 `integer` **且被 `agui_e2e_test.go` 实际消费**」。
**该「被消费」不成立。** 我的注入路径：用 `git grep -ln 'analytics.schema.json' HEAD` 拿到**文件级命中**就当成「被消费」——**这正是我自己在 memory §3 写下的「grep 片段不得单独作语义证据」**。

实测（我自跑）：
| 对象 | 实测 |
|---|---|
| `agui_e2e_test.go` 中该 schema 的命中 | `git show HEAD:... \| grep -n -B1 -A1` ⇒ **`:31`/`:446` 是注释**，**`:470` 在 `fmt.Sprintf` 的报错消息字符串里** ⇒ 全是**提及** |
| 机器校验 | `go.mod` **无任何 JSON Schema 校验器依赖** |
| 消费者 | `cmd/agui-emit/main.go:42-47` 的 `column` 结构体只有 `Name/Role/Agg/Label` ⇒ **不读** `per`/`bucket`/`link_days`/`duration` |

⇒ **`T-F1` 的判定成立**，它 R33 §11 的「**停下上报**」是**正确处置**（⛔ 不是「违反了前提」——我没有把这条写进任何文档，其 R33 报告内也**没有**这条错误自我登记，无需更正）。
⇒ 补要求 9 的**前提作废**，我已在给 `T-F1` 的裁决里声明作废。

**schema 的精确特性（比「prose」与「契约」两种说法都更准）**：
`analytics.schema.json` 是**成文的消费者契约**，但只有**其中 2 条规则**被**手工移植**为可执行检查（`agui_e2e_test.go:445-447` 的 `checkConsumerContractRules`：`role ∈ {dim,measure}`、`param.required`）；
其余声明（4 个列属性）**既无手工移植、也无机器校验、且 `agui-emit` 不读**。
⚠️ 与本仓既有记录呼应：`PROGRESS.md:2248`/`:2301` 记过一次同类「agent 把归因更正到**消费者自己的契约** `analytics.schema.json:127`」并被记为**合格范式** ⇒ 该 schema 在**惯例层**是契约，在**执行层**只覆盖 2 条。

### 47.5 裁决：`link_days` 是否要 surface 到列对象 ⇒ **选 (a) 认可现状**，(b) 否决

`T-F1` R33 §11 提出两选：
- **(a) 认可现状**（`link_days` 是列属性、非本批契约；正例已满足 §4.5）
- **(b) 扩大范围**（让 `link_days` 出现在列对象/results.json）

**裁定 (a)**。否决 (b) 的理由是硬约束而非偏好：(b) 要造一个**没有读者的写者** —— `cmd/agui-emit` 的 `column` 结构体**根本不读** `link_days`，而它是该 artifact 的唯一消费者 ⇒ 直接违反「凡新增字段必须能回答『**谁读它？**』并给出消费点 `文件:行号`」。
且 §4.5 的原话是「加一个声明 link 的**正例查询**」，`T-F1` 交付的正是**在 `requires[].link` 上声明 `{kind, days}` 的查询** ⇒ **它就是 §4.5 所要求的**。
⇒ 该决策的**重开条件**：若将来实现「analysis → agui-emit 的列属性 surface」（即给 `column` 结构体加读端），则 (b) 应随之复核。

### 47.6 新登记 **O3**（另立项，⛔ 不在 `T-F1` 范围）

`cmd/agui-emit/analytics.schema.json` 声明的 4 个列属性（`per`/`bucket`/`link_days`/`duration`）**既无消费者（`column` 不读）也无校验器（`go.mod` 无依赖）**。
⇒ 属「**成文契约 / 执行覆盖**」的漂移，与 §46.6 对 schema 的定性同源，也与 `R26:186` 的表述（「`agui-emit` 消费的是…（`analytics.schema.json`，`additionalProperties:false`）」）**同源** —— 后者把「成文契约」读成了「实际消费」。
⇒ 待 owner 裁决：是**补消费端**，还是**把 schema 降级为纯文档并删掉未实现的声明**。

### 47.7 一条 minor（⛔ 不要求改动，如实登记）

`sqlgen_test.go` 的 `TestRowRelativeLinkIsLoweredThroughTheVocabulary` 注释写「The assertion is **byte-for-byte**」，但断言实现是 `strings.Contains(sql, fragment)` —— **注释强度超过证据强度**。
⚠️ 这不是产物缺陷：真正的**逐字节**判据来自语料 golden，且我已用 A/B-B 实测其有效（`first difference at …:5`）。
⇒ 为两句注释重开改动不划算，**保留现状**，登记于此。

---

## §48 只读产出收口（`R34` / `R36`）+ owner 本轮裁决 + 进度卫生修正（2026-10-13 20:1x）

> 本节由 lead 整理。**`R34`/`R36` 均为只读产出**（各自仅新增 1 份报告），**未改动任何代码/契约/golden**。
> ⚠️ 两份报告的**行号锚点不同**（`R34` = `46d73b5`；`R36` = `be5aa00`）⇒ 引用时必须带锚点。

### 48.1 ✅ `R34`(`t-f-scout`) 收口：`duration` 的**真实门不是 RFC**，`compare` 剩 5 项

| 问 | 结论 | 关键依据 |
|---|---|---|
| A `duration` 是否规范级 ⇒ 须先立 RFC | **否**。分析语言（`analysis.yaml` 的 `Measure`，`internal/analytics/types.go:236-242`）**不被** `spec/`、`schemas/`、`templates/`、`catalog.go` 或任何 accepted RFC 冻结（`spec/` 全库仅 `level-2-profile.md:169` 一处旁引）。走 RFC 的是「**Kernel 字段类型**」那一类（范式 = `T-B 9f2a6fe` 改 `spec/02-kernel.md` + `schemas/business.ir.schema.yaml`），`duration` 不属该类 | §2.1/§2.2 直证 + §5.1 双手段复验 |
| A′ `PRES-066`/`PRES-068` 转正 | **确证不是输入门**（复核 lead 发现 1，未推翻）⇒ 实现的同批机械动作 | `diagnostic/codes.go:259-267` + `analysis_codes_test.go:184-200` |
| B `compare` 剩余缺口 | **5 项**：①孪生克隆设施（本仓无；`QueryIR` 深拷贝可行）②`applyCompareShift` 落点 = `sqlgen.go` 窗口装参处 + 复用 `window.go:103-115 shiftBound` ③`SQLQuery` 加 `generated`/`compare_of`（`analytics.schema.json:65-72` 已要求，本仓 struct 无）④🔴 **主查询回指孪生**（sc-mini `CompareLink{BaselineID}`，本仓与 schema 均无 ⇒ **形态待 owner 裁**）⑤`year_ago` 按 period 分流 | §3 逐项 + §5.3 双手段 |
| C `PRES-069` 是否受 `compare` 牵连 | **否**。其 raiser 属 **publish 面**（sc-mini `analyticspublish/publish.go:46-81` 校验 `analytics.publish.yaml`）；`compare` 产孪生是**编译输出**、不产生 publish 输入。⚠️ **连带项**：`internal/conformance/analytics_test.go:99-120` 现以 `PRES-069` 作「无人 raise 的哨兵码」⇒ 将来实现 publish 面并翻 Active 时须**同批换码**（属 publish 批，不属 `compare`） | §4 |

⚠️ `R34` **未替 owner 选路线**（其 §7.2）：§3.2 两条平移路线（直接 shift `Bound` vs 改 `WindowIR.Offset`）、§3.4 是否发回指键，**均保留为选项**。

### 48.2 ✅ `R36`(`o3-consumer-design`) 收口：O3 **必须拆两刀**

| 刀 | 内容 | 可执行性 |
|---|---|---|
| **O3-a** | `bucket`：**产出已存在**（`internal/analytics/sqlgen.go:165`+`:391`，实例 `analytics.json:331`），只缺读端（`cmd/agui-emit/main.go:42-46` 的 `column` 不读、`:138-154` 的 `columnsPayload` 不投影） | ⚠️ 可做，但**两个落点都带代价**：**A** = 改 emitter（**破 R25「逐字节移植自 sc-mini」不变量**，需 owner 豁免）；**B** = 加投影包（复制映射逻辑 + 纯度风险） |
| **O3-b** | `per`/`link_days`/`duration`：**产出端也缺** ⇒ 「先补消费者」读不到东西，**实际等于 `T-F2`/`T-F3`/link-surface 的合并批次** | ⛔ 被阻塞 |

🔴 `R36` §D2 的硬事实：**本仓无产品级下游** —— 这些 event 在本仓的**唯一消费者是 `internal/conformance/agui_e2e_test.go`**（本仓是编译器仓、无前端）⇒ 加读端即「造一个没有读者的读者」，与 §47.5(b) 否决 `link_days` surface 的理由**同型**。
⇒ `R36` §6 列 **5 个待拍板点**：「测试为唯一消费者」是否接受 · 是否批改 emitter · O3 是否重定义为「补产出端+读端」 · `additionalProperties:false` 与「产不出的声明」如何处置 · 是否重开 §47.5 的 (a) 裁定。

**lead 建议（⏳ 未裁）**：O3 **不作独立决策**，**合并进 `T-F2`/`T-F3` 排期**（产出端落地时同批补 schema 一致性闸门 + 读端）；`bucket` 单列另议。

### 48.3 🔴 owner 本轮裁决（2026-10-13 20:0x）

| # | 问题 | 裁决 |
|---|---|---|
| **D-21** | `share_above` 的批次归属 | ✅ **延后至下一批次** ⇒ `T-F3`(`duration`) 本批**不含** `share_above` |
| **D-22** | Target 通用性审计 42 处违例是否进本期 | ✅ **先完成当前能完成的工作后再考虑** ⇒ **本期不排期**（仅保留 §44.8 的证据保全） |
| **D-23** | 降本与上下文纪律 | ✅ 派发须用 `scc-lowcost-regress`；root 上下文保持简短；**subagent 不得陷入无效循环**；阶段成果落文件 |

### 48.4 本轮修正的三处进度卫生问题（lead 审查发现）

| # | 问题 | 处置 |
|---|---|---|
| 1 | 本文件**头部速览停在 R24（01:0x）**、正文已到 §47（16:40），「在途 agent」列仍写 R25 三批 ⇒ 新会话按头部恢复会**拿到 15 小时前的断点** | ✅ **已修**（「最后更新」+ §0 速览表 + 下一步动作已更新至 §47/§48 口径） |
| 2 | `R34`/`R36` **未收口**（无 §48）—— 二者恰是本轮最重要的决策输入 | ✅ **本节即为收口** |
| 3 | **`O3` 编号冲突**：§41.8/§42.5 的 `O3` = 「5 处 `require.date_field` 中 3 处带 `link`，归 `T-F`」；§45.4/§47.6 的 `O3` = 「schema 4 个列属性无消费者」 | ⏳ **登记待裁**（建议更名如 `O3-schema`；⛔ 未擅改既有编号） |

*（minor，登记不改）* `R36` §5 称「`PROGRESS` **§47.5** 记的 `sqlgen.go` 行号」——§47.5 全文**无**行号，该行号在 **§45 / D-19 表**（锚点 `46d73b5`）。其「版本差 6 行」的**归因本身正确**（符合「验行号要同时验版本」）。

### 48.5 待办表（本轮更新）

| # | 项 | 状态 |
|---|---|---|
| `T-F2` | `per` lowering + 语料正例 | 🔄 **已派发**（`r37-tf2-per`，见 §49） |
| `T-F3` | `duration`（**不含 `share_above`**，D-21） | ⏳ 待 `T-F2` 收口。真实门 = D-19 排期 + D-20 词汇落点 + R34 §2.4 五层清单（⛔ **非 RFC**） |
| `compare` | 孪生查询发射 | ⏳ 待裁：④回指键形态（R34 §3.4）+ §3.2 两条平移路线 |
| **O3-a** | `bucket` 读端 | ⏳ 待裁（R36 §6 五问；lead 建议并入 `T-F2`/`T-F3`） |
| **O2** | `reporting.x6` 时态正例 | ⏳ **先答「谁读它的期望产物」**（§46.6；⚠️ 该扩展无 `expected/`，可能无正例通道） |
| `targets.x6` / 六扩展聚合 | 本提交上的重测 | ⏳ 未做（§44.3/§44.6 未达成项 1）——§42.1 旧值**禁止**充作本提交值 |
| 旧待裁 | `N3` · `Q1–Q4` · `WIRE-014` · `SKILL.md` once | ⏳ ⚠️ **`Q1` 证据已足可先裁**（R24-C 两手段互证：`Path` 是页身份唯一可用键） |

---

## §49 📌 派发记录：`T-F2`(`r37-tf2-per`) —— `per` lowering（2026-10-13 20:1x）

### 49.1 派发前取证（lead 亲验，锚点 `HEAD = 87dd094`）—— ⚠️ 并更正两条旧表述

| 事实 | 证据 | 与旧表述的关系 |
|---|---|---|
| `per` 的**语言层 / IR / 校验三层全齐**，只缺 lowering | `internal/analytics/types.go:240`（`Per`）· `compile.go:148`/`:352`（`MeasureIR.Per` 且**已填充**）· `validate.go:471-490`（`validateMeasurePer`，`PRES-064` 多处 raise，**Active**） | ✅ 与 §45 表一致 |
| 拒绝点 = `sqlgen.go:327-333`（`for` `:327` · `if m.Per != ""` `:328` · `return` `:329-331`） | `git show HEAD:internal/analytics/sqlgen.go`（HEAD 锚点） | ⚠️ §45/D-19 表记 `:322-328`、`R36` 记 `:328-332` —— **两者锚点不同**（`46d73b5` vs `be5aa00`）；本行以 `87dd094` 为准 |
| ✅ **本仓已有同构先例**：median 的 whole-query aggregate | `templates/laravel.v2/target.v2.yaml`（`storage:` 段 `:60` 内）`:94 aggregates:` 的 **median `:107-110`**：`SELECT COALESCE(AVG(_m._v), 0) AS _v FROM (…) _m WHERE …`；消费点 `sqlgen.go:564-586`（`SELECT _q._v AS <name> FROM (\n<sql>\n) AS _q`） | 🆕 **新认知**：`per` 不必从零造嵌套设施，median 已是同形 |
| ✅ **权威语义在 sc-mini（只读）** | `sc-mini/internal/tir/analytics.go:46-47`（`NestedScalar … inner GROUP BY (per-avg)`）· `pass/analytics.go:127-136`（`PerColumn`/`PerField`/`NestedScalar=true`）· `render/pipeline/analytics.go:301-320`（`buildPerSubqueryInner` + 外层 `COALESCE(AVG(per_avg), 0)`） | 🆕 **新认知**：语义**可确定** ⇒ ⛔ 既无「须先立 RFC」门，也无「须自创语义」风险 |
| 🔴 **本仓无 `NestedScalar`** | `internal/**` 全仓 grep **零命中** | 🆕 本仓需**自持载体**（任务书要求 3 已给 `generated`/`compare_of` 先例） |
| 🔴 **语料 `per` 触发计数 = 0** | `analytics.x6/input/analysis.yaml` 无 `per:` 声明；`manifest.yaml:311-330` **仅 2 条负例**（expect `PRES-064`） | 🆕 §46.7 的**第三次**同形 ⇒ 任务书强制「新增正例 + 报触发计数」 |

🔴 **另一处待登记的 minor**：§45.3 把「语义参考」写作 `internal/render/pipeline/analytics.go:366-401`，但 **本仓无此文件**（`find internal -name '*analytics*'` 仅返回 `internal/analytics` 与 `internal/conformance/analytics*.go`）⇒ 该路径**实为 sc-mini 侧**（`/Users/edo/Projects/sc-mini/internal/render/pipeline/analytics.go` 存在）。
⇒ **纪律补一条**：**引用「语义参考」路径时必须标注仓库**（本仓 / sc-mini）。

### 49.2 任务书要点（已写进 prompt）

落点 = **D-20**（`SQLVocabulary` 加**一个**方法 + `templates/laravel.v2/target.v2.yaml` target 侧词汇；⛔ 不在 `internal/analytics` 内写引擎词法）· 须新增**语料正例**并用 **`S7A2_REGEN_SQL`** 重生成 golden（⛔ 不手写）· 替换 `:327-333` 拒绝分支。
**五个实验** = 常态 / **缺省即失败** / 塞垃圾 / **语义突变**（`T-F1` 漏做、由 lead 补上的那一层）/ **架构合规自证（零词法泄漏）**。
**验收**须报「改前 → 改后」**两次数值**（含 `go test` 20 包 · 裸跑 50 · 六扩展单跑 · `analytics` 113 基线），二进制独立 `/tmp/scc-tf2/scc`；`actions.x6` 走**后台通道**。

### 49.3 停止条件（⚠️ 防无效循环，已写进 prompt）

四类**硬停**：① `per` 语义不可确定 ② 需改动超过 3 个文件 ③ 同一实验连续失败 2 次未定位 ④ 预期与实际不符且 30 分钟内无法归因。停止时须在报告中写明卡点，⛔ **不得自行扩域重试**。
**降本**：强制使用 `scc-lowcost-regress`（`regress.sh build` 只建一次二进制 / 单跑 `conformance analytics.x6` / 只读一行摘要、⛔ 不粘原始日志）。

### 49.4 后续（`T-F2` 收口后）

lead 独立复核（**受控对照 + 语义突变**，⛔ 不采信 agent 自述）→ 代提交 → 派 `T-F3`（**不含 `share_above`**，D-21）。⚠️ 二者同改 `analytics.x6` 语料 ⇒ **不可并行**。

---

## §50 ✅ `R38`(`o2-reporting`) 收口 —— 只读取证：**O2 是语料批次，不是结构问题**（🔴 并更正 §46.6 的结论）

> `R38` 为**只读**产出（仅新增 `reports/R38-O2-reporting-channel.md`，384 行；⛔ 未改源码/语料/golden，⛔ 未提交）。
> 下表**每一行都是 lead 亲自重跑/重读**的结果，⛔ 不采信自述。

### 50.1 lead 独立核实

| # | `R38` 的结论 | lead 实测 | 判定 |
|---|---|---|---|
| 1 | `reporting.x6/manifest.yaml` 有 **2** 条 `positive_patch`，case 共 **29** | `git show HEAD:…/manifest.yaml \| grep -c 'positive_patch'` = **2**；`^  - id:` 计数 = **29** | ✅ 成立 |
| 2 | 正例通道被真实消费 | `internal/conformance/runner.go:649-654`：`RunPositivePatchCases(…, "reporting.x6.positive_patch", …)`；注释逐字「The positive half (S7c follow-up). The negative half asserts the pattern's diagnostics; **these assert the artifact the compile emitted**」 | ✅ 成立 |
| 3 | `date`/`datetime` 已可声明 | `internal/bir/validate.go:30-31` 逐字 `"date": true,` / `"datetime": true,`（注释：BIR 0.5 temporal types (RFC-0023)） | ✅ 成立 |
| 4 | `temporalFieldTypes` 的时态正臂**已被单测执行** | `internal/pattern/reporting_test.go:26`（`{Name: "visited_on", Type: "datetime"}`）· `:58`（`date_field: visited_on`）· `:68`（`bucket: week`）· `:94-96`（断言保留） | ✅ 成立 |
| 5 | 「全仓 `type: date` **真声明只有 2 处**」不成立 | 本仓 **`*.yaml`** 命中 **6 行**（`analytics.x6/input/business.ir.yaml:31`(注释)/`:52`；`patterns/registry/sequence.yaml:164/168/172/176`）——与 §46.6 的记录**一致**；本仓 **`.go`** 另有 `internal/bir/field_types_test.go:77/78/94/126/127/175/176` 等 | ⚠️ **部分成立**：校正方向对（§46.6 用「**全仓**」却只检索 `*.yaml`）；但 `R38` 举证的 `examples/{mini-crm,agent-analytics,layout-showcase}` **在本仓不存在**（本仓 `examples/` = `crm`/`led-erp`/`led-erp-full`/`lookup-demo`/`procurement`/`quote-to-cash`）⇒ 属 **sc-mini 侧**路径。已指令 `R38` 在报告内**逐路径标注仓库**（报告修订版 v2） |
| 5′ | （`R38` 报告 v2 的补正 —— lead 采信） | **本仓真正的 BIR 字段级时态声明只有 1 处** = `conformance/extensions/analytics.x6/input/business.ir.yaml:52`（`:31` 是注释）；`patterns/registry/sequence.yaml:164/168/172/176` 是 **sequence mask token 的类型标签**（**非** BIR 实体字段）；`examples/{mini-crm,agent-analytics,layout-showcase}` 全部为 **sc-mini 侧**，本仓 `examples/` 只有 `crm`/`led-erp-full`/`led-erp`/`lookup-demo`/`procurement`/`quote-to-cash` | ✅ **采纳**（与我的实测一致，且补上「**性质**」这一层）⇒ §46.6 的「只有 2 处」错在**范围**与**性质**两处 |

### 50.2 🔴 更正 §46.6（lead 上一轮的文档）

| # | §46.6 原表述 | 实测 | 判定 |
|---|---|---|---|
| 1 | 「`reporting.x6/manifest.yaml:104-113` **只有一条负例** `rpt.008…`」⇒ 由此推出「**O2 不是「加一条正例」，而是结构问题**」 | 该**区间**的描述本身成立；但 manifest **全文 29 条中有 2 条 `positive_patch`**（`:407-441` `rpt.join_breakdown_qualifies_its_columns` · `:443-463` `rpt.null_group_lands_on_the_empty_key`） | 🔴 **结论被推翻**。成因：我的检索**只及该区间**，未扫 manifest 全文 ⇒ **把局部检索的结果写成了全称结论** |
| 2 | 「全仓 `type: date` 真声明**只有 2 处**」 | 用词（「全仓」）**超出**其检索范围（`*.yaml`）⇒ 应写作「本仓 `*.yaml` 命中 6 行；`.go` 侧另有若干」 | ⚠️ **结论强度超过证据强度** |
| 3 | 「`PROGRESS.md:2235` 曾登记 `temporalFieldTypes` 不可达」 | 该登记在 **`:2210-2212`**（N2 复述在 `:2238`） | ⚠️ 行号错 |
| 4 | 由 1–3 推出的核心结论「**O2 的正确形态尚未确定**，三种可能且互斥」 | 正例通道**存在且已接线** ⇒ `O2` = **可派发的语料批次** | 🔴 **结论推翻** |

**已落地的订正**：`:2212` 下已加**过期标注**（保留原文以追溯历史判断，指向本节）。⛔ 未删改历史原文（遵守「报告当时的正确描述 ≠ 今天仍正确」）。

### 50.3 纪律沉淀（本轮第 2 条）

1. 🔴 **「只有一条 X」类全称否定，必须先界定自己的检索范围**（单个文件区间 / `*.yaml` / 全仓 / 含不含 `.go`）。§50.2 的 #1 与 #2 是**同一成因**：**把局部检索的结果写成全称结论**。⇒ 与 §46.4 第 1 条（二手前置须落回仓库事实）**同族但对象不同**：那条是「转述」，本条是「**自检索的范围**」。
2. 🔴 **不只「前置」会过期，「登记」也会过期**。`:2210-2212` 的「不可达」写于 **BIR 0.5 落地之前**，随 `T-B`(`9f2a6fe`) 落地即失效。⇒ 与 §46.4 第 2 条同族。
3. ✅ **把「前提」交给 agent 是一道有效闸门**：`R38` 的任务书里带着我的三条错误前提，它**逐条实测推翻**（本项目第 5 次 agent 推翻 lead）。⇒ 派发时**把 lead 的前提写进 prompt 并要求抽查**，比让 agent 自由发挥更容易暴露错误。

### 50.4 `O2` 的当前形态（已取证，⏳ **待 owner 裁排期**）

| 项 | 结论 |
|---|---|
| ✅ 正确落点 | `conformance/extensions/reporting.x6/manifest.yaml` 的 **`positive_patch`**（断言 emitted backend artifact 文本）。**消费者** = `runner.go:649-654` → `negativepatch.go:287 assertBackendArtifact`（`:391` 比对 `<out>/backend` 下 `*.php/.go/.sql` 的逐字符串 Contains） |
| ⛔ 被否落点 | ① 新建 `reporting.x6/expected/**` —— analytics 的 `expected/` 由**专属 runner** `analytics_artifacts.go:73-76` 消费（仅对 analytics.x6 接线）⇒ reporting 新建即**死文件**；② `internal/compile/testdata/**` —— 消费者 `runV2Sample`/`v2GoldenDir`(`runner.go:1202`) 绑定**具名 sample**，无 reporting 接线 |
| ⚠️ 前置 | `reporting.x6/input/business.ir.yaml` 现为 **BIR 0.2** ⇒ 要声明时态字段须先升 **0.5**（版本门 `internal/bir/field_types.go:305-315`）⇒ **波及该扩展全部 29 条 case** |
| ⏳ lead 建议 | **待 owner 裁排期**。⚠️ 与 `T-F2`/`T-F3` **不共享文件**（`reporting.x6` vs `analytics.x6`）⇒ 理论上可并行，但本机**并行上限 3** ⇒ 宜串行 |
| 未实测项（`R38` 自陈） | 两条正例在 HEAD 二进制下「确为绿」是**静态推断**（任务禁跑测试）⇒ 落地批**必须实测** |

### 50.5 待办表更新

| # | 项 | 状态 |
|---|---|---|
| `O2` | `reporting.x6` 时态正例 | 🔄 **形态已定**（§50.4）⇒ 由「形态未定」升级为「**待裁排期**」 |
| 旧登记订正 | `PROGRESS.md:2210-2212` | ✅ **已加过期标注** |

---

## §51 ✅ `R39`(`tf3-scout`) 收口 —— `T-F3`(`duration`) 派发前取证（🔴 否定「复用 `per` 设施」的假设）

> `R39` 为**只读**产出（仅新增 `reports/R39-TF3-scout.md`；⛔ 未改任何源码/语料/golden，⛔ 未提交）。
> 下表**每一行都是 lead 亲自重跑/重读**的结果。

### 51.1 lead 独立核实

| # | `R39` 结论 | lead 实测 | 判定 |
|---|---|---|---|
| 1 | **A**：sc-mini 的 `duration` 权威语义 | `sc-mini/internal/pass/analytics.go:527-560` 的 `projectMeasureDuration`：`col.Duration = &tir.DurationPlan{JoinAlias:"dur0", SubqueryTable, CorrelateColumn, FromDateColumn, ToColumn, Pick}` · `qp.DurationScalar = true` · `agg==median ⇒ qp.DurationInline = true`。渲染在 `sc-mini/internal/render/pipeline/analytics.go:242-262`：内层 `INNER JOIN (SELECT <correlate>, MIN(<date>) AS first_on FROM <table> GROUP BY <correlate>) AS dur0 ON dur0.<correlate> = <主表>.<correlate>`，外层 `COALESCE(AVG(<日期差>),0)`；日期差来自 **target 层方法** `DateDiffDaysExpr` | ✅ 成立（逐字核对） |
| 2 | 🔴 **B（最关键）**：`duration` **不**复用 `per` 的设施 | `render/pipeline/analytics.go:242` `if q.DurationScalar {`（**INNER JOIN 右侧分组子查询**）与 `:301` `if q.NestedScalar {`（`per` 的 **FROM 子查询**）是两个**并立分支、无共享 helper** ⇒ 形态不同源 | ✅ 成立 |
| 3 | 本仓零 date-diff 词汇 | `git grep -nE 'date_diff\|julianday\|DATEDIFF' HEAD -- templates/ internal/render/` = **零命中** | ✅ 成立 |
| 4 | R34 §2.4 的行号多处过期（`measure` `:686→691`、`buildWholeQuery` `:565→563`、`SQLColumn` `:153-179→153-177`、`storage.link` `:152-166→165-168` 等） | ⚠️ 未逐条复验（`T-F2` 在途 + 版本自 `46d73b5` 推进）⇒ **采信其结论方向** | ⚠️ 采信（方向性） |

**⚠️ 一条在途事实（lead 另经 `git diff` 独立确认）**：`T-F2` 正为 `per` 新增 **`PerAvgQuery() (string, error)`**（**无 dialect 参数**）+ `buildPerAvg` + `Target.PerAvgQuery()` + 词汇键 `per_avg`（照 median 的 whole-query 模板先例）⇒ 与 `duration` 所需的「**双 dialect** 日期差臂」**形态不同**，从在途代码侧再次印证 B 的结论。

### 51.2 🔴 `R39` 从语义层挖出的一条关键约束（`T-F3` 必须处理）

`duration` 的内层是 **`INNER JOIN`** ⇒ **主表中没有匹配相关行的行会被整体丢弃**（不是 LEFT JOIN 的补 NULL 语义）。这是**语义选择**而非实现细节，直接决定聚合的分母。
⇒ 派发 `T-F3` 时必须在任务书里**点名要求**：报告须给出该语义的**判别性语料**（能区分「INNER JOIN 丢行」与「LEFT JOIN 补 NULL」的输入）。⛔ 不得只断言「能跑通」。

### 51.3 `T-F3` 任务书的必需项（已由 `R39` §7 备好，可直接抄）

1. 新增 **双 dialect 臂**：`storage.date_diff_days.{sqlite,mysql}`（⚠️ **缺任一臂 ⇒ 构建失败**，机制 = `dialectSpelling`(`internal/render/v2/target.go:609-623`，`:619-620` 报错)）。
2. `PRES-066` **必然** raise；`PRES-068` 照 sc-mini 权威**应** raise（仅当实现选择允许 `duration` 与 `per`/`filter` 共存时方可留 `Reserved`）；**两个码 raise 即须同批**把 `internal/diagnostic/codes.go:288`/`:289` 由 `StatusReserved` 改 `StatusActive`（受 `internal/diagnostic/analysis_codes_test.go:154-203` 强制：扫描全仓非测试 Go 源，Reserved 码一经 raise 即红）。
3. 接线点 = `validate.go` 的 `validateMeasures`（`:404`，agg 分支收于 `:461`）内 `:463` 旁**并排**新增 `validateMeasureDuration`（照 `validateMeasurePer` `:469-494` 的范式）。
4. ⚠️ **派发时必须重取 HEAD 锚点**（见 51.4 第 2 条）。

### 51.4 纪律沉淀

1. ✅ **「先取证再派发」第二次证明其价值**：`per` 那轮把「自创语义」的风险归零；本轮把「**复用 `per` 设施**」这个**错误假设**归零 —— 若直接派发，`T-F3` 极可能去复用 `per` 的 `PerAvgQuery` 通道，而那是**错误形态**（`per` = FROM 子查询骨架 + 单臂；`duration` = INNER JOIN 骨架 + 双 dialect 臂）。
2. 🔴 **行号在派发时是易耗品**：R34 的落点清单在**同一天内**（锚点 `46d73b5` → `01e37eb`，中间只落了一个 `T-F1`）已大面积漂移 ⇒ 任务书里的行号**必须写明锚点**，并要求 agent **重取**（⛔ 不得直接抄上一份报告的行号）。与 §46.5「验行号要同时验版本」同族，此处补上「**跨报告转抄行号同样危险**」。

### 51.5 待办更新

| # | 项 | 状态 |
|---|---|---|
| `T-F3` | `duration`（**不含 `share_above`**，D-21） | 🔄 **取证已备**（§51）⇒ 待 `T-F2` 收口后**立即派发** |
| `T-F3` 的必需项 | ① 双 dialect 臂（缺臂即失败）② `PRES-066`/`PRES-068` raise + **同批**翻 `Active` ③ INNER JOIN 语义的**判别性语料** | ⏳ 已备，写进任务书 |

---

## §52 ✅ `T-F2`(`r37-tf2-per`) 收口 —— `per` lowering 落地并验收通过（`analytics.x6` **113 → 115**）

### 52.1 提交（lead 代提，路径限定）

| 提交 | 内容 |
|---|---|
| **`30cb632`** | `feat(analytics): T-F2 —— per 引用平均 lowering（SQLVocabulary.PerAvgQuery + storage.per_avg 词汇 + buildPerAvg；语料正例 per_avg_amount）`（**12 files, +354/−27**） |
| **`625f088`** | `docs(reports): R37 —— T-F2 per lowering 报告`（283 行） |

### 52.2 lead 独立复核（⛔ 不采信自述）—— 全项与自报一致

| 复核项 | lead 实测 | 判定 |
|---|---|---|
| 核心计数 | 我自建二进制 `/tmp/scc-lead-tf2-redo/scc`：`conformance --extension analytics.x6` = **T0 115 / 0 skipped / exit 0**（基线 113 = 我 §47 亲身实测） | ✅ |
| 锚点有效性 | `git diff --stat 832e74c 70dea68 -- '*.go' 'templates/**' 'conformance/**' 'cmd/**'` = **空** ⇒ 期间纯文档前移 ⇒ 113 基线成立 | ✅ |
| 改动面 | `git diff --numstat` **逐项等于**其自报（41/0 · 29/0 · 14/6 · 100/11 · 101/8 · 2/2 · 3/0 · 5/0 · 23/0 · 24/0） | ✅ |
| 既有产物 | 既有 14 个 SQL golden 的 `git diff --numstat` = **空**（逐字节未变）· `catalog.json` = **未变** · `analytics.json` 纯增 41 | ✅ |
| e2e pin | `agui_e2e_test.go` diff 恰 **2/2**（`!= 7` → `!= 8`），⛔ 无 `>=` / 删断言 / `t.Skip` ⇒ 与 `T-F1` 的 `6`→`7` **逐字同形** | ✅ |
| 架构合规（D-20） | `sqlgen.go` 的 `sqlite\|mysql` 计数 **改前 2 = 改后 2**，命中行仅 `:46`/`:47` 常量 ⇒ **零词法泄漏** | ✅ |
| 语料正例 | `analysis.yaml` 新增 `per_avg_amount`（`per: customer` · `agg: avg` · `field: amount` · `window: period month` · `limit: 1`）⇒ **触发计数 0 → 1** | ✅ |

### 52.3 🔴 lead 自设计的注入实验（`T-F2` 未做的第二层）

`T-F2` 的 (iv) 做的是 GROUP BY 键突变。我补了一层**直接检验它声称的一条关键差异**（「内层必须裸 `AVG`，不可复用本仓 `avg` 的 `COALESCE(AVG(…),0)`，否则全 NULL 组变 0 被计入」）：

| 组 | 注入 | 结果 |
|---|---|---|
| **L1** | `storage.per_avg.query` 的内层 `AVG({column})` → **`COALESCE(AVG({column}), 0)`**（SQL 仍合法） | 🔴 `exit=1`，`CONF-001 … first difference at sql/per_avg_amount.mysql.sql:4` + `:sqlite:4`，附 golden/generated **逐字对照** ⇒ **该语义确实被 golden 钉住** ✅ |
| 还原 | `cp` 回备份 | ✅ sha256 复原 `917c6366…e409e0`；`git diff --numstat` 回到 **24/0**；复跑 **115/0** |

### 52.4 全量验收（lead 亲跑，`/tmp/scc-lead-tf2-redo/scc`）

| 口径 | 改前 → 改后 | 口径 | 改前 → 改后 |
|---|---|---|---|
| `go test -count=1 ./...` | ok 20 / FAIL 0 → **ok 20 / FAIL 0** | `reporting.x6` | 79 → **79**（⚠️ `R38` 曾警告 `target.go`/`target.v2.yaml` 改动可能影响 reporting ⇒ **实测无影响**） |
| 裸跑 `conformance` | 50 → **50** | `service.x6` | 67 → **67** |
| `presentation.x6` | 77 → **77** | `actions.x6`（后台通道） | 83/3/13 → **83/3/13** |
| `wire.x6` | 51 → **51** | **`analytics.x6`** | **113 → 115** ✅ |

### 52.5 🔴 缺口登记（`T-F2` 自报 5 条 + **lead 对一条的定性修正**）

| # | 缺口 | `T-F2` 的定性 | **lead 的判定** |
|---|---|---|---|
| **A** | `per` 字段**绕过授权检查**（`rejectField` 全仓仅 3 个调用点：`:342` measure 字段 · `:351` filter 字段 · `:378` dimension 字段，**无 `m.Per`**），且不进 `grantsFor`（`:637-675`）的 `consumed` | 「预存，未改」 | 🔴 **修正为「本批新开可达」**：此前 `per` 一律被显式拒绝 ⇒ 路径不可达；本批打开 ⇒ 缺口可达。且 `compile.go:386-387` 注释逐字：「The grant list records every field the query may read… **It is the auditable form of "authorization was applied"**」⇒ per 被**读取**却不在这份「授权已施加」的清单里。**建议在 `T-F3` 之前处置**（`duration` 消费 4 个字段，会放大同一缺口） |
| **B** | `per` + 兄弟 measure ⇒ **fail-closed 返回裸 error**（我已核实 `if len(q.Measure) != 1 { return fmt.Errorf(...) }` + 注释「must fail closed rather than lower only the per measure」） | 「已在 build 失败关闭」 | ⚠️ **处置方向正确**（避免静默丢 measure），但**无诊断码** ⇒ 用户拿不到可断言的诊断。⏳ **待裁**：是否提升为诊断码（`PRES-064` 家族或新码） |
| **C** | manifest 不记录 `per` 语义 ⇒ 消费者无法区分 per-avg 与普通 avg（故**未动** `analytics.schema.json`） | 登记 | ⚠️ 与 **`O3`** 同源（schema 声明 vs 产出）⇒ 并入 `O3` 一并裁 |
| **D** | `TestAnalyticsArtifactGoldenGoesRedOnADeletedQuery` 的**命名序脆弱**（它以 `- id: customer_stats` 为切点删除其后全部查询） | 登记；新语料取名 `per_avg_amount` 以绕开 | ⚠️ 我核了该测试：`analytics_artifact_test.go:135-149` 的断言实为 `if err == nil { t.Fatal(...) }` ⇒ **只检查「变红」**，未断言消息内容 ⇒ `T-F2` 的规避**偏保守但无害**。登记为**次要** |
| **E** | `per+filter` 路径有**单测覆盖、无语料覆盖** | 登记 | ⚠️ **§46.7 同族形态**（判据存在 ≠ 判据覆盖到该对象）⇒ 登记 |

### 52.6 ⚠️ lead 任务书缺陷（自省）

我在派单里写了停止条件「需要改动超过 **3** 个文件 ⇒ 停下上报」。`T-F2` 实际改了 **12** 个文件却**没有停**，而是完成并逐条解释（接口必要连带 + 加语料的确定性连带）。
⇒ **判定：`T-F2` 的处置正确，错的是我的阈值。** 同类先例 `T-F1` 也是 **11 files** ⇒ 该阈值从一开始就不合理。
⇒ **纪律**：停止条件的量化阈值**必须参考同类批次的先例**（⛔ 不得凭空设定）；否则会诱导 agent 为了「不触发停止条件」而**把改动拆碎或隐瞒范围**——那是比「改多了」更坏的失败形态。

### 52.7 待办更新

| # | 项 | 状态 |
|---|---|---|
| `T-F2` | `per` lowering + 语料正例 | ✅ **完成并验收通过**（`30cb632`/`625f088`；§52） |
| **`T-F4`**（新） | measure 副字段的授权检查与 grant 登记（以 `per` 为落点） | 🔄 **已派发**（见 §53）；⚠️ **`T-F3` 的前置** |
| `T-F3` | `duration`（不含 `share_above`） | ⏳ 取证已备（§51）⇒ 待 `T-F4` 落地 |
| 缺口 B | `per` + 兄弟 measure 的诊断码化 | ⏳ 待裁（§52.5） |
| 缺口 C/E | manifest 不记 per 语义 · per+filter 无语料 | ⏳ 并入 `O3` / 登记 |

---

## §53 📌 派发记录：`T-F4`(`r40-tf4-per-grant`) —— measure 副字段的授权检查与 grant 登记（2026-10-13 21:0x）

**派发依据**：§52.5 缺口 **A**（lead 定性为「**本批新开可达**」：`T-F2` 打开 `per` 路径前该缺口不可达）。

**任务书要点**：
1. ⛔ **第一步必须先取证「谁读 `QueryIR.Fields`」**（消费点 `文件:行号` + 进入哪个 artifact + **是否有 golden**）；**无法回答即停下上报**，⛔ 不得臆造形态。（lead 已预先查明：`analytics.json` 中**没有** `fields`/`grants` 键 ⇒ 它进的是 **IR**。）
2. **修**：① 为 `m.Per` 加 `rejectField`（照 `compile.go:342` 的范式）② `m.Per` 进 `grantsFor`（`:637-675`）的 `consumed` ③ 若有 golden ⇒ 用**既有 regen 机制**重生成 + 逐行审 diff。
3. **三组实验**：**E1** 构造「`per` 指向越权 reference」⇒ 编译必须被拒；**E2 判别力**（把新增的检查删掉 ⇒ E1 的断言必须变红）；**E3 登记判别力**（把 `m.Per` 从 `consumed` 去掉 ⇒ 若 golden 变红则登记真的生效）。
4. **另需登记（⛔ 不改码）**：`duration` 的四个字段（`from.entity` / `correlate` / `date_field` / `m.Duration.ToField`）应照何处登记与检查，给出一行一个 `文件:行号`。
5. **验收**：`analytics.x6` **应仍为 115**（`per_avg_amount` 的 `customer` 属有权字段 ⇒ 不应变化）+ 裸跑 50 / presentation 77 / wire 51 / reporting 79 / service 67 / actions 83-3-13 + `go test` ok 20 / FAIL 0；二进制**独立** `/tmp/scc-tf4/scc`。
6. **停止条件**（四类硬停）+ ⛔ **不得为让测试变绿而放宽既有断言**。

⚠️ **lead 的前置判断（可被报告推翻）**：该缺口的处置**不应等待 owner 级裁决** —— 它是「恢复 `rejectField` 在四类字段上的一致性」（`m.Field` / `filter` / `dimension` 三者早已检查，`per` 是遗漏）。若报告证据显示这反而是**有意的设计选择**，则本节结论作废并回到 owner 待裁。

**后续**：`T-F4` 收口 → lead 独立复核 → 代提交 → 派 `T-F3`（`duration`，**不含 `share_above`**）。

---

## §54 ✅ `T-F4`(`r40-tf4-per-grant`) 收口 —— `per` 缺口的授权检查 + grant 登记（⚠️ **agent 死于框架 socket 错误，工作已完成**）

### 54.1 ⚠️ 失败性质判定：**执行通道故障，非任务失败**

`r40-tf4-per-grant` 上报 `400 connect ECONNREFUSED /var/folders/.../workbuddy-pac-13169-*.sock`（跑满 16m15s 后）。按本项目纪律，**以文件系统事实为唯一判据**，实测：

| 事实 | 证据 |
|---|---|
| 实质工作**已完成** | `internal/analytics/compile.go` **+19/−0**、`internal/analytics/compile_test.go` **+139/−0**（3 测试 + 1 fixture） |
| 报告**已产出** | `docs/planning/integrate-sc-mini/reports/R40-TF4-per-grant.md`（263 行，含 E1/E2/E3 逐字输出） |

⇒ 失败发生在**收尾阶段**（socket 断连），**不是**工作失败。agent 终止后其改动**不自动入库** ⇒ 由 lead 代提（§54.4）。**⛔ 未就地重试**（纪律：换通道取证，不原地重试）。

### 54.2 lead 独立复核（⛔ 不采信自述）—— 全项成立

| # | 复核项 | 我的实测 | 判定 |
|---|---|---|---|
| 1 | 🔴 **E3 降级判据的前提**：`analytics.ir.json` **无 golden** | `internal/conformance/analytics_artifacts.go:103-123` 的 `produced` map 只含 `sql/**`、`analytics.json`、`catalog.json`；`expected/` 目录实测**只有** `analytics.json`/`catalog.json`/`sql`；全仓 `analytics.ir` 仅命中 `cmd/scc/*.go` + `internal/analytics/catalog.go` | ✅ **前提成立**（E3 用「单测 + artifact diff」替代 golden 是**必要**而非偷懒） |
| 2 | 🔴 **缺口 2**：`compileRequire` 内 `rejectField` 计数 | `awk '/^func compileRequire/,/^}/' \| grep -c rejectField` = **0** | ✅ 成立 |
| 3 | 🔴 **缺口 3**：`q.DateField` 只登记不检查 | `compile.go:681-683` 登记进 `consumed`；`compileQuery` 内 `rejectField(...DateField)` 计数 = **0** | ✅ 成立 |
| 4 | E1 单测**判别力根基** | fixture 中 `customer` 与 `secret_owner` **唯一差别 = `Sensitive: true`**（受控对照）；断言的是**具体原因** `reason == HiddenSensitive`（非「有拒绝即可」）；且**自带 fail-closed 反证**（`TestPerOnAllowedReferenceKeepsCompiling`） | ✅ **高质量** |
| 5 | 常态验收 | `go test` **ok 20 / FAIL 0** · analytics **115** · 裸跑 50 · presentation 77 · wire 51 · reporting 79 · service 67（全 exit 0） | ✅ 与自报**逐数一致** |

### 54.3 🔴 lead 自设计的两个注入实验（`T-F4` 的 E2/E3 之外的第二层）

它的 E2 做的是「**删臂/短路**」（构建失败路径）。我补的是**语义突变**（仍可编译但语义不同）——这才是检验「闸门绿但产物坏」的那一层：

| 注入 | 改法 | 结果 |
|---|---|---|
| **A** | 把守卫改为 `if false && m.Per != "" && !isAllowed(...)` | `EXIT=1`：`TestPerOnForbiddenReferenceIsRefused` 报 **`rejected=[]`** ⇒ 守卫**真在起作用**，E1 不是恒真断言 |
| **B** | grant 登记**错认字段**：`consumed[m.Per]` → `consumed[m.Field]` | `EXIT=1`：`got [{Field:amount Basis:role:finance}]`（`customer` 消失）⇒ E3 判据①钉住的是**正确字段**，非「有登记即可」 |

两次均**还原后 sha256 复原**（`00e76236…7b70`）、`git diff --numstat` 回到 **19/0**。

⚠️ **一个值得记录的观察**：注入 A 让 E1 变红的同时，`TestPerOnAllowedReferenceKeepsCompiling` **仍绿** ⇒ 两条断言**互补**：单靠任一条，劣质实现（如「拒绝所有 `per`」）都能骗过；两条合起来才钉死。这正是 §54.2 第 4 项判它「高质量」的实质理由。

### 54.4 提交（lead 代提，路径限定）

| 提交 | 内容 |
|---|---|
| `33bb955` | `fix(analytics)`: `per` 副字段的 `rejectField` 授权检查 + `grantsFor` 登记 + 3 单测（3 files, +421） |

### 54.5 🔴 本轮最重要的发现：这**不是**「`duration` 会放大四倍」，而是**一条既有的缺口线**

`T-F4` 的 §5 在给 `duration` 找落点时，**顺带证伪了 lead 在 §52.5 的表述**。我逐条复核后确认：缺口的范围比我原先判断的**更广**——

| # | 缺口 | 状态 | 证据（HEAD 锚点） |
|---|---|---|---|
| 1 | `m.Per`（measure 副字段） | ✅ **本批闭合** | `compile.go:346-357` / `:656-662` |
| 2 | `r.Correlate` / `r.DateField`（`requires` 的两个字段） | 🔴 **无 `rejectField`**（**预存**，非本批引入） | `compileRequire` 内 `rejectField` = 0；`compile.go:512`/`:528` |
| 3 | `q.DateField`（查询窗口锚点） | 🔴 **只登记、不检查**（**预存**） | `compile.go:681-683` 登记 vs `compileQuery` 无检查 |
| 4 | `q.Requires` 的 grant 登记 | 🔴 **完全未登记**（**预存**） | `grantsFor` 无 requires 循环 |

⇒ **修正 §52.5 的表述**：`duration` **不是**引入新缺口，而是**落在这条既有的缺口线上**——它一次性消费 `from.correlate` / `from.date_field` / `to_field` **3 个字段**，会把这族缺口再加 3 条。
⇒ **对 `T-F3` 任务书的影响**：不能再把 `T-F3` 写成「实现 `duration` + 顺手加 4 个检查」，而应写成「**补齐 `requires`/`duration` 这一族的授权面**」——否则下一个 measure 类型还会再撞一次。
⏳ **是否把缺口 2/3/4 并入 `T-F3` 同批，或单开一个「授权面补齐」批次，属排期决策 ⇒ 列出待 owner 裁。**

### 54.6 待办更新

| # | 项 | 状态 |
|---|---|---|
| `T-F4` | `per` 授权检查 + grant 登记 | ✅ **完成并复核通过**（§54） |
| 🔴 **缺口线**（新登记） | `requires`/`q.DateField` 的授权面（§54.5 缺口 **2/3/4**） | 🔄 **已派发 `T-F5`**（见 §55）；判为与 `T-F4` 同性质（不需 owner 裁决） |
| `T-F3` | `duration`（不含 `share_above`） | ⏳ 取证已备（§51）+ 落点已备（`R40` §5）⇒ **待 `T-F5` 落地后派发**（站干净授权基线） |
| fail-open？ | `compileRequire` 的 `ok=false` 静默跳过是否可达（§55） | ⏳ `T-F5` 取证中 |
| `T-F3` | `duration`（不含 `share_above`） | ⏳ 取证已备（§51）+ 落点已备（`R40` §5）⇒ **可派发**，待上述裁决 |
| 缺口 B | `per` + 兄弟 measure 的诊断码化 | ⏳ 待裁（§52.5） |
| 缺口 C/E | manifest 不记 per 语义 · per+filter 无语料 | ⏳ 并入 `O3` / 登记 |
| 环境 | `actions.x6` 在本机反复 137（含 T1 容器层 composer 阶段） | ⚠️ **记环境问题**（§54.1 口径），非本批引入 |

---

## §55 📌 派发记录：`T-F5`(`r41-tf5-authz-line`) —— 补齐 `requires` / 窗口锚点的**授权面**（2026-10-13 21:2x）

**派发依据**：§54.5 的缺口线（缺口 **2/3/4**）。lead 已判其**与 `T-F4` 同性质**（同一闸门 `rejectField` 在四类字段上的一致性），**不需 owner 级裁决**。

**派发前 lead 取证（两条，决定了任务书形状）**：

| # | 事实 | 证据 | 影响 |
|---|---|---|---|
| 1 | 🔴 **`compileRequire` 签名不含 `allowed` / `subject`** | `compile.go:503`：`func compileRequire(r *Require, ent *EntityView, snap *Snapshot, queryWindow *WindowIR) (RequireIR, bool)` | 授权检查**必须落在调用点** `:330-334`（在 `compileQuery` 作用域内，那里有 `allowed`/`subject`）⇒ 任务书已写明，避免 agent 为改签名而扩面 |
| 2 | ✅ **语料影响面极小** | 全仓 `requires:` **仅 1 处** = `analytics.x6/input/analysis.yaml:106-109`，其 `correlate: customer` / `date_field: visited_on` 均为 **unrestricted**（`R40` §3-E3 的 grant list 已证） | ⇒ 修复**不应扰动任何既有语料判定** ⇒ 验收断言可写死「`analytics.x6` **应仍为 115**」；数值若变则**先停下归因**，⛔ 不许改语料 |

🔴 **另发现一处待取证的形态**（已写进任务书 Q1）：`compileRequire` 返回 `ok=false` 时，调用点 `:331-333` **静默跳过**该 require（不拒绝、不报错）。若该路径**可达** ⇒ 这是 **fail-open**（静默丢过滤条件 ⇒ 结果集变大 ⇒ 静默错误结果），与 `T-F2` 发现 ① 的 fail-open 同族。**本轮只要求取证与登记**，是否一并处置由 Q1 结论 + owner 决定。

**任务书要点**：
1. **第一步取证三问（⛔ 先做，做完才动代码）**：**Q1** `compileRequire` 的 `ok=false` 路径可达性 + validate 是否已保证 requires 有效；**Q2** `r.DateField` 在**哪个实体**上解析（⇒ 决定用哪个 allowed 集合，本轮最易错点）；**Q3** `snap` 取「某实体某 subject 可读字段集合」的**确切 API 名**（⛔ 不转抄 `R40` §5 的 `QueryableFields`，须复核真实存在）。
2. **修四项**（全在 `compile.go`）：`r.Correlate` / `r.DateField` 的 `rejectField`（照 `:378-396` 的 **host-correct** 范式）+ `q.DateField` 的 `rejectField`（⚠️ `SystemDateAnchor` 是默认值**非真实字段**，不得检查）+ `grantsFor` 补 `q.Requires` 登记。
3. **实验**：E1（越权 `requires` ⇒ 必须拒，报**具体原因**）+ E2（判别力：守卫改必然通过 ⇒ E1 变红）+ E3（登记判别力：用**单测或 `analytics.ir.json` diff**，因该 IR **无 artifact golden**）+ 🔴 **fail-closed 反证**（「有权字段仍须通过」——照 `T-F4` 先例，两条断言**互补**才能钉死）。
4. **验收**：`analytics.x6` **应仍为 115** + 裸跑 50 / presentation 77 / wire 51 / reporting 79 / service 67 + `go test` ok20/FAIL0；⚠️ `actions.x6` **本机当前反复 137**（已知环境问题）⇒ **跳过并如实登记「未执行 + 原因」**。
5. **停止条件**（四类硬停）+ ⛔ 不得为让测试变绿而放宽既有断言。

**后续**：`T-F5` 收口 → lead 独立复核（含**自设计注入实验**）→ 代提交 → 派 `T-F3`（`duration`，**不含 `share_above`**；届时将站在**干净的授权基线**上）。

---

## §56 ✅ `T-F5`(`r41-tf5-authz-line`) 收口 —— `requires`/窗口锚点授权面补齐（🟢 通过；但 lead 复核出**一条残留缺口**与**一条口径限制**）

### 56.1 提交

| 提交 | 内容 |
|---|---|
| `5f18399` | `fix(analytics)`: `requires`/窗口锚点纳入授权检查 + grant 登记（`compile.go` +63/−1 · `compile_test.go` +246，5 单测） |

### 56.2 lead 独立复核（⛔ 不采信自述）—— 全项成立

| # | 复核项 | 我的实测 | 判定 |
|---|---|---|---|
| 1 | 常态化验收 | `go test` **ok 20 / FAIL 0** · `analytics.x6` **115**（不变，且已归因） · 裸跑 50 · presentation 77 · wire 51 · reporting 79 · service 67（全 exit 0） | ✅ 与自报**逐数一致** |
| 2 | **Q2 的宿主判定**（本轮最易错点） | `compile.go:504` 的 `reqEnt` + `:536` 的 `dateFieldKind(reqEnt, …)` 确证锚点在 require 自己实体上解析 ⇒ 授权集合须取 `QueryableFields(r.Entity, subject)` | ✅ |
| 3 | **Q3 的 API 名** | `func (s *Snapshot) QueryableFields(entity, subject)` 在 `internal/analytics/snapshot.go:313` **真实存在**（非转抄） | ✅ |
| 4 | **S4 fail-open 的定性** | `internal/bir/validate.go:363-369` 确以 KERN-003「`reference target %q not found`」断言 target 已声明 ⇒ 正常前链路不可达；且 `internal/compile/compile.go:265` 确实调用 `bir.ValidateUnitTables` | ✅ 定性诚实（非现实漏洞，但**形态**真实） |
| 5 | **我的注入 C（自设计，host-correct 反面）** | 把 `reqAllowed, _ := snap.QueryableFields(reqEnt.Name, subject)` 改为 `reqAllowed := allowed` ⇒ **变红**：`TestRequiresAndAnchorOnAllowedFieldsKeepCompiling` 报 `rejected=[{Visit visited_on unknown_field … (compiler inconsistency)}]` ⇒ **host-correct 语义被钉住**；还原后 sha256 复原（`0070549133a1d9bc`） | ✅ |

⚠️ **复核中的一次自我纠错（值得记录）**：我先推断「`T-F5` 声称的 host-correct 没有断言能区分」——因为 `rejectField` 的 `reason` 来自 `snap.FieldVisibilityOf`（与 `allowed` 参数**无关**），故 `r.Entity`/`r.Reason` 两条断言都**无法**区分。但继续读到 **fail-closed 反证**（`TestRequiresAndAnchorOnAllowedFieldsKeepCompiling`）才发现它构造的正是「宿主字段 `visited_on` 在查询实体 `Deal` 上不存在」的**误拒方向**场景 ⇒ **判别力存在**。⇒ 再次印证「两条断言互补」：只看 E1 会误判缺判别力，加上反证才完整。
⚠️ **fixture 的一处非现实性（minor）**：`Visit` 同时有 `customer` 与 `secret_owner` 两个 reference 指向 `Customer`——这**违反 `KERN-010`**（`bir/validate.go:223-226`，Error 级）。因手工构造 snapshot 不走 BIR 校验故测试可跑，不影响所验证的授权逻辑，但**降低了 fixture 的现实性**，登记备查。

### 56.3 🔴 lead 复核新发现：`requires` 的 **reqEnt 侧 FK 列**被读取但未检查（残留缺口）

**事实链（全部 HEAD 锚点）**：

| # | 事实 | 证据 |
|---|---|---|
| 1 | ON 条件**两侧**都被读取 | `compileRequire` 构造 `On: alias + "." + naming.FKName(ref.Target) + " = " + naming.TableName(ent.Name) + "." + naming.FKName(ref.Target)` ⇒ **reqEnt 侧的 FK 列也被读** |
| 2 | `T-F5` 只检查了 ent 侧的 `r.Correlate`（逻辑字段名） | `compile.go:344-357` |
| 3 | 该 FK 列**唯一对应** reqEnt 上的一个逻辑字段 | **KERN-010**（`bir/validate.go:223-226`，`codes.go:59` **Error 级且 Active**）+ `compile.go:265` 的 `bir.ValidateUnitTables` ⇒ 一个实体对同一 target 只能有一个 reference |
| 4 | 物理列名由 target 推导 | `columnFor`（`compile.go:651-660`）对 reference 返回 `FKName(f.Target)` = `to_snake(target)+"_id"`（`naming/naming.go:64-66`） |

⇒ **存在一条真实越权路径**：若 reqEnt 上指向同一 target 的 reference 字段是 `Sensitive`，则读它的 FK 列是越权，而当前**不被检查**。

⚠️ **同时更正 lead 在 §54.5 与 §55 的一处判断**：我先前推断「R40 §5 的『两侧检查』**不可实施**」（理由是「多个字段可能共用物理列」）——**该推断错误**：KERN-010 恰好排除了这种情况，⇒ `FKName(target)` 与 reqEnt 的逻辑字段**一一对应**，两侧检查**是可实施的**。⇒ **R40 §5 的「两侧」是对的**；`T-F5` 任务书 §3-item-1 只要求 ent 侧**是我任务书的不完整**，非 agent 之过（它已按令执行并如实登记建议）。

### 56.4 🔴 随之暴露的结构限制：`grantsFor` **无法表达跨实体读取**

`grantsFor(ent, allowed, q, subject)` 只为**一个查询实体**产出 grant list。⇒ 即使补上 reqEnt 侧的**授权检查**，那条读取**在 grant list 里无处登记**（IR 的 `QueryIR.Fields` 是 per-query-entity 的）。
⇒ 这是 **IR 结构层限制**，且 `duration` 的 `from.*` 字段（在 `from.entity` 上）**会撞同一面墙**。

### 56.5 ⚠️ 复核限制：`actions.x6` 本机**无法独立复验**（并解开一处口径之谜）

| 发现 | 证据 |
|---|---|
| 🔴 **`--level 1` ≠ `--level all`** | `runner.go:94-96` 要求 level ∈ {1,2}，`--level all` 被映射为 **2**。实测：`actions.x6 --level 1` 的 T0 = **58**；agent 自报（`--level all`）的 T0 = **83** ⇒ **两者不可比**，引用数字**必须写明 level** |
| 🔴 本机**取不到** `actions.x6` 的 `--level all` 数字 | `--level all` 会跑到 T1 容器层（`t1.action_verify…build_and_routes`）⇒ 本机 137 被 SIGKILL ⇒ 报告**不打印** T0 行 ⇒ agent 报的 **83/3/13 我无法独立复验**，只能记「采信其自报 + 本机环境阻塞」 |

⚠️ 连带更正一条口径纪律：`regress.sh:265` 硬编码 `--level all` ⇒ **经 regress.sh 得到的数字与我手工 `--level 1` 得到的数字不同源、不可混用**。

### 56.6 待办更新

| # | 项 | 状态 |
|---|---|---|
| `T-F5` | `requires`/窗口锚点授权面 | ✅ **完成并复核通过**（`5f18399`；§56） |
| 🔴 **新登记** | `requires` 的 **reqEnt 侧 FK 列**未检查 + `grantsFor` 无法表达跨实体读取 | ⏳ **待 owner 裁**（§56.7） |
| `T-F3` | `duration`（不含 `share_above`） | ✅ **已派发**（`r43-tf3-duration`，第 2 次）；取证（§51）+ 落点（`R40` §5 + §56 更正）已备；**无前置**（§56.7 与授权口径已裁：`D-24`/`D-25`）⚠️ 授权面部分已**冻结**（§59.5） |
| fail-open（S4） | `snap.Entity(ref.Target)` 失败的静默丢弃 | ⏳ 已定性「前链路不可达」⇒ 低优先，登记 |
| 缺口 B | `per` + 兄弟 measure 的诊断码化 | ⏳ 待裁（§52.5） |
| 缺口 C/E | manifest 不记 per 语义 · per+filter 无语料 | ⏳ 并入 `O3` / 登记 |

### 56.7 📌 需 owner 裁定的一个语义问题（这是 §56 的核心决策点）

**问题**：「关联条件（`ON req.fk = ent.fk`）中读取**对方实体**的外键列」，**算不算**「查询读取了该字段」？

| 选项 | 内容 | 代价 / 风险 |
|---|---|---|
| **(a) 现在补**（单开小批次） | 从 `ref.Target` 反查 reqEnt 的 reference 字段名并检查 | ⚠️ **grant 登记无处放**（§56.4 的结构限制）⇒ 只能做「检查」不能做「登记」，会破坏 `rejectField` 与 `grantsFor` 的**成对**不变式 |
| **(b) 并入 `T-F3`（lead 推荐）** | `T-F3` 的 `from.correlate` **同族**（R40 §5 明说读两侧）⇒ 一并处置，并**同批**决定「跨实体读取如何在 IR 表达」 | 需先把「跨实体读取」的 IR 形态定下来（这本身是一个小设计）；好处是**只做一次**，避免 `T-F3` 再撞 |
| **(c) 登记为已知限制** | 明确「授权模型只覆盖单实体读取，不覆盖关联条件里的对方外键列」 | 成本 0，但**留下真实越权路径**（若对方字段为 sensitive） |

**lead 建议：先做 (b)，但需要你给一个肯定**——因为它不是「恢复一致性」（`per`/`requires` 那类的遗漏），而是**授权模型的覆盖面扩展**，属语义变更。

> ✅ **已裁（2026-10-13 23:4x，记为 `D-24`）**：**「关联条件不算『查询读取了该字段』，仅输出才算。」**
> ⇒ 上表 **(a)/(b)/(c) 三选项全部作废** —— 该读取**不落入授权模型的适用范围**（`ON` 两侧均为 `naming.FKName(ref.Target)` 的**机械推导列**，无用户声明者），因此既非「需补的检查」也非「需登记的限制」。
> ⇒ **§56.3 的残留缺口关闭**；**§56.4 的「`grantsFor` 无法表达跨实体读取」不再是缺口**（本就无需登记）。
> 详见 **§58**；台账条目见 `DECISION-JOURNAL.md` **D-24**。

---

## §57 📌 派发记录：`T-F3`(`r42-tf3-duration`) —— `duration` measure 的 lowering 与语料正例（2026-10-13 21:4x）

**派发依据**：§51（`R39` 取证）+ `R40` §5（落点清单，已按 §56.3 更正）+ §56（reqEnt 缺口排除）。

**本批范围**（严格遵守）：

| 项 | 含？ |
|---|---|
| `duration` lowering（语言 + IR + 校验 + 词法 + 渲染五层） | ✅ |
| 语料正例 + `S7A2_REGEN_SQL` 重生成 golden | ✅ |
| `PRES-066` / `PRES-068` raise + **同批**翻 `Active`（受 `analysis_codes_test.go` 强制） | ✅ |
| **双 dialect** 日期差臂（`storage.date_diff_days.{sqlite,mysql}`） | ✅ |
| `share_above` | ⛔ **不含**（owner 裁：延后） |
| 🔴 **跨实体读取的授权扩展**（§56.7） | ⛔ **不含** —— ⚠️ **已由 `D-24` 裁为「不构成字段读取」⇒ 本项不再是缺口**（见 §58.2）；任务书相应改写 |

**任务书六条关键背景**（均已由 `R39`/lead 取证，附锚点）：
1. **权威语义在 sc-mini**：`projectMeasureDuration`（sc-mini 侧 `pass/analytics.go:527-560`）⇒ 内层 `INNER JOIN (SELECT 相关列, MIN(日期) … GROUP BY 相关列)` + 外层 `COALESCE(AVG(日期差), 0)`；🔴 **内层 `INNER JOIN` ⇒ 无匹配相关行的主表行被整体丢弃**（**不是**补 NULL）⇒ 决定聚合分母 ⇒ **必须有判别性语料**。
2. 🔴 **不复用 `per` 的设施**（`R39` 已否定「复用」假设）：`per` 走 FROM 子查询（`NestedScalar`），`duration` 走 INNER JOIN 右侧分组子查询（`DurationScalar`），**两条独立路径无共享 helper**。
3. **五层落点**：`types.go` 的 `Measure`（无 `Duration` 字段）/ `compile.go` 的 `MeasureIR` + 填充点 / `validate.go` 的 `validateMeasures`（照 `validateMeasurePer` 范式）/ `SQLVocabulary` + `target.v2.yaml` / `sqlgen.go` 的 `measure`+`buildWholeQuery`+`columnsOf`+`SQLColumn`。⚠️ **行号已因 `T-F4`/`T-F5` 下移，⛔ 不得抄 `R39` 的旧值**。
4. **`PRES-066` 必然 raise**；**`PRES-068` 照 sc-mini 权威也应 raise**；raise 即须**同批**把 `diagnostic/codes.go` 的 `StatusReserved → StatusActive`（Reserved 码有 raiser 而 Status 未翻 ⇒ `analysis_codes_test.go` 变红）。
5. **双 dialect 臂**：本仓对 date-diff **零词汇**；date-diff 因 dialect 而异（SQLite `julianday`）⇒ 必须分 dialect。缺**任一**臂 ⇒ 构建失败（`dialectSpelling`）。
6. **落点守 D-20**：`SQLVocabulary` 加方法 + **target 侧**加词汇，⛔ 不得在 `internal/analytics` 内硬写引擎词法。

**六个必做实验**（⚠️ 比 `T-F2` 多一个）：常态 · **缺省即失败（sqlite 臂）** · 🔴 **缺省即失败（mysql 臂）**（**只删一臂不算完成**——这是检验「双 dialect 真的是双臂」的那一层）· golden 塞垃圾 · **语义突变** · 架构合规自证（零新增词法泄漏）。

**验收**：`analytics.x6` 改前 **115** → 改后 N；`go test` ok20/FAIL0；裸跑 50 / presentation 77 / wire 51 / reporting 79 / service 67。
⛔ **`actions.x6` 明确要求跳过**（本机 T1 容器层反复 137 = 已知环境问题）；⚠️ 口径必须写全，且**不得混用 `--level 1` 与 `--level all`**（§56.5）。

**停止条件**：四类硬停；⚠️ 文件数阈值写 **>12**（同类先例 `T-F1`/`T-F2` 为 11–12 files），并要求**逐条说明连带关系**而非把改动拆碎——这是 §52.6 那条任务书缺陷（凭空设定量化阈值会诱导 agent 隐瞒范围）的修正。

**后续**：`T-F3` 收口 → lead 独立复核（含**自设计注入实验**，重点验**双 dialect 两臂**与 **INNER JOIN 判别性**）→ 代提交 → 再议 `compare` / `O2` / `O3` / `targets.x6` 重测。

> ⚠️ **本批首次派发失败**（`r42-tf3-duration`，3m57s，框架层 socket 断连）——**文件系统足迹为零**，已按 §58.4 判定后**重派**。

---

## §58 ✅ owner 裁决 `D-24`：「关联条件」不构成字段读取 —— `§56.7` 关闭（2026-10-13 23:4x）

### 58.1 裁决原文与依据

> **owner 原话**：「关联条件 不算「查询读取了该字段」， 仅输出才算」

**依据（🅒 亲读，`HEAD = 40afa87`）**：`compileRequire` 的 `On` 字段逐字为

```go
On: alias + "." + naming.FKName(ref.Target) + " = " +
    naming.TableName(ent.Name) + "." + naming.FKName(ref.Target),
```

⇒ **两侧都是编译器由 `ref.Target` 经 `naming.FKName` 机械推导的物理外键列**，**没有任何一侧是用户声明的字段名**。
这正是本裁决的判别依据：**声明性**——「用户 DSL 声明过的字段」与「编译器为接表而推出的列」不同类，后者**不构成一次字段读取**。

### 58.2 影响面（四处，均已落地到文档）

| # | 项 | 变化 |
|---|---|---|
| 1 | `§56.7` 的三个候选 (a)/(b)/(c) | ✅ **全部作废**（既非「需补的检查」，也非「需登记的限制」） |
| 2 | `§56.3` 的「reqEnt 侧 FK 列残留缺口」 | ✅ **关闭** —— 它不是缺口 |
| 3 | `§56.4` 的「`grantsFor` 无法表达跨实体读取」 | ✅ **不再是缺口** —— 本就无需登记（结构性限制仍客观存在，但不再是**缺陷**） |
| 4 | `§57` 的 `T-F3` 排除项 | ✅ 改写：从「待裁、只登记」改为「**已裁：不属授权面**」 |

⚠️ **无需改码**：现状实现（ON 条件两侧均不检查、不登记）**已符合**裁决。

### 58.3 🔴 一处边界需消歧（`D-24` 判据 3）——**我未擅自采信**

裁决词是「**仅输出才算**」。其**字面解读**（Model O）与**既有实现**存在张力，我必须标出：

| 解读 | 含义 | 对既有 7 处 `rejectField` 的后果 |
|---|---|---|
| **Model R**（**用户声明**即需授权） | 本裁决**只**排除「编译器机械推导、无人声明的 FK 列」 | `m.Field` · `m.Filter[].Field` · `m.Per` · `d.Field` · `q.DateField` · `r.Correlate` · `r.DateField` **全部正当** ⇒ `T-F4`/`T-F5` **无返工** |
| **Model O**（**仅输出**才需授权） | 凡不进结果集的字段都不需授权 | `m.Filter` · `m.Per` · `r.Correlate` · `r.DateField` · `q.DateField` **五处过严** ⇒ 需返工**收窄**并同步改 `grantsFor` |

**关键事实（🅒 亲读）**：`m.Filter[].Field`（**WHERE 条件字段，不是输出**）的授权检查由 **`922a4ce`**
「`feat(analytics): S7a-1 分析轨骨架 —— CapIR 语义快照 + 授权分拣`」（**本批之前**）引入。
即：**「非输出字段也要过授权」在本仓是原始设计**，而非本批引入的偏差。

⇒ **lead 判断 Model R 更可能为你的本意**（你的提问语境只涉及 ON 条件的机械列；且 Model O 会让原始设计自带缺陷），
但**未采信**。⇒ **在消歧结论落地前，⛔ 不得据此收窄任何既有检查**（`D-24` 判据 3 已写为硬约束）。

### 58.4 `T-F3` 首次派发失败的性质判定：通道故障，非任务失败

| 判据（文件系统事实，⛔ 非自述） | 实测 |
|---|---|
| 运行时长 | **3m57s**（极短） |
| 报告是否产出 | ⛔ **无**（`reports/` 下最新仍是 `R41`） |
| 源码/语料/golden 改动 | ⛔ **零**（`git status --short` 仅 `?? .workbuddy/skills/scc-lowcost-regress.zip`） |
| 近 15 分钟内被改文件 | ⛔ **零** |
| 报错 | `400 connect ECONNREFUSED …/workbuddy-pac-25490-….sock`（框架层 IPC） |

⇒ **判定：执行通道故障**（本会话第 **2** 次同类：`T-F4` 16m15s 断连于**收尾阶段**且成果已落盘；`T-F3` 断连于**取证阶段**、**零成果**）。
⇒ 与 `T-F4` 不同，本次**无可代提之物** ⇒ 唯一动作是**重派**（并已在任务书里带上 `D-24` 改写）。
⚠️ **已登记的环境观察**：本机 agent 通道在本会话内出现**间歇性 socket 断连**（2 次 / 约 1 小时）；若继续复现，需先排查通道而非归因于任务本身。

---

## §59 🔴 owner 裁决 `D-25`：授权口径 = **Model O（仅输出才需授权）** —— `T-F4`/`T-F5` 被回退（2026-10-13 23:5x）

### 59.1 裁决与 lead 的关键取证（**我的风险判断被自己推翻**）

**裁决**：`D-24` 的「仅输出才算」按 **Model O** 解释 —— **凡不进结果集的字段都不需授权**。

我原本在实现前怀疑 Model O 会打开**推断通道**（谓词字段不需授权 ⇒ 用 `m.Filter` 对敏感字段做二分即可提取其值），因此先在 `§58.3` 把它列为待消歧并**冻结**了在飞 agent 的授权面。**取证后该怀疑不成立**：

| # | 取证（🅐🅑🅒 混合） | 结论 |
|---|---|---|
| 1 | `Query`/`Require`/`Measure`（`types.go:104-128`）**无 param 字段**；`internal/analytics/` 全目录**零** `Param`/`Placeholder`/`bind` 命中（双手段复验） | ⛔ **无运行期参数设施** |
| 2 | 语料实证：`filter: [{ field: status, op: one_of, values: [done] }]`（`analysis.yaml:39`）、`window: { period: month }`（`:22/34/48`） | 谓词取值与窗口**均为编译期字面量** |
| 3 | ⇒ analytics 查询是**编译期声明**（`analysis.yaml` 预先声明后由 `scc` 编译），终端用户**无法拼装或参数化谓词** | 谓词**非 subject 面** ⇒ **不构成推断通道** |

⇒ **Model O 在当前 DSL 下自洽**：subject 唯一能观测的是**输出**（维度 + 量测）。反过来，Model R 的额外检查会造成**能力误拒**——一条只输出 `count`、但谓词落在 subject 不可读字段上的合法预声明查询会被拒绝，而 subject 从未见过该字段的值。
⚠️ **但 Model O 有一个明确的重开条件**（已写入 `D-25` 判据 1）：**若 DSL 引入运行期参数**（filter 取值 / 窗口边界由请求提供）⇒ 谓词即成为用户可控的推断通道 ⇒ **本裁决必须重开**。

### 59.2 精确的返工清单（**2 保留 / 5 移除**）

| 落点（`HEAD = 40266f8`） | 性质 | 处置 |
|---|---|---|
| `compile.go:386` `m.Field` | **输出**（量测值即输出） | ✅ **保留**检查 + 登记 |
| `compile.go:434` `d.Field` | **输出**（分组键进 SELECT） | ✅ **保留**检查 + 登记 |
| `compile.go:408` `m.Filter[].Field` | WHERE，非输出（出自 `922a4ce` **原始设计**） | 🔴 **移除**检查 + 移除登记 |
| `compile.go:398` `m.Per` | 内层 GROUP BY 键，非输出（`T-F4` `33bb955` 新增） | 🔴 **移除**（⇒ `T-F4` 回退） |
| `compile.go:353` `r.Correlate` | 谓词，非输出（`T-F5` `5f18399` 新增） | 🔴 **移除**（⇒ `T-F5` 回退） |
| `compile.go:370` `r.DateField` | 谓词，非输出（`T-F5` 新增） | 🔴 **移除** |
| `compile.go:324` `q.DateField` | 窗口锚点，非输出（`T-F5` 新增） | 🔴 **移除** |
| `grantsFor` 的 `consumed` | 「授权已施加」的可审计清单 | 🔴 只保留**输出字段**；⚠️ 其注释自称 `the auditable form of "authorization was applied"` ⇒ **须同步改写语义**，否则注释与行为不符 |
| `ON` 条件两侧的机械 FK 列 | 编译器推导列 | ✅ 已由 `D-24` 排除（本就不检查） |

⚠️ **关键风险：不得过执行**。`D-25` 判据 3 已写死 —— 返工后 `m.Field`/`d.Field` 的检查**必须仍能变红**（否则那是「都不检查」，不是 Model O）。

### 59.3 返工计划：`T-F6`（**必须串行在 `T-F3` 之后**）

⚠️ **不可并行**：`T-F3` 正在改 `internal/analytics/compile.go`（`MeasureIR` 加 `Duration` 字段）与 `compile_test.go`，而 `T-F6` 也要改这两个文件（移除检查、替换测试）⇒ **文件冲突**。
⇒ `T-F6` **排在 `T-F3` 收口入库之后**派发（届时须**重取 HEAD 行号**——§59.2 的行号取自 `40266f8`）。

`T-F6` 的必做实验（**照 `T-F4` 的受控对照范式**）：
1. **正向收益**：谓词落在不可读字段上的查询 ⇒ 返工后**必须编译通过**（Model O 的正向判据，须有单测钉住）。
2. **输出面仍受保护**：`m.Field`/`d.Field` 用 `customer` vs `secret_owner`（唯一差别 `Sensitive: true`）做对照 ⇒ **必须变红**。
3. **判别力**：把保留的守卫短路 ⇒ 实验 2 必须变红；还原后 sha256 复原。
4. **`T-F4`/`T-F5` 的测试处置**：其 8 条单测中有 5 条断言的行为**被本裁决取消** ⇒ ⛔ **不得直接删除以「让测试变绿」**，须**替换为断言新行为**并在报告中逐条说明（这是本项目反复强调的「替换为等价或更强的断言」）。
5. **验收**：`analytics.x6` 应**仍为 115**（见 §59.4 的四条证据）；其余五扩展逐数不变；`go test` ok20/FAIL0。

### 59.4 影响面实测（🅑）：**不改 conformance 计数**

| # | 证据 | 结论 |
|---|---|---|
| 1 | `expected/analytics.json` 中 `rejected_fields` **零命中** | 该语料下无任何 query 产生 rejection |
| 2 | 全 `conformance/` 中 `HiddenSensitive`/`visibility` **零命中** | **无**「敏感性拒绝」类负例会被翻红 |
| 3 | `analytics.ir.json` 由 `cmd/scc/analytics.go:171` 写出，**不在** conformance 的 `produced` map | 它不被比对 ⇒ `grantsFor` 变动不影响计数 |
| 4 | `presentation.x6` 的 `expect_write_rejected_fields` 消费于 `negativepatch.go:130` | **另一概念**（写路径投影），与 analytics 无关 |

⇒ **返工预期零计数变化**；这正是「闸门绿 ≠ 在管这件事」的又一实例：**语料从未覆盖敏感性拒绝**，所以无论检查在不在，计数都不动。

### 59.5 in-flight 处置：`T-F3` 的授权面已**冻结**

已向 `r43-tf3-duration` 发送指令修正：⛔ 不新增任何 `rejectField`/`grantsFor` 登记、⛔ 不改 `T-F4`/`T-F5` 既有检查与测试；✅ 其余（语言/IR/校验/词法/渲染/语料/六个实验/验收）**照常推进**，并在报告中加一节「授权面：按 lead 指令冻结」。
⇒ **不 halt 整个任务**（避免丢弃已完成的 `duration` lowering 工作），只冻结与本裁决冲突的那一面。

⚠️ **实测：冻结指令发出时它已加了 3 处**（`compile.go` 新增 3 处 `rejectField` + 3 处 `consumed[...]`）：
① `m.Duration.ToField`（`ent` 侧）② `from.Correlate`（`ent` 侧）③ `from.DateField`（`fromEnt` 侧，**host-correct**）。
⇒ 已追加指令：**保留这 3 处、不改不删**（`T-F6` 需要「改前」参照），⛔ **不要为它们新增断言会拒绝的测试**（`compile_test.go` 当前 **0 改动** ⇒ 尚未污染），收窄统留给 `T-F6`。

### 59.6 「是否进输出」的**精确操作化**（`D-25` 的落地口径）

「仅输出才算」需要一个可机械判定的判据，否则 `T-F6` 无法执行。lead 的操作化：

> 字段需授权 ⇔ **它的值经（可含聚合/变换）进入查询的输出**；
> 值仅用于**门控**（谓词 / 连接键 / 非投影的分组键）⇒ 不进输出 ⇒ 不需授权。

**判别线 = 值的去向是「变换」还是「门控」**：

| 字段 | 值的去向 | 口径 |
|---|---|---|
| `m.Field`（聚合字段） | 聚合值即输出 | ✅ 需授权 |
| `d.Field`（维度） | 分组键**且被投影** | ✅ 需授权 |
| `m.Duration.ToField` | 参与 `AVG(to − MIN(from.date))` | ✅ 需授权 |
| `from.DateField`（duration） | 经 `MIN()` 参与同一算术 | ✅ 需授权 |
| `m.Per` | 内层分组键，**未被投影** | 🔴 不需授权 |
| `m.Filter[].Field` · `r.Correlate` · `r.DateField` · `q.DateField` · `from.Correlate` | 仅门控 | 🔴 不需授权 |

⚠️ **该操作化使 §59.2 的「5 移除」变为「6 移除」**（新增 `duration.from.correlate`），而 `duration.to_field` / `from.date_field` 两处**保留** —— 即 `T-F3` 已加的 3 处中是 **2 保留 / 1 移除**。
⚠️ **此操作化未经 owner 单独确认**，由 lead 依 `D-25` 归纳得出。⇒ 它是 `T-F6` 的**执行口径**；若 owner 认为「进输出」应更宽（例如「凡参与查询者」）或更窄（例如「仅直接投影的列」），`T-F6` 的清单须相应调整（已登记为 `D-25` 待复核项）。

### 59.7 🔴 lead 自我更正：§59.1 的「无运行期参数设施」是**截断 grep 造成的假阴性**

我在 §59.1 写：「`internal/analytics/` 全目录**零** `Param`/`Placeholder`/`bind` 命中 ⇒ ⛔ 无运行期参数设施」。**这是错的**：

| 我漏掉的事实 | 锚点 |
|---|---|
| `type SQLParam struct { Name, Kind, Layout, Bound, … }` | `internal/analytics/sqlgen.go:129` |
| 取值参数发 `p%d` | `sqlgen.go:504` |
| 逐字注释：「A window is emitted as `WHERE <date col> >= :from AND <date col> < :to`」 | `sqlgen.go:30` |
| 产物携带 `params` 数组（`p0` 带 `value: "done"`；`from`/`to` 带 `bound`） | `expected/analytics.json:40/108-125` |

**成因**：那条命令以 `| head -8` 结尾，输出被 `sqlgen.go` 的后续命中**截断**，我**把截断读成了「零命中」**。
⇒ **新增纪律**：**凡以 `head`/`-m` 截断的检索，其输出不得作为否定性结论的依据**（须复核命中总数或去截断重跑）。⚠️ 且 `PROGRESS.md:2078` **早已登记**过 `SQLParam`/`:from`/`:to`，我未检索既有登记 —— 属既有纪律「没采到 ≠ 不存在」的同族违例。

**对 `D-25` 的实质影响（不是措辞问题）**：

| 层次 | 事实 |
|---|---|
| DSL | ✅ **无参数**（`Query`/`Require`/`Measure` 无 param 字段）—— 这一半我说对了 |
| 编译产物 | ⚠️ **有运行期参数**，由**执行器（宿主应用）绑定**（`SQLParam.Kind` 逐字：「It tells the executor how to bind」） |
| 取值参数 | ✅ **携带声明值**：`{"name":"p0","kind":"text","value":"done"}`（源自 `analysis.yaml` 的 `values: [done]`） |
| 窗口参数 | `from`/`to` **不带值**，只有 `bound`（anchor/offset）⇒ 由执行器物化 |

⇒ **`D-25` 的安全论证须从「无参数机制」改写为「谓词取值在编译期声明、随 artifact 交付」**。
⚠️ 该论证**以执行器绑定声明值为前提**；若宿主改为绑定**请求提供的**值，推断通道即成立——而该绑定点**在本仓之外**（`PROGRESS.md:2078` 已登记「运行时谁算 `from`/`to` 在本仓是空白」，`:pN` 属同族）。
⇒ **`D-25` 判据 1 的重开条件须改写**：判据观测点从「**DSL 是否加 params**」改为「**宿主绑定契约是否允许请求提供 filter 取值**」。

---

## §60 ✅ `T-F3`(`duration`) 收口 —— 🟢 独立复核通过；修正 1 处**错误注释**；登记 4 项缺口

### 60.1 提交

| 提交 | 内容 |
|---|---|
| `2c2e398` | `feat(analytics)`: `duration` lowering 五层（**18 files, +804/−12**） |
| `a18b11e` | `docs(reports)`: `R42` 报告（277 行） |

⚠️ **提交信息笔误（登记而非 amend）**：`2c2e398` 里把语料名写成 `duration_decision_days_DML`，实为 `duration_decision_days`。因禁用 `--amend`，仅在此登记（以 `git show --stat` 的文件名为准）。

### 60.2 lead 独立复核（⛔ 未采信自述）

| 复核项 | 我的实测 | 判定 |
|---|---|---|
| 计数 | `analytics.x6` **T0 117 / exit 0**（我自建二进制） | ✅ |
| 单测 | `go test -count=1 ./...` = **ok 20 / FAIL 0** | ✅ |
| 五扩展防回归 | presentation **77** · wire **51** · reporting **79** · service **67** · 裸跑 **50** | ✅ 逐数不变 |
| 🔴 **我自设计的注入实验**（与它的 `INNER→LEFT` **不同点**） | `MIN(first_on)` → **`MAX(first_on)`**（仍合法、语义不同）⇒ `EXIT=1`，`CONF-001` 精确指出 `duration_decision_days.{mysql,sqlite}.sql:6`；还原 sha256 `23c55f1c…` 复原、复绿 | ✅ 证明 golden 钉住 **MIN 语义** |
| golden 形态 | 逐字与 sc-mini 权威同构：`INNER JOIN (SELECT customer_id, MIN(visited_on) AS first_on FROM visits GROUP BY customer_id) AS dur0 ON dur0.customer_id = deals.customer_id` + 外层 `COALESCE(AVG(CAST((julianday(a)-julianday(b)) AS INTEGER)),0)`（sqlite）/ `COALESCE(AVG(DATEDIFF(a,b)),0)`（mysql） | ✅ |
| `codes.go` | `PRES-066`/`PRES-068` `StatusReserved → StatusActive` | ✅ |
| e2e pin | 仅 `!= 8` → `!= 9`；无 `t.Skip` / 无 `>=` / 无删断言 | ✅ |
| 授权面冻结 | 3 处新增保留、`compile_test.go` **0 改动**；未删 `T-F4`/`T-F5` 既有检查 | ✅ |
| `KERN-011` | `codes.go:60` Error/Active，互反对要求真实存在 | ✅ |

### 60.3 🔴 修正一处**已提交文件内的错误注释**（lead 直接改；注释不影响产物）

`T-F3` 自己的两处注释**互相矛盾**：

| 位置 | 原话 |
|---|---|
| `analysis.yaml` 新语料注释 | 「a LEFT JOIN would keep those deals as a NULL span **and still average to a different number**, which is exactly what this golden catches」 |
| `gen_results.py` 的 `SEED_DEALS` 注释 | 「**Each deal below belongs to a customer that HAS a visit, so every deal matches**」 |

**lead 受控实验裁决**（🅐；复用 `gen_results.py` 自己的 schema/seed/绑定，唯一变量 = join 关键字）：

| 场景 | INNER | LEFT | 判定 |
|---|---|---|---|
| **A) 当前 seed** | `18.3333…` | `18.3333…` | **数值相同** ⇒ `analysis.yaml` 注释**错**（它的 `R42` §8-2 是对的，注释与报告不一致） |
| B) + 一笔无拜访客户的商机（**无维度**） | `18.3333…` | `18.3333…` | 仍相同（外层 `AVG` 跳过 LEFT 引入的 NULL span） |
| **C) 带维度** + 同一笔无匹配商机 | **3 组** `{1,2,3}` | **4 组** `{1,2,3,4}`，多出 `c=4, d=0` | **唯一可数值分辨的形态** |

⇒ 已把 `analysis.yaml` 的注释改写为事实：**判别面在「形态」不在「数值」**；本 golden 钉住的是 `INNER JOIN` **关键字本身**；并附上上述实测结论。改后复跑 === **117 不变**、五扩展逐数不变。

### 60.4 四项缺口登记（⛔ 均未处置）

1. **数值层判别性未达成**：`validateMeasureDuration` **不禁止 `dimensions`**（已亲读 `validate.go:490-520`）⇒ 场景 C 那种「带维度 + 某分组所有行缺相关行」的形态**可构造**；本批未做。⇒ §57 任务书「必须给出能区分该语义的判别性语料」**在数值层未满足**（`T-F3` 的校正是对的：`duration` 仅允许 `avg|median`，二者都跳过 NULL）。
2. **`median` duration 无语料覆盖**（仅有单测 `TestDurationMedianIsLoweredThroughTheWholeQueryForm`）⇒ 与 §46.7「`per`+`filter` 有单测无语料」同族。
3. 🔴 **值层验证靠手工脚本**：`results.json` 是 `gen_results.py` **离线**产出后提交的 fixture（`agui_e2e_test.go:71-76` 逐字「committed rather than executed at test time so the gate is deterministic and free of a python3/sqlite3 dependency」）⇒ `duration` 的数值（`55/3 = 18.3333…`）**不在任何闸门里**。⇒ 「**文本 golden 通过 ≠ 产物可执行**」同一族（既有纪律）。
4. **`duration` + 兄弟 measure 的 fail-closed 无诊断码**（照 `T-F2` 的 `per` 先例：返回裸 `error`）⇒ 用户拿不到可断言的诊断。

### 60.5 结论与下一步

- `duration` 已落地并验收；`T-F` 四项现况：`link_days` ✅ · `per` ✅ · `duration` ✅ · **`compare` ⏳ 待裁**（形态未定）。
- **下一步 = `T-F6`**（`D-25` 的授权面收窄，口径见 §59.2 + §59.6）。
- ⚠️ 环境：`actions.x6` 仍未执行（本机 T1 容器层 137，已知问题）。

---

## §61 ✅ `T-F6` 收口 —— 🟢 已提交（`6afed54`）；🔴 一处反转经 **owner 裁定 A**，附两条登记

**本批内容**：`T-F6` = `D-25`（Model O：仅输出才需授权）的授权面收窄。6 处移除 / 4 处保留；`grantsFor` 的 `consumed` 收窄为「仅输出字段」+ 3 处注释防 drift；**12 条**断言「旧→新」替换（⛔ 无删除、⛔ 无放宽）；E1–E4 四实验（E3 = 短路保留守卫的 sha256 还原对照；E4 = fail-open 反证）。

### 61.1 提交与验收（本机实测，⛔ 未采信 agent 自述）

| 项 | 数值 | 口径 |
|---|---|---|
| `analytics.x6`（`--level all`） | **117**（`EXIT=0`） | 单跑 `--extension analytics.x6` |
| 裸跑 `conformance --level all` | **50** | 无 `--extension` |
| `presentation` / `wire` / `reporting` / `service` | **77 / 51 / 79 / 67** | 单跑，逐数不变 |
| `go test -count=1 ./...` | **ok 20 / FAIL 0** | 全仓聚合、无 `-run` |
| `compile.go` 剩余 `rejectField` 调用 | **4**（`:413` `m.Field` / `:446` `d.Field` / `:647` `m.Duration.ToField` / `:660` `duration.from.DateField`） | 亲读 |
| `actions.x6` | **未执行** | T1 容器层 137/SIGKILL，环境问题 ⇒ ⛔ 不报为通过 |

- ✅ **`D-25` 判据 3（防过执行）满足**：4 处保留全在**输出面**；E2/E3 用受控对照（`customer` vs 敏感孪生 `secret_owner`）证明 `m.Field`/`d.Field` 的检查**仍能变红**。
- ✅ 计数逐数不变**符合预期**：`analytics.json` 的 `rejected_fields` 在该语料下为空；`grants` 只进 `analytics.ir.json`（`cmd/scc/analytics.go` 写出，**不在** conformance 的 `produced` map）。
- 提交内容：6 文件（`compile.go` / `compile_test.go` / `pipeline_test.go` / `sqlgen_test.go` / `reports/R43-TF6-authz-narrow.md` / `DECISION-JOURNAL.md`），`753 insertions(+), 291 deletions(-)`；`git show --stat` 核对文件名与暂存清单**逐条一致**。

### 61.2 🔴 六站点溯源 —— 把「一批反转」收窄成「单点问题」（本轮唯一的新增事实）

补做 `git log -S` 逐点溯源后（**此前未算这张表**）：

| # | 改前锚点 `19f470c` | 授权点 | 性质 | 引入提交 | `D-24` 字面「关联条件」覆盖 |
|---|---|---|---|---|---|
| 1 | `compile.go:361` | `q.DateField` 查询窗口锚点 | 谓词（对**常量**） | `5f18399` **T-F5** | ✗ |
| 2 | `:390` | `r.Correlate` | **join key** | `5f18399` T-F5 | ✅ |
| 3 | `:407` | `r.DateField` require 锚点 | 谓词（对**常量**） | `5f18399` T-F5 | ✗ |
| 4 | `:435` | `m.Per` | **join key** | `33bb955` **T-F4** | ✅ |
| 5 | `:444` | `m.Filter[].Field` | 谓词（**值测试**） | `922a4ce` **原始 S7a-1** | ✗ |
| 6 | `:675` | `from.Correlate` | **join key** | `2c2e398` **T-F3** | ✅ |

⇒ **6 处中 5 处是 lead 自己 `T-F3`/`T-F4`/`T-F5` 的过宽新增**（其中 3 处 join key 本就与 `D-24` 冲突 ⇒ `T-F6` 撤得对）；**唯一触及原始设计的只有 #5**，也正是唯一带**前置泄露论据**的站点。⇒ 问题从「一批反转」收窄为「单点」。

### 61.3 owner 裁定 A + 两条登记

**摆在桌上的选项**：A 按 `D-25` 现状提交 + 补两条登记（lead 推荐）／ B 只恢复 `m.Filter[].Field`（+ 恢复原测试）／ C 把 `D-24` 字面贯彻到底（仅 3 处 join key 豁免，3 处谓词站点全恢复）。
**owner 裁定**：**A —— 按现状提交 + 补两条登记**。

**登记 ①（就地留痕）**：被替换的 `TestSensitiveFieldInFilterIsRefused`（`922a4ce:compile_test.go:31-60`）逐字记载的泄露论据 ——

> 「…it only appears inside a scope filter, **which is exactly the shape a leak takes: the returned count looks innocuous while having counted rows selected by a secret nobody may see.**」

已**逐字**保留在替换后的 `TestSensitiveFieldInFilterNowCompiles` 注释内。依据：T-F6 的替换注释只**引用了它的名字**；🅑 实测全工作区 `grep -rn 'innocuous\|selected by a secret'` **零命中** ⇒ 若不保留，该论据在提交后**仅存于 git 历史，从可达面消失**（= §2 纪律 8「证明缺口存在的证据不可被静默丢弃」同族）。

**登记 ②（`D-25` 新增「重开条件 1b」= 重开条件 2）**：观测点 = **`analysis.yaml` 的书写者身份**。
- 判据 1 的论证是「**绑定方**不使用 artifact 里的声明值 ⇒ 终端用户**不可控谓词**」；但**作者 = subject** 时，subject 无需拼装运行期参数 —— 他**自己写 spec**，用 `filter: [{field: <secret>, op: is_not_empty}]` 包一层 `count` 读计数即可做值测试。⇒ 被抗辩的**不是**绑定契约，而是判据 1 的**隐含前提**「谓词是设计期属性、非 subject 面」本身。
- **本仓不可判定**：编译是**逐 subject** 的（`compileFor(spec, subject)`；`analysis.yaml` **无 author 字段**）⇒ 作者身份与判据 1 的宿主绑定契约**同族，均不在本仓**。
- ⇒ 本条登记为「**未被反驳**」（而非「已反驳」）。
- **重开时的落地清单（三处）**：① `compile.go` 恢复 `m.Filter[].Field` 的 `rejectField`；② `grantsFor` 的 `consumed` 重新纳入 filter 字段；③ 恢复 `TestSensitiveFieldInFilterIsRefused` **与** `TestWriteOnlyFieldInFilterIsRefused`（两条**同批**被替换；`write_only` 属**类型级事实**，与 subject 授权无关）。

### 61.4 lead 措辞自纠（记录以备复盘）

compaction 前 lead 的定性是「`T-F6` 反转了本仓一条逐字记载的泄露防护」（隐含越界）。**该措辞过重，须自纠**：`DECISION-JOURNAL.md:873` 显示 owner 裁决 `Model O` 时 `m.Filter[].Field` 站点是**具名列出**的、且**出处已标**（「其中 `filter` 一处出自原始设计 `922a4ce`」）⇒ 该移除**在裁决范围之内**。
**真正不在桌上的只有一项**：该站点的**前置泄露论据**（原测试的注释正文）。⇒ 这才是应向 owner 补报的事项；措辞不得替 owner 追加其未裁决的严重性。

### 61.5 残留与下一步

- **残留（⛔ 非本批，未动）**：`internal/conformance/targetlayer.go`（`+30`，新增 `isSIGKILL`／容器 137 的 OOM 归因提示）—— **本批未产生该改动**，出现于两次 `git status` 之间 ⇒ 判为**兄弟会话在途写入**，按 §5「认不出来源的改动先定性再动」**留给对方**；`.workbuddy/skills/scc-lowcost-regress.zip`（`??`，skill 安装残留候选）。
- **下一步（候选，按价值序）**：① `T-F` 第 4 项 `compare`（形态未定，待裁）② `T-F6` 登记的三项不确定性中**「无纯授权失败触发器」**（fixture 表达能力缺口 ⇒ 现靠 `count_distinct`+string 混合失败间接钉住）③ §60.4 四项缺口 ④ `targets.x6` 重测 ⑤ Target 通用性审计 42 处违例（`D-22` 已排期）。

---

## §62 📌 owner 改向：下一批优先 **S3d 切换本体** + `R44` 派发记录（2026-10-14 00:4x）

### 62.1 owner 本轮的两次输入

1. **下批优先项裁定 = 「S3d 切换本体」**（此前 §61.5 列的价值序①②③④⑤ 全部让位）。
2. `compare` 的两问**未选**，owner 要求先给出「两者差异」的说明 ⇒ 记为本轮待澄清，⛔ **本轮不派 `T-F7`**。

⚠️ **lead 依裁定做的两项推断（明示，便于 veto）**：

| # | 推断 | 依据 | 若 owner 不同意 |
|---|---|---|---|
| A | S3d 的硬门是 `S3d-prebatch.md §6.2-1` 的 **4 项有效 v2 回归**（RB-02/SR-01/SR-02/RC-02）⇒ 「削门」比「审阅门」更能推进 S3d | README 切换规则逐字「S3d **只要求 v1 既有能力等价**」⇒ 修复才是合规路径，接受缺口需 owner 显式豁免 | 撤回 `R44-2`，改为只出「豁免代价表」 |
| B | `R44-2`（SR-01/SR-02）**不需要新决策**：报告已定性为「**契约声明了、模板没实现**」（`data.projection.yaml:27-33` 声明 `filter/sort/sort_dir`，`list.php.jet:1-13` 只渲染单字段 `search` + 硬编码 `orderByDesc('id')`）⇒ 属**补齐已声明契约**，非新增能力 | `S3d-prebatch.md §6.2-1` 的 🔴 更正段逐字 | 撤回 `R44-2` |

⚠️ **时序约束（写死，防路径漂移）**：S3d 切换本体含「`target.v2.yaml` 落回 `target.yaml`、`templates/*.v2` 改名」⇒ **一旦执行切换，analytics 轨的全部词汇表锚点路径失效**。⇒ `R44-3`（analytics 语料，触及 `templates/laravel.v2/target.v2.yaml` 的消费面）**必须排在 S3d 改名动作之前**。

### 62.2 派发记录（3 批并行，域构成划分，⛔ 无交集）

| 批 | 代号 | 性质 | **唯一可改域** | ⛔ 禁改域 | 停止条件 |
|---|---|---|---|---|---|
| `R44-1` | `r44-s3d-gate` | **只读** + 1 报告 | `reports/R44-s3d-gate-dossier.md`（新建） | 全仓其余（⛔ 含 `internal/conformance/targetlayer.go`） | 无需改动代码即达交付 |
| `R44-2` | `r44-sr-list` | 实现 | `templates/laravel.v2/**`、`internal/render/v2/**`、`internal/lower/**`（仅当取证指向） | `conformance/**`（除 `extensions/targets.x6/**` 的既有条目）、`internal/analytics/**`、`internal/bir/**`、`acceptance` spec 断言本身 | 修复需跨出上述域 ⇒ 只出取证+方案并停下；容器 137 ⇒ 记环境问题并停（⛔ 重试 ≤2 次） |
| `R44-3` | `r44-analytics-corpus` | 实现 | `conformance/extensions/analytics.x6/**`、`scripts/gen_results.py`、`examples/**`（仅当必须） | `internal/**`、`templates/**`、`conformance/extensions/{actions,presentation,reporting,service,wire}.x6/**` | 产出该语料需改 `internal/analytics` 生产代码 ⇒ 停下报告 |

**三项必做实验的强制要求**（照本仓范式）：
1. `R44-2`：v1 侧同场景为参照（`baselines/**`）必须**实跑**给出对照，⛔ 不得只引旧报告数字。
2. `R44-3`：新 golden **塞垃圾必须变红**（还原后 sha256 复原）。
3. `R44-1`：对 `S3d-prebatch.md` 的**每条前置必须落回仓库事实复核并附复核提交**（§2 纪律 13：二手文档的前置条件有保质期）。

**统一的 agent 纪律包**（随 prompt 下发）：⛔ 不 `git add`/`git commit`/`--amend`（改动留工作区，lead 代提、路径限定）；工具用 Grep 工具或 `/usr/bin/grep`（⛔ 裸 `grep` 是 toybox shim，静默假阴性）；⛔ `head`/`-m` 截断输出不得作否定性结论；行号须 `git show HEAD:<file> | grep -n` 核验并标版本锚点；回归走 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`（`build` 一次 / `test <pkg>` / `conformance <ext>`，日志在 `/tmp/scc-regress/`）；⛔ 不改断言让测试变绿（替换而非删除）。

**开工锚点**：`HEAD = e4fc36c`。工作区在途：`internal/conformance/targetlayer.go`（`M`，**兄弟会话写入，本批三批均不得触碰**）。

---

## §63 ✅ `R44` 三批收口 —— lead 独立复核（2026-10-14 01:0x）。**S3d 的「v1 能力缺口」阻断已消解**；两条语料落地 + 语义突变实证

### 63.1 三批结果一览

| 批 | 交付 | 结论 |
|---|---|---|
| `R44-1` `r44-s3d-gate` | `reports/R44-s3d-gate-dossier.md`（372 行，只读） | S3d 的 4 个裁决点**3 项已过期、1 项按设计不阻断** ⇒ **真正的闸门已不是「v1 能力缺口」** |
| `R44-2` `r44-sr-list` | `reports/R44-sr-list-filtersort.md`（**零代码改动**） | `SR-01`/`SR-02` 在 HEAD **已经通过** ⇒ 任务书定性「模板没实现」**过期** |
| `R44-3` `r44-analytics-corpus` | `reports/R44-analytics-corpus.md` + **2 条新语料** | `analytics.x6` **117 → 121**；§60.4-1 **形态层判别性达成**；§60.4-2 覆盖达成 |

### 63.2 🔴 本批最大发现：`S3d-prebatch.md §6.2-1` 的「4 项有效 v2 回归」**全部已闭合**

`S3d-prebatch.md`（as-of `2026-10-09`）把那 4 项列为 S3d 的阻断门。本轮**两条独立来源**（`R44-1` 只读溯源 + `R44-2` 实跑）一致指向同一结论，且 lead 用 `git log -1` **逐条复核了提交**：

| 回归 | 修复提交（lead 实测） | 日期 |
|---|---|---|
| `SR-01`（search 未生效） | `1edcf9c` `fix(s3b): laravel.v2 list 端点补齐白名单 filter/sort/多字段搜索` | 2026-10-10 |
| `SR-02`（filter/sort 未生效） | 同上；并由 `8c49c72` 同批附带**收敛 `keywords`→`search`**（提交正文「同批附带 2」逐字，`list.php.jet` 4+/4−） | 2026-10-10 |
| `RB-02`（403→422） | `b18c741` `fix(rfc-0020): ownership 身份半边归 ring 1，越权访问返回 403（方案 A）` | 2026-10-11 |
| `RC-02`（`received_cents` NULL） | `92fce5c` `feat(rfc-0021): 声明式累计 effect，RC-02 转绿` | 2026-10-11 |

**lead 自己的一手复核**（⛔ 未采信 agent 自述）：`git show HEAD:templates/laravel.v2/overlays/methods/list.php.jet` = **65 行**，`:11` 读契约键 `search`、`:29` 白名单 filter、`:45` 白名单 sort ⇒ §6.2-1 逐字「**零 filter、零 sort**」**与 HEAD 事实相反**。
⇒ **该任务书定性属「二手文档前置条件过期」的第 3 例**（前两例：§2 纪律 13 的 `PRES-066/068`、`compare` 平移）。⚠️ **`R44-2` 的容器实跑数字 lead 未复跑**（成本/环境）；改以**仓库内 committed evidence** 为准：`reports/evidence/v2-led-erp-m1.sr-fix.spec-report.json` = M1 **9/10（仅 RB-02 失败）**、`v1-led-erp-m1.spec-report.json` = **9/10（仅 RB-03 失败）** ⇒ **SR-01/SR-02 两轨皆 pass**（`sr-fix` 证据 `2026-10-11T02:18:49Z` 早于提交 `03:35:50Z` ⇒ 系修复后未提交时的实测）。

### 63.3 `R44-2` 的裁定：**接受**（零改动是对的）

- 任务书让我修 SR-01/SR-02 —— **实测无需修**。`R44-2` 的**反向实验**（在 `/tmp` 的模板副本内把 `list.php.jet` 回退到 `1edcf9c^`）给出 M1 **10/10 → 8/10（SR-01/SR-02 复红）→ 10/10** ⇒ 现有实现的**判别力成立**，`load-bearing` 事实被证明。
- ⛔ **`R44-2` 未擅改任何断言**、未碰 `acceptance` spec（这是本项目最忌讳的）。`git status --porcelain -- templates/laravel.v2 internal/render/v2 internal/lower` = **空**（lead 实测）。
- ⚠️ 一处**表述瑕疵**（不影响结论）：把 `8c49c72` 的短主题当作该收敛的证据。lead 复读提交**正文**后确认「同批附带 2」逐字记载了 `keywords`/`search` 收敛 ⇒ 该归属**实质成立**，仅短主题有误导性。

### 63.4 🔴 `R44-3` 的**域例外**裁定：**接受**（附三条理由 + 一条未闭合）

`R44-3` **超出任务书字面可改域**，改了 `internal/conformance/**` 4 处。lead 逐项复核后**接受**：

| # | 理由（lead 实测） |
|---|---|
| 1 | **任务书路径是我写错的**：`scripts/gen_results.py` **不存在**（`ls` 实测）；值层生成器实际在 `internal/conformance/testdata/agui-e2e/gen_results.py`。⇒ 域例外源于 lead 的任务书缺陷，非 agent 越权 |
| 2 | **§60.4-1 在定义上不可交付**：它要求的「某分组所有行都缺相关行」这一**数据**只存在于 `agui-e2e` 的 seed ⇒ 不碰该 seed 就无法交付。agent 未借此扩大实现范围 |
| 3 | **计数钉 `9 → 11` 是等值更新**（+2 条 query），与 `T-F3` 先例（`!= 8` → `!= 9`）同族；⛔ 非「改断言让测试变绿」 |

⚠️ **未闭合项（须写入登记，⛔ 不得视作已解决）**：**§60.4-3「值层验证靠手工脚本」未被本批关闭**。本轮我在 lead 侧自建 sqlite3 复现了值层（见 63.5），但那是**手工**动作 ⇒ **值层仍不在自动闸门内**。「判别性达成」目前依赖**两条证据合用**（golden 文本突变 **+** 值层直跑），任一单独不足以支撑。

### 63.5 lead 的独立验收（⛔ 未采信 agent 自述；全部本机实测）

| 复核项 | 我的实测 | 判定 |
|---|---|---|
| `analytics.x6`（单跑 `--extension`、`--level all`、测于 `e4fc36c`+工作区） | **121**（`117 → 121`，`+4` = 2 query × 2 dialect） | ✅ |
| 其余扩展 + 裸跑（同口径） | `presentation` **77** · `wire` **51** · `reporting` **79** · `service` **67** · 裸跑 **50** | ✅ 逐数不变 |
| `go test`（`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test`） | `./internal/conformance` **PASS** · `./internal/analytics` **PASS** | ✅ |
| 🔴 **lead 自设计的语义突变**（**与 agent 的 `INNER→LEFT` 不同变量**：`MIN(visited_on)` → **`MAX(visited_on)`**，SQL 仍合法） | `EXIT=1`，`CONF-001` 精确指 `sql/duration_by_stage.sqlite.sql:7`（golden MAX / generated MIN）；还原后 sha256 `aef1d8b5…` 复原、复绿 | ✅ golden 钉住 **MIN 语义** |
| 🔴 **lead 自建 sqlite3 复现值层**（不依赖 agent 的脚本） | 同一 seed 直跑两版：**INNER = 1 组** `won 18.3333…`；**LEFT = 2 组** `open 0` + `won 18.3333…` | ✅ **§60.3 场景 C 首次落地成语料**（判别面确在**形态**：分组数 1 vs 2） |
| `median` 语料的值 | `median_decision_days` = **15.0**；span 集合 `{15,9,31}` 排序取中 = 15（我手算一致） | ✅ |
| `internal/conformance/targetlayer.go` | `git diff` 仅 `isSIGKILL` / OOM 归因提示（**兄弟会话**），本批三批**均未触碰** | ✅ |
| `internal/conformance/agui_e2e_test.go` | 仅 `!= 9` → `!= 11` 一处，**无删除/无放宽/无 `t.Skip`** | ✅ |

### 63.6 两条更正的路径事实（lead 的 prompt 有误，agent 纠正正确）

| 我 prompt 里写的 | 实际 | 性质 |
|---|---|---|
| `internal/analytics/analytics_artifacts.go` | `internal/conformance/analytics_artifacts.go` | ⚠️ lead 笔误；`artifactTargetName = "laravel"` 是 **ID 非目录名** |
| 「删 `internal/lower` 的 v1 部分」 | `internal/lower` 是 **v2 包**；v1 lowering 在 `internal/pass/lower.go` | 🔴 lead 定性错；R44-1 已更正 |

### 63.7 残留与下一步

- **残留（⛔ 本批未动）**：`internal/conformance/targetlayer.go`（兄弟会话在途）、`.workbuddy/skills/scc-lowcost-regress.zip`（skill 安装残留候选）。
- **`D-25` 待复核项**（§59.6 操作化未经 owner 单独确认）仍挂着。
- **下一步（按 owner 本轮裁定的优先项）**：**S3d 切换本体**。⚠️ 但 `R44-1` 自述的存疑项必须先处置，**头号风险**：`internal/presentation` / `internal/projection` 对 v1 `internal/tir` 的**依赖是否为 v1 专属**（未验证）—— 若为是，删 v1 会波及 S3c 已交付能力。另：`R44-1` 的「42 处违例中 ≈26 条仍需修」是**算术推论**，⛔ 未逐条打标。
- **`T-F7`（`compare`）**：owner 要求先给两选项差异说明，**本轮未派**（见 §62.1-2）。

---

## §64 ⏳ 第 45 轮（`R45`）派发记录 —— owner「依照你的建议，继续推进」⇒ 三批并行

**开工锚点**：`HEAD = 443c493`。工作区在途：`internal/conformance/targetlayer.go`（`M`，**兄弟会话写入，本批三批均不得触碰**）。

### 64.1 本轮依据（owner 批复的三条 lead 建议）

| # | 建议 | owner 批复 | 落地 |
|---|---|---|---|
| 1 | `compare` 两问均取「B」：① 只发孪生（`generated`+`compare_of`，零 schema 扩张）② 平移落孪生的 `WindowIR.Offset` | ✅「依照你的建议继续推进」 | **`D-26`**（已入 `DECISION-JOURNAL.md`）⇒ 批 `r45-tf7-compare` = `T-F7` |
| 2 | `S3d` 头号存疑项**必须先处置**：`internal/presentation`/`internal/projection` 对 v1 `internal/tir` 的依赖是否 v1 专属 | ✅（隐含） | 批 `r45-tir-dep`（**只读**） |
| 3 | 未闭合项 `§60.4-3`「值层验证靠手工脚本」 | ✅（隐含） | 批 `r45-value-gate` |

⚠️ **`§60.4-4`（`duration` + 兄弟 measure 的 fail-closed 无诊断码）本轮仍不派** —— 其域（`internal/analytics` + `internal/diagnostic`）与 `T-F7` **重叠**，本轮为保「三批禁改域构成严格划分」而让位。

### 64.2 三批任务书摘要与域划分（必须构成**划分**：⛔ 无交集、⛔ 无无人认领空档）

| 批 | 目标 | 唯一可改域 | ⛔ 禁改 |
|---|---|---|---|
| `r45-tir-dep`（只读） | 判定 `internal/tir` 的**类型二分**（v1 专属 / v2 共享）与 `presentation` 调用链归属；给 v1 可删面精确清单与最小搬迁方案 | 新建 `reports/R45-tir-scope.md` | 一切其它文件 |
| `r45-tf7-compare`（实现） | `compare` 落地 lowering（`D-26` 形态）+ 语料 + 单测 | `internal/analytics/**`、`cmd/scc/**`、`conformance/extensions/analytics.x6/**`、新建 `reports/R45-tf7-compare.md` | `internal/conformance/**`、`cmd/agui-emit/**`、`templates/**`、`schemas/**`、其它扩展、既有报告正文 |
| `r45-value-gate`（实现） | `§60.4-3`：值层从**手工**变**自动闸门**（须对「SQL 语义被改」变红） | `internal/conformance/**`（**排除** `targetlayer.go`）、`scripts/**`、新建 `reports/R45-value-gate.md` | `internal/analytics/**`、`cmd/**`、`conformance/extensions/**`（**B 批并发域**）、既有报告正文 |

### 64.3 lead 派发前自核的既有事实（🅒 亲读，`HEAD=443c493`；agent 仍须自行复核）

- `internal/tir/` **只有 `types.go` 一个文件**，但其中含 `Page:320`/`PageCol:337`/`PageBlock:350`/`PageField:358`/`API:390`/`Menu:312`/`FrontendIR:16` ⇒ **「tir=v1 后端 IR」的定性可疑**（dossier 的 D3 结论须重验）。
- `internal/presentation/spec.go:341` = `func Project(frontend *tir.FrontendIR, spec *Spec)`；唯一生产调用点 `internal/compile/compile.go:639`。
- `internal/projection/**` 中 `grep 'tir\.'` **零命中** ⇒ `R44-s3d-gate-dossier.md:137`「`internal/projection/psdriven.go` 引 `internal/tir`」**至少前半句须证伪或证实**。
- `internal/analytics/types.go:219-222` `Compare{Kind}` · `compile.go:205-208` `CompareIR{Kind}` · `compile.go:382-384` 装配 · `validate.go:633-688` 校验（含 `:680-686` 预留孪生 id `q.ID+"_prev"`）· `window.go:92-95`+`:103-115` 平移设施 · `sqlgen_test.go:687-711` 当前**拒绝** compare · `cmd/agui-emit/analytics.schema.json:64-72` **已有** `generated`/`compare_of`。
- `go.mod` **无 sqlite 驱动**（仅 jet/cel-go/genproto/yaml）⇒ 值层闸门的实现路径受限；`/usr/bin/sqlite3` **存在**。

### 64.4 三批共同的停止条件（防无效循环）

- 只读批 ≤ 35 工具调用、实现批 ≤ 50；接近上限时**先落报告**（含已确证 + 未完成清单）再结束。
- 凡「必须跨出唯一可改域」⇒ **停下**，只交「取证 + 最小方案 + 影响面」。
- 检索一律 Grep 工具 / `/usr/bin/grep`（⛔ 裸 `grep` 是 toybox shim，假阴性）；⛔ 截断输出不得作否定性结论依据；否定性结论须两种独立手段 + 报命中总数。
- ⛔ 不 `git add`/`git commit`/`--amend`；⛔ 不得删除或放宽既有断言；⛔ 不得改 golden 迁就产物。

---

## §65 ✅ 第 45–46 轮收口（`R45` 三批 + `R46` 收口批）

**开工锚点** `HEAD = 443c493` → **收工**同。本批**四批**（三批并行 + 一批串行收口）。

### 65.1 四批结果与 lead 独立复核（⛔ 未采信 agent 自述）

| 批 | agent 自述 | 我的独立复核 |
|---|---|---|
| `r45-tir-dep`（只读） | **头号风险销项**：`internal/projection` 不依赖 v1 `tir`（`R44:137` 该半句为错）；`internal/tir` **整体可删**（33 类型全属 v1、28 importer 无一属 v2） | ✅ **成立**，且我做出一处**更精确的补正**（见 65.2-3）。A 批数字逐条复核一致：`tir/types.go` **397** 行 · `render/pipeline` **22** 文件/**3545** 行 · `pass/lower.go` **769** 行 · `internal/pass/` 26 文件 |
| `r45-tf7-compare`（实现） | `analytics.x6` **121 → 133**；孪生在 **compile 层**派生；E1 平移突变变红 | ✅ 计数我自算 **133**；其余 `77/51/79/67/50` 逐数不变，`EXIT=0`；D-26 两条的产物级实证见 65.3 |
| `r45-value-gate`（实现） | 新增 `value_gate_test.go`；方案 (a)（`sqlite3` CLI）；E1/E2/E2b/E3 达成 | ✅ 三测试全 PASS；我另做两项自设计实验（65.2-1/-2） |
| `r46-agui-corpus`（收口） | 修跨批缺口 ⇒ `internal/conformance` 全绿；既有 11 条 fixture 值**逐字节未变** | ✅ 我实测 `PASS ./internal/conformance` + `PASS ./internal/analytics`；`agui_e2e_test.go` diff 仅计数 `11 → 17` + **就地留痕注释**（其余断言一字未动）；`results.json` `+30 -0`、`events_all.ndjson` `+18 -0`（**纯新增**） |

### 65.2 lead 自设计的两项实验（⛔ **未复用**任何 agent 的口径）

**1. 平移突变 × 双闸门对照（本批最有价值的一条新事实）** —— 突变 `expected/analytics.json` 的孪生 `months: -2 → -3`（**合法语义变更**，平移量错一位）：
| 闸门 | 结果 |
|---|---|
| 值层闸门 `go test -run TestValueGate ./internal/conformance` | **`ok`（绿，未捕获）** |
| 文本 golden `scc conformance --extension analytics.x6 --level all` | **`CONF-001 … first difference at analytics.json:660`（红）** |

⇒ 还原后 sha256 `3f18f12920cfd4a877e10f5040cdabb796dbb6f13b3e72a1ea4139fbca450eba` **复原**、`analytics.x6` 复绿 **133**。
⇒ 🔴 **结论：基线平移的判别面只有 `analytics.json` 的文本 golden 一条轴**。原因在闸门源码里逐字可见：`value_gate_test.go:82-84` 的 `valueGateWindow*`「mirror `gen_results.py`'s WINDOW dict … binds these two dates to `:from`/`:to` **for every query regardless of the manifest's `bound` anchor**」⇒ 值层**有意**用固定窗口，故不承载 `bound`。**这是「闸门绿了 ≠ 在管这件事」的同族新实例**（§2 第 10 条）。

**2. 新增语料是否真进值层覆盖面** —— 突变 `visits_vs_prev_prev.sqlite.sql` 的 `COUNT(*)` → `COUNT(*) * 2`：
- 值层闸门 ⇒ **FAIL** 且逐字点名：`visits_vs_prev_prev: row 0 differs / executed: visit_count=10; fixture: visit_count=5`；
- 还原 sha256 `effb4fff7f23568297ff0ee3ca495318c6c6428512f5227f67f5e71319b4264d` **复原**、复绿。
⇒ 新增 6 条语料（3 主 + 3 孪生）**确实在值层覆盖面内**（⛔ 非仅文本比对）。

**3. 对 `r45-tir-dep` 的一处补正（我亲验）**：A 批称「`internal/projection` 不依赖 v1 `tir`」✅ 对；但 `internal/projection` 的 import 列表里**确实出现 `internal/presentation`** —— 我逐文件核出**那是它的三个 `_test.go`**（`entities_test.go:8` / `projection_test.go:7` / `includes_test.go:7`），**生产代码零引用**；且测试只用 `Spec/View/ColSpec` 等 **tir 无关**类型。⇒ 精确表述应为：**`internal/projection` 生产代码不依赖 `internal/presentation`；其测试依赖该包中 tir 无关的类型**。⇒ 删 `Project` 家族后不阻断 S3c 链。

### 65.3 D-26 两条的**产物级**实证（🅒 亲读 committed golden，⛔ 非转述）

| 查询 | `generated` / `compare_of` | `from` bound | `to` bound |
|---|---|---|---|
| `visits_vs_prev`（主，自带 `offset:-1`） | 无 / 无 | `month, months:-1` | `month` |
| `visits_vs_prev_prev`（孪生） | **`true` / `visits_vs_prev`** | `month, months:-2` | `month, months:-1` |
| `visits_year_ago`（主） | 无 / 无 | `month` | `month, months:1` |
| `visits_year_ago_prev`（孪生） | **`true` / `visits_year_ago`** | `month, **months:-12**` | `month, months:-11` |
| `deals_year_ago`（主） | 无 / 无 | `year` | `year, years:1` |
| `deals_year_ago_prev`（孪生） | **`true` / `deals_year_ago`** | `year, **years:-1**` | `year` |

⇒ **`D-26 ①` 成立**：孪生带 `generated`+`compare_of`，**主查询零回指键**（⛔ 无 `compare_link`）。
⇒ **`D-26 ②` 成立**：平移落在孪生 `window.offset`，且 `visits_vs_prev` 主查询**自带 `-1`** 时孪生为 **`-2`** ⇒ **「相加非覆盖」被 committed golden 钉住**；三分支（`previous -1` / `year_ago+month -12` / `year_ago+year -1`）**全部**有语料。
⇒ 孪生 `.sql` 与主 `.sql` 的**查询体逐字相同**（仅文件头注释 `-- id: <twin>  (generated — do not edit)` 不同）⇒ 平移**不在 SQL 文本里**，只在 `analytics.json` 的 bound（见 65.2-1 的后果）。

### 65.4 🔴 跨批集成缺口（**由我的域划分造成**，已由 `r46` 收口）

我把 `internal/conformance/**` 划给 `r45-value-gate`、同时把 `conformance/extensions/analytics.x6/**` 划给 `r45-tf7-compare`，**未预见语料扩容会拖拽 e2e 链**。实测后果（6 条测试红，我亲自跑出原文）：
```
agui_e2e_test.go:508  corpus compiled 17 queries, want 11
agui_e2e_test.go:634  results fixture has 11 queries, manifest has 17
agui-emit: results missing query "visits_vs_prev"
value_gate_test.go:391  committed manifest has 17 queries but the results fixture has 11 entries
```
⇒ 语料扩容**必然**拖拽 `internal/conformance/testdata/agui-e2e/{results.json, events_all.ndjson}` + `agui_e2e_test.go` 的计数断言。**教训已写入 `MEMORY.md §4`**：派发语料批时必须把这三处**并入同一批的域**，或显式声明后续收口批。

### 65.5 残留缺口登记（⛔ 不得视作已解决）

| # | 缺口 | 状态 |
|---|---|---|
| 1 | `§60.4-4` `duration` + 兄弟 measure 的 fail-closed **无诊断码** | **本轮仍未派**（域与 `T-F7` 重叠，为保划分而让位） |
| 2 | 🔴 **基线平移只有文本 golden 一条判别轴**（值层按固定窗口绑定） | 🆕 **本轮新登记**；最小修法见 65.6 |
| 3 | `compare` 的 `previous` **day/week 分支**无语料无单测（B 自报） | 🆕 |
| 4 | 值层闸门只覆盖 **sqlite** 方言，`mysql` 未执行（C 自报） | 🆕 |
| 5 | `sqlite3` 缺失环境 ⇒ 值层 **skip**（Reason 可见，⛔ 非静默绿） | 🆕 待 owner 裁「skip vs fail」 |
| 6 | `§60.4-3` **部分闭合**：值层已进自动闸门，但覆盖面见 #2/#4 | 口径须精确 |
| 7 | `D-26` 重开条件 3：`cmd/agui-emit` 消费者**未实机验证**「只认 `compare_of`」 | 🅒 仅由 schema 文本支持 |
| 8 | `S3d`：`R45-tir-scope` 只销了**类型依赖**面；X6 前端投影的 v2 `ps:*` 七条 pending 是否**阻断**切换属 owner 裁决域 | 未裁 |

### 65.6 下一步（候选，按价值序）

1. **`§60.4-4`**（唯一剩余未被域冲突挡住的 T-F 缺口）：给 `duration`+兄弟 measure 的 fail-closed 加**可断言诊断码**（照 `T-F2` `per` 先例）。
2. **#2 的最小修法**：让值层闸门**按每条查询自己的 `bound` 绑定** `:from`/`:to`（而非全局固定窗口）⇒ 平移错位会在值层变红。⚠️ 前提：seed 数据须使「平移前/后窗口」的计数**可分辨**（否则仍不判别）——须先做受控实验判定。
3. **`S3d` 切换本体**：`R45-tir-scope` 已给 D1–D4 可删面与 A→B→C 域划分素材；剩余为 #8 的 owner 裁决。
4. **`R44-1` 的「42 处违例中 ≈26 条仍需修」逐条打标**（仍是算术推论）。

---

## §66 ✅ 第 47 轮收口（`R47` 两批）—— `§60.4-4` 落码 + 42 处违例逐条打标

**开工锚点** `HEAD = 0f7c42b` → **收工**同。两批并行，域互斥。

### 66.1 两批结果与 lead 独立复核（⛔ 未采信 agent 自述）

| 批 | agent 自述 | 我的独立复核 |
|---|---|---|
| `r47-diag-failclosed` | 两条裸 `error` 改为**已注册码**（复用 `PRES-064`/`PRES-066`，未新增号位） | ✅ 改动面仅 `internal/analytics/{sqlgen.go,sqlgen_test.go}`（`26+/4−`、`47+/5−`）；`regress.sh test ./internal/analytics ./internal/conformance` **双 PASS**；计数 `133 / 77 / 51 / 79 / 67 / 50` **逐数不变** |
| `r47-audit-tagging`（只读） | 42 条 → T1 **18** / T2 **24** / T3 **0** / T4 **0**；更正 `R44-1` 的「≈26」为 24 | ✅ 承重证据逐条复核通过（见 66.3）；清单 3+8+31=42 且**明示被剔出项与理由**，与总报告「存疑 4 / 按设计 9」**逐数吻合** |

### 66.2 `§60.4-4` 的实现要点与**我的裁定**

- `internal/analytics/sqlgen.go` 新增 helper `unloweredRefusal(code, message)`（`:606-626`），把两条裸 `error` 改为**结构化诊断**：
  · `per` + 兄弟 measure（`:573`）→ **`PRES-064`**；· `duration` + 兄弟 measure（`:593`）→ **`PRES-066`**。
- 断言从**消息子串**升级为「**码 + 消息**」（`refusalCarriesCode` 走 `diagnostic.FromError` 取**结构化**码，⛔ 不是 grep 消息里的码串）⇒ **严格更强**，⛔ 无删除、无放宽（E1 用未注册的 `PRES-999` 触发**双红**：本批断言 + 全仓 `TestEveryCodeLiteralIsRegistered`）。
- 🔴 **裁定：接受「复用族码而非新增号位」**。依据（🅒 我亲核，`HEAD=0f7c42b`）：
  | # | 事实 |
  |---|---|
  | 1 | 本仓范式是**族级码 + 具体消息**：`PRES-066` 已覆盖 duration 的 **8** 条子规则（`validate.go:494/506/510/515/520/527/551/556`）、`PRES-064` 覆盖 per 的 **5** 条（`:576/580/585/589`）、`PRES-046` 覆盖 compare **全部**规则 |
  | 2 | `validate.go:483` docstring **逐字自述复用理由**：「each reused rather than duplicated, so the duration arm and the require arm **cannot drift**」 |
  | 3 | `PRES-068`（"analysis measure duration conflicts with per or filter"）**不可用** —— 其 meaning **穷举了 per\|filter**，而「兄弟 measure」两者都不是 ⇒ 用它会**加宽一个已具名两项的码** |
- 🔴 **我另查出的一处残留（agent 未报）**：新诊断的 `Location` 为**空**（`unloweredRefusal` 调 `pres(code, "", msg)`；`pres` 的 `location` 参数**无「非空」约束**，我全仓检索无此校验）⇒ **可断言性达成，但定位性弱于校验期诊断**。补偿：消息逐字带 measure 名与 `N other measure(s)`。见 66.4 #2。
- **重开条件（登记）**：若 owner 裁定「**一码一规则**」，则须**新增号位 + 跨域改映射表**（`internal/diagnostic/codes.go:251` 记 `PRES-067` 为**故意留空禁补**；且映射表不在本批可改域）⇒ 属 owner/跨域面，本批 ⛔ 未越域。

### 66.3 `R47-audit-tagging` 的两条关键结论（承重证据我逐条复核）

- **42 条实际存在**：A 域 3 + B 域 8 + C 域 31 = **42** ✅；并**明示被剔出项与理由**（`A-F4` 与 `C-R-11` 同一代码点去重、`A-F5` 轴外、存疑 4、按设计 9）⇒ 口径自洽、可复现。
- 🔴 **`R44-1` 的「≈26 条仍需修」更正为 24**（我复核**接受**）：`R44-1` 的 ≈26 = 42 − 16，只减了总报告 `:19` 的「**16 条 C 域 v1**」，而那是**`internal/render/pipeline` 目录口径**；漏掉两条**同样随 S3d 消失但不在该目录**的 v1 资产：
  · **`A-F3`** ← `internal/pass/lower.go:32-37`（**D2** v1 附属）；
  · **`R-30`** ← `templates/laravel/overlays/methods/list.php.jet:11`（**D4** v1 模板目录）。
  承重行我**亲核**：`list.php.jet:11` 逐字 `$query->orderByDesc('id')->paginate(20)`；`compile.go:94` `case PipelineV2:` → `runV2`（`:239`）**早退** ⇒ 其后的 `:105-110` 为 v1 专属。
- **T2 严重程度分布（`D-22` 排期输入）**：阻塞 **3**（`A-F1` `projection/wire` 的 `/api`、`B-P-01` `pattern` 的 `/api` **发射源**、`B-P-02` `:id` 形态）+ 重要 12 + 次要 9 ⇒ **3 条阻塞全在共享层 / v2，⛔ 不会因 S3d 消失**。
- ⚠️ 该报告做了一处**反误判**（`R-04`：`internal/render/` **顶层**按路径会误判为 T1，实测 v2 **仍在使用** ⇒ 判 T2）——我复核**成立**：`internal/render/v2/{pipeline,target}.go` 实调 `render.ParseOverlays` / `render.CopyDir` / `render.NormalizeOutputPath`。
  ⚠️ **过程留痕**：我初次核此处时用 `… | head -8` 截断，**差点**据此写下「这三个符号只在 v1/测试被调」的**假阴性**结论——去截断重跑后 v2 的调用点即出现。**§3 截断纪律在 lead 侧又兑现一次**。

### 66.4 残留登记（⛔ 不得视作已解决）

| # | 缺口 | 状态 |
|---|---|---|
| 1 | `PRES-064`/`PRES-066` 的**复用语义宽度**待 owner 追认（重开条件见 66.2） | 🆕 |
| 2 | fail-closed 诊断的 `Location` **为空**（定位性弱）——最小修法：把 measure 的 spec 路径穿进 `GenerateSQL` | 🆕 |
| 3 | `order`/`limit` 族的**同族裸 error**（`sqlgen.go:1051/1054`）本批**刻意未并入**：属另一概念（reference-resolution），且要接线的是**现存 `Reserved` 码 `PRES-040`**（全仓无 raiser，翻 `Active` 是独立任务） | 🆕 |
| 4 | `R47-audit-tagging` 的 T1 是**静态可达性**结论（⛔ 未跑构建验证「删后仍可编译」） | 🆕 |
| 5 | 上一轮：平移**单轴判别** · `compare` 的 `previous` **day/week 分支**无语料 · 值层**仅 sqlite** · `D-26` 重开条件 3 | 沿用 |

### 66.5 下一步（候选，按价值序）

1. **`S3d` 切换本体 —— 两项前置已清偿**：头号类型依赖风险**已销项**（`R45-tir-scope`）；可裁决清单（42 条 T1/T2 划分）+ D1–D4 可删面**已齐备**。⇒ **可请 owner 就「4 个裁决点 + X6 前端投影 `ps:*` 七条 pending 是否阻断切换」作裁决**（后者属能力平价问题，非类型依赖问题）。
2. **`D-22` 排期**：T2 = 24（阻塞 3 / 重要 12 / 次要 9），其中 3 条阻塞全在共享层/v2。
3. 残留 #1（码位治理）/ #2（Location 定位性）/ #3（`PRES-040` 接线）。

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

