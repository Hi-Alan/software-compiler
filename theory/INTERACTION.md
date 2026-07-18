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

若每个项目对手写 wizard / 抽屉 / 批量栏，呈现层会变成第二个「手写前端仓库」：Escape 膨胀，生成系统也无法保持 UI 家族一致性。解决办法与 POEA 同构——**有限、可执行、可组合的模式库**——但库必须与业务 Pattern 分仓：

```text
POEA 业务 Pattern  →  BIR 构造（动作、状态、权限）
Interaction Pattern →  PS / Frontend IR 展开（页壳、步骤、槽位）
Renderer            →  具体控件与皮肤
```

| 无 Interaction Pattern | 有 Interaction Pattern |
|------------------------|------------------------|
| 特异交互大量 Escape | 常见壳入库，Escape 留给真正特异 |
| 各页交互习惯漂移 | 同一词表展开 → UI 家族一致 |
| AI/产品各自发明流程壳 | 推荐与审查落在封闭词表上 |

`approval` 是业务；「审批用几步向导还是侧栏编辑」才是交互 Pattern——二者可组合，不可互相替代。

### 1.1 复杂度：目录可以厚，Registry 必须瘦

词表行数本身不是主风险；**假入库 + 组合名增殖**才是。

| 量级 | 判断 |
|------|------|
| 经验目录（候选，给人读） | 可写到约 15–20 条——目录成本低 |
| 真正入库（可 Expand、有 Invariants） | 首批宜 **≤10**；稳态目标 **低两位数（约 12–18）** |
| 危险信号 | 每年净增 >3 且无法证明正交；或 `drawer-edit` 这类组合名单独入库 |

无 Pattern 时，Escape/手写壳随页面线性涨；有限词表把复杂度从「每页一套」收成「库 + 参数」。系统复杂度应看 **Expand 实现 + 组合规则**，不是 Markdown 行数。发散时修订库或合并参数，**禁止**放宽为开放页面编排 DSL。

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
| **Escape** | 未入库的特异交互 | 悄悄混入生成物而不登记 |

MVP 的 `views.kind: list | form` 是结构壳的**极薄占位**。完整绑定（如 `interaction: wizard`）为未来语法；未入库继续走 Escape，并计入 [BOSE §6](BOSE.md) 红线。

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
| kanban / calendar / pivot 等域视图类型 | 业务/分析投影或 Escape；页面壳另绑结构壳 |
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
5. **禁止组合名入库**：`drawer` ⊕ `form-page` 保持两个 Name；审查的是组合声明，不是新词。

设计意图（接线后）：视图声明 `interaction` / `interaction_params`（或等价语法）→ Expand Pass 写入 Frontend IR 页壳；字段消费集仍参与 [PRESENTATION §3](PRESENTATION.md) 的 Backend projection 推导。

---

## 6. 生命周期与 Escape

```mermaid
flowchart LR
    A["发现<br/>多项目同构交互壳"] --> B["沉淀<br/>写出六元组"]
    B --> C["验证<br/>Invariants + 正交性"]
    C --> D["入库<br/>Interaction Registry"]
    D --> E["演进<br/>参数扩展 / Expansion 优化"]
    E -->|"版本化，旧 PS 可重编译"| D
```

- **分层生态**：核心库（必要五条 + 已升格可选）→ 产品/行业扩展 → 企业私有壳（计入 Escape 预算）。
- **AI 角色**：可推荐 Name 与 params（见 [AAC](AAC.md)）；入库须人工审计与不变量验证。
- **未入库**：走 Escape，登记并计入 [BOSE §6](BOSE.md) 红线；禁止假装「已经 Pattern 化」。

---

## 7. 开放问题

1. **首批入库子集与 Expand 形状**：从 §3.1 必要五条起；可选七条按产品证据升格；Frontend IR 构造随接线 RFC。
2. **`interaction` / `interaction_params` 语法**：挂在 PS `views[]` 上的具体字段与校验规则（appendix-b X6）。
3. **`empty-state` 与宿主**：独立绑定 vs 结构壳默认槽的序列化选择。
4. **`modal.intent` 封闭枚举**：confirm / form / … 的最小集。
5. **小屏与 Target-local**：`split-pane` / `drawer` 在窄屏上的降级是 Renderer 策略还是 Target-local profile。
6. **域视图壳**：kanban 等是否未来以「结构壳变体」入库，抑或永久业务投影 + Escape。

---

## 8. 与既有理论的关系

| 理论 | 关系 |
|------|------|
| [PRESENTATION](PRESENTATION.md) | PS 管信息架构与消费集；本文管交互壳词表与组合；PS §2.3 为摘要指针 |
| [POEA](POEA.md) | 业务 Pattern 改 BIR；交互 Pattern **不在** POEA 六族；可组合不可替代 |
| [BCT](BCT.md) | Expand 为确定性 Pass；词法边界同 BCT |
| [BOSE](BOSE.md) | 未入库壳进 Escape 红线；呈现变更多与 PS/交互库 diff 相关 |
| [AAC](AAC.md) | AI 可提案交互选型，须经与人手写相同的 Validate |

---

## 9. 一句话

**用必要五条撑起结构化后台闭环，用可选七条按需降摩擦；目录可以写厚，Registry 必须保持正交且瘦——交互壳 Pattern 化，业务语义仍只住在 BIR。**
