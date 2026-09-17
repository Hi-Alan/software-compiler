# Presentation Spec
## 产品呈现规格

> Business answers *what is true*.
>
> Presentation answers *how it is shown*.
>
> Neither should impersonate the other.

**定义句（规范意图）：** Presentation is a **projection** of Business Model, not an extension of Business Model.

Presentation Spec（以下简称 **PS**）是学派在 [BCT](BCT.md) 管线上的**扩展编译输入**：在 Business IR 已确立业务语义之后，用一份独立的、可 diff 的规格描述**信息架构与可移植呈现语义**，再经 Lower 合并进 Frontend Target IR；其声明的字段/关联消费经 [Data Projection](DATA-PROJECTION.md) 派生后，可驱动 Backend 投影形状。

PS **不是** BM Spec Kernel 的一部分，也**不是** BIR 的子树。它与 BIR 并列；只引用 BIR 已声明的符号。

PS **也不是**完整 UI 设计系统，更不是安全边界：藏列不等于授权；交互壳与皮肤另有归属（见 §2–§3）。

在完整产品页上，PS 宜理解为：

```text
Presentation ≈ Information Requirements（声明）
             + Layout / 信息架构
             + Interaction 绑定
```

「需要什么数据」的**物化与前后端同步**交给 Data Projection（派生中间态），不在 PS 里手写 API。

面向页面作者的操作流程、参数责任与完成标准见
[呈现层完成指南](../docs/presentation-authoring-guide.md)。

---

## 1. 立论：为何需要独立呈现层

企业软件的大量「产品升级」并不改业务规则，而是重新组织信息：

- 列表从八列收成三列；
- 姓名与等级合成一列摘要；
- VIP / 金额等字段需要强调档位；
- 同一实体为销售与财务提供不同默认视图。

若这类变更只能改生成后的 Vue，呈现知识散落且重编译丢失；若灌进 Business IR，则污染业务半衰期资产，并重蹈 Low-Code「业务锁死在 UI」的覆辙。

因此 BOSE 的变更分类必须承认第四类——**呈现变更**（见 [BOSE §2 推论 3](BOSE.md)）：业务 diff 与呈现 diff 可分离审查。

页面数量随 `views[]` 增长是预期现象，不等于 PS 绑定某一具体前端工程。

---

## 2. 边界：装什么、不装什么

```mermaid
flowchart LR
    BIR["Business IR<br/>实体·规则·权限·流程"]
    PS["Presentation Spec<br/>视图·列序·组合·强调"]
    FE["Frontend Target IR<br/>可移植 page/column 语义"]
    RND["Renderer<br/>控件库·主题·CSS"]
    ESC["受控扩展<br/>手写特异交互"]

    BIR -->|symbol table| PS
    BIR -->|default projection| FE
    PS -->|presentation overlay| FE
    FE --> RND
    RND -.->|覆盖不了| ESC
```

| 层 | 回答 | 禁止 |
|----|------|------|
| **BIR** | 有什么、规则是什么、谁能做什么（含字段级可见性） | 列组合、强调、布局、组件名 |
| **Presentation Spec** | 默认露出哪些、如何组织、何种强调档位、几种视图 | CSS、像素、组件库专名、任意 JS、权限规则、DTO 手写 |
| **Frontend Target IR** | 可移植的 page / column / field 结构（含 compose/emphasis 语义） | 框架词法 |
| **Backend Target IR** | Resource / Endpoint / **API 投影形状**（由消费集 ∩ 授权推导） | 由 PS 直接书写框架 Resource |
| **Renderer** | 控件映射、主题、皮肤 | 重定义业务规则 |
| **受控扩展** | 罕见定制交互与可视化 | 悄悄混入生成物而不登记 |

### 2.1 Target-portable vs Target-local

| 档 | 内容 | 落点 |
|----|------|------|
| **Target-portable（默认）** | `views` / `columns` / `compose` / `emphasis` | PS → Frontend Target IR |
| **Target-local** | 某前端独有交互壳（仅 App 手势流、仅某库的特殊控件编排等） | Frontend Target IR 扩展，或受控扩展；**不得**进入 PS 正文词汇 |

PS MUST NOT 出现 Target 禁止词（与 [spec/00-conventions.md §3.3](../spec/00-conventions.md) 同纪律）。换 Vue → React 时，portable PS 应可重用；local 部分随 Target 替换或重写。

### 2.2 交互模式边界

v0 的 `kind: list | form` 表达的是**信息架构槽位**，**不是**交互设计系统。交互壳的收敛靠 **Interaction Pattern**（权威正文见 [INTERACTION.md](INTERACTION.md)），而不是开放式页面编排 DSL。

| 类别 | v0 | 后续 |
|------|----|------|
| 信息架构 | 列序、字段子集、组合列、强调档位 | 可扩展封闭枚举（如 `detail`、密度） |
| 交互模式 | 仅有 `list`/`form` 槽位；**无** Interaction Pattern 接线 | 以 Interaction Pattern 库入库并展开；未入库前走受控扩展 |
| 皮肤与动效 | 不进 PS | Renderer / 主题包 |

禁止把任意交互 DSL 做成图灵完备的页面编排——那会重蹈 Low-Code 画布，丧失可分析性与可 diff 审计。

**硬约束：**

1. PS 只能**引用** BIR 已声明的 entity / field（及未来的 action）；引用失效 MUST 为编译错误（接线后兑现）。
2. PS MUST NOT 改变业务语义（不得重定义 `required`、类型、权限、校验）。
3. PS MUST NOT 充当安全边界（见 §3）。
4. PS 的 Frontend Lower 产出合入 Frontend Target IR，**不**直接生成框架代码；亦**不**直接书写 Backend 框架词法。

### 2.3 Interaction Pattern（摘要）

交互壳（list-page / wizard / drawer 等）须 Pattern 化，以防模型外扩展膨胀并保证 UI 家族一致；但**不得**并入 POEA 业务六族——业务 Pattern 改 BIR，交互 Pattern 展开 PS / Frontend IR。

```text
POEA 业务 Pattern  →  BIR 构造（动作、状态、权限）
Interaction Pattern →  PS / Frontend IR 展开（页壳、步骤、槽位）
Renderer            →  具体控件与皮肤
```

**权威正文**（六元组、必要/可选词表、经验目录、组合代数、[页面组合层（§8）](INTERACTION.md)、[跨槽关系（§9）](INTERACTION.md)）：[INTERACTION.md](INTERACTION.md)。页面级模式的**特点 / 交互方式 / 应用场景**语料（含业界设计系统出处与本理论回指）：[page-patterns-corpus.md](page-patterns-corpus.md)。

要点：

- 形式：`InteractionPattern = (Name, Intent, Params, Requires, Expansion, Invariants)`；Expansion MUST NOT 改写 BIR。
- **必要**（核心闭环）：`list-page`、`form-page`、`detail-page`、`empty-state`、`modal`。
- **可选**（按需升格）：`drawer`、`tabs`、`wizard`、`batch-bar`、`filter-bar`、`split-pane`、`inline-edit`。
- 三层表达：**原子壳**（单组件/壳）→ **页面组合**（受控半成品页模板，如 `filtered-list-page` / `master-detail-editor`）→ **跨槽关系**（组件间联动，如 `filter-linkage` / `conditional-reveal` / `derived`）。候选目录可厚，Registry（原子层 + 受控组合层）须瘦；禁止开放页面编排 DSL；ad-hoc 组合名（如 `drawer-edit`）不立名，受控组合层 Name 例外。
- MVP 的 `views.kind: list | form` 是结构壳极薄占位；`interaction` 语法与 Expand 未接线，未入库走受控扩展（[BOSE §6](BOSE.md)）。字段消费集仍参与 §3 的 Backend projection 推导；关联 Include 与完整 Data Projection 见 [DATA-PROJECTION](DATA-PROJECTION.md)。
- **字段 → 组件**：`enum` → 语义控件（Select）→ Target 控件（TDesign Select）属呈现/Target 映射，不进入 Business Model。

---

## 3. View、Data Projection 与 API 投影

产品视图常常「看起来像只改 UI」，却要求后端响应形状变化：列表只要公开字段、详情要完整字段、无权限者不得在 JSON 里看到成本价；详情页还可能需要关联联系人/最近订单。这类需求**部分**由 PS 触发，但**责任必须拆开**。

权威展开：[Data Projection](DATA-PROJECTION.md)。

```mermaid
flowchart LR
    PS["PS: consumption / includes"]
    DP["Data Projection<br/>派生信息需求"]
    BIR["BIR: field-security"]
    BE["Backend IR: projection"]
    FE["Frontend IR: pages"]
    PS --> FE
    PS --> DP
    DP -->|"shape ∩ auth"| BE
    BIR -->|"auth truth"| BE
```

| 问题 | 真相所在 | 说明 |
|------|----------|------|
| 本视图**打算展示**哪些字段/关联切片？ | **PS**（消费声明） | list `columns` / form `fields` / compose `parts`；未来受约束 `includes` |
| 编译单元**实际需要**什么数据图？ | **Data Projection**（派生） | 由 PS 物化；可诊断、可增量失效 |
| 主体**是否被授权**看见某字段？ | **BIR**（权限族，`field-security` 的 `readable_by` 子集已接线） | 见 [POEA](POEA.md) 权限族；PS/DP MUST NOT 定义「谁能看」 |
| API **实际返回**什么形状？ | **Backend Target IR**（projection / resource shape） | Lower 时由「DP ∩ 授权可见集」**推导**；不是 PS 里手写 DTO |

**推论：**

1. **前端藏列、API 仍回全文** = 架构缺陷（安全假象）。编译器已自动投影：受限字段（field-security `readable_by`）从 Backend `Resource.Fields` 默认投影中裁剪，并对「PS 请求受限字段」报 `PRES-PROJ-001`。
2. PS **可以驱动** Backend 投影需求（经 DP），但 PS **文件本身**不包含 Backend IR、不写 `JsonResource` / Policy 类名。
3. 「独立 list API」若只是同一资源的只读投影变体，应表现为 Backend IR 中的 projection（或等价构造），由视图绑定推导；若引入新的业务能力，则属于业务/ Pattern 变更，不是呈现变更。
4. **错误目标**是「Presentation 永远不影响后端」；**正确目标**是依赖感知的增量编译——仅重编译 DP 变化所触及的前后端切片（见 [DATA-PROJECTION §5](DATA-PROJECTION.md)）。
5. 关联模型以**受约束 Include**进入 DP，禁止无界图展开；聚合/新指标若 BIR 未声明，不得 silently 当成布局变更。
6. **对外/中间件对接 API** 不属于 PS/DP；与 DP 是契约投影兄弟，归属 Declared Service / Integration（见 [DATA-PROJECTION §5](DATA-PROJECTION.md)）。

实现与 conformance 属 [appendix-b X6](../spec/appendix-b-open-decisions.md)；Backend 投影（消费集 ∩ 授权）已由 Derive Data Projection Pass 接线，本节定责（避免把 Policy 写进 PS 语法）。

---

## 4. 管线位置与 Lower 合并

Dual IR（Business IR → Target IR）不变。Frontend 一侧增加 PS overlay；Backend 一侧经 **Data Projection** 消费信息需求以推导投影（不把 PS 词法写入 Backend IR；DP 亦不写入 BIR）。

```mermaid
flowchart TB
    BIR["Business IR"]
    PS["Presentation Spec"]
    DP["Data Projection"]
    BE["Backend Target IR"]
    FE["Frontend Target IR"]
    RND["Renderer"]

    BIR -->|Lower business + auth| BE
    BIR -->|symbol table| PS
    BIR -->|Lower default projection| FE
    PS -->|Lower presentation overlay| FE
    PS -->|Derive| DP
    BIR -->|auth crop| DP
    DP -->|projection shape| BE
    BE --> RND
    FE --> RND
```

| 步骤 | 输入 | 输出 |
|------|------|------|
| Validate BIR | Business IR | 良构 BIR |
| Validate PS | PS + BIR 符号表 | 良构 PS（或 Diagnostics） |
| Derive DP | PS 消费声明 + BIR 符号/授权 | Data Projection（可诊断） |
| Lower Backend | BIR (+ Enrichment) +（可选）DP | Backend Target IR（含推导的 projection） |
| Lower Frontend (default) | BIR | Frontend Target IR 初稿 |
| Presentation Lower | PS + 初稿 | 覆盖/增强 pages（列序、compose、emphasis） |
| Render | Target IR | 代码 |

**缺省策略：** 若输入目录无 Presentation Spec，行为与今日 MVP 一致——Normalize 补全 `list_columns` / `form_fields`（过渡 hint），再 Lower 到 Frontend IR；Backend 保持默认资源形状。

**接线状态（诚实条款）：** 参考实现尚未读取 PS；`scc compile` 仍只消费 BIR hints。schema 与示例已就位；Frontend overlay、Backend projection 推导与诊断见 [spec/appendix-b X6](../spec/appendix-b-open-decisions.md)。本接线计划已由 [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) 收口（scope-bounded，PS 不进 Kernel MUST）。

---

## 5. v0 抽象语法

序列化伴随物：[schemas/presentation.spec.schema.yaml](../schemas/presentation.spec.schema.yaml)。  
样例：[examples/crm/presentation.yaml](../examples/crm/presentation.yaml)。

v0 **不**增加 API/DTO 字段——避免 PS 膨胀成第二个业务模型。投影由 §3 的推导关系表达。

```
PresentationSpec ::= {
  version: String,
  app: AppName,                 -- MUST 与 BIR.app.name 一致（接线后校验）
  views: View+
}

View ::= {
  id: ViewId,                   -- 全局唯一，如 customer.list.default
  entity: EntityName,           -- MUST ∈ BIR.Entities
  kind: list | form,            -- v0；detail / 交互枚举见 §7
  columns?: Column*,            -- kind=list
  fields?: FieldRef*,           -- kind=form：BIR 字段名有序列表（可与 groups/blocks 二选一）
  groups?: FieldGroup*,         -- kind=form：字段分组（语法糖，Lower 为 blocks）
  blocks?: Block*,              -- kind=form：页面区块（v0 仅 field-group）
}

FieldGroup ::= {
  id: GroupId,                  -- 视图内唯一
  title?: String,
  fields: FieldRef+             -- 组内有序；各组字段并集 = 视图消费集
}

Block ::= {
  id: BlockId,
  type: field-group,             -- v0 封闭枚举；其余区块类型见 §7
  title?: String,
  fields: FieldRef+
}

Column ::= FieldColumn | ComposeColumn

FieldColumn ::= {
  name: FieldName,              -- MUST ∈ entity.fields
  label?: String,
  emphasis?: Emphasis
}

ComposeColumn ::= {
  name: ColumnName,             -- 视图局部名，非 BIR 字段
  label: String,
  kind: compose,
  parts: FieldName+,            -- 每个 MUST ∈ entity.fields
  format: String,               -- 语义模板，如 "{name} · {level}"；非 HTML
  emphasis?: Emphasis
}

Emphasis ::= primary | secondary | muted | status
```

### 5.1 静态语义（v0）

| 规则 | 级别 |
|------|------|
| `app` MUST 与配套 BIR 的 `app.name` 一致 | MUST（接线后） |
| `views[].entity` MUST 引用已声明实体 | MUST（接线后） |
| `fields` / `parts` / 字段列 `name` MUST 引用该实体已声明字段 | MUST（接线后） |
| `kind: compose` 的 `format` MUST NOT 含 HTML/脚本 | MUST |
| `emphasis` MUST 取自封闭枚举 | MUST |
| PS MUST NOT 引入 Target 词汇 | MUST |
| 同一 `views[].id` MUST 全局唯一 | MUST |

### 5.2 与 Frontend Target IR 的投影（设计意图）

| PS 构造 | Frontend IR（接线后） |
|---------|----------------------|
| `kind: list` + `columns` | `pages[]` 中 `kind: list` 的 `columns`（可含 compose 语义扩展） |
| `kind: form` + `fields` | `pages[]` 中 `kind: form` 的 `fields` 顺序与子集 |
| `kind: form` + `groups` | Lower 为 `pages[].blocks[]`（`type: field-group`）并保留扁平 `fields` 顺序 |
| `kind: form` + `blocks` | `pages[].blocks[]`（v0 仅 `field-group`） |
| `emphasis` | 可移植枚举，由 Renderer 映射为主题样式 |
| 未覆盖的实体/视图 | 保留 BIR default projection |
| `interaction`（原子壳 / 组合 Name） | `pages[].interaction`（设计态，未接线） |
| `relations`（跨槽关系） | `pages[].relations`（设计态，未接线） |

视图字段消费集同时作为 Backend projection 推导输入（§3），不在此表重复框架映射。

---

## 6. 迁移路径：`list_columns` / `form_fields`

MVP 将字段子集作为 **presentation hint** 寄居在 BIR（[schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml)、[spec/02-kernel.md §3.3](../spec/02-kernel.md)）。该做法守住了「不是 UI Target」的底线，但把呈现决策放在了错误的半衰期载体上。

| 阶段 | BIR hints | Presentation Spec |
|------|-----------|-------------------|
| **今日（`presentation.x6`）** | `scc` 仍读取；无对应 PS 视图时有效 | list compose/emphasis 与 form 顺序已接线；严格校验失败即停止发布 |
| **后续迁移** | Deprecated-toward-PS：若存在同实体 PS 视图则 PS 优先；否则回退 hints | 新模型的推荐写法 |
| **稳定态** | 新模型 SHOULD NOT 再写 hints；旧模型可经确定性迁移 Pass 抽出到 PS | 呈现变更的唯一事实源 |

**迁移不改变业务语义：** 只是把「露出哪些字段」从实体旁注挪到独立规格。授权与 API 投影仍分别归属 BIR 与 Backend IR（§3）。

---

## 7. 开放问题（v0 明确不做）

1. **多视图场景绑定**（按角色/权限选默认视图）——需与权限族代数对齐后再定。
2. **`detail` / 双栏等布局意图**——可进入后续 PS 版本的封闭枚举，或由 Interaction Pattern（`detail-page` / `split-pane`）承载；不得变成画布坐标。
3. **Interaction Pattern 库首批入库与 Frontend IR 展开形状**——从 [INTERACTION](INTERACTION.md) 原子壳必要五条起选正交子集并升格可选；**页面组合层（§8）受控子集**（如 `filtered-list-page` / `master-detail-editor`）与**跨槽关系种类（§9）**（filter-linkage / conditional-reveal / derived / …）一并纳入候选；定义 `interaction` / `interaction_params` 语法；禁止开放式页面编排 DSL；未入库继续走受控扩展。
4. **主题、品牌色、字号**——永久归属 Renderer / 主题包，不进 PS。
5. **任意单元格渲染器**——受控扩展；计入 [BOSE §6](BOSE.md) 的模型外扩展占比。
6. **View → Backend projection 推导与 conformance**——消费集 ∩ 授权可见集；诊断「前端藏、API 全量」；**已接线**（Derive Data Projection Pass，`PRES-PROJ-001/002`，conformance `presentation.x6`）。
7. **Target-local presentation profile**——是否允许并行文件（如 `presentation.mobile.yaml`）；v0 不做，仅登记。
8. **接线与 Frontend IR 扩展**——已接线：`compose` / `emphasis` 见 RFC-0010 §6.3；Interaction Pattern Expand 仍待 RFC。
9. **关联 Include → Data Projection**——受约束 `includes` 词法、depth 上限、Domain vs Query API 策略；见 [DATA-PROJECTION §7](DATA-PROJECTION.md)。
10. **呈现 diff 分类器**——Layout / Interaction / DP / Query 的自动分类与增量失效图；见 [DATA-PROJECTION §5](DATA-PROJECTION.md)。

---

## 8. 与既有理论的关系

| 理论 | 关系 |
|------|------|
| [BOSE](BOSE.md) | 呈现变更是第四类变更；原则「语义稳定、呈现独立」；PS 是可版本化的产品资产 |
| [BCT](BCT.md) | PS 是 Lower 前的并列输入；经 DP 驱动 Backend projection 而不污染 BIR |
| [DATA-PROJECTION](DATA-PROJECTION.md) | 信息需求的派生中间态；关联 Include、变更分类、增量编译；**§5** 划清与 Integration Contract 的兄弟关系 |
| [BM-SPEC](BM-SPEC.md) / [spec/](../spec/) | PS **不在** BM Spec 规范性范围内；BM Spec 仅澄清边界并标注 hints 过渡 |
| [AAC](AAC.md) | AI 可提案 PS 增量与 Interaction Pattern 选型，须经与人手写相同的 Validate |
| [POEA](POEA.md) | **业务** Pattern 展开 BIR 构造；**字段级可见性是权限族，不是 PS**；**Interaction Pattern 不在 POEA 六族**，见 [INTERACTION](INTERACTION.md) |
| [INTERACTION](INTERACTION.md) | 交互壳 Pattern 权威正文（含页面组合层 §8、跨槽关系 §9）；PS 只声明视图与 `relations[]`，不承载词表全文；关系承载于 Frontend IR `Page.Relations` |
| [A2UI / AGenUI 对照](A2UI-vs-Presentation.md) | 与运行时 Agent→UI 协议的 Informative 对照；PS schema 折中演进建议（不改 v0 正文词法） |

---

## 9. 一句话

**业务模型完成后，用 Presentation Spec 规划信息组织与信息需求声明，用 Interaction Pattern 收敛交互壳与组件联动，用 Data Projection 物化数据图并同步前后端契约；权限真相留在 BIR；用 Renderer 兑现控件与皮肤——模型可稳、产品可独迭代，且不把 UI 或安全假象写进业务源。**
