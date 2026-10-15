# DECISION-R63-owner-packet —— 单页 owner 待决索引

本轮**不新问任何已问过的问题**：已发出的简报（C2）只给指针，本索引不重开其正文。
下表 **14 项**均于 2026-10-15 在 committed 版本 `eb5b458` 逐项复核「今天是否仍 open」，⛔ 不照抄旧清单。
> 🔴 **R63 收口后补遗（2026-10-15）**：原 12 项漏了 `PROGRESS.md` §3 表的 **#5** 与 **#8 的两项**（`O3` schema 漂移 · `WIRE-014`）—— 它们确为 **open** 状态，已补为 **#13 / #14**。补遗依据＝对 §3 表 18 行逐行核对「状态列的「已裁/已闭合/已过期」标记」而非照抄原清单（`reports/R63-s3-staleness-audit.md`）。

> ⚠️ **行号锚点**：下表凡引 `PROGRESS.md:<行号>`，均**锚定 `eb5b458`**（该版本 `PROGRESS.md` = **601 行**）。
> R63 收口时 §0 加了更正段、文末加了 §87，行数已增至 **638** ⇒ 复算行号请用 `git show eb5b458:docs/planning/integrate-sc-mini/PROGRESS.md`，
> 或直接按**小节号**定位（`§3 #N` / `§86.7` / `§86.8.7`），后者**不随行号漂移**。

| 编号 | 一句话要判什么 | 现状证据（文件:行号） | 默认（你不判我怎么做） | 解锁什么 | 已有简报/材料指针 |
|---|---|---|---|---|---|
| 1 | C2 改名（`target.v2.yaml`→`target.yaml`、`templates/<name>.v2`→`<name>`）是否放行合入主线 | `docs/planning/integrate-sc-mini/PROGRESS.md:587`（C2 待放行）；5 个 `templates/*.v2/target.v2.yaml` 仍在（`git ls-files` 计数 = 5） | 维持现状、不 merge（C2 停在隔离树） | S3d 命名收尾（去 `.v2`） | `docs/planning/integrate-sc-mini/reports/DECISION-R61-c2-rename-go.md`（七段已校验） |
| 2 | RFC-0007 是否转 `accepted`（解锁 S6b-B） | `docs/rfcs/RFC-0007-i18n-localization.md:5`（`draft`）；S6b-B 无载体 | 维持 `draft`、不派 S6b-B | i18n 实现施工 | `docs/planning/integrate-sc-mini/reports/DECISION-R63-rfc0007-accepted.md`（本批 A） |
| 3 | RFC-0022 是否转 `accepted`（放行后续代码） | `docs/rfcs/RFC-0022-remaining-bir-concepts.md:5`（`proposed`）；S6c 本体已完成（`docs/planning/integrate-sc-mini/tasks/S6c-remaining-bir-concepts.md:4`） | 维持 `proposed`、不派后续代码 | Scopes/ViaChain/序关系实现 | `docs/planning/integrate-sc-mini/reports/DECISION-R63-rfc0022-accepted.md`（本批 B） |
| 4 | S7a-2b 两项策略：`SKILL.md` 采 once 还是每次重写 · `catalog.json` 字段表语义（只列可查询 vs 全列+标记） | `docs/planning/integrate-sc-mini/reports/R22-s7a2b-catalog.md:91`（SKILL 需 owner 确认）、`:94`（字段表「请裁」）；全仓 `.agents/` 零条目（`docs/planning/integrate-sc-mini/PROGRESS.md:69`） | 按 A 推进（once + 只列可查询字段） | S7a-2b 收尾批 | `docs/planning/integrate-sc-mini/OPEN-QUESTIONS.md:282`（§8.2）/ `:320`（§8.3） |
| 5 | GAP-008（crm-gin 的 T2 行为层空洞）：按已知缺口归档（不阻断删除），还是补 gin T2 | `docs/planning/integrate-sc-mini/PROGRESS.md:514`–`:523`（实跑证 `t2.behavior.crm-gin` 命中 0，hollow）；`:592`（归档待裁） | 按已知缺口归档、不补 gin T2 | S3d「可放心删除」前置清单收口 | `docs/planning/integrate-sc-mini/PROGRESS.md:514`（§86.7） |
| 6 | §3 #3 `PRES-040` 接线（order/limit 族裸 error） | `docs/planning/integrate-sc-mini/PROGRESS.md:95`；`internal/diagnostic/codes.go:275`（`StatusReserved`） | 维持现状、不接线 | 消除 order/limit 族裸 error | `docs/planning/integrate-sc-mini/PROGRESS.md:95` |
| 7 | §3 #4 值层闸门「skip vs fail」 | `docs/planning/integrate-sc-mini/PROGRESS.md:96`（`sqlite3` 缺失环境 ⇒ skip；只跑 sqlite，mysql 未执行） | 维持 skip（Reason 可见） | 值层闸门口径定案 | `docs/planning/integrate-sc-mini/PROGRESS.md:96` |
| 8 | §3 #6 确认维持 v2 fail-closed | `docs/planning/integrate-sc-mini/PROGRESS.md:98`（「仍请 owner 确认」）；`:34`（已降级「低」） | 维持 v2 fail-closed | 关闭该语义决策（已降级「低」） | `docs/planning/integrate-sc-mini/PROGRESS.md:98` |
| 9 | §3 #14 B 批两处引用点取舍（v1 夹具随 v1 删，还是迁 v2 断言） | `docs/planning/integrate-sc-mini/PROGRESS.md:106`（与 GAP-011 #12 是同一问题） | 维持未决、不动 v1 夹具 | v1 删除时的引用点定案 | `docs/planning/integrate-sc-mini/PROGRESS.md:106` |
| 10 | §3 #16 v2 `migration.php.jet` 是否补 `unique` 分支 / 索引名后缀 | `docs/planning/integrate-sc-mini/PROGRESS.md:108`（R25 判不补）；`templates/laravel.v2/overlays/migration.php.jet:18`（现值仅 `index`） | 维持不补 | v1/v2 模板结构对齐 | `docs/planning/integrate-sc-mini/PROGRESS.md:108` |
| 11 | RFC-0021 §13 的 8 个开放问题是否裁定 | `docs/rfcs/RFC-0021-accumulating-effect.md:5`（`draft`）；`docs/rfcs/RFC-0021-decision-brief.md:8`（Created 2026-10-11，至今未裁，`docs/planning/integrate-sc-mini/PROGRESS.md:590`） | 按决策材料默认（定 Q8 + 确认 Q1）推进 | accumulate effect 实现 | `docs/rfcs/RFC-0021-decision-brief.md` |
| 12 | S7b 排期（未开工；阻塞主因为何） | `docs/planning/integrate-sc-mini/tasks/S7b-analytics-laravel-runtime.md:3`（依赖 S7a、T12a）、`:46`（阶段 A 完停下等人审）；`docs/planning/integrate-sc-mini/PROGRESS.md:69`（记「依赖 S7a 收尾」，仓内无 `reports/S7b-A.md`）⇒ **二因未分离** | 维持未开工、不派 S7b | 分析 PHP 运行时包 `packages/analytics-laravel` | `docs/planning/integrate-sc-mini/tasks/S7b-analytics-laravel-runtime.md` |
| 13 | §3 #5 `compare` 的 `previous` day/week 分支**无语料无单测**是否补 | `docs/planning/integrate-sc-mini/PROGRESS.md` §3 #5（性质=语料补充，优先级 **低**；出处 §65.5 #3） | 维持不补（该分支继续无判别轴） | 补上该分支的 e2e/单测判别轴（⚠️ 会拖拽 §65.4 的 e2e 链，须并入同批域） | `docs/planning/integrate-sc-mini/PROGRESS.md` §3 #5 |
| 14 | §3 #8 的 `O3` **schema 漂移 5 点** 与 `WIRE-014` 是否处置 | `docs/planning/integrate-sc-mini/PROGRESS.md` §3 #8（性质=遗留，优先级 **低**；出处 `reports/R36-*.md` §6）⚠️ **本项未逐项复验**（§3 #8 把三项并列，其中「`SKILL.md` once 策略」已由本索引 **#4** 承担）⇒ 请以 `reports/R36-*.md` §6 原文为准 | 维持现状、不派批 | `O3` schema 与 `WIRE-014` 的漂移收口 | `docs/planning/integrate-sc-mini/reports/R36-*.md` §6 |

---

## R64 裁决落盘（2026-10-15）—— 本索引 14 项的处置结果

owner 于 2026-10-15 对本索引逐项给出裁决。**下表是执行结果**；⛔ 不新问已裁的问题，未闭合项已标出。

| 编号 | 项 | 裁决 | 落点 / 结果 |
|---|---|---|---|
| 1 | C2 改名放行 | ✅ **放行** | **已合入主线**（`37c2d2b` + `e806ebb`）；门禁：build 0 · `presentation.x6` PASS · 真实模板 32 PASS · **全量 20 包 ok / 0 FAIL**（§88.1） |
| 2 | RFC-0007 转 `accepted` | ⏸ **维持 `draft`** | 不派 S6b-B；登记于 `DECISION-JOURNAL.md` **D-28** |
| 3 | RFC-0022 转 `accepted` | ⏸ **维持 `proposed`** | S6c 后续代码不派；登记于 **D-29** |
| 4 | S7a-2b 两策略 | ✅ **skill = once；catalog 只列可查询字段** | **收尾完成**（`86dbe01`）；catalog 侧维持现状（**无需改码**）（§88.2） |
| 5 | GAP-008 归档 | ✅ **归档（不补 gin T2）** | `gap.md:550` 原条目 + **`:553`** 归档标记（§88.4） |
| 6 | §3 #3 `PRES-040` 接线 | ✅ **不接线** | 本条**闭合**（裸 error 作为已知残留保留，⛔ 不新开码位） |
| 7 | §3 #4 值层闸门 skip vs fail | ✅ **维持 skip** | 本条**闭合**；残留口径（只跑 sqlite）继续在 §3.1 声明 |
| 8 | §3 #6 v2 fail-closed | ✅ **维持** | 本条**闭合** |
| 9 | §3 #14 B 批两处引用点取舍 | ✅ **标过期** | 随 S3d B 批（`5a6c19b`）落地已失效（该行原已有 🔴 已过期标记） |
| 10 | §3 #16 `migration.php.jet` | ✅ **不补 unique** | 本条**闭合** |
| 11 | RFC-0021 §13 八问 | ✅ **已裁**（Q8 MUST 分区 scope · Q1 只开 transition · Q3–Q7 按简报默认）· ⛔ 本轮不实现 | 落 `RFC-0021` **§14** + **D-27**；Q2 见下行（§88.3） |
| 12 | S7b 排期 | ✅ **收尾后只派阶段 A** | 阶段 A 报告 `reports/S7b-A.md` **已交付并停审**；阶段 B 待批（§88.5） |
| 13 | §3 #5 `compare` day/week 语料 | ✅ **不补** | 本条**闭合**（该分支继续无判别轴，已知未覆盖） |
| 14 | §3 #8 `O3` 5 点 + `WIRE-014` | ⏳ **先复验** | **已复验**后 **已裁（D-32）**：维持现状、不派批 |

### ⚠️ 本轮唯一「未明示」项：RFC-0021 **Q2**（重放保护）

> 🔴 **已补裁（D-31）**：接受「重试即重复累加」并推迟。下面这段是补裁前的记录，原文保留。

owner 话术点名了 Q1、Q8、Q3–Q7，**未点名 Q2**。⇒ 已记录为「**未明示 ⇒ 待 owner 确认**」，⛔ **未静默归入「按简报默认」**（若按简报默认则为「接受「重试即重复累加」并一并推迟」，材料见 `docs/rfcs/RFC-0021-decision-brief.md`）。

### 本轮之后仍未闭合的 4 项

> 🔴 **2026-10-15 补裁**：第 1、2、4 项已闭合（D-32 / D-31 / D-34+D-33）。第 3 项 S7b 阶段 B **仍待裁**。下表原文保留。
> 🔴 **2026-10-15 再补**：第 2 项的「维持 `draft`」已被 **D-35** 推翻（RFC-0007 = `accepted`，裁定在 §11，阶段 B 仍不派）。第 3 项已由 **D-36** 闭合（窄版方案 ②，不派实现批）。

1. **`§3 #8`**：`O3` 5 点 + `WIRE-014`（已复验，待裁；其中仅 #4 可上门控）
2. **RFC-0021 Q2**：待确认
3. **S7b 阶段 B**：待审 `reports/S7b-A.md` 并批准方案
4. **文档旧名批**（C1/C2 followup：markdown 面 `.v2` 与模板内 `tir2.` 注释，不影响产物）+ **once 的代价**（闭集漂移不回流 ⇒ 是否加版本戳 / `--force-skill`）
