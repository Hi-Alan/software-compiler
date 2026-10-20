# 能力审计 · impl-28 closeout（STALE-INFRA-2 · 诊断码授权错位 hygiene）

- **日期**：2026-10-19
- **批次**：STALE-INFRA-2 / impl-28（选项 A）
- **执行**：WorkBuddy 主会话
- **依据**：[`DECISION-2026-10-19-index-mechanism-gaps.md`](DECISION-2026-10-19-index-mechanism-gaps.md) §2 推荐 **A**；
  [`CAP-INFRA-DIAG-CONF-review.md`](sc-mini-capability-audit-2026-10-19/CAP-INFRA-DIAG-CONF-review.md) STALE-INFRA-2 段；
  [`cap-audit-batch4-8-closeout.md`](cap-audit-batch4-8-closeout.md) §5（`CONF-*` 定性）；
  `docs/rfcs/RFC-0032-layered-conformance.md` §5

## 1. 事实基线（只读核对）

| 项 | 结论 | 证据 |
|----|------|------|
| 命名空间权威闭集 | `KERN`、`EXPR`、`PAT`、`CAP`、`ACT`、`PROC`、`PRES`、`PRES-PROJ`、`WIRE`、`I18N` 共 10 个前缀；授权以 §5.3.1 表为准 | `spec/06-processing-and-diagnostics.md:101-119` |
| `spec/07` 是否有 §5.3 | **无**。§5 只有 5.1 术语与 5.2 声明义务 | `spec/07-conformance.md:239-267` |
| `PROC-TRACE-001` 性质 | §5.3.6 明列为 BM Spec 条款号，与 `L1-*`/`L2-*` 同组，不是诊断码 | `spec/06-processing-and-diagnostics.md:218-229` |
| `CONF-*` 性质 | runner 结果码，Condition 由 `spec/07` §7 定义，不经 §5.1 结构化字段承载 | `spec/06-processing-and-diagnostics.md:225`；`spec/07-conformance.md:280-287` |
| `CONF-*` 发布通道 | 失败经 `confError(check, err)` 包成 `CONF-001 <check>: <err>`，随进程错误返回 | `internal/conformance/runner.go:1450-1452`（调用点如 `:141`、`:152`） |
| 计分/报告规则 | 四态 pass/fail/skip/not_run；`fail` 使本轮失败（`CONF-001`）；skip 的计数与 `required` 退出语义见 S1–S8 | `docs/rfcs/RFC-0032-layered-conformance.md` §5.1–§5.4 |

## 2. 交付

| 项 | 路径 | 行号 | 说明 |
|----|------|------|------|
| §1 命名空间闭集 | `docs/planning/integrate-sc-mini/code-mapping.md` | `25` | 授权源改为 `spec/06` §5.3.1；重列 10 前缀（补 `PRES-PROJ`、`I18N`）；保留 `WIRE` 的 ADR-0001 §15.1 与 `I18N` 的 RFC-0007 §11.9 例外说明 |
| §7.1 条款号标注 | `spec/06-processing-and-diagnostics.md` | `256-259` | 标题改为「（条款号 `PROC-TRACE-001`）」；标题下增 informative 句，声明其非诊断码、按 §5.3.6 排除且 MUST NOT 入机器码表 |
| §7 `CONF-*` 指针 | `spec/07-conformance.md` | `287` | 补 RFC-0032 §5 计分/报告指针；补 `confError` 发布通道的 informative 句；保留「不产出 `CONF-002`」事实 |
| DECISION 脚注 | `reports/DECISION-2026-10-19-index-mechanism-gaps.md` | `72` | STALE-INFRA-2 收口（选项 A、三处改动、未新建 §5.3、未改 Go） |
| DECISION 下一批 | 同上 | `85` | STALE-INFRA-2 移入已收口；陈旧项清零 |
| PROGRESS | `docs/planning/integrate-sc-mini/PROGRESS.md` | `43` | 「下一步」同步至 impl-28 |
| 本报告 | `reports/cap-audit-impl-28-closeout.md` | — | — |

**未改动**：`internal/**`、`cmd/**`、`conformance/**`、`schemas/**`、`templates/**`。未新建 `spec/07` §5.3，未 commit，未写 memory。

## 3. 关键判断

1. **不新建 `spec/07` §5.3**。`spec/07` §5 是 Extensions，其 5.1/5.2 已承载「能力扩展 vs 检查套件」；
   在 §5.1/5.2 之后插入 §5.3 会制造第二份 extension 法律，且与 STALE-INFRA-2 的实体（授权错位）无关。
   审计原文的「§5.3」是跨文档指代，按实体逐处修即可。
2. **闭集只在一处定义**。mapping §1 是 planning 文档，定位为「指向」而非「立法」：改后逐字列前缀，
   但授权句明确落到 §5.3.1。后续新增前缀时只改 §5.3.1，mapping 的列表漂移属于可接受的 informative 副本。
3. **`PROC-TRACE-001` 在标题就地标注**。仅靠 §5.3.6 的排除表不够——标题是读者遇到该字符串的第一处；
   在标题括号内写「条款号」并把排除规则放在紧邻的 informative 句，避免被当成码位。
4. **`CONF-*` 的规范定性仍留在 `spec/06` §5.3.6**。`spec/07` §7 只补两类事实：计分/报告规则指针
   （RFC-0032 §5）与现行发布通道（`confError`）。两者都是 informative，未新增 MUST，也未改变
   「`CONF-002` 零实现」的现状（batch4-8 §5 已登记）。

## 4. 验收

```sh
grep -n "§5.3.1 族登记表定义的闭集" docs/planning/integrate-sc-mini/code-mapping.md
# 25

grep -n "7.1 Traceability\|不属于 §5.3.1" spec/06-processing-and-diagnostics.md
# 256 / 259

grep -n "RFC-0032 §5\|confError" spec/07-conformance.md
# 180（§4.2 既有指针）/ 287（§7 新增，单行内两处）

grep -n "STALE-INFRA-2 授权错位已 hygiene\|STALE-INFRA-2（impl-28" \
  docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md
# 72 / 85

grep -c "^### 5.3" spec/07-conformance.md
# 0（确认未新建）

git status --short -- spec/06-processing-and-diagnostics.md spec/07-conformance.md \
  docs/planning/integrate-sc-mini/code-mapping.md \
  docs/planning/integrate-sc-mini/reports/DECISION-2026-10-19-index-mechanism-gaps.md \
  docs/planning/integrate-sc-mini/PROGRESS.md \
  docs/planning/integrate-sc-mini/reports/cap-audit-impl-28-closeout.md
# M / M / M / M / M / ??
```

## 5. 残余（不在本单范围）

1. **§5.3.6 末句与 `PROC-TRACE-*` 的措辞不完全自洽**：该句要求「条款号以 Level 前缀或章名开头」，
   而 `PROC-TRACE-001` 的首段是 `PROC`。排除表本身已明确其非诊断码，且 N1 使 `PROC-TRACE`
   不构成合法子段，故本批只在 §7.1 就地标注，未改 §5.3.6。若后续要消灭字面矛盾，应把该句改为
   「条款号以 Level 前缀、章名或本节已排除的形式开头」，属独立措辞批。
2. **`CONF-002` 仍零实现**：`spec/07` §7 保留 warning 条件，参考实现不产出；是否保留由 owner 定
   （batch4-8 §5 已登记，本批未改）。
3. **mapping §1 的闭集是副本**：机器可读真值仍是 `internal/diagnostic/codes.go` + `spec/06` §5.3.1；
   新增前缀时若只改 §5.3.1，mapping 会出现同型漂移。建议下一轮 code-drift 批加一条一致性 grep
   （从 §5.3.1 表提取前缀与 mapping §1 比对）。
