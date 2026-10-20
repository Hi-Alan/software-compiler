# 能力审计 · 波次 8（波次 7 执行残余 → 生产力闭环）

> **原则**：与波次 7 相同（表达力 / 灵活 / 结构清晰 / 可编译可跑）。

| impl | 主题 | 面 |
|------|------|-----|
| 50 ✅ | search **前端** action kind + vue client caller（`crud-search` 全链路 compile）— [closeout](../reports/cap-audit-impl-50-closeout.md)；`searchActionKinds` 与 `restActionKinds` 并列、L4 search 路由改真（`actionRoute` 6 分支）、vue/vue-cap caller + cap list 页改读 search 路由；残余 R1（vue 页未改向）/ R2（501→53）/ R3（无 TS 工具链）/ R4（filter 算子未投影） | M |
| 51 ✅ | **`reparent` 渲染**：FK 子句省略，非 build 误杀 — [closeout](../reports/cap-audit-impl-51-closeout.md)；`onDeleteValues` 四值+空与 BIR 等值、错误文本同步、模板本就只对带子句的值分支（gin 注释改真）、真实 laravel+gin 双 target 单测；残余 R1（无 tree 的自引用边运行期无执行者）/ R2（DeleteBehavior 路径无双路径断言）/ R3（无语料 fixture） | M |
| 52 ✅ | **`unique` 物理约束**：TIR `Index.Unique` + migration `unique()` — [closeout](../reports/cap-audit-impl-52-closeout.md)；unique 标量字段产 `{Columns:[col],Unique:true}`、search 同列去重、laravel/laravel-cap/gin 三模板分支、真实模板单测 + 两份 IR golden 归因；残余 R1（unique×soft_delete 未裁）/ R2（去重仅单列，随复合 unique 再议）/ R3（索引名归 target） | M |
| 53 ✅ | **saved_views** 表 + 后端实现（替换 501）— [closeout](../reports/cap-audit-impl-53-closeout.md)；伴生表 `{host}_saved_views` + 第二 migration（laravel/laravel-cap/gin）、五段真实持久化方法、`HasAuthSubject`/`HasReadScope` 分离；三 target compile exit 0、gin build + migration check 绿；残余 R1 shared 无协作者模型 / R2 run 返回定义 / R3 列表不分页 / R4 名称唯一未物理约束 / R5 无 conformance 运行时场景 / R6 laravel 未跑完整 artisan 验收 | M |
| 54 ✅ | **analytics** golden 与 CONF-RPT-02 执行核验 — [closeout](../reports/cap-audit-impl-54-closeout.md)；`S7A2_REGEN_SQL=1` 只重写 analytics.x6 的 3 个文件（median 两份 SQL + projection），`COALESCE(AVG(...),0)` → `AVG(...)`，与 `L2-RPT-003`「median 空集 MUST NULL」对齐；sqlite 空集实测 NULL vs 旧 0、全仓 `go test ./...` 24 包绿 | M |

依据：impl-44/45/46 closeout §残余；CONF-RPT-02。
