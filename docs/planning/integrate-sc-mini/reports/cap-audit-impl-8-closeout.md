# 能力审计 · impl-8 closeout（lower auth_trimmed 对齐）

- **日期**：2026-10-19
- **执行**：Cursor（WorkBuddy CLI 本环境 Auto-review 拦截；prompt 已保留供本机重跑）

## 改动

| 文件 | 内容 |
|------|------|
| `internal/projection/baseline.go` | 导出 `AuthTrimmedForEntity`（spec/09 §4.5 并集） |
| `internal/projection/psdriven.go` | 同上调用 |
| `internal/lower/fields.go` | `readShape` 校验改用 `projection.AuthTrimmedForEntity(trimmed, dp.FieldAuthorizations)` |
| `internal/compile/v2_authz_test.go` | Reachable 探针期望 `secret_note ∈ auth_trimmed`（与 spec/09 一致） |

## 验证

```bash
go test ./internal/compile/... ./internal/projection/... ./internal/lower/... -count=1
# ok compile / projection / lower
```

## 残余

- 无（本批 scope 内 compile 全绿）
