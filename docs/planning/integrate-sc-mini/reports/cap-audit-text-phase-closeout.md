# 能力审计 · 文本阶段 + 实现波次 1 总收口

- **日期**：2026-10-19（文本批 1–4.8；实现波次 1 impl-1…16 + WB 5）
- **裁定依据**：[`tasks/capability-audit-rulings-workbuddy.md`](../tasks/capability-audit-rulings-workbuddy.md)（R1–R17）
- **派发记录**：[`tasks/capability-audit-wb-dispatch.md`](../tasks/capability-audit-wb-dispatch.md)
- **实现波次小结**：[`cap-audit-impl-wave1-summary.md`](cap-audit-impl-wave1-summary.md)

## 1. 文本批次矩阵

| 批次 | closeout | 要点 |
|------|----------|------|
| 1 | `cap-audit-batch1-closeout.md` | Profile/kernel/RFC-0007 §11.1.1/R4 台账 |
| 2 | `cap-audit-batch2-closeout.md` | 动词闭集、谓词、field-security |
| 3 | `cap-audit-batch3-closeout.md` | CEL 映射、reparent、median 模板、I18N warning |
| 3b | `cap-audit-batch3b-closeout.md` | 18 PAT active 零抛出对账 |
| 4.1–4.2 | `cap-audit-batch4-closeout.md` | 六 Pattern 档案 + reporting MUST（4.2b） |
| 4.3 | `cap-audit-batch4-3-closeout.md` | `spec/10` + RFC-0024 |
| 4.4 | `cap-audit-batch4-4-closeout.md` | `spec/09` + RFC-0027 |
| 4.5 | `cap-audit-batch4-5-closeout.md` | RFC-0025 Presentation draft |
| 4.6 | `cap-audit-batch4-6-closeout.md` | RFC-0026 分析轨 draft |
| 4.7 | `cap-audit-batch4-7-closeout.md` | `spec/06` §5.3 命名空间扩写 |
| 4.8 | `cap-audit-batch4-8-closeout.md` | RFC-0032 + `spec/07` §4.4 |

## 2. 实现波次 1（已合入 `integrate/sc-mini`）

详见 [`tasks/capability-audit-impl-wave1.md`](../tasks/capability-audit-impl-wave1.md)。摘要：

- **机制**：GAP-INFRA-6（§5.3.4.1）、GAP-INFRA-3（PAT/KERN/PROC 双向闸门 + PRES 分析码）
- **STALE-RPT 1–3**：mapping / RFC-0018 / PAT-RPT-028 前言
- **投影与 PAT**：auth_trim、Expand warning、batch3b WARN、PROC-003 reserved

## 3. 验收（lead / CI）

| 检查 | 结果 |
|------|------|
| `go test ./internal/diagnostic/...` | ✅（含 PAT/KERN/PROC status 闸门；2026-10-19 impl-16） |
| `go test ./internal/pattern/...` | 本机跑（代理超时环境可 skip） |
| `spec/09` + `spec/10` 存在 | ✅ |
| RFC-0024/0025/0026/0027/0032 在 `docs/rfcs/README.md` | ✅ |
| median 模板 | ✅ 批次 3（`median.query` = `AVG(_m._v)`） |

## 4. 仍 open（DECISION 表）

- **机制**：GAP-INFRA-2/5/7/8/9/10（INFRA-7 自 impl-17 起按族滚动）
- **陈旧**：STALE-INFRA-1…4、STALE-KERN-TYPES-3
- **owner**：DECISION §3 两枚章（机制包 / 陈旧包）仍待拍板

## 5. owner 闸门（波次 2 外）

- draft RFC **0025 / 0026 / 0032** 是否 `accepted` 并回写 `spec/`
- D-47 Q3 `cel_types`、RFC-0030 等 **明确不推翻** 项
