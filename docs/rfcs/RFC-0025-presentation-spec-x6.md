# RFC-0025: Presentation Spec (X6) — 交互面、页面几何与作者契约

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-10-19 |
| **Closes** | GAP-PRESENT-1…7（能力审计 2026-10-19） |
| **Normative landing** | [spec/11-presentation-authoring.md](../spec/11-presentation-authoring.md)（§7.2–§7.4 已吸收，本文对应节为 informative 指针）；`PRES` 命名空间登记见 `spec/06 §5.3`；§7.1 / §7.5 仍为本 RFC 条款 |
| **Profile** | X6 扩展；**不在** Level 1/2 Profile 符合性范围内（D-37、[spec/README §2.2](../../spec/README.md)） |
| **Related** | RFC-0020（F18 十算子）、RFC-0007 §11.1（label 坐标）、RFC-0027（include / DP） |

## 1. Summary

为 Presentation Spec（X6）的作者面建立一份**可判定的 MUST 与诊断契约**：`views[]` 语法、`interact[]` 三分法与 advisory 四限制、`layout` 区域几何、额外页 `path`+`api`、overlay-vs-page 选择律、区域 kind 选择面、component 文件折叠律。本文只写作者能声明什么、编译器必须拒绝什么，不重写理论叙事，也不把 X6 纳入 Level Profile。

**吸收状态（2026-10-20，impl-48）：** §7.2–§7.4 的 normative 正文已提升为 [spec/11-presentation-authoring.md](../spec/11-presentation-authoring.md)；本文对应节只保留 informative 指针。

**GAP 覆盖**：

| GAP | 本文落点 | 吸收后 |
|-----|----------|--------|
| GAP-PRESENT-1（blocking）交互三分法 + advisory 四限制 | §7.2、§7.6 | [spec/11 §2](../spec/11-presentation-authoring.md) |
| GAP-PRESENT-2（blocking）`layout` 区域几何 | §7.3、§7.6 | [spec/11 §3](../spec/11-presentation-authoring.md) |
| GAP-PRESENT-3（blocking）额外页 `path`+`api` | §7.4.1 | [spec/11 §4.1](../spec/11-presentation-authoring.md) |
| GAP-PRESENT-4（blocking）overlay-vs-page、冗余 path-less 非静默 | §7.4.2 | [spec/11 §4.2](../spec/11-presentation-authoring.md) |
| GAP-PRESENT-5（major）`views[]` 作者面 | §7.1 | 未吸收（RFC 条款） |
| GAP-PRESENT-6（minor）区域 kind 选择面 | §7.5 | 未吸收（RFC 条款） |
| GAP-PRESENT-7（minor）component 文件折叠律 | §7.4.3 | [spec/11 §4.3](../spec/11-presentation-authoring.md) |

## 2. Motivation

审计结论（`CAP-PRESENT-review.md` §1、§4）：

- `spec/` 两份 Level Profile 与 `spec/01`、`spec/06`、`spec/README §2.2` 明确把 PS 排除在规范性范围外。因此代码没有一条可违反的 PS MUST。
- PS 作者面的唯一落点是 informative 的 `theory/PRESENTATION.md` / `theory/INTERACTION.md`、draft/scope-bounded 的 RFC-0010/0011、Go 代码与 planning 报告。
- 结果是「代码单方面决定真值」：作者写下的声明可能被静默接受、静默丢弃，或按未成文的惯例解释。D-37 的「以 theory §2.3 与 §9 为准」不能替代可执行契约，因为 theory 是 informative。

本 RFC 把这些事实升格为作者面 MUST 与诊断契约。它不改变 D-37 的方向，也不增加 Level 1/2 符合性要求。

## 3. Scope and Boundaries

### 3.1 X6 仍在 Level Profile 之外

- 本 RFC 的 MUST **仅**在实现选择支持 `presentation.x6` 扩展时适用；符合性声称为 **extension-only**。
- 本 RFC **MUST NOT** 被解读为 Level 1/2 的新增门槛。Profile 未纳入前，任何实现不得以本文声称 Level 1/2 符合。
- 本 RFC **不**重开 D-37/D-44/D-32 的方向裁定；它只登记立法空白与代码真值。

### 3.2 指针：不重复立法

| 既有规范 | 本 RFC 的关系 |
|----------|---------------|
| [RFC-0020](RFC-0020-action-contract.md) §6 / F18 | `when` 的闭集谓词使用其十算子集合。**算子定义、拼写与语义以 RFC-0020 为准**；本文不复制第二份清单。 |
| [RFC-0007](RFC-0007-i18n-localization.md) §11.1 | view / column / field / enum label 的 key 坐标以该表 #3/#4/#6/#7 为准。本文只声明 PS 不得另立坐标；**不重复推导规则**。 |
| [RFC-0027](RFC-0027-data-projection.md) | `includes[]` 的 L1–L4、授权分拣与 `PRES-PROJ-*` 语义归该 RFC。本文只写 PS 结构良构性。 |
| [spec/03 §4.1](../../spec/03-patterns.md) | Target 的 `page_kinds: list,form` 义务不变；本文不修改 Target 侧条款。 |

## 4. Corpus Evidence

| 证据 | 强度 | 用途 |
|------|------|------|
| `CAP-PRESENT-review.md` §2 能力表（24 项；GAP 8 / STALE 4） | 高（源码逐文件） | GAP-PRESENT-1…7 的最小 MUST 来源 |
| `internal/prespec/types.go`、`internal/presentation/{spec,spec_v2,interact,layout}.go`、`internal/layouttree/tree.go` | 高（代码真值） | 闭集、诊断、字段形态 |
| `schemas/presentation.spec.schema.yaml`（非 BM Spec 符合性伴随物） | 中（序列化形状） | 与 Go 校验交叉核对 |
| `theory/INTERACTION.md` §2.3.1–2.3.3、§9.1 | 中（informative，D-37 接受） | 三分法与 advisory 四限制的语义来源 |
| `conformance/extensions/presentation.x6/` | 低（`tests: []`，v1→v2 迁移缺口） | 测试计划的落点；当前无可执行用例 |

语料**不完整**。本文不声称覆盖全部 PS 作者面，只覆盖审计点名的 7 个 GAP。

## 5. Alternatives

| 方案 | 优点 | 代价 |
|------|------|------|
| **A. 维持 theory informative + 代码真值** | 零立法成本；不触碰 Profile | 作者无法从规范判断「写错会怎样」；实现之间可自由漂移。审计已判为 Q2 高发区。 |
| **B. 本 RFC（accepted，作者面 MUST + 诊断契约）** | 冻结可判定行为；保留 X6 的 Profile 外边界；可逐条对照代码 | 需要后续阶段 B 落 `spec/` 才成为现行法律；accepted 后仍作为决策档案。 |
| **C. 直接写入 `spec/` 并纳入 Profile** | 一步到位 | 违反 D-37 与 spec/README §2.2 的边界；会把 X6 变成 Level 符合性要求，超出授权。 |

选择 **B**。本 RFC 是作者契约，不是 Profile 变更。

## 6. Pattern vs Kernel

PS 不进 Kernel。理由：

1. PS 不承载业务语义；它只选择「显示哪些已声明事实、放在哪里」。所有事实由 BIR、Pattern 与 Target 持有。
2. PS 的可选性由扩展机制承担；把 PS 升为 Kernel 会迫使每个实现都实现 X6，违反 Level Profile 的分层。
3. 本文的 MUST 全是**声明良构性**与**诊断义务**，不新增 Kernel 概念。

## 7. Normative Text

**§7.2–§7.4 已吸收进 [spec/11-presentation-authoring.md](../spec/11-presentation-authoring.md)**，本文对应小节改为 **informative 指针**，不再构成第二份 MUST。§7.0、§7.1、§7.5 仍为本 RFC 的 accepted 条款（尚未吸收）。诊断码均为**既有码**；本 RFC 不开新号。

### 7.0 文档良构性

1. PS 文件 MUST 是恰好一个 YAML document，且只含 schema 声明的键。违反 → `PRES-001`。
2. `version` MUST 为 `0.1`；`app` MUST 非空；`views` MUST 至少一条。违反 → `PRES-001`。
3. 每条 view 的 `id` MUST 非空且在文档内唯一；`entity` MUST 非空；`kind` MUST ∈ `list | form | api`。违反 → `PRES-001`。

### 7.1 `views[]` 作者面（GAP-PRESENT-5）

1. **`list`**：MUST NOT 声明 `fields`、`groups`、`blocks`、`mode`。可以声明 `columns`、`includes`、`interact`、`layout`。违反 → `PRES-001`；`layout` 另见 [spec/11 §3](../spec/11-presentation-authoring.md)。
2. **`form`**：
   - MUST NOT 声明 `columns`；
   - `mode` MUST 显式声明且 ∈ `create | edit`；缺席或越界 → `PRES-001`；
   - MUST 至少声明 `fields`、`groups`、`blocks` 之一；
   - `groups[].id` 与 `blocks[].id` MUST 非空且各自唯一；组/块 MUST 至少含一个字段；块 `type` MUST 为 `field-group`；
   - 若同时声明 `fields` 与 `groups`，两者字段集合 MUST 相同；`fields` 与 `blocks` 同理；`groups` 与 `blocks` MUST 语义等价；组内、块内字段 MUST NOT 重复。违反 → `PRES-001`。
3. **`api`**：MUST 至少声明一列 `columns`；MUST NOT 声明 `fields`、`groups`、`blocks`、`mode`；`layout` 违规 → `PRES-019`，其余违规 → `PRES-001`。
4. **`columns[]`**：
   - `name` MUST 非空且在本 view 内唯一；
   - `kind` MUST 为空或 `compose`；
   - `compose` MUST 同时声明非空 `parts` 与 `format`，且 `format` 的占位符 MUST 与 `parts` 逐项同序一致；
   - `parts` / `format` MUST 仅用于 `compose`；
   - `emphasis` MUST ∈ 空 `primary | secondary | muted | status`。违反 → `PRES-001`。
5. **`includes[]`**：`relation` MUST 非空；`fields` MUST 至少一项；缺省或非正 `depth` 取 1，生效深度 MUST ≤ 5；`depth > 5` → `PRES-001`。关系解析、授权与 `PRES-PROJ-*` 归 RFC-0027。
6. view 的 `id`、`entity`、`kind` 是查找键；`mode` **不是**查找键。实现 MUST NOT 用 `mode` 去修正页面归属。

### 7.2 交互（GAP-PRESENT-1）

**Informative 指针。** 以下 normative 正文已吸收至 [spec/11 §2](../spec/11-presentation-authoring.md)：

- 12 项 Kind 闭集与三类归属；归业务层 Kind 的强制拒绝（`PRES-023`）及其优先于 advisory；
- 规则绑定类八条（`binding` 解析、`validation` 限定、`effect` 闭集、禁 `when`、槽位、server-only、`target: submit`）；
- 纯呈现类六条（禁 `binding`/`effect`、`when` 十算子、右值、槽位）；
- advisory 通道与四限制（只收紧、不锁必填、闭集限视图、`PRES-070` 逐条通知）；
- 槽位宇宙（本 view 自声明，跨 view 引用被拒）。

本节不再构成第二份 MUST；诊断码 Condition 归属 `spec/11` §5。

### 7.3 布局区域几何（GAP-PRESENT-2）

**Informative 指针。** 以下 normative 正文已吸收至 [spec/11 §3](../spec/11-presentation-authoring.md)：

- `layout` 仅限 `kind: list`（`PRES-019`）；两种作者形互斥（`PRES-055`）；
- 五 mode 及其槽位集（`PRES-051`/`PRES-052`）、`side` 仅在 `side-main`；
- 槽位四形、`$main` 恰好一处（`PRES-053`）、嵌套 ≤ 3 层（`PRES-054`）；
- arrange 三值、legacy `position` 三值（`PRES-018`）、block kind 四值（`PRES-009`）、ID 派生与唯一性；
- `layout` 缺席不等于空布局。

本节不再构成第二份 MUST；诊断码 Condition 归属 `spec/11` §5。

### 7.4 页面与路由（GAP-PRESENT-3、GAP-PRESENT-4、GAP-PRESENT-7）

**Informative 指针。** 以下 normative 正文已吸收至 [spec/11 §4](../spec/11-presentation-authoring.md)：

- §7.4.1 额外页：`path`+`api` 成对、form-only、`/` 前缀、唯一性、派生自 Pattern form 页、只覆盖四项事实、按 Pattern 字段集解析、不自拼兄弟路由、`mode` 与 `:id` 一致、`api` 存在性归 `WIRE-001`、独立 component + `AdditionalPage`；
- §7.4.2 overlay-vs-page：三段解析顺序、path-less 仅作 overlay 不产路由、带 `path` 只治理自身页、同 `(entity, kind)` 多条 path-less 报 error 并点名 view id、新增页用 `path`；
- §7.4.3 component 折叠：生成页可折叠（判定忽略 `path`/`mode`/`AdditionalPage`），作者额外页不参与折叠、也不作折叠种子。

本节不再构成第二份 MUST；诊断码 Condition 归属 `spec/11` §5。§10.2/§13 中「重复 path-less 尚未实现」的记载已过期：参考实现现于结构校验阶段拒绝该形。

### 7.5 区域 kind 选择面（GAP-PRESENT-6）

1. 区域只**点名**要显示哪些已声明事实，MUST NOT 重述事实本身。
2. `filter-bar`：`params.fields` 可省略；省略表示 L3 的整个闭集，不是空集。声明时 MUST 为字符串列表；每项 MUST ∈ L3 闭集。类型错误 → `PRES-030`；越界 → `PRES-032`。
3. `related-list`：`params.relation` MUST 存在、非空、且命名宿主实体自己的 collection edge。缺失或类型错误 → `PRES-030`；关系不存在或不是 collection edge → `PRES-058`。
4. `stat-bar` / `breakdown-table`：度量 MUST 由 reporting pattern 提供；PS MUST NOT 被读作度量来源。其 `params` 在布局 pass 中不被读取；额外键 MUST NOT 改变语义。
5. 区域 `title` 可选；`position` 仅用于 legacy `blocks` 形，取值规则同 [spec/11 §3](11-presentation-authoring.md) 第 10 条（`PRES-018`）。

### 7.6 诊断契约汇总

**Informative 汇总。** §7.2–§7.4 相关码的 Condition 归属为 [spec/11 §5](../spec/11-presentation-authoring.md)；本节只作一览，不构成第二份 MUST。命名空间与状态登记以 [spec/06 §5.3](../spec/06-processing-and-diagnostics.md) 为准。`Status` 指父项目当前实现状态。

| Code | Severity | 触发条件（本 RFC 范围） | Status |
|------|----------|--------------------------|--------|
| `PRES-001` | error | PS 文档/view/column/form 结构违规；关系或布局的声明形违规；`path`/`api` 配对、重复与路径/模式冲突；重复 path-less 视图（Condition 见 `spec/11` §5） | active |
| `PRES-002` | error | 关系槽位越出本 view；额外页实体无 form 页 | active |
| `PRES-009` | error | 区域 kind 越界 | active |
| `PRES-013` | error | 规则绑定 `binding` 未解析到宿主约束 | active |
| `PRES-018` | error | legacy 布局 position 越界 | active |
| `PRES-019` | error | `layout` 声明在非 list view 上 | active |
| `PRES-023` | error | 声明归业务层 Kind | active |
| `PRES-024` | error | `binding` 指向非 `validation` 约束 | active |
| `PRES-030` | error | 区域 `params` 类型错误；`related-list` 缺 `relation` | active |
| `PRES-032` | error | `filter-bar` 字段越出 L3 闭集 | active（wire 层） |
| `PRES-048` | error | `binding` 指向字段间序关系 | active |
| `PRES-051` | error | layout mode 或 arrange 越界 | active |
| `PRES-052` | error | slot 名或 `side` 值越界 | active |
| `PRES-053` | error | `$main` 缺失或重复 | active |
| `PRES-054` | error | 嵌套超深度或使用不可嵌套 mode | active |
| `PRES-055` | error | 混用 `mode`+`slots` 与 `blocks` | active |
| `PRES-058` | error | `related-list` 关系不存在或不是 collection edge | active（wire 层） |
| `PRES-070` | **info** | 每条被接受的 advisory | active |
| `PRES-071` | error | advisory effect 不在收紧集 | active |
| `PRES-072` | error | advisory 使 BIR required 字段不可填 | active |
| `PRES-073` | error | advisory `when` 缺席/越界/字段越界 | active |
| `PAT-VAL-020` | error | 纯呈现类 `when` 缺席、算子越界或缺右值 | active |
| `EXPR-PROJ-002` | **info** | 规则绑定约束无闭集 `require`，只能 server-only | active |
| `PRES-015` | — | **未注册**；本文不引用为现行契约 | absent（STALE-PRESENT-1） |

## 8. Spec Impact

**已落地（impl-48，2026-10-20）**：§7.2–§7.4 吸收为 [spec/11-presentation-authoring.md](../spec/11-presentation-authoring.md)（Status: **Normative**）。

| 目标 | 状态 |
|------|------|
| `spec/11-presentation-authoring.md` | 已新建：交互（§2）、布局（§3）、页面与路由（§4）、诊断归属（§5）、符合性（§6） |
| `spec/06 §5.3.1` | `PRES` 语义归属已指向 `spec/11`（分析族 `PRES-033…069` 除外）；逐码条件以 `spec/11` §5 为准 |
| `spec/03 §4.1` | 未改；Target 的 `page_kinds: list,form` 义务保持 |
| `spec/README §2.1` | 已补 `spec/11` 规范性材料行 |
| Level Profiles | 未改；X6 仍在 Profile 外 |
| **未吸收** | §7.0、§7.1、§7.5 仍为本 RFC 条款，不构成 `spec/` 正文 |

## 9. Conformance Impact

- 影响扩展 **`presentation.x6`** only；不影响 Level 1/2。
- 现有 `conformance/extensions/presentation.x6/manifest.yaml` 的 `tests: []`：v1→v2 迁移后没有可执行用例。本 RFC §11 给出用例清单；补 manifest 属后续批。
- §7.2–§7.4 的现行法律为 `spec/11`；本文对应节只作决策档案，MUST NOT 被引用为与 `spec/11` 并列的第二份法律。

## 10. Migration

### 10.1 从 sc-mini 迁入的差异

| 事实 | sc-mini | 父项目（本 RFC 采用） |
|------|---------|------------------------|
| form `mode` | 必填（PRES006） | 必填（`PRES-001`）；`prespec.EffectiveMode` 的 edit 缺省只服务未经校验的调用方 |
| 额外页 | 无 `path` 字段 | `path` + `api` 成对，form-only |
| 交互作者键 | `relations[]` | `interact[]` |
| 布局 | 无 | `layout` 两形 |
| 区域 kind 自检 | registry `render_touches.frontend_blocks` | PS `layout` + Go 闭集 |

### 10.2 已知偏差与 STALE 登记

本 RFC **不**通过新增 Go 或新诊断号来消除以下偏差；它们在此登记，避免被误读为已生效规范。

| 编号 | 现状 | 本 RFC 的处理 |
|------|------|----------------|
| **STALE-PRESENT-1** | 「规则绑定宿主 MUST 为 form 视图」（`PRES-015`）在 `theory/INTERACTION.md` L164/L628 与 `code-mapping.md` §4.12 L353 声称已落地；父项目 `codes.go` **未注册** `PRES-015`，`validateRuleBound` **不校验** `view.Kind == form`。 | 本 RFC **不**把 form-host 写成现行 MUST；[spec/11 §2.2](../spec/11-presentation-authoring.md) 只写代码已执行的规则。`PRES-015` MUST NOT 被引用为当前符合性依据。补实现或标注「未迁移」是后续独立裁决。 |
| **STALE-PRESENT-2** | `render_touches.frontend_blocks` / `PAT-REG-012` 是 sc-mini registry 机制；父项目无该键、无该码、无 `interact.yaml` / `layout.yaml` / `related-list.yaml`。 | 父项目以 PS `layout` 与 Go 闭集替代；本 RFC 不复活 registry 键。`code-mapping.md` 该行为过期落点。 |
| **STALE-PRESENT-3** | RFC-0011 §4.2/§5.4 的 `groups[].interaction` + `interaction_params` 作者形从未落地；真实键是 view 顶层 `interact:`。`spec_v2.go` 亦说明 `ps:interaction` 无 v2 carrier。 | [spec/11 §2](../spec/11-presentation-authoring.md) 以 `interact[]` 为唯一作者面；RFC-0011 该示例应按 §10.3 勘误。 |
| **STALE-PRESENT-4** | `presentation_defaults` 三路合并 loader 未实现（`patterns/registry/crud.yaml` 注释）；`PRES-MERGE-001` 未注册。`spec/03` 却以摘要承载其 MUST。 | 作者**不可**声明 `presentation_defaults`。本 RFC 不立法该机制；`spec/03` 相关段落应读作 proposal-grade。 |

### 10.3 对既有文档的勘误指针（不在本批改写）

- RFC-0011 §4.2/§5.4：示例作者形应改为 `interact:`，或加「非现行作者面」勘误。
- `theory/INTERACTION.md` L164/L628：`PRES-015` 应标注「未迁移·不立法」，直至实现与注册补齐。
- `code-mapping.md` §4.12 L353 与 `REG-012→PAT-REG-012` 行：标为过期落点。
- `spec/03` `presentation_defaults` 段：保留 proposal-grade 标记，不得作为符合性依据。

## 11. Test Plan

目标载体：`conformance/extensions/presentation.x6/`。当前 `tests: []`；以下为待补用例。每条断言「输入 → 诊断码 / 产物」。

| # | 用例 | 期望 |
|---|------|------|
| T1 | view kind 越界 | `PRES-001` |
| T2 | `api` 无 columns | `PRES-001` |
| T3 | list 声明 `mode` | `PRES-001` |
| T4 | form 缺 `mode` | `PRES-001` |
| T5 | form 的 groups 与 fields 字段集不同 | `PRES-001` |
| T6 | emphasis 越界 | `PRES-001` |
| T7 | compose 的 format/parts 不匹配 | `PRES-001` |
| T8 | interact kind 越界 | `PRES-001` |
| T9 | interact 声明 `derived`（含 advisory） | `PRES-023` |
| T10 | 规则绑定类带 `when` | `PRES-001` |
| T11 | 规则绑定类 binding 未解析 | `PRES-013` |
| T12 | binding 指向 invariant | `PRES-024` |
| T13 | binding 指向字段序关系 | `PRES-048` |
| T14 | 纯呈现类缺 `when` / 算子越界 / 缺右值 | `PAT-VAL-020` |
| T15 | 纯呈现类 `when.field` 越界 | `PRES-002` |
| T16 | 纯呈现类声明 `binding` 或 `effect` | `PRES-001` |
| T17 | advisory `effect: reveal` / `hide` | `PRES-071` |
| T18 | advisory `readonly` 作用于 BIR required 字段 | `PRES-072` |
| T19 | advisory `when` 缺席 / 越界 / 字段越界 | `PRES-073` |
| T20 | 被接受的 advisory | `PRES-070`（info，一条 relation 一条） |
| T21 | 规则绑定 constraint 无闭集 require | 接受 + `EXPR-PROJ-002`（info） |
| T22 | layout 声明在 form/api | `PRES-019` |
| T23 | layout mode 越界 | `PRES-051` |
| T24 | arrange 越界 | `PRES-051` |
| T25 | slot 名不属于 mode | `PRES-052` |
| T26 | side-main `side` 越界 | `PRES-052` |
| T27 | `$main` 缺失或重复 | `PRES-053` |
| T28 | 嵌套 depth > 3 或不可嵌套 mode | `PRES-054` |
| T29 | 混用 mode+slots 与 blocks | `PRES-055` |
| T30 | legacy position 越界 | `PRES-018` |
| T31 | 区域 kind 越界 / 缺失 | `PRES-009` / `PRES-001` |
| T32 | 区域 ID 解析后重复 | `PRES-001` |
| T33 | filter-bar `fields` 类型错误 / 越 L3 | `PRES-030` / `PRES-032` |
| T34 | related-list 缺 relation / 关系不存在 | `PRES-030` / `PRES-058` |
| T35 | `path` 与 `api` 不成对 / 非 form / 不以 `/` 开头 | `PRES-001` |
| T36 | 两 view 声明同一 path / 与 Pattern 页面冲突 | `PRES-001` |
| T37 | 额外页实体无 form 页 | `PRES-002` |
| T38 | create 路径含 `:` / edit 路径缺 `:id` 或多 `:` | `PRES-001` |
| T39 | 额外页与默认页内容相同 | 两个 component 文件；`AdditionalPage` 为真 |
| T40 | 同实体同 kind 两条 path-less view | `PRES-001`（**待实现**，见 §13） |
| T41 | 槽位渲染顺序 | 按 mode 声明顺序稳定；golden 可比 |
| T42 | 区域 ID 派生 | `<kind>` / `<kind>-N` 稳定；中间插入不回号 |

## 12. Open Questions

1. **重复 path-less 视图的诊断归属**：本文复用 `PRES-001`。若后续认为它需要独立码，须另开裁决；本批不开号。
2. **`PRES-015` 的归宿**：补实现并注册，或把 theory/code-mapping 标为「未迁移·不立法」。二者不得并存漂移。
3. **`presentation_defaults`**：loader 未实现前，`spec/03` 摘要是否应降级为纯指针，待阶段 B 处理。
4. **X6 conformance 迁移**：`presentation.x6` 的 v1→v2 用例缺口独立于本 RFC。
5. **编号争用**：其它审计域的报告曾建议使用 RFC-0025（KERN 系统列、分层符合性）。本 RFC 按施工单占用 0025 作为 Presentation；后续域 MUST 另取号，避免同号异题。

## 13. Residual

- `spec/06 §5.3` 的 `PRES-*` 逐码登记见批次 4.7；本 RFC §7.6 为 informative 汇总。
- 本批不改 Go、schema、golden、templates `cel_types`；不 regen；不 commit。
- [spec/11 §4.2](../spec/11-presentation-authoring.md) 第 3 条（重复 path-less 视图必须诊断）已由参考实现执行（`internal/presentation/spec.go`）；本条不再有实现缺口。
- `PRES-015`、`PAT-REG-012`、`groups[].interaction`、`presentation_defaults` 四项按 §10.2 登记，不在本批修复。
- 本文不覆盖 analytics 轨 `PRES-033…069` 与 DP 的 `PRES-PROJ-*`；它们各有归属域。
- §7.0、§7.1、§7.5 尚未吸收进 `spec/`；本轮只吸收 §7.2–§7.4。

## 14. Decision Record

| 决策 | 内容 | 依据 |
|------|------|------|
| D1 | 用一份 draft RFC 承载 PS 作者面 MUST 与诊断契约，不纳入 Level Profile | D-37；spec/README §2.2 |
| D2 | 不重复立法 F18 十算子与 RFC-0007 §11.1 label 坐标，只做指针 | 避免第二份法律 |
| D3 | 交互按 Kind 三分；advisory 是标志而非第四类；四限制全部成文 | theory §2.3；`interact.go` |
| D4 | layout 五 mode、两形互斥、`$main` 恰一处、深度 3、arrange 三值 | `layouttree/tree.go`；00-decisions §8 |
| D5 | 额外页 `path`+`api` 成对、form-only、派生自 Pattern form 页、独立 component | `spec_v2.go`；`context_frontend.go` |
| D6 | overlay 只治理未被精确 `path` 命中的 `(entity, kind)` 页面；重复 path-less MUST 诊断，不静默取首 | GAP-PRESENT-4；代码当前取首条，条款先行 |
| D7 | 四项 STALE 只登记，不在本批补 Go 或开新号 | 施工单 4.5；全局禁令 |
