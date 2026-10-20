# 能力审计批次 3 closeout

- **日期**：2026-10-19
- **裁定**：R1（代码）R13 R14 R6（实现）+ 部分 CONF-INFRA-1
- **改动**：
  - `expression.FieldCELType` 单点；`expand.go` / `validate.go` 消费
  - 非自引用 `reparent` → `KERN-REL-001`
  - `templates/{laravel,laravel-cap,gin}/target.yaml` median 去 `COALESCE(...,0)`
  - `registry.namespaceOrder` 含 `NamespaceI18N`
  - 未声明 locale 语料 → `I18N-002` warning
- **测试**：`go test ./internal/expression/... ./internal/bir/... ./internal/pass/... ./internal/i18n/... ./internal/diagnostic/...`
- **未完成（刻意）**：18 个 active 零抛出 PAT 码逐码对账 — 已由批次 3b 关闭，见 [`cap-audit-batch3b-closeout.md`](cap-audit-batch3b-closeout.md)（2 个补抛出、16 个改 reserved，另发现 `PAT-SRCH-WARN-001` 假 raiser）
