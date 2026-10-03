# S0-adr：写底座决策 ADR

- **依赖**：S0-worktree、S3-0 报告获批
- **性质**：纯文档。**写完后停下等人审**
- **规模**：小到中

## 背景

整合的全部基础决策已经和用户逐条确认过，记录在 `../00-decisions.md`。本任务结合 S3-0 获批的实证盘点整理为正式 ADR，明确机制吸收与重新设计的范围，并定下两项命名。

## 必读

- `../00-decisions.md`（全文）
- `../reports/S3-0-estimate.md`：批准的输入契约、行为矩阵、目标差异与未决项
- `WT/docs/rfcs/README.md`：沿用父项目 RFC/ADR 的编号和格式惯例
- `WT/spec/06-processing-and-diagnostics.md`：诊断码命名空间

## 目标

1. 新建 `WT/docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md`。如果父项目已有编号惯例，按惯例编号。内容覆盖 `00-decisions.md` 的 §0–§12，每条决策写成"背景 / 决策 / 依据 / 后果"四段。
2. 在 ADR 里定下以下取值，写成"提议值"，交给人审：
   - WIRE 码族的前缀：保留 `WIRE-*`，还是改成 `PROJ-WIRE-*`？推荐保留 `WIRE-*`，在 DP 文档里注明它是 DP 码族的子段。
   - 父项目 `InteractionRule` 改名后的名字：推荐 `PatternInteraction`。
3. 在 `WT/docs/rfcs/README.md` 的索引里加一行。
4. 逐项引用 S3-0 的 CapIR 输入契约、跨 target 表达式/方言边界、分析独立消费契约及兼容清单；未决事项列出裁决和实现责任，不能以“只读 TIR”代替可移植性证明。
5. 在 WT 的 ADR 中注明旧计划已被本目录取代；SC 始终只读，不给 SC 中的旧计划写标注。

## 不做

- 改任何代码。
- 改 `theory/` 或 `spec/` 的规范正文。那些修订分散在各任务中，例如 S6a 修订 INTERACTION.md。
- 推翻或扩充 `00-decisions.md` 的决策。如果有异议，写进 ADR 的"待决问题"一节。

## 验收

- ADR 文件存在，§0–§12 都有对应章节；每个决策都能追溯到 `00-decisions.md` 的条目号。
- `rg -n "ADR-0001" WT/docs/rfcs/README.md` 有命中。
- 报告 `reports/S0-adr.md` 列出两项待人审的提议值。

## 停止条件

文档写完后停下，等用户审阅 ADR。用户批准之后，S1 和 S2a 才能开始。
