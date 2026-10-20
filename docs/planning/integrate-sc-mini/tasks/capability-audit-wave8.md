# 能力审计 · 波次 8（波次 7 执行残余 → 生产力闭环）

> **原则**：与波次 7 相同（表达力 / 灵活 / 结构清晰 / 可编译可跑）。

| impl | 主题 | 面 |
|------|------|-----|
| 50 ✅ | search **前端** action kind + vue client caller（`crud-search` 全链路 compile）— [closeout](../reports/cap-audit-impl-50-closeout.md)；`searchActionKinds` 与 `restActionKinds` 并列、L4 search 路由改真（`actionRoute` 6 分支）、vue/vue-cap caller + cap list 页改读 search 路由；残余 R1（vue 页未改向）/ R2（501→53）/ R3（无 TS 工具链）/ R4（filter 算子未投影） | M |
| 51 | **`reparent` 渲染**：FK 子句省略，非 build 误杀 | M |
| 52 | **`unique` 物理约束**：TIR index + migration `unique()` | M |
| 53 | **saved_views** 表 + 后端实现（替换 501） | M |
| 54 | **analytics** golden 与 CONF-RPT-02 执行核验 | M |

依据：impl-44/45/46 closeout §残余；CONF-RPT-02。
