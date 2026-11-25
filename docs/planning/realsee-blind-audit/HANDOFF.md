# realsee 盲测交接（新会话从这里开始）

> **Doc-status:** plan
> **As-of:** 2026-11-24
> **Authority:** yes（仅限盲测的当前断点与工作位置；每个会话结束时覆盖更新，不超过 40 行）

## 1. 在哪里工作

| 用途 | 位置 |
|---|---|
| 盲测工作区（写 Business IR、判定表、数据） | `/Users/edo/Projects/software-compiler-worktrees/realsee-blind`，分支 `blind/realsee` |
| 被测编译器（只读，不提交） | `/Users/edo/Projects/software-compiler-worktrees/realsee-blind-scc-959afba/scc-pinned` |
| 真实输入（只读） | `/Users/edo/Projects/realsee`，提交 `f7b6552` |

不在 `integrate-sc-mini` worktree 做盲测。理由：那里有别的会话在 `templates/`、`docs/rfcs/`、`cmd/` 的未提交改动，在红线路径内。
本分支只允许写 `examples/realsee-blind/**` 与 `docs/planning/realsee-blind-audit/**`。进度只写本文件，不改 `PROGRESS.md`（避免两个分支冲突）；W3 结束后合回 `integrate/sc-mini`。
红线自检（每次提交前跑，输出必须为空）：`git diff --stat 959afba HEAD -- internal templates spec docs/rfcs patterns/registry`

## 2. 2026-11-24 会话做了什么

1. 历史过程文档 638 份打标签 `docs-archive-2026-11-24` 后移出工作树；索引 `docs/planning/ARCHIVE.md`。
2. 决策 D-52：BM Editor 改审查工具；逃生口走能力抽象加系统内编排；owner 对简报五问选 Q1A、Q2A、Q3B、Q4B、Q5A。路线图 `docs/planning/integrate-sc-mini/tasks/convergence-roadmap-2026-11-24.md`。
3. 盲测 W0 完成：权重表冻结（`PLAN.md` §9）；六批抽取经 WorkBuddy 交回；合并去重后分母 1,300 点、权重 2,055（`wb-closeout.W0.md`）。10% 独立复判分歧率 20.0%，门槛是「大于 20% 作废」，余量为零；分歧集中在 `permission` 类。

## 3. 下一步：W1（单会话统笔）

- 输入：`data/requirements.merged.jsonl` 里 `status=ok` 且 `dup_of` 为空的行。
- 输出：`examples/realsee-blind/business.ir.yaml`、`presentation.yaml`、`data/verdict.csv`。判定表每行带需求 id、桶（E、D、U、X）、`ladder` 列（只填 D、U）、realsee 证据、`scc-pinned validate` 或 `compile` 的实测输出。
- 顺序建议：先做 `AU` 一条流并跑通 `scc-pinned validate`，再做其余五条流。两周未出判定表 ⇒ 缩到一条单据流（简报 D6）。
- 写不出来的点记 U，不许改编译器，不许改需求描述。未经 W2 运行时断言，不得判 E。
- W1 之后：AI 首次通过率副指标（`PLAN.md` §9.1）；W2 容器只用 `scc-acceptance-php:8.4` 与 `mysql:8.0`，禁止拉取或构建镜像。

## 4. 等 owner 定

- 第一判被判与代码不符的 6 条是否更正（`REQ-PD-001`、`REQ-PD-015`、`REQ-PD-128`、`REQ-PD-144`、`REQ-PO-022`、`REQ-PT-045`）；批准后写 `data/amendments.md`。
- 是否接受 20.0% 的零余量通过；备选是对 `permission` 类再抽一轮复判。未回复前按「通过」推进，`permission` 类的 E 判定一律等 W2。

## 5. 派发 WorkBuddy

`docs/planning/integrate-sc-mini/scripts/workbuddy-cli.local.sh -y --permission-mode bypassPermissions --model deepseek-v4.1-flash -p "…"`（MCP 通道需要先登录；模型 ID 须小写）。
