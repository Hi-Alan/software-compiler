# S0-adr：写底座决策 ADR

- **依赖**：S0-worktree
- **性质**：纯文档。**写完后停下等人审**
- **规模**：小到中

## 背景

整合的全部基础决策已经和用户逐条确认过，记录在 `../00-decisions.md`。本任务把它整理成父项目正式的 ADR，并定下两个前缀。

## 必读

- `../00-decisions.md`（全文）
- `WT/docs/rfcs/README.md`：沿用父项目 RFC/ADR 的编号和格式惯例
- `WT/spec/06-processing-and-diagnostics.md`：诊断码命名空间

## 目标

1. 新建 `WT/docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md`。如果父项目已有编号惯例，按惯例编号。内容覆盖 `00-decisions.md` 的 §0–§10，每条决策写成"背景 / 决策 / 依据 / 后果"四段。
2. 在 ADR 里定下以下取值，写成"提议值"，交给人审：
   - WIRE 码族的前缀：保留 `WIRE-*`，还是改成 `PROJ-WIRE-*`？推荐保留 `WIRE-*`，在 DP 文档里注明它是 DP 码族的子段。
   - 父项目 `InteractionRule` 改名后的名字：推荐 `PatternInteraction`。
3. 在 `WT/docs/rfcs/README.md` 的索引里加一行。
4. 在 `SC/docs/archive/plans/merge-sc-into-parent.md` 的头部加一行：`> 已被 docs/integrate-into-parent/ 取代（2026-10-02）`。这是本计划中**唯一一次**对 SC 的写操作。

## 不做

- 改任何代码。
- 改 `theory/` 或 `spec/` 的规范正文。那些修订分散在各任务中，例如 S6a 修订 INTERACTION.md。
- 推翻或扩充 `00-decisions.md` 的决策。如果有异议，写进 ADR 的"待决问题"一节。

## 验收

- ADR 文件存在，§0–§10 都有对应章节；每个决策都能追溯到 `00-decisions.md` 的条目号。
- `rg -n "ADR-0001" WT/docs/rfcs/README.md` 有命中。
- 报告 `reports/S0-adr.md` 列出两项待人审的提议值。

## 停止条件

文档写完后停下，等用户审阅 ADR。用户批准之后，S1 和 S2a 才能开始。
