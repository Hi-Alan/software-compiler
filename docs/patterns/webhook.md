# Webhook Pattern

> **Doc-status:** living-spec
> **As-of:** 2026-10-19
> **Authority:** yes（`webhook` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `specified-draft` (cap-audit batch 4.1)  
> Registry: [`patterns/registry/webhook.yaml`](../../patterns/registry/webhook.yaml)

## 用途

出站 Webhook 订阅与安全参数（摘要、重试、载荷上限）。默认值见 `internal/pattern/webhook.go`；target 词汇表收敛待 RFC-0024。
