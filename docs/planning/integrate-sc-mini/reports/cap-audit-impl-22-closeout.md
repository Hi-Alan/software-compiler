# 能力审计 · impl-22 closeout（STALE-INFRA-3：`spec/08` §5 的 `DEPR-001` 建议句）

- **日期**：2026-10-19
- **范围**：`spec/08-versioning-and-evolution.md` §5（1 句）+ 决策表脚注/收口清单（纯文档，S 面）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) STALE-INFRA-3 选项 **A**（删或改建议句）
- **审计原文**：[`sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md:145-146`](sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md)

## 1. 事实基线（只读验收）

| 项 | 结论 | 证据 |
|----|------|------|
| 原文 | `spec/08` §5:123 写「弃用诊断码建议：`DEPR-001`（warning）」 | 改前读取 |
| 码表 | `DEPR-001` 从未注册；`DEPR` 不在锁步测试族列表 | `rg -n 'DEPR' internal/diagnostic/codes.go` → 零命中；`codes_lockstep_test.go:22-24` 九族不含 `DEPR` |
| 全仓引用 | Go / registry YAML / conformance / golden **零命中** | 仅 planning 审计与决策档出现字面量 |
| 既有定性 | `spec/06` §5.3.6:226 已声明 `DEPR-*` 为「未分配占位记号，登记前 MUST NOT 被实现引用」 | 4.7 文本批已立法 |
| 矛盾 | `spec/08` §5 的建议句**立法了一个不存在的码位**，与 `spec/06` §5.3.6 的禁令直接冲突 | 两份规范正文互斥 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| §5 建议句改写 | `spec/08-versioning-and-evolution.md:123` | 改为规范句：弃用提示 **MUST** 用已注册码族或条款号（`warning` 级），**MUST NOT** 引用未登记码位；`DEPR-*` 指回 `spec/06` §5.3.6 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md:62` | STALE-KERN-TYPES-3 脚注后追加「STALE-INFRA-3 已收口（impl-22）」 |
| 决策表收口清单 | 同上 `:73` | 「已收口」追加 impl-22 |
| 本报告 | `reports/cap-audit-impl-22-closeout.md` | — |

改后原文：

> 弃用提示 **MUST** 使用已注册码族或条款号（`warning` 级），**MUST NOT** 引用未登记码位；`DEPR-*` 是未分配占位记号，登记前不得引用（见 [06-processing-and-diagnostics.md §5.3.6](06-processing-and-diagnostics.md)）。

## 3. 为什么选「改」而不是「注册 Reserved」

- **注册会新增一个空码位**：`DEPR` 既不在锁步测试九族内，也无任何 author-facing 抛出需求；为一句建议句新增族与号，等于让规范追认一个虚构需求（YAGNI）。
- **改句能消除真矛盾**：STALE-INFRA-3 的病根不是「缺号」而是「正文自相矛盾」——`spec/06:226` 说未登记不得引用，`spec/08:123` 却点名一个号。改句后两者同向：都是「先登记、后引用」。
- **保留 `DEPR-*`（族形）而非删干净**：`spec/06` §5.3.6 的占位声明需要有正文侧的去处；保留族形并交叉引用，比在两个文件各写一段互不引用的规则更 DRY。
- **不删整节**：§5 的三条 Deprecation MUST（保留一个 MINOR、标注 `Deprecated since`、移除递增 MAJOR）与本次陈迹无关，删除属外扩。

## 4. 验收 grep

```bash
# 1. 规范正文不再出现具体码位（预期：仅 spec/08:123 的族形 DEPR-*）
rg -n 'DEPR-001' spec/
# → 零命中

# 2. 全仓字面量只剩 planning
rg -n 'DEPR-001' --glob '!node_modules'
# → 仅 docs/planning/**（决策表、审计原文、4.7 closeout、本批任务书）

# 3. 族形在规范内自洽：两处且互相引用
rg -n 'DEPR-' spec/
# → spec/06:226（占位声明）· spec/08:123（禁令 + 指回）

# 4. 码表未被触碰
rg -n 'DEPR' internal/
# → 零命中
```

## 5. 闸门

| 闸门 | 结果 |
|------|------|
| `go test ./internal/diagnostic` | **PASS**（1.288s；未改 Go，确认码表与锁步测试未受影响） |
| 文档改动范围 | `spec/08`（1 行）、决策表（脚注 + 收口清单）、本报告；无 `spec/06` 改动、无 Go/YAML/golden 改动 |

## 6. 未做

- 未注册 `DEPR-001` 或任何 `DEPR-*` 族号；未改 `internal/diagnostic/codes.go`。
- 未改 `spec/06` §5.3.6：其占位声明与本批新句一致，无需变更。
- 未改审计原文 `CAP-INFRA-DIAG-CONF-review.md:145-146` 与 4.7 closeout 的历史取证句（按原状保留）。
- 未 regen golden；未跑 conformance（纯文档）。
- 未 commit；未写入 `.workbuddy/memory/**`。
