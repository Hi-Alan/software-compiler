# 能力审计 INDEX blocking 对账（2026-10-19 · impl-34）

> **性质**：纯 planning。未改 RFC / spec / Go / registry / template / golden；未 commit。
> **对象**：[`sc-mini-capability-audit-2026-10-19/INDEX.md`](sc-mini-capability-audit-2026-10-19/INDEX.md) §3.1（13 CONF）+ §4.1（15 GAP + 3 STALE）+ §9（D-47 对账）。
> **判据**：以**仓库当前内容**为准，不以审计快照或 closeout 自述为准。每条至少回读一处落点（spec 行、Go 符号、schema、RFC 标题）。
> **回写（2026-10-19）**：`CONF-KERN-TYPES-6` 由 impl-38 闭合；`CONF-REL-04` 由 impl-37 闭合（本表此前未回写）。证据见 [`cap-audit-impl-38-closeout.md`](cap-audit-impl-38-closeout.md) 与 [`cap-audit-impl-37-closeout.md`](cap-audit-impl-37-closeout.md)。
> **回写（2026-10-20）**：`CONF-REL-03` 由 impl-44 闭合（三份后端 registry + 18 个片段 + search 路由渲染）。见 [`cap-audit-impl-44-closeout.md`](cap-audit-impl-44-closeout.md)。
> **回写（2026-10-20）**：`STALE-CAP-ACT-SVC-2` 由 impl-47 闭合（`spec/05` §2.1/§2.3/§3.3 三处 `Unspecified` 改为带落点的非符合性声明；§5 码表未动）。见 [`cap-audit-impl-47-closeout.md`](cap-audit-impl-47-closeout.md)。
> **回写（2026-10-20）**：`GAP-PRESENT-1…4` 由 impl-48 闭合（RFC-0025 §7.2–§7.4 吸收为 `spec/11-presentation-authoring.md`，RFC 对应节改 informative 指针）。见 [`cap-audit-impl-48-closeout.md`](cap-audit-impl-48-closeout.md)。
> **回写（2026-10-20）**：`GAP-ANL-01` 由 impl-49 闭合（RFC-0026 §5–§8 吸收为 `spec/12-analytics-track.md`，RFC 对应节改 informative 指针；`GAP-ANL-02` 随 §8 一并闭合）。见 [`cap-audit-impl-49-closeout.md`](cap-audit-impl-49-closeout.md)。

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
| CONF-REL-02 | **已闭合**（impl-42） | batch2：`spec/02-kernel.md` §2.5.1 声明「本节即规范正文」，`RFC-0005` §6 改为 informative 指针；batch3 补 reparent 臂。impl-42 清残余：`internal/bir/types.go` 两处 `OnDelete` 注释改为四值闭集 + 按 `strength` 收窄的合法空间 + `reparent` 仅自引用边（`KERN-REL-001`）；`schemas/business.ir.schema.yaml` 两处 `on_delete` 描述显式写「enum 四值是语法级闭集，语义由 `KERN-REL-001` 拒」，并说明 JSON Schema 无法表达「target 等于声明实体」；`schema_consistency_test.go` 新增四条等值断言防止再漂移。见 [`cap-audit-impl-42-closeout.md`](cap-audit-impl-42-closeout.md)。**lower 侧残余已由 impl-45 清零**：`internal/lower/lower.go` 的 `onDeleteClosedSet` 加 `reparent`（四值与 `allowedOnDelete` 等值）、两处 `KERN-008` 错误文本同步四值、`internal/lower/relation_facts_test.go` 钉住两条载体（`relations[]` / `fields[]` reference）的合法 `reparent` 与非法第五值；见 [`cap-audit-impl-45-closeout.md`](cap-audit-impl-45-closeout.md)。残余（非本条，投影面）：v2 渲染的 `onDeleteValues` 仍三值（`reparent` 无 FK 子句可渲染，`checkOnDelete` 有意拒之） |
| CONF-REL-03 | **已闭合**（impl-44） | batch2 R7 已把 `spec/03-patterns.md:302` 的动作闭集扩到 `derive` + 6 个 search 动词。残余已清：三份后端 registry 注册全部 12 个动词（`templates/laravel/overlays/registry.yaml:93-105`、`laravel-cap:110-122`、`gin:95-111`），Laravel/cap 的 `action_methods` 给出不与 apiResource 冲突的方法名，18 个 methods 片段（3 target × 6 动词）均可渲染；v2 现在把同 resource 多 endpoint 的动作聚合成一个 controller，并把 CapIR 的 `/<resource>/search` 直出为显式路由。`internal/render/v2/search_registry_test.go` 钉住闭集与路由来源。见 [`cap-audit-impl-44-closeout.md`](cap-audit-impl-44-closeout.md)。残余（另属前端面）：前端 action-kind 闭集仍拒这 6 个 kind，saved-view 五动词在表声明前返回 501 |
| CONF-REL-04 | **已闭合**（impl-37） | `internal/pattern/validation.go` 已无伪 CEL 生成（仅注释保留旧形）；五类规则改为 `Kind=validation` + 空 `Expression` + 闭集 `Params`（`predicate`），`internal/lower/lower.go` 的 `validation:legacy-expressions` 只对残留旧串生效。见 [`cap-audit-impl-37-closeout.md`](cap-audit-impl-37-closeout.md)。残余（Laravel/Gin 尚未渲染结构化谓词）另属目标执行面，不在本条 |
| CONF-RPT-01 | **已闭合**（D-47 Q6） | `spec/04-expressions.md:156` 已是 `error`；`spec/05:179` 新增 `CAP-PROJ-001`。见 `D47-q1-closeout.md` §1 WP4 |
| CONF-RPT-02 | **已闭合** | batch3：三 target 的 `median` 改为整查询、去掉 `COALESCE(...,0)`（`templates/laravel/target.yaml:106`、`gin:125`、`laravel-cap:107`）；R14 裁「空集≠0」。golden 未 regen，执行核验仍应做 |
| CONF-CAP-TARGET-VOCAB-3 | **已闭合** | R9；`spec/10-target-vocabulary.md:57-58`：IR/CapIR 携带**逻辑成员槽名**，路由语法（`:id` vs `:customer`）由 target 的 `transport` 词汇声明，规范 MUST NOT 强制全局字面量 `id` |
| CONF-INFRA-2 | **已闭合** | batch3b：18 码逐条对账，2 码补结构化抛出（`PAT-005`、`PAT-DG-001`），17 码改 `reserved`；`scc codes` 163 active / 30 reserved；`spec/06` §5.3.1 reserved 表同步 |
| CONF-INFRA-4 | **已闭合** | R5；`spec/06-processing-and-diagnostics.md:258-274` §7.1 明写「Target IR MAY omit inline provenance；claiming conformance MUST NOT require per-node source refs」；`appendix-a` 已标 informative（impl-23） |

**表 A 小计**：已闭合 13 · 部分闭合 0 · 仍 open 0。

---

## 2. 表 B · §4.1 blocking GAP / STALE（15 + 3）

| ID | 状态 | 证据（当前仓库） |
|----|------|------------------|
| GAP-CAP-TARGET-VOCAB-1 | **已闭合** | `spec/10-target-vocabulary.md`（Status: **Normative**）：顶层键闭集、覆盖契约 vs 可选、缺声明行为成文；`RFC-0024` 为配套 draft（batch4-3） |
| GAP-INFRA-1 | **已闭合** | `spec/06` §5.3.1 族登记表列出 `KERN/EXPR/PAT/CAP/ACT/PROC/PRES/PRES-PROJ/WIRE/I18N` 及子段；§5.3.3 **N6**：「新增命名空间或子段 MUST 走 RFC 并回写 §5.3.1；未回写 MUST NOT 进入机器码表」（batch4-7） |
| GAP-INFRA-4 | **已闭合** | `spec/07-conformance.md` §4.4 + §4.5.1（Normative）：T0/T1/T2 资产载体、`verify:`/`runtime:`/`negative_patch`、T2 场景 A1–A10 成文（batch4-8 + impl-30）。`RFC-0032` 仍 draft，属 impl-35 治理 |
| GAP-PERM-1 | **已闭合** | `spec/09-data-projection.md`（Status: **Normative**）：L1–L4 定义、静态语义、诊断、符合性成章（batch4-4）；`RFC-0027` draft |
| GAP-KERN-TYPES-1 | **已闭合**（impl-46） | `spec/02-kernel.md` §3.1 的 MUST（标量 `unique: true`、每实体≤1、`KERN-009`、MUST 产物理唯一约束）已三面补齐：`schemas/business.ir.schema.yaml` 增 `fields[].unique`（boolean + 标量 `allOf` 守卫，与 `validate.go` 闭集同形）；`spec/level-2-profile.md` 新增 `L2-FTS-008`（载体 / 入参契约 / 物理约束 / 复合不继承）；`docs/examples/led-erp-full/` 两份注册表就地勘误。守门：`schema_consistency_test.go` `TestSchemaDeclaresUniqueFieldFlag`、`field_types_test.go` `TestUniqueFieldValidation`（三标量 + 跨实体各一 + 两条负例）。见 [`cap-audit-impl-46-closeout.md`](cap-audit-impl-46-closeout.md)。**残余（另派）**：渲染侧尚不产物理唯一约束（只有写路径规则） |
| GAP-KERN-TYPES-4 | **已闭合**（impl-39） | `spec/02-kernel.md` §3.1 保留名 MUST（`id`/`created_at`/`updated_at` 与 Lower 无条件注入列冲突 → `KERN-002`），§5 同步条件；`internal/bir/validate.go` 加 `reservedSystemFieldNames`；负例 `validate_test.go` `TestValidateRejectsSystemColumnFieldNames`。见 [`cap-audit-impl-39-closeout.md`](cap-audit-impl-39-closeout.md) |
| GAP-REL-03 | **已闭合** | R4；`spec/05-actions-and-capabilities.md:22-26` §1.1 立「声明未执行」MUST 允许声明 + warning 可见 + **MUST NOT 静默丢弃**；`internal/lower/lower.go:509-522` 发 `KERN-017`（有结构化抛出点，`status_consumer_test` 覆盖） |
| GAP-REL-04 | **已闭合** | batch4 §4.1：`docs/patterns/{attachment,crud-behaviors,reporting,search,validation,webhook}.md` 六页 + `spec/03-patterns.md:263-268` 六行 |
| GAP-RPT-01 | **已闭合** | batch4 §4.2：`spec/03-patterns.md` §4.2 规范展开 + `spec/level-2-profile.md:93-131` `L2-RPT-001..005` + `reporting` 进 Level 2 optional surface |
| GAP-ANL-01 | **已闭合**（impl-49） | `spec/12-analytics-track.md`（Status: **Normative**）：§3 `analysis.yaml` 编译期契约（文档标识、query 形状、分析轨闭集、共享词表与方言、字段授权、失败方向）、§4 产物集与 G0–G10 闸门、§5 session 协议与 11 拒绝码、§6 PHP 运行时孔（target 义务）、§7 诊断归属。RFC-0026 §5–§8 已改 informative 指针；`spec/07 §4.4` 登记分析轨落点；`spec/06` §5.3.1 分析族指向 `spec/12 §7`。见 [`cap-audit-impl-49-closeout.md`](cap-audit-impl-49-closeout.md)。`GAP-ANL-02` 随本条闭合 |
| GAP-PRESENT-1 | **已闭合**（impl-48） | `spec/11-presentation-authoring.md` §2（Status: **Normative**）：12 Kind 闭集与三类归属、`PRES-023` 优先于 advisory、规则绑定类八条、纯呈现类六条、advisory 四限制（`PRES-070`–`073`）、槽位宇宙。RFC-0025 §7.2 已改 informative 指针 |
| GAP-PRESENT-2 | **已闭合**（impl-48） | `spec/11` §3：`layout` list-only、两形互斥、五 mode 槽位集、`$main` 恰一处、嵌套 ≤3、arrange 三值、legacy position、block kind、ID 派生。RFC-0025 §7.3 已改指针 |
| GAP-PRESENT-3 | **已闭合**（impl-48） | `spec/11` §4.1：`path`+`api` 成对、form-only、路径唯一与 `mode` 一致、派生自 Pattern form 页、只覆盖四事实、独立 component + `AdditionalPage`。RFC-0025 §7.4.1 已改指针 |
| GAP-PRESENT-4 | **已闭合**（impl-48） | `spec/11` §4.2：三段解析顺序、path-less 仅 overlay、带 `path` 只治理自身页、同 `(entity, kind)` 多条 path-less MUST 报 `PRES-001` 并点名 id。代码半边（impl-3）与规范半边现已同源 |
| GAP-CAP-I18N-STATIC-1 | **已闭合** | `docs/rfcs/RFC-0007-i18n-localization.md:274-285` §11.1.1「坐标代数」：ViewID 四步、MenuKey、`I18N-005/006` 只比首点段、chrome 前缀 `{ui., err., locale.}`（batch1，accepted RFC 就地扩写） |
| STALE-CAP-ACT-SVC-1 | **已闭合**（D-47 Q1） | `RFC-0020` §14.1 勘误、§4.1 authorization 行、`actions.x6` 场景改名。见 `D47-q1-closeout.md` §1 WP3 |
| STALE-CAP-ACT-SVC-2 | **已闭合**（D-47 Q1 + impl-40 + impl-47） | D-47 Q1 已使 `spec/05` §5 的 `CAP-001..007` + `ACT-001/002` 与 `codes.go` 逐字对齐、`008–010` 标 reserved；impl-40 把 §7 五行 inventory 由 `Unspecified` 改为语义指针；impl-47 清剩余三处：§2.1 事件面四项改为「本 Level Profile 不要求符合性 + 落点」（appendix-b G2/G4、`spec/07` §9.2、RFC-0020 裁决 8 的 `mode: sync` 边界）、§2.3 Catalog 传输/存储改为「语义见 BM-SPEC §3.3、传输属 target/service 扩展而非 core MUST、Catalog/SDK 延至 RFC-0020 裁决 8 Phase 9」、§3.3 统计改为「BOSE §5 公式 + §6 20% 线、MAY 出 informative 计数、MUST NOT 作 L2 门禁」；§5 表与 `codes.go` 未动。见 [`cap-audit-impl-47-closeout.md`](cap-audit-impl-47-closeout.md) |
| STALE-CAP-TARGET-VOCAB-1 | **已闭合**（impl-40 + impl-43） | `docs/mvp/extending-targets.md` 主体与检查清单已去 `globals`（impl-40，`:95` 现为 `spec/10` 闭集键）；`schemas/target.manifest.schema.yaml` 顶层 16 键闭集、`additionalProperties: false`、嵌套闭集，v1 `globals`/`steps` 不声明且由 `KnownFields(true)` 拒绝；`internal/render/v2/target_schema_test.go` 断言 schema ↔ `Target` struct ↔ 五份模板三者一致，并负例验证两键被拒。见 [`cap-audit-impl-43-closeout.md`](cap-audit-impl-43-closeout.md) |

**表 B 小计**：已闭合 18（GAP 15 + STALE 3）· 部分闭合 0 · 仍 open 0。

---

## 3. 汇总

> 最后回写：impl-49（2026-10-20）。§1/§2 各行已是当前状态；下表按其重算。

| 口径 | 已闭合 | 部分闭合 | 仍 open | 合计 |
|---|---:|---:|---:|---:|
| 原始 §3.1 + §4.1（含 D-47 两行） | 31 | 0 | 0 | 31 |
| **对账前 29**（扣除 D-47 已闭合 2） | **29** | **0** | **0** | **29** |

- **blocking 31/31 全闭合。** `GAP-ANL-01` 由 impl-49 吸收 RFC-0026 §5–§8 为 `spec/12`
  后闭合；此前 30 条已由 batch1/2/4.x、D-47、impl-37/38/39/41/42/43/44/45/46/47/48 收口。
- **严格 open = 0；部分闭合 = 0。** §3.1 + §4.1 已无「零交付」或「只补一半」条目。
- **不要误读为「执行核验已完成」**：这些条目的剩余风险在「执行核验」（golden / 负例 /
  运行时）与记录在案的投影面/语料残余，不在法律缺失。逐条残余见各条证据与 closeout。

---

## 4. 仍建议下一批（≤5，代码 CONF 优先）

| 优先 | 条目 | 面 | 理由 |
|---|---|---|---|
| P0 | ~~`CONF-REL-04` — `validation` Pattern 伪 CEL 改结构化谓词~~ **✅ impl-37** | 代码 | 产物已被下游消费却未过 CEL 检查；同一产物又登记 pending，是「假执行」最直接的样本 |
| P0 | ~~`CONF-KERN-TYPES-6` — L2-EXPR-001 执法闸门~~ **✅ impl-38** | 代码 | 与上条同批：Pattern 改完后必须有闸门防止回退；`expression.Check` 是唯一收口点 |
| P1 | ~~`CONF-REL-01`~~ **✅ impl-41** · ~~`CONF-REL-02` 残余~~ **✅ impl-42** — `KERN-REL-002…009` 判定臂与号位 | 代码 | 映射表已承诺 8 个码，码表只有 1 个；重名/闭集/可空三类判定缺失会放行非法关系 |
| P1 | ~~`GAP-KERN-TYPES-4`~~ **✅ impl-39** — 系统列与保留名 | 代码 + spec | 唯一仍严格 open 的机制空白；作者声明 `id` 会与注入列撞名而无诊断 |
| P2 | ~~`STALE-ACT-SVC-2`~~ **✅ impl-40 + impl-47** · ~~`STALE-CAP-TARGET-VOCAB-1` 残余~~ **✅ impl-40 + impl-43** | 文本（S）+ schema 守门 | `spec/05` §7 inventory 与 §2.1/§2.3/§3.3 的事件/Catalog/统计三处、`extending-targets.md:95` 的 `globals` 旧指令、schema 与模板/加载器的三方一致性 |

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
- ~~**不在本条范围、仍遗留**：`internal/lower/lower.go:329` 的
  `onDeleteClosedSet` 仍三值（无 `reparent`），自引用 `reparent` 过 BIR 后会在
  lower 以 `KERN-008` 文本失败。这是 lower 行为变更（须同时判「`reparent`
  无 FK 子句、仅运行时投影」），需单独派批，不计入 `CONF-REL-02` 的闭合判据。~~
  ⇒ **已由 impl-45 处理（2026-10-20）**，见 §11。

## 10. 附录 · impl-43 回写（2026-10-20）

- **STALE-CAP-TARGET-VOCAB-1 已闭合（impl-43）**：`schemas/target.manifest.schema.yaml`
  重写为与 `LoadTarget` 同形的 informative 契约——顶层 16 键闭集（不是删两行，
  而是与 `Target` struct 的 yaml tag 集合等值）、`additionalProperties: false`、
  各词汇段（`language`/`storage`/`numeric`/`action`/`pagination`/`transport`/
  `service`/`verify[]`/`runtime`）补全为加载器实际接受的键；v1 `globals`/`steps`
  不声明，并在文件头写明「已移除、加载器拒绝、禁止回潮」（`verify[].steps` 是
  另一回事，保持）。
- **新增守门**：`internal/render/v2/target_schema_test.go`——① schema 顶层键集合
  == `Target` struct 的 yaml tag 集合；② 五份官方 `templates/*/target.yaml`
  逐层满足 schema（含嵌套闭集）；③ `globals`/`steps` 的负例确实被 `LoadTarget`
  拒绝，且基线 manifest 可加载。schema 不再只是无人执行的注释。
- **计数**：见表 A/B 小计与 §3；`GAP-KERN-TYPES-4`（impl-39）与
  `STALE-CAP-TARGET-VOCAB-1`（impl-43）转入已闭合，严格 open 归零。
- **不在本条范围、仍遗留（登记不立案）**：① `driver` 取值只在 schema 有
  `enum: [generic]`，`LoadTarget` 仍不校验（`GAP-CAP-TARGET-VOCAB-2` 第 4 条）；
  ② `skeleton`/`overlays` 在 `spec/10` 属 MUST，但 `LoadTarget` 缺省时静默取
  `skeleton`/`overlays`（`target.go:506-511`），schema 按规范列 `required`——
  这是 spec ↔ loader 的差，不是 schema ↔ 模板的差；③ 五份模板头注释仍写
  `internal/tir2`（STALE-CAP-TARGET-VOCAB-2，minor）。

## 11. 附录 · impl-45 回写（2026-10-20）

- **CONF-REL-02 的 lower last mile 已清零（impl-45）**：
  `internal/lower/lower.go` 的 `onDeleteClosedSet` 由三值改为四值
  （`"" / restrict / set_null / cascade / reparent`），与
  `internal/bir/validate.go` 的 `allowedOnDelete` 等值；`validateRelationFacts`
  两处 `KERN-008` 错误文本同步为 `restrict|set_null|cascade|reparent`。
  自引用边声明 `reparent` 不再在 lower 被误杀。
- **守门**：`internal/lower/relation_facts_test.go`——两条载体
  （`relations[]`、`fields[]` reference）的合法 `reparent` 通过，非法第五值
  `orphan` 在两条载体上仍被拒且错误文本含完整四值集。
- **不在本条范围（投影面，登记不立案）**：`internal/render/v2/context_fragments.go`
  的 `onDeleteValues` 仍三值；`checkOnDelete` 有意拒 `reparent`（无 FK 子句可渲染，
  tree pattern 的 policy 走 `DeleteBehavior`）。把 `reparent` 投影成空子句等于
  静默丢约束，需 owner 另裁。见
  [`cap-audit-impl-45-closeout.md`](cap-audit-impl-45-closeout.md) §4。

## 12. 附录 · impl-46 回写（2026-10-20）

- **GAP-KERN-TYPES-1 已闭合（impl-46）**：三项残余全部清零。
  ① `schemas/business.ir.schema.yaml` 的 field 对象增 `unique`（`type: boolean`），
  并在 `allOf` 末条把「只有 `string|integer|enum` 可声明」写成 schema 约束，
  与 `internal/bir/validate.go:287` 的闭集同形——此前 `additionalProperties: false`
  会让 schema 拒绝自家正例（`examples/led-erp-full/business.ir.yaml:18,41` 已声明
  `unique: true`）。
  ② `spec/level-2-profile.md` 新增 `L2-FTS-008`：明写「声明面即 §3.1，本节不制造
  第二份真值」，只落 Level 2 义务（BIR→TIR→CapIR 三处同值、写路径 422 规则、
  物理唯一约束、复合卫星列不继承），并补标量闭集 / 实体级预算 / 无复合唯一三条边界。
  ③ `docs/examples/led-erp-full/{out-of-model-registry,business-rules-registry}.yaml`
  就地勘误（BR-09「已由 BIR 闭合」、BR-17 拆分 unique 与 sequence），M1 计数按快照
  保留不动。见 [`cap-audit-impl-46-closeout.md`](cap-audit-impl-46-closeout.md)。
- **守门**：`schema_consistency_test.go` 的 `TestSchemaDeclaresUniqueFieldFlag`
  同时钉 schema 键位、`Field` yaml tag 与解码后位；`field_types_test.go` 的
  `TestUniqueFieldValidation` 覆盖三个标量类型、跨实体各一合法、reference 与
  同实体重复仍 `KERN-009`。
- **不在本条范围（投影面，登记不立案）**：`templates/*/overlays/constraints/unique.rule.jet`
  只产写路径查重；migration/model 侧尚不消费 `TIR.Field.Unique`，故 §3.1「MUST 产
  物理唯一约束」的 DB 半边仍未接线。另 `unique` 无版本门控（0.2 文档可用，见
  `examples/led-erp-full`），是独立决策，本批未擅加。

## 13. 附录 · impl-48 回写（2026-10-20）

- **GAP-PRESENT-1…4 已闭合（impl-48）**：新建
  [`spec/11-presentation-authoring.md`](../../../../spec/11-presentation-authoring.md)
  （Status: **Normative**），吸收 RFC-0025 §7.2（12 Kind 三分法、`PRES-023` 优先于
  advisory、规则绑定类八条、纯呈现类六条、advisory 四限制、槽位宇宙）、§7.3（布局五
  mode、两形互斥、`$main` 恰一处、嵌套 ≤3、arrange、legacy position、block kind、
  ID 派生）、§7.4（额外页 `path`+`api`、overlay-vs-page 选择律、component 折叠）。
  §4.3 一并吸收，故 **GAP-PRESENT-7 随本条闭合**（其不在 blocking 集内）。
- **RFC 改指针**：`RFC-0025` 的 Normative landing 指向 `spec/11`；§7.2–§7.4 正文替换为
  informative 指针；§7.6 保留为 informative 汇总并注明 Condition 归属 `spec/11 §5`；
  §8/§9/§13 同步现状。**未吸收**：§7.0、§7.1、§7.5 仍为 RFC 条款。
- **命名空间归属**：`spec/06` §5.3.1 的 `PRES` 行改指 `spec/11 §5`，分析族
  `PRES-033…069` 仍归 RFC-0026（impl-49 待吸收）；码表计数 45/1 未动。
- **README**：`spec/README` §2.1 补 `spec/11` 行；`docs/rfcs/README.md` 的 0025 状态
  与台账同步。
- **与审计快照的差异**：快照称「重复 path-less 规范仍在 draft」，实际代码半边已由
  impl-3 落地（`internal/presentation/spec.go` `pathlessOwner`）。`spec/11` §4.2 按
  「已实现」书写，RFC §13 的「当前无实现」记载已同步删除。
- **未改**：Go、golden、schema、registry、templates；未 commit。
- **残余（另派）**：`conformance/extensions/presentation.x6` 仍 `tests: []`（v1→v2
  迁移缺口，RFC-0025 §11 有 T1–T42 清单）；RFC-0025 §10.2 四项 STALE 未动。

## 14. 附录 · impl-49 回写（2026-10-20）

- **GAP-ANL-01 已闭合（impl-49）**：新建
  [`spec/12-analytics-track.md`](../../../../spec/12-analytics-track.md)
  （Status: **Normative**），吸收 RFC-0026 §5–§8：
  §3 `analysis.yaml` 编译期契约（文档标识、query 形状、独有闭集、共享词表与方言、字段授权、
  失败方向）、§4 七类产物与 G0–G10 闸门、§5 `scc-analytics-session` 协议（11 拒绝码、
  与 build 逐字节同构）、§6 PHP 运行时孔契约（明标 **target 义务**，与
  `packages/analytics-laravel` 对齐）、§7 诊断归属。**`GAP-ANL-02` 随 §6 一并闭合**
  （其不在 blocking 表内，由 RFC-0026 header 的 `Closes` 登记）。
- **RFC 改指针**：`RFC-0026` 的 Normative landing 指向 `spec/12`；§5–§8 正文替换为
  informative 指针（保留条目清单）；§13/§14/§17-1/§18 同步现状。
- **跨章指针**：`spec/06` §5.3.1 的 `PRES` 行把分析族 `PRES-033…069` 指向 `spec/12 §7`
  （计数 45 / 1 未动）；`spec/07` §4.4 增「分析轨落点」段，明写不属于 T0/T1/T2、
  定级仍为 L3 候选；`spec/README` §2.1 补 `spec/12` 行；`docs/rfcs/README.md` 0026
  状态与台账改为「已收口」。
- **计数**：表 B 小计 18 / 0 / 0；§3 汇总 31 / 31 已闭合（对账前 29 / 29）。
  至此 **INDEX blocking 对账全闭合**，波次 7 完成。
- **未改**：Go、golden、schema、registry、templates、`codes.go`；未 commit；未写 memory。
- **残余（另派）**：分析轨无正式 T0/T1/T2 定级；`analytics.x6` 未覆盖 `PRES-040`、部分
  duration 正例与 session 全部拒绝码；`visits` 内层孔与可解析 `via` 链仍为编译器侧缺口
  （RFC-0026 §17-4/5）；`limit < 1` 无 active 门。
