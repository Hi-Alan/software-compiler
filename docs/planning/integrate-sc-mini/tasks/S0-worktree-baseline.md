# S0-worktree：建立迁移 worktree 并记录基线

- **依赖**：无
- **性质**：环境搭建，不改代码
- **规模**：小（< 1 小时）

## 背景

父项目主工作区 `PARENT` 在 S0 报告快照有 40 项未提交改动，已冻结，所有迁移在一个新的 git worktree 里进行。父项目里有两份尚未纳入版本控制的规划文档，后续 S1 要用到，需要复制进 worktree。

## 必读

- `../README.md` §2、§4
- `PARENT/docs/planning/2026-10-02-data-projection-two-layer-plan.md` 的 §6 Phase 0（其中记录了基线命令和 5 处已知失败）

## 目标

1. 在 `WT=/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini` 建立 worktree，分支为 `integrate/sc-mini`，基点为 `8a08cc8`。
2. 把以下内容带进 WT：
   - `PARENT/docs/planning/2026-10-02-data-projection-two-layer-plan.md`
   - `PARENT/docs/planning/2026-10-02-data-projection-plan-review.md`
   - 本目录 `SC/docs/integrate-into-parent/` 整体，复制到 `WT/docs/planning/integrate-sc-mini/`
3. 在 WT 中跑一遍基线并存档。

## 不做

- 对 PARENT 的任何写操作：`git stash`、`commit`、`checkout`、`reset`、`clean`，以及格式化。`git worktree add` 只会改动 `.git` 元数据，这是唯一允许的操作。
- 把 PARENT 中在途的改动带进 WT。
- 修复任何既有测试失败。

## 步骤

1. `git -C /Users/edo/Projects/software-compiler log -1 --format=%h`，确认 HEAD 是 `8a08cc8`。如果不是，停下来报告。
2. `mkdir -p /Users/edo/Projects/software-compiler-worktrees`
3. `git -C /Users/edo/Projects/software-compiler worktree add -b integrate/sc-mini /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini 8a08cc8`
4. 复制目标 2 中的文件（用 `cp`，不要用 `mv`）。
5. 在 WT 中运行，每条都把完整输出保存下来：
   - `go build ./...`
   - `go vet ./internal/...`
   - `go test ./... 2>&1 | tail -n 200`：记录失败的包和测试名。
   - `go build -o /tmp/scc-wt ./cmd/scc && /tmp/scc-wt conformance`
6. 写报告：`WT/docs/planning/integrate-sc-mini/reports/S0-worktree.md`。
7. 在 WT 中提交：`git add docs/planning && git commit -m "chore: import integration plans and baseline"`。

## 验收

- `git -C WT branch --show-current` 输出 `integrate/sc-mini`。
- `git -C PARENT status --short | wc -l` 与开始前相同（S0 快照为 40；重新操作时以前后清单及内容为准，不凭固定数量判断）。
- 报告中列出了 `go test` 的失败清单。预期是 5 处：
  - `internal/bir` 的 `TestPositiveSamplesValidate/lifecycle`；
  - `internal/pattern/registry_test.go` 中 4 处：KnownNames 期望 30、实得 28；PAT-002→003 两处；搜索合并 fixture 缺少必需 filter_operators 导致 PAT-SRCH-003 提前失败一处（不是码号漂移）。

  如果实际失败与这份清单不一致，在报告中如实记录，**以实测为准**作为后续基线。
- `scc conformance` 全绿。如果不是全绿，停下来报告，不要继续后续任务。

## 交付物

- WT worktree 和 `integrate/sc-mini` 分支
- `WT/docs/planning/integrate-sc-mini/`（含本计划和两份 DP 文档）
- `reports/S0-worktree.md`：基线数字（构建、vet、测试失败清单、conformance 结果）
