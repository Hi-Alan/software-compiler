# WB-1 · 能力审计 blocking 只读对账

- **日期**：2026-10-19（计划「先对账再派文本批」）
- **cwd**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **性质**：**只读**。不修改 `spec/`、`docs/rfcs/`、Go、registry、templates、conformance、golden。不写 `.workbuddy/memory/**`。
- **产出**：[`reports/capability-audit-disposition-2026-10-19.md`](../reports/capability-audit-disposition-2026-10-19.md)
- **交叉引用**：机器对账明细见 [`reports/cap-audit-index-reconciliation-2026-10-19.md`](../reports/cap-audit-index-reconciliation-2026-10-19.md)；D-47 见 [`reports/D47-q1-closeout.md`](../reports/D47-q1-closeout.md)。

## 输入（只读）

1. [`reports/sc-mini-capability-audit-2026-10-19/INDEX.md`](../reports/sc-mini-capability-audit-2026-10-19/INDEX.md) §3.1 + §4.1 blocking（31 条）
2. `DECISION-JOURNAL.md` D-47
3. 仓库**当前**文件（不得沿用审计快照行号）

## 处置档位（每条必选一档）

| 档位 | 含义 |
|------|------|
| `closed-by-D47` | D-47 Q1 文本收口已闭合，附 `文件:行号` |
| `closed-by-impl` | D-47 之后的能力审计实现/文本波次已闭合（closeout 名） |
| `text-s1` | 文档落后于已裁事实；只改文档，不增 MUST、不改号位 |
| `owner` | 须 owner 新裁（新 RFC 队列、改 Profile/代码、golden） |
| `frozen` | D-45 / D-47 Q3·Q5 / #23 / T2 等已明确不做或另轨 |

## 停止条件

- 同一结论两种检索（Grep 工具 + `/usr/bin/grep -E`）对不上 ⇒ 标 `owner`
- 不得 commit（除非 owner 指示）

## WorkBuddy 派发模板

```text
你在执行 integrate-sc-mini 计划的 WB-1 只读对账。
先读：
1. docs/planning/integrate-sc-mini/tasks/capability-audit-disposition.md
2. docs/planning/integrate-sc-mini/README.md §4–§5 纪律
3. reports/sc-mini-capability-audit-2026-10-19/INDEX.md §3.1 §4.1
只在 cwd 内写 reports/capability-audit-disposition-2026-10-19.md。
```

**执行记录**：2026-10-20 Cursor lead 按本单完成 disposition + 验收（与既有 `cap-audit-index-reconciliation` 对齐）；MCP WorkBuddy 未强制重跑。
