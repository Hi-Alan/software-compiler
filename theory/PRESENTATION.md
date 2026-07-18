# Presentation Spec
## 产品呈现规格

> Business answers *what is true*.
>
> Presentation answers *how it is shown*.
>
> Neither should impersonate the other.

Presentation Spec（以下简称 **PS**）是学派在 [BCT](BCT.md) 管线上的**扩展编译输入**：在 Business IR 已确立业务语义之后，用一份独立的、可 diff 的规格描述**信息架构与可移植呈现语义**，再经 Lower 合并进 Frontend Target IR。

PS **不是** BM Spec Kernel 的一部分，也**不是** BIR 的子树。它与 BIR 并列；只引用 BIR 已声明的符号。

PS **也不是**完整 UI 设计系统，更不是安全边界：藏列不等于授权；交互壳与皮肤另有归属（见 §2–§3）。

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
    ESC["Escape<br/>手写特异交互"]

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
| **Escape** | 罕见定制交互与可视化 | 悄悄混入生成物而不登记 |

### 2.1 Target-portable vs Target-local

| 档 | 内容 | 落点 |
|----|------|------|
| **Target-portable（默认）** | `views` / `columns` / `compose` / `emphasis` | PS → Frontend Target IR |
| **Target-local** | 某前端独有交互壳（仅 App 手势流、仅某库的特殊控件编排等） | Frontend Target IR 扩展，或 Escape；**不得**进入 PS 正文词汇 |

PS MUST NOT 出现 Target 禁止词（与 [spec/00-conventions.md §3.3](../spec/00-conventions.md) 同纪律）。换 Vue → React 时，portable PS 应可重用；local 部分随 Target 替换或重写。

### 2.2 交互模式边界

v0 的 `kind: list | form` 表达的是**信息架构槽位**，**不是**交互设计系统。交互壳的收敛靠 **Interaction Pattern**（§2.3），而不是开放式页面编排 DSL。

| 类别 | v0 | 后续 |
|------|----|------|
| 信息架构 | 列序、字段子集、组合列、强调档位 | 可扩展封闭枚举（如 `detail`、密度） |
| 交互模式 | 仅有 `list`/`form` 槽位；**无** Interaction Pattern 接线 | 以 Interaction Pattern 库入库并展开；未入库前走 Escape |
| 皮肤与动效 | 不进 PS | Renderer / 主题包 |

禁止把任意交互 DSL 做成图灵完备的页面编排——那会重蹈 Low-Code 画布，丧失可分析性与可 diff 审计。

**硬约束：**

1. PS 只能**引用** BIR 已声明的 entity / field（及未来的 action）；引用失效 MUST 为编译错误（接线后兑现）。
2. PS MUST NOT 改变业务语义（不得重定义 `required`、类型、权限、校验）。
3. PS MUST NOT 充当安全边界（见 §3）。
4. PS 的 Frontend Lower 产出合入 Frontend Target IR，**不**直接生成框架代码；亦**不**直接书写 Backend 框架词法。

### 2.3 Interaction Pattern（交互 Pattern）

若每个项目对手写 wizard / 抽屉 / 批量栏，呈现层会变成第二个「手写前端仓库」：Escape 膨胀，生成系统也无法保持 UI 家族一致性。解决办法与 [POEA](POEA.md) 同构——**有限、可执行、可组合的模式库**——但库必须与业务 Pattern **分仓**。

```text
POEA 业务 Pattern  →  BIR 构造（动作、状态、权限）
Interaction Pattern →  PS / Frontend IR 展开（页壳、步骤、槽位）
Renderer            →  具体控件与皮肤
```

#### 立论

| 无 Interaction Pattern | 有 Interaction Pattern |
|------------------------|------------------------|
| 特异交互大量 Escape | 常见壳入库，Escape 留给真正特异 |
| 各页交互习惯漂移 | 同一词表展开 → UI 家族一致 |
| AI/产品各自发明流程壳 | 推荐与审查落在封闭词表上 |

收敛假设（informative，同 POEA 命题精神）：企业后台交互重复度高，**低两位数**交互 Pattern 即可覆盖结构化 UI 的绝大部分；若词表线性发散，应修订库而非放宽为开放 DSL。

#### 形式化

对齐 POEA 六元组精神，名称区分以免与业务 Pattern 混淆：

```
InteractionPattern = (Name, Intent, Params, Requires, Expansion, Invariants)
```

| 成分 | 含义 | 例（wizard） |
|------|------|--------------|
| Name | 全局唯一标识 | `wizard` |
| Intent | 面向人的意图 | 「多步收集字段后一次提交」 |
| Params | 类型化参数（步数、每步字段引用等） | `steps: [{ fields: [...] }]` |
| Requires | 对宿主视图 / BIR 符号的前置条件 | 宿主实体存在；引用字段 ∈ 实体 |
| Expansion | PS / Frontend IR 上的确定性展开 | 注入步骤槽、下一步/提交导航、缺省校验时机 |
| Invariants | 展开后可机械检查的性质 | 每步字段 ⊆ 视图消费集 ⊆ 授权可见集（衔 §3） |

**纪律：**

- Expansion **MUST NOT** 改写 BIR 业务语义（不增删实体规则、不改权限）。
- Requires 只做**符号引用**；「谁能看见」仍由 BIR 权限族决定。
- 入库须证明**正交性**（不可由既有交互 Pattern 组合表达），与 POEA 同纪律。

#### 与业务 Pattern 对照

| | 业务 Pattern（POEA） | Interaction Pattern（本文） |
|--|---------------------|---------------------------|
| 回答 | 业务上有什么构造 | 用户怎样完成一次操作流 |
| 例 | `approval`、`crud`、`ownership` | `wizard`、`drawer-edit`、`list-page` |
| 换前端框架 | BIR 不变 | PS / 交互 Pattern 不变；Renderer 换皮 |
| 换业务规则 | 改 BIR / 业务 Pattern | 通常不动交互 Pattern |

`approval` 是业务；「审批用几步向导还是侧栏编辑」才是交互 Pattern——二者可组合，不可互相替代。

#### v0 候选词表（informative；候选 ≠ 已入库；未接线）

| 族 | 候选 Name | 意图（简述） |
|----|-----------|--------------|
| 结构壳 | `list-page`、`form-page`、`detail-page` | 列表 / 表单 / 详情页骨架 |
| 容器 | `drawer`、`modal`、`tabs`、`split-pane` | 叠加层与分栏 |
| 流程壳 | `wizard` | 多步收集与提交 |
| 批操作 | `batch-bar` | 多选与批量动作条 |
| 状态 | `empty-state` | 无数据时的引导壳 |

MVP 的 `views.kind: list | form` 可视为结构壳的**极薄占位**；完整 Interaction Pattern 绑定（例如视图上声明 `interaction: wizard`）为**未来语法扩展**，本轮不改 [schemas/presentation.spec.schema.yaml](../schemas/presentation.spec.schema.yaml)。未入库模式继续走 Escape，并计入 [BOSE §6](BOSE.md) 红线。

#### 组合与展开落点

设计意图（接线后）：

```yaml
# 叙事示例——非现行 schema
views:
  - id: quote.create.wizard
    entity: Quote
    kind: form
    interaction: wizard          # Interaction Pattern Name
    interaction_params:
      steps:
        - { fields: [customer, currency] }
        - { fields: [lines] }
    fields: [customer, currency, lines]
```

Expand Pass 将 `interaction` 展开为 Frontend IR 页壳构造；字段消费集仍参与 §3 的 Backend projection 推导。

---

## 3. View 与 API 投影

产品视图常常「看起来像只改 UI」，却要求后端响应形状变化：列表只要公开字段、详情要完整字段、无权限者不得在 JSON 里看到成本价。这类需求**部分**由 PS 触发，但**责任必须拆开**。

```mermaid
flowchart LR
    PS["PS: field consumption"]
    BIR["BIR: field-security"]
    BE["Backend IR: projection"]
    FE["Frontend IR: pages"]
    PS --> FE
    PS -->|"consumption set"| BE
    BIR -->|"auth truth"| BE
```

| 问题 | 真相所在 | 说明 |
|------|----------|------|
| 本视图**打算展示**哪些字段？ | **PS**（字段消费集） | list `columns` / form `fields` / compose `parts` 的并集 |
| 主体**是否被授权**看见某字段？ | **BIR**（权限族，如未来 `field-security`） | 见 [POEA](POEA.md) 权限族；PS MUST NOT 定义「谁能看」 |
| API **实际返回**什么形状？ | **Backend Target IR**（projection / resource shape） | Lower 时由「视图消费集 ∩ 授权可见集」**推导**；不是 PS 里手写 DTO |

**推论：**

1. **前端藏列、API 仍回全文** = 架构缺陷（安全假象）。接线后编译器 SHOULD 自动投影，或至少诊断「页面消费集与 endpoint 投影不一致」。
2. PS **可以驱动** Backend 投影需求（虚线：consumption set → Backend IR），但 PS **文件本身**不包含 Backend IR、不写 `JsonResource` / Policy 类名。
3. 「独立 list API」若只是同一资源的只读投影变体，应表现为 Backend IR 中的 projection（或等价构造），由视图绑定推导；若引入新的业务能力，则属于业务/ Pattern 变更，不是呈现变更。

实现与 conformance 属 [appendix-b X6](../spec/appendix-b-open-decisions.md) 及后续开放问题；本节先定责，避免把 Policy 写进 PS 语法。

---

## 4. 管线位置与 Lower 合并

Dual IR（Business IR → Target IR）不变。Frontend 一侧增加 PS overlay；Backend 一侧可在 Lower 时消费「视图消费集」以推导投影（不把 PS 词法写入 Backend IR）。

```mermaid
flowchart TB
    BIR["Business IR"]
    PS["Presentation Spec"]
    BE["Backend Target IR"]
    FE["Frontend Target IR"]
    RND["Renderer"]

    BIR -->|Lower business + auth| BE
    BIR -->|symbol table| PS
    BIR -->|Lower default projection| FE
    PS -->|Lower presentation overlay| FE
    PS -->|"consumption set for projection"| BE
    BE --> RND
    FE --> RND
```

| 步骤 | 输入 | 输出 |
|------|------|------|
| Validate BIR | Business IR | 良构 BIR |
| Validate PS | PS + BIR 符号表 | 良构 PS（或 Diagnostics） |
| Lower Backend | BIR (+ Enrichment) +（可选）视图消费集 | Backend Target IR（含推导的 projection） |
| Lower Frontend (default) | BIR | Frontend Target IR 初稿 |
| Presentation Lower | PS + 初稿 | 覆盖/增强 pages（列序、compose、emphasis） |
| Render | Target IR | 代码 |

**缺省策略：** 若输入目录无 Presentation Spec，行为与今日 MVP 一致——Normalize 补全 `list_columns` / `form_fields`（过渡 hint），再 Lower 到 Frontend IR；Backend 保持默认资源形状。

**接线状态（诚实条款）：** 参考实现尚未读取 PS；`scc compile` 仍只消费 BIR hints。schema 与示例已就位；Frontend overlay、Backend projection 推导与诊断见 [spec/appendix-b X6](../spec/appendix-b-open-decisions.md)。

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
  fields?: FieldRef*,           -- kind=form：BIR 字段名有序列表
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
| `emphasis` | 可移植枚举，由 Renderer 映射为主题样式 |
| 未覆盖的实体/视图 | 保留 BIR default projection |

视图字段消费集同时作为 Backend projection 推导输入（§3），不在此表重复框架映射。

---

## 6. 迁移路径：`list_columns` / `form_fields`

MVP 将字段子集作为 **presentation hint** 寄居在 BIR（[schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml)、[spec/02-kernel.md §3.3](../spec/02-kernel.md)）。该做法守住了「不是 UI Target」的底线，但把呈现决策放在了错误的半衰期载体上。

| 阶段 | BIR hints | Presentation Spec |
|------|-----------|-------------------|
| **今日（未接线）** | `scc` 仍读取；有效 | 文档与示例就绪；不被 compile 消费 |
| **接线后** | Deprecated-toward-PS：若存在同实体 PS 视图则 PS 优先；否则回退 hints | 新模型的推荐写法 |
| **稳定态** | 新模型 SHOULD NOT 再写 hints；旧模型可经确定性迁移 Pass 抽出到 PS | 呈现变更的唯一事实源 |

**迁移不改变业务语义：** 只是把「露出哪些字段」从实体旁注挪到独立规格。授权与 API 投影仍分别归属 BIR 与 Backend IR（§3）。

---

## 7. 开放问题（v0 明确不做）

1. **多视图场景绑定**（按角色/权限选默认视图）——需与权限族代数对齐后再定。
2. **`detail` / 双栏等布局意图**——可进入后续 PS 版本的封闭枚举，或由 Interaction Pattern（`detail-page` / `split-pane`）承载；不得变成画布坐标。
3. **Interaction Pattern 库首批入库与 Frontend IR 展开形状**——从 §2.3 候选中选正交子集；定义 `interaction` / `interaction_params` 语法；禁止开放式页面编排 DSL；未入库继续 Escape。
4. **主题、品牌色、字号**——永久归属 Renderer / 主题包，不进 PS。
5. **任意单元格渲染器**——逃生舱；计入 [BOSE §6](BOSE.md) 红线。
6. **View → Backend projection 推导与 conformance**——消费集 ∩ 授权可见集；诊断「前端藏、API 全量」；实现随 X6。
7. **Target-local presentation profile**——是否允许并行文件（如 `presentation.mobile.yaml`）；v0 不做，仅登记。
8. **接线与 Frontend IR 扩展**——见 appendix-b **X6**；`compose` / `emphasis` 及 Interaction Pattern Expand 随接线 RFC。

---

## 8. 与既有理论的关系

| 理论 | 关系 |
|------|------|
| [BOSE](BOSE.md) | 呈现变更是第四类变更；PS 是可版本化的产品资产，半衰期通常短于业务、长于框架皮肤 |
| [BCT](BCT.md) | PS 是 Lower 前的并列输入；确定性与词法边界纪律同 BCT；可驱动 Backend projection 推导而不污染 BIR |
| [BM-SPEC](BM-SPEC.md) / [spec/](../spec/) | PS **不在** BM Spec 规范性范围内；BM Spec 仅澄清边界并标注 hints 过渡 |
| [AAC](AAC.md) | AI 可提案 PS 增量与 Interaction Pattern 选型，须经与人手写相同的 Validate |
| [POEA](POEA.md) | **业务** Pattern 展开 BIR 构造；**字段级可见性是权限族，不是 PS**；**Interaction Pattern 不在 POEA 六族**，见 §2.3 |

---

## 9. 一句话

**业务模型完成后，用 Presentation Spec 规划信息组织，用 Interaction Pattern 收敛交互壳；用 Frontend Target IR 承载可移植呈现语义；用 Backend 投影兑现 API 形状；权限真相留在 BIR；用 Renderer 兑现控件与皮肤——少 Escape、保一致性，且不把 UI 或安全假象写进业务源。**
