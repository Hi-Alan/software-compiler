# 能力审计 · 文本阶段总收口（批次 1–4.8 + WB 3b/4.2b）

- **日期**：2026-10-19
- **裁定依据**：[`tasks/capability-audit-rulings-workbuddy.md`](../tasks/capability-audit-rulings-workbuddy.md)（R1–R17）
- **派发记录**：[`tasks/capability-audit-wb-dispatch.md`](../tasks/capability-audit-wb-dispatch.md)
- **性质**：规范 / draft RFC / 部分 Go（批次 1–3、3b）；**未 commit**（除非 owner 指示）

## 1. 已完成矩阵

| 批次 | closeout | 要点 |
|------|----------|------|
| 1 | `cap-audit-batch1-closeout.md` | Profile/kernel/RFC-0007 §11.1.1/R4 台账 |
| 2 | `cap-audit-batch2-closeout.md` | 动词闭集、谓词、field-security |
| 3 | `cap-audit-batch3-closeout.md` | CEL 映射、reparent、median 模板、I18N warning |
| 3b | `cap-audit-batch3b-closeout.md` | 18 PAT active 零抛出对账 |
| 4.1–4.2 | `cap-audit-batch4-closeout.md` | 六 Pattern 档案 + reporting MUST（4.2b） |
| 4.3 | `cap-audit-batch4-3-closeout.md` | `spec/10` + RFC-0024 |
| 4.4 | `cap-audit-batch4-4-closeout.md` | `spec/09` + RFC-0027 |
| 4.5 | `cap-audit-batch4-5-closeout.md` | RFC-0025 Presentation draft |
| 4.6 | `cap-audit-batch4-6-closeout.md` | RFC-0026 分析轨 draft |
| 4.7 | `cap-audit-batch4-7-closeout.md` | `spec/06` §5.3 命名空间扩写 |
| 4.8 | `cap-audit-batch4-8-closeout.md` | RFC-0032 + `spec/07` §4.4 |

## 2. 验收（lead）

| 检查 | 结果 |
|------|------|
| `go test ./internal/diagnostic/...` | ✅ 通过（2026-10-19 Cursor） |
| `go test ./internal/pattern/...` | ⏳ 本环境 `proxy.golang.org` 超时；**请本机**跑全量 |
| `spec/09` + `spec/10` 存在 | ✅ |
| RFC-0024/0025/0026/0027/0032 在 `docs/rfcs/README.md` | ✅ |
| median 模板无空集 COALESCE | ✅ 批次 3 已改（`templates/*/target.yaml` `median.query` 为 `AVG(_m._v)`） |

## 3. 实现阶段入口

见 [`tasks/capability-audit-impl-wave1.md`](../tasks/capability-audit-impl-wave1.md)（按 R 与 INDEX blocking 排序，**未派工**）。

## 4. owner 闸门（文本阶段外）

- draft RFC **0025 / 0026 / 0032** 是否 `accepted` 并回写 `spec/`
- D-47 Q3 `cel_types`、RFC-0030 等 **明确不推翻** 项
- 是否允许本阶段改动 **commit**（当前工作区大量未提交）
