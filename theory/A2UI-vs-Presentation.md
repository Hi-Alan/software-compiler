# A2UI / AGenUI 与 Presentation Spec：对照、差异与演进建议

> **Status:** Informative  
> **Date:** 2026-07-24  
> **依据：** [PRESENTATION.md](PRESENTATION.md)、[INTERACTION.md](INTERACTION.md)、[AAC.md](AAC.md)、[schemas/presentation.spec.schema.yaml](../schemas/presentation.spec.schema.yaml)、[schemas/frontend.ir.schema.yaml](../schemas/frontend.ir.schema.yaml)、[A2UI Protocol v0.9](https://a2ui.org/specification/v0.9-a2ui/)、[Google A2UI](https://github.com/google/A2UI)、[AGenUI](https://genui.amap.com/)、[AGenUI GitHub](https://github.com/AGenUI/AGenUI)

本文固化 **A2UI（Agent→UI 运行时协议）**、其原生实现 **AGenUI**，与学派 **Presentation Spec（编译期产品呈现规格）** 的定位差异；并对 PS schema v0 给出**折中演进建议**（非正式规范）。实现符合性以 `schemas/` 与 [spec/](../spec/) 为准；本文**不**修改任何 schema。

---

## 1. 一句话定位

- **共识：** UI 结构与业务/应用数据应分离；生成侧须受**封闭能力目录（Catalog）**约束，而非自由 HTML/JS。
- **分歧：** A2UI 是 **Agent→客户端的运行时流式 UI 协议**；Presentation Spec（PS）是 **编译期、与 BIR 并列的产品呈现规格**（信息架构 overlay）。
- **关系：** AGenUI 是 A2UI v0.9 的一种跨端原生渲染实现，可作 Catalog / 组件生态参照；**不得**把 A2UI 消息或 AGenUI SDK 当作 PS 词法，也不得用其替代 `scc` 主编译产物。

| | |
|--|--|
| **A2UI** | Agent 向客户端流式投递声明式 UI 消息（`createSurface` / `updateComponents` / `updateDataModel` / `deleteSurface`） |
| **AGenUI** | 对齐 A2UI 的 iOS / Android / HarmonyOS 原生 SDK（共享 C++ 引擎 + 平台渲染） |
| **Presentation Spec** | 与 BIR 并列的呈现规格：视图、列序、组合列、强调；只引用 BIR 符号 |
| **关系** | 协议与规格分属运行时 vs 编译期；可互为参照，不可互换 |

---

## 2. 核心对照表

| 维度 | A2UI / AGenUI | Presentation Spec（本学派） |
|------|---------------|---------------------------|
| **本质** | Agent–客户端 UI 协议 +（可选）原生渲染器 | 编译输入：产品信息架构规格 |
| **Source of Truth** | 会话中的协议消息流 + Catalog Schema | 版本化 `presentation.yaml`（接线后）+ BIR 符号表 |
| **时机** | 运行时、可按 chunk 渐进渲染 | 编译期 Lower 前 overlay；今日 schema 就绪、`scc` 未接线（X6） |
| **能力边界** | Catalog 内组件树、data model、Action / Function Call | `views` 消费集、组织与强调；禁止组件库专名与布局树 |
| **AI 的位置** | 主链路：LLM 直接产出协议 JSON | 辅助：AI Pass 提案 PS 增量，须经与人手写相同的 Validate（[AAC](AAC.md)） |
| **确定性** | 同意图多次生成的 UI 可不同；客户端按 Catalog 校验 | 同一 BIR+PS 编译结果应对齐 |
| **目标平台** | AGenUI：移动原生；A2UI 本身可绑多种客户端 | 当前 MVP：Laravel + Vue(TDesign)；换 Target = 换 Renderer |
| **Catalog** | 统一组件+函数 Schema；客户端 `catalogId` 协商 | 无运行时 Catalog；能力纪律近 [Capability Catalog](BM-SPEC.md)，对象不同 |
| **与业务模型** | 不要求 BIR；数据常在 `updateDataModel` | **必须**引用 BIR entity/field；不得改业务语义或充当安全边界 |

---

## 3. 两条主路径

```mermaid
flowchart LR
    subgraph a2uiPath [A2UI_runtime]
        NL[Natural_language] --> Agent[LLM_Agent]
        Agent --> Msg[A2UI_JSON_stream]
        Msg --> SM[SurfaceManager]
        SM --> Native[Native_or_client_widgets]
    end

    subgraph scPath [SoftwareCompiler]
        BIR[Business_IR] --> Pass[Compiler_Passes]
        PS[Presentation_Spec] --> Lower[Frontend_Lower]
        Pass --> FE[Frontend_Target_IR]
        Lower --> FE
        FE --> R[Renderer]
        R --> Code[Vue_etc]
    end
```

直觉上：

```text
A2UI:   Intent ──(Agent)──► protocol messages ──► Surface / widgets
SC:     BIR + PS ──(Passes)──► Frontend IR ──(Renderer)──► Code
```

A2UI 优化的是「智能体当场画出可交互界面」；PS 优化的是「企业产品呈现决策可 diff、可复用、与业务半衰期资产解耦」。二者解决的问题相邻，机制层不同。

---

## 4. 表面相似、勿混

口号接近（声明式 UI、Catalog、结构与数据分离），但不应混为一谈。

### 4.1 「声明式 UI」

| | A2UI | PS |
|--|------|-----|
| 含义 | 扁平邻接表组件实例 + 属性，由客户端渲染 | 视图级信息架构：露出哪些字段、如何组合与强调 |
| 粒度 | 控件节点（Text、Button、Row…） | 视图槽位（`list` / `form`）与列/字段集合 |
| 禁止项 | 由 Catalog 限定组件与函数 | 禁止 CSS、像素、组件库专名、任意 JS（见 [PRESENTATION §2](PRESENTATION.md)） |

### 4.2 「Catalog」

| | A2UI Catalog | 学派侧相近物 |
|--|--------------|--------------|
| 内容 | 组件类型、函数、主题 schema | BM Spec Capability Catalog；未来 portable presentation 能力轮廓 |
| 用途 | 约束 Agent 输出；客户端协商 `catalogId` | 发现/校验 Declared Function·Service；**不是** UI 组件目录 |
| 误用 | 把 AGenUI `agenui_catalog.json` 整份塞进 PS | 把业务 Capability 当成页面编排 DSL |

### 4.3 「结构 / 数据分离」

| | A2UI | PS / 管线 |
|--|------|-----------|
| 结构 | `updateComponents` | PS 消费集 + Frontend IR page/column |
| 数据 | `updateDataModel`（及可选客户端回传） | BIR 真相 + Backend projection（消费集 ∩ 授权）；PS **不**手写 DTO |
| 安全 | 协议层不替代授权 | PS MUST NOT 充当安全边界（藏列 ≠ 授权） |

### 4.4 「流式」

A2UI / AGenUI 的流式是**运行时 chunk → 渐进 UI**。编译学派的「流式」若出现，应落在可选 Agent 旁路或调试预览，**不是** PS 文件格式，也不是 `scc compile` 的主路径语义。

---

## 5. PS schema v0 字段级差异

对照对象：[`schemas/presentation.spec.schema.yaml`](../schemas/presentation.spec.schema.yaml)（v0）与 A2UI v0.9 消息 / AGenUI Catalog。

| PS v0 | A2UI / AGenUI | 结论 |
|-------|---------------|------|
| `version`、`app`、`views[]` | `createSurface`（`surfaceId` + `catalogId`）+ 后续组件更新 | 文档级、应用级规格 vs 会话级 surface 生命周期 |
| `views[].id` / `entity` / `kind: list\|form` | 无对等「视图」原语；用 Column/List/Tabs 等拼出页面 | PS 的 `kind` 是**信息架构槽位**，不是组件类型 |
| `columns[]`（含 `compose` / `parts` / `format` / `emphasis`） | 组件树节点 + 绑定 path；强调靠样式/变体 | PS 表达**消费集与可读组织**；A2UI 表达**可任意布局的控件图** |
| `fields[]`（form 有序字段名） | TextField / CheckBox / ChoicePicker 等输入组件集合 | 同为「表单露出哪些」，粒度与词法不同 |
| （无） | Catalog 协商、`sendDataModel`、Action 事件、Function Call | **运行时/客户端能力**；不进 PS |
| （无组件名） | 18 标准组件 + AGenUI 扩展（Table、Carousel、Web、RichText…） | 组件名归 **Renderer**；Agent 场景归可选 **runtime Catalog** |
| 硬约束：只引用 BIR 符号 | 不强制 BIR；数据可自洽于 data model | PS 绑定业务符号表；A2UI 可服务无编译器的 Agent 应用 |

**示例对照（CRM，语义相近、形态不同）：**

PS（[`examples/crm/presentation.yaml`](../examples/crm/presentation.yaml)）用 `customer.list.default` 声明组合列 `identity = name · level`。A2UI 等价意图通常是：`createSurface` → `updateComponents` 里一组 Text/Row/List 节点，文案或绑定来自 `updateDataModel`——**没有**「view id + entity + compose」这一层产品规格词汇。

当前 Frontend IR（[`schemas/frontend.ir.schema.yaml`](../schemas/frontend.ir.schema.yaml)）仍是 `pages[].kind: list|form` + columns/fields，与 PS v0 同形、更靠近编译产物；亦**尚未**表达 A2UI 组件树。

---

## 6. 折中演进建议（非正式）

激进度约定：PS **可**吸收少量与「可移植呈现」同层的概念；**不**引入具体组件名与布局树。下列条目是建议，**不是** schema 变更承诺。

### 6.1 可吸收（建议）

1. **可选 `catalog_ref`（或等价文档级约定）**  
   - 含义：声明本应用呈现能力与某 **portable catalog 轮廓**对齐（抽象 id 或 URL）。  
   - 用途：供未来 AI Pass / 校验「提案是否超出约定能力」；与 A2UI 的 `catalogId` **同构于协商思想**，但值不是组件实例，也不等于 AGenUI 平台 Catalog 全文。  
   - 落地形态：优先作为 PS 顶层可选字段进入下一版 schema 讨论；接线前可用 README/约定占位。

2. **正文级划清「结构意图 vs 数据绑定」**  
   - PS 只定消费集与组织（及封闭枚举内的槽位扩展）。  
   - 运行时 data model、流式 patch、客户端 Action 回传若存在，**另立协议**（可 A2UI 兼容或自研精简 envelope），**不**写入 `presentation.yaml`。

3. **开放议题继续走既有槽位，不借 A2UI 引入画布**  
   - 多视图绑定、`detail`、双栏等仍按 [PRESENTATION §7](PRESENTATION.md) 与 [INTERACTION](INTERACTION.md) 演进。  
   - 禁止用邻接表坐标或自由页面编排 DSL「兼容 A2UI」而掏空 PS 可分析性。

### 6.2 明确勿吸收

- 组件类型名（Text、Button、Row…）及 children 邻接表  
- 像素、主题 token、CSS、深浅色切换 API（归 Renderer / 主题包）  
- `createSurface` / `deleteSurface` 等 Surface 生命周期消息  
- AGenUI / 各平台 SDK 的 `SurfaceManager`、`beginTextStream` 等 API  
- 将 A2UI JSON 作为 BIR 或 PS 的源格式  

### 6.3 与 PRESENTATION 硬约束的一致性

演进建议不得削弱：

1. PS 只引用 BIR 已声明符号；  
2. PS 不改变业务语义；  
3. PS 不充当安全边界；  
4. PS Lower 合入 Frontend IR，不直接生成框架代码、不手写 Backend 词法。

---

## 7. 相邻层归属短议

本节只定「落在哪一层」，**不**修改 Frontend IR / Interaction Pattern schema。

### 7.1 Frontend Target IR

- **现状：** 可移植 `pages` / `columns` / `fields`；由 BIR 默认投影与（未来）PS overlay 合并。  
- **归属建议：** 若产品需要「Agent 表面」或 A2UI 子集渲染，扩展点在 **Frontend IR** 或独立 **runtime binding**（例如 page 旁路挂 surface 通道），**不在** PS。  
- PS 仍只输出消费集与强调等 portable 语义；组件树若出现，应是 Lower/Renderer 或旁路协议的产物。

### 7.2 Interaction Pattern

- A2UI 的 Tabs、Modal、List 等与交互壳**外观相似**。  
- 学派语义是 **Pattern Expand**（页壳、步骤、槽位）写入 PS/Frontend IR，见 [INTERACTION.md](INTERACTION.md)；**不是**向客户端流式发送协议消息。  
- 选型：交互收敛走 Interaction Pattern 库；Agent 即兴布局走可选运行时协议——分库，避免把 POEA 业务 Pattern 与 UI 协议搅在一起。

### 7.3 Agent 运行时协议

- 若产品明确需要生成式 UI：建议作为 **`scc` 主编译之外的可选旁路**（A2UI 兼容层或自研精简 envelope）。  
- 纪律对齐 [AAC](AAC.md)：Agent 输出须可校验（Catalog / schema）；**不得**绕过验证直接成为企业主界面的唯一真相。  
- 旁路可以消费已编译 API / 投影；**不**替代 Business IR 与 PS 作为产品资产。

```mermaid
flowchart TB
    BIR[Business_IR]
    PS[Presentation_Spec]
    FE[Frontend_IR]
    R[Renderer]
    RT[Optional_Agent_runtime_A2UI]
    BIR --> FE
    PS --> FE
    FE --> R
    BIR -.->|"APIs_projections"| RT
    RT -.->|"does_not_replace"| FE
```

---

## 8. 对 AAC / AI Pass 的启示

| A2UI / AGenUI 做法 | 学派对应 |
|--------------------|----------|
| Catalog Schema 约束 LLM 输出 | AI Pass 提案必须过 schema + 良构性 + 不变量（验证三明治） |
| freestanding catalog 可独立投喂 Agent | 未来 `catalog_ref` / portable 轮廓可作 PS 提案的约束附件 |
| `skills/a2ui-generation` | **外部参照**（设计规则与默认 Card 布局等）；**不是**本仓库 skill，也不等于 PS 作者指南 |

AI 可提案 PS 增量与 Interaction Pattern 选型（[PRESENTATION §8](PRESENTATION.md)）；生成 A2UI 消息若存在，应视为**另一类提案**（runtime），同样需要确定性校验，且默认不入库为 PS。

---

## 9. 开放问题

1. **仓库内是否维护 freestanding portable presentation catalog？**  
   若引入 `catalog_ref`，轮廓文件放在 `schemas/` 还是 `corpus/`、与 A2UI basic catalog 的映射粒度如何定。

2. **Web Renderer 是否实现 A2UI 消息子集？**  
   与 Vue(TDesign) 主 Renderer 并存还是仅 Playground；不影响 PS v0 接线（X6）的优先级判断。

3. **与 appendix-b X6 的顺序**  
   先接线 PS→Frontend IR（compose/emphasis），再考虑 `catalog_ref`；避免未接线前膨胀词法。

4. **Target-local / 多端 profile**  
   [PRESENTATION §7.7](PRESENTATION.md) 已登记；AGenUI 三端原生不自动推导出 `presentation.mobile.yaml`，需单独决策。

5. **Agent 旁路的安全与投影**  
   运行时 UI 若展示字段，仍须遵守「消费集 ∩ 授权可见集」；协议层不能伪造授权。

---

## 10. 一句话结论

**A2UI/AGenUI 教的是：用封闭 Catalog 约束 Agent，并把 UI 结构与数据补丁分成可流式的运行时消息；Presentation Spec 守的是：产品呈现决策作为与 BIR 并列的可 diff 规格，只谈信息架构与消费集。** 可借鉴协商与校验纪律（如可选 `catalog_ref`），不可把组件树、Surface 生命周期或原生 SDK 塞进 PS——那些分别归 Frontend IR / Interaction Pattern / 可选 Agent 旁路与 Renderer。
