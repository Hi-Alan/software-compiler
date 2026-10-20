# 能力审计批次 4 closeout

- **日期**：2026-10-19

## 4.1 六个无档案 Pattern

- **完成**：`attachment` / `crud-behaviors` / `reporting` / `search` / `validation` / `webhook` 补 `docs/patterns/*.md` + `spec/03` §3.3 六行。

## 4.2 reporting 落点

- **状态：完成（文本批）**。
- `spec/03-patterns.md`
  - §2.2 增 Level 2 可选 `reporting` 参数签名；§3.1 参数约束行改为「Level 2 MUST（可选 Pattern 以接受为前提）」。
  - §3.3 `reporting` 行改为 **Specified（Level 2 可选）**，指向 §4.2 与 Profile §5.2。
  - 新增 §4.2：metrics/ranges/dimensions/breakdowns 的规范性展开摘要，覆盖 agg 闭集与 `count`/`field`、类型门、`date_field`、metric filter 闭集、ranges 闭集与 offset、跨宿主同名 range 恒等、dimensions 三模式与 via/bucket、breakdown 同宿主引用、CEL expression 投影闸门；逐条绑定 `PAT-RPT-*` / `EXPR-PROJ-001`。
  - §7 增 `reporting`（Level 2 可选）符合性行；原「其他 Pattern」改为 §4.3。
- `spec/level-2-profile.md`
  - §1 增 `reporting` 为 **Level 2 optional surface**（不在 §1 的 closed Core 集内；接受即须符合 §5.2）。
  - §5 改为「Lifecycle and reporting」：§5.1 保留 `L2-LIFE-001`；§5.2 新增 `L2-RPT-001..005` MUST——可选面、L1 读投影（`PAT-RPT-028`）、聚合空集与结果形状（含仅闭集维度补零、NULL 键 → `""`）、请求面 L3 预留、`reporting.x6` 可执行闸门。
- `patterns/registry/reporting.yaml`
  - `normative_status: level-2-proposed` → `specified`；`updated_at` → `2026-10-19`。`conformance_level: optional` 保持。
  - `metric_def` / `range_def` / `dimension_def` / `breakdown_def` 补 `label` 键，与 `internal/pattern/reporting.go` 的 `Label` 字段及 RFC-0018 示例对齐。
- `docs/patterns/reporting.md`
  - 状态由 `specified-draft` 改为 `specified`，规范指针由 §3.3 改为 §4.2 / Profile §5.2。
- **对照 `internal/pattern/reporting.go`**：参数闭集、agg/field 组合门（`PAT-RPT-003/007/009/010`）、`date_field` 系统锚点（`008`）、metric filter 九 op（`011`）、ranges 五码（`018/019/024/025/026`）、dimensions 三模式（`002/013/017`）、breakdowns（`014/015`）、CEL 闸门（`EXPR-PROJ-001`）均已在 §4.2 落位；`PAT-RPT-006/016` 与 `PAT-RPT-WARN-001` 保持 reserved，条款未把它们写成符合性要求。`PAT-RPT-027` 的宿主间检查在 `internal/pass/reporting.go`，§4.2 写明检查时机（Expand 后、Lower 前）。
- **未触碰**：分析轨 session（留给 4.6）；`spec/07` 的「交叉表/财年/层级 → S7a」表述未改。
- **残余（非本单）**：`CONF-RPT-02`（laravel/gin 模板 `median` 空集 `COALESCE(...,0)`）与 `L2-RPT-003` 的 NULL 语义相反，属实现批。
- **验证**：`go test ./internal/diagnostic -run 'TestEveryCodeLiteralIsRegistered|TestNoSpecClauseIsRegistered|TestCodeTableMatchesConstants'` 通过；`internal/conformance` 因依赖下载超时未运行，编辑文件的 Markdown 链接以脚本逐条核验存在。

## 4.3–4.8（WB 文本批，2026-10-19）

| 子批 | closeout |
|------|----------|
| 4.3 target 词汇 | [`cap-audit-batch4-3-closeout.md`](cap-audit-batch4-3-closeout.md)（`spec/10` + RFC-0024） |
| 4.4 Data Projection | [`cap-audit-batch4-4-closeout.md`](cap-audit-batch4-4-closeout.md)（`spec/09` + RFC-0027） |
| 4.5 Presentation | [`cap-audit-batch4-5-closeout.md`](cap-audit-batch4-5-closeout.md)（RFC-0025 draft） |
| 4.6 分析轨 | [`cap-audit-batch4-6-closeout.md`](cap-audit-batch4-6-closeout.md)（RFC-0026 draft） |
| 4.7 诊断 §5.3 | [`cap-audit-batch4-7-closeout.md`](cap-audit-batch4-7-closeout.md) |
| 4.8 T0/T1/T2 | [`cap-audit-batch4-8-closeout.md`](cap-audit-batch4-8-closeout.md)（RFC-0032 draft + `spec/07` §4.4） |

派发记录：[`tasks/capability-audit-wb-dispatch.md`](../tasks/capability-audit-wb-dispatch.md)。
