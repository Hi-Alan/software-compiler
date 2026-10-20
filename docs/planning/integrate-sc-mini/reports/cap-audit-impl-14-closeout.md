# 能力审计 · impl-14 closeout（STALE-RPT-3：`code-mapping.md` 前言 hygiene）

- **日期**：2026-10-19
- **范围**：`code-mapping.md` §4.9 与文首状态指针（纯 planning 文档，S 面）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) STALE-RPT-3 推荐 A（与 `spec/06` §5.3 同步一句）

## 1. 事实基线（只读验收）

| 项 | 结论 | 证据 |
|----|------|------|
| 码表状态 | `PAT-RPT-028` 为 `StatusActive` | `internal/diagnostic/codes.go:185` |
| 抛出点 | `reportingL1Diags` 在 L1 抛出；构造函数 `rpt028` | `internal/projection/reporting.go:24`、`:92` |
| 负例 | `rpt.028_l1_pruned_metric_field`（`write_only` 字段被聚合）`expect_codes: [PAT-RPT-028]` | `conformance/extensions/reporting.x6/manifest.yaml:375,390` |
| 过期文本 | §4.9 前言与新增检查表各一处 reserved 过期注记（原文见审计 STALE-RPT-03） | 修订前 `code-mapping.md:266,302` |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| §4.9 前言 | `docs/planning/integrate-sc-mini/code-mapping.md:267` | `PAT-RPT-028` 注记改为「S4-B 阶段 B3 已接线，码表 active；负例 `conformance/extensions/reporting.x6`」 |
| 新增检查表行 | 同上 `:303` | 出处列改为「RFC-0018 §10；`codes.go` 为 active，抛出点 `internal/projection/reporting.go`」 |
| 文首状态指针 | 同上 `:6` | 新增一句：`active`/`reserved` 真值以 `internal/diagnostic/codes.go` 为准，纪律见 `spec/06` §5.3.2；不复制 D2–D4 全文 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` §2 | STALE-RPT-3 行下补「映射前言已 hygiene」，指向本报告；§3「已收口」清单同步 |
| 进度索引 | `PROGRESS.md`、`tasks/capability-audit-wb-dispatch.md`、`tasks/capability-audit-impl-wave1.md` | impl-14 状态由「派发中」改为已收口 |
| 本报告 | `reports/cap-audit-impl-14-closeout.md` | — |

## 3. 为什么只改映射而不动规范/代码

- 码表与抛出点已经一致（`active` + 有 raiser + 有负例），冲突只在 planning 层的**过期注记**。修订映射即恢复三处口径一致，不需要改 `spec/06`、不需要注册新码、不需要改 Go。
- 状态语义（D2/D3 双向闸门、active/reserved 的定义）已由 `spec/06` §5.3.2 单点立法；本表只留指针，避免第二份规范副本再次漂移（同 GAP-INFRA-2 的单一 normative 原则）。

## 4. 验收 grep

```bash
# 1. planning 层（本表与 tasks）不再出现过期字符串；仅审计原文保留
rg -n 'B3 .{0,4}reserved' docs/planning/integrate-sc-mini
# → 仅 reports/sc-mini-capability-audit-2026-10-19/CAP-REPORT-ANALYTICS-review.md:80,114
#   （审计取证原文，按「历史来源不改」保留）
#   code-mapping.md、tasks/、本报告均零命中

# 2. 映射表两处新口径
rg -n 'PAT-RPT-028' docs/planning/integrate-sc-mini/code-mapping.md
# → :267 前言（B3 已接线、码表 active、负例 reporting.x6）
#   :303 表行（codes.go active；抛出点 internal/projection/reporting.go）

# 3. 文首指针存在且唯一
rg -n '状态真值' docs/planning/integrate-sc-mini/code-mapping.md
# → :6（单句，指向 codes.go + spec/06 §5.3.2）

# 4. 码表与抛出点（只读复核）
rg -n 'PAT-RPT-028' internal/diagnostic/codes.go internal/projection/reporting.go
# → codes.go:185 StatusActive；reporting.go:391 注释（构造函数 :92 引用该码）
```

## 5. 闸门

| 闸门 | 结果 |
|------|------|
| `go test ./internal/diagnostic` | **PASS**（0.829s；未改 Go，仅确认码表未受影响） |
| 文档改动范围 | 4 个 Markdown（映射表、决策表、进度索引 2 份、本报告）；无 YAML/Go/registry 改动 |

## 6. 未做

- 未注册新码；未改 Go；未 regen golden；未 commit。
- 未动 `.workbuddy/memory/**`、`templates/*/target.yaml` 的 `cel_types`。
- 未改审计原文 `CAP-REPORT-ANALYTICS-review.md` 中的历史取证句。
- 未处理同表其余项（GAP-INFRA-3、STALE-INFRA、STALE-KERN-TYPES-3 等）。
