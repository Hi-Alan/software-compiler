# 能力审计 · 波次 7（INDEX 剩余 8 条部分闭合 → 全闭合）

> **决策原则（owner 2026-10-20）**：表达力更强、能力更丰富、更灵活、结构更清晰、架构更合理、面向生产力解放；既往「只 accepted 不吸收 spec」若阻碍交付，本波以 **spec 吸收 RFC normative 正文** 为准（RFC 改 informative 指针）。

| impl | ID | 面 |
|------|-----|-----|
| 44 | ~~**CONF-REL-03** — search 动词 registry + 可渲染片段（laravel / laravel-cap / gin）~~ **✅ impl-44** | M |
| 45 | ~~**CONF-REL-02 残余（lower）** — `onDeleteClosedSet` 含 `reparent`，与 BIR 四值一致~~ **✅ impl-45** | M |
| 46 | ~~**GAP-KERN-TYPES-1** — schema `unique`、L2-FTS-008、语料勘误~~ **✅ impl-46** | M/S |
| 47 | ~~**STALE-CAP-ACT-SVC-2** — `spec/05` 剩余 Unspecified → 语义指针~~ **✅ impl-47** | S |
| 48 | ~~**GAP-PRESENT-1…4** — RFC-0025 §7.2–7.4 吸收为 `spec/11-presentation-authoring.md`~~ **✅ impl-48** | S |
| 49 | ~~**GAP-ANL-01** — RFC-0026 §5–8 吸收为 `spec/12-analytics-track.md`~~ **✅ impl-49** | S |

依据：[`cap-audit-index-reconciliation-2026-10-19.md`](../reports/cap-audit-index-reconciliation-2026-10-19.md) §3（8 部分闭合；impl-44…48 后仅剩 `GAP-ANL-01`）。

**状态（2026-10-20）：全部 ✅。** 六条均闭合；INDEX blocking 对账 31/31 全闭合，
见 [`cap-audit-impl-49-closeout.md`](../reports/cap-audit-impl-49-closeout.md) 与对账表 §3。
