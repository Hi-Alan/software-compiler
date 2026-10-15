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
