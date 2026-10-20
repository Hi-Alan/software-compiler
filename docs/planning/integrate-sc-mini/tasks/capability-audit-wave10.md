# 能力审计 · 波次 10（gin 运行时正确性 — 必要修复）

> **必要性**：impl-57/58 closeout 记录的两处缺陷会使**按 target.yaml 声明的验收/冒烟**在 gin 上失真（subject 全匿名、重复启动 migration 失败），属正确性而非 polish。

| impl | 主题 | 面 |
|------|------|-----|
| 59 | ~~**`subjects.json` 解码**：`Named` 与 `id`/`roles` 对齐 + `Recognized`~~ **✅ 已闭合**（[closeout](../reports/cap-audit-impl-59-closeout.md)） | M |
| 60 | ~~**migration 幂等**：`ApplyMigrations` 版本表，避免二次 `CREATE TABLE`~~ **✅ 已闭合**（[closeout](../reports/cap-audit-impl-60-closeout.md)） | M |
| 61 | **回归守门**：~~skeleton 单测~~（impl-59 已交 `scc/subject_test.go`） + **render 断言 subjects 配方可加载 + 给单测一条执行路径** | M |

依据：impl-57 closeout §3 发现 1–2；impl-58 §4 R3/R4 部分覆盖。

**进展**：impl-59 ✅（2026-10-20）——`Named` 加 `json:"id"`/`json:"roles"`、`Recognized` 用 `json:"-"`；
`loadSubjects` 丢弃无 `id` 行；skeleton 新增 `scc/subject_test.go`（删 tag 即 RED）。
impl-60 ✅（2026-10-20）——`ApplyMigrations` 引入 `schema_migrations`（文件名 → 已应用），
建表/脚本/记账同一事务，失败整批回滚；skeleton 新增 `scc/db_test.go`（同一 FS 两次 ⇒ 第二次 no-op、
新增脚本只跑新的、坏脚本无残留，旧实现下前两条 RED）；`crud-search` 产物 `-check` 连跑两次 exit 0、
`reset` 序列（`rm` → `-check` → `start`）与同库二次 `start` 均成功。
⇒ impl-61 只剩「render 侧断言 subjects 配方可加载 + 给单测（含 `db_test.go`）一条执行路径」。
下一步 **impl-61**（回归守门）。
