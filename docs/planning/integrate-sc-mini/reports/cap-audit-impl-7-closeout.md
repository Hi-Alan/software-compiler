# 能力审计 · impl 波次 3 closeout（batch3b 剩余 PAT-WARN）

**日期**：2026-10-19  
**前置**：impl 波次 2（Expand warning 通道，`cap-audit-impl-6-closeout.md`）

## 交付

| 码 | 落点 |
|----|------|
| `PAT-SRCH-WARN-002` | `internal/pattern/search.go` |
| `PAT-RPT-WARN-001` | （波次 2） |
| `PAT-SRCH-WARN-001` | （波次 2） |
| `PAT-020` | `internal/pattern/crud_behaviors.go` |
| `PAT-ATTC-WARN-001` | `internal/pattern/attachment.go` |
| `PAT-WB-004` | `internal/pattern/webhook.go` |
| `PAT-VAL-WARN-001/002` | `validation.go` + `validation_warnings.go` |

batch3b 列出的 **7 个 warning 码** 现均已 `StatusActive` 且有 production raiser（`PAT-WB-005` 仍为 reserved：运行期 URL，Expand 不可判）。

## 验证

```bash
go test ./internal/pattern/... ./internal/pass/... ./internal/diagnostic/...
```

## 计划下一步（owner / 大面）

- INDEX §8 机制 GAP（GAP-INFRA-2…-10、STALE-*）：需 owner 闸门，不属 rulings 实现批
- `compile` 包 auth_trim 与 i18n 既有失败：与 impl-1 同型，单独修复批
- 可选：把 PAT 族纳入 `analysis_codes_test` 双向闸门（batch3b §5.2）
