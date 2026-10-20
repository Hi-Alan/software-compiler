# 能力审计 · 实现波次 1 小结（2026-10-19）

> **索引**：[`tasks/capability-audit-impl-wave1.md`](../tasks/capability-audit-impl-wave1.md) · **文本阶段**：[`cap-audit-text-phase-closeout.md`](cap-audit-text-phase-closeout.md) · **INDEX 决策包**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) · **波次 2**：[`tasks/capability-audit-decision-wave2.md`](../tasks/capability-audit-decision-wave2.md)

## 1. 本波完成了什么

| 主题 | impl | 交付 |
|------|------|------|
| 投影 / PRES / PAT 基础设施 | 1–9 | auth_trim、PROC-003、path-less、PAT 双向测试与闸门、Expand warning 等 |
| INDEX 17 条决策包 | 10 | DECISION 表 |
| GAP-INFRA-6 | 11 | `spec/06` §5.3.4.1 severity×符合性 |
| STALE-RPT 1–3 | 12–14 | mapping hygiene、RFC-0018 §9.1、PAT-RPT-028 前言 |
| GAP-INFRA-3 | 15–16 | KERN + PROC `status_consumer_test` 双向闸门 |
| GAP-INFRA-7 status 滚动 | 17–20 | EXPR/CAP/ACT/I18N 双向闸门 |
| **波次 2（DECISION 收口）** | **21–31** | STALE-* / GAP-INFRA-2/5/8/9/10、Profile、§4.2/§4.5、D6 `CodeTable` 测试 |
| RFC-0032 runner | 5 | not_run / once 行为（早前 WB） |

## 2. 机器闸门现状（informative）

| 族 | 测试文件 | Active / Reserved 测试 |
|----|----------|------------------------|
| PAT | `status_consumer_test.go` | ✅ / ✅ |
| KERN | 同上 | ✅ / SKIP（当日无 reserved） |
| PROC | 同上 | ✅ / ✅（锁 PROC-003） |
| PRES 分析码 | `analysis_codes_test.go` | ✅ / ✅ |
| EXPR | `status_consumer_test.go` | ✅ / SKIP reserved |
| CAP | `status_consumer_test.go` | ✅（21 active + 3 reserved D3） |
| ACT | `status_consumer_test.go` | ✅ / SKIP reserved |
| I18N | `status_consumer_test.go` | ✅（11 active + 2 reserved D3） |
| 全表 D6 | `registry_test.go` | ✅ impl-31 `TestCodeTableListsEveryRegisteredCode` |

## 3. 验收命令（本机）

```bash
go test ./internal/diagnostic/... ./internal/compile/... ./internal/pattern/... -count=1
```

## 4. 下一批建议

见 [`tasks/capability-audit-wave3.md`](../tasks/capability-audit-wave3.md)：RFC-0032 M6 勘误（impl-32）、M3 runner（impl-33）。
