# Business Model Specification Design (BM-Spec)
## Business Model 规范设计

> 正确的目标不是"表达一切"，而是最小威力原则（Rule of Least Power）：
> 每类知识用刚好够用的、尽可能弱的语言表达。

本文档是 [BCT](BCT.md) 的**设计层**展开，回答两个问题：**Business Model 是否有足够的表达能力与可控的复杂性**，以及**规范应当如何构建**。它直接回应 BCT §6 的开放问题 1（DSL 设计）与开放问题 3（受控扩展的形式化）。

**与正式规范的关系：** 本文档回答「为什么这样设计」。实现符合性以 [spec/](../spec/README.md) 目录下的 **Business Model Specification** 正文为准。设计决策通过 RFC 写入 spec/ 后，以 spec 为权威来源。

---

## 1. 表达力问题的诚实答案：一条谱，而非是/否

把企业软件的需求按形式化难度排开，答案是分段的：

| 层段 | 内容 | 可表达性 | 依据 |
|------|------|---------|------|
| 结构 | 实体、字段、关系、CRUD | **能，高置信度** | 存在性证明：Salesforce SObject 元数据、Odoo 模型层已在生产环境验证二十年 |
| 约束 | 校验、唯一性、条件规则 | **能** | 需要受限表达式语言（§2 Expression 层） |
| 权限 | 归属、组织范围、字段级安全 | **能** | 前提是收敛为权限族 Pattern，而非任意判断逻辑 |
| 流程 | 状态机、审批 | **边界内能** | 状态机与审批是良性结构；**图进 BIR** 的自由编排是第一个危险区（引擎作 Target 适配器实现 `approval` 不在此列，见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)） |
| 派生逻辑 | 计算字段、汇总、条件路由 | **部分能** | 取决于表达式语言的边界（§2） |
| 任意业务逻辑 | 特殊算法、外部集成、非常规服务 | **不能，也不应该试** | 能力注册表的领地（§3）：Declared Function + Declared Service |

**根本张力**：表达力和可分析性此消彼长。若 Business Model 强大到能表达任意逻辑，它就是又一门图灵完备语言——图灵完备意味着大多数性质不可判定，可验证、可 diff、可推导各层投影的全部优势随之丧失。这是理论必然，不是工程偷懒。

---

## 1.5 产品不变知识与企业个性化

与最小威力原则、四层语言并列的一级纪律：**同一套 Pattern 语法；默认用包络区分「产品不变」与「租户个性化」，并兼容把规则写死进 BIR 的嵌入式交付。**

| 层 | 承载什么 | 例子 |
|----|----------|------|
| **BIR / 产品模型** | 不变语义：实体拓扑、规则形状、字段敏感度、权限代数、能力契约、`floor` / `recommend` / `ceiling` 包络 | 「成本价属财务敏感」「销售默认不可见成本价」 |
| **租户运行时** | 企业个性化：角色任命、矩阵勾选、目录取值、（未来）扩展字段填槽 | 给自建角色「成本审计」勾上成本价读 |

```text
有效授权（示意，product）= clamp(floor ∪ admin_overlay ∪ recommend?, ceiling?)
```

- **进 BIR**：产品角色**码词汇**（作为引用符号）、策略形状、敏感域绑定（字段 ↔ 域）、不可越权的 floor/ceiling 意图；以及下文的 `config_posture`。
- **不进 BIR（product 姿态）**：租户角色成员表、管理员勾选的 FLS/RBAC **终态**矩阵、lookup 目录行、实现类绑定（§3.2 `implementations` 是同构特例）。

### 双姿态兼容

**一套语法、两种解释；禁止为 bespoke 另造 Pattern。** 根元数据（或 Target 默认；BIR 显式优先）：

```text
config_posture: product | embedded
```

| 姿态 | 谁 | BIR 里的角色列表 | 默认 `admin` | 有效授权 / 编译产物 |
|------|-----|------------------|--------------|---------------------|
| **product** | 可售卖 / 多租户 | 内置角色 + **recommend**；可选 floor/ceiling | `overlay` | `clamp(...)`；含 overlay 配置面 |
| **embedded** | 为本公司定制 | 列表即**封闭终态**（直白规则） | `off` | 等于 BIR 列表（及已写 floor）；**不**发射 overlay 管道——最轻、最好调 |

项级可覆盖姿态默认（合规字段在 product 里可 `admin: off`；embedded 里偶发薄配置面可 `admin: overlay`）。内置角色码两种姿态都进 BIR；**补新角色并授权**在 product（或项级 overlay）走管理员面；embedded 要新角色则**改 BIR 再编译**——这是直白/轻量的显式代价。

embedded **不是**对本节的违反，而是整模默认 `admin: off`：个性化需求若存在，用编译期封闭矩阵表达，而不是假装有热配置面。

**反模式：**

- product 下把 recommend 当封闭终态却不提供 overlay，又期望客户热加角色；
- product 下为每个租户 fork BIR 改 `readable_by`；
- embedded 下仍假设租户可热改矩阵却未发射配置面；
- 为两种姿态维护两套 Pattern 名。

G1（运行时自定义字段）是该原则的**结构侧**特例；权限/角色矩阵是**授权侧**同构问题。规范入口见 [spec/01-scope-and-model.md](../spec/01-scope-and-model.md)；裁决登记见 [appendix-b X7](../spec/appendix-b-open-decisions.md)；权限样板见 [field-security](../docs/patterns/field-security.md)；实现证明见 [sra-laravel USAGE](../packages/sra-laravel/docs/USAGE.md) 的 `floor` / `recommend` / `ceiling` / `admin: overlay|off`。

---

## 2. 四层语言架构

表达力与复杂度的矛盾无法在单层语言里解决，用分层结构拆解。每层表达力递增、可分析性递减，**层间边界由编译器强制**：

```mermaid
flowchart TD
    K["Kernel 内核层<br/>实体/字段/关系/约束的元模型<br/>纯声明式，封闭，全可分析"]
    P["Pattern 层<br/>crud / approval / ownership / tree ...<br/>封闭词汇 + 开放注册表（POEA）"]
    E["Expression 层<br/>受限表达式语言（条件/计算/守卫）<br/>非图灵完备：无循环、无副作用、保证终止"]
    X["受控扩展层（Controlled Extension，原 Escape Layer）<br/>能力注册表（Function / Service）+ 命名扩展点<br/>显式隔离，纳入模型外扩展占比统计"]
    K --> P --> E --> X
```

### 2.1 Kernel：极小内核，激进防守

UML 死于"再往元模型加一个概念"的循环。防守规则：**任何新概念想进 Kernel，必须先证明它无法作为 Pattern 表达。** 当前 MVP 的 BIR schema 只有实体/字段/关系/patterns 四个概念，这个克制应当制度化（Kernel 变更走 RFC，见 §4.4）。

### 2.2 Pattern：复杂度的泄洪区

这是整个架构最重要的决策：**让表达力增长发生在 Pattern 库里而不是语言里。** 新需求 → 新 Pattern 或新参数，Kernel schema 不动。语言复杂度 O(1)，表达力 O(n)。Pattern 的定义、分类学与组合代数见 [POEA](POEA.md)。

### 2.3 Expression：最容易失守的堤坝

受限表达式语言，参考对象是 Google CEL、Salesforce 公式语言、Excel 公式。硬性约束：

- 有静态类型，表达式可类型检查；
- 无循环、无副作用、无 I/O，保证终止；
- 引用可静态分析——能回答"改这个字段影响哪些规则"，这是影响分析与投影推导的基础。

一旦允许循环和副作用，整个体系退化为 Low-Code。表达不了的逻辑不是放宽表达式语言的理由，而是下沉到 §3 的信号。

### 2.4 受控扩展：显式划界

模型覆盖不了的部分必须显式转入受控扩展层，而非悄悄混入生成代码。受控扩展层的主要形态是 §3 的**能力注册表（Capability Registry）**——统一覆盖表达式级函数与系统级服务；剩余部分为命名扩展点上的手写代码。两者都计入模型外扩展占比（[BOSE §6](BOSE.md) 的 20% 警戒线）。

---

## 3. 能力注册表（Capability Registry）

**立场**：表达力不足是常态而非失败。缺口不只出现在表达式里，也出现在系统内部非常规的 **Service** 能力上（发短信、调支付、生成 PDF、同步外部 ERP、领域特有的对账服务……）。解决形态不是把 Kernel 做大，而是提供统一的**能力注册与发现机制**——**系统不关心实现，但必须关心契约、清单与用法**，以便编译器提前识别，并让用户在模型的其他环节引用。

与人机界面的 [Data Projection](DATA-PROJECTION.md) 对照：对外/中间件对接所需的 API 与 DP **同属契约投影家族**，但是 **Presentation 的兄弟，不是子类**——读模型可复用「投影图」代数，写/事件/回调走 Declared Service；**禁止**把 Partner 契约写进 Presentation Spec（详见 [DATA-PROJECTION §5](DATA-PROJECTION.md)）。

成熟先例：SQL UDF / Stored Procedure、OSGi / SPI 服务发现、Salesforce Apex + Platform Events、Kubernetes CRD + API discovery。本体系把同类思想收进 Business Model 的受控扩展层。

### 3.1 两类能力：Function 与 Service

同一注册表，两种语义角色——不能混用：

| | Declared Function | Declared Service |
|--|-------------------|------------------|
| 典型用途 | 校验、计算字段、守卫条件 | Workflow 步骤、实体动作、Agent Tool、批处理、外部集成 |
| 副作用 | 通常要求 `pure: true` 才可进入 Expression | 默认允许副作用（写库、调外部、发通知） |
| 调用方 | Expression 层 | Action / Workflow / Agent / 批任务；**默认禁止**进入 Expression |
| 执行模型 | 同步、短时、可内联到规则求值 | 同步或异步；可有超时、重试、幂等语义 |
| 失败模型 | 返回值或表达式错误 | 显式错误码 / 可重试分类 / 补偿提示 |

把 Service 伪装成 Function 塞进表达式，会把副作用与重试语义带进校验路径——这是分层失守。编译器必须按 `kind` 与 `usable_in` 强制拦截。

### 3.2 统一契约（声明白盒，实现黑盒）

能力实现是黑盒，注册声明必须是白盒。Function 与 Service 共享基础字段，Service 追加执行与发现字段：

```yaml
capabilities:
  # —— Expression 级函数 ——
  - kind: function
    name: credit_score
    title: 信用评分
    description: |
      调用外部征信服务，返回客户信用分（0-100）。
      用于授信校验与风险看板；非实时交易链路。
    params: [{ name: customer, type: Customer }]
    returns: number
    pure: true
    deterministic: false
    usable_in: [expression, validation]

  # —— 系统级服务 ——
  - kind: service
    name: send_contract_sms
    title: 发送合同签署短信
    description: |
      向联系人手机号发送合同签署链接短信。
      依赖短信网关；同一合同同一联系人 5 分钟内幂等。
    params:
      - { name: contract, type: Contract }
      - { name: contact, type: Contact }
    returns:
      type: object
      fields:
        - { name: message_id, type: string }
        - { name: status, type: enum, values: [queued, sent, failed] }
    pure: false
    deterministic: false
    async: true
    idempotent: true
    effects: [external_io, notification]
    usable_in: [workflow_step, entity_action, agent_tool]
    errors:
      - { code: GATEWAY_UNAVAILABLE, retryable: true }
      - { code: INVALID_PHONE, retryable: false }
    examples:
      - intent: "合同审批通过后通知签署人"
        usage: "send_contract_sms(contract, contact)"
```

| 契约要素 | 作用 |
|---------|------|
| `kind` / `name` / `title` / `description` | 身份与意图；清单展示与 AI 推荐的主输入 |
| 类型签名（params / returns） | 静态检查；跨环节引用时参数对齐 |
| `pure` / `deterministic` | 决定能否进入 Expression、能否缓存、能否进库级约束 |
| `usable_in` | **允许出现的环节白名单**——编译期强制，防止 Service 渗入校验表达式 |
| `async` / `idempotent` / `effects` / `errors` | Service 特有：编排、重试、审计与投影降级的依据 |
| `examples` | 给人与 AI 的用法样例；发现接口的一部分 |

**词法边界**：`implementations` 绑定（Laravel 类、Spring Bean、HTTP endpoint、WASM 模块）**不属于 Business Model**，属于 Target / 运行时配置。否则技术词汇渗入 BIR，违反 [BCT §2.4](BCT.md)。这与 §1.5「企业个性化不进 BIR」同构：整类配置面（实现绑定、授权矩阵终态、目录行）均留在 Target / 运行时。**Workflow 引擎**（Camunda / Temporal / 自研 BPM）同属 Target 适配器：可实现 `approval` 跑次与已声明 ActionRule，但产品名与流程图不进 BIR；边界见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md)。

### 3.3 发现接口：清单与详细用法

注册 alone 不够。体系必须提供**可查询的能力目录**，让编译器、建模 UI、AI Pass、业务用户在建模与编排的其他环节复用同一份真相：

```
CapabilityCatalog
  list(filter?)           → CapabilitySummary[]   # 清单：name / kind / title / usable_in
  get(name)               → CapabilityDetail      # 详情：完整契约 + examples + 当前 Target 是否已绑定实现
  resolve(usable_in)      → CapabilitySummary[]   # 按环节过滤：如「workflow 节点可选服务」
  search(query)           → CapabilitySummary[]   # 按意图文本检索（供人与 AI）
```

设计要求：

1. **编译期可见**：Normalize / Validate Pass 在编译开始前加载目录；引用未注册能力 = 编译错误；引用能力但 `usable_in` 不含当前环节 = 编译错误。
2. **建模期可见**：Business Model Editor / Workflow 设计器通过同一接口拉取清单，用户只能从合法集合中选择，而不是手写魔法字符串。Editor 创作面（模块树、Pattern 挂载、Validate / Completeness）见 [bm-editor-authoring-guide](../docs/bm-editor-authoring-guide.md)。
3. **AI 期可见**：[AAC](AAC.md) 的 Recommendation / Elicitation Pass 以目录为词汇表——推荐「审批通过后发短信」时引用已注册的 `send_contract_sms`，而不是幻觉出一个未实现的服务名。
4. **运行时可选二次发现**：若 Target 支持热插拔实现，运行时目录可补充「已绑定 / 未绑定」状态；**语义契约仍以编译期 BIR 为准**，避免运行时漂移掏空模型。

「提前自动识别」的含义是：能力一旦注册，就成为 Business Model 宇宙中的一等名字——后续 Pattern 展开、Workflow、Agent Tool 列表、权限审计都可以机械地枚举「本系统依赖了哪些外部能力」，而无需翻代码。

### 3.4 投影降级（Projection Degradation）

[BCT §3](BCT.md) 的 L2 语义保持要求一条规则投影到数据库约束、后端校验、前端表单三层。含自定义 Function 的规则做不到全层投影；含 Service 的动作更不可能出现在数据库约束里。编译器必须**显式处理投影降级**：

- Function 用于校验 → 收缩为仅后端（或声明的可执行层）执行，前端最多「提交后校验」提示；
- Service 用于动作 / 流程 → 投影为后端 Job / API Action / Agent Tool 绑定，前端仅保留触发入口与状态展示；
- 降级必须是编译期 Diagnostic，而非各层悄悄不一致。

### 3.5 多 Target 的重实现成本

客户以 PHP 实现的 Function / Service，迁移到 Spring 时需要重写。[BOSE](BOSE.md) 的资产命题在此打一个诚实的补丁：**Business Model（含能力契约与引用）零成本迁移，能力实现按 Target 计费。**

缓解方案：纯计算类 Function 允许以 **WASM** 交付（与 TODO 中「render 编译为 wasm 动态加载」共用加载机制）；带 `external_io` 的 Service 通常只能按 Target 绑定，目录中的 `get(name)` 应暴露「当前 Target 是否已实现」。

### 3.6 防空心化纪律

最大风险：把本该建模的规则与流程塞进少数上帝 Service（`do_business_stuff`），模型退化为服务调用胶水——[BOSE](BOSE.md) 公理一被架空。防守：

1. Function 与 Service 均计入模型外扩展占比，受 20% 警戒线约束；
2. 监控复用形态：跨实体、跨流程高频引用的能力 = Pattern 或标准库晋升候选（[AAC](AAC.md) Discovery）；
3. 禁止无 `usable_in`、无 `description`、无类型签名的「匿名能力」进入目录——发现接口拒绝不完整契约。

---

## 4. 规范构建方法论

反对从概念出发凭空设计 schema（MDA 的老路），主张四条。正式规范的目录结构、写作约定与章节槽位见 [spec/README.md](../spec/README.md)；开放决策登记见 [spec/appendix-b-open-decisions.md](../spec/appendix-b-open-decisions.md)。

### 4.1 语料驱动设计（Corpus-driven）

选 3–5 个真实系统（CRM、进销存、OA），把需求逐条清点，强制分类到四层之一，无法归类的记为缺口。产出两个东西：

- Kernel 概念清单的经验依据——规范的每个概念都应能指着语料说"因为这 N 条需求需要它"；
- 覆盖率基线数据（对应 [README §3](README.md) 命题 1 的“模型外扩展占比 < 20%”）。

### 4.2 规范 = 文档 + 一致性测试套件

学 ECMAScript test262：规范文档说人话，**golden 测试套件才是仲裁者**。一份 Business Model 样例 + 期望的各层投影断言，任何声称实现规范的编译器跑同一套件。这同时把 BCT 的 L2 语义保持从理论变成可执行检查。（`testdata/crm/` 是其雏形。）

### 4.3 一致性分级（Conformance Levels）

学 SQL 标准，规范分级发布，增量演进与验证，不一次赌上全部表达力：

| 级别 | 范围 | 状态 |
|------|------|------|
| Level 1 | Kernel + crud | 即当前 MVP；[spec/07-conformance.md](../spec/07-conformance.md) |
| Level 2 | Level 1 + master-detail + 标量 CEL + lifecycle + ownership + RBAC | `0.2.0-rc.1` 可执行候选；以 [Release Profile](../spec/README.md) 为准 |
| Level 3 | + approval（+ ActionRule/Capability；自由 workflow **不**同级入库）+ 数据族 + 分析族 + Capability Registry（Function / Service + 发现接口） | Future；不计入 `0.2.0-rc.1` 符合性；边界见 [RFC-0004](../docs/rfcs/RFC-0004-workflow-bir-boundary.md) |

### 4.4 演进机制

从第一天建立：schema 版本号 + 向后兼容契约（已有，见 [BCT §4](BCT.md)）；Kernel 变更走 RFC 流程；每个 RFC 必须附语料证据和"为什么不能是 Pattern"的论证。

---

## 5. 体系健康度指标

以下信号比任何论证都诚实，应持续监测：

1. **模型外扩展占比**（含 Declared Function 与 Declared Service）：> 20% 说明表达力不足或系统不在适用域；
2. **Kernel 概念数增速**：每接新项目 Kernel 就要加概念 = 分层失守，复杂度在往语言里漏。健康状态是 Pattern 库在长、Kernel 不动；
3. **Expression 使用形态**：用户在表达式里写"程序"（深度嵌套、模拟循环）= 有该沉淀的 Pattern 未被识别；
4. **能力复用形态**：跨实体、跨流程高频引用的 Function/Service = Pattern 或标准库晋升候选；
5. **目录完整度**：被引用但未注册、或已注册但缺少 `usable_in`/用法样例的能力占比——发现接口形同虚设的领先指标。

信号 3、4、5 汇入同一反馈回路：受控扩展层的异常使用与目录缺口，是 Pattern 层与标准能力库的最佳发现源。

---

## 6. 结论

- 结构化的 70–80% 有存在性证明，表达力不必担心；
- 真正的胜负手是 **Expression 层的边界纪律**和 **Pattern 层能否吸收增长**；
- 表达力不足是常态；正确形态不是只注入表达式函数，而是 **Capability Registry**：Function 管计算与校验，Service 管副作用与集成，二者共享契约与发现接口，编译器按 `usable_in` 强制环节边界；
- 设计工作量不在「允许注册」，而在契约完整性、发现接口、投影降级、防空心化四处；
- 规范建设从语料清点开始，而不是从写 schema 开始。
