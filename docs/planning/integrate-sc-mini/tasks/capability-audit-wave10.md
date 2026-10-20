# 能力审计 · 波次 10（gin 运行时正确性 — 必要修复）

> **必要性**：impl-57/58 closeout 记录的两处缺陷会使**按 target.yaml 声明的验收/冒烟**在 gin 上失真（subject 全匿名、重复启动 migration 失败），属正确性而非 polish。

| impl | 主题 | 面 |
|------|------|-----|
| 59 | **`subjects.json` 解码**：`Named` 与 `id`/`roles` 对齐 + `Recognized` | M |
| 60 | **migration 幂等**：`ApplyMigrations` 版本表，避免二次 `CREATE TABLE` | M |
| 61 | **回归守门**：skeleton 单测 + render 断言 subjects 配方可加载 | M |

依据：impl-57 closeout §3 发现 1–2；impl-58 §4 R3/R4 部分覆盖。
