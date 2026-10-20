# 能力审计 · 实现波次 1

**文本阶段**：[`cap-audit-text-phase-closeout.md`](../reports/cap-audit-text-phase-closeout.md)

| 项 | 状态 | closeout |
|----|------|----------|
| P0 auth_trimmed | ✅ Cursor | `cap-audit-impl-1-closeout.md` |
| P0 PRES-015 | ✅（commit 7887b08） | — |
| P1 PROC-003 | ✅ reserved | `cap-audit-impl-2-closeout.md` |
| P1 重复 path-less | ✅ | `cap-audit-impl-3-closeout.md` |
| P1 EXPR-PROJ-001 | ✅（D-47 Q1 / spec/04 error） | 勿重复 |
| P2 PAT 双向测试 | ✅ | `cap-audit-impl-4-closeout.md` |
| P2 Expand warning 通道 | ✅ Cursor 波次 2 | `cap-audit-impl-6-closeout.md` |
| P2 batch3b 剩余 PAT-WARN | ✅ Cursor 波次 3 | `cap-audit-impl-7-closeout.md` |
| P0 auth_trim lower 对齐 | ✅ Cursor impl-8 | `cap-audit-impl-8-closeout.md` |
| P2 PAT 双向诊断闸门 | ✅ Cursor impl-9 | `cap-audit-impl-9-closeout.md` |
| owner INDEX 机制 GAP 决策包 | ✅ Cursor impl-10 | `DECISION-2026-10-19-index-mechanism-gaps.md` |
| GAP-INFRA-6 severity×符合性 | ✅ WB impl-11 | `cap-audit-impl-11-closeout.md` |
| STALE-RPT-1 映射 hygiene | ✅ WB impl-12 | `cap-audit-impl-12-closeout.md` |
| STALE-RPT-2 RFC-0018 §9.1 勘误 | ✅ WB impl-13 | `cap-audit-impl-13-closeout.md` |
| STALE-RPT-3 mapping 前言 hygiene | ✅ WB impl-14 | `cap-audit-impl-14-closeout.md` |
| GAP-INFRA-3 KERN 双向闸门 | ✅ WB impl-15 | `cap-audit-impl-15-closeout.md` |
| GAP-INFRA-3 PROC 双向闸门 | ✅ WB impl-16 | `cap-audit-impl-16-closeout.md` |
| GAP-INFRA-7 EXPR 双向闸门 | ✅ WB impl-17 | `cap-audit-impl-17-closeout.md` |
| GAP-INFRA-7 CAP 双向闸门 | ✅ WB impl-18 | `cap-audit-impl-18-closeout.md` |
| GAP-INFRA-7 ACT 双向闸门 | ✅ WB impl-19 | `cap-audit-impl-19-closeout.md` |
| GAP-INFRA-7 I18N 双向闸门 | ⏳ WB impl-20 | `capability-audit-wb-prompt-impl-20.txt` |
| P2 RFC-0032 not_run/runner | ✅ WB impl-5 | `cap-audit-impl-5-closeout.md` |

**波次 1 小结（2026-10-19）**：[`cap-audit-impl-wave1-summary.md`](../reports/cap-audit-impl-wave1-summary.md) — STALE-RPT 1–3 与 GAP-INFRA-3/6 已收口；**波次 2** 入口 GAP-INFRA-7（EXPR 起）。

**WorkBuddy CLI（本机）**：

```bash
docs/planning/integrate-sc-mini/scripts/workbuddy-cli.local.sh -y --permission-mode bypassPermissions --model Deepseek-V4.1-Flash \
  -p "$(cat docs/planning/integrate-sc-mini/tasks/capability-audit-wb-prompt-impl-17.txt)"
```
