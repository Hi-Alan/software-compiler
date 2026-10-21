# 11 — Presentation Authoring（X6）

> **Status:** Normative（cap-audit GAP-PRESENT-1…4；吸收 RFC-0025 §7.2–§7.4）
> **Version:** 0.3.0-rc.1
> **Layer:** Presentation Spec 作者面（`presentation.x6`）；不新增 Kernel 概念
> **Profile:** **不在** Level 1/2 符合性范围内（D-37、[README §2.2](README.md)）

---

## 1. Purpose

本章是 Presentation Spec（PS，`presentation.x6`）**作者面**的规范落点：作者能声明什么，编译器必须拒绝什么。范围是三块：

| 主题 | 本章位置 | 来源 |
|------|----------|------|
| 交互三分法、advisory 四限制、槽位宇宙 | §2 | RFC-0025 §7.2（GAP-PRESENT-1） |
| 布局区域几何 | §3 | RFC-0025 §7.3（GAP-PRESENT-2） |
| 额外页 `path`+`api`、overlay-vs-page、component 折叠 | §4 | RFC-0025 §7.4（GAP-PRESENT-3/4/7） |

本章**不**覆盖 `views[]` 字段形（RFC-0025 §7.1）、区域 kind 参数面（RFC-0025 §7.5）与 `includes[]` 的投影语义（[spec/09](09-data-projection.md)）。

**Normative requirement：** 声明支持 `presentation.x6` 的实现 MUST 满足 §2–§4。本章是 **extension-only**：

- MUST NOT 被读作 Level 1/2 的新增门槛；
- 未声明该扩展的实现 MAY 不实现本章，且 MUST NOT 因本章被判定为 Level 1/2 不符合；
- 本章不改变 [spec/03 §4.1](03-patterns.md) 的 Target `page_kinds: list,form` 义务。

**指针（本章不重复立法）：**

| 主题 | 唯一真值 |
|------|----------|
| `when` 的闭集谓词与十算子 | [RFC-0020](../docs/rfcs/RFC-0020-action-contract.md) §6 / F18 |
| view / column / field / enum label 的 key 坐标 | [RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md) §11.1 |
| `includes[]` 的 L1–L4、授权分拣、`PRES-PROJ-*` | [spec/09](09-data-projection.md)、RFC-0027 |
| 诊断命名空间、族登记与状态语义 | [spec/06 §5.3](06-processing-and-diagnostics.md) |

---

## 2. Interaction（交互）

### 2.1 分类是 Kind 的函数

`interact[].kind` MUST ∈ 以下 12 项闭集，并按 Kind 自动归入三类；作者 MUST NOT 自行声明类别。

| 类别 | Kind | 允许的 effect | 条件语言 |
|------|------|---------------|----------|
| 规则绑定类（5） | `conditional-reveal`、`enable-disable`、`read-only`、`conditional-required`、`range-gating` | `disable / reveal / hide / require / confirm` | **无**；条件在 `binding` 指向的 BIR constraint |
| 纯呈现类（4） | `filter-linkage`、`master-selection`、`selection-action`、`badge-count` | 由 Kind 固定；MUST NOT 写 `effect` | `when` 闭集谓词，只引用本 view 槽位 |
| 归业务层（3） | `derived`、`cascading-select`、`default-value` | PS 不承载 | PS 不承载 |

1. Kind 越界 → `PRES-001`。
2. 归业务层 Kind MUST 被拒 → `PRES-023`，且诊断 MUST 给出正确落点（CEL computed / lookup filter / BIR default）。
3. 第 2 条的拒绝先于 `advisory` 判定：带 `advisory: true` 的归业务层 Kind 仍 MUST 被拒。

### 2.2 规则绑定类

1. MUST 声明 `binding`，且 MUST 解析到**宿主实体**上已声明的 BIR constraint；未解析 → `PRES-013`。
2. 被绑定的 constraint MUST 为 `kind: validation`；其他 kind → `PRES-024`。
3. `binding` MUST NOT 指向字段间序关系；违反 → `PRES-048`。
4. MUST 声明 `effect`，且 MUST ∈ `disable | reveal | hide | require | confirm`；缺席或越界 → `PRES-001`。
5. MUST NOT 声明 `when`；违反 → `PRES-001`。条件的所有权在 BIR constraint。
6. MUST 声明 `target`；`source` 可选。二者 MUST 为本 view 已声明的槽位（§2.5）；越界 → `PRES-002`；`target` 缺席 → `PRES-001`。
7. 被绑定 constraint 无闭集 `require` 形态时，关系 MUST 被接受但标为 server-only，并发 `EXPR-PROJ-002`（info）。这不构成拒绝。
8. `target: submit` 是表单提交控件的保留名，仅允许用于 `advisory: true` + `effect: confirm`。其他类 MUST NOT 依赖它：规则绑定类按普通槽位检查（通常 → `PRES-002`），纯呈现类与 advisory 的非 confirm 组合 → `PRES-001`。

### 2.3 纯呈现类

1. MUST NOT 声明 `binding`；违反 → `PRES-001`。
2. MUST NOT 声明 `effect`；违反 → `PRES-001`。效应由 Kind 固定。
3. MUST 声明 `when`，且 `when.op` MUST ∈ RFC-0020 F18 的十算子集合；越界或缺失 → `PAT-VAL-020`。
4. 需要右值的算子 MUST 声明非空 `values`；违反 → `PAT-VAL-020`。
5. `when.field` MUST 为本 view 已声明的槽位；违反 → `PRES-002`。
6. MUST 声明 `target`；`source` 可选；槽位规则同 §2.2 第 6 条。
7. **宿主**：本类关系的固定效应读取 list 的行与筛选条，因此 MUST 仅声明在 `kind: list` 的 view 上；其他 kind → `PRES-015`。
8. **普通列**：`source`、`target`、`when.field` MUST 为 list 的普通列（非 compose 列，也不是 compose 列的 `parts`）。compose 列及其 parts 不承载单一行取值，引用 → `PRES-002`。
9. **固定效应**：四个 Kind 的效应如下表；实现 MUST 按下表渲染，MUST NOT 为某个 Kind 自选效应。

   | Kind | `source` | `target` | `when` 求值对象 | 固定效应 |
   |------|----------|----------|-----------------|----------|
   | `filter-linkage` | filter-bar 已提供的列（必填） | 查询可筛列（DP L3 `FilterKeys`） | filter-bar 当前值 | `when` 成立时，把 `{target: filterValues[source]}` 并入该 list 读的过滤对象 |
   | `badge-count` | 可选（不参与效应） | 普通列（徽标锚点） | 行 | 徽标显示**当前已加载行**中满足谓词的行数，文案 MUST 注明“当前页” |
   | `master-selection` | 可选（不参与效应） | 普通列（详情取值） | 行 | 开启单选列；选中行满足谓词时，表格下方详情条显示该行 `target` 列的值 |
   | `selection-action` | 可选（不参与效应） | 普通列（批量条目标签） | 行 | 选中非空且**每个**选中行都满足谓词时，启用本页所有 selection-bound 集合动作；多条该 Kind 取合取 |

   说明：

   - `filter-linkage` 的 `source` 与 `when.field` MUST 是同一 filter-bar 声明的字段，`target` MUST ∈ 该 list source 的 `FilterKeys`；违反 → `PRES-032`。`when` 求值对象是 filter-bar 的当前值，不是行。
   - `selection-action` 没有“关系→具体动作”的绑定字段，因此门控本页全部 selection-bound 集合动作；`target` 只用于批量条目标签。
   - compose 列继续按其自身声明渲染，但 MUST NOT 作为本类关系的宿主槽位（第 8 条）。

### 2.4 advisory 通道与四限制

`advisory: true` 不是第四类；它按标志路由，可出现在任一非业务层 Kind 上（典型用法是复用规则绑定类的 Kind），但不绑定 BIR constraint。

1. **只收紧**：`effect` MUST ∈ `require | readonly | disable | confirm`；其他值（含 `reveal`、`hide`）→ `PRES-071`。缺席或非闭集 → `PRES-001`。
2. **不得让 BIR 必填字段不可填**：当 `effect` 为 `readonly` 或 `disable` 且 `target` 在 BIR 中为 `required` → `PRES-072`。
3. **条件闭集且限视图内**：MUST 声明 `when`；`when` MUST 为闭集谓词，且只引用本 view 槽位。缺席、越界算子、缺右值、越界字段 → `PRES-073`。
4. **不得静默生效**：每一条被接受的 advisory MUST 发一条 `PRES-070`（info）。一条 relation 一条通知，不得按 view 合并。
5. MUST NOT 声明 `binding`；违反 → `PRES-001`。
6. MUST 声明 `target`；`source` 可选；`target: submit` 仅在 `effect: confirm` 时合法；其他情况 → `PRES-001`。
7. advisory 产生的约束只在前端生效；后端 TIR MUST NOT 生成对应校验。

### 2.5 槽位宇宙

关系可引用的槽位是**本 view 自己声明的**字段集合：form 的 `fields` / `groups[].fields` / `blocks[].fields`；list 的 `columns[].name` 与 compose 的 `parts`。跨 view 引用 MUST 被拒（→ `PRES-002`）。纯呈现类在本集合之上另有普通列限制（§2.3 第 8 条）：compose 的 `parts` 虽然是槽位，但不承载该类的单一行取值。

---

## 3. Layout geometry（布局区域几何）

1. `layout` MUST 仅声明在 `kind: list` 的 view 上；其他 kind → `PRES-019`。
2. `layout` 有两种作者形，MUST 互斥：`mode` + `slots`（命名模板）与 `blocks`（legacy 三区）。混用 → `PRES-055`。
3. `mode` MUST ∈ `side-main | dbl-side | stack-2 | stack-3 | nsew`；越界 → `PRES-051`。
4. `slots` 的键 MUST ∈ 该 mode 声明的槽位集；越界 → `PRES-052`。缺省的槽位表示空，不报错。槽位集合：

   | mode | slots |
   |------|-------|
   | `side-main` | `side`、`main` |
   | `dbl-side` | `start`、`main`、`end` |
   | `stack-2` | `top`、`bottom` |
   | `stack-3` | `top`、`middle`、`bottom` |
   | `nsew` | `north`、`south`、`west`、`east`、`center` |

5. `side` 仅在 `side-main` 上有效。在 `side-main` 上 MUST ∈ `start | end`，其他值 → `PRES-052`；在其他 mode 上不产生效果。
6. 每个槽位 MUST 恰为以下四形之一：`$main` 标记、block 列表、嵌套 template、arrange 组。一槽两形 → 解码错误 `PRES-001`。
7. 整棵布局树 MUST 恰有一个 `$main`；缺失或多于一个 → `PRES-053`。`side-main`、`stack-3`、`nsew` 可在省略时落到默认主槽；`dbl-side`、`stack-2` MUST 显式写出。
8. 嵌套 MUST ≤ 3 层（根计 1）；嵌套 template 的 mode MUST ∈ `side-main | stack-2 | stack-3`。违反 → `PRES-054`。
9. `arrange` MUST ∈ `stack | row | grid`；越界 → `PRES-051`。`grid` 未声明 `columns` 时默认 2。arrange 的 `items` MUST 为 `$main` 或 block。
10. legacy `blocks[].position` MUST ∈ `top | bottom | sidebar`；越界 → `PRES-018`。legacy 形由编译器合成为同一棵树；深度上限只约束作者书写的 mode 形，不约束合成树。
11. block `kind` MUST ∈ `stat-bar | breakdown-table | filter-bar | related-list`；越界 → `PRES-009`；缺失 → `PRES-001`。
12. block `id` 可省略；实现 MUST 按 `<kind>` / `<kind>-N`（同类序号）派生稳定 ID。解析后 ID 在同一 view 内 MUST 唯一；重复 → `PRES-001`。
13. `layout` 缺席表示该页无声明区域，页面按原样渲染；它 MUST NOT 被解释为空布局。

---

## 4. Pages and routing（页面与路由）

### 4.1 额外页（`path` + `api`）

1. `path` 与 `api` MUST 成对出现；只写一个 → `PRES-001`。
2. `path` + `api` MUST 仅用于 `kind: form`；其他 kind → `PRES-001`。
3. `path` MUST 以 `/` 开头；同一文档内两条 view MUST NOT 声明同一 `path`；`path` MUST NOT 与 Pattern 已产出的页面路径相同。违反 → `PRES-001`。
4. 额外页 MUST 从该实体由 Pattern 产出的 form 页派生；实体无 form 页 → `PRES-002`。
5. 派生时只覆盖四个事实：`path`、`api`、`mode`、字段集 / blocks。其余事实（label、lifecycle、派生动作）MUST 继承，不得由 PS 重述。
6. 额外页声明的字段名 MUST 按 **Pattern 的字段集**解析，而不是按可能已被 path-less overlay 收窄的默认页解析。
7. `path` MUST 是页自身的路由；MUST NOT 由兄弟页路径拼接（不得自动加 `/create` 或 `/:id/edit`）。
8. `path` 与 `mode` MUST 一致：`create` 路径 MUST NOT 含以 `:` 开头的段；`edit` 路径 MUST 恰含一个 `:id` 段，且不得含其他 `:` 段。违反 → `PRES-001`。
9. `api` MUST 命名一个已存在的 `APICap.Name`；存在性交叉核对归 `WIRE-001`，本 pass MUST NOT 复制该检查。
10. 每条额外页 MUST 获得独立 component 文件，即使内容与默认页完全相同。该页 MUST 带 `AdditionalPage` 标记并传递到渲染层。

### 4.2 overlay-vs-page 选择律

**Normative requirement：** 页面解析 MUST 按以下顺序进行：

```
给定 (entity, kind, pagePath)
  1. 若 pagePath 非空：找 (path == pagePath && entity && kind) 的 view
  2. 否则 / 未命中：找第一条 (path == "" && entity && kind) 的 view
  3. 都未命中：无 PS 声明，页面按 Pattern/BIR 渲染
```

1. path-less view MUST 仅作为其 `(entity, kind)` 的 overlay：它治理该实体该 kind 下**未被精确 `path` 命中的**页面，且 MUST NOT 产出路由。
2. 带 `path` 的 view MUST 只治理其自身路径的页面；MUST NOT 治理同实体的兄弟页。
3. 同一 `(entity, kind)` 存在**多条** path-less view 时，实现 MUST 发出 error 诊断（复用 `PRES-001`；本章不开新号），MUST NOT 静默取首条。诊断 MUST 点名冲突的 view id。
4. 作者要新增页面 MUST 使用 `path`；用 overlay 造页 MUST 被拒（即第 1 条）。

> **Informative：** 参考实现已在结构校验阶段执行第 3 条（[`internal/presentation/spec.go`](../internal/presentation/spec.go) `pathlessOwner`）。条款效力不取决于该实现状态。

### 4.3 component 文件折叠律

1. 内容相同的**生成页**兄弟 MAY 共用一个 component 文件；判定 MUST 忽略 `path`、`mode`、`AdditionalPage`。
2. 作者声明的额外页（`AdditionalPage`）MUST NOT 被折叠进生成页文件，也 MUST NOT 成为后续生成页的折叠种子。

---

## 5. Diagnostics

本章引用码的 **Condition 归属在本节**；命名空间、severity 政策与状态语义仍以 [spec/06 §5.3](06-processing-and-diagnostics.md) 为准。本节不新增号位。

**N4 许可（[spec/06 §5.3.3](06-processing-and-diagnostics.md)）：** `PRES-001`、`PRES-002`、`PRES-015` 与 `PRES-032` 在本章承载多个 Condition（见下表）。作者按**诊断位置**（view / relation / column / path 字段）与 message 区分；`PRES-032` 的两组 Condition 还按位置分界：filter-bar 半边落在 `layout[...]`，纯呈现 linkage 半边落在 `interactions`。实现 MUST NOT 因为一号多义而省略定位信息。

**本章不承载的 `PRES` 码：** `PRES-030/058`（区域 kind 参数面）仍以 RFC-0025 §7.5 为准；`PRES-032` 的 filter-bar 半边（bar 字段越出 L3 闭集、重复字段、页面无 list source、list source 不声明 filter query key）属 RFC-0025 §7.5 的现状，纯呈现 linkage 的查询面半边归本章 §2.3；`PRES-033…069` 属分析族（RFC-0026）；`PRES-PROJ-*` 属 [spec/09](09-data-projection.md)。

| Code | Severity | 本章 Condition |
|------|----------|----------------|
| `PRES-001` | error | 关系或布局的**声明形**违规；`path`/`api` 配对、重复、与 Pattern 路径或 `mode` 冲突；同一 `(entity, kind)` 多条 path-less view；block 缺 `kind` 或 ID 解析后重复 |
| `PRES-002` | error | 关系槽位越出本 view；纯呈现关系的 `source`/`target`/`when.field` 不是 list 的普通列（compose 列或其 `parts`）；额外页实体无 form 页 |
| `PRES-003` | error | PS 的 `app` 与 BIR 文档的 `app` 不符（两处都非空才比较） |
| `PRES-009` | error | 区域 kind 越界 |
| `PRES-013` | error | 规则绑定 `binding` 未解析到宿主约束 |
| `PRES-015` | error | 交互宿主不是能渲染该关系的视图：规则绑定类 MUST 在 `kind: form`；纯呈现类 MUST 在 `kind: list` |
| `PRES-018` | error | legacy 布局 position 越界 |
| `PRES-019` | error | `layout` 声明在非 list view 上 |
| `PRES-023` | error | 声明归业务层 Kind |
| `PRES-024` | error | `binding` 指向非 `validation` 约束 |
| `PRES-032` | error | 纯呈现 `filter-linkage` 的查询面不成立：`source`/`when.field` 不是 filter-bar 提供的字段，或 `target` 不在 list source 的 `FilterKeys` 内（filter-bar 半边的 Condition 见上） |
| `PRES-048` | error | `binding` 指向字段间序关系 |
| `PRES-051` | error | layout mode 或 arrange 越界 |
| `PRES-052` | error | slot 名或 `side` 值越界 |
| `PRES-053` | error | `$main` 缺失或重复 |
| `PRES-054` | error | 嵌套超深度或使用不可嵌套 mode |
| `PRES-055` | error | 混用 `mode`+`slots` 与 `blocks` |
| `PRES-070` | **info** | 每条被接受的 advisory |
| `PRES-071` | error | advisory effect 不在收紧集 |
| `PRES-072` | error | advisory 使 BIR required 字段不可填 |
| `PRES-073` | error | advisory `when` 缺席 / 越界 / 字段越界 |
| `PAT-VAL-020` | error | 纯呈现类 `when` 缺席、算子越界或缺右值 |
| `EXPR-PROJ-002` | **info** | 规则绑定约束无闭集 `require`，只能 server-only |

---

## 6. Conformance

- **PS-CONF-001（执法）**：声明支持 `presentation.x6` 的实现 MUST 执行 §2–§4，且 MUST NOT 静默接受或静默丢弃违反本章的声明。
- **PS-CONF-002（advisory 可见）**：每条被接受的 advisory MUST 产生 `PRES-070`；info 级 MUST NOT 使编译失败（[spec/06 §5.3.4 S6](06-processing-and-diagnostics.md)）。
- **PS-CONF-003（解析确定性）**：overlay 解析 MUST 遵循 §4.2 的顺序；重复 path-less view MUST 报 error，MUST NOT 取首条。
- **PS-CONF-004（诊断归属）**：§5 的 Condition MUST 产生对应诊断，MUST NOT 产生未登记的 `PRES` 码。

本章不在 Level 1/2 Profile 的闭集内。Level 1/2 的符合性判定 MUST NOT 引用本章；X6 的符合性声称 MUST 标注为 **extension-only**。

---

## 7. Traceability

| 主题 | 链接 |
|------|------|
| 本仓 RFC | [RFC-0025](../docs/rfcs/RFC-0025-presentation-spec-x6.md)（§7.2–§7.4 已吸收；§7.1/§7.5 仍为 RFC 条款） |
| 决策记录 | D-37（PS 不纳入 Level Profile）、[README §2.2](README.md) |
| 能力审计 | [CAP-PRESENT-review](../docs/planning/integrate-sc-mini/reports/sc-mini-capability-audit-2026-10-19/CAP-PRESENT-review.md)（GAP-PRESENT-1…4） |
| 设计论述（Informative） | [theory/PRESENTATION.md](../theory/PRESENTATION.md)、[theory/INTERACTION.md](../theory/INTERACTION.md) §2.3、§9.1 |
| 参考实现 | [`internal/presentation`](../internal/presentation)、[`internal/layouttree`](../internal/layouttree)、[`internal/prespec`](../internal/prespec) |
| 诊断登记 | [spec/06 §5.3.1](06-processing-and-diagnostics.md)（`PRES` 族） |
| 相邻域 | [spec/09](09-data-projection.md)（`PRES-PROJ-*`）、[spec/03 §4.1](03-patterns.md)（Target `page_kinds`） |
