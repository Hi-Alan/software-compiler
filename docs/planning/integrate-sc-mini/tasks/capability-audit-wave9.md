# 能力审计 · 波次 9（search / saved_views 产品化）

> **原则**：波次 8 closeout 残余中的「可交付、可测」子集；不扩 INDEX blocking。

| impl | 主题 | 面 |
|------|------|-----|
| 55 ✅ | **vue-tdesign** list 页与 vue-cap 一致：读 `SearchAction` — [closeout](../reports/cap-audit-impl-55-closeout.md)；vue 页 import search caller + 同一个 `buildQuery()`（分页信封 + `keywords`），非 search 页逐字不变；`crud-search --frontend vue-tdesign` exit 0；残余 R1（`keywords`/`search` 键名跨层不一致）/ R2（filter 信封→56）/ R3（vue 页无分页 UI）/ R4（无 TS 工具链） | M |
| 56 | search 列表 **filter[]** 前端信封（与后端 C2 对齐） | M |
| 57 | saved_views **名称唯一**（DB + 409/422） | M |
| 58 | **`run_saved_view` 服务端执行**：复用 search 查询构建 | M |

依据：impl-50 §4 R1/R4；impl-53 §4 R2/R4/R5。
