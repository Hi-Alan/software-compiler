# Business Compiler Theory (BCT)
## 业务编译理论

> 编译原理证明了一件事：只要源语言的语义是形式化的，
> 从高层表达到低层实现的翻译就可以是确定的、可验证的、可优化的。
> BCT 把这个结论从程序语言搬到企业业务。

BCT 是学派的机制层理论。[BOSE](BOSE.md) 确立了「业务是源代码」，BCT 回答：**业务如何被形式化、编译和验证。**

---

## 1. 编译模型总览

```mermaid
flowchart TD
    BM["Business Model<br/>（人书写：Business DSL）"]
    BIR["Business IR<br/>（规范化机器表示，技术无关）"]
    PS["Presentation Spec<br/>（信息架构与可移植呈现语义）"]
    IP["Interaction Pattern Expand<br/>（页壳 / 步骤 / 槽位）"]
    DP["Data Projection<br/>（派生：信息需求图）"]
    TIR["Target IR<br/>（Backend + Frontend，按 Target 类别）"]
    CODE["Code / Schema / Config<br/>（编译产物）"]

    BM -->|Parse + Normalize| BIR
    BIR -->|"Pattern Expansion / Enrichment / Validation<br/>（Compiler Passes）"| BIR
    BIR -->|symbol table| PS
    BIR -->|auth crop| DP
    PS -->|Derive| DP
    PS -->|bind| IP
    IP -->|page shell overlay| TIR
    PS -->|"Presentation Lower<br/>（overlay Frontend IR）"| TIR
    BIR -->|Lowering| TIR
    DP -->|Backend / Frontend data contracts| TIR
    TIR -->|Renderer| CODE
```

Dual IR 不变：Business IR 与 Target IR 分离。Presentation Spec 是与 BIR **并列**的编译输入，不属于 BM Spec Kernel。PS 的 Frontend overlay 写入 Frontend Target IR；PS 声明的信息需求经 **[Data Projection](DATA-PROJECTION.md)** 派生后，可驱动 Backend 投影 / Query 形状（**不把 PS 词法写入 Backend IR，也不把 DP 写入 BIR**）。视图可绑定 [Interaction Pattern](INTERACTION.md)（呈现侧分库，不进 POEA 业务六族）；Expand 写入 Frontend IR 页壳。完整定义见 [PRESENTATION.md](PRESENTATION.md)、[INTERACTION.md](INTERACTION.md)、[DATA-PROJECTION.md](DATA-PROJECTION.md)。

与程序语言编译器的严格对应：

| 程序编译器 | Business Compiler | 本仓库实现 |
|-----------|-------------------|-----------|
| Source Code | Business Model（DSL 文本） | `examples/crm/business.ir.yaml`（MVP 直写 IR） |
| AST → IR | Business IR | `internal/bir/` |
| （无直接对应；近似于独立的 UI 规格输入） | Presentation Spec | `schemas/presentation.spec.schema.yaml`、`examples/crm/presentation.yaml`（`presentation.x6` 已接线） |
| （无直接对应；UI 交互壳模式库） | Interaction Pattern | [INTERACTION.md](INTERACTION.md)（**词表就绪；schema / Expand 未接线**） |
| （无直接对应；近似于需求驱动的数据形状分析） | Data Projection | [DATA-PROJECTION.md](DATA-PROJECTION.md)（**理论就位；Pass 未接线**；今日近似为视图字段消费集） |
| 优化与分析 Pass | Enrichment / Validation / AI Pass | `internal/pass/` |
| Lowering（如 LLVM IR → MIR） | Business IR → Target IR；PS overlay → Frontend IR；DP → 投影形状 | `internal/pass/`（核心 Lower）+ `internal/presentation/`（`presentation.x6`）；Interaction / 完整 DP 待接线 |
| Backend / CodeGen | Renderer | `internal/render/` + `templates/` |
| 目标平台（x86/ARM） | Laravel / Vue / Spring / Flutter… | `--backend` / `--frontend` |

---

## 2. 核心概念的形式化

### 2.1 Business IR

一个 Business IR 是一个七元组：

```
BIR = (App, E, F, R, P, C, W)

E  实体集合 Entities
F  字段映射 Fields: E → 字段列表（名称、类型、约束）
R  关系集合 Relations ⊆ E × E × {reference, collection, ...}
P  模式标注 Patterns: E → 已应用 Pattern 实例的集合
C  约束集合 Constraints（校验、唯一性、业务规则）
W  流程集合 Workflows（生命周期、审批，MVP 未实现）
```

**良构性（Well-formedness）**：BIR 必须满足一组可机械检查的条件，例如：所有 `reference` 的 target 实体存在；同一实体内字段名唯一；Pattern 实例的参数满足其签名。良构性检查是编译的第一道确定性关卡——无论 IR 来自人手还是 AI。

**关键设计约束**：BIR 中禁止出现任何 Target 词汇。判据是机械的：删除所有 Renderer 和 Target IR 定义后，BIR schema 不需要任何修改。

MVP 曾将 `list_columns` / `form_fields` 作为 **presentation hint** 寄居 BIR（标注为 convention，不是 UI target），以守住词法边界。呈现决策的正式归属是独立的 [Presentation Spec](PRESENTATION.md)；hints 为过渡形态，接线后由 PS 优先，稳定态迁出 BIR（见 PRESENTATION §5）。

### 2.2 Compiler Pass

Pass 是编译器的原子组成单元，类型为 IR 到 IR 的变换：

```
Pass : IR → IR ∪ Diagnostics
```

Pass 分为四类：

| 类别 | 作用 | 例 |
|------|------|----|
| Normalize | 补全缺省、统一形态（Convention over Configuration） | 缺省 label、自动主键 |
| Expand | 展开 Pattern 为具体 IR 构造 | crud → list/create/get/update/delete 动作 |
| Validate | 良构性与业务一致性检查，产出 Diagnostics | 悬空引用、循环依赖 |
| Lower | 降级到 Target IR | 实体 → 表 + 资源 + 端点 |

Pass 的组织遵循两条纪律：**每个 Pass 单一职责**；**Pass 之间只通过 IR 通信**，不允许旁路状态。这使得管线可插拔——AI Pass（见 [AAC](AAC.md)）能以完全相同的接口接入。

### 2.3 双 IR 架构命题

**命题（设计论证，不是形式定理）：** 在业务语义需要跨 Target 保持、各 Target 又具有独立技术词法、且生成器不允许隐藏业务规则这三个前提下，单 IR 架构会把技术概念上推到业务表示，或把业务语义下沉到生成器；双 IR 能降低这两类耦合。

论证：设只有一层 IR。每接入一个新 Target，其特有概念（Laravel 的 Policy、Spring 的 Bean、Flutter 的 Widget）要么进入该 IR（污染：业务层出现技术词汇，且不同 Target 的词汇互相冲突），要么硬编码进生成器（耦合：生成器与业务结构绑死）。这里的“增长”是待实验验证的架构风险，不宣称已经证明其必然性或增长阶数；反例可以通过严格受限的单 Target 系统或其他中间表示分层构造。

双 IR 通过引入中间层切断这个增长：Business IR 只随**业务表达力**增长，Target IR 只随**平台类别**（backend/frontend/mobile…）增长，具体框架差异被压到 Renderer 的模板里。三层各自的变化频率与变化原因不同——这是关注点分离在编译器架构上的直接应用。

Presentation Spec 不破坏双 IR：它不引入第三套「业务 IR」，只为 Frontend Lower 提供**呈现 overlay**，并经 **Data Projection** 向 Backend 提供**可分析的信息需求**（派生中间态，类比 Capability IR）。产品改版改 PS；业务规则改 BIR；换控件库改 Renderer——三者解耦（见 [PRESENTATION.md](PRESENTATION.md) §3、[DATA-PROJECTION.md](DATA-PROJECTION.md)）。

**Dependency-aware Incremental Compilation（设计目标）：** 对 PS / Interaction / DP 的 diff 做变化分类（Layout vs Data Projection vs Query vs Business），只失效真正受影响的 Target 切片。确定性重编译是正确性前提；增量是工程优化，不得牺牲 L2 投影一致性。

**Target IR 的可移植性判据**：同类别的两个框架（如 Laravel 与 Spring）应共享同一份 Target IR，只更换 Renderer。若接入新框架需要修改 Target IR schema，说明该 schema 中混入了框架词法，应当上收或下推。PS 中的 `emphasis` / `compose` 必须保持可移植语义，由各 Frontend Renderer 映射，不得写成框架专名。

### 2.4 Renderer 与词法边界

Renderer 是唯一允许出现框架词法（Eloquent、Laravel Validation、TDesign 组件名）的层。这条边界是机器可检查的：对 `internal/bir/`、`internal/tir/`、`schemas/` 做词法扫描，出现任何框架专名即违规。

Renderer 的实现形态（模板引擎、AST 打印器、甚至 LLM）是自由的，但必须满足 §3 的确定性要求。

---

## 3. 正确性定义

一个编译器必须回答「编译对了」是什么意思。BCT 给出三级正确性，强度递增：

**L1 结构正确（Structural）**：输出满足 Target IR schema，生成代码可通过目标平台的编译/静态检查。这是最低要求，纯机械可验。

**L2 语义保持（Semantic Preservation）**：Business IR 中的每一条业务事实，在产物中存在可追溯的投影，且各层投影口径一致。例如 `required: true` 必须同时体现为数据库 NOT NULL、后端校验规则、前端表单必填——三者由同一 IR 字段派生，而非独立编写。可通过契约测试验证：以 BIR 为测试预言（test oracle），自动生成各层的一致性断言。

**L3 行为等价（Behavioral）**：对同一 Business IR 编译出的两个不同 Target（如 Laravel 与 Spring），在相同输入下 API 行为等价。这是跨 Target 可移植性的最终检验，也是最难的一级——学派承认 L3 目前只能通过共享测试套件近似验证，无法形式证明。

此外有一条横切要求：

**确定性（Determinism）**：`compile(BIR)` 是纯函数——同一 IR 与同一编译器版本，输出逐字节一致。这是回归测试（golden file，见 `testdata/crm/`）、增量重编译与业务 diff 审计的基础，也是 [AAC](AAC.md) 中「AI 在环内、但确定性在环外」的前提。

---

## 4. 业务语义的版本化

Business Model 是长半衰期资产（[BOSE](BOSE.md) 公理二），必然经历演化，因此 BCT 必须内建版本语义：

- **IR 版本化**：BIR 携带 `version` 字段；schema 演化遵循「新版本编译器必须能读旧版本 IR」的向后兼容契约，破坏性变更需提供确定性的 IR 迁移 Pass（`BIR(v1) → BIR(v2)`，与普通 Pass 同型）。
- **业务 diff**：两份 BIR 的差异就是业务变更的精确描述——「新增了发票实体」「审批阈值从 100 万改为 50 万」。这使业务变更第一次可以像代码一样被 review、被审计、被回滚。
- **数据迁移推导**：BIR diff 可推导出数据库迁移的骨架（加列、改约束）。学派承认破坏性变更（拆分实体、改字段语义）无法全自动，此处是 AI 辅助 + 人工确认的场景。

---

## 5. 与 Generator 的本质区别（机制层重述）

[PHILOSOPHY.md](../PHILOSOPHY.md) 从理念上区分了 Compiler 与 Generator，BCT 给出机制判据。满足以下四条才是 Compiler：

1. 存在形式化的、与产物解耦的中间表示（IR）；
2. 变换由单一职责的 Pass 组成，Pass 间只通过 IR 通信；
3. 有明确的正确性定义与确定性保证，产物可重放、可回归；
4. 编译是持续的：源变更 → 重编译，而非一次性脚手架。

传统 Generator 通常四条全不满足：模板直接吃业务配置（无 IR）、逻辑散落在模板条件里（无 Pass）、生成后人工改（无重编译）、无正确性定义（无回归锚点）。

---

## 6. 开放问题

理论的诚实性要求列出未解决的问题：

1. **Business DSL 的具体语法**：MVP 直写 YAML IR，供人书写的 DSL（表达力、可读性、可 diff 性的平衡）尚未设计。规范层的设计框架已在 [BM-Spec](BM-SPEC.md) 给出（四层语言架构 + 语料驱动方法论），具体语法待 Level 2 设计。
2. **表达力与复杂度的临界点**：Workflow、复杂权限（行级、字段级）、跨实体事务规则进入 BIR 后，schema 复杂度是否仍可控？[BM-Spec §2](BM-SPEC.md) 的答案是分层吸收（复杂度增长发生在 Pattern 层而非 Kernel），是否成立由健康度指标（[BM-Spec §5](BM-SPEC.md)）持续检验。这是命题 1（[README §3](README.md)）的深水区。
3. **受控扩展的形式化**：设计答案见 [BM-Spec §3](BM-SPEC.md) 的能力注册表——Declared Function 与 Declared Service 统一契约、`usable_in` 环节边界、Capability Catalog 发现接口（清单与详细用法）、投影降级与防空心化纪律。命名扩展点上手写代码如何在重编译中幸存，仍待机制设计。
4. **L3 行为等价的验证方法**：共享测试套件之外，是否存在更强的验证手段。
