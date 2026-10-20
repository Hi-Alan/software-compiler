# 能力审计 · impl-35 closeout（RFC-0025 / 0026 / 0032 `draft` → `accepted`）

- **日期**：2026-10-19
- **批次**：波次 4 / impl-35（RFC 状态治理，S 面）
- **依据**：[`tasks/capability-audit-wb-prompt-impl-35.txt`](../tasks/capability-audit-wb-prompt-impl-35.txt)；
  [`tasks/capability-audit-wave4.md`](../tasks/capability-audit-wave4.md) 第 35 行；
  batch 4.5 / 4.6 / 4.8 已写的 `spec/` 指针
- **范围**：只改状态元数据与状态限定句；未改任何 Normative 条款实质，未改 Go / golden

## 1. 交付

| 文件 | 变更 | 行 |
|------|------|----|
| `docs/rfcs/RFC-0025-presentation-spec-x6.md` | `Status: draft → accepted`；Normative landing 改为指向 `spec/06 §5.3` / 阶段 B 落点 | 5、8 |
| 同上 | §5 方案 B、§7 章首、§7.4.2 实现状态、§9 符合性、§13 残余中的 draft 自限句 → accepted 表述 | 72、87、219、281、374 |
| `docs/rfcs/RFC-0026-analytics-track.md` | `Status: draft → accepted`；Normative landing 指向 `spec/03` / `spec/07`（待阶段 B） | 5、10 |
| 同上 | §5 状态注、§17 残余第 1 条 → accepted 表述 | 93、595 |
| `docs/rfcs/RFC-0032-layered-conformance.md` | `Status: draft → accepted`；Normative landing 改为「回写 spec 前不单独构成现行 MUST」 | 5、9 |
| 同上 | 读者注意、§7.1 与 RFC-0019 的关系、§14 两处「待 accepted」→「待阶段 B 回写」 | 36–38、270–271、421–422 |
| `docs/rfcs/README.md` | Index 三行 Status → accepted；规范落点台账三行 Status → accepted、落点标记 → `accepted 未吸收` | 38、39、41、80、81、83 |
| `spec/06-processing-and-diagnostics.md` | `PRES` 行：`draft；阶段 B 前…` → `accepted；阶段 B 回写前…` | 116 |
| `spec/07-conformance.md` | §4.2 计分指针、§4.4、§4.4.3、§4.5、§5 前的「draft」限定 → `accepted` + 「回写本节前」 | 180、206、239、293、341 |

## 2. 状态语义

三份 RFC 均只升到 **`accepted`**，不升 `implemented`。按
[`docs/rfcs/README.md`](../../../docs/rfcs/README.md) 的落点图例，`spec/` 尚未承载其完整
Normative 正文，故台账标记为 **accepted 未吸收**：

- 符合性声称**不得**引用这三份 RFC 的 Normative 条款；
- `spec/` 现有正文（`spec/06 §5.3`、`spec/07 §4.4/§4.5`）仍是唯一现行边界；
- 阶段 B 回写 `spec/` 后，才按「已收口」处理。

`accepted` 的含义是本轮**决策已冻结**，后续不再以 draft 身份讨论条款去留；实现与规范
吸收分开派发。

## 3. 验收

```bash
# 三份 RFC 与 spec 内不再有指向本单 RFC 的 draft 限定
grep -rn "RFC-0025\|RFC-0026\|RFC-0032" spec/ | grep -i draft
# (no output)

# README 三行
sed -n '38,41p;80,83p' docs/rfcs/README.md
# Index + 台账均为 accepted；台账落点标记为 accepted 未吸收
```

未执行：Go 测试、golden regen、全量 x6 —— 本单不触及代码与语料。

## 4. 残余 / 移交

1. **impl-36**：`status_consumer_test.go` 增 WIRE + PRES 全族双向闸门；`spec/06 §5.3.2`
   Informative 列表补 WIRE/PRES。见
   [`tasks/capability-audit-wb-prompt-impl-36.txt`](../tasks/capability-audit-wb-prompt-impl-36.txt)。
2. **阶段 B（未派）**：RFC-0025 的 `spec/06` 处理章（或 `spec/11`）、RFC-0026 的 `spec/03`
   分析轨小节与 `spec/07` 分析族定级、RFC-0032 的 Level 推导 / once-ABI / manifest /
   scenario / CLI 完整 MUST 回写。
3. **历史文档不改**：`reports/` 中 batch 4.5/4.6/4.8 与 impl-27/29/30 的「draft」是当时
   状态快照，保留原文；本 closeout 是其状态变更的权威说明。

## 5. 边界遵守

- 未改 Go、`conformance/**`、`templates/**`、golden；未 regen。
- 未改 RFC-0024 / 0027 等其他 draft；未改三份 RFC 的条款实质。
- 未 commit；未写入 `.workbuddy/memory/**`。
- 改动仅：三份 RFC、`docs/rfcs/README.md`、`spec/06`、`spec/07`、`PROGRESS.md`、
  `tasks/capability-audit-wb-dispatch.md`、本 closeout。
