# 能力审计 · impl-24 closeout（GAP-INFRA-10：作者面 CLI 闭集）

- **日期**：2026-10-19
- **范围**：`README.md` 新增一节（纯文档，S 面）+ 决策表脚注/收口清单 + 本报告
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) GAP-INFRA-10 选项 **B**（仅 README）
- **审计原文**：[`sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md:136-140`](sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md)

## 1. 事实基线（只读验收）

| 项 | 结论 | 证据 |
|----|------|------|
| 子命令闭集 | switch 分支共 10 项：`compile` / `validate` / `normalize` / `actions` / `analytics` / `i18n` / `codes` / `version` / `conformance` / `help`（`-h`/`--help` 同支）；`i18n` 只接受 `scaffold` | `cmd/scc/main.go:25-225`；`cmd/scc/main.go:177-181` |
| 帮助文本 | usage 与 switch 一致（`help` 为隐式入口），并列出可用 backend/frontend | `cmd/scc/main.go:228-269` |
| 规范落点 | `spec/` 只把 `scc conformance` 写成 Profile 入口 | `spec/level-1-profile.md:207-208`；`spec/07-conformance.md:110-111` |
| 其余入口的定位 | RFC-0032 §10 明写「其余子命令是参考实现的便利入口，不是作者面契约」 | `docs/rfcs/RFC-0032-layered-conformance.md:339-354` |
| 原缺口 | 作者面 CLI 集合无任何规范或入口文档界定，输出形态只存在于 Go 与 `--help` | 审计原文 `:136-140` |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 新增小节 | `README.md:59-78` | 「作者面 CLI 闭集（informative）」：10 行表（子命令 + 一句用途） |
| normative 指针 | `README.md:77-78` | 指向 `spec/07-conformance.md` §4（测试原则与分层）、§5（扩展）；声明本表不改变义务 |
| 决策表脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md:66` | GAP-INFRA-10 行下补「已收口（impl-24，选项 B）」 |
| 决策表收口清单 | 同上 `:77` | 「已收口」追加 GAP-INFRA-10（impl-24） |
| 本报告 | `reports/cap-audit-impl-24-closeout.md` | — |

表内条目与源码逐项对应：`compile`（`main.go:26-107`）· `validate`（`:108-125`）·
`normalize`（`:126-148`）· `actions`（`:149-174`）· `analytics`（`:175-176`、
`analytics.go:51`）· `i18n scaffold`（`:177-181`、`i18n.go:25`）· `conformance`
（`:188-220`）· `codes`（`:182-183`）· `version`（`:184-187`）· `help`（`:221-222`）。

## 3. 为什么选 B 而不是 A

- **B 的定位**：缺口是「作者面集合无人界定」，不是「`conformance` 契约缺失」——后者的参数、
  退出码与输出已在 RFC-0032 §10 有最小契约（C1–C6），`spec/07` §4/§5 也已引用入口。
  把其余 9 个便利子命令写进 `spec/07` 会把实现便利面升格为规范性义务，反而制造维护债。
- **不选 A**：A 要求在 `spec/07` 或 MVP 文档列闭集并补 smoke。smoke 会把「子命令存在」
  变成必须长期跟进的回归面，而审计原文的最小 MUST 第 (1) 条允许「若声明为非契约，GAP 关闭
  并记录」。B 正好走这条出口，且不改任何规范性文本。
- **不选 C**：defer 不会消除歧义；README 是作者与 Agent 的第一入口，成本最低。
- **边界**：本批不新增 `spec/07` MUST、不注册新码、不改 Go、不改 conformance 套件；
  `scc conformance` 的 normative 契约仍以 `spec/07` §4/§5 与 RFC-0032 §10 为准。

## 4. 验收 grep

```bash
# 1. README 小节存在且表含 10 个子命令
rg -n '作者面 CLI 闭集|^\| `scc ' README.md
# → :59 标题 + :65-74 十行

# 2. normative 指针存在
rg -n 'normative 的符合性契约见' README.md
# → :77

# 3. 决策表脚注与收口清单
rg -n 'GAP-INFRA-10' docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md
# → :29 决策行 + :66 收口脚注 + :77 收口清单
```

## 5. 闸门

| 闸门 | 结果 |
|------|------|
| 文档改动范围 | `README.md`（1 节）、决策表（脚注 + 收口清单）、本报告；无 `spec/` 改动、无 Go/YAML/golden 改动 |
| 子命令清单真实性 | 逐项对照 `cmd/scc/main.go` switch 与 usage，10 项无遗漏、无杜撰 |
| 指针有效性 | `spec/07-conformance.md` §4/§5 存在且确为符合性测试与扩展条款所在地 |
| Go 测试 | 未运行（纯文档改动，无代码路径变更） |

## 6. 未做

- 未新增 `spec/07` MUST 或任何规范性条款；未改 `spec/07` 正文。
- 未补 smoke、未改 conformance 套件、未改 Go。
- 未改审计原文 `CAP-INFRA-DIAG-CONF-review.md:136-140` 的历史取证句。
- 未 commit；未写入 `.workbuddy/memory/**`。
