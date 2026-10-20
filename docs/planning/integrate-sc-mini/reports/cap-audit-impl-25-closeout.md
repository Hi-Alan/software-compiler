# 能力审计 · impl-25 closeout（GAP-INFRA-3 文档收口）

- **日期**：2026-10-19
- **批次**：GAP-INFRA-3 / impl-25（纯文档收口，S 面）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) GAP-INFRA-3 推荐 **A**；
  `spec/06` §5.3.2 D2–D5、§5.3.4.1 闸门示例
- **先例**：[`cap-audit-impl-9-closeout.md`](cap-audit-impl-9-closeout.md)（PAT）、
  [`cap-audit-impl-15-closeout.md`](cap-audit-impl-15-closeout.md)（KERN）、
  [`cap-audit-impl-16-closeout.md`](cap-audit-impl-16-closeout.md)（PROC）

## 1. 事实基线（只读核对）

| 项 | 结论 | 证据 |
|----|------|------|
| §5.3.2 立法 | D2/D3 给出 `active` ⇒ 有抛出点、`reserved` ⇒ 零抛出点；D4 要求双向机器闸门；D5 约束状态翻转 | `spec/06-processing-and-diagnostics.md:140-153` |
| Informative 现状 | 已列 `PAT`、`KERN`、`PROC`、`EXPR`、`CAP`、`ACT`、`I18N` 与 `PRES` 分析码双向闸门；剩余待补仅为 `WIRE` 与 `PRES` 非分析码 | `spec/06-processing-and-diagnostics.md:155-159` |
| 闸门示例 | 已列同一组族，并指向 `status_consumer_test.go`（PAT/KERN/PROC/EXPR/CAP/ACT/I18N）与 `analysis_codes_test.go`（PRES） | `spec/06-processing-and-diagnostics.md:201-204` |
| 是否仍需改 spec | **否**。impl-16 删除了「`PROC` 等族 SHOULD 补」，impl-20 把 I18N 纳入后现状句已一致；未发现「PROC/KERN 待补」残留 | 同上；本单 grep 见 §4 |
| 已施工范围 | PAT（impl-9）、KERN（impl-15）、PROC（impl-16）、PRES（既有分析码闸门） | 三份 closeout |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 事实列 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md:23` | 改为「§5.3.2 已立法；PAT/PRES/KERN/PROC + status 闸门已施工」 |
| 行下脚注 | 同上 `:31` | 改为「机制包默认 A 已收口（impl-9/15/16/25）」，保留码数/`PROC-003` 事实与 closeout 指针 |
| 收口清单 | 同上 `:77` | 由「GAP-INFRA-3 KERN+PROC（impl-15/16）」改为「GAP-INFRA-3 机制包默认 A（impl-9/15/16/25）」 |
| 本报告 | `reports/cap-audit-impl-25-closeout.md` | — |

## 3. 为什么本单不改 `spec/06`

任务条件是「若 Informative 仍写 PROC/KERN 待补，改一致」。核对结果是**已一致**：
informative 现状句只把 `WIRE` 与 `PRES` 非分析码列为待补，`KERN`/`PROC` 均已点名。
再改会与 impl-16 的收口结果重复，且可能误删 `WIRE`/`PRES` 的真实缺口，故不动 `spec/06`。

## 4. 验收 grep

```bash
# 1. 事实列与脚注
rg -n 'GAP-INFRA-3|机制包默认 A 已收口' docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md

# 2. spec/06 不再出现「PROC/KERN 待补」
rg -n 'PROC/KERN 待补|KERN/PROC 待补|PROC 等族 SHOULD 补' spec/06-processing-and-diagnostics.md
# expect: 无输出

# 3. Informative 仍只把 WIRE / PRES 非分析码列为待补
rg -n '其余码族（`WIRE` 及' spec/06-processing-and-diagnostics.md
# → :158
```

## 5. 边界遵守

- 未改 Go（含 `status_consumer_test.go`、`analysis_codes_test.go`、码表）。
- 未改 `spec/06`、未改码表、未改 conformance/golden。
- 未 commit；未写入 `.workbuddy/memory/**`。
- 改动仅 DECISION 报告与本 closeout。
