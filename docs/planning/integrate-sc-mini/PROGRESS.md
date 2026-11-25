# 整合计划执行进度与交接（新会话从这里恢复）

> **2026-11-11 Web UI 子项目收口 ✅**：owner 要求「新建项目 + 完善 BIR/PS + pattern/layout/interact 自动获得能力 + WebUI 自身用 BIR/PS 生成 + Go/Vue3 + 全属性编辑 + 生产审美」。已落盘 Go 服务 + Vue3 工作台、`examples/bm-editor-ui` BIR/PS、合法 `vue-bm-editor` target、`scc compile-editor-ui` 自生成构建链、元模型反射/资产扫描、BIR+PS 双文档事务、项目新建/克隆/编译/预览。证据：[reports/webui-editor-closeout-2026-11-11.md](reports/webui-editor-closeout-2026-11-11.md)（全量 `go test ./...` 0 失败；render/v2 目标闸门通过；连续 compile 与 embed 哈希一致；Vue typecheck/build 通过；`targets.x6` 的全部 86 检查通过）。第二轮补强：PatternRefEditor 动态 Pattern 选择/参数编辑、pattern_ref schema、撤销/重做回写服务端；全量 Go 测试与确定性 embed 校验复跑。第三轮补强：修复 patch 成功后 history 重复入栈；最终 embed 重新构建并通过无 dist 的干净构建验证。第四轮补强：默认语言锁定 `zh-CN` 且 `en` 全量可用（`src/` 除 `i18n/messages.ts` 外零中文字面量，`zh`/`en` 各 699 键、差集为空），场景新建默认值改为走 `t()` 并随语言切换；新增 Playwright 浏览器回归 `scripts/bm-editor-e2e.mjs`（真实 Chromium，**42/42** 断言覆盖默认中文、英文可用、各场景页增改保存 HTTP 200、客户端校验不落盘、编译成功、夹具无客户端错误、全站无通用 JSON 编辑器）；同时修掉脚本自身的两个坑（`go run` 子进程残留导致端口复用被误诊为鉴权失败、缺少端口预检）。架构裁决 [reports/webui-editor-architecture-decision-2026-11-11.md](reports/webui-editor-architecture-decision-2026-11-11.md)，缺口审计 [reports/gap-webui-editor-2026-11-11.md](reports/gap-webui-editor-2026-11-11.md)，决策 [DECISION-JOURNAL.md](DECISION-JOURNAL.md) D-50（架构重写）、D-51（默认中文 + 英文并行、禁止通用 JSON 编辑器）。残余边界：通用 Vue/Go 壳仍是 target skeleton/once，不是逐文件由 BIR 生成；`bm-editor-ui` conformance 条目显式 `scenarios:false, required:false`；单靠新增 YAML 不产生可执行语义，须先完成运行时注册/闭集扩展。下一步若要更接近「子项目逐文件生成」，需另立 TIR/lower/golden 里程碑。

> 用途：每轮派发后更新本文件，使新会话无需重读全部报告即可继续。
> 权威索引仍是 `README.md`；本文件只记**当前断点、在途 agent、待裁决项、下一轮建议**。
> **最后更新：2026-11-11（Web UI 2.0 收口，见顶部条目与 [reports/webui-editor-closeout-2026-11-11.md](reports/webui-editor-closeout-2026-11-11.md)）**。
> **历史：2026-10-20（能力审计收口计划：WB-1 PASS → [`reports/capability-audit-disposition-2026-10-19.md`](reports/capability-audit-disposition-2026-10-19.md)；WB-2 已改 `RFC-0007:355`；五问简报 [`DECISION-2026-10-19-capability-audit-closeout-five.md`](reports/DECISION-2026-10-19-capability-audit-closeout-five.md) 待 owner）**。
> **2026-10-20（波次 10 完成 3/3 ✅；T2 无代码待裁；§3 #29 的 gin skeleton 单测口径仍待 owner）**。同日 owner 解冻 T2 通用性并授权 B0–B5，台账见 [reports/target-genericity-remediation-2026-10-20.md](reports/target-genericity-remediation-2026-10-20.md)。
> **2026-10-20 T2 整改收口**：B0–B5 + 第二轮（R-22、A5/D-49）全部落盘；42 条 → `closed 38` / `partial 0` / `open 0` / `by-design 4`（R-11、R-23、B-P-04、R-28）；R-21/R-22/R-27 已 closed。两轮 `regress.sh all` 全绿（B0–B5：8 个变更包；第二轮：1 个变更包 `./internal/render` + 全量 conformance，共 2 PASS）。B0–B5 已提交 `28a765b`，第二轮已提交 `b78a687`；排除项见台账 §6.5、最终口径见 §6.6。
> **2026-10-20 lead 复核（不动代码）**：对 `impl-1…5` 波次及其后 71 个提交（`7887b08..820a067`）做了独立复核，见 [reports/cap-audit-impl-wave1-review-2026-10-20.md](reports/cap-audit-impl-wave1-review-2026-10-20.md)。三条结论：① 全量 `go test ./...` **零失败**，波次 1 曾留下的两组跨包红（`internal/lower` 与 DP 并集反对、median golden 未重生）已由 `405ad7d`/`f85f913` 正确收口；② 唯一方法性缺陷是**状态闸门检测不了自身规定的违例**——`status_consumer_test.go` 经 `scanCodeLiterals` 把 `fmt.Errorf` 格式串文本与其它包 `_test.go` 都算抛出点，约 **30 个 Active 码（29 PAT + KERN-012）纯靠消息文本通过**，与已裁的 `CONF-INFRA-6` 相悖；③ **完成度台账高估**：reconciliation sidecar 记「blocking 31/31 全闭合」，实测 `CONF-CAP-TARGET-VOCAB-3` 未闭合且**由收口批自己新增** `spec/10:57-58` vs `spec/11:131` 的成员槽互斥立法，`CONF-INFRA-2`/`GAP-CAP-TARGET-VOCAB-1` 为部分闭合（新写 MUST 反被代码违反 ⇒ 按审计口径是新增 CONF），且 `INDEX.md:162/176` 与 sidecar 已是两份互相矛盾的账。建议下一步顺序：修闸门判据 → 给 `spec/06 §5.3` 状态表加闸门并合并两份台账 → owner 裁成员槽。
> **2026-10-20 spec/11–12 + spec/07 §4.4.1 实现整改（B0–B5 全部落盘 ✅）**：owner 已批准六批计划（B0 诊断闸门 · B1 analytics 严格化 · B2 布局静默丢弃 · B3 纯呈现交互渲染 · B4 分层符合性 · B5 spec 对齐）。closeout：**B0** `1a968b5`——`diagnostic.Failf/FailfAt/Wrapf` 结构化抛出 + 闸门改为只认结构化站点，30 个 Active 码约 113 处迁移，消息不再携带码文本（`Error()` 仍含码，旧断言不破）；`regress.sh test ./internal/diagnostic ./internal/pattern/... ./internal/lower/... ./internal/compile` PASS。**B1** `3067e73`——window 未知键、空 query id、生成失败不留 `analytics.ir.json`、CLI 与 session 同报 PRES-001；`regress.sh test ./internal/analytics ./cmd/scc` PASS。**B2** `b1191c0`——一槽多形、`$main` 后续块、slots 无 mode 等静默丢弃改为拒绝；`regress.sh test ./internal/prespec ./internal/layouttree` PASS。**B3** `3ffe7ca`（golden 消息对齐 `ae5a76f`）——四类纯呈现交互在 vue/vue-cap 真正渲染，wire 侧做查询面交叉校验，`regress.sh test ./internal/presentation ./internal/projection/... ./internal/render/v2` + `regress.sh conformance interact.x6` PASS，两 target 样例 `npm ci --offline && npm run typecheck && npm run build` PASS。**B4** `df24196`——符合性 Level 由运行结果推导：T0 skip 即运行错误，required skip / required NotRun 扣留声明，发布 `conformance.yaml` 的 level 反向与实际结果对账；CLI 仅当实测 Level 等于请求时打印 `conformant` 并 exit 0，否则打印 `not conformant`（含 reason、逐条 `(REQUIRED)`、NotRun）并 exit 1；skip 继承所属检查/场景的 Required，运行时仅命令缺失算环境前置（迁移/启动失败仍是失败）；once-ABI golden 由 `SuiteDir` 派生。`regress.sh test ./internal/conformance ./cmd/scc ./internal/buildinfo` PASS；`regress.sh conformance interact.x6` PASS（`conformant: BM Spec 0.3.0-rc.1 Level 2`，required skip 0，T0 skip 0）。**B5** `72e984b`——spec/11 §5 补 `PRES-003`/`PRES-015` 归属行与 `filter-linkage` 的 `PRES-032` 半边，`PRES-002` 扩为普通列规则，`PRES-032` 按 N4 登记两组位置（`layout` vs `interactions`）；spec/06 §5.3.1 的 `PRES` 归属注同步拆分，reserved 表 ↔ 码表 lockstep（B0 落盘）保持零差异；新增 `spec_ownership_lockstep_test.go` 钉住 §5 表 ↔ 机器码表（列出的码必须注册且 Active，且 `PRES-003/015/032` 行不得消失）。最终门禁：`regress.sh test` 12 个包（diagnostic/analytics/prespec/layouttree/presentation/projection/wire/render.v2/conformance/compile/pattern/lower/cmd-scc）全 PASS；`regress.sh conformance interact.x6` PASS（`conformant: BM Spec 0.3.0-rc.1 Level 2`，required skip 0，T0 skip 0）。六批完成；未运行 `targets.x6`、未用 `--level 2`、未用根目录 `./scc`。浏览器交互实测未做：本机无可用运行后端，前端证据止于编译 + 类型 + 构建（B3，两 target）；B4/B5 未再改模板，未重复 npm 验证。
> **2026-10-18 旁路交付（不动代码）**：`docs/rfcs/` 全部 26 份文件的「生产表达力审计」已完成并待第三方确认，入口见 [reports/rfc-audit-2026-10-18/HANDOFF.md](reports/rfc-audit-2026-10-18/HANDOFF.md)（索引 `INDEX.md` · 待拍板 29 项 `OWNER-DECISIONS.md` · 反矛盾终检 `CONCLUSION-CHECK.md`）。本轮未修改任何 RFC / spec / registry / pattern。
> **2026-10-19 owner 建议（不动代码）**：29 项压成 7 问 + 附议包，见 [reports/DECISION-2026-10-19-rfc-audit-owner-recs.md](reports/DECISION-2026-10-19-rfc-audit-owner-recs.md)。与审计原文 6 处改判（D-02/D-04/D-07/D-15/D-18 收窄，D-19 降为批次）。
> **2026-10-19 已裁 D-47**：7 问按推荐、附议包整包接受。原则＝执行滤镜（先一份真值、开口走已点名落点），不改 Q5「本代不开」。本轮不派实现。下一步若派：Q1 文本收口。台账 [DECISION-JOURNAL.md D-47](DECISION-JOURNAL.md)。
> **2026-10-19 旁路交付二（不动代码）**：**能力锚定**审计（方向与上一份相反：code → document）已交付，入口 [reports/sc-mini-capability-audit-2026-10-19/INDEX.md](reports/sc-mini-capability-audit-2026-10-19/INDEX.md)。9 个不相交文件域子报告 + BRIEF + INDEX：已枚举迁入能力面 **230** 项，**CONF 29（blocking 13）· GAP 55（blocking 15）· STALE 34（blocking 3）· OK 92** ⇒ 待裁 blocking 共 **31**。Q1 三条主线：同一条 MUST 两份真值已漂移、规范立法而代码零执法（18 个 `active` 码无抛出点）、代码单方面定真值。Q2 六块整段空白：target 词汇表机制、Data Projection 四层、诊断命名空间扩族准入、分层符合性模型 T0/T1/T2、6 个已投产 Pattern 无档案、i18n key 坐标代数。INDEX §6 已消解四个域同时索要 RFC-0024 的编号撞车（建议表 RFC-0024…0032 + `spec/09`/`spec/10` 两新章 + RFC-0007 §11 就地扩写）。lead 亲核 5 条 blocking/勘误成立（含 `ViewID` 坐标代数与三处「阶段 B 未派」台账）、2 条简报前提被子agent 证伪（`internal/pattern/naming.go` 已不存在、后端 overlay 确实消费 `Pager`）。九域逐条 ID 已机械复算，与 front matter 的两处账实差记在 INDEX §2。**⚠️ INDEX §9 是与 D-47 的对账**：本审计快照后 `1cd9bf8`（Q1 文本收口）已闭合 2 条（`CONF-RPT-01` 的 `EXPR-PROJ-001` 双源、`STALE-CAP-ACT-SVC-1` 的 RFC-0020 归属环），并预定主题二全组与各 STALE 的收敛方向 ⇒ **对账后待裁 29 条**（CONF 28 · GAP 55 · STALE 33），其中真正需要 owner 新裁的只有 **14 条机制空白型 GAP** + 1 处 Q6 vs 附议 D-25 的处置冲突。逐码全量对账与实跑负例**未做**，见 INDEX §7。本轮未修改任何 RFC / spec / registry / 模板 / Go 代码。

> 🔴 **第七次拆分（2026-10-17）**：§94–§98 逐字移入 `PROGRESS-ARCHIVE-R68-R98.md`。§90–§93 仍在 `PROGRESS-ARCHIVE-R65-R67.md`。
>
> | 文件 | 覆盖 | 说明 |
> |---|---|---|
> | **本文件** | §0–§5（状态 · 纪律）· §6 轮次索引 | 当前断点的全部上下文都在这里 |
| `PROGRESS-ARCHIVE-R68-R98.md` | **§94–§98** | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R65-R67.md` | **§90–§93**，另含拆分前 §0 / §2.1–§2.2 / §3 原文 | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R61-R64.md` | **轮次日志 §86–§89（R61–R64）** | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R48-R60.md` | **轮次日志 §67–§85（R48–R60）** | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R20-R47.md` | **轮次日志 §6–§66（R20–R47）** | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R6-R17.md` | §6–§41（R6–R17 完整叙事） | 章节号原样保留 |
> | `PROGRESS-ARCHIVE-R1-R5.md` | R1–R5 | 章节号原样保留 |
>
> ⚠️ **`§` 引用落点对照**：
> **§0–§6** ⇒ 本文件；**§6–§66** ⇒ `PROGRESS-ARCHIVE-R20-R47.md`；R6–R17 语境的同号节 ⇒ `PROGRESS-ARCHIVE-R6-R17.md`；**§67–§85** ⇒ `PROGRESS-ARCHIVE-R48-R60.md`；**§86–§89** ⇒ `PROGRESS-ARCHIVE-R61-R64.md`；**§90–§93** ⇒ `PROGRESS-ARCHIVE-R65-R67.md`；**§94–§98** ⇒ `PROGRESS-ARCHIVE-R68-R98.md`。
> ⚠️ **编号冲突（历史遗留，非本次引入）**：轮次日志的 `## 6.`…`## 66.` 与 `PROGRESS-ARCHIVE-R6-R17.md` 的 `## 6.`…`## 41.` **是两套互不相干的编号** ⇒ 按**语境**判断落点。
> ⛔ **新会话不要读归档**。§6「轮次索引」已给每节一行结论；只有要查原始论证（行号 / 实验输出）时才按号去归档。

---

## 0. 30 秒速览（新会话先读这个）

| 项 | 状态 |
|---|---|
| **默认管线** | v2。`--pipeline v1` 会被拒绝 |
| **S3d** | 已完成。v1 管线已删（`5a6c19b`）。C1 改名 `a589e9d`。C2 改名 `37c2d2b`（`target.yaml`，模板目录去掉 `.v2`） |
| **S7a** | 已完成。SKILL.md once = `86dbe01`。O3 / WIRE-014 维持现状（D-32）。不加版本戳、不加 `--force-skill`（D-33） |
| **S6c** | 计划任务只要求写 RFC。RFC-0022 已 `accepted`（D-30）。不另派实现批 |
| **S6a** | 阶段 A 已接受（D-37）。**三个批次全部完成并收口**：批次 1 = `reports/S6a-B1.md` + `S6a-B1-closeout.md`（五码 `PRES-023`/`070`/`071`/`072`/`073` 注册且有抛出点；`InteractionRule` 在 Go 源码 0 命中；`interact.x6` 10 负 + **1 正**）；批次 2 = `reports/S6a-B2.md`；批次 3 = `reports/S6a-B3.md` + `S6a-B3-closeout.md`（`vue-cap` 分支接通 + enum 闭集前端生效；`…DataPathIsL4` 与 `…ReadTheApiClient` 两条门控已改为遍历两目标） |
| **S6b** | 阶段 A 已接受（RFC-0007 §11）。**阶段 B 已交付、有阻塞**（`reports/S6b-B.md`）：相 0 版本位 **0.6**（0.5 已归 RFC-0023）· 相 1 静态轨（key #1–#7/#9、`<input>/i18n/<locale>.yaml`、`I18N-002..006`）· 相 2 两 target 产物（`src/i18n/*.json`+`index.ts`；`lang/<locale>/<group>.php`）· 相 4 `scc i18n scaffold` once 均完成；🔴 **相 3 仅编译器侧完成**：`storage.i18n` **无任何 target 声明**（lead 复核确认）⇒ 动态轨运行时侧无验证。#28 七项已由 D-45/D-46/R72 裁完并落地（⑥ = `I18N-013`）；其余按 D-45 不做 |
| **S7b** | 编译器侧第一片 `c914bea`。PHP 第一片与 GROUP BY 形状在 `1b05ee4`。visits 内层孔仍只声明、不补 |
| **待裁** | 见 **§3**。D-45 / D-46 / **D-47** 已裁完。#28-⑥ 已落地为 `I18N-013`。D-47 Q1 收口批 **WB 已完成**（`runId=3cf357dd-…`，API `active:false`）。新增 **§3 #29**（波次 10 收口后唯一开口：gin skeleton 单测的执行路径 = T1 计数口径 18→19） |
| **下一步** | **能力审计收口**：owner 裁 [`DECISION-2026-10-19-capability-audit-closeout-five.md`](reports/DECISION-2026-10-19-capability-audit-closeout-five.md) 五问；若 Q3A 通过可派单文件 `spec/11` 文本批。**波次 10 完成（3/3 ✅）**（[`tasks/capability-audit-wave10.md`](tasks/capability-audit-wave10.md)）：~~impl-61 回归守门~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-61-closeout.md)；新增 `internal/render/v2/gin_runtime_contract_test.go`：`go/parser` 读 skeleton `Named` 的 json tag ↔ `target.yaml` heredoc 抽出的 `subjects.json` **双向**对账（`DisallowUnknownFields`、每个 token 解出非空 `id`/`roles`、伪造 `recognized:true` 解不出），另断言 migration overlay 渲染出 `CREATE TABLE` 且 slot 落在 `migrations/*.sql`；删 skeleton tag、改配方键名**各红一次**，全仓 `go test ./...` 30 包绿；`docs/mvp/extending-targets.md:69` 加一句「配方键名即解码契约」；残余 R1 **skeleton 的 `subject_test.go`/`db_test.go` 仍无自动执行路径**——给 gin `verify` 加 `go test` 会把 T1 18→19，**需 owner 裁**（与 impl-59 R1 / impl-60 R4 同一件事）、R2 替身结构体只钉 tag 不钉字段名、R3 迁移只渲单模板非整条编译、R4 表与 `runtime.auth.roles` 的 token 变量未对账（同族缺陷）、R5 无 conformance T2）→ **待 owner**：T1 计数口径（是否把 skeleton 单测接进 `verify`）。历史记录：**波次 10**：~~impl-59 subjects.json~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-59-closeout.md)；`scc.Named` 加 `json:"id"`/`json:"roles"`，`Recognized` 改 `json:"-"`（识别是中间件命中 token 的动作，凭据表只命名不认证）；`loadSubjects` 丢弃无 `id` 行 + 日志（空 id 是 ownership 比较里唯一能偶然相等的操作数），该 token 解析为匿名而非启动失败；skeleton 新增 `scc/subject_test.go`（`target.yaml` 同形 JSON → 中间件解析出非空 `ID()`/`Roles()`，删 tag 即四行全 RED），产物 `go build`/`vet`/`test` 绿、真实进程丢弃空 id 行有日志；残余 R1 单测无自动执行路径（根 `go test ./...` 不覆盖嵌套 module，加 gin `verify` 的 `go test` 会改 T1 18→19 口径）→ **impl-61**、R2 裸 token 未钉、R3 不 trim、R4 无 conformance 场景）→ **impl-60 migration 幂等** **✅ 已闭合**（[closeout](reports/cap-audit-impl-60-closeout.md)；`ApplyMigrations` 引入 `schema_migrations(name PK, applied_at)`，按文件名跳过已应用；建表 / 脚本 / 记账行同一事务（`defer tx.Rollback()`），失败整批回滚不留半套 schema 与假账；skeleton 新增 `scc/db_test.go` 三例（两次应用 no-op、增量只跑新脚本、坏脚本零残留；旧实现下前两例 RED）；`crud-search` 产物 `go build`/`vet`/`test` 绿，`-check` 同一 `app.db` 连跑两次均 exit 0，`target.yaml` 的 `reset`（`rm` → `-check` → `start`）与同库二次 `start` + `/healthz`+列表 200 均通过；impl-57 §5 R3 闭合；残余 R1 账本键为文件名（内容变了不重放，与 laravel「已应用不可变」同契约）、R2 旧产物建的库无账本会重放报错（显式、非静默）、R3 reset 不清 `-wal`/`-shm`、R4 三个单测仍无自动执行路径、R5 无 conformance T2 场景）→ ~~impl-61 回归守门~~（**已闭合**，见本行首）。**波次 9 完成（4/4 ✅）**（[`tasks/capability-audit-wave9.md`](tasks/capability-audit-wave9.md)）：~~impl-55 vue search 页~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-55-closeout.md)；vue list 页在有 `SearchAction` 时 import 并调用 search caller + 同一个 `buildQuery()`（分页信封 + `keywords`），非 search 页逐字不变；`crud-search --frontend vue-tdesign` exit 0，`go test ./internal/render/...` 绿；残余 R1 `keywords`/`search` 键名跨层不一致、R2 filter 信封→impl-56、R3 vue 页无分页 UI、R4 无 TS 工具链）→ ~~impl-56 filter 信封~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-56-closeout.md)；search 宿主 + filter 区域时两个 list 模板同一次读：wire 的 `search` + `filter` + pager，前端字段集是 L3 `FilterKeys`（后端 `$filterable` 白名单的子集）；顺带闭合 impl-55 R1（`params.keywords` → `params.search`，验收方言曾把该跨层错误改名兜住）；两个真实 target 的合并点单测 + `crud-search` 加 filter 区域的端到端编译 exit 0；`go test ./internal/render/v2/...` 绿；残余 R1 字段集为子集 / R2 算子（neq）未投影 / R3 `source: list` 元数据 / R4 无 TS 工具链 / R5 未实跑 gin）→ ~~impl-57 saved_view 唯一~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-57-closeout.md)；三 target 伴生表 `UNIQUE (subject, name)`（host scope 即表、visibility 不进键、删冗余 subject 索引）；laravel/laravel-cap 捕获 `UniqueConstraintViolationException`、gin 识别 SQLite `UNIQUE constraint failed`，均复用 `validation_failed` 422 + `errors.name`，未开新码；registry `saved_view_unique_name` 转正为 `SRCH-SAVED-VIEW-UNIQUE-NAME`；渲染单测 + gin 真实重复名冒烟（同 subject 422 / 异 subject 201 / 改名冲突 422 / 自身同名 200）、三 target compile exit 0、两份 PHP `php -l` 绿；残余 R1 冲突识别依赖 SQLite 驱动消息 / R2 discovery：`subjects.json` 键与 `scc.Named` 字段不符 / R3 discovery：gin `reset` 重放 DDL / R4 laravel 未跑 artisan / R5 无 conformance 场景）→ **impl-58 run 执行查询** **✅ 已闭合**（[closeout](reports/cap-audit-impl-58-closeout.md)；三 target 抽出共享集合查询体（laravel/laravel-cap `collectionPage`、gin `collectionRows<Entity>`），`search` 与 `run_saved_view` 按值调用同一个体（请求值 / 存储的 `filter_json`+`sort_json`），run 返回与 search 同形的分页信封；subject/visibility 规则不变（own OR public，否则 404，匿名 401）；gin 顺带修正 `filter[logical]` 信封读取（impl-56 R5 的 grep 断言不成立，平坦键保留）；三 target compile exit 0、两份 PHP `php -l` 绿、gin `go build`+`-check`+真实 HTTP 冒烟（filter 改变结果集且与 search 同集同序）、search-only 变体（`enabled:false`）两后端仍绿；残余 R1 run 不读 `with` / R2 gin 只接受字符串过滤值 / R3 laravel 未跑 artisan / R4 无 conformance 场景 / R5 `list` 仍自带一份集合逻辑 / R6 gin 信封修正无仓内单测）。**波次 9 完成（4/4 ✅）**。**波次 8（完成）**（[`tasks/capability-audit-wave8.md`](tasks/capability-audit-wave8.md)）：~~impl-50 前端 search~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-50-closeout.md)；`searchActionKinds` 与 `restActionKinds` 并列不合并、L4 `actionRoute` 补 6 条 search 路由、vue/vue-cap caller + cap list 页读 search 路由；`crud-search --frontend vue-cap` exit 0；残余 R1 vue 页未改向 / R2 501→impl-53 / R3 无 TS 工具链 / R4 filter 算子未投影）→ ~~impl-51 reparent 渲染~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-51-closeout.md)；`onDeleteValues` 四值+空与 BIR 等值、错误文本同步、`reparent` 投影为「写键不写删除子句」（模板本就只对三值分支，gin 注释改真）、真实 laravel+gin 双 target 单测 + cascade 正对照；残余 R1 无 tree 的自引用边运行期无执行者 / R2 `DeleteBehavior` 路径无双路径断言 / R3 无 reparent 语料）→ ~~impl-52 unique 物理约束~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-52-closeout.md)；`tir.Index.Unique` + lower 发射（search 同列去重）+ laravel/laravel-cap/gin 三模板分支、真实模板双单测、两份 IR golden 归因；impl-46 R1 闭合；残余 R1 unique×soft_delete 未裁 / R2 去重仅单列 / R3 索引名归 target）→ ~~impl-53 saved_views~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-53-closeout.md)；伴生表 `{host}_saved_views` + 第二 migration（laravel/laravel-cap/gin）、五段真实持久化方法（list/create/update/delete/run）、`HasAuthSubject`/`HasReadScope` 分离、三 target compile exit 0 + gin `go build`/`-check` 绿；残余 R1 shared 无协作者模型 / R2 run 返回定义 / R3 列表不分页 / R4 名称唯一未物理约束 / R5 无 conformance 运行时场景 / R6 laravel 未跑完整 artisan 验收）→ ~~impl-54 analytics golden~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-54-closeout.md)；`go test ./internal/conformance/... -run Analytics` 先 RED 后 GREEN，`S7A2_REGEN_SQL=1` 只写 analytics.x6 的 3 个文件（2 SQL + `analytics.projection.json`），median 去 `COALESCE` 与 `L2-RPT-003`「空集≠0」对齐、sqlite 空集实测 NULL vs 旧 0，全仓 `go test ./...` 24 包绿）。**波次 8 完成（5/5 ✅）**。**波次 7（完成）**（[`tasks/capability-audit-wave7.md`](tasks/capability-audit-wave7.md)）：~~impl-44 CONF-REL-03~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-44-closeout.md)；三后端 registry + 6 动词片段 + search 路由；前端 action-kind 与 saved-view 501 为记录在案的残余——前端侧已由 impl-50 闭合）→ ~~impl-45 lower reparent~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-45-closeout.md)；`onDeleteClosedSet` 四值 + 错误文本同步 + `relation_facts_test.go`；render 的 `onDeleteValues` 仍三值为记录在案的投影面残余）→ ~~impl-46 unique schema~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-46-closeout.md)；schema `unique` + 标量守卫、`L2-FTS-008`、led-erp-full 语料勘误；渲染侧物理唯一约束为记录在案的残余）→ ~~impl-47 spec/05 残余 Unspecified~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-47-closeout.md)；§2.1 事件面 / §2.3 Catalog 传输 / §3.3 统计改为带落点的非符合性声明，`STALE-CAP-ACT-SVC-2` 对账已闭合；§5 码表与 `codes.go` 未动）→ ~~impl-48 spec/11 PRESENT~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-48-closeout.md)；RFC-0025 §7.2–§7.4 吸收为 `spec/11-presentation-authoring.md`，RFC 改 informative 指针；`GAP-PRESENT-1…4` 对账闭合，剩 `GAP-ANL-01`）→ ~~impl-49 spec/12 ANL~~ **✅ 已闭合**（[closeout](reports/cap-audit-impl-49-closeout.md)；RFC-0026 §5–§8 吸收为 `spec/12-analytics-track.md`，RFC 改 informative 指针；`GAP-ANL-01/02` 对账闭合）→ **波次 7 完成；INDEX blocking 对账 31/31 全闭合** |

**过期措辞，见到不要执行**（原文在归档附录）：

- 「不放行现在删 / 闭合前不动删除」—— v1 已于 `5a6c19b` 删除。
- 「下一步是切片 D / C2 待放行」—— 切片 D 是 `b1e8c5c`，C2 是 `37c2d2b`。
- 「RFC-0007 仍是 draft / RFC-0022 待审 / S7b 未开工」—— 分别被 D-35、D-30、`c914bea` 推翻。
- 「S6a 阶段 A 待人审」—— D-37 已接受。
- 🔴 「S6a 先补 D-44 的五个号 / Q4 仍抛 `PRES-001` / `PRES-070`…`073` 不在 `codes.go` / 批次 1 未派」—— **全部已于 2026-10-16 落地**。该组措辞曾在 2026-10-16 08:08 导致一次基于过期前提的派发令（后被 lead 拦停），**是本文件最容易过期的一处**：§0 的「下一步」行写于代码落地前一刻，代码落地后无人回写。⇒ 派发前必须落回**文件 mtime + 代码命中**复核，⛔ 只读 §0 不算复验。
- 「D-36 本轮不派实现批」—— owner 后来用原话下令做编译器侧第一片；该片已落地。见 §94 的 D-38。
- 「不写 PHP / §8 仍待裁 / 包尚未创建 / PHP 未提交」—— 包在 `packages/analytics-laravel`，已随 `1b05ee4` 提交。
- 「MySQL 14/16、两条形状仍待裁、批复前不改编译器」—— `GROUP BY` 已与选列同一键表达式，并随 `1b05ee4` 提交。16/16 是 `reports/S7b-C.md` 的数字，lead 没有重跑 MySQL 容器。
- 「本轮只派 #26 与 #27」—— R69 已结束。#26 闭合。#27 停住并回退，不要再派「改成遍历两个 target」。

⚠️ 本 worktree 可能有别的会话在改 `internal/conformance/targetlayer.go` 与 `AGENTS.md`。提交用路径限定，不用 `git add -A`。

---

## 1. 新会话恢复指令（照做即可）

1. 读本文件 **§0 速览** + **§2 全局状态** + **§3 待 owner 裁决**。
2. 读 `README.md` §3 任务表 + §4 执行纪律（纪律为强制，不重复抄在本文件）。
3. 用 `git log --oneline -15` 与 `git status --short` 确认在途 agent 是否已落地提交。
4. 22 个正式任务已交付。D-45 / D-46 已裁完。R72 `I18N-013` 已落地。无代码可派。T2 已收口（B0–B5 + 第二轮，0 open / 4 by-design）。
5. 派发 prompt 用 `README.md` §6 模板 + 本文件 **§4 纪律速查** + **§5 十五条判据**（都是强制内容）。
6. ⛔ **不要读归档**，除非要查某批次的原始论证。当前断点在 §0、§2、§3。§94 及以后已不在本文件。
7. ⚠️ **派发前逐项复验「§2.3 待派发表」与 §3 待裁项**（该表已腐化过两次）。

---

## 2. 全局状态

### 2.1 任务表（22 个正式任务）

| 状态 | 任务 |
|---|---|
| ✅ 已交付（22） | 原 16 项（S0-worktree、S0-adr、T0、S1、S2a、S2b、S3-0、S3a、S3b、S3c、T12a、T12b、S4、S5、S5b、S7c），加上 **S3d**、**S6c**、**S7a**、**S6a**、**S6b**（阶段 B；相 3 运行时仍见 §3 #28）、**S7b**（`c914bea` + `1b05ee4`；visits 内层孔仍只声明、不补） |
| ✅ 已交付 | T2 通用性 B0–B5 + 第二轮（2026-10-20；42 条 → closed 38 / partial 0 / open 0 / by-design 4；R-21/R-22/R-27 已闭，R-23/B-P-04/R-28 by-design，见台账 §6.6） |

### 2.2 当前断点（一句话）

22 个正式任务已交付。R72 `I18N-013` 已落地。T2 已收口（0 open、4 by-design）；当前无代码批待派（台账 §6.6）。

### 2.3 ⚠️「待派发表」会腐化 —— 每次开新批次前必须逐项复验

- 该表**已腐化过两次**：一次拦下 2 个幽灵项，R20 那轮又划掉 4 项。
- 教训：**agent 的「没采到 ⇒ 不下结论」比硬凑结论正确**；但 **lead 必须复验 agent 的「没采到」**，
  否则**已修好的项会永远挂在待派发表上**。
- 复验手段：**两种独立手段**（Grep 工具 + `/usr/bin/grep -E`）+ 读 committed 文件 + `git log`。
- ⛔ **被 `head` / `-m` 截断的检索输出不得作为否定性结论依据**（实测踩坑：把「截断」读成「零命中」）。

---

## 3. 待裁决

> 判下一步只看本节。⚠️ **本节曾在 2026-10-16 被误记为「没有未闭合项」，随后 S6a 批次 1/3 的收口就撞出 4 项** ⇒ 派发前必须复核本表（§5.9）。不开新片。

| # | 裁决 | 落点 |
|---|---|---|
| 23 | 🔴 **owner 已裁（2026-10-16）**：`decimal` 跨层 CEL 类型不一致**只在报告登记、不派代码**。事实：`internal/bir/validate.go:633-636` 把 `decimal` 归 `TypeInt`；`internal/pass/expand.go:149-158` 的 `expressionType` 无 `decimal` 分支 ⇒ 落 `default: TypeString`。⇒ 任何 `decimal`-vs-字面量 CEL 在两层之一必报 `EXPR-TYPE-001`；两层都合法的只有「两个 decimal 互比」，而那正是被 `PRES-048` 判序关系的形状。证据：`reports/S6a-B1-closeout.md` §4.4 | `internal/bir/validate.go`、`internal/pass/expand.go` |
| 24 | ✅ **D-45 已裁**：advisory 的 `when` 缺失属于 `PRES-073`。不改抛出条件。**反例已落地（R71，`reports/R71-pres073-when-absent.md`）** | `conformance/extensions/interact.x6/manifest.yaml` |
| 25 | ✅ **已闭合（2026-10-17）**。`code-mapping.md` §3.3 已有 `PRES-070`–`073` 四行，并写明它们是父项目侧新号，不进 §2。表头保持 211 / 20 / 2 = 233，新分配 180。不改这四个数字 | `code-mapping.md` §2、§3.3 |
| 26 | ✅ **R69 已闭合**。删掉无调用点的 `assertFrontendOutputOmits`，以及 `absent_frontend_mentions` / `expect_resource_fields`。没有把 v1 断言接回去。代价：已生成前端产物里是否出现 `ssn`，现在没有门控。见 `reports/R69-closeout.md` | `internal/conformance/negativepatch.go` |
| 27 | ✅ **D-45 已裁**：测试保持只跑 `vue`。不补 cap 布局载体，不拆第 4 条。留下的缺口：cap 拒绝后不画空区域，没有持续集成 | `pipeline_frontend_blocks_l4_test.go` |
| 28 | ✅ **D-45 + D-46 + R72**：①④ 不选存储、不补控件，继续 `I18N-010`。② 不加真请求脚本。③ 未声明语料继续跳过。⑤ 接受 `Lang::get`。⑦ 目录固定 `<input>/i18n/`。⑥ **`I18N-013` 已落地**（`checkI18NTargetCatalog`，按 `HasSlot("i18n_catalog")` 判每个已请求 target） | `internal/compile/i18n_target.go` |

| 29 | 🟡 **待 owner 裁（2026-10-20，impl-61 §4 R1）**：gin skeleton 的 `scc/subject_test.go` / `scc/db_test.go` 在嵌套 module 内，仓库根 `go test ./...` 不覆盖它们（impl-61 新增的契约测试已在仓库根跑，覆盖的是「配方↔tag」而非中间件行为/事务边界）。接进 gin `verify` 会把 T1 检查数 18→19，历史验收报告计数口径随之漂移；替代：新增一个只跑单测的命名检查（同样 +1），或维持 18、只在批次报告留手工命令 | `templates/gin/target.yaml` `verify` |

**已闭合，不要再当待裁**：#20–#28。#28-⑥ 的实现是 R72，不是下一轮工单。

> **2026-10-20 T2 已收口**：通用性 B0–B5 全部落盘；A1–A4 裁决见 [DECISION-2026-10-20-target-genericity-architecture.md](reports/DECISION-2026-10-20-target-genericity-architecture.md)，逐条台账见 [target-genericity-remediation-2026-10-20.md](reports/target-genericity-remediation-2026-10-20.md)。B3b 已按 A1 落 `spec/10 §5` 并保留 `spec/11` 的历史 `:id` 措辞（只登记、不改写）。

> **2026-10-20 T2 第二轮（裁决后）**：owner 采纳建议，两批落盘——A5（[DECISION-2026-10-20-a5-frontend-predicates.md](reports/DECISION-2026-10-20-a5-frontend-predicates.md)、D-49）把前端谓词/访问器/析取拼写迁入 `templates/{vue,vue-cap}/target.yaml` 的 `action.*`（加载期与使用期 fail-loud）；R-22 把 `FrontPayloadEntry` 改为 `{Key, Selection, Field}`，JS 拼写归 `list.vue.jet`。R-21/R-22/R-27 → closed；R-23、B-P-04、R-28 → by-design（理由与重开条件见台账 §6.6）。`go test ./internal/render/v2` ok、`regress.sh all` 2 包 + conformance PASS、goldens 零 diff；已提交为 `b78a687`。

**当前可派**：零个代码 subagent；T2 已无 open 项（4 项 by-design 见台账 §6.6），无代码批待派。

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

## 6. 轮次索引（§6–§93 → 归档；一行一节，供快速定位）

> **用途**：不读归档也能知道每节**做了什么**。需要原始论证时，按左列 `§` 号去归档。落点见文件头。章节号原样保留。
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
| 86 | 🔄 R61/R62 —— T1/T2 证据 · C1 合主线 · C2 改名取证 · C1 红测试修复；**§86.7 更正「GAP-008 仍 hollow」** |
| 87 | ✅ R63 —— owner 决策包（12 项）· §3 陈旧核查（18 行中 5 行陈旧）· `Active⇒有 raiser` 闸门 |
| 88 | ✅ R64 —— C2 合入主线 · S7a-2b 收尾 · RFC-0021 八问落盘 · O3/WIRE-014 复验 · S7b-A 停审 |
| 89 | ✅ R64 补裁 —— D-31..D-34（RFC-0021 Q2 · `§3 #8` · once 开关 · 文档旧名） |
| 90 | R65 —— S6a 阶段 A、v1 残留、S7b 简报；第五次拆分 |
| 91 | D-35 RFC-0007 `accepted` · D-36 S7b 窄版方案 ② |
| 92 | R66 —— 裁决收口 + 窄版可行性侦察（问 3 可行） |
| 93 | D-37 —— 接受 S6a 阶段 A，不派批次 |
| 94 | 第六次拆分 + 补记 R67：编译器侧第一片已在主线；待裁收成 §3 三项 |
| 95 | D-40 只承认 PHP 施工单；D-41 裁 §8 五项并下令写 PHP。包尚未创建 |
| 96 | S7b PHP 第一片交付 `packages/analytics-laravel`（56 tests 绿 · 12 变异全捕获 · MySQL 14/16 + 2 阻塞发现 · 干净目录 PASS）。⛔ 未提交 |
| 97 | D-42 编译器侧小片：两条维度语句 `GROUP BY` 形状修复（同一键表达式）⇒ MySQL **16/16**，值中性，8 个 golden 重生成。⛔ 未提交 |
| 98 | R68：S7b-C 四条核对通过。零编辑，未提交。不开新片 |

### 6.1 R16–R19 的压缩摘要

原 `## 6.`（R16–R19 各批结论）与 `## 7.`（历史节索引）**已随本次拆分移入归档文件开头**。
⚠️ 其内部引用的 `§42–§52` 等号位**属已失效的旧编号**（与当前轮次日志同号不同节），⛔ 不要按它跳转。
R16–R19 的**有效结论**已并入本文件 **§5 十五条判据**。

### 6.2 R48–R85（S3d 相位 + v1 冻结/删除）

**§67–§85** → `PROGRESS-ARCHIVE-R48-R60.md`；**§86–§89** → `PROGRESS-ARCHIVE-R61-R64.md`；**§90–§93** → `PROGRESS-ARCHIVE-R65-R67.md`；**§94–§98** → `PROGRESS-ARCHIVE-R68-R98.md`。活页不再放轮次正文。旧链：
`§67` R48 派发 → `§68` R48 收口 + **owner 裁定 S3d 路线** → `§69` R49 收口 + R50 派发
→ `§70` **切片 A** 落地 → `§71` **切片 B** 落地 → `§72` **R52 收口**（owner 政策首案）。

### 6.3 R61–R67

**§86–§89** 在 `PROGRESS-ARCHIVE-R61-R64.md`。**§90–§93** 在 `PROGRESS-ARCHIVE-R65-R67.md`。一行结论见上方索引。
⚠️ 旧文「见 §86.8.1」「见 §88.4」按头部落点对照去归档查。

### 6.4 R69–R71（第七次拆分之后，未再归档）

正文在 `reports/` 与 `.workbuddy/memory/2026-10-17.md`。这里只留一行，避免再胀活页。

| 轮 | 一句话 |
|---|---|
| R69 | #26 删孤儿前端断言（`reports/R69-closeout.md`）。#27 停住回退，测试保持 `vue` only |
| R70 | README 过期状态句对齐（`reports/R70-readme.md`）。R71 之后这些句子再次过期 |
| R71 | `PRES-073` `advisory.when_absent` 反例落地（12 条，恰好 1 条；`reports/R71-pres073-when-absent.md`） |
| R72 | D-46 号位 `I18N-013` 落地 + README 对齐（`reports/R72-i18n013.md` / `R72-readme.md`） |
| R73 | BM Editor Web UI 走查：14 项，1 阻断（预览 404/白屏）+ 3 严重（切场不挡未保存 / 保存重排两份 YAML / 无 URL 态）（`reports/bm-editor-ui-audit-2026-11-12.md`）。首轮零代码改动 |
| R74 | 表单字段错位（owner 报「实体名/显示名不齐」）。根因在 `.ui-field`：`form-grid` 的网格项被拉满整行高，字段内部的行再去分摊多出来的高度，于是没有 `field-help` 的字段把自己的控件往下推、还把它拉高。修法两行 CSS（`align-content: start` + 清掉 help/error 的 UA 外边距，仅剩既有的 4px 网格 gap）。走查 9 个示例项目 × 全部导航/标签页，零错位；`scripts/bm-editor-e2e.mjs` 42/42 |
| R73-fix | 上述 14 项：12 项已修，§3.2「切场挡未保存」试做后回退（草稿本就跨场景存在，确认框是假承诺），§3.6「EN 中文残留」判为用户数据不修。主要改动：预览改「首开懒构建」（编译点击 39 ms）、`<base href>`/MIME/JSON-404；YAML 写回就地替换（1 行 diff，另一份 0 行）；新增 `#/p/<project>/<scene>` 路由；输入 250 ms 防抖；`useModalFocus` 焦点陷阱；`POST /api/logout` 真失效服务端会话。预览目录补 LRU 清理（保留最新 6 个 + 一小时护栏 + 打开预览刷新访问时间，本机 438 MB → 129 MB）。验证：`go test ./cmd/bm-editor/ ./internal/bmedit/...` 全绿（新增 15 + 4 例，含反向验证）、`scripts/bm-editor-e2e.mjs` **42/42**（同报告 §6） |
| R75 | 本机调试体验（owner 报「每次启动都换 token，不方便调试；希望能固定 token，并通过 HTTP 让进程退出」）。范围**仅 Go 服务侧**，Vue 不动：新增可选 `bm-editor.yaml`（仓库根，gitignored；`bm-editor.yaml.example` 入库）+ `--config` 覆盖；`token:` 固定 token，缺文件/缺键保持每次随机 64-hex；`POST /api/shutdown` 只校验 token 与 Origin/Referer、**不要求 CSRF 头**（owner 明示选择：它是 curl 目标而非浏览器路径，其余检查不放松），返回 200 后异步 graceful shutdown。配置优先级 flag > 文件 > 默认；显式 `--config` 指向不存在的路径报错而非静默降级。验证：`go test ./cmd/bm-editor/` 全绿（新增 5 例，含真实二进制起来→401 不停服→带 token 停服的端到端用例）；e2e 脚本的 token 正则放宽以兼容非 64-hex 的固定值 |

---
