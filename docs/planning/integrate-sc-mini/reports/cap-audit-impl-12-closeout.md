# 能力审计 · impl-12 closeout（STALE-RPT-1 映射 hygiene）

- **日期**：2026-10-19
- **范围**：`WRN-003` → `PAT-RPT-WARN-002` 映射行（S 面，纯 planning 文档）
- **执行**：WorkBuddy 主会话

## 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 映射行 hygiene | `docs/planning/integrate-sc-mini/code-mapping.md` §4.14 | `WRN-003` 处置「映射」→「暂不迁移」，父项目码 `PAT-RPT-WARN-002` → `—`，说明列补理由；与同节 WRN-001/002/004–007 同形 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` §2 | STALE-RPT-1 行下补一句「映射已 hygiene」，指向本报告 |
| pending 收口 | `reports/code-drift-resolution.md` §4 #6 | 标记 ✅，沿用同表 #1 的删除线写法 |
| 本报告 | `reports/cap-audit-impl-12-closeout.md` | — |

## 处置理由（含对派发措辞的一处修正）

派发令给的理由是「父项目 check 依赖 PS layout；本仓无消费面」。**前半句在今日代码上不成立**：PS layout 已在 S6a 批次 2 落地（`internal/prespec/types.go:69` 的 `View.Layout`、`LayoutDecl` / `LayoutBlock` 全套）。按原句直写会留下一个可被下批一眼推翻的陈述，故改为精确版：

1. 该检查依赖的是 **layout block → metric 的引用关系**，而非 layout 本身存在。
2. 本仓明确**不给 block 命名度量**：`schemas/presentation.spec.schema.yaml:608` 规定 stat-bar / breakdown-table「name NOTHING」，其度量归 reporting pattern；`LayoutBlock.Params`（`internal/prespec/types.go:245-259`）只是按 kind 透传，layout pass 不读。
3. 因此「metric 是否被某 block 引用」在本仓**没有可枚举的引用面**——条件的一端按设计不存在，与 `WRN-002`（interact 壳缺失）、`WRN-005`（filter-bar 缺失）同型，判「暂不迁移」。

## 为什么不选另两支

- **不注册 `PAT-RPT-WARN-002`（选项 B）**：Reserved 的前提是「语义仍需保留」。本仓不存在「block 引用 metric」这一声明面，注册等于给写不出来的检查留号位——`code-drift-resolution.md` §6.1 已把这条判据定为先例（同族 `PAT-WARN-001/002/003` 三条全判 B）。
- **不删整行（选项 A 的字面写法）**：映射表是追溯面。同节其余 6 行（含已归零的 `WRN-001/002/004–007`）都保留行、只改处置与说明；删行会让「`WRN-003` 去哪了」重新成为一次考古。**撤掉映射**（父项目码置 `—`）已达成选项 A 的实质，行保留只为止损可读性。决策表脚注已写明这层差异。

## 验收

```bash
# 1. 码表零命中（同族 001 仍在，且有 raiser）
grep -n 'PAT-RPT-WARN' internal/diagnostic/codes.go
# → 仅 :186 PAT-RPT-WARN-001（StatusActive）
grep -rn 'PAT-RPT-WARN-001' --include='*.go' internal cmd
# → internal/pattern/reporting.go:239 有 raiser

# 2. 全仓命中只剩 planning 文字（映射行历史注记 + 审计/决策记录）
grep -rn 'PAT-RPT-WARN-002' --exclude-dir=.git .
# → code-mapping.md:420（已改「暂不迁移」）、DECISION、INDEX、CAP-REPORT-ANALYTICS-review、
#   code-drift-resolution、S3D-PROGRESS、任务书副本；internal/cmd 零命中

# 3. §4.14 处置列同形
grep -n '^| `WRN-00' docs/planning/integrate-sc-mini/code-mapping.md
# → 7 行处置列均为「暂不迁移」，父项目码列均为「—」
```

| 闸门 | 结果 |
|---|---|
| `go test ./internal/diagnostic` | **PASS**（0.825s） |

## 未做

- 未注册任何新码；未改 Go；未 regen golden；未 commit。
- 未动 `.workbuddy/memory/**`。
- 未处理同表其余待议项（`BIR-033/034/035` 即 `KERN-023/024/025` 的转 Reserved 与否，仍在 `code-drift-resolution.md` §4 #2，需 owner 定调）。
- 若将来 reporting pattern 的度量允许被 layout block 直接点名，本条须重估——届时不是「补注册」，而是先确认 schema 是否要新增该声明面。
