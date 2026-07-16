# SRA 与 Casbin 对照
## Stakeholder-Relational Authorization vs Casbin

> **Status:** Informative reference  
> **Created:** 2026-07-16  
> **Related:** [SRA.md](SRA.md)、[SRA Laravel 实施计划](../docs/superpowers/plans/2026-07-15-sra-laravel-authz.md)、[RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md)

本文固化 **SRA（问题结构 / 域权限模型）** 与 **Casbin（通用策略引擎）** 的对比，供实现选型与规范讨论参考。二者不在同一抽象层：混为一谈会导致「用 Casbin 开箱替代 SRA」或「用 SRA 重造 Casbin」两种浪费。

---

## 1. 一句话结论

| | |
|--|--|
| **Casbin** | 可配置 matcher 的策略求值器；擅长 `Enforce(sub, obj, act)` 与 RBAC/ABAC/ACL 通配策略 |
| **SRA** | 交付型 / 项目制业务里「系统境 × 对象干系人 × 关联传导」的需求标尺与求值代数；一等公民含 **list 集合化** 与 **境级 explain** |
| **关系** | Casbin **可以**作为 SRA 的 L1 `GrantSource`；**不能**单独替代 SRA 计划中的 L2/L3/State/WSB/ScopeCompiler |
| **可解释性** | 观察 **O-EXPLAIN**（§6.0）：业务层 SRA 通常显著优于通配 `p`/`g`；Casbin 易脱离业务上下文——成立于交付内核选型，不否定 Casbin 作 L1/网关 |

---

## 2. 定位差：引擎 vs 问题结构

```mermaid
flowchart LR
  subgraph casbinLayer ["Casbin"]
    M["model.conf matcher"]
    P["p / g policies"]
    E["Enforce"]
  end
  subgraph sraLayer ["SRA"]
    L1["L1 Organizational"]
    L2["L2 Stakeholder"]
    L3["L3 Propagation"]
    X["State / WSB"]
    SC["ScopeCompiler"]
    EX["Explain codes"]
  end
  casbinLayer -.->|"可选: L1 GrantSource"| L1
```

| 维度 | Casbin | SRA（含实施计划增强形态） |
|------|--------|---------------------------|
| 是什么 | 通用策略引擎 | 域权限问题结构 + 求值纪律 |
| 核心 API | `Enforce` / `BatchEnforce` | `check` / `abilities` / `explain` / `scopeVisible` / `scopeAbility` |
| 策略形态 | `p, sub, obj, act` + `g` 继承 + 可选 domain / ABAC | 干系人边、传导规则、推导矩阵、随父、写范围绑定 |
| 组合默认 | matcher 内自由写 `\|\|` / `&&` | **锁定**：`State ∧ WSB ∧ (OR grants)`；grant 侧单调放开（RFC-0001） |
| 列表 | 弱项：偏点查；过滤常靠应用层二次 Enforce | 一等：GrantSource 编译进 SQL |
| 可解释 | 策略行 / 部分追踪扩展 | 有限枚举 reason：`l1` / `l2e_*` / `l2d_*` / `l3p` / `l3c` / `state` / `wsb` |

---

## 3. SRA 三境在 Casbin 中的映射

### 3.1 L1 系统境 — Casbin 最擅长

| SRA | Casbin 常见做法 | 覆盖度 |
|-----|-----------------|--------|
| 全局角色 / 职能 | `g, alice, manager` + `p, manager, order, approve` | 高 |
| 租户 / 部门范围 | RBAC with domains | 高 |
| org-scope | domain 或 ABAC 属性 | 高 |

**启示：** SRA Laravel 计划中 L1 不必绑死 Bouncer；Casbin 作为官方 `GrantSource` 之一完全合理，且跨语言更成熟。

### 3.2 L2 对象境 — 能做、但不一等

| SRA | Casbin 近似 | 覆盖度 |
|-----|-------------|--------|
| L2-E `(project, assistant, user, 张三)` | Resource roles / `g` 带 domain，或自定义 obj 编码 | 中 |
| 多人同岗（基数 N） | 多条 `g` | 中高 |
| L2-E org 主体 + 关系类型 | 需自建边表 + matcher/预计算；默认元组不表达「项目挂了监督部门」 | 中低 |
| L2-D 推导（换人自动生效） | 避免用户级 ACL + ABAC/外挂推导；规则不在引擎内一等 | 低（引擎外补） |

### 3.3 L3 关系境 — 点查可 hack，列表常翻车

| SRA | Casbin 近似 | 覆盖度 |
|-----|-------------|--------|
| L3-P：`Project.doc_admin → Contract.read` | 应用层先查父再 Enforce；或 ABAC 读关联；或物化 p 行 | 点查中 / list 低 |
| L3-C Controlled-by-Parent | 应用层归约到父——无一等 SF-25 语义 | 低 |

### 3.4 横切 State / WSB — 非 Casbin 主场

| SRA | Casbin | 风险 |
|-----|--------|------|
| State：审批中不可改（失败优先于 grant） | 可塞进 matcher | 与授权缠死；难保证「只能收紧」；explain 难标成 `state` |
| WSB：create 时部门 ∈ 授权范围 | 自定义 request / 应用层先校验 | 非标准路径 |

---

## 4. 对照实施计划 R1–R5

详见 [2026-07-15-sra-laravel-authz.md §2.1](../docs/superpowers/plans/2026-07-15-sra-laravel-authz.md)。

| 需求 | Casbin 开箱 | SRA 计划 | 差距本质 |
|------|-------------|----------|----------|
| R1 明细随父 | 无一等 L3-C | `controlled_by_parent` | 声明 vs 惯例 |
| R2 起草部门范围 | 非标准 | WSB | 写路径授权 |
| R3 doc_admin ∨ 本部门 | 两点查 OR 可做 | L3-P ∨ L1 + explain | 解释 + 列表 |
| R4 岗位换人自动生效 | 靠不落用户级 ACL | L2-D 可编译/物化 | 推导一等 |
| R5 多人岗 + 部门边矩阵 | 外挂表 + matcher | L2-E 多态 + L2-D 矩阵 | 域模型完整度 |

**不是「Casbin 图灵能力不够」**（ABAC matcher 几乎都能写），而是：默认 RBAC/ACL **不够**；强行 ABAC 化后 **策略不可治理、list 不可编译、explain 不可枚举**——正是 SRA 设计纪律要防的失控。

---

## 5. 性能

| 路径 | Casbin | SRA 计划 |
|------|--------|----------|
| 单点 `check` | 强（内存策略匹配） | 可控（L1 缓存 + 查边 + 有界 L3） |
| 当前页多按钮 | `BatchEnforce` 有用 | `abilities` 应批量/缓存 |
| 「我能看哪些行」 | **最大短板**：盲扫 BatchEnforce 或放弃 Casbin 自写 SQL → 真相分裂 | `scopeVisible` / listable `scopeAbility` 编译 EXISTS |
| 存储 | 策略库 + adapter | **仅业务关系数据库**；不用图库做在线主存 |

SRA 的难在 **list 集合化 + Derived/org 边可编译**，不在任意深图遍历——与「上图数据库解决权限」的常见误判相反。

---

## 6. 业务可解释性

### 6.0 观察（对话固化）

> **观察 O-EXPLAIN：** SRA 比 Casbin 在**业务层面**更具可解释性；Casbin 的规则（`p` / `g` / matcher）过于抽象，容易脱离业务上下文（项目岗位、关联传导、因何可见）。

**裁决（精炼表述）：**

- **成立的范围：** 交付型 / 项目制**权限内核**的选型与授权 UI / 审计话术。在此场景下，SRA 把可解释性做成了**模型纪律**（境分离 + 有限 reason code + 配置贴干系人/传导）；Casbin 默认模型优化的是通用 `Enforce`，以通配策略为一等真相时，**容易**脱离业务上下文。
- **不成立的范围：** 「Casbin 永远不能贴业务」或「全局策略引擎不该存在」。Casbin 适合网关 / 多产品共用 Enforce；贴业务通常要外包一层叙事——做完往往长成 SRA 形状。
- **二者关系：** 应**分层组合**（Casbin 可选做 L1 `GrantSource`），而不是互相取代或互相骂倒。

### 6.1 为什么该观察成立

1. **词汇对齐业务**  
   SRA 的路径是「系统角色 / 项目助理 / 文档管理员传导 / 权限随父 / 审批状态拒绝」——管理员与产品能直接对话。  
   Casbin 默认呈现是 `p, alice, data1, read`、`g, alice, admin`、`g, admin, data2_admin`——**先抽象成主客体动作三元组**，业务岗位要二次翻译。

2. **境（context）是一等结构**  
   SRA 强制区分 L1 / L2 / L3，并要求 `explain` 返回有限 reason code。问「他为什么能看本合同」时，答案形状稳定：`l3p`（项目文档管理员）或 `l1`（本部门范围）。  
   Casbin 的「为什么」往往是「命中了哪几条 p/g」——正确，但**不自动等于业务叙事**；要把 g 的 domain、资源角色再映射回「项目干系人」，映射层仍要自建，且常缺失。

3. **抽象层过早会丢掉上下文**  
   Casbin 的设计目标是 **策略与业务解耦**（同一 Enforce 网关吃多种模型）。解耦的代价是：策略作者若只维护通配 `p/g`，就会逐渐写出「谁对什么资源码有什么动作」，而不是「谁在哪个项目上任何职、该职对下属合同有何权」。  
   交付型项目里，授权 UI 与审计话术必须贴业务；通配策略编辑器会把复杂度推给「会写 model.conf 的人」，从而 **脱离业务上下文**——这是治理失败，不只是文档问题。

4. **ABAC 更抽象时更糟**  
   若为了表达 SRA 而在 Casbin matcher 里堆 `r.obj.project.members.contains(r.sub) && …`，可解释性通常 **差于** 朴素 RBAC：条件散落在代码式 matcher 中，比 SRA 的声明式传导表更难给业务讲清楚。

### 6.2 需要收窄的几点（避免过度结论）

1. **不是 Casbin「不能」可解释**  
   可以做政策溯源、自定义 grouping、在 Enforce 外包一层「业务 explain」。那一层做完后，往往 **长成 SRA 形状**——可解释性来自外包层，不是来自 `p` 行本身。

2. **不是 SRA「自动」可解释**  
   若实现把三境又拧回一个巨型 Policy 类、explain 只返回 true/false，可解释性同样为零。SRA 的优势是 **规范要求** explain codes 与配置贴业务（stakeholders / propagation / matrix），纪律要靠实现守住。

3. **抽象并非缺点，错位才是**  
   API 网关、微服务边界、多产品共用一套 Enforce——Casbin 的抽象是优势。  
   项目制 ERP 内核、要回答「因何可见」、要 list 进 SQL——继续以 Casbin 通配策略为一等模型，才会「抽象过度、脱离上下文」。

### 6.3 小结表

| 问题 | 更贴切的答案形态 |
|------|------------------|
| 网关：这个 token 能不能调这个 API？ | Casbin 式 `sub, obj, act` 足够 |
| 业务：他为什么能看项目 A 下的合同 9？ | SRA：`l3p` + `role=doc_admin` + `project=A` |
| 运维：助理换人后权限为何变了？ | SRA：`l2d` + `rule_id`；而非「某条 p 被删了」 |
| 风险：策略与业务两张皮 | Casbin 通配 p/g 为唯一真相时高；SRA 配置为真相、Casbin 仅 L1 时低 |

**因此：** 观察 O-EXPLAIN 作为交付型权限内核的选型判断**成立**；作为「全局策略引擎是否该存在」的判断**不成立**——二者应分层组合。

---

## 7. 推荐组合架构

```text
                    ┌─ StateConstraint / WSB ──┐
Request ──► SRA Authorizer ──┤                      ├── Decision + Explain
                    │  GrantSources OR:         │
                    │   • CasbinGrantSource(L1) │  ← 可选；亦可 Bouncer
                    │   • StakeholderSource(L2) │
                    │   • PropagationSource(L3) │
                    └─ ScopeCompiler → SQL ─────┘
```

**纪律：**

1. L2/L3 边 **不要**双写进 Casbin `p` 行充当主存（除非物化队列）；否则 R4/R5 换人要双写。  
2. List **禁止**对 Casbin 盲扫 BatchEnforce 冒充 `scopeVisible`。  
3. Explain 由 SRA 聚合；Casbin 最多贡献子证据 `path:l1, policy_id=…`。  
4. 不要把 SRA 做成第二个通配 `Enforce` 引擎——差异化在境、list、WSB/State、业务 explain。

---

## 8. 总表：按目标选型

| 目标 | 更合适 |
|------|--------|
| 全局 RBAC / 多租户角色 / 跨语言 Enforce | Casbin（或 Bouncer） |
| 项目干系人 / 部门边 / 换人推导 | SRA L2-E/D |
| 合同←项目传导、明细随父 | SRA L3-P/C |
| 审批冻结、起草部门校验 | SRA State/WSB |
| 列表 / 导出 / 待办队列 | SRA ScopeCompiler |
| 「他为什么能看到」业务话术 | SRA explain codes |
| 交付型 ERP/项目制权限内核 | **SRA 管线 ± Casbin L1** |

---

## 9. 反模式

| 反模式 | 后果 |
|--------|------|
| 「全部权限进 Casbin，ABAC matcher 读 Eloquent 关联」 | 点查能过；list/explain/治理失败 |
| 「SRA 再实现一套通用 p/g 编辑器」 | 丢掉业务可解释性，重复造 Casbin |
| 「用图数据库替代 ScopeCompiler」 | 成本错位；SRA 传导有界 |
| 「explain 只返回 allow 布尔」 | 空有 SRA 之名 |

---

## 10. 与仓库其他文档的关系

| 文档 | 关系 |
|------|------|
| [theory/SRA.md](SRA.md) | SRA 命名与三境定义；本文是引擎对照 |
| [SRA Laravel 计划](../docs/superpowers/plans/2026-07-15-sra-laravel-authz.md) | 实施分阶段；L1 adapter 可指向 Casbin |
| [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) | grant 侧单调 OR；两引擎都必须服从 |
| [golden cases](../docs/superpowers/fixtures/sra-laravel-authz-cases.md) | 业务路径级断言；应用例区分「仅 L1」vs「全 SRA」 |
