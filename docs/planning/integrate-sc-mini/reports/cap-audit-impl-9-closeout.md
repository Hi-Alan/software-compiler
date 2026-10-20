# 能力审计 · impl-9 closeout（PAT 双向诊断闸门）

- **日期**：2026-10-19
- **执行**：Cursor（WB-impl-9 CLI 未在本环境跑通）

## 交付

| 项 | 说明 |
|----|------|
| 共享 helper | `internal/diagnostic/status_consumer_test.go` — `assertActiveCodesHaveRaisingSite` / `assertReservedCodesHaveNoRaisingSite` |
| Active 半 | `TestActivePatternCodesHaveARaisingSite`（自 `pat_active_raiser_test.go` 迁入） |
| Reserved 半 | `TestReservedPatternCodesHaveNoRaisingSite`（对齐 PRES `analysis_codes_test.go`） |
| 账实 | 删除 `search.go` 死分支中对 reserved 码 `PAT-SRCH-002` 的字面量引用 |

## 验证

```bash
go test ./internal/diagnostic/... -count=1
```

## 未做

- 未重构 `analysis_codes_test.go` 调用同一 helper（可选后续，行为已对称）
- 未把 scanner 限制为「仅 non-test Go」（CONF-INFRA-6 已知 false-negative 风险，与 PRES 测试一致）
