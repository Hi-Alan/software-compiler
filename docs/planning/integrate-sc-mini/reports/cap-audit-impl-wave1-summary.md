# 能力审计 · 实现波次 1 小结（2026-10-19）

> **索引**：[`tasks/capability-audit-impl-wave1.md`](../tasks/capability-audit-impl-wave1.md) · **文本阶段**：[`cap-audit-text-phase-closeout.md`](cap-audit-text-phase-closeout.md) · **INDEX 决策包**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md)

## 1. 本波完成了什么

| 主题 | impl | 交付 |
|------|------|------|
| 投影 / PRES / PAT 基础设施 | 1–9 | auth_trim、PROC-003、path-less、PAT 双向测试与闸门、Expand warning 等 |
| INDEX 17 条决策包 | 10 | DECISION 表（owner 待两枚章） |
| GAP-INFRA-6 | 11 | `spec/06` §5.3.4.1 severity×符合性 |
| STALE-RPT 1–3 | 12–14 | mapping hygiene、RFC-0018 §9.1、PAT-RPT-028 前言 |
| GAP-INFRA-3 | 15–16 | KERN + PROC `status_consumer_test` 双向闸门 |
| RFC-0032 runner | 5 | not_run / once 行为（早前 WB） |

**未在本波收口（DECISION 仍 open）**：GAP-INFRA-2/5/8/9/10 · STALE-INFRA-* · STALE-KERN-TYPES-3。（GAP-INFRA-7 **status 闸门滚动**已于 impl-17…20 完成；registry 闭集 / D6 等仍 open。）

## 2. 机器闸门现状（informative）

| 族 | 测试文件 | Active / Reserved 测试 |
|----|----------|------------------------|
| PAT | `status_consumer_test.go` | ✅ / ✅ |
| KERN | 同上 | ✅ / SKIP（当日无 reserved） |
| PROC | 同上 | ✅ / ✅（锁 PROC-003） |
| PRES 分析码 | `analysis_codes_test.go` | ✅ / ✅ |
| EXPR | `status_consumer_test.go` | ✅ impl-17 / SKIP reserved |
| CAP | `status_consumer_test.go` | ✅ impl-18（21 active + 3 reserved D3） |
| ACT | `status_consumer_test.go` | ✅ impl-19（2 active；reserved SKIP） |
| I18N | `status_consumer_test.go` | ✅ impl-20（11 active + 2 reserved D3，锁 001/007） |

## 3. 验收命令（本机）

```bash
go test ./internal/diagnostic/... ./internal/compile/... ./internal/pattern/... -count=1
```

## 4. 下一批建议

1. **GAP-INFRA-2** / **STALE-KERN-TYPES-3**（文档 hygiene）。
2. **GAP-INFRA-7 残余**：D6 `scc codes` 全命名空间、WIRE/PRES 全族闸门（可选）。
2. **GAP-INFRA-2**：Profile 与 `spec/06` §5.3 码位表 diff 收口（偏文档）。
3. **STALE-KERN-TYPES-3** / **STALE-INFRA-3**：mapping 单行 hygiene（S 面，可 WB）。
