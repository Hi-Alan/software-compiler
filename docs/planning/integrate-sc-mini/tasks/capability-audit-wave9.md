# 能力审计 · 波次 9（search / saved_views 产品化）

> **原则**：波次 8 closeout 残余中的「可交付、可测」子集；不扩 INDEX blocking。

| impl | 主题 | 面 |
|------|------|-----|
| 55 ✅ | **vue-tdesign** list 页与 vue-cap 一致：读 `SearchAction` — [closeout](../reports/cap-audit-impl-55-closeout.md)；vue 页 import search caller + 同一个 `buildQuery()`（分页信封 + `keywords`），非 search 页逐字不变；`crud-search --frontend vue-tdesign` exit 0；残余 R1（`keywords`/`search` 键名跨层不一致）/ R2（filter 信封→56）/ R3（vue 页无分页 UI）/ R4（无 TS 工具链） | M |
| 56 ✅ | **search 列表 `filter[]` 前端信封（与后端 C2 对齐）** — [closeout](../reports/cap-audit-impl-56-closeout.md)；search 宿主 + filter 区域时两个 list 模板都用同一次读（`search` + `filter` + pager）；顺带闭合 impl-55 R1（`keywords` → wire 的 `search`）；端到端编译证据；残余 R1 字段集为后端白名单子集 / R2 算子未投影 / R3 `source: list` 元数据 / R4 无 TS 工具链 / R5 未实跑 gin | M |
| 57 ✅ | **saved_views 名称唯一（DB + 422）** — [closeout](../reports/cap-audit-impl-57-closeout.md)；三 target 伴生表 `UNIQUE (subject, name)`（host scope 即表，visibility 不进键，删冗余 subject 单列索引）；create/update 冲突 → 既有 `validation_failed` 422 + `errors.name`，未开新码；gin 真实重复名负例（同 subject 422 / 异 subject 201 / 改到他人名 422 / 自身同名 200）；残余 R1 冲突识别依赖 SQLite 驱动消息 / R2 `subjects.json` 键与 `scc.Named` 不符（发现未修）/ R3 gin `reset` 重放 DDL（发现未修）/ R4 laravel 未跑 `artisan migrate` / R5 无 conformance 运行时场景 | M |
| 58 ✅ | **`run_saved_view` 服务端执行** — [closeout](../reports/cap-audit-impl-58-closeout.md)；三 target 抽出共享集合查询体（laravel/cap `collectionPage`、gin `collectionRows<Entity>`），`search` 与 `run` 按值调用同一个体（请求值 / 存储的 `filter_json`+`sort_json`），run 返回与 search 同形的分页信封；`UNIQUE (subject,name)` 旁的权限规则不变（own OR public，否则 404，匿名 401）；gin 顺带修正 `filter[logical]` 信封读取（impl-56 R5 的 grep 断言不成立）；三 target compile exit 0、两份 PHP `php -l` 绿、gin `go build` + `-check` + 真实 HTTP 冒烟（filter 改变结果集且与 search 同集）；残余 R1 run 不读 `with` / R2 gin 只接受字符串过滤值 / R3 laravel 未跑 artisan / R4 无 conformance 场景 / R5 `list` 仍自带一份集合逻辑 / R6 gin 信封修正无仓内单测 | M |

**波次 9 完成（4/4 ✅）。**

依据：impl-50 §4 R1/R4；impl-53 §4 R2/R4/R5。
