# 能力审计 · impl 波次 2 closeout（Expand warning 通道）

**日期**：2026-10-19

## 交付

| 项 | 说明 |
|----|------|
| Warning 通道 | `patternWarning` / `splitWarnings` / `joinWarnings`；`ExpandEntity` 与 `ExpandPass` 三返回值 `(caps/doc, []Diagnostic, error)` |
| Check 集成 | `compile.Check` 将 Expand 非致命 warnings 追加到 `result.Diagnostics` |
| 激活码 | `PAT-SRCH-WARN-001`（saved_views + cursor）、`PAT-RPT-WARN-001`（reporting 无 crud）→ `StatusActive` |
| 测试 | `internal/pattern/warning_channel_test.go` |
| 规范 | `spec/03-patterns.md` reporting Requires 段与 warning 行为对齐 |

## 未在本波次

- `PAT-SRCH-WARN-002` 及其余 batch3b reserved PAT-WARN（仍无 raiser）
- INDEX 机制 GAP 14 条（owner 闸门）

## 验证（本机）

```bash
go test ./internal/pattern/... ./internal/pass/... ./internal/diagnostic/...
go test ./internal/compile/...   # 若有 auth_trim 相关既有失败，与 impl-1 同型，单独跟
```
