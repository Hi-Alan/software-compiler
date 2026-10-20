# 能力审计 · 实现波次 1（建议，未派工）

**前置**：文本阶段见 [`reports/cap-audit-text-phase-closeout.md`](../reports/cap-audit-text-phase-closeout.md)。

⛔ 除非 owner 明示，不并行改 golden / 不 regen 全量 `targets.x6` / 不改 `cel_types`。

| 优先级 | 项 | 来源 | 建议落点 | 规模 |
|--------|-----|------|----------|------|
| P0 | `auth_trimmed` 并入 Reachable 受限字段 | RFC-0027 §12 / batch4-4 | `internal/projection/` | 中 |
| P0 | ~~`PRES-015` 注册 + 规则绑定宿主须 form~~ | STALE-PRESENT-1 | **2026-10-19 Cursor**：`codes.go` + `interact.go` + `TestRuleBoundRejectsNonFormHost` | ✅ |
| P1 | `PROC-003`：Normalize 填默认时发 warning，或改 `reserved` | spec/06 §5.3.5 / CONF-INFRA-3 | `pass/normalize.go` + 管线携带 diags | 中（API 面） |
| P1 | 重复 path-less 视图非静默 | RFC-0025 §7.4 / GAP-PRESENT-4 | `presentation/spec.go`（**新号须 owner**） | 小–中 |
| P1 | `EXPR-PROJ-001` severity 若 Q1 未闭合 | CONF-RPT-01 | `spec/04` 表 vs `codes.go` 对齐 | 文本或代码二选一 |
| P2 | PAT 族 `active⇔raiser` 双向测试 | batch3b / spec/06 D4 | `internal/diagnostic/*_test.go` | 小 |
| P2 | Expand warning 通道（9+ PAT-WARN） | batch3b §5 | `internal/pass/expand.go` 等 | 大 |
| P2 | RFC-0032 `not_run` / Level 推导与 runner 对齐 | batch4-8 §5 | `internal/conformance/` | 大 |

**已闭合（勿重复派）**：R14 median COALESCE（batch3）；R13 reparent→KERN-REL-001（batch3）；3b PAT 零抛出对账。
