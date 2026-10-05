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

若把关联展开直接写成「Presentation 生成 API」，会得到不可控的 endpoint 动物园；若禁止 Presentation 触及关联，又逼产品去改 BIR 或转入受控扩展——二者都错。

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
      ├── Domain API（默认资源，跟实体/关系走）
      │
      ├── Integration Contract / Declared Service
      │         ↑ 对外/中间件对接（§5）；非 Presentation 子类
      │
Presentation Spec    ←── 人写：信息架构 + 交互绑定 +（未来）受约束 include
      │
      ↓  Derive Data Projection（确定性 Pass）
Data Projection      ←── 派生：人机界面信息需求图（非第三业务源）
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

## 3. 形式（v0 已接线：单实体字段消费集）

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
5. **聚合 / 趋势 / 新指标**：若需 BIR 未声明的派生事实，属于**业务或查询能力变更**（或 Declared Function / 受控扩展），不是纯 Presentation 变更——Compiler MUST 分类，不得 silently 当布局 diff。

v0 实现范围仍以「单实体字段消费集」为主（见 PRESENTATION §3、RFC-0010）；`includes` 为下一档开放问题，本文先定责。

### 已接线形状（internal/projection）

编译器物化的 DP 中间态（`data.projection.yaml`）分两段：`views`（L1，逐视图）与
`entities`（L2，逐实体聚合）：

```yaml
version: "0.1"
entities:
  - entity: Customer
    list_keys: [name, tier] # L2 读闭集，= 该实体各视图 granted 的并集
    get_keys: [name, tier]  # S1 阶段 ≡ list_keys（无 detail 视图种类）
    auth_trimmed: [ssn]     # 受限集全集（被裁与被运行时过滤的都在内）
    field_authorizations:
      - field: ssn
        readable_by: [finance]
views:
  - id: customer.list.default
    entity: Customer
    kind: list            # list | form
    mode: list            # 读契约：list（读集合行） | get（读/预填单实体）
    fields: [name, tier]  # 消费集（PS 声明，已排序）
    granted: [name, tier] # 授权后保留（消费集 ∩ 授权）
    cropped: []           # 被授权排除（field-security readable_by）
```

- **消费集来源**：list 视图 = `columns[].name`（含 compose 列展开为其 `parts`）；form 视图 = `fields`。
- **授权输入**：field-security Pattern 的 `readable_by` 子集投影为 `capir.field_grants`。声明了 `readable_by` 的字段 = 受限字段；未列入 field-security 的字段 = 全角色可见。
- **裁剪语义**按 D2 的二分判定（见 [ADR-0001 §3](../rfcs/ADR-0001-integrate-sc-mini-foundation.md) D-dp-8）：
  - `readable_by` 与**所有已知角色无交集**（含「无 rbac 角色表、判定为未知」）⇒
    **静态裁剪**：字段从 Backend IR `Resource.Fields`、Frontend IR 的页面列与搜索面
    一并移除（物理表 DDL 仍保留全字段），避免「前端藏列、API 仍回全文」与
    「前端绑一列永远为空」两种假象。
  - `readable_by` 与**某个已知角色有交集** ⇒ **保留**在形状中，由运行时 SRA 的
    `visibleFields` 按主体过滤；授权元数据进 Target IR，编译期发 `PRES-PROJ-008`。
- **L2 聚合**：`list_keys` / `get_keys` 由该实体各视图的 `granted` **并集**派生
  （不是消费集——消费集含被拒字段，而被拒字段不在任何响应里）。S1 阶段二者恒等，
  因为还没有 `detail` 视图种类可区分两个读端点；`mode` 先行记录每个视图所属的读
  契约，使 S3a 的拆分是改聚合方式而非重新推导每个视图是什么。
- **诊断**：`PRES-PROJ-001`（被静态裁剪的字段被 PS 消费集请求）；`PRES-PROJ-002`
  （消费集引用未声明字段 / 强调未声明列）；`PRES-PROJ-008`（字段保留在形状中、
  由运行时按主体过滤，warning）。
- **缺省零影响**：无 `presentation.yaml` 时 DP 不物化、不落盘；但 field-security 的授权裁剪独立于 PS 成立（见 PRESENTATION §3）。

> **`floor` / `ceiling` / `admin` 三个参数当前完全未实现。**
> `patterns/registry/field-security.yaml` 声明了它们（`floor` 是产品姿态硬下限、
> `ceiling` 是授权面上界、`admin` 决定是否叠加运行时 overlay）。
> `internal/pattern/field_security.go:29-31` 把三者**解进** `fieldSecurityItem`，
> 但 `Expand` 从不读它们：`grep -rn "Floor\|Ceiling\|Admin" --include='*.go' internal/ cmd/`
> 在 `Expand` 及其下游**零命中**，三者既不进 `capir.FieldGrant`，也不进任何 IR，
> 更不透传到 target。**声明了它们对产物没有任何影响。**
>
> 当前形态是 **fail-closed 而非静默忽略**（实测）：只声明 `floor`/`ceiling`/`admin`
> 而无 `readable_by`/`writable_by`/其他维度时，`PAT-002` 拒绝该字段
> （`field_security.go:63-68` 的 `hasDimension` 不计这三个参数）——
> 编译器不会假装这三个参数已被满足。
>
> ⚠️ **但 fail-closed 只覆盖「单独声明」。与 `readable_by` 并存时是静默丢弃**（实测）：
> `{field: ssn, readable_by: [finance], floor: [finance], ceiling: [finance], admin: overlay}`
> 编译通过、无任何提示，产物中 `floor`/`ceiling`/`admin` 零命中。
> 这才是真正的缺口所在：**声明一个看起来生效、实际不生效的授权参数**。
>
> 按 [ADR-0001](../rfcs/ADR-0001-integrate-sc-mini-foundation.md) D-dp-10 与 DP 计划 D3 裁决，
> 它们**登记为已知缺口、禁止顺手透传**——透传会让「声明了」与「实现了」无法区分。
> 它们的语义要求运行时主体（product 姿态下的硬下限/上限/管理员 overlay），
> 与运行时过滤是两条路径，须一并解决。**S1 的任何能力都不得被描述为「已接线」
> 到这三个参数。**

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
| **Integration API** | 高；跟对接契约走 | Integration Spec / Declared Service → Backend TIR | Partner webhook、ERP 同步、中间件适配口 |

Compiler 选择实现（eager load、多查询、BFF、GraphQL 等）属 Target / Renderer 策略；**DP 只描述人机界面需求，不描述 HTTP 词法**。对外对接见 §5，不得用「又一个 Presentation」冒充。

---

## 5. 契约投影家族：DP 与系统/中间件对接

与外部系统、中间件对接所需的 API，**结构上**与 Data Projection 同属「从 BIR 派生的契约投影」——都是受约束切片、都 Lower 成可调用合同、都不是业务真相本身。  
但 **MUST NOT** 理解成「Presentation 里的一种特殊 Data Projection」。

```text
BIR（业务真相）
 ├── Domain API                 ← 默认资源（对内稳定）
 ├── Data Projection            ← 由 PS 派生，服务人机界面
 └── Integration Contract       ← 对外/中间件；与 DP 是兄弟，不是子类
       （Declared Service 等）
```

| | Data Projection（本文） | Integration Contract |
|--|-------------------------|----------------------|
| 驱动者 | 产品页要看什么 | 集成方要交换什么 |
| 半衰期 | 常随 UI 改版抖动 | 常需稳定、版本化、契约冻结 |
| 消费者 | 本系统 Frontend | 外部系统、MQ、BFF、Partner |
| 授权模型 | 终端用户权限裁剪 | 服务账号、签名、幂等、重试 |
| 变更审计 | 呈现 diff（可连带 Backend 投影） | 集成 / 业务能力变更 |
| 主要载体 | PS → DP（派生） | Declared Service / 未来 Integration Spec；实现在 Target |

**读模型、查询组合**可与 DP **同构**（都是投影图），但作者应是 Integration / Query 能力规格，**不是** Presentation。  
**写操作、事件、回调、批同步**更接近 [BM-SPEC §3](BM-SPEC.md) 的 **Declared Service**（副作用、幂等、`effects`），不是「页面需要哪些字段」。

**禁止把对接 API 写进 PS/DP 的理由：**

1. 呈现迭代会牵动对外 SLA 与契约版本；
2. 集成工程师被迫编辑 Presentation，角色边界崩塌；
3. 违反 [BOSE](BOSE.md)「语义稳定、呈现独立」——短半衰期呈现与长半衰期集成锁死。

一句话：对接 API 与 DP 是**同一家族的契约投影**，但是 **Presentation 的兄弟**，不是 Presentation 的子类。

---

## 6. 呈现变更的细分（Change Classifier）

「改了 Presentation」不等于「只改前端」。Compiler Pass（设计意图）应对 PS diff 分类：

| 变化类 | 例 | 重编译范围 |
|--------|----|------------|
| **Layout** | 纵排改横排、Tabs 重组 | Frontend |
| **Component mapping** | enum → Select 皮肤 | Frontend / Renderer |
| **Interaction** | 换 drawer / 加 filter-linkage | Frontend（+ 偶发 API 编排） |
| **Data Projection** | 同实体多露字段；加 `includes` | Backend + Frontend |
| **Query / Aggregation** | 月趋势、未入库指标 | 常需业务能力或受控扩展；不可假装纯呈现 |
| **Business Rule** | 改审批阈值、权限 | BIR（非 PS） |
| **Integration** | Partner 字段映射、webhook | Integration Spec / Service（**非** PS） |

**错误目标：**「Presentation 改动永远不影响后端。」  
**正确目标：**「Presentation 可自然提出信息需求；Compiler 做依赖分析，只重编译受影响的 Backend / Frontend 切片。」——即 **Dependency-aware Incremental Compilation**（见 [BCT](BCT.md) §2.3 增补）。

这与 [BOSE 推论 3](BOSE.md) 的「呈现变更」不矛盾：呈现变更仍由产品改 PS 发起；其中触发 DP 变化的子集，审计上仍标为呈现发起，但管线影响面包含 Backend 投影。集成变更另案审计，不得混进呈现 diff。

---

## 7. 与既有理论的关系

| 理论 | 关系 |
|------|------|
| [BOSE](BOSE.md) | 支撑「语义稳定、呈现独立」；呈现 diff 可分离，但允许合法的后端投影连带 |
| [BCT](BCT.md) | DP 为 Lower 前派生态；确定性、词法边界同 BCT |
| [PRESENTATION](PRESENTATION.md) | PS 声明消费 /（未来）include；DP 物化需求；PS 文件不写框架 Resource，也不写对外集成口 |
| [INTERACTION](INTERACTION.md) | 跨槽关系改的是交互语义；若效应引入新数据需求，仍经 DP |
| [POEA](POEA.md) | 业务 Pattern 构造 BIR；不负责页面信息图 |
| [BM-SPEC](BM-SPEC.md) | 外部集成属 Declared Service / Capability Registry；与 DP 分仓（§5） |
| Capability IR | 同为派生中间态；CapIR←Pattern，DP←Presentation |

---

## 8. 开放问题

1. **PS 词法**：`includes` / `projection` 是进 PS v1，还是仅编译器内部从组合组件参数推导？
2. **DP 是否落盘**：已落盘为 `data.projection.yaml`（v0，YAML 而非 JSON，与其余 IR 一致），供诊断与增量复用。
3. **与 list/form 多视图**：同一实体多 view → 多 DP；共享 Domain API 如何去重。
4. **聚合查询**：分析仪表是否永久归入受控扩展 / 业务投影，还是未来「Query Pattern」分仓。
5. **增量编译粒度**：按 app / entity / view / endpoint 的失效图（需要 provenance，已有 SourceRef 基础）。
6. **Integration Spec**：是否需要与 PS 并列的人写规格（只声明对外契约形状），抑或仅靠 Declared Service + Target 绑定即可；与 DP 的共享「投影图」代数如何复用而不合并命名空间。

---

## 9. 一句话

**Presentation 提出人机信息需求；Data Projection 把需求变成可分析的数据图并同步前后端；对外/中间件对接走 Integration Contract（Declared Service 等）——与 DP 同族兄弟、分仓演进，禁止塞进 Presentation。**
