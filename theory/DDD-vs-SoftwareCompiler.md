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
| 变更分类 | 业务/技术混在同一 PR | 业务 / Target / Pattern 三类变更分离 |
| 适用域 | 复杂核心域到 CRUD 均可谈 | 结构化企业信息系统 80% + 逃生舱 20% |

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
| 逃生舱失控 | Capability Registry + 20% 红线 | 设计完整；统计方法待定 |
| 换栈等于重写领域实现 | 双 IR + Renderer 边界 | 命题可证伪；多 Target 未齐 |
| 业务变更不可 diff | BIR diff / 版本化 | 机制叙述有；工具链初级 |
| 影响分析靠人肉 | Expression 静态可分析 | 目标；语义 Unspecified |
| 授权多层不一致、代数隐式 | 权限族 Pattern + **X1 组合代数** | **X1 为 P0，未颁布**；Q2C 试金石选 SF 单调 OR |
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

DDD Specification/Policy 封装「一个谓词」；本项目要的是「一族谓词 + 固定代数 + 可投影」。X1 是产品级语义选择，标为 **P0 / Unspecified**。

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

1. **X1** 权限组合代数（P0）
2. **X2** 关系属主强度（P0）
3. **G2** 动作 sync/async 事务语义（P0）
4. **document-flow / G8**（Level 3）
5. **多 BIR / Context**（G6）— 宜晚不宜早

---

## 11. 诚实边界（本项目不宣称已解决）

- Bounded Context 战略设计与组织协作方法（Event Storming 等）
- 复杂算法 / 探索期业务 / 体验密集型产品（BOSE §6）
- Aggregate 级事务与并发的完整形式化
- 开放订阅的领域事件总线 / Event Sourcing
- X1、G2 等 P0 项颁布前，案例中的权限 OR、Service 副作用仅为**目标形态**，非 conformance MUST

---

## 12. 相关材料

- 思想谱系中的 DDD 条目：[README.md](README.md) §2.1
- 与 DDD 分歧：[BOSE.md](BOSE.md) §1 公理三、§3
- Pattern 组合：[POEA.md](POEA.md) §4
- 能力注册表 / 投影降级：[BM-SPEC.md](BM-SPEC.md) §3
- 开放决策 X1/G2/G6/G8/G10：[appendix-b-open-decisions.md](../spec/appendix-b-open-decisions.md)
- 参考案例：[examples/quote-to-cash/README.md](../examples/quote-to-cash/README.md)
