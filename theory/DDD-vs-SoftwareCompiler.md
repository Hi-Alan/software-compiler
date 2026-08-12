# DDD 与软件编译学派：对照与展望

> **Status:** Informative  
> **Date:** 2026-07-15  
> **依据：** [README.md](README.md)、[BOSE.md](BOSE.md)、[BCT.md](BCT.md)、[POEA.md](POEA.md)、[BM-SPEC.md](BM-SPEC.md)、[spec/](../spec/)、[examples/quote-to-cash/](../examples/quote-to-cash/)、[corpus/inventory.md](../corpus/inventory.md)、[spec/appendix-b-open-decisions.md](../spec/appendix-b-open-decisions.md)

本文总结「DDD 与本项目有何不同、DDD 哪些痛点可在本项目中得到机制层解决」的对照结论。非正式规范；实现符合性以 [spec/](../spec/) 为准。

---

## 1. 一句话定位

- **共识：** 领域模型是核心资产；需要统一语言。
- **分歧：** DDD 把模型写在代码里、靠纪律对齐实现；本项目把 Business Model / BIR 当作源代码，用编译器强制模型—实现一致。
- **BOSE 原话：** 「机器可验证」是与 DDD 的分水岭——分离不能靠纪律和文档，必须靠形式化载体与编译器强制。

---

## 2. 核心对照表

| 维度 | DDD | 本项目（软件编译学派） |
|------|-----|------------------------|
| 源代码 | 领域模型实现在代码里 | Business Model / BIR；代码是编译产物 |
| 模型—实现关系 | 一致性靠纪律、测试、Review | IR + Pass + L2 语义保持（投影） |
| 统一语言 | 口头/文档约定 | BIR 词汇表；禁止 Target 词法 |
| 复用单元 | Repository、Factory 等实现层模式 | POEA Pattern（可执行 Expand） |
| 技术栈变更 | 常与框架绑定，迁移≈重写 | 同一 BIR 换 Target（稳定性命题） |
| 变更分类 | 业务/技术混在同一 PR | 业务 / Pattern / **呈现**（Presentation Spec）/ 技术（Target）四类变更分离（见 [BOSE](BOSE.md)） |
| 适用域 | 复杂核心域到 CRUD 均可谈 | 结构化企业信息系统 80% + 模型外扩展 20% |

---

## 3. 架构层面的不同

1. **DDD = 建模方法论 + 代码组织；本项目 = 编译管线 + 规范**  
   `Business Model → BIR →（Expand/Validate）→ Target IR → Code`。

2. **Analysis Patterns vs POEA**  
   Fowler 模式给人读；POEA Pattern 是六元组（含 Expansion、Invariants），是编译单元。

3. **多层投影**  
   DDD 弱覆盖「DB / API / 前端口径一致」；本项目用 L2 语义保持与 Projection Degradation。

4. **Strategic Design**  
   Bounded Context / Context Map 在本项目中基本空白；今日形态更接近单 App 统一拓扑（如 Quote-to-Cash）。

5. **Aggregate vs Pattern 组合**  
   Aggregate 管运行时事务边界；本项目把结构/不变量拆到 `master-detail` + Expression + `lifecycle×approval`，事务语义落在 G2（未颁布）。

---

## 4. DDD 痛点 → 本项目回应（展望）

| DDD 痛点 | 本项目机制 | 成熟度（2026-07） |
|---------|-----------|------------------|
| 模型与实现漂移 | 单一事实源 + 确定性重编译 | 方向已定；MVP 子集可证 |
| 多层规则口径不一致 | L2 投影；降级诊断 | 设计已有；全层未齐 |
| 统一语言无法强制 | BIR + 禁 Target 词 | 规范骨架有；DSL 待 Level 2 |
| 重复发明 CRUD/审批/权限 | POEA Pattern 库 | `crud` 已实现；其余多 Unspecified |
| 模型外扩展失控 | Capability Registry + 20% 警戒线 | 设计完整；统计方法待定 |
| Domain Service 任意方法 / 纯浊混写 | Expression 硬边界 + Function/Service 分流（§12） | 规范骨架有；语法 Unspecified |
| Port/ACL 与模型脱节、实现不可发现 | Capability 契约 + Catalog；不等价完整 ACL（§13） | 设计完整；语义映射未做 |
| 换栈等于重写领域实现 | 双 IR + Renderer 边界 | 命题可证伪；多 Target 未齐 |
| 业务变更不可 diff | BIR diff / 版本化 | 机制叙述有；工具链初级 |
| 影响分析靠人肉 | Expression 静态可分析 | 目标；语义 Unspecified |
| 授权多层不一致、代数隐式 | 权限族 Pattern + **X1 组合代数** | **RFC-0001 `accepted`**（Level 2 MUST；[03 §3.2.1](../spec/03-patterns.md)）；Q2C 试金石为 SF 单调 OR |
| 「转单」巨型应用服务 | **document-flow** Pattern | Level 3 候选；案例已写 |
| 事件处理器暗藏流程 | approval/lifecycle + G2/Service | 切分清晰；G2 待 RFC |
| 多团队语义边界 | （应对：多 BIR / overlay / 映射） | **基本未做**（G6 弱开端） |

---

## 5. Bounded Context ↔ BIR

| DDD | 可能落点 | 能否替代 |
|-----|---------|---------|
| 一个 Bounded Context | 一份独立 BIR + 独立编译产物 | 可近似 |
| Shared Kernel | 共享 Pattern / 行业库 | 部分 |
| Anti-corruption Layer | Declared Service + 投影降级 | 部分（集成契约，非语义映射） |
| Context Map | 无一等公民 | 不能 |
| Conformist 等关系 | 组织/API 流程 | 不替代 |

**判断：** 战术复用（Pattern）已设计；战略切分（Context）几乎未进规范。Quote-to-Cash 证明的是「一个 Context 内高密度业务可编译」，不是「多 Context 联邦已被取代」。

勿急于发明「Bounded Context Pattern」；更贴合学派气质的是多 BIR、overlay（G6）、跨模型显式映射与 Service 契约，并明确是否允许同名异义。

---

## 6. Aggregate ↔ Pattern / 事务

DDD Aggregate 的一致性边界，在本项目中拆为：

| Aggregate 侧面 | 落点 | Quote-to-Cash 例 |
|---------------|------|------------------|
| 结构边界 | 关系属主强度（X2）+ `master-detail` | Quote → QuoteLine |
| 不变量 | Pattern Invariants + Expression | qty>0；合计=Σ行 |
| 生命周期门控 | `lifecycle` × `approval` | 审批中冻结编辑 |
| 事务 / 副作用 | G2 + Capability（sync/async） | 审批后发短信 = async Service |

POEA 组合纪律（展开有序、交互显式、冲突即错、不变量合取）意图把 Aggregate 的「纪律」上移到编译期。

**仍未形式化：** 跨实体事务边界声明、外部只引用 Root、并发/乐观锁、领域事件流、通用 saga。语料对 G2 的 sync/async 二分已定论级，规范未裁决。

---

## 7. 权限：X1 组合代数 vs DDD Policy

三大厂三种代数（不定死则 Target 口径漂移）：

| 样本 | 语义 |
|------|------|
| Odoo OD-32 | 全局 AND，组内 OR |
| Salesforce SF-20 | 底线 + 单调放开（共享只加不减） |
| ServiceNow SN-20 | ACL 间 OR；字段先于表 |

Quote-to-Cash 试金石：`读 = ownership ∨ sharing ∨ org-scope ∨ rbac(总经理)`（SF 单调性偏好）。

DDD Specification/Policy 封装「一个谓词」；本项目要的是「一族谓词 + 固定代数 + 可投影」。X1 已由 [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) **`accepted`**（Level 2 MUST；[03-patterns §3.2.1](../spec/03-patterns.md)）。

相关：G10 实例共享（RecordShare）、field-security 与记录访问正交、权限 Expression 需更窄子集（SF-22）。

---

## 8. document-flow vs Domain Event vs workflow

| 机制 | 问题 | 本项目态度 |
|------|------|-----------|
| Domain Event | 发生了什么、谁反应 | 无独立构造；近 G2 + Service |
| Saga / 长编排 | 跨聚合流程 | 未形式化；自由 workflow 标危险 |
| document-flow | A 派生 B + 溯源 | Level 3 候选 Pattern（DL-03） |

划界建议：

- 同构单据派生 + 溯源 → **document-flow**
- 封闭人审/状态路由 → **approval / lifecycle**（+ WD 式 BPF 中间层）
- 跨系统副作用 / 最终一致 → **G2 + Declared Service**
- 自由图含循环 → **workflow 危险区**（语料反面样本）

document-flow 不是「编译出来的领域事件」：扇出封闭、偏同步派生、BIR 上可静态分析。

---

## 9. 两套「一致性」谁强（现状）

| 类型 | DDD | 本项目 | 现状谁更强 |
|------|-----|--------|-----------|
| 语言一致性 | 约定 | BIR + 禁 Target 词 | 本项目（机制） |
| 多层实现一致性 | 弱 | 投影 + 确定性编译 | 本项目（设计目标） |
| 写路径事务一致性 | Aggregate | G2 未落地 | DDD（实践成熟） |
| 跨子域语义边界 | Context Map | 单 App 为主 | DDD |
| 模式复用 | 文档/经验 | 可执行 Pattern | 本项目（方向） |

---

## 10. 建议裁决顺序（对齐 appendix-b）

若目标是接住 DDD 痛点而非复述术语：

1. ~~**X1** 权限组合代数~~ — **Closed**（RFC-0001 `accepted`）
2. ~~**X2** 关系属主强度~~ — **Closed**（RFC-0005 `accepted`）
3. **G2** 动作 sync/async 事务语义（P0）— 当前开放首项
4. **document-flow / G8**（Level 3）
5. **多 BIR / Context**（G6）— 宜晚不宜早

---

## 11. 诚实边界（本项目不宣称已解决）

- Bounded Context 战略设计与组织协作方法（Event Storming 等）
- 复杂算法 / 探索期业务 / 体验密集型产品（BOSE §6）
- Aggregate 级事务与并发的完整形式化
- 开放订阅的领域事件总线 / Event Sourcing
- Capability Registry **不替代** ACL 的语义翻译与 Context Map（见 §14.5）
- G2 等开放 P0 项颁布前，案例中的 Service 副作用仅为**目标形态**，非 conformance MUST；权限 OR 代数已由 X1 Specified（Level 2 MUST）

---

## 12. Expression 边界如何约束「任意领域服务方法」

两条线是同一道闸门的两侧：**Expression 负责「能进模型的可分析逻辑」；Capability Registry 负责「进不了模型、但必须被模型看见的外部/重逻辑」。**

### 12.1 DDD Domain Service 为何易失控

Evans 的 Domain Service 本意是放不下 Entity/VO 的无状态领域操作。实践中常变成任意方法：可 DB、可 HTTP、可循环。类型系统几乎不区分「纯规则」与「有副作用操作」，导致规则无法可靠投影、影响分析靠 grep、「领域层」沦为应用层别名。

### 12.2 本项目硬边界（CEL / 公式谱系）

[BM-SPEC §2.3](BM-SPEC.md) 与 [spec/04-expressions.md](../spec/04-expressions.md)：

1. 静态类型，可类型检查；
2. 无循环、无副作用、无 I/O，保证终止；
3. 引用可静态分析——能回答「改字段影响哪些规则」。

商业蓝本：Salesforce 公式（SF-10~15）、Workday Calculated Field（WD-10~13）。从业分工线可作 lint：嵌套过深、要迭代 related list、要单测重逻辑 → 离开 Expression（SF-15 / WD-13）。表达不了不是放宽 Expression 的理由，而是转入受控扩展层的信号。

### 12.3 同一业务的两种切法

以 Quote-to-Cash「信用分 ≥ 60 才能下单」为例：

| | DDD 常见写法 | 本项目目标写法 |
|--|-------------|----------------|
| 阈值本身 | `if (score < 60) throw` 写在 Domain Service | Expression：`credit_score(customer) >= 60` |
| 取分 | 同一 Service 里 HttpClient | Declared Function `credit_score`（`pure: true`，可 `deterministic: false`） |
| 发短信 | 同一 `submit()` 末尾 | Declared Service；`usable_in` 不含 expression |
| 行合计 | Service 或 Aggregate 方法 | Expression / computed；头合计受 master-detail 门控 |

### 12.4 分流闸门

```mermaid
flowchart TD
    L["一段原 Domain Service 逻辑"]
    L --> Q1{"无循环、无 I/O、<br/>可静态终止？"}
    Q1 -->|是| EXPR["Expression<br/>校验/守卫/计算字段/权限谓词"]
    Q1 -->|否| Q2{"只要一个返回值<br/>给规则用？"}
    Q2 -->|是| FN["Declared Function<br/>pure + usable_in: expression"]
    Q2 -->|否| Q3{"有副作用 / 集成？"}
    Q3 -->|是| SVC["Declared Service<br/>禁止进 Expression"]
    Q3 -->|结构化重复| PAT["升 Pattern<br/>勿塞上帝 Service"]
```

| 原 Domain Service 内容 | 允许落点 | 编译器强制 |
|----------------------|---------|-----------|
| 谓词、派生、守卫、阈值路由 | Expression | 禁 Service、禁循环、`EXPR-PURE-001` |
| 外部只读计算（征信分） | Function + Expression 引用 | 须 `pure: true`；投影可能降级 |
| 写库、通知、支付、PDF | Service + ActionRule | `usable_in` 白名单；`CAP-KIND-001` |
| CRUD/审批/主从等重复结构 | Pattern | 防空心化（BM-SPEC §3.6） |

DDD 靠命名约定与 Code Review 维持「领域服务要纯一点」；本项目靠层边界 + 诊断码。代价：许多「漂亮的领域方法」必须变矮；`deterministic: false` 的 Function 进不了 DB CHECK，必须 Projection Degradation。

---

## 13. Capability Registry vs ACL / Port-Adapter

### 13.1 三个概念各自管什么

| 概念 | 出处 | 核心问题 |
|------|------|---------|
| Anti-corruption Layer (ACL) | DDD Strategic | 外部模型污染本 Context 的语言与模型 |
| Port & Adapter (Hexagonal) | Cockburn / 架构 | 领域不依赖基础设施；入站/出站可替换 |
| Capability Registry | 本项目受控扩展层 | 实现黑盒，但契约/清单/用法/环节必须白盒且可编译检查 |

### 13.2 精确对照

| 维度 | ACL | Port-Adapter | Capability Registry |
|------|-----|--------------|---------------------|
| 存在于哪一层 | 领域边缘翻译层（常仍是代码） | 领域 Port + 基础设施 Adapter | **BIR 内声明**；实现在 Target |
| 保护什么 | 本 Context 统一语言与模型形状 | 领域对框架/IO 的依赖方向 | Business Model 可分析性与环节纪律 |
| 外部如何进入 | 翻译成内部类型后再用 | 经 Port 接口类型 | Capability 名 + 类型签名；无框架词法 |
| 是否必须语义翻译 | 是 | 可选 | **不强制**——只强制契约 |
| 副作用位置 | 可在 ACL/应用服务 | 出站 Adapter | **仅 Service**；Function 默认纯 |
| 发现性 | 弱 | 弱（IDE 找实现） | **强**：Catalog list/get/resolve/search |
| 换技术栈 | ACL 常重写 | 换 Adapter | 契约随 BIR；实现按 Target 计费 |
| 失败/重试 | 各写各的 | Adapter 自定 | `errors` / `idempotent` / `async` |
| 与校验路径隔离 | 纪律 | 纪律 | **`usable_in` + kind 编译强制** |

一句话：

- **Port** ≈ 领域要的插座形状  
- **Adapter** ≈ 插上的插头  
- **ACL** ≈ 把外面的制式换成家里的  
- **Capability** ≈ 在业务源码里登记：允许哪些电器、用在哪个房间、功率与故障码——**插头怎么做不写进 BIR**

### 13.3 Quote-to-Cash 映射

| 业务能力 | DDD / Hexagonal | 本项目 |
|---------|-----------------|--------|
| 征信评分 | `CreditBureauPort` + ACL DTO→Score | Function `credit_score`；Expression 引用 |
| 合同短信 | `NotificationPort`；事件后调用 | Service `send_contract_sms`；async / idempotent |
| 发票 PDF | 出站 Port | Service `generate_invoice_pdf` |
| 外部 ERP 主数据异形 | **ACL** 翻译 | Registry **不替代** ACL；多 Context 映射仍缺位 |

### 13.4 比 Port 多出的三件东西

1. **`usable_in`（环节类型系统）** — 校验表达式里不许出现发短信的能力  
2. **Projection Degradation** — 含 Function 的规则不能假装三层都能跑  
3. **防空心化 + 20% 警戒线** — Hexagonal 不阻止上帝 ApplicationService；Registry 计量并推动升 Pattern

### 13.5 比 ACL 少（或未做）的

| ACL 擅长 | Registry 现状 |
|---------|--------------|
| 外部字段/枚举/ID → 内部模型显式映射 | 无一等「映射表」语言 |
| 防外部**业务词**渗入 | BIR 主要防**技术词**；业务词靠建模纪律 |
| Context 间关系（Conformist 等） | 未建模 |

> **Registry ≈ 面向编译器的出站 Port 目录 + 纯度/环节类型系统；  
> Adapter ≈ Target 侧绑定；  
> ACL 的语义翻译职责，大部分仍在 Registry 之外**（或藏在 Adapter 里——理想上应升格为模型可见映射，规范尚未做完）。

勿将 Capability Registry 与 ACL 过度等价。

---

## 14. DDD 方法在四层上的再安置

| 原 DDD 构件 | Kernel / Pattern | Expression | Capability | 仍属代码/组织 |
|------------|------------------|------------|------------|--------------|
| Entity / Value 结构 | ✓ | 派生字段 | — | — |
| Invariant（简单） | Pattern Invariants | ✓ | — | — |
| Domain Service（纯规则） | — | ✓ | — | — |
| Domain Service（外部只读） | — | 调用 Function | Function | Target 实现 |
| Domain Service（副作用） | — | 禁止 | Service + Action | Target 实现 |
| Domain Event Handler | — | `when` 条件 | `do` 调 Service | G2 待 RFC |
| Repository | — | — | — | Renderer/Target（PoEAA） |
| Port | — | — | 契约侧 | — |
| Adapter | — | — | — | Target 绑定 |
| ACL（语义翻译） | 多 BIR/映射（未来） | — | 弱 | 常仍在 Adapter |

```mermaid
flowchart TB
    subgraph keep [留在可分析模型内]
        K[Kernel]
        P[Pattern]
        E[Expression]
    end
    subgraph escape [声明白盒 / 实现黑盒]
        F[Declared Function]
        S[Declared Service]
    end
    subgraph outside [模型外 — 计费与纪律]
        T[Target Adapter]
        H[手写扩展点]
        A[真正的 ACL 翻译]
    end
    E --> F
    S --> T
    F --> T
    A --> T
```

---

## 15. 本节结论与未决

**Expression 对 DDD 的真正约束**不是「公式代替服务」，而是：**否定「领域层任意方法」作为业务知识的合法载体。** 能进 CEL/公式谱系的必须进；不能的必须显式登记，并接受投影降级与模型外扩展统计。

**Capability Registry 对 Hexagonal 的增量**是：`kind` / `pure` / `usable_in` / Catalog / 诊断——把 Port 从 OO 接口升级为编译期能力宇宙。它**不能**单独取代 ACL 的战略防腐。

**仍开放（对齐 appendix-b / Expression 骨架）：**

- Expression 完整语法、聚合门控、权限谓词子集（SF-22）
- Function 的 `deterministic: false` 与缓存/DB 投影细则
- G2 的 sync/async 与能力调用的事务边界
- Adapter 内 ACL 翻译如何升格为模型可见映射

---

## 16. 相关材料

- 思想谱系中的 DDD 条目：[README.md](README.md) §2.1
- 与 DDD 分歧：[BOSE.md](BOSE.md) §1 公理三、§3
- Pattern 组合：[POEA.md](POEA.md) §4
- Expression 边界：[BM-SPEC.md](BM-SPEC.md) §2.3、[spec/04-expressions.md](../spec/04-expressions.md)
- 能力注册表 / 投影降级：[BM-SPEC.md](BM-SPEC.md) §3、[spec/05-actions-and-capabilities.md](../spec/05-actions-and-capabilities.md)
- 语料：SF-10~15、WD-10~13（[corpus/systems/salesforce.md](../corpus/systems/salesforce.md)、[workday.md](../corpus/systems/workday.md)）
- 开放决策 X1/G2/G6/G8/G10：[appendix-b-open-decisions.md](../spec/appendix-b-open-decisions.md)
- 参考案例：[examples/quote-to-cash/README.md](../examples/quote-to-cash/README.md)
