# 能力审计 · 波次 6（INDEX P1 关系诊断 + P2 target 词汇残余）· ✅ 完成

| impl | ID | 面 |
|------|-----|-----|
| 41 | **CONF-REL-01** — 注册并接线 `KERN-REL-002…009` | M | ✅ impl-41（002/005/006/009 active；003/004/007/008 reserved，理由见 closeout） |
| 42 | **CONF-REL-02 残余** — schema/注释与 §2.5.1 `delete_behavior` 闭集 | S | ✅ impl-42（注释四值 + schema informative 注 + schema↔runtime 等值守卫；lower 三值词表另记） |
| 43 | **STALE-CAP-TARGET-VOCAB-1** — `target.manifest.schema.yaml` + 对账汇总 refresh | M/S | ✅ impl-43（schema 16 键闭集 + 嵌套闭集；`target_schema_test.go` 守门 schema↔struct↔五份模板；对账 §3 严格 open 归零） |

依据：[`cap-audit-index-reconciliation-2026-10-19.md`](../reports/cap-audit-index-reconciliation-2026-10-19.md) §4 P1。
