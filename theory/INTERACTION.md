# Interaction Pattern
## 交互模式（呈现侧）

> Business Pattern answers *what constructs exist*.
>
> Interaction Pattern answers *how a user completes an operation flow*.
>
> Neither should impersonate the other.

Interaction Pattern 是学派在呈现侧的**可执行模式库**：与 [POEA](POEA.md) 业务 Pattern **分仓**，挂在 [Presentation Spec](PRESENTATION.md) 上，向 Frontend Target IR 展开页壳、步骤与槽位。控件皮肤归 Renderer；权限真相归 BIR。

本文是 Interaction Pattern 的**权威正文**。Presentation Spec 只保留边界摘要并链回本文。候选 ≠ 已入库 ≠ 已接线；本轮不改 `presentation.spec.schema.yaml`，不接通 Expand Pass。

---

## 1. 立论：重复发生在「壳」，不在像素

企业后台的交互重复，很少是「再发明一种按钮圆角」，而是同一批骨架：

- 列表进详情、详情进编辑；
- 侧栏改一行、弹层确认删除；
- 多步建单、多选批量改状态；
- 无数据时给一句引导而不是空白表。

若每个项目都手写 wizard / 抽屉 / 批量栏，呈现层会变成第二个「手写前端仓库」：模型外扩展膨胀，生成系统也无法保持 UI 家族一致性。解决办法与 POEA 同构——**有限、可执行、可组合的模式库**——但库必须与业务 Pattern 分仓：

```text
POEA 业务 Pattern  →  BIR 构造（动作、状态、权限）
Interaction Pattern →  PS / Frontend IR 展开（页壳、步骤、槽位）
Renderer            →  具体控件与皮肤
```

| 无 Interaction Pattern | 有 Interaction Pattern |
|------------------------|------------------------|
| 特异交互大量进入受控扩展 | 常见壳入库，受控扩展留给真正特异的部分 |
| 各页交互习惯漂移 | 同一词表展开 → UI 家族一致 |
| AI/产品各自发明流程壳 | 推荐与审查落在封闭词表上 |

`approval` 是业务；「审批用几步向导还是侧栏编辑」才是交互 Pattern——二者可组合，不可互相替代。

### 1.1 复杂度：目录可以厚，Registry 必须瘦

词表行数本身不是主风险；**假入库 + 组合名增殖**才是。

| 量级 | 判断 |
|------|------|
| 经验目录（候选，给人读） | 可写到约 15–20 条——目录成本低 |
| 真正入库（可 Expand、有 Invariants） | 首批宜 **≤10**；稳态目标 **低两位数（约 12–18）** |
| 危险信号 | 每年净增 >3 且无法证明正交；或 ad-hoc 组合名（如 `drawer-edit`）单独入库（注：受控页面组合层（§8）的 Name 为审查过的例外，不计入此信号；原子层仍禁止组合名） |

无 Pattern 时，受控扩展中的手写壳随页面线性增长；有限词表把复杂度从「每页一套」收成「库 + 参数」。系统复杂度应看 **Expand 实现 + 组合规则**，不是 Markdown 行数。发散时修订库或合并参数，**禁止**放宽为开放页面编排 DSL。

收敛假设（informative，同 POEA 命题精神）：企业后台交互重复度高，低两位数交互 Pattern 即可覆盖结构化 UI 的绝大部分。

---

## 2. 形式化

对齐 POEA 六元组精神，名称区分以免与业务 Pattern 混淆：

```
InteractionPattern = (Name, Intent, Params, Requires, Expansion, Invariants)
```

| 成分 | 含义 | 例（`wizard`） |
|------|------|----------------|
| Name | 全局唯一标识（kebab-case） | `wizard` |
| Intent | 面向人的意图，供选型与 AI 推荐 | 「多步收集字段后一次提交」 |
| Params | 类型化参数（可有缺省） | `steps: [{ fields: [...] }]` |
| Requires | 对宿主视图 / BIR 符号的前置条件 | 宿主实体存在；引用字段 ∈ 实体 |
| Expansion | PS / Frontend IR 上的确定性展开 | 注入步骤槽、下一步/提交导航、缺省校验时机 |
| Invariants | 展开后可机械检查的性质 | 每步字段 ⊆ 视图消费集 ⊆ 授权可见集 |

**纪律：**

1. Expansion **MUST NOT** 改写 BIR 业务语义（不增删实体规则、不改权限）。
2. Requires 只做**符号引用**；「谁能看见」仍由 BIR 权限族决定。
3. 入库须证明**正交性**（不可由既有交互 Pattern 组合表达）。
4. 组合名（如「抽屉里的编辑表单」）优先写成 **A ⊕ B**，不另立 Name。

### 2.1 与业务 Pattern 对照

| | 业务 Pattern（POEA） | Interaction Pattern（本文） |
|--|---------------------|---------------------------|
| 回答 | 业务上有什么构造 | 用户怎样完成一次操作流 |
| 例 | `approval`、`crud`、`ownership` | `wizard`、`list-page`、`drawer` |
| 换前端框架 | BIR 不变 | PS / 交互 Pattern 不变；Renderer 换皮 |
| 换业务规则 | 改 BIR / 业务 Pattern | 通常不动交互 Pattern |
| 展开落点 | Business IR | PS / Frontend Target IR |

### 2.2 分层边界

| 层 | 回答 | 禁止 |
|----|------|------|
| **BIR / POEA** | 有什么、规则、谁能做什么 | 页壳、步骤 UI、组件名 |
| **Presentation Spec** | 露出哪些字段、列序、强调；可**绑定** Interaction Pattern | CSS、任意 JS、权限规则 |
| **Interaction Pattern** | 操作流的壳与槽位如何展开 | 改业务语义、充当安全边界 |
| **Renderer** | 控件映射、主题、动效 | 重定义业务或交互词表 |
| **受控扩展** | 未入库的特异交互 | 悄悄混入生成物而不登记 |

MVP 的 `views.kind: list | form` 是结构壳的**极薄占位**。完整绑定（如 `interaction: wizard`）为未来语法；未入库继续走受控扩展，并计入 [BOSE §6](BOSE.md) 的模型外扩展占比。

### 2.3 关系元组（Cross-Slot Relation）

原子壳描述「一个槽位长什么样」；但页面内**组件之间存在交流**：分类树/状态切换共同作为表格筛选条件；选中「其他」后显隐补充输入框；改 detail 数量后自动重算合计。这类「组件→组件」的影响不是壳，故引入独立形式对象——**跨槽关系（Relation）**，与原子壳、页面组合（§8）并列（其中「自动合计」按 §2.3.1 **归业务层**，不再由 Relation 承载）：

```
Relation = (Kind, Source, Target, Condition, Effect)
```

| 成分 | 含义 | 例（`filter-linkage`） |
|------|------|------------------------|
| Kind | 关系种类（封闭枚举，见 §9） | `filter-linkage` |
| Source | 触发侧槽位/控件（引用视图内已声明槽） | 分类树槽、状态切换控件 |
| Target | 受影响的槽位/控件 | 表格组件 |
| Condition | 触发约束（可选，如取值等于某枚举） | `source.value == "other"` |
| Effect | 对 Target 的确定效应（语言随 §2.3.1 的类别而定） | 追加筛选条件 / 显隐 / 收紧呈现态 |

**纪律（与壳同构）：**

1. Relation **MUST NOT** 改写 BIR 业务语义；它只描述呈现/交互层的可观测效应。
2. Source / Target 须引用视图内**已声明**的槽位或字段；引用失效 MUST 为编译错误（接线后兑现）。
3. Condition / Effect 须**声明式**、可机械求值；**禁止**内嵌 JS / HTML / 任意脚本。
4. 关系种类属**封闭枚举**（三类划分见 §2.3.1）；超出枚举的联动走受控扩展并登记，禁止放宽为开放规则引擎。
5. 派生类（`derived`）**不属呈现侧关系**：其聚合/计算语义归 CEL computed / Expression（[RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md)），§2.3.1 把它归入「归业务层」，MUST NOT 写进视图的 `relations[]`。

#### 2.3.1 三分法：规则绑定类 / 纯呈现类 / 归业务层

> **依据**：[00-decisions.md §8](../docs/planning/integrate-sc-mini/00-decisions.md)、[ADR-0001 §9 D-pres-2](../docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md)。本节的分类不改变 §9 的 Kind 封闭枚举，只把每个 Kind 归到**它该住的层**。

呈现侧的跨槽关系（Relation）按「规则的所有权」分三类。分类不是风格问题——它决定这条关系**住在哪一层**、**允许写什么 effect**、**条件用什么语言**、**编译期怎么校验**：

| 类别 | Kind（§9.1 封闭枚举） | 允许的 effect 闭集 | 条件语言 | 落点 |
|------|----------------------|--------------------|----------|------|
| **规则绑定类** | `conditional-reveal` / `enable-disable` / `read-only` / `conditional-required` / `range-gating` | `disable / reveal / hide / require / confirm`（D-pres-2） | **无**——条件由 `binding` 指向的 BIR constraint 承载，PS 内**不写**条件 | PS `relations[]`（`binding` + `effect`）；规则真相在 BIR constraint |
| **纯呈现类** | `filter-linkage` / `master-selection` / `selection-action` / `badge-count` | 由 Kind 固定：该类四个 Kind 各自的呈现效应即其闭集，**无自由 `effect` 参数** | 闭集谓词，且**只能引用视图内已声明的字段 / 槽位** | PS `relations[]`；不引用任何 BIR constraint |
| **归业务层** | `derived` / `cascading-select` / `default-value` | **PS 不承载 effect** | **PS 不写条件** | 分别归 CEL computed / lookup 的 filter / BIR 默认值；不由 PS 声明 |

对 §2.3 元组 `Relation = (Kind, Source, Target, Condition, Effect)` 的三类特化：

- **规则绑定类**：`Condition` **缺席**（其内容在 `binding` 指向的 BIR constraint 里）；`Effect ∈ {disable, reveal, hide, require, confirm}`。
- **纯呈现类**：`Condition` 为**闭集谓词**且只引用视图内字段；`Effect` 由 `Kind` 固定，不是自由值。
- **归业务层**：三者都不在 PS 里；PS 若声明它们 MUST 报错并提示正确写法（例如 `derived` 应改为 CEL computed）。

**术语（仅为文档术语，不改代码）**：本节与 §9 的「Interaction Pattern / 跨槽关系」是**呈现侧**概念。Pattern 侧（能力合并代数、`internal/pattern/interaction.go`）的 `InteractionRule` 已改名 `PatternInteraction`（[ADR-0001 §9 D-pres-8](../docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md)，2026-10-03 实施）——二者**同名不同义，不得混用**；「Interaction Pattern」这个名字留给呈现侧。

#### 2.3.2 规则绑定类：`binding: <BIR constraint>`

规则绑定类的关系**不写条件**，只写「绑定哪条 BIR 规则 + 呈现成哪种 effect」：

```yaml
# 叙事示例——非现行 schema
views:
  - id: customer.form.edit
    kind: form
    relations:
      - kind: conditional-required            # 规则绑定类
        source: enterprise_type               # 视图内已声明字段
        target: unified_social_credit_code
        binding: enterprise_requires_credit_code   # MUST 指向宿主实体上已存在的 BIR constraint
        effect: require
```

1. **`binding` 必须指向宿主实体上已存在的 BIR constraint**；未解析 → `PRES-013`（[code-mapping.md](../docs/planning/integrate-sc-mini/code-mapping.md)）。约束必须是 `kind: validation`（不变量无逐行投影）→ 否则 `PRES-024`；宿主必须是 form 视图 → 否则 `PRES-015`。
2. **PS 里不写条件**：条件的所有权归 BIR。一个壳是规则的**一个视图**，不是规则本身——「隐藏一个控件不是授权，禁用一个控件不是校验」（同 `SC/patterns/registry/interact.yaml` 的 boundaries）。
3. **effect 闭集 = `disable / reveal / hide / require / confirm`**；五个 effect 都作用在**同一条服务端 guard** 之上，**没有任何 effect 能削弱服务端校验**。
4. **序关系不可投影（`PRES-048`）**：`range-gating` 表达的是字段与字段之间的「序」（如 开始日期 ≤ 结束日期）。控件只能呈现「单个值的状态」，呈现不了「两个值之间的关系」——服务端可能已接受「先写 A」而前端拦住了「再写 B」，造成两边判定不一致。故序关系**只由服务端执行**，并发降级诊断。序关系本身落 **CEL constraint**（[RFC-0022](../docs/rfcs/RFC-0022-remaining-bir-concepts.md) §5.3 / F32），**不新增闭集 consequent**；把它 `binding` 到交互壳 MUST 被拒（`PRES-048`），而不是降级成一个静默无效的壳。

**正例**：`binding: enterprise_requires_credit_code`（一条 `kind: validation` 约束）→ 壳把 `unified_social_credit_code` 呈现为「企业类型时必填」，服务端由同一条约束生成 guard；一处规则、两处渲染。

**反例**：

- `binding` 指向一条 `must_be_before / must_be_after` 序关系约束 → **`PRES-048`**（序关系不可投影，见上第 4 条）。
- `binding` 指向一条 `kind: invariant` → **`PRES-024`**（不变量无逐行投影）。
- 在 PS 里直接写 `condition: "enterprise_type == 'enterprise'"` 而不写 `binding` → 报错（PS 不得重述业务条件；条件只住 BIR）。

#### 2.3.3 场景化规则：留在 BIR，还是 advisory

同一条交互规则在不同场景下性质不同。判据是一个问题（[00-decisions.md §8](../docs/planning/integrate-sc-mini/00-decisions.md)；[ADR-0001 §9 D-pres-4](../docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md)）：

> **「如果有人绕过这个页面直接调 API，结果算不算业务错误？」**

- **算 ⇒ 规则留在 BIR，只限定作用域。** 三种作用域（各配一个例）：

  | 场景维度 | BIR 作用域 | 例 |
  |----------|-----------|----|
  | 按**状态** | lifecycle `field_rules` | 单据进入 `approved` 后，`amount` 字段只读 |
  | 按**角色** | field-security `writable_by` | 只有 `owner` 角色可写 `discount` 字段 |
  | 按**业务操作** | 独立 Action + constraint `on: [action]` | `submit` 动作不允许改 `total`：**`total` 不在该 Action 的入参契约（L1 写投影）里**，服务端返回 **422** |

  - `on: [action]` 限定符在父项目**已对 precondition 与 validation 合法**（`PAT-VAL-021`；[RFC-0020](../docs/rfcs/RFC-0020-action-contract.md) §7）——ADR D-pres-4 记的「需扩展到 validation」在实现上已具备。
  - 「不可改 x」的写法就是 **x 不在该 Action 的入参契约里**，与 D-svc-1 的 `from: selection|input` 是同一套机制；服务端返回 422。

- **不算 ⇒ 用 advisory 层。** PS interact 允许写 `advisory: true` + `when`，四条限制：

  1. **只能收紧**（`require / readonly / disable / confirm`）——不得放宽，也不得解除 BIR 约束；与 BIR 约束冲突时报 **error**。
  2. **不能隐藏 BIR 必填的字段**——advisory 不得让一个 BIR `required` 字段从界面上消失。
  3. **`when` 只能用闭集谓词，且只能引用视图内的字段**——不得引用视图外的字段，不得内嵌 JS / CEL。
  4. **每条 advisory 发一条 info 级降级诊断**（「仅前端生效」）——advisory **不静默生效**。

  - advisory 产生的约束**只在前端生效**，后端 TIR 中没有对应校验——这正是「绕过页面直接调 API 不算业务错误」的含义。

**正例**：列表页「金额 > 10000 时提交前弹确认」——绕过页面直接调 API 不算业务错误 ⇒ `advisory: true` + `when: amount > 10000` + `effect: confirm`；编译期发一条 info 级诊断，后端不生成校验。

**反例**：

- advisory 试图**隐藏**一个 BIR `required` 字段 → **error**（违反限制 2）。
- advisory 试图**放宽 / 解除**一条 BIR 约束 → **error**（违反限制 1）。
- advisory 的 `when` 引用视图外的字段，或写非闭集谓词 → **error**（违反限制 3）。

---

## 3. 分类学：必要与可选

判据：**缺了是否仍能用「全页导航 + 单页表单」撑起典型 CRUD 后台**。能撑 → 可选；撑不住或家族一致性崩 → 必要。

全部条目均为 **候选（informative）**：候选 ≠ 已入库 ≠ 已接线。

### 3.1 必要（核心库；首批 Expand 预算）

结构化后台的最小闭环：列表 → 空态 → 详情/表单 → 轻量确认。

| Name | 族 | 为何必要 |
|------|-----|----------|
| `list-page` | 结构壳 | 主数据/单据的检索入口 |
| `form-page` | 结构壳 | 创建/编辑的主收集面 |
| `detail-page` | 结构壳 | 只读审视；与 form 意图正交 |
| `empty-state` | 状态 | 无数据时的标准引导，避免每页手写 |
| `modal` | 容器 | 短确认/小表单的最小叠加层 |

### 3.2 可选（高频；按产品升格）

| Name | 族 | 何时值得要 | 何时可以不要 |
|------|-----|------------|--------------|
| `drawer` | 容器 | 列表上高频侧栏编辑、不丢上下文 | 编辑一律进全页 `form-page` |
| `tabs` | 容器 | 单实体字段多、需分节 | 字段少；或 form 内 section 参数即可 |
| `wizard` | 流程壳 | 多步收集且分步校验/分支有价值 | 单页 form 可填完 |
| `batch-bar` | 批操作 | 多选批量动作（删/导出/改状态） | 只做单行操作 |
| `filter-bar` | 检索 | 多字段筛选是一等公民 | 仅简单搜索 → `list-page` 参数 |
| `split-pane` | 容器 | 左列表右详情为默认工作态 | 列表/详情分路由即可 |
| `inline-edit` | 编辑 | 表格内改少量字段、极低摩擦 | 默认可进 drawer/form；权限纠缠时慎用 |

### 3.3 观察 / 不立名

| 项 | 处理 |
|----|------|
| `confirm-dialog` | **不立名** → `modal` + `intent: confirm`（或等价 params） |
| `drawer-edit` | **不立名** → `drawer` ⊕ `form-page` |
| `stepper` | 并入 `wizard`，除非证明正交 |
| `saved-views` | 多挂 PS 多视图绑定，慎进交互库 |
| `error-state` | 先评估能否与 `empty-state` 共用「非主内容态」参数 |

### 3.4 刻意排除（永不进交互库）

| 内容 | 归属 |
|------|------|
| 皮肤、动效、toast 动画 | Renderer / 主题包 |
| kanban / calendar / pivot 等域视图类型 | 业务/分析投影或受控扩展；页面壳另绑结构壳 |
| 任意页面编排 DSL、画布坐标 | **禁止** |
| 字段可见性 / 谁能看 | BIR / POEA 权限族 |

---

## 4. 经验目录

下列卡片供选型与审查。Expansion 形状均为 **informative**（接线 RFC 前不构成规范）。

### 4.1 必要 Pattern

#### `list-page`

| | |
|--|--|
| **Intent** | 以可检索的行集合展示实体实例，并提供进入详情/创建/行动作的入口 |
| **何时用** | 实体需要浏览、筛选入口、行级操作 |
| **何时不用** | 单例配置页、无集合语义的仪表盘主体 |
| **Params 要点** | 列消费集（常来自 PS `columns`）；可选简单 search；行动作槽（view/edit/delete…） |
| **反模式** | 把权限藏列当授权；在 list 里塞完整表单；为「带筛选的列表」另立 Pattern 名 |
| **与业务 Pattern** | 常搭 `crud`；行删/改受 `lifecycle` / `approval` 收窄时，壳仍是 list，动作可用性由 BIR 决定 |
| **Expansion 意图** | Frontend IR：`kind: list` 页壳 + 工具栏/行动作槽；字段消费集参与 Backend projection 推导 |

```yaml
# 叙事示例——非现行 schema
views:
  - id: customer.list.default
    entity: Customer
    kind: list
    interaction: list-page
    columns: [name, level, owner]
```

#### `form-page`

| | |
|--|--|
| **Intent** | 在一页（或一宿主槽）内收集/编辑字段并提交 |
| **何时用** | 创建、全量编辑、字段集中校验 |
| **何时不用** | 纯只读审视（用 `detail-page`）；强多步分支（考虑 `wizard`） |
| **Params 要点** | `fields` 有序子集；submit/cancel；可选 sections |
| **反模式** | 用禁用字段假装详情页；在 form 里重定义 `required`/类型 |
| **与业务 Pattern** | 提交动作映射 BIR action；`approval` 中的编辑冻结由业务不变量约束，不由 form 壳发明 |
| **Expansion 意图** | Frontend IR：`kind: form` 页壳 + 提交导航；消费集 ⊆ 授权可见集 |

#### `detail-page`

| | |
|--|--|
| **Intent** | 只读展示实体当前真相，并提供「去编辑」等出口 |
| **何时用** | 需要审视后再决定是否改；详情字段集常宽于列表 |
| **何时不用** | 创建流；用户从未需要只读态（少数配置型实体可合并，须显式决策） |
| **Params 要点** | 只读字段消费集；主行动作（edit / 业务动作入口） |
| **反模式** | `form-page` + 全部 disabled 冒充 detail（意图与无障碍语义都错） |
| **与业务 Pattern** | 详情可展示 lifecycle 状态、approval 轨迹入口；展示 ≠ 授权 |
| **Expansion 意图** | Frontend IR：`kind: detail`（或等价只读页壳）；消费集独立于 list/form |

#### `empty-state`

| | |
|--|--|
| **Intent** | 主内容集合为空（或不可用）时，给出说明与可选下一步，而非空白控件 |
| **何时用** | 列表无行、详情无关联子项、筛选结果为空（若与「真无数据」文案需区分，用 params） |
| **何时不用** | 加载中、权限拒绝（后者是授权/错误通道，不是空集合引导） |
| **Params 要点** | 文案意图键；主 CTA（如「创建第一条」→ 绑 `form-page`） |
| **反模式** | 每页手写不同空态；把 403 画成 empty |
| **与业务 Pattern** | CTA 指向的动作仍受 BIR 权限约束；无权限则不应渲染该 CTA |
| **Expansion 意图** | 作为 `list-page` / `detail-page` 的默认槽展开；Name 独立以便复用与审查 |

#### `modal`

| | |
|--|--|
| **Intent** | 在当前上下文上叠加轻量层，完成短确认或极少数字段的操作后关闭 |
| **何时用** | 删除确认、简单改名、选择一项即走；需要打断但不必离开页 |
| **何时不用** | 长表单、多步向导、需要深链接的独立任务（用全页或 `drawer`/`wizard`） |
| **Params 要点** | `intent: confirm | form`（confirm **不**另立 `confirm-dialog`）；标题/主次动作；可选极小 `fields` |
| **反模式** | 模态里塞完整建单向导；用 modal 做导航枢纽 |
| **与业务 Pattern** | confirm 只表达 UI 打断；是否真能删仍由权限与 lifecycle 决定 |
| **Expansion 意图** | Frontend IR：叠加层壳 + 焦点陷阱语义（可移植层）；宿主页保持 |

```yaml
# 叙事示例——非现行 schema
views:
  - id: customer.delete.confirm
    entity: Customer
    interaction: modal
    interaction_params:
      intent: confirm
      action: delete
```

### 4.2 可选 Pattern

#### `drawer`

| | |
|--|--|
| **Intent** | 侧栏叠加层，保留列表/背景上下文的同时完成中等体量编辑或详情 |
| **何时要** | 从 list 高频改几条、需要对照背景信息 |
| **何时不要** | 编辑沉重、需全神贯注或可分享 URL 的独立页 → `form-page` / `detail-page` |
| **组合** | 侧栏编辑 = `drawer` ⊕ `form-page`（**不**立 `drawer-edit`） |
| **反模式** | 抽屉深度叠抽屉；把向导整段塞进抽屉却无步骤模型 |

#### `tabs`

| | |
|--|--|
| **Intent** | 同一宿主内把字段或子视图分成互斥分节 |
| **何时要** | 单实体字段多、认知负担需切片 |
| **何时不要** | 字段少；或仅需静态 section 分组而无「页签」交互语义 |
| **组合** | 常嵌于 `form-page` / `detail-page`；tab 内容消费集并入宿主视图消费集 |
| **反模式** | 用 tabs 模拟向导（缺线性完成语义时应用 `wizard`）；把权限当「隐藏整个 tab」的唯一手段且 API 仍全量 |

#### `wizard`

| | |
|--|--|
| **Intent** | 多步收集字段（可分步校验），最后一次（或明确的分阶段）提交 |
| **何时要** | 步骤间有依赖、每步校验有价值、或认知上必须拆步 |
| **何时不要** | 长表单硬拆步而无分支/校验收益；进度条装饰驱动的假向导 |
| **Params 要点** | `steps[].fields`；每步校验时机；完成动作 |
| **组合** | 可套在全页或（谨慎）套在 `drawer`；步骤字段 ⊆ 视图消费集 |
| **反模式** | 另立 `stepper` 仅因视觉不同；wizard 内改 BIR 状态机语义 |

```yaml
# 叙事示例——非现行 schema
views:
  - id: quote.create.wizard
    entity: Quote
    kind: form
    interaction: wizard
    interaction_params:
      steps:
        - { fields: [customer, currency] }
        - { fields: [lines] }
    fields: [customer, currency, lines]
```

#### `batch-bar`

| | |
|--|--|
| **Intent** | 多选后出现的批量动作条（删、导出、改状态等） |
| **何时要** | 产品明确需要集合级操作 |
| **何时不要** | 仅单行操作；批量只是「循环点行按钮」的伪装且无集合 API |
| **组合** | 挂在 `list-page`；批量动作必须对应 BIR 可表达的集合级或循环授权语义，禁止前端假装 |
| **反模式** | 批量栏动作绕过权限投影；无选中态仍常驻误导 |

#### `filter-bar`

| | |
|--|--|
| **Intent** | 列表上一等公民的多字段筛选/重置区 |
| **何时要** | 筛选维度多、需清晰重置与查询触发 |
| **何时不要** | 单搜索框即可 → 先落为 `list-page` 参数，证明正交后再升格 |
| **组合** | `list-page` ⊕ `filter-bar`；筛选字段 ⊆ 可查询投影，不是新的权限模型 |
| **反模式** | 与 `saved-views` 搅成一个超级 Pattern；筛选条件写进 BIR 当业务规则 |

#### `split-pane`

| | |
|--|--|
| **Intent** | 主从同屏：通常左集合右详情/子表 |
| **何时要** | 默认工作态就是对照浏览（客服台、双栏单据） |
| **何时不要** | 分路由 list↔detail 已够；小屏无法诚实交付双栏 |
| **组合** | 左 `list-page` 槽 + 右 `detail-page`（或子 list）槽；不是画布自由拖拽 |
| **反模式** | 把 master-detail **业务** Pattern 与双栏壳混为一谈——前者管聚合生命周期，后者管布局槽 |

#### `inline-edit`

| | |
|--|--|
| **Intent** | 在表格/详情原地编辑极少数字段并提交 |
| **何时要** | 改状态、改负责人等高频单字段，且校验极简 |
| **何时不要** | 多字段校验、审批中冻结、字段级安全复杂——改走 `drawer`/`form-page` |
| **组合** | 常挂 `list-page` 单元格；提交仍是 BIR update（或等价 action） |
| **反模式** | 无授权仍渲染可编；把 inline 当成绕过 form 不变量的后门 |

### 4.3 观察项（短述）

- **`confirm-dialog`**：与 `modal`+`intent: confirm` 同构，立名只会制造双词表。
- **`drawer-edit`**：组合名；入库即打开「modal-form / list-with-filter」式组合爆炸。
- **`stepper`**：若仅是 wizard 的视觉变体，归 Renderer；若未来证明「非提交型分步浏览」正交，再单独立项。
- **`saved-views`**：更接近 PS 多视图/默认视图绑定（见 PRESENTATION 开放问题），先不进交互库。
- **`error-state`**：加载失败、权限拒绝与「空集合」通道不同；未证明与 `empty-state` 参数化合并之前，保持观察。

---

## 5. 组合代数

单个壳价值有限，力量来自组合。组合必须有规则，否则退化为不可预测的模板堆叠：

1. **展开有序（建议）**：结构壳 → 容器 → 流程壳 → 批操作/检索/状态槽。依赖方向：容器与流程挂在结构壳提供的宿主上；`empty-state` / `batch-bar` / `filter-bar` 挂在 list（或明确宿主）上。
2. **交互显式化**：两 Pattern 对同一槽有冲突主张时（如 `wizard` 与 `tabs` 同时主张主内容分区），MUST 有显式规则或编译错误，禁止静默覆盖。
3. **冲突即错误**：无规则可解的冲突报错给建模者，而非运行时碰运气。
4. **不变量合取**：组合后须同时满足各成员 Invariants（尤其字段消费集 ⊆ 授权可见集）。
5. **禁止组合名入库（原子层）**：原子壳层的 `drawer` ⊕ `form-page` 保持两个 Name；审查的是组合声明，不是新词。组合型 Name 只允许进入**受控的页面组合层**（§8），不得污染原子层。
6. **组合层预置关系**：页面组合（§8）可携带预置的跨槽关系（§9）绑定；展开时等价于显式声明这些原子壳 + 关系，建模者只写组合 Name（半成品模板）。预置关系仍须满足 §9 的封闭枚举与纪律。
7. **关系冲突即错误**：多个 Relation 对同一 Target 槽主张矛盾效应（如一个 `conditional-reveal` 显、另一个 `read-only` 锁），或 Relation 与壳默认行为冲突且无显式优先级时，MUST 报编译错误，禁止静默覆盖或运行时碰运气。

设计意图（接线后）：视图声明 `interaction` / `interaction_params`（或等价语法）→ Expand Pass 写入 Frontend IR 页壳与跨槽关系；字段消费集仍参与 [PRESENTATION §3](PRESENTATION.md) 的 Backend projection 推导。

---

## 6. 生命周期与受控扩展

```mermaid
flowchart LR
    A["发现<br/>多项目同构交互壳"] --> B["沉淀<br/>写出六元组"]
    B --> C["验证<br/>Invariants + 正交性"]
    C --> D["入库<br/>Interaction Registry"]
    D --> E["演进<br/>参数扩展 / Expansion 优化"]
    E -->|"版本化，旧 PS 可重编译"| D
```

- **分层生态**：核心库（必要五条 + 已升格可选）→ 产品/行业扩展 → 企业私有壳（计入扩展预算）。
- **AI 角色**：可推荐 Name 与 params（见 [AAC](AAC.md)）；入库须人工审计与不变量验证。
- **未入库**：走受控扩展，登记并计入 [BOSE §6](BOSE.md) 的模型外扩展占比；禁止假装「已经 Pattern 化」。

---

## 7. 开放问题

1. **首批入库子集与 Expand 形状**：从 §3.1 必要五条起；可选七条按产品证据升格；Frontend IR 构造随接线 RFC。
2. **`interaction` / `interaction_params` 语法**：挂在 PS `views[]` 上的具体字段与校验规则（appendix-b X6）。
3. **`empty-state` 与宿主**：独立绑定 vs 结构壳默认槽的序列化选择。
4. **`modal.intent` 封闭枚举**：confirm / form / … 的最小集。
5. **小屏与 Target-local**：`split-pane` / `drawer` 在窄屏上的降级是 Renderer 策略还是 Target-local profile。
6. **域视图壳**：kanban 等是否未来以「结构壳变体」入库，抑或永久业务投影 + 受控扩展。
7. **组合层受控子集与关系枚举边界**：组合 Name 稳态数量上界、与原子层分仓的序列化；跨槽关系封闭枚举的扩展流程（受控扩展登记 → 升格入枚举，见 §9.4）。

---

## 8. 页面级组合模式（Scenario / Composite Page Patterns）

### 8.1 立论：从「壳」到「半成品页」

原子壳（§3）解决「一个槽位/一种交互长什么样」，但建模者真正面对的是**整页**：一个列表页往往同时需要表格 + 顶部状态切换 + 左侧分类树 + 批量工具条；一个主从编辑页需要主表 + 明细内嵌表 + 自动合计。若每次都从单组件级别拼装，重复且易错。

故引入**页面组合层**：把高频、正交的整页形态提炼为**受控的组合型 Name**——接近完工的「半成品模板」，建模者只需「喷漆+包装」（调标签、阈值、主题、默认参数）即可完工，不必从单组件级开始。

### 8.2 纪律和解：受控二层 Registry

这与 §1.1「组合名不立名」看似冲突——化解方式是**分仓**：

- **第一层 · 原子壳 Registry**：list-page / form-page / … / inline-edit。保持正交、瘦、不承载组合语义（规则 5 不变）。
- **第二层 · 页面组合 Registry（受控）**：组合型 Name 只在此层准入；有独立准入判据与**数量上界（稳态 ≤ 约 8–12）**。ad-hoc 组合（如 `drawer-edit`）仍**不**立名，继续走显式 `A ⊕ B` 声明或受控扩展。

即在原子层继续「组合名不立名」，在组合层以**审查过的受控子集**承载半成品页价值，防止组合名无限增殖。

### 8.3 组合 Name 的形式（扩展六元组）

```
CompositePattern = (Name, Intent, Shells[], Relations[], DefaultParams, Invariants)
```

| 成分 | 含义 |
|------|------|
| Shells | 引用的原子壳 Name 集合（须已在 §3 入库） |
| Relations | 预置的跨槽关系（§9）实例集合 |
| DefaultParams | 喷漆+包装需改的最小参数集（标签/阈值/主题） |
| Invariants | 组合后须满足的不变量（含字段消费集 ⊆ 授权可见集） |

### 8.4 准入判据（每个组合 Name MUST）

1. 是**常见整页场景**（多项目重复出现，非一次性拼装）；
2. 可由原子壳 + 跨槽关系（§9）**完全表达**，不引入新壳语义；
3. **正交**：不能由其他组合 Name 再组合表达；
4. 有稳定 `DefaultParams` 与预置关系绑定。

### 8.5 候选组合 Name（受控，informative；候选≠已入库≠已接线；来源见 §8.8 调研目录）

| 组合 Name | = 原子壳 ⊕ 关系 | 半成品形态 |
|-----------|----------------|------------|
| `filtered-list-page` | list-page ⊕ filter-bar + `filter-linkage` | 列表 + 分类树/状态切换/搜索 共同筛选 |
| `master-detail-browse` | split-pane ⊕ (list ⊕ detail) + `master-selection` | 左列表选中 → 右详情 |
| `master-detail-editor` | master-detail 页面壳 ⊕ inline-edit ⊕ `derived` | 主从编辑，明细数量改 → 自动合计 |
| `wizard-form` | wizard ⊕ form-page 步骤 | 分步表单 |
| `lookup-picker` | modal ⊕ filter-bar + `filter-linkage` | 弹窗选择并回写 |
| `tabbed-form` | tabs ⊕ form-page | 多标签表单 |
| `batch-list-page` | list-page ⊕ batch-bar + `selection-action` | 列表选中 → 启用批量动作 |

升格为正式 Name 须证明高频且正交；数量触达上界时按贡献度淘汰最弱项。

### 8.6 反模式

- 把组合 Name 当成可以随便拼装的兜底入口（应走显式 `A ⊕ B` 或受控扩展）；
- 组合层膨胀超过数量上界；
- 在组合层塞业务语义（业务语义只住 BIR / POEA）。

### 8.7 Expansion 意图（设计态）

组合 Name → Expand 展开为「原子壳集合 + 预置关系绑定」写入 Frontend IR；语义等价于建模者显式声明这些壳与关系，但建模成本降至「选一个 Name + 调默认参数」。

---

### 8.8 经验目录：业界常见页面级模式调研

为校准受控组合层（§8.5）的候选边界，本文调研了主流设计系统的「页面类型 / 屏幕模式」清单，归纳出企业应用中高频出现的整页形态。下表为**厚目录（informative）**：每条映射回本理论的原子壳（§3）与跨槽关系（§9），并标注建议落点——多数可归约到 §8.5 受控候选，少数属 ad-hoc `A ⊕ B`、业务/分析投影（§3.4 排除）或应用导航壳（不入页面交互库）。

| # | 业界常见页面模式 | 页面级意图（用户要完成什么） | 本理论分解（原子壳 §3） | 涉及跨槽关系（§9） | 建议落点 |
|---|------------------|------------------------------|--------------------------|----------------------|----------|
| 1 | Master-Detail 主从页 | 左列表选中 → 右详情/编辑 | `split-pane` ⊕ `list-page` ⊕ `detail-page` | `master-selection` | → §8.5 `master-detail-browse` |
| 2 | List Report 列表报表 | 多字段筛选 + 表格 + 下钻对象 | `list-page` ⊕ `filter-bar` | `filter-linkage`, `badge-count` | → §8.5 `filtered-list-page` |
| 3 | Object Page 对象页 | 单实体头 + 分段 + 子表行项 | `detail-page` ⊕ `tabs` ⊕ `inline-edit` | `conditional-reveal`(分段显隐), `derived`(子表合计) | → §8.5 `tabbed-form` / `master-detail-editor` |
| 4 | Form 创建/编辑页 | 集中收集字段并提交 | `form-page` | `conditional-required`, `cascading-select`, `range-gating` | 原子壳（§3.1） |
| 5 | Wizard 分步向导 | 多步依赖收集、分步校验 | `wizard` ⊕ `form-page` | — | → §8.5 `wizard-form` |
| 6 | Lookup / Picker 选择器 | 弹窗检索一项并回写宿主 | `modal` ⊕ `filter-bar` | `filter-linkage`, `selection-action` | → §8.5 `lookup-picker` |
| 7 | Batch 批量操作页 | 多选行 → 集合级动作 | `list-page` ⊕ `batch-bar` | `selection-action` | → §8.5 `batch-list-page` |
| 8 | Split View 分栏对照 | 双栏并列、互不跳转 | `split-pane` | `master-selection` | 原子壳（§3.2） |
| 9 | Search Results 搜索结果页 | 关键词 + 结果列表 + 再筛选 | `list-page` ⊕ search | `filter-linkage` | = `filtered-list-page` |
| 10 | Settings 单例配置页 | 全局单实例参数配置 | `form-page`(single) | — | 原子壳变体 |
| 11 | Feed / Activity 动态流 | 时间序事件浏览 | `list-page`(时间序) | — | 原子壳变体 |
| 12 | Card Grid 卡片墙 | 网格化预览/入口 | `list-page`(card) | — | 原子壳变体 |
| 13 | Hierarchical Drill-down 层级下钻 | 树/层级 → 明细 | `split-pane`/`tree` ⊕ `detail` | `master-selection` | → `master-detail-browse` 或 ad-hoc |
| 14 | Create Dialog 弹窗建单 | 叠加层内短表单 | `modal` ⊕ `form-page` | — | ad-hoc `A ⊕ B`（不立名，§3.3） |
| 15 | Analytical List Page 分析列表 | 列表 + 视觉筛选 + 图表 | `filtered-list-page` ⊕ chart overlay | `filter-linkage` | 观察（图表内容归分析投影） |
| 16 | Dashboard / Overview 概览工作台 | KPI 卡 + 快捷入口 + 近期 | overlay/analytic | `derived`(聚合), `filter-linkage` | 观察 / 受控扩展（§3.4 排除分析投影） |
| 17 | Personalized Dashboard 可配置仪表盘 | 用户重排/增删卡片 | overlay | — | 观察 / 受控扩展 |
| 18 | Comparison 对比视图 | 多页并列比较 | parallel pages | — | ad-hoc / 受控扩展 |
| 19 | Detail-on-demand 按需明细 | hover/点击展开细节 | — | `conditional-reveal` | 关系层（§9），非页面壳 |
| 20 | Tab Bar / 底部导航 | 应用级一级切换 | （app nav shell） | — | 不进页面交互库（导航壳/渲染层） |

**调研来源**（经验性，非规范）：以上模式来自主流设计系统的页面类型清单；逐条的**特点 / 交互方式 / 应用场景 / 出处**，以及每条与本理论原子壳（§3）、跨槽关系（§9）、受控候选（§8.5）的回指映射，详见语料文件 [page-patterns-corpus.md](page-patterns-corpus.md)。

**结论**：

1. 企业后台最高频的整页形态已被 §8.5 受控候选覆盖（主从、列表报表、对象页、向导、选择器、批量），印证受控层边界合理。
2. `dashboard` / 分析类（#15–17）因属业务/分析投影（§3.4 刻意排除），不入受控组合层；其**页面壳**可复用，但分析内容归 BIR/业务投影或受控扩展。
3. Tab Bar 等（#20）属应用级导航壳，归 Renderer / 导航层，不进页面交互库。
4. 当前 7 条 §8.5 候选已充分正交；本次调研**未发现**需新增的受控组合 Name。若未来出现高频正交整页形态，按 §8.4 准入判据评估升格。

---

## 9. 组件间联动 / 跨槽关系（Cross-Slot Relations）

§2.3 给出 `Relation = (Kind, Source, Target, Condition, Effect)`。本节给出 Kind 的**封闭枚举**与分类法。所有 Kind 须满足 §2.3 纪律（声明式、无 JS/HTML、不进 BIR、可机械分析）。按 §2.3.1 的**三分法**，每个 Kind 归属三类之一（见下表「类」列）：**规则绑定类**写 `binding`、不写条件；**纯呈现类**只引用视图内槽位、条件用闭集谓词；**归业务层**不由 PS 声明。

### 9.1 分类法（族 × 三分法）

| 族 | Kind | 类（§2.3.1） | 意图 | 用户示例映射 |
|----|------|--------------|------|--------------|
| 筛选类 | `filter-linkage` | 纯呈现 | 源控件 → 作为目标（表格）查询筛选条件 | 左分类树 + 顶部状态切换 共同筛选表格 |
| 显隐/可编辑类 | `conditional-reveal` | 规则绑定 | 源满足条件 → 显示/隐藏目标控件 | 客户来源=="其他" → 显示补充输入框 |
| 显隐/可编辑类 | `enable/disable` | 规则绑定 | 源状态 → 目标禁用/启用 | 未选主记录 → 禁用保存 |
| 显隐/可编辑类 | `read-only` | 规则绑定 | 源状态 → 目标只读 | 已提交 → 明细只读 |
| 取值类 | `derived` | 归业务层 | 源字段变化 → 自动计算派生值（合计/拼接） | master-detail 改明细数量 → 自动合计 |
| 取值类 | `default-value` | 归业务层 | 源取值 → 设置目标默认值 | 选客户 → 默认币种 |
| 取值类 | `cascading-select` | 归业务层 | 父选择约束子选项 | 省 → 市 → 区 |
| 校验类 | `conditional-required` | 规则绑定 | 源满足条件 → 目标必填 | 选"企业" → 统一社会信用代码必填 |
| 校验类 | `range-gating` | 规则绑定 | 源约束范围（开始 ≤ 结束） | 起始日期 ≤ 结束日期 |
| 选择/导航类 | `master-selection` | 纯呈现 | 列表选中行 → 详情/子表联动 | 左列表选中 → 右详情 |
| 选择/导航类 | `selection-action` | 纯呈现 | 选中行 → 启用批量动作 | 选中 ≥1 行 → 启用批量删除 |
| 选择/导航类 | `badge-count` | 纯呈现 | 筛选/选择 → 计数徽标更新 | 状态切换 → 各状态计数徽标 |

> **归类合计**：规则绑定类 5（`conditional-reveal` / `enable-disable` / `read-only` / `conditional-required` / `range-gating`）；纯呈现类 4（`filter-linkage` / `master-selection` / `selection-action` / `badge-count`）；归业务层 3（`derived` / `cascading-select` / `default-value`）。**归业务层的三个 Kind 不由 PS 的 `relations[]` 声明**（§2.3.1）；PS 若声明 MUST 报错并提示正确写法。

### 9.2 三个典型示例的精确映射

1. **分类树/状态切换 → 表格** = 两个 `filter-linkage` 关系（**纯呈现类**；Source 分别指分类树槽、状态切换控件，均须**视图内已声明**；Target 指表格；Condition 为闭集谓词；Effect 即该类固有语义「追加筛选条件」，无自由 `effect` 值）。可声明多 Source 共指同一 Target。
2. **客户来源=="其他" → 补充输入框** = `conditional-reveal`（**规则绑定类**）：PS **不写 Condition**，写 `source` / `target` / `binding: <BIR constraint>` / `effect: reveal`；规则真相在那条 BIR 约束里。若该场景绕过页面不算业务错误，则改走 §2.3.3 的 advisory 通道（而非在 PS 内自拟条件）。
3. **master-detail 改明细数量 → 自动合计** = `derived`（**归业务层**）：**不写进 PS 的 `relations[]`**。其聚合/计算语义归 CEL computed / Expression（[RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md)），序关系类比较落 CEL constraint（[RFC-0022](../docs/rfcs/RFC-0022-remaining-bir-concepts.md) §5.3）。

### 9.3 纪律与落点

- **声明式、可分析、可 diff**：Condition/Effect 不得内嵌脚本；超界联动走受控扩展并登记，禁止放宽为开放规则引擎（§2.3 纪律 3–4）。
- **不进 BIR**：Relation 只描述呈现/交互层可观测效应，绝不改写业务语义（§2.3 纪律 1）。
- **冲突即错误**：见 §5 规则 7。
- **规则绑定类**：`binding` 必须解析到宿主实体上的 BIR constraint（`PRES-013`；非 validation → `PRES-024`；非 form 宿主 → `PRES-015`）；序关系 `binding` MUST 被拒（`PRES-048`）。**PS 里不写条件**（§2.3.2）。
- **advisory（§2.3.3）**：不属于 `relations[]`，而是 PS interact 的独立接口（`advisory: true` + `when`）；只收紧、不隐藏 BIR 必填字段、`when` 用闭集谓词且只引用视图内字段、每条发一条 info 级降级诊断。**该 info 级诊断码尚未分配**（[ADR-0001 §9 D-pres-4](../docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md)：「码待 S2a 分配」），属待裁决项。
  > **修订（2026-10-16，D-44）**：该 info 级诊断码**已分配为 `PRES-070`**（`internal/diagnostic/codes.go:285`，info 级；抛出点 `internal/presentation/interact.go:228` 的 `ExpandInteractions`，每条被接受的 advisory 发一条）。上一句「尚未分配」是 D-44 之前的记录，**保留不改**（记录而非删除，[`PROGRESS.md` §5.8](../docs/planning/integrate-sc-mini/PROGRESS.md)）。出处：`docs/planning/integrate-sc-mini/DECISION-JOURNAL.md` **D-44**；`reports/S6a-B1.md` §2 / §8.3；收口证据见 `reports/S6a-B1-closeout.md`。
- **落点（设计态，未接线）**：声明于 Presentation Spec 视图内的 `relations[]`；承载于 Frontend IR 的 `Page.Relations`；Renderer 映射为具体控件行为。当前 schema 尚未支持，标记为设计态，不引入现行不支持的字段。

### 9.4 开放边界

封闭枚举随受控扩展登记逐步收敛；新增 Kind 须先证明高频、正交、可声明式表达，再升格入枚举。

### 9.5 `layout` 与 `split-pane` 的分工

`layout` 与 `split-pane` 都在「切页面」，但职责不同，必须分开登记（[00-decisions.md §8](../docs/planning/integrate-sc-mini/00-decisions.md)；[ADR-0001 §9 D-pres-5](../docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md)）：

| | `layout`（容器壳） | `split-pane`（容器壳） |
|--|---------------------|------------------------|
| 管什么 | **只管几何分区** | **带 `master-selection` 语义**的双栏工作态 |
| 形态 | `mode`（side-main / dbl-side / stack-2 / stack-3 / nsew）+ `arrange`（stack / row / grid），最大深度 3 | 左 `list-page` 槽 + 右 `detail-page`（或子 list）槽 |
| 是否含联动 | 不含；区域之间没有选中/联动语义 | 含；左列表选中 → 右详情联动 |
| 闭集 / 诊断 | `PRES-051`（mode/arrange 越界）、`PRES-052`（槽名不符）、`PRES-053`（`$main` 不唯一）、`PRES-054`（嵌套过深/不可嵌套）、`PRES-055`（两种写法混用） | 见 §3.2 `split-pane` 与 §4.2 卡片 |
| 归族 | 原子壳的**容器族** | 原子壳的**容器族**（其 master-selection 联动是纯呈现类关系） |

**判据**：只需把页面切成若干区域、区域之间无选中/联动 → 用 `layout`；需要「左选右变」→ 用 `split-pane`（其内部可再挂 `layout` 做几何细分）。二者可以组合（如 `split-pane` 的某一栏内再放一个 `layout` 树），但**不得互相冒充**：把 master-selection 语义塞进 layout、或把自由几何分区塞进 split-pane，都是把两种读法混为一谈。

---

## 10. 与既有理论的关系

| 理论 | 关系 |
|------|------|
| [PRESENTATION](PRESENTATION.md) | PS 管信息架构与消费集；本文管交互壳词表与组合；PS §2.3 为摘要指针；跨槽关系（§9）承载于 Frontend IR（见 PRESENTATION §5） |
| [POEA](POEA.md) | 业务 Pattern 改 BIR；交互 Pattern **不在** POEA 六族；可组合不可替代 |
| [BCT](BCT.md) | Expand 为确定性 Pass；词法边界同 BCT |
| [BOSE](BOSE.md) | 未入库壳计入模型外扩展占比；呈现变更多与 PS/交互库 diff 相关 |
| [AAC](AAC.md) | AI 可提案交互选型，须经与人手写相同的 Validate |

> 页面组合层（§8）与跨槽关系（§9）为本文新增维度：前者是受控二层 Registry 的半成品页模板，后者是独立的组件间联动形式对象。二者使 Interaction Pattern 具备「原子壳 / 页面组合 / 跨槽关系」三层表达，且均不污染 BIR 业务语义。
>
> **术语隔离（文档术语，不改代码）**：本文的「Interaction Pattern」指**呈现侧**壳与跨槽关系。Pattern 侧能力合并代数的 `InteractionRule` 已改名 `PatternInteraction`（[ADR-0001 §9 D-pres-8](../docs/rfcs/ADR-0001-integrate-sc-mini-foundation.md)，2026-10-03 实施），与本文同名不同义。

---

## 11. 一句话

**用必要五条撑起结构化后台闭环，用可选七条按需降摩擦；用受控页面组合层（§8）交付半成品页模板，用跨槽关系（§9）表达组件间联动——跨槽关系按 §2.3.1 三分法归属：规则绑定类写 `binding: <BIR constraint>` 且 PS 不写条件、纯呈现类只引用视图内槽位、归业务层交还 BIR/CEL；目录可以写厚，Registry（原子层 + 受控组合层）必须保持正交且瘦——交互壳与联动 Pattern 化，业务语义仍只住在 BIR。**
