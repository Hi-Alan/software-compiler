# S6a-A 报告：Presentation 与 Interaction Pattern 阶段 A（修订理论文档）

> 🔴 **已裁（2026-10-15，D-37）**：owner 接受本报告正文。Q2/Q3/Q5/Q6 随接受而定。Q1/Q4 本次不开新号，留到派批次 1 时再裁。本轮不派批次 1/2/3。下面 §6 是提问时的原文，保留不改。

- **执行人**：s6a-stage-a（S6a 阶段 A 批次）
- **工作树**：`integrate/sc-mini`
- **日期**：2026-10-15
- **性质**：**纯文档、零代码**。按任务书「阶段 A」修订 5 点，**写完停下等人审**（任务书停止条件）
- **交付物**：`theory/INTERACTION.md`（修订）+ `docs/rfcs/RFC-0011-*.md`（同步修订）+ 本报告
- **未改**任何代码 / `schemas/**` / `internal/**` / `templates/**` / `patterns/**`；**未** `git add` / `git commit`

## 1. 一句话结论

阶段 A 的 5 点在 `theory/INTERACTION.md` §2.3（新增 §2.3.1–§2.3.3）与 §9（§9.1 加「类」列、§9.2/§9.3 对齐、新增 §9.5）落定；因旧形态与本阶段裁决冲突，`RFC-0011` 的 §4.2 / §5.1 / §5.3 / §5.4 / §5.5 / §6 / §8 / §9 已同步修订。每一类关系均给出 ≥1 正例 ≥1 反例（§4）。静态阅读得出结论；**决定类结论**来自 `00-decisions.md §8` 与 `ADR-0001 §9`（已裁决），实现状态为**设计态（未接线）**。

## 2. 5 点落点（`文件:行号`）

| # | 任务书要点 | 落点 |
|---|-----------|------|
| 1 | 三分法 + 每类 effect 闭集 / 条件语言 | `theory/INTERACTION.md:127`（§2.3.1 表格：三类的 Kind / effect 闭集 / 条件语言 / 落点）+ `:598`（§9.1 表格新增「类」列，逐 Kind 标注）+ `:615`（归类合计 5/4/3） |
| 2 | 规则绑定类 `binding: <BIR constraint>`；序关系不可投影 PRES-048 | `theory/INTERACTION.md:147`（§2.3.2：`binding` 4 条纪律，第 4 条 PRES-048 + 落 CEL constraint 引 RFC-0022 §5.3/F32）+ `:628`（§9.3 规则绑定类落点/诊断） |
| 3 | 场景化规则判据：「绕过页面直接调 API 算不算业务错误？」 | `theory/INTERACTION.md:177`（§2.3.3：「算」→ BIR 三作用域 lifecycle `field_rules` / field-security `writable_by` / constraint `on: [action]`，各一例；「不算」→ advisory 4 条限制） |
| 4 | layout 与 split-pane 的分工 | `theory/INTERACTION.md:636`（§9.5 对照表 + 判据） |
| 5 | 改名 `InteractionRule → PatternInteraction`（文档术语） | `theory/INTERACTION.md:145`（§2.3.1 术语说明）+ `:664`（§10 术语隔离） |

支撑性小改（为对齐三分法、非新增范围）：

- `theory/INTERACTION.md:124`（纪律 4 加「三类划分见 §2.3.1」）、`:125`（纪律 5：`derived` 改为「不属呈现侧关系」）、`:105`（§2.3 导语标注「自动合计」归业务层）、`:117`（Effect 示例去掉「派生」）、`:670`（§11 一句话）。
- `docs/rfcs/RFC-0011-*.md:12`（新增 §0 修订横幅）、`:163`/`:167`（§4.2 `condition`→`binding`）、`:194`/`:204`（§5.3 草案形态加 `class` + `binding`）、`:221`（§5.4 用法）、`:227`/`:235`/`:236`/`:239`（§5.5 边界）、`:253`/`:255`（§6 要点）、`:279`（§8 后续工作）、`:268`/`:291`/`:292`（§7/§9 术语清单）。

## 3. 三分法（5 点之 1–2 的核心）

| 类别 | Kind（§9.1 封闭枚举） | 允许的 effect 闭集 | 条件语言 | 落点 |
|------|----------------------|--------------------|----------|------|
| **规则绑定类** | `conditional-reveal` / `enable-disable` / `read-only` / `conditional-required` / `range-gating` | `disable / reveal / hide / require / confirm`（ADR D-pres-2） | **无**（条件在 `binding` 指向的 BIR constraint 里） | PS `relations[]`（`binding` + `effect`） |
| **纯呈现类** | `filter-linkage` / `master-selection` / `selection-action` / `badge-count` | 由 Kind 固定，**无自由 `effect` 参数** | 闭集谓词，**只引用视图内已声明字段 / 槽位** | PS `relations[]` |
| **归业务层** | `derived` / `cascading-select` / `default-value` | PS 不承载 | PS 不写 | CEL computed / lookup filter / BIR 默认值 |

- 规则绑定类的诊断映射：`PRES-013`（binding 未解析）、`PRES-024`（非 validation 约束）、`PRES-015`（非 form 宿主）、`PRES-048`（序关系不可投影）。
- 判据引用：`00-decisions.md §8`、`ADR-0001 §9 D-pres-2/3/4/5/8`、`RFC-0022 §5.3 / F32`、`RFC-0020 §7`、`code-mapping.md`（PRES-013/015/024/048/051–055）。

## 4. 正例 / 反例覆盖（验收项）

| 类别 | 正例 | 反例 | 落点 |
|------|------|------|------|
| **规则绑定类** | `binding: enterprise_requires_credit_code`（`kind: validation`）→ 壳 + 服务端同源 guard | ① `binding` 指向 `must_be_before/after` 序关系 → `PRES-048`；② 指向 `kind: invariant` → `PRES-024`；③ 在 PS 直接写 `condition` 而不写 `binding` → 报错 | `theory/INTERACTION.md:169`、`:171` |
| **纯呈现类** | 分类树 + 状态切换共指表格（`filter-linkage`，Source 均视图内已声明，Condition 闭集谓词） | Source 引用视图外/未声明字段 → 编译错误（§2.3 纪律 2）；把筛选条件写进 BIR 当业务规则（§3.2 反模式） | `theory/INTERACTION.md:619` |
| **归业务层** | 明细数量改→自动合计（CEL computed，RFC-0005）；省市区级联（lookup filter）；选客户→默认币种（BIR 默认值） | 在 PS `relations[]` 声明 `kind: derived` 并自带聚合 → 报错，应改为 CEL computed | `theory/INTERACTION.md:621`、`:137`、`:143` |
| **advisory（§2.3.3）** | 「金额 > 10000 提交前确认」→ `advisory: true` + `when` + `effect: confirm`，发 info 级诊断，后端不生成校验 | ① 隐藏 BIR 必填字段 → error；② 放宽/解除 BIR 约束 → error；③ `when` 引用视图外字段 / 非闭集谓词 → error | `theory/INTERACTION.md:203`、`:205` |

## 5. 同步修订 RFC-0011 的原因（冲突点）

RFC-0011 原文（proposal-grade）与本阶段裁决直接冲突，已同步修订：

1. **§4.2 / §5.3 / §5.4 / §6**：旧形态用 `interaction_params.condition: "host.type == 'vip'"`（把条件写在 PS 里）——违反 D-pres-2「规则绑定类必须写 `binding: <BIR constraint>`，PS 里不写条件」。已全部改为 `binding` + `effect`。
2. **§5.1 / §5.5**：旧形态把 `cascading-select` / `derived` 列为 Interaction Pattern——违反三分法「归业务层不由 PS 声明」。已剔除并标注。
3. **§5.5**：旧文写「页面级 layout 归 PS 管辖」——与 D-pres-5「layout 归原子壳的容器族」不一致；已改为「layout 只管几何分区」，并链到 `INTERACTION.md §9.5`。
4. **§8 / §9**：Kind 计数由「12 个 Interaction Kind」纠正为「9 个（规则绑定 + 纯呈现），3 个归业务层」。

## 6. 待 owner 裁决（**只登记，不代裁**）

| # | 事项 | 证据 / 现状 | 为何需裁决 |
|---|------|------------|-----------|
| Q1 | **advisory 的 info 级降级诊断无码号位** | `ADR-0001 §9 D-pres-4`：ADR 原文「每条 advisory 发一条 info 级降级诊断」+「**码待 S2a 分配**」；`code-mapping.md` 与 `internal/diagnostic/codes.go` 均**无** advisory 码（Grep 全仓 `advisory` 仅命中决策/任务文档） | 号位分配属诊断码唯一映射（`00-decisions.md §11`「由 S2a 维护」），S6a 阶段 B 需用它。**非本任务可裁** |
| Q2 | **`patterns/interaction/conditional-reveal.yaml` 用的 `condition` 与本阶段裁决冲突** | 该文件（父项目 2026-10-03，RFC-0011 §5 产物）以 `slots[0].condition`（BIR 字段表达式）驱动；与 D-pres-2「写 `binding`、PS 不写条件」冲突。该文件**不在本任务允许写入清单内** | 需 owner 裁决重做（`condition`→`binding` 的具体语法、哪些 Kind 保留）。**本任务刻意未改** |
| Q3 | **纯呈现类的 effect 闭集未被上位裁决显式命名** | `00-decisions.md §8` / `ADR D-pres-2` 只给规则绑定类显式 `effect` 闭集；纯呈现类只写「只能引用视图内槽位、条件用闭集谓词」 | 本文档按「该类四个 Kind 各自固定效应即其闭集、无自由 `effect` 参数」表述；若 owner 希望有显式 effect 枚举名（如 `filter/select/enable-action/count`），需裁决并可能动词汇表 |
| Q4 | **PS 声明「归业务层」Kind 时应报的码未分配** | 正文要求「PS 若声明 `derived` 等 MUST 报错并提示正确写法」，但无对应诊断码 | 需号位裁决（与 Q1 同族），S6a 阶段 B 需要 |
| Q5 | **`PRES-048` 的落地批次与 S6a 排期不一致** | `code-mapping.md:352` 标 `PRES-048` 为「**呈现层检查，S7a 落地**」；而 S6a 阶段 B 批次 1 的校验（规则绑定类 `binding` 必须指向存在的 constraint）在语料上会先撞到序关系 | 属**排期/归属**问题，需 owner 决定 PRES-048 是否提前到 S6a 落地 |
| Q6 | **ADR D-pres-4 措辞与实现事实的偏差（文档回注，非改代码）** | ADR D-pres-4 写「`on: [action]`……**需要扩展到 validation**」；实现上已合法（`internal/diagnostic/codes.go:191-196` `PAT-VAL-021`：`on` 对 precondition 与 validation 均可；`RFC-0020 §7`） | 按「本文与代码事实冲突，停下来报告」纪律登记；**是否回注 ADR 正文**由 owner 定，本任务未改 ADR |

> Q6 性质说明：这不是「需改 BIR 原语 / 需动 `schemas/` / 需动 `target.yaml` 词汇表」，而是**ADR 正文与既有实现的口径差**，故仅登记。

## 7. 未触发的情形（对照任务书硬约束）

- ✅ 未改 BIR 原语、未动 `schemas/`、未动 `target.yaml` 词汇表、未新增诊断码号位（只登记，见 Q1/Q4）。
- ✅ 未写任何代码；未改 `internal/**`、`templates/**`、`patterns/**`、`PROGRESS.md`、其它 `docs/planning/**`。
- ✅ 未碰兄弟会话文件（`internal/conformance/targetlayer.go`、`AGENTS.md`、`AGENTS-*.md`、`.workbuddy/memory/**`）。
- ✅ 未 `git add` / `git commit`（由 lead 代提）。

## 8. 证据强度与后续

- **决定类结论**（三分法、binding、PRES-048、advisory 4 限制、layout/split-pane 分工、改名）来源为 `00-decisions.md §8` 与 `ADR-0001 §9` 的**已裁决**条目，强度 = 决定。
- **实现状态**（`relations[]` 字段、advisory 接口、info 诊断码）为**设计态、未接线**；本阶段只写规范，不声称已实现。
- **外部参考实现**（只读，`SC/`）用于对齐语义（`SC/patterns/registry/interact.yaml` 的 boundaries、`layout.yaml` 的 5 mode / arrange / max_depth 3、`related-list.yaml`、`SC/docs/layout-showcase.md`），**未搬运代码**。
- 阶段 A 到此**停下等人审**；阶段 B（interact → layout → blocks 三批代码）不在本报告范围。
