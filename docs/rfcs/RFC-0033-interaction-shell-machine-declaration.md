# RFC-0033 — Interaction Shell 机器声明与 Expand 落点

> **Doc-status:** snapshot
> **As-of:** 2026-11-11
> **Authority:** no（草案；`interaction.shell` 的机器声明尚未立法，元模型仍标 `unavailable`）

| 字段 | 值 |
|------|-----|
| 状态 | draft |
| 关闭 | interaction shell 无机器形态（BM Editor P0 `unavailable` 段） |

## 背景

`theory/INTERACTION.md` 与产品文档描述了 list-page / form-page / detail-page / modal / wizard 等 **interaction shell**，但当前：

- `prespec.View` 仅有 `interact[]`（跨槽关系），无 `interaction:` 字段；
- `patterns/interaction/` 索引覆盖的是 **interact kind**（三分法），不是页面壳；
- Expand 不产出 Frontend IR 的 `pages[].shell`。

BM Editor P0 在元模型中登记 `unavailable: interaction.shell`，避免 UI 静默缺项。

## 待决四问

### 1. Shell 是否成为数据？

**选项 A：** `patterns/interaction/shells/<name>.yaml` 与 `interact.yaml` 并列，壳与跨槽关系分离。

**选项 B：** 继续留在 theory / 作者指南，不进 registry。

**倾向（P0 无实现）：** 若壳要进入 Editor 闭集，必须选 A，并配 `internal/presentation/shell_lockstep_test.go`。

### 2. `prespec.View` 字段关系

若引入 `interaction:`（壳）与既有 `interact:`（跨槽）：

- `interaction` MUST 描述**单页操作流壳**（步骤、主操作区布局语义）；
- `interact` MUST 描述**槽间关系**（reveal / disable / filter-linkage 等）；
- 二者 MUST NOT 用同一键表达同一语义（避免 RFC-0011 三分法漂移）。

### 3. Expand 落点

- **layout** 管几何区域树（`patterns/presentation/layout.yaml` 已 lockstep）；
- **shell** 管操作流与页面级 UX 契约（导航、主/副操作、wizard 步进）；
- Frontend IR 候选：`pages[].shell` + `pages[].layout_ref`，由 renderer 分工解释。

### 4. 未入库 shell 的扩展登记

与 Pattern 相同纪律：**声明 + 执行 + lockstep**。未入库壳不得被 Editor 列为可选项。

## P0 范围

本 RFC **仅登记问题与选项**；不修改 `prespec`、不新增 YAML、不改 Expand。

## 参考

- [RFC-0011](RFC-0011-pattern-presentation-defaults-and-interaction.md) §0 — interact 索引形态
- [patterns/interaction/interact.yaml](../../patterns/interaction/interact.yaml)
- `internal/metamodel/metamodel.go` — `unavailable` 段
