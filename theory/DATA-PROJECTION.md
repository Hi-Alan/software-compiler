# Data Projection
## 数据投影（信息需求的编译中间态）

> Presentation 回答「如何呈现」。
>
> Data Projection 回答「需要哪些信息」。
>
> 二者都不编写业务真相；都只消费 BIR 已声明的符号。

Data Projection（以下简称 **DP**）是学派在 [BCT](BCT.md) 管线上的**派生中间态**：由 Presentation Spec（及未来受约束的关联 include）声明的**信息需求**，经确定性 Pass 物化为可分析的投影图，再分别 Lower 到 Backend Target IR（资源投影 / Query 形状）与 Frontend Target IR（数据模型 / props）。

DP **不是** Business Model 的一部分，**不是**第三份人写业务源，也**不**替代 BIR 权限真相。它与 Capability IR 同族：编译器内部合同，可序列化供诊断与增量编译，默认不要求产品手写。

会话来源（informative）：[session/presentation + interaction pattern + data projection.md](../session/presentation%20+%20interaction%20pattern%20+%20data%20projection.md)。权威边界以本文与 [PRESENTATION.md](PRESENTATION.md) 为准。

---

## 1. 立论：为何需要独立概念

当前 [Presentation Spec §3](PRESENTATION.md) 已承认：视图**字段消费集**可驱动 Backend 投影（`消费集 ∩ 授权可见集`）。这覆盖**单实体、字段子集**场景。

产品页一旦引入关联信息（客户详情上的联系人、最近订单、合同摘要），问题就不再是「列序 / 强调」，而是：

> **为完成该页工作，需要哪些业务信息、以何种受约束形状出现？**

若把关联展开直接写成「Presentation 生成 API」，会得到不可控的 endpoint 动物园；若禁止 Presentation 触及关联，又逼产品去改 BIR 或 Escape——二者都错。

正确拆分：

| 层 | 回答 | 禁止 |
|----|------|------|
| **BIR** | 有什么实体/关系/规则/权限 | 页面布局、组件名、为某页手写 DTO |
| **Presentation Spec** | 怎么组织与呈现；可**声明**信息需求（引用 BIR 符号） | 框架 API、业务规则、无界图展开 |
| **Data Projection（派生）** | 本编译单元实际需要的数据图与形状 | 成为第二业务源；绕过授权 |
| **Target IR** | Domain / Query 契约与前端数据模型 | 由 PS 直接书写框架 Resource |

一句话：

> **Presentation is a projection of Business Model, not an extension of Business Model.**  
> **Data Projection is the compiler-materialized information requirement of that projection.**

---

## 2. 与 Dual IR 的位置

```text
Business Model
      ↓
Business IR          ←── 业务语义真相（含关系与权限）
      │
      ├── Business Semantics（规则 / 动作 / 授权）
      │
Presentation Spec    ←── 人写：信息架构 + 交互绑定 +（未来）受约束 include
      │
      ↓  Derive Data Projection（确定性 Pass）
Data Projection      ←── 派生：信息需求图（非第三业务源）
      │
      ├──────────────┬──────────────┐
      ↓              ↓              ↓
Backend TIR     Frontend TIR    Diagnostics
（Domain/Query    （数据模型 /      （越权、无界、
  投影形状）        props / fetch）   前后端不一致）
```

**纠偏（相对会话中「DP 进入 Business IR」的说法）：**  
DP **不应**写入 BIR 正文。BIR 保持业务半衰期资产；DP 随 PS / 消费集变化而重算。若把 DP 写进 BIR，呈现迭代会污染业务源，违反 [BOSE](BOSE.md) 半衰期公理与「呈现变更可分离审查」。

与 Capability IR 类比：CapIR 由 Pattern Expand 派生；DP 由 Presentation / 消费集派生。二者都在 Business IR → Target IR 路径上，**不改变 Dual IR 两层哲学**。

---

## 3. 形式（设计意图，v0 未接线）

```
DataProjection ::= {
  id: ProjectionId,              -- 通常由 view id 派生
  root: EntityName,              -- MUST ∈ BIR.Entities
  fields: FieldName*,            -- ⊆ root.fields；再 ∩ 授权可见集
  includes?: Include*
}

Include ::= {
  relation: RelationName,        -- MUST ∈ root 已声明关系
  fields: FieldName+,            -- ⊆ 目标实体字段
  limit?: Nat,                   -- 缺省由 Target 策略；显式优先
  order_by?: OrderSpec*,
  depth?: 1                      -- v0 建议固定 1；禁止隐式递归展开
}
```

**硬约束：**

1. 一切符号 MUST 引用 BIR；引用失效 = 编译错误。
2. **受约束投影，不是嵌入子模型**：Include 拥有的是目标实体的**投影切片**，不拥有完整实体生命周期。
3. **禁止无界图走访**：默认 `depth = 1`；更深 MUST 显式且有上限；环路 MUST 诊断。
4. **授权后置裁剪**：形状 = 声明消费 ∩ BIR 可见集；PS/DP MUST NOT 充当安全边界。
5. **聚合 / 趋势 / 新指标**：若需 BIR 未声明的派生事实，属于**业务或查询能力变更**（或 Declared Function / Escape），不是纯 Presentation 变更——Compiler MUST 分类，不得 silently 当布局 diff。

v0 实现范围仍以「单实体字段消费集」为主（见 PRESENTATION §3、RFC-0010）；`includes` 为下一档开放问题，本文先定责。

---

## 4. Domain API vs Query / View API

不为每个 Presentation 生成一套永久业务 API：

```text
/api/customer-detail
/api/customer-detail-v2
/api/customer-workspace
…
```

会失控。应区分：

| 种类 | 稳定性 | 来源 | 例 |
|------|--------|------|-----|
| **Domain API** | 高；跟实体/关系走 | BIR → Backend TIR 默认资源 | `GET /customers/{id}`、`GET /customers/{id}/contacts` |
| **Query / View 组合** | 随 DP 变；可缓存/可内联 | DP → Backend TIR projection / BFF / 多请求编排 | `customer.detail.default` 对应的组合读取 |

Compiler 选择实现（eager load、多查询、BFF、GraphQL 等）属 Target / Renderer 策略；**DP 只描述需求，不描述 HTTP 词法**。

---

## 5. 呈现变更的细分（Change Classifier）

「改了 Presentation」不等于「只改前端」。Compiler Pass（设计意图）应对 PS diff 分类：

| 变化类 | 例 | 重编译范围 |
|--------|----|------------|
| **Layout** | 纵排改横排、Tabs 重组 | Frontend |
| **Component mapping** | enum → Select 皮肤 | Frontend / Renderer |
| **Interaction** | 换 drawer / 加 filter-linkage | Frontend（+ 偶发 API 编排） |
| **Data Projection** | 同实体多露字段；加 `includes` | Backend + Frontend |
| **Query / Aggregation** | 月趋势、未入库指标 | 常需业务能力或 Escape；不可假装纯呈现 |
| **Business Rule** | 改审批阈值、权限 | BIR（非 PS） |

**错误目标：**「Presentation 改动永远不影响后端。」  
**正确目标：**「Presentation 可自然提出信息需求；Compiler 做依赖分析，只重编译受影响的 Backend / Frontend 切片。」——即 **Dependency-aware Incremental Compilation**（见 [BCT](BCT.md) §2.3 增补）。

这与 [BOSE 推论 3](BOSE.md) 的「呈现变更」不矛盾：呈现变更仍由产品改 PS 发起；其中触发 DP 变化的子集，审计上仍标为呈现发起，但管线影响面包含 Backend 投影。

---

## 6. 与既有理论的关系

| 理论 | 关系 |
|------|------|
| [BOSE](BOSE.md) | 支撑「语义稳定、呈现独立」；呈现 diff 可分离，但允许合法的后端投影连带 |
| [BCT](BCT.md) | DP 为 Lower 前派生态；确定性、词法边界同 BCT |
| [PRESENTATION](PRESENTATION.md) | PS 声明消费 /（未来）include；DP 物化需求；PS 文件不写框架 Resource |
| [INTERACTION](INTERACTION.md) | 跨槽关系改的是交互语义；若效应引入新数据需求，仍经 DP |
| [POEA](POEA.md) | 业务 Pattern 构造 BIR；不负责页面信息图 |
| Capability IR | 同为派生中间态；CapIR←Pattern，DP←Presentation |

---

## 7. 开放问题

1. **PS 词法**：`includes` / `projection` 是进 PS v1，还是仅编译器内部从组合组件参数推导？
2. **DP 是否落盘**：仅内存、还是 `*.projection.json` 供增量与诊断？
3. **与 list/form 多视图**：同一实体多 view → 多 DP；共享 Domain API 如何去重。
4. **聚合查询**：分析仪表是否永久 Escape / 业务投影，还是未来「Query Pattern」分仓。
5. **增量编译粒度**：按 app / entity / view / endpoint 的失效图（需要 provenance，已有 SourceRef 基础）。

---

## 8. 一句话

**Presentation 提出信息需求；Data Projection 把需求变成可分析的数据图；授权裁剪后 Lower 到前后端契约——产品可独立迭代体验，Compiler 负责同步真正受影响的运行结构，而不是假装 UI 与 API 永不耦合。**
