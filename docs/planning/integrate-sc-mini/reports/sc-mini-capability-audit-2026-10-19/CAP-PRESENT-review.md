---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-PRESENT
title: 呈现层（PS）与交互
scope_files: [internal/prespec, internal/presentation, internal/layouttree, internal/render/v2/context_frontend.go, internal/pattern/crud.go, internal/pattern/search.go, templates/vue, templates/vue-cap, patterns/registry/crud.yaml, patterns/registry/search.yaml]
capabilities_enumerated: 24
verdict: conforms-with-gaps
counts: {CONF: 0, GAP: 8, STALE: 4, OK: 9}
blocking: [GAP-PRESENT-1, GAP-PRESENT-2, GAP-PRESENT-3, GAP-PRESENT-4]
decisions_checked: [D-37, D-44, D-46, D-32, ADR-0001-D-pres-1..8, RFC-0007-D5/D6/D7]
spec_checked: [spec/README.md#1.1, spec/README.md#2.2, spec/01-scope-and-model.md, spec/02-kernel.md, spec/03-patterns.md#4.1, spec/03-pattern-composition.md, spec/06-processing-and-diagnostics.md, spec/level-1-profile.md, spec/level-2-profile.md, spec/appendix-b-open-decisions.md#7-X6]
rfcs_checked: [RFC-0010, RFC-0011, RFC-0013, RFC-0007, RFC-0020, RFC-0018, ADR-0001]
scmini_source_confirmed: high
evidence_confidence: high
---

## 1. 一句话结论

- **Q1（冲突）**：本域**没有**一条代码行为与 `spec/` 正文或被 Profile 纳入的 accepted RFC 的规范性陈述正面矛盾——因为 `spec/`（两份 Level Profile + `spec/01` + `spec/06` + `spec/README §2.2`）已把 Presentation Spec（X6）**整体声明为「不在 BM Spec 规范性范围内」**，代码因此没有一条规范 MUST 可违；凡 accepted RFC 真正触及呈现面之处（RFC-0020 §6/F18 的十算子、RFC-0007 §11.1 的 label 坐标、`spec/03 §4.1` 的 `page_kinds: list,form`），代码均相符（见 §2 OK 行）。
- **Q2（规范空白）**：呈现层**作者可声明的全部能力**（`views[]` 面、`interact[]` 三分法与 advisory、`layout` 区域几何、额外页、emphasis/compose）的语义，其唯一落点是 **informative 的 `theory/PRESENTATION.md`·`theory/INTERACTION.md` + 一份 draft/scope-bounded 的 RFC-0010/0011 + Go 代码 + planning 报告**；**`spec/` 正文与 accepted-and-scoped RFC 里没有任何 MUST 条款定义它们**（D-37 更明文「以 theory §2.3 与 §9 以及已同步的 RFC-0011 为准」，而二者恰都非规范）。故本域是 Q2 的高发区。另有 4 处 **STALE**：文档/码表声称已落地的检查，父项目实现根本不存在（PRES-015、`render_touches.frontend_blocks`/`PAT-REG-012`、RFC-0011 `groups[].interaction` 作者形、code-mapping §4.12 独立码位）。

> 判类纪律：因 PS 被规范主动排除在符合性范围外，作者面「代码单方面决定真值」不满足 `CONF` 的定义（缺少一条被违反的规范 MUST），一律落 `GAP`；不推翻 D-37/D-44/D-32 的方向裁定，只登记其立法空白（BRIEF §2 判读规则）。

---

## 2. 能力清单与立法映射

| 能力 | 作者面键 / 产物 / 诊断 | 来源 | 立法落点 | 判定 |
|---|---|---|---|---|
| view kind 闭集 `list\|form\|api` | `View.Kind`；`PRES-001`（`validateStructure`）| sc-mini 迁入后重设计（父项目加 `api`、schema 加 `path/api/interact/layout`）| **无**（`spec/02:255` 仅 SHOULD 把列/字段写进 PS；`spec/03:256` 只约束 Target 支持 `list,form`）| **GAP-5** |
| form `mode: create\|edit`（必填）| `View.Mode`；`prespec.EffectiveMode`；`PRES-001` | sc-mini（`PRES006`）+ 兼容改判（缺省=edit，R15）| **无**（仅 Go 注释 + planning `R15-form-mode.md`）| **OK-4**（sc-mini 一致，D 无规范冲突）|
| 额外页（`path`+`api` 成对）| `View.Path/View.API`；`projectPagesV2`；`PRES-001/002` | 父项目新增（sc-mini 无 `path` 字段）| **无**（仅 `PS-extra-page.md`/`PS-path-mode.md` 规划报告 + Go）| **GAP-3 (blocking)** |
| overlay vs page + 冗余 path-less 视图静默丢弃 | `viewForPage`（首条 path-less 生效）| 迁入后重设计 | **无** | **GAP-4 (blocking)** |
| PageCap 生产（list + 按动词门控 create/edit form）| `internal/pattern/crud.go:105-133` | sc-mini | `spec/03 §4.1` `page_kinds: list,form`（Target 义务 MUST）| **OK-1** |
| 前端路由：一页一路由（含额外页）| `buildFrontendAppContext`（`Routes`/`Imports`/`LandingPath`）| 迁入后重设计（R59/S6a，旧 formSeen-per-entity 已废）| **无**（旧行为仅存于 `context_frontend.go` 注释）| **OK-2** |
| list 列 label/emphasis 覆盖 | `View.Columns[].Label/Emphasis`；`projectListColumnsV2` | sc-mini | `RFC-0010 §6.3`（draft/scope-bounded）+ `theory/PRESENTATION §5` | **GAP-5**（并入）|
| compose 列（parts/format/cellExpr）| `ColSpec.Kind=="compose"`；`cellExpr`；`PRES-002` | sc-mini | RFC-0010 §6.3 / theory（informative）| **OK-3**（Parts 交叉校验行为与 RFC-0010 相符）|
| emphasis 闭集 `primary\|secondary\|muted\|status` | `validEmphasis`；`PRES-001` | sc-mini | theory/PRESENTATION（informative）| **GAP-5** |
| form 字段序 / 分组 / blocks | `View.Fields/Groups/Blocks`；`MaterializeBlocks`；`tir.PageBlock` | sc-mini（`ps:blocks` 已接线）| RFC-0011 §5.4 **写的是 `groups[].interaction`，非此形**；spec 无 | **STALE-3** |
| layout 区域几何（mode+slots / legacy blocks / `$main` / side / arrange / depth）| `LayoutDecl`；`layouttree`；`PRES-051..055` | 父项目新增（S6a 批次 2）| **无**（`theory/INTERACTION §9.5` + ADR D-pres + Go）| **GAP-2 (blocking)** |
| 区域 kind `stat-bar/breakdown-table/filter-bar/related-list`（数据接通）| `LayoutBlock.Kind`；`wire/blocks.go`；`PRES-032/058` | 迁入后重设计 | stats/breakdown 语义归 `RFC-0018`（accepted，落点=**非 spec 正文**）；**区域 kind 本身无条款** | **GAP-6** |
| 交互三分法（rule-bound / pure-presentation / business-layer）| `View.Interact[]`；`ClassifyKind`；`PRES-013/023/024/048` | sc-mini + D-37/D-44 裁定 | **无**（theory §2.3.1，informative）| **GAP-1 (blocking)** |
| advisory 通道四限制 | `Advisory`+`when`；`PRES-070..073` | sc-mini 概念 + D-44 裁定号位 | **无**（theory §2.3.3 四条为 informative；码 `PRES-070..073` 在 `spec/`+`docs/rfcs/` **0 命中**）| **GAP-1 (blocking)** |
| 纯呈现 `when` 违规用 `PAT-VAL-020`、字段越界用 `PRES-002` | `whenCodes{shape,field}`；`validatePurePresentation` | 迁入后重设计（分工）| **无** | **GAP-1** |
| 闭集谓词十算子 | `closedPredicateOps`；`ClosedPredicate` | sc-mini | `RFC-0020 §6/F18`（accepted）——**逐字相符**（10 算子）| **OK-5** |
| 序关系不可投影 | `ordersTwoFields`；`PRES-048` | sc-mini + D-37 | theory §2.3.2（informative）| **OK-6**（行为符合裁定，唯缺规范条款）|
| 「规则绑定宿主须为 form 视图」 | sc-mini `PRES015` | **sc-mini 有、父项目丢** | theory §2.3.2 / code-mapping §4.12 声称「S6a 落地」 | **STALE-1 (major)** |
| block-kind 的 registry 词条自检 | sc-mini `render_touches.frontend_blocks` / `interact.yaml`·`layout.yaml`·`related-list.yaml` | **sc-mini 有、父项目无** | code-mapping `REG-012→PAT-REG-012`（未注册未抛）| **STALE-2 (minor)** |
| label key 派生（view/column/field/enum）| `pageViewID+".label"`、`fieldLabelKey`(实体级)、`enumValueKey` | 迁入 | **`RFC-0007 §11.1` 表 #3/#4/#6/#7**（accepted）| **OK-7**（坐标与 D5/D6/D7 相符）|
| enum 闭集前端生效 | `I18NValueOption`（无 locales 也产选项）| sc-mini | RFC-0007 §11.1 #4（D6）| **OK-8** |
| component 文件命名 / AdditionalPage 折叠 | `pageStems`；`Page.AdditionalPage`；`samePageRendering` | 迁入后重设计 | **无** | **GAP-7** |
| `presentation_defaults` 三路合并 loader | registry 注释块（未启用）| 提案 | `RFC-0011 §3`（draft）+ `spec/03 §262` 摘要；**loader 未实现** | **OK-9 / STALE-4**（作者不可声明，登记非缺口）|
| 隐藏字段消费（`WIRE-014/015`）| 前端不读被裁字段 | sc-mini | 归 `CAP-TARGET-INFRA`/`CAP-KERN-TYPES`；**D-32 维持现状不重开** | 见 §5 跨域指针 |

---

## 3. 冲突逐条（Q1）

**本域 CONF 计数为 0。** 唯一被点名的「冲突型」怀疑按 BRIEF §3 精确落类后为 **GAP，不是 CONF**：

- **候选：作者多写一个 form 视图不产出路由却编译成功。** 代码事实：`viewForPage`（`internal/presentation/spec.go:400-416`）对 path-less 视图只取**首条**匹配 `(entity,kind)` 的视图作 overlay；`projectPagesV2`（`spec_v2.go:196-254`）只对声明了 `path` 的视图建页；`validateStructure`（`spec.go:93-129`）校验 view.id 唯一、path 唯一，但**不拒绝**同一实体两条 path-less `form` 视图。故第二条 path-less form 视图被静默丢弃，无诊断、无路由。
- **为何不是 CONF 而是 GAP**：构成 CONF 需要一条**被违反的规范 MUST**（BRIEF §3）。呈现面在 `spec/` 无 MUST（两份 Profile 明写 out of scope），accepted-and-scoped RFC 亦无。行为与 `prespec` 自身的 Go doc（`types.go:24-26`「默认页由 CapIR/Pattern 派生，永不由本 spec 造页」）**内部一致**，故不与任何规范矛盾。真值由 Go 单方面决定、符合性无法声称 ⇒ 落 `GAP-4`（blocking），立法建议见 §4。

其余抽查未见「代码与 `spec/` MUST 相反」：`frontendPageComponent`（`context_frontend.go:113`）拒 list|form 之外 kind，与 `spec/03 §4.1` `page_kinds: list,form` MUST 相符；十算子与 RFC-0020 F18 相符；label 坐标与 RFC-0007 §11.1 相符。

---

## 4. 规范空白与勘误逐条（Q2）

**GAP-PRESENT-1｜blocking｜交互三分法 + advisory 四限制 + 纯呈现诊断分工无规范条款。**
- 缺什么：`View.Interact[]` 作者面、三类 Kind 的 effect 闭集与条件语言、advisory「仅收紧 / 不得让 BIR 必填不可填 / `when` 须闭集且限视图内 / 每条发 info」四限制、`PRES-070..073` 与 `PAT-VAL-020`/`PRES-002` 分工——全部只落在 `theory/INTERACTION.md §2.3.1..2.3.3`（`spec/README §2.2` 判为 informative）+ D-37/D-44 裁定 + Go；`PRES-070..073` 在 `spec/` 与 `docs/rfcs/` **0 命中**。
- 该写在哪：新 accepted RFC **`RFC-0024「Presentation Spec (X6) 交互面语义与诊断契约」**（`docs/rfcs/README` 序号规则；亦应先落 `conformance/extensions/presentation.x6` 作 step-4 伴随物），把 `theory/INTERACTION §2.3.1-2.3.3` 的四元组与四限制升为 MUST，并在 `spec/06` 补 `PRES-070..073` 条件描述。
- 最小 MUST：①PS `interact[].kind` MUST 属 §9.1 十二枚举；②规则绑定类 MUST 写 `binding` 指向宿主实体 `kind:validation` 约束、MUST NOT 写 `when`（违反→`PRES-001`）；③advisory MUST NOT 写 `binding`、effect MUST ∈ 收紧集、`when` MUST 为闭集谓词且只引用视图内槽位；④每条被接受的 advisory MUST 发 `PRES-070` info，MUST NOT 静默生效；⑤advisory 使 BIR `required` 字段不可填 MUST 拒（`PRES-072`）；⑥归业务层 Kind（`derived/cascading-select/default-value`）MUST 由 PS 拒（`PRES-023`）并给出正确落点。

**GAP-PRESENT-2｜blocking｜`layout` 区域几何闭集无规范条款。**
- 缺什么：`LayoutDecl` 的 `mode+slots` / `blocks` 两态、五个 mode、`$main` 恰一处、`side`、`arrange: stack|row|grid`、嵌套深度上限——仅 `prespec/types.go:72-120` Go 注释 + `theory §9.5` + ADR D-pres + `layouttree`；`spec/`+`rfcs/` 对 `stat-bar/side-main/$main` 无 MUST（grep 仅命中 RFC-0007/0018/ADR）。
- 该写在哪：同上 RFC-0024 增设「§布局区域」或在 `spec/06` 处理章补 `PRES-051..055` 条件；`conformance/extensions/presentation.x6` 加布局 golden。
- 最小 MUST：①`layout.mode` MUST 属五 mode 闭集，与 `blocks` 互斥（混用→`PRES-055`）；②每 mode 的 slot 名 MUST 属其声明集（越界→`PRES-052`）；③记录表 MUST 恰一个 `$main`（缺/多→`PRES-053`）；④嵌套 MUST ≤ 深度上限且仅可嵌套 mode 可嵌套（→`PRES-054`）；⑤`arrange` MUST ∈ `stack|row|grid`（→`PRES-051`）。

**GAP-PRESENT-3｜blocking｜额外页机制（`path`+`api`）无规范条款。**
- 缺什么：作者用 `View.Path` 把声明变成「自己的页面」、`projectPagesV2` 从实体 pattern form 页派生、`AdditionalPage` 标记独占 component 文件、`pagePathStem` 由路由派生文件名——全为父项目新增能力，唯一来源是 Go + `PS-extra-page.md`/`PS-path-mode.md`/`R59-b`。`spec/`+`rfcs/` 无「view 可声明 path 造页」条款。
- 该写在哪：RFC-0024「§页面与路由」，并补 `spec/06` 处理章「Presentation Lower MUST 为每条带 `path` 的 form 视图产一路由」。
- 最小 MUST：①`path`+`api` MUST 成对且仅 `form` 视图可带（否则 `PRES-001`）；②路由 MUST 是页自身路径、MUST NOT 由兄弟页路径拼接；③同一路径 MUST NOT 被两视图声明（`PRES-001`）；④额外页 MUST 从该实体 pattern form 页派生，实体无 form 页时拒（`PRES-002`）；⑤额外页 MUST 得独立 component 文件（即便内容与默认页相同）。

**GAP-PRESENT-4｜blocking｜overlay-vs-page 选择律 + 冗余 path-less 视图静默丢弃无条款。**
- 缺什么/风险：见 §3；作者多写一条 path-less form 视图（不写 `path`）既不建路由也不报错，静默被 `viewForPage` 忽略——作者面「页面即声明」的直觉与实现相反。
- 该写在哪：RFC-0024 §页面与路由，紧邻 GAP-3。
- 最小 MUST：①path-less 视图 MUST 仅作为其 `(entity,kind)` 默认页的 overlay；②同一 `(entity,kind)` 的**多条** path-less 视图 MUST 被诊断（建议 `PRES-001` 或新号，非静默取首）；③要产出新路由 MUST 走 `path`（不得用 overlay 造页）。

**GAP-PRESENT-5｜major｜`views[]` 作者面整体缺规范锚。**
- `View.Kind` 闭集、columns/fields/search/blocks/layout/includes 各键、emphasis 档位，仅 RFC-0010（scope-bounded，且其 §6.3 自陈「PS 接线**无规范锚**」，L30）+ theory/PRESENTATION §5。建议并入 RFC-0024 §语法。最小 MUST：`kind` MUST ∈ `list|form|api`；`api` MUST ≥1 列且 MUST NOT 带 fields/groups/blocks/mode；emphasis MUST 属四档闭集。

**GAP-PRESENT-6｜minor｜区域 kind 选择面（`stat-bar/breakdown-table/filter-bar/related-list` 的字段/关系点名）无 MUST。**
- 接通已实现（`wire/blocks.go` `PRES-032/058`），但「区域只点名、数据由层回答或拒绝」（`tir/frontend.go:128-153` D-pres-6）无规范。建议 RFC-0024 §区域或 `conformance/extensions/presentation.x6`。最小 MUST：`filter-bar` MUST 只列 L3 闭集内字段；`related-list` MUST 指名宿主 inverse 关系；`stat-bar/breakdown` MUST NOT 自带 metric（度量归 reporting pattern）。

**GAP-PRESENT-7｜minor｜component 文件折叠律（`pageStems`/`samePageRendering`）无条款。**
- 建议并入 RFC-0024 §页面与路由：①同内容 sibling MAY 共用 component 文件；②作者声明页（`AdditionalPage`）MUST NOT 被折叠进生成页文件。

**STALE-PRESENT-1｜major｜「规则绑定宿主须为 form 视图」（`PRES-015`）文档称已落地，父项目实现不存在。**
- sc-mini 有：`/Users/edo/Projects/sc-mini/internal/diagnostics/diagnostics.go:202,457` `PRES015 "interaction binding is not hosted by a form view"`。父项目：`internal/diagnostic/codes.go` **未注册 PRES-015**；`internal/presentation/interact.go` `validateRuleBound`（L296-381）**从不校验 view.Kind==form**——作者把规则绑定交互挂在 **list 视图**上会被静默接受。而 `theory/INTERACTION.md:164,628` 与 `code-mapping.md §4.12 L353`「S6a 落地」仍在立法这条检查。
- 处置：要么补实现+注册号（回注 spec/RFC-0024），要么把 theory/code-mapping 的 `PRES-015` 标注为「未迁移·不立法」，⛔ 二者不得并存漂移。（ref: rfc-audit/RFC-0011-review GAP-0011-6 独立佐证同一现象；本条为代码侧取证。）

**STALE-PRESENT-2｜minor｜`render_touches.frontend_blocks` / `PAT-REG-012` 是未迁移的 sc-mini registry 机制。**
- sc-mini：`registry/types.go` + `patterns/registry/{interact,layout,related-list,annotate}.yaml` 用 `render_touches.frontend_blocks` 声明块种并自检（`REG-012`）。父项目：`patterns/registry/*.yaml` **无 `frontend_blocks`**（crud 仅 `page_kinds: list,form`），`codes.go` **无 `PAT-REG-012`**，无 `interact.yaml/layout.yaml/related-list.yaml` registry pattern。块种改由 PS `layout` + Go 闭集承载。`code-mapping.md` `REG-012→PAT-REG-012「映射」` 是过期落点。
- 处置：`code-mapping.md` 该行应改标「父项目以 PS layout 替代，无 registry 键/PAT-REG-012」。

**STALE-PRESENT-3｜major｜RFC-0011 作者形 `groups[].interaction` + `interaction_params` 从未落地；真实键是 `interact:`。**
- RFC-0011 §4.2/§5.4（L156-166、L212-225）以 `groups[].interaction: conditional-reveal` + `interaction_params{binding,effect}` 示范「在 Presentation 中如何使用」；`theory §2.3.2` 用 `relations:` 键（其自身标为「叙事示例——非现行 schema」）。真实落地是视图顶层 `interact:`（`prespec/types.go:63`，`interact.go`）。`grep` 父项目 Go：`groups[].interaction`/`interaction_params` **0 命中**；`spec_v2.go:31` 明说 `ps:interaction` 无 v2 carrier。
- 处置：RFC-0011 §4.2/§5.4 示例应改写为现行 `interact:` 形或加「非现行作者面」勘误（该 RFC 已 self-disclaim「实现真相以代码为准」，故降为 STALE-勘误而非 CONF）。

**STALE-PRESENT-4｜minor｜`presentation_defaults` 三路合并 loader 未实现，`spec/03 §262` 却以摘要承载其 MUST。**
- `spec/03-patterns.md:273` 写「默认 PS 必须经 normalized BIR 一致点」，但 loader 不存在（`patterns/registry/crud.yaml:110` 注释「loader 未实现」；`PRES-MERGE-001` 仅 RFC-0011 §3.3 规划，未注册）。作者**不可**声明 `presentation_defaults`。按 BRIEF 这属实现缺口/未立法提案，非 Q2 能力缺口；登记以免被误读为已生效规范。

---

## 5. 未取证与残余不确定性

- **未实跑**：未跑 `targets.x6` 全量（BRIEF §5 禁止，本机 OOM）。本域窄检查（`internal/presentation` interact/layout/extra-page 单测、`pipeline_frontend_*` 门控）仅静态阅读，未 `go test` 执行；OK 行（PageCap 门控、路由生成、label 坐标、enum 前端生效）以源码+注释为据，未经运行验证。
- **PRES-* 码表全量核对未逐条完成**：`code-mapping §4.12` 称 66 个、`codes.go` 注册 45 个；已确证注册且抛出的：001/002/003/009/013/018/019/023/024/030/032/051-055/058/033-069(analytics 轨)/070-073；`PRES-040` 为 `StatusReserved`（设计即不抛，非缺）。**未逐一取证**的「§4.12 列出但 codes.go 无」的独立码位（004-008/010-012/016-017/020/022/025-029/031/049-050/056-057/059-060）——多数其条件已折入 `PRES-001`/`PRES-002`/`PRES-030` 等，属 code-mapping 落点漂移（STALE-2 同源），本域未展开逐码判定，留给汇总轮以「呈现轨码表对账」专项处理。
- **analytics 轨（PRES-033..069）抛出点在 `internal/analytics/`**，不在本合同 scope 文件内，只核到「已注册且已抛」，其规范立法归报表/分析域。
- **残余 CONF 可能**：若第三方认定 `spec/06:47`「Presentation Lower 输入须为通过校验的 PS」构成一条可诉 MUST，则需运行验证 R18 门是否在 `Lower` 前确跑 `validateStructure`——本域静态见 `spec_v2.go:34-47` 注释声称该门存在，未实跑证实，不排除此处判为 CONF。
- **跨域指针（不立案）**：`storage.i18n` / `paths.i18n_catalog` target 词汇与 `menu.<path>` key → `CAP-TARGET-INFRA`/`CAP-KERN-TYPES`；DP L4 `WireContract` 一般立法与 `WIRE-001/014/015` → `CAP-PERM`/`CAP-TARGET-INFRA`（**D-32 维持现状，不重开**）；命令 effects 语义 → `CAP-ACT-SVC`；`PAT-VAL-021`（`on:[action]` validation）由 RFC-0020 §7 立法，本域仅引用为 advisory 分工依据。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
