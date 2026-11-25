# 过程文档归档索引

> **Doc-status:** living-spec
> **As-of:** 2026-11-24
> **Authority:** yes（仅限「已移出工作树的过程文档在哪、怎么取回」；不对其内容的现行有效性负责）

2026-11-24 起，历史过程文档不再留在工作树里。它们完整保存在 git 标签 `docs-archive-2026-11-24`（提交 `90b5324`）中。依据：`integrate-sc-mini/DECISION-JOURNAL.md` 的 D-52。

## 1. 约定

- 仓库里任何指向 `docs/planning/integrate-sc-mini/reports/…`、`…/tasks/…`、`PROGRESS-ARCHIVE-*.md` 或 §3 所列路径的引用，若工作树里找不到该文件，就到标签里取。规范、RFC、代码注释中的这类引用未逐个改写。
- 已归档文档是当时的快照。判断当前实现状态时不得以它们为依据，以代码和测试为准。
- 新的归档批次另打标签，并在 §3 追加一行；不改写旧标签。

## 2. 取回方法

```bash
# 看单个文件
git show docs-archive-2026-11-24:docs/planning/integrate-sc-mini/reports/S3d-gin-t2.md

# 列目录
git ls-tree -r --name-only docs-archive-2026-11-24 -- docs/planning/integrate-sc-mini/reports | less

# 在归档里全文检索
git grep -n "关键词" docs-archive-2026-11-24 -- docs/planning

# 把整批取到临时目录（不影响工作树）
git worktree add /tmp/scc-docs-archive docs-archive-2026-11-24
```

## 3. 已移出工作树的内容（标签 `docs-archive-2026-11-24`）

行数按 `git diff --numstat` 的文本行计；`reports/` 另有 38 个二进制文件（截图等）不计行。

| 路径 | 文件数 | 行数 | 内容 |
|---|---|---|---|
| `docs/planning/integrate-sc-mini/reports/` | 493 | 80,020 | 各轮批次报告、审计、决策简报、证据 |
| `docs/planning/integrate-sc-mini/tasks/` | 108 | 3,850 | 任务单与派发提示词 |
| `docs/planning/integrate-sc-mini/PROGRESS-ARCHIVE-*.md` 等顶层 21 份、`docs/planning/phase1-production-readiness.md`、`docs/审查-2026-07-28.md`、`docs/审查-pattern提案-2026-08-19/`、`docs/spec-2026-07-28.md`、`docs/progress-2026-08-03.md`、`docs/patterns/pattern-review-2026-08-25.md`、`docs/mvp/document-consistency-report.md` | 34 | 14,346 | 轮次日志归档、早期计划与快照审查 |

顶层 21 份指：`PROGRESS-ARCHIVE-*.md` 七份、`S3D-PROGRESS.md`、`R6-dispatch.md`、`R6-summary.md`、`R7-summary.md`、`R8-B-batch-decision.md`、`R8-pending-decisions.md`、`R9-decision2-itemized.md`、`00-errata-2026-10-03.md`、`00-decision-*.md` 三份、`2026-10-02-data-projection-*.md` 两份。

标签里的 `PROGRESS.md` 与 `gap.md` 是瘦身前的完整版本。

## 4. 被引用最多的报告

规范、RFC、代码注释中引用次数最多的几份，路径前缀均为 `docs/planning/integrate-sc-mini/`：

| 文件 | 主题 |
|---|---|
| `reports/R27c-temporal-runtime-evidence.md` | 时态类型的运行时证据 |
| `reports/S3d-gin-t2.md` | gin 目标的运行时场景缺口 |
| `reports/S3-0-decisions.md`、`reports/S3-0-estimate.md` | S3 阶段的裁决与盘点 |
| `reports/R11-presentation-gamma.md` | 呈现接线 |
| `reports/GAP-001-acceptance-runner.md` | 生成应用验收入口 |
| `reports/S3a-2.md` | lifecycle 终态与字段规则落地 |
| `reports/image-env-audit-2026-10-08.md` | 容器镜像白名单 |

## 5. 仍在工作树里的过程文档

| 文件 | 用途 |
|---|---|
| `integrate-sc-mini/PROGRESS.md` | 当前断点与判据 |
| `integrate-sc-mini/DECISION-JOURNAL.md`、`00-decisions.md` | 决策台账与已定决策 |
| `integrate-sc-mini/OPEN-QUESTIONS.md` | 攒批待裁 |
| `integrate-sc-mini/code-mapping.md` | 诊断码映射；`internal/diagnostic/analysis_codes_test.go` 直接读取 |
| `integrate-sc-mini/reports/DECISION-2026-11-24-convergence.md` | 当前待裁简报 |
| `integrate-sc-mini/tasks/convergence-roadmap-2026-11-24.md` | 当前路线图 |
| `integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/` 的 `INDEX.md`、`CAP-PERM-review.md`、`CAP-PRESENT-review.md` | `spec/09`、`spec/11`、`spec/12` 用 Markdown 链接指向它们；`internal/conformance/spec_quality_test.go` 的 `TestSpecMarkdownLinksResolve` 要求链接可解析。该目录其余文件已移出 |
| `realsee-blind-audit/` | 路线图 P1 的输入 |
