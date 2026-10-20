# 能力审计 INDEX blocking 对账（2026-10-19 · impl-34）

> **性质**：纯 planning。未改 RFC / spec / Go / registry / template / golden；未 commit。
> **对象**：[`sc-mini-capability-audit-2026-10-19/INDEX.md`](sc-mini-capability-audit-2026-10-19/INDEX.md) §3.1（13 CONF）+ §4.1（15 GAP + 3 STALE）+ §9（D-47 对账）。
> **判据**：以**仓库当前内容**为准，不以审计快照或 closeout 自述为准。每条至少回读一处落点（spec 行、Go 符号、schema、RFC 标题）。
> **回写（2026-10-19）**：`CONF-KERN-TYPES-6` 由 impl-38 闭合；`CONF-REL-04` 由 impl-37 闭合（本表此前未回写）。证据见 [`cap-audit-impl-38-closeout.md`](cap-audit-impl-38-closeout.md) 与 [`cap-audit-impl-37-closeout.md`](cap-audit-impl-37-closeout.md)。

## 0. 口径

| 状态 | 定义 |
|------|------|
| **已闭合** | 审计点名的缺口已有规范落点（Profile / `spec/` 正文 / accepted RFC），且无同域第二份真值 |
| **部分闭合** | 规范或代码只补了一半；剩余部分仍可指认到具体行 |
| **仍 open** | 未发现任何实质交付 |

计数口径：`§3.1 + §4.1` 原始 **31** 条 → D-47 Q1 已闭合 **2**（`CONF-RPT-01`、`STALE-CAP-ACT-SVC-1`）→ **对账前 29**。
`draft` RFC 的 normative 正文**不算**已闭合规范，除非同一内容已写入标注 `Normative` 的 `spec/` 章。标 `Normative` 的 `spec/09`、`spec/10`、`spec/07` §4.5 **算**（RFC accepted 属治理项，另由 impl-35 处理）。

---

## 1. 表 A · §3.1 blocking CONF（13）

| ID | 状态 | 证据（当前仓库） |
|----|------|------------------|
| CONF-KERN-TYPES-1 | **已闭合** | batch3：`internal/expression/expression.go:32 FieldCELType` 为单点；`internal/bir/validate.go:645`、`internal/pass/expand.go:49/54/147` 全部消费，不再各存一份映射 |
| CONF-KERN-TYPES-2 | **已闭合** | R1 裁 `decimal` MAY `computed`；`spec/level-2-profile.md:207-211` L2-FTS-005 已改写为「`decimal` MAY carry `computed`，CEL 按 integer 检查」，与 `validate.go:652-655` 一致（batch1 文档半边） |
| CONF-KERN-TYPES-3 | **已闭合** | R2；`spec/level-2-profile.md:40` L2-SER-001 改为 `"0.1"`…`"0.6"`，与 `internal/bir/validate.go:51 supportedVersions` 同区间；`spec/08` §2.2 只留 grammar，不再立法第二份根版本（batch1） |
| CONF-KERN-TYPES-6 | **已闭合**（impl-38） | `internal/expression/expression.go:93/144` 在成功 type-check 后遍历 checked AST：成员遍历、调用、宏/comprehension、列表/映射/结构字面量、非允许运算符一律 `EXPR-PROJ-001`；允许集仅 `! && \|\|`、比较、整数 `+ - * / %`。负例见 `internal/expression/expression_test.go:54/78`，合法 `qty > 0` 见 `:112`。见 [`cap-audit-impl-38-closeout.md`](cap-audit-impl-38-closeout.md) |
| CONF-REL-01 | **已闭合**（impl-41） | `internal/diagnostic/codes.go` 注册 `KERN-REL-002…009`：002/005/006/009 active（有抛出点），003/004/007/008 reserved（零抛出点）。`internal/bir/validate.go` 接线：relation 重名 → `KERN-REL-002`、strength/on_delete 闭集 → `KERN-REL-005/006`（`validateEdgeVocabulary`，relation 与 reference field 共用）、`set_null` + `required` → `KERN-REL-009`。负例 `internal/bir/relation_diagnostics_test.go`。007 的可判定形态由既有 `KERN-010` 抛出并被 `level-1/negative/duplicate-edges` golden 钉住，故不重开抛出点。见 [`cap-audit-impl-41-closeout.md`](cap-audit-impl-41-closeout.md) |
| CONF-REL-02 | **已闭合**（impl-42） | batch2：`spec/02-kernel.md` §2.5.1 声明「本节即规范正文」，`RFC-0005` §6 改为 informative 指针；batch3 补 reparent 臂。impl-42 清残余：`internal/bir/types.go` 两处 `OnDelete` 注释改为四值闭集 + 按 `strength` 收窄的合法空间 + `reparent` 仅自引用边（`KERN-REL-001`）；`schemas/business.ir.schema.yaml` 两处 `on_delete` 描述显式写「enum 四值是语法级闭集，语义由 `KERN-REL-001` 拒」，并说明 JSON Schema 无法表达「target 等于声明实体」；`schema_consistency_test.go` 新增四条等值断言防止再漂移。见 [`cap-audit-impl-42-closeout.md`](cap-audit-impl-42-closeout.md)。残余（非本条）：`internal/lower/lower.go:329` 的 `onDeleteClosedSet` 仍三值 |
| CONF-REL-03 | **部分闭合** | batch2 R7：`spec/03-patterns.md:302` 动作闭集已含 `derive` + 6 个 search 动词，并把 Target 义务改为「按其声称支持的 Pattern 覆盖，缺覆盖 MUST 诊断」。残余：三份 `templates/*/overlays/registry.yaml:87-93` 仍只有 6 个 CRUD 动词，search 动词无片段 |
| CONF-REL-04 | **已闭合**（impl-37） | `internal/pattern/validation.go` 已无伪 CEL 生成（仅注释保留旧形）；五类规则改为 `Kind=validation` + 空 `Expression` + 闭集 `Params`（`predicate`），`internal/lower/lower.go` 的 `validation:legacy-expressions` 只对残留旧串生效。见 [`cap-audit-impl-37-closeout.md`](cap-audit-impl-37-closeout.md)。残余（Laravel/Gin 尚未渲染结构化谓词）另属目标执行面，不在本条 |
| CONF-RPT-01 | **已闭合**（D-47 Q6） | `spec/04-expressions.md:156` 已是 `error`；`spec/05:179` 新增 `CAP-PROJ-001`。见 `D47-q1-closeout.md` §1 WP4 |
| CONF-RPT-02 | **已闭合** | batch3：三 target 的 `median` 改为整查询、去掉 `COALESCE(...,0)`（`templates/laravel/target.yaml:106`、`gin:125`、`laravel-cap:107`）；R14 裁「空集≠0」。golden 未 regen，执行核验仍应做 |
| CONF-CAP-TARGET-VOCAB-3 | **已闭合** | R9；`spec/10-target-vocabulary.md:57-58`：IR/CapIR 携带**逻辑成员槽名**，路由语法（`:id` vs `:customer`）由 target 的 `transport` 词汇声明，规范 MUST NOT 强制全局字面量 `id` |
| CONF-INFRA-2 | **已闭合** | batch3b：18 码逐条对账，2 码补结构化抛出（`PAT-005`、`PAT-DG-001`），17 码改 `reserved`；`scc codes` 163 active / 30 reserved；`spec/06` §5.3.1 reserved 表同步 |
| CONF-INFRA-4 | **已闭合** | R5；`spec/06-processing-and-diagnostics.md:258-274` §7.1 明写「Target IR MAY omit inline provenance；claiming conformance MUST NOT require per-node source refs」；`appendix-a` 已标 informative（impl-23） |

**表 A 小计**：已闭合 12 · 部分闭合 1 · 仍 open 0。

---

## 2. 表 B · §4.1 blocking GAP / STALE（15 + 3）

| ID | 状态 | 证据（当前仓库） |
|----|------|------------------|
| GAP-CAP-TARGET-VOCAB-1 | **已闭合** | `spec/10-target-vocabulary.md`（Status: **Normative**）：顶层键闭集、覆盖契约 vs 可选、缺声明行为成文；`RFC-0024` 为配套 draft（batch4-3） |
| GAP-INFRA-1 | **已闭合** | `spec/06` §5.3.1 族登记表列出 `KERN/EXPR/PAT/CAP/ACT/PROC/PRES/PRES-PROJ/WIRE/I18N` 及子段；§5.3.3 **N6**：「新增命名空间或子段 MUST 走 RFC 并回写 §5.3.1；未回写 MUST NOT 进入机器码表」（batch4-7） |
| GAP-INFRA-4 | **已闭合** | `spec/07-conformance.md` §4.4 + §4.5.1（Normative）：T0/T1/T2 资产载体、`verify:`/`runtime:`/`negative_patch`、T2 场景 A1–A10 成文（batch4-8 + impl-30）。`RFC-0032` 仍 draft，属 impl-35 治理 |
| GAP-PERM-1 | **已闭合** | `spec/09-data-projection.md`（Status: **Normative**）：L1–L4 定义、静态语义、诊断、符合性成章（batch4-4）；`RFC-0027` draft |
| GAP-KERN-TYPES-1 | **部分闭合** | `spec/02-kernel.md` §3.1 已立两条 MUST：标量 `unique: true`、每实体≤1、违者 `KERN-009`、MUST 产物理唯一约束。残余：`schemas/business.ir.schema.yaml` 无 `unique` 属性；`docs/examples/led-erp-full/` 两处仍断言「BIR 无 unique 语义」；`level-2-profile` 无 `L2-FTS-008` |
| GAP-KERN-TYPES-4 | **仍 open** | `spec/02-kernel.md` 对 `id`/`created_at`/`updated_at` 注入与保留名**零条款**（`grep 系统列\|created_at` 零命中）；`internal/lower/fields.go:27-50` 仍三处各自注入；`KERN-015`/`KERN-020` 仍未注册 |
| GAP-REL-03 | **已闭合** | R4；`spec/05-actions-and-capabilities.md:22-26` §1.1 立「声明未执行」MUST 允许声明 + warning 可见 + **MUST NOT 静默丢弃**；`internal/lower/lower.go:509-522` 发 `KERN-017`（有结构化抛出点，`status_consumer_test` 覆盖） |
| GAP-REL-04 | **已闭合** | batch4 §4.1：`docs/patterns/{attachment,crud-behaviors,reporting,search,validation,webhook}.md` 六页 + `spec/03-patterns.md:263-268` 六行 |
| GAP-RPT-01 | **已闭合** | batch4 §4.2：`spec/03-patterns.md` §4.2 规范展开 + `spec/level-2-profile.md:93-131` `L2-RPT-001..005` + `reporting` 进 Level 2 optional surface |
| GAP-ANL-01 | **部分闭合** | `RFC-0026-analytics-track.md` §5–§8 已有 `analysis.yaml` 契约、产物集、session 协议、PHP 运行时孔 normative 正文；但状态仍 `draft`，未落 `spec/` |
| GAP-PRESENT-1 | **部分闭合** | `RFC-0025-presentation-spec-x6.md` §7.2 有交互三分法 + advisory 四限制 normative 正文；`draft`，未落 `spec/` |
| GAP-PRESENT-2 | **部分闭合** | 同上 §7.3 布局区域几何；`draft` |
| GAP-PRESENT-3 | **部分闭合** | 同上 §7.4 额外页（`path`+`api`）；`draft` |
| GAP-PRESENT-4 | **部分闭合** | 同上 §7.4 overlay-vs-page 选择律；impl-3 已把重复 path-less 视图改为 `PRES-001`（代码半边），规范仍在 draft |
| GAP-CAP-I18N-STATIC-1 | **已闭合** | `docs/rfcs/RFC-0007-i18n-localization.md:274-285` §11.1.1「坐标代数」：ViewID 四步、MenuKey、`I18N-005/006` 只比首点段、chrome 前缀 `{ui., err., locale.}`（batch1，accepted RFC 就地扩写） |
| STALE-CAP-ACT-SVC-1 | **已闭合**（D-47 Q1） | `RFC-0020` §14.1 勘误、§4.1 authorization 行、`actions.x6` 场景改名。见 `D47-q1-closeout.md` §1 WP3 |
| STALE-CAP-ACT-SVC-2 | **部分闭合** | D-47 Q1 已使 `spec/05` §5 的 `CAP-001..007` + `ACT-001/002` 与 `codes.go` 逐字对齐、`008–010` 标 reserved；但 §7 仍有 5 行 Unspecified（Capability Registry 语法 / Declared Function / Declared Service / Capability Catalog / ActionRule） |
| STALE-CAP-TARGET-VOCAB-1 | **部分闭合** | `schemas/target.manifest.schema.yaml` 已去 `globals`/`steps` 并指向 `spec/10`；`docs/mvp/extending-targets.md` 主体已改 v2。残余：`:95` 检查清单仍写「调整 `paths` 与 `globals`」 |

**表 B 小计**：已闭合 9（GAP 8 + STALE 1）· 部分闭合 8（GAP 6 + STALE 2）· 仍 open 1。

---

## 3. 汇总

| 口径 | 已闭合 | 部分闭合 | 仍 open | 合计 |
|---|---:|---:|---:|---:|
| 原始 §3.1 + §4.1（含 D-47 两行） | 19 | 11 | 1 | 31 |
| **对账前 29**（扣除 D-47 已闭合 2） | **18** | **10** | **1** | **29** |

- **严格 open = 1**：`GAP-KERN-TYPES-4`（系统列与保留名），是唯一仍严格 open 的机制空白。
- **未完全闭合 = 11**（10 部分 + 1 open）。其中 6 条只需文本（`CONF-REL-03` target 片段、`GAP-KERN-TYPES-1` schema/corpus、4 条 PRESENT、`STALE-ACT-SVC-2`、`STALE-CAP-TARGET-VOCAB-1`）；另 5 条需代码。
- **不要误读为「文档阶段未完成」**：18 条已完全闭合里，含本轮文本批（batch1/2/4.x）、D-47、impl-37（`CONF-REL-04`）、impl-38（`CONF-KERN-TYPES-6`）与 impl-42（`CONF-REL-02`）；这些条目的剩余风险在「执行核验」（golden / 负例），不在法律缺失。

---

## 4. 仍建议下一批（≤5，代码 CONF 优先）

| 优先 | 条目 | 面 | 理由 |
|---|---|---|---|
| P0 | ~~`CONF-REL-04` — `validation` Pattern 伪 CEL 改结构化谓词~~ **✅ impl-37** | 代码 | 产物已被下游消费却未过 CEL 检查；同一产物又登记 pending，是「假执行」最直接的样本 |
| P0 | ~~`CONF-KERN-TYPES-6` — L2-EXPR-001 执法闸门~~ **✅ impl-38** | 代码 | 与上条同批：Pattern 改完后必须有闸门防止回退；`expression.Check` 是唯一收口点 |
| P1 | ~~`CONF-REL-01`~~ **✅ impl-41** · ~~`CONF-REL-02` 残余~~ **✅ impl-42** — `KERN-REL-002…009` 判定臂与号位 | 代码 | 映射表已承诺 8 个码，码表只有 1 个；重名/闭集/可空三类判定缺失会放行非法关系 |
| P1 | `GAP-KERN-TYPES-4` — 系统列与保留名 | 代码 + spec | 唯一仍严格 open 的机制空白；作者声明 `id` 会与注入列撞名而无诊断 |
| P2 | ~~`STALE-ACT-SVC-2` + `STALE-CAP-TARGET-VOCAB-1` 残余~~ **✅ impl-40** | 文本（S） | 各 1–5 行：`spec/05` §7 inventory、`extending-targets.md:95` 的 `globals` 旧指令；成本最低，先清干净 |

**不列入本表**：RFC-0025 / 0026 / 0032 的 `accepted` 与 README 回写 → 已由 **impl-35** 承接（治理，不是代码）。`RFC-0027` 的 accepted 同理留后。

---

## 5. 验收 grep

```bash
cd docs/planning/integrate-sc-mini/reports
rg -n 'CONF-|GAP-|STALE-' cap-audit-index-reconciliation-2026-10-19.md | wc -l
# expect ≥ 31 ID 行

cd ../../..
rg -n 'FieldCELType|L2-FTS-005|L2-SER-001|Specified' internal/expression/expression.go spec/level-2-profile.md | head
```

## 6. 附录 · impl-39 回写（2026-10-19）

- **GAP-KERN-TYPES-4 已收口（impl-39）**：`spec/02-kernel.md` §3.1 新增保留名 MUST（`id`/`created_at`/`updated_at` 与 Lower 无条件注入列冲突 → `KERN-002`），§5 同步 `KERN-002` 条件；`internal/bir/validate.go` 增加 `reservedSystemFieldNames` 结构化诊断；负例见 `internal/bir/validate_test.go` `TestValidateRejectsSystemColumnFieldNames`。证据见 [`cap-audit-impl-39-closeout.md`](cap-audit-impl-39-closeout.md)。本节取代 §2 表 B 中该行的「仍 open」状态。

<!-- impl-34 · 纯 planning · 未改 RFC / spec / Go · 未 commit -->

## 7. 附录 · impl-40 回写（2026-10-19）

- **P2 文本已收口（impl-40）**：`spec/05` §7 五行 inventory 由 `Unspecified` 改为语义指针
  （§2.1–§2.3 / §5 / RFC-0019–0022 / `internal/capir`），并声明指针不改变符合性状态；
  `docs/mvp/extending-targets.md` 检查清单删除 `globals` 旧指令，改为 `spec/10` 的
  `paths` / `language` / `transport` 闭集键。证据见
  [`cap-audit-impl-40-closeout.md`](cap-audit-impl-40-closeout.md)。
  本节取代 §4 表中该行的「仍 open」状态。

## 8. 附录 · impl-41 回写（2026-10-20）

- **CONF-REL-01 已闭合（impl-41）**：`internal/diagnostic/codes.go` 注册
  `KERN-REL-002…009`（002/005/006/009 active；003/004/007/008 reserved）；
  `internal/bir/validate.go` 新增 `validateEdgeVocabulary` 一处分派 relation 与
  reference field 的 strength/on_delete 闭集判定，relation 重名改走
  `KERN-REL-002`（relation–field 同名仍 `KERN-008`，golden 不动），
  `set_null` + `required` 走 `KERN-REL-009`；`spec/02` §2.5.1 / §3.1 / §5 同步。
  `KERN-REL-007` 取 reserved：其可判定形态（同 target 双 collection）已由
  `KERN-010` 抛出，`level-1/negative/duplicate-edges` golden 逐字钉住该归属，
  另开抛出点会双码且需 regen golden。证据见
  [`cap-audit-impl-41-closeout.md`](cap-audit-impl-41-closeout.md)。
  **`CONF-REL-02` 残余（`bir/types.go` 注释、schema enum 注）按波次表交 impl-42。**

## 9. 附录 · impl-42 回写（2026-10-20）

- **CONF-REL-02 已闭合（impl-42）**：`internal/bir/types.go` 两处 `OnDelete`
  注释由三值改为四值闭集，并写明合法空间按 `strength` 收窄、`reparent` 仅自引用边
  （越空间 `KERN-REL-001`、越闭集 `KERN-REL-006`）；
  `schemas/business.ir.schema.yaml` 的 reference / relation 两条 `on_delete`
  描述改为「enum 四值 = 语法级闭集，语义更窄且由 `KERN-REL-001` 拒」，
  并显式记下 schema 层无法表达「target 等于声明实体」故保留 `reparent`
  （语法允许、语义拒绝）；`internal/bir/schema_consistency_test.go` 新增四条
  等值断言（`fields[]/relations[] × strength/on_delete` 的 schema enum ==
  `validate.go` 闭集），已实测能捕获漂移。证据见
  [`cap-audit-impl-42-closeout.md`](cap-audit-impl-42-closeout.md)。
- **不在本条范围、仍遗留**：`internal/lower/lower.go:329` 的
  `onDeleteClosedSet` 仍三值（无 `reparent`），自引用 `reparent` 过 BIR 后会在
  lower 以 `KERN-008` 文本失败。这是 lower 行为变更（须同时判「`reparent`
  无 FK 子句、仅运行时投影」），需单独派批，不计入 `CONF-REL-02` 的闭合判据。
