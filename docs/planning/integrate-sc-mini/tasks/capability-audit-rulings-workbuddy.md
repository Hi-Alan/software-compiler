# 能力审计重裁（R1–R17）· WorkBuddy 分批施工单

- **日期**：2026-10-19
- **执行状态（2026-10-19）**：**文本阶段完成**（批次 1–3、3b、4.1–4.8 + WB 4.2b–4.8）。总收口：[`reports/cap-audit-text-phase-closeout.md`](../reports/cap-audit-text-phase-closeout.md)；实现建议：[`capability-audit-impl-wave1.md`](capability-audit-impl-wave1.md)
- **权威**：Cursor lead 重裁（表达力更强 / 能力更丰富 / 更加灵活）；取证 [sc-mini-capability-audit INDEX](../reports/sc-mini-capability-audit-2026-10-19/INDEX.md)
- **冲突时**：本施工单 **优先于** INDEX §8.5 与各域报告内的临时 RFC 编号
- **cwd**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **编排**：WorkBuddy 主会话；每批验收后再开下一批；每批结束写 `reports/cap-audit-batch<N>-closeout.md`

## 全局禁令

- ⛔ 不改 `templates/*/target.yaml` 的 `cel_types`（D-47 Q3 另批）
- ⛔ 不开新诊断号（R6 若必须新号须先停批记 closeout）
- ⛔ 不 `regen` golden；先 diff 归因
- ⛔ 不写 `.workbuddy/memory/**`
- ⛔ 不跑全量 `targets.x6`
- ⛔ 同一文件编辑失败两次无新证据 ⇒ 停止该条，记入 closeout
- ⛔ 除非 owner 指示，本批不 commit

---

## 重裁 R1–R17（全文粘贴，subagent 必读）

**R1** `decimal` 允许 `computed`；CEL 映射全仓一处，`decimal`→int；`money`/`quantity`/`address` 仍禁 computed。

**R2** Level 2 根版本接受 `0.1`–`0.6`；能力按版本门；废除「MUST 声明 0.2」单点。

**R3** 物理列由 target 声明；精确十进制、禁浮点；`decimal(19,scale)` 为参考缺省。

**R4** 假执行→error；声明未执行的能力→允许声明+warning；`encrypt_at_rest` 本代 KERN-017 warning。

**R5** 追溯可观察落点 CapIR+diagnostics；废止 TIR 内嵌 source ref MUST。

**R6** 未声明 locale 的语料文件不得静默丢弃；目录仍 `<input>/i18n/`。

**R7** 动作闭集含 derive+search 六动词；target 声称支持的 pattern 须覆盖其动词或诊断。

**R8** 校验用结构化谓词词表；不放宽 L2-EXPR-001；本批不写 Expand 实现。

**R9** 成员槽逻辑名；路由语法归 target；规则前不改生成代码。

**R10** 共享事件词表；pattern 自选子集。

**R11** 字段级 `unique` 立法（标量、每实体≤1）。

**R12** `integer`/`boolean`/`principal` 标 Specified。

**R13** 非自引用边 `reparent`→KERN-REL-001（代码批）。

**R14** median 空集≠0（模板批）。

**R15** golden 可要求稳定顺序；收窄 spec/06「顺序 MAY 不同」。

**R16** RFC-0012 草案向已投产谓词改，不删代码。

**R17** 不开 RFC-0030；i18n 坐标 §11.1.1 就地扩写。

**不推翻**：无第四槽；Q5 三型登记不可表达；storage.i18n 不选策略。

---

## 批次 1 · 纯文本

**独占**：`spec/level-2-profile.md`、`spec/02-kernel.md`、`spec/06-processing-and-diagnostics.md`、`spec/05-actions-and-capabilities.md`（R4 段）、`docs/rfcs/RFC-0007-i18n-localization.md`、`docs/rfcs/README.md`、`spec/appendix-b-open-decisions.md`

**grep 验收**：`0.1`、`unique`、`CapIR`、`§11.1.1`、`假执行`、`阶段 B 已交付`

---

## 批次 2 · 纯文本词汇

**独占**：`spec/03-patterns.md`、`spec/03-pattern-composition.md`、`spec/04-expressions.md`、`docs/rfcs/RFC-0005-relation-ownership-strength.md`、`docs/rfcs/RFC-0012-permission-predicate-subset.md`

---

## 批次 3 · 代码

**子任务文件域不重叠**：`internal/bir/validate.go`、`internal/expression/`、`internal/diagnostic/registry.go`、`internal/bir/validate.go` checkEdge、`internal/i18n/i18n.go`、`templates/**/median*`、18 码逐码表

**⛔ 本批不打开** L2-EXPR-001 全量禁式执法。

---

## 批次 4+ ·  backlog

见 [`capability-audit-batch4-backlog.md`](capability-audit-batch4-backlog.md)
