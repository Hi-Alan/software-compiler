# 能力审计 impl-1 closeout — auth_trimmed 并集

- **执行**：Cursor（WorkBuddy CLI 被 Auto-review 拦截；本机可用 `capability-audit-wb-prompt-impl-1.txt` 重跑）
- **改动**：`authTrimmedForEntity`（`baseline.go`）；`DeriveV2` / `DeriveV2FromPS` 赋 `AuthTrimmed`；`TestDeriveV2AuthTrimmedUnionReachable`
