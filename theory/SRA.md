# SRA：干系人关系型授权
## Stakeholder-Relational Authorization

> **Status:** Informative reference（观察命名，非正式规范）  
> **来源样例：** `realsee-salse-order-workspace`（Laravel + Bouncer + PolicyBase）  
> **相关：** [RFC-0001 权限组合代数](../docs/rfcs/RFC-0001-permission-composition-algebra.md)、[POEA 权限族](POEA.md)、[corpus/inventory G10](../corpus/inventory.md)

本文把一类在交付型 / 项目制企业系统中反复出现、但常被「经典 RBAC / 单 Owner」说不清楚的权限思路**命名并固化为参考模型**，供 BM Spec 与 Pattern 设计对照。它描述的是**问题结构与求值代数**，不是某一框架的 API。

---

## 1. 命名

| | |
|--|--|
| **中文名** | 干系人关系型授权 |
| **英文名** | Stakeholder-Relational Authorization |
| **缩写** | **SRA** |

命名取两义：

1. **Stakeholder（干系人）** —— 用户对**某一业务对象实例**持有具名角色（项目经理、财务、资料员），而非仅有全局职级或单一 Owner；
2. **Relational（关系型）** —— 子对象上的权限可沿**对象图上的关联**从父对象干系人身份**传导**而来。

同义或近邻称呼（勿混为一谈）：ReBAC（关系型访问控制，学术/Zanzibar 路线）、记录级 ACL、项目成员制。SRA 强调的是企业软件里「系统身份 × 对象身份 × 关联传导」这**固定三层叠合**，是 ReBAC 在该域的常见特化形态。

与通用策略引擎的对照见 **[SRA-vs-Casbin.md](SRA-vs-Casbin.md)**（含业务可解释性讨论）。

---

## 2. 三层结构（核心）

```mermaid
flowchart TB
    subgraph L1 ["L1 系统境 Organizational Context"]
        R1["全局角色 / 职级 / 职能<br/>总经理 · 销售经理 · 职员<br/>或 distr-manager · tenant-admin"]
        S1["范围角色<br/>本租户 / 本部门 / 仅自己"]
    end
    subgraph L2 ["L2 对象境 Object-Stakeholder Context"]
        R2["本条记录上的具名角色<br/>项目经理 · 财务 · 资料员"]
        M2["成员关系<br/>entity × role_code × subject"]
    end
    subgraph L3 ["L3 关系境 Relational Propagation"]
        P3["沿关联传导<br/>合同.read ← 项目.项目经理"]
    end
    L1 --> Eval["有效权限 = 组合代数"]
    L2 --> Eval
    L3 --> Eval
```

### L1 — 系统境（Organizational Context）

用户**入职/入驻时**获得的、与具体单据无关的身份。

| 形态 | 例子 |
|------|------|
| 组织职级 | 总经理、部门经理、职员 |
| 业务职能 | 采购员、审批人、发货人（样例项目的 `distr-*` / `supr-*`） |
| 数据范围 | 仅自己 / 本部门 / 本租户 / 跨租户 |

回答的问题：**「我在公司里是谁？默认可看多大范围？」**

### L2 — 对象境（Object-Stakeholder Context）

用户对**某一个实体实例**持有的具名角色，可随项目更换。

| 形态 | 例子 |
|------|------|
| 固定槽位 | `manager_id` / `assistant_id`（样例项目的早期实现） |
| 干系人表 | `(project_id, role_code, user_id)` 多对多（样例已建表未接线） |

回答的问题：**「在这个项目上，我是经理还是资料员？」**

同一人可在项目 A 任经理、在项目 B 任资料员——**L2 角色随实例变，L1 不变。**

### L3 — 关系境（Relational Propagation）

子实体（合同、订单、收款）上的权限，不单独派人，而由**用户在父实体上的 L2 角色**经声明的传导规则得到。

```
允许(用户 u, 读, 合同 c)
  ⇐  存在项目 p = c.project
      ∧  u 在 p 上具有角色 ρ
      ∧  传导规则声明：ρ 对 Contract 授予 read
```

回答的问题：**「我没被写成合同负责人，但作为项目经理，能不能看本合同？」**

---

## 3. 求值草图

令：

- \(G_{sys}(u, op, r)\)：L1 全局能力 + 范围是否覆盖记录 \(r\)
- \(G_{obj}(u, op, r)\)：\(u\) 在 \(r\) 上的 L2 角色是否授予 \(op\)
- \(G_{rel}(u, op, r)\)：是否存在关联路径使父记录上的 L2 角色按规则授予 \(op\)

在与 [RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) 相容的**单调放开**假设下：

\[
\mathrm{allowed}(u, op, r) \iff G_{sys} \lor G_{obj} \lor G_{rel}
\]

另需与**状态机门禁**、**字段级安全**正交（样例项目中 Policy 状态机与 field 能力分开检查）——它们不是 SRA 三层之一，而是横切约束。

**列表查询**不得对每行现场走图；必须有等价的集合级表达（`EXISTS` / 物化可见集 / 共享表），否则 SRA 在交互上成立、在规模上失败。

---

## 4. 样例项目中的映射（证据，非规范）

来源：`realsee-salse-order-workspace`（PolicyBase + Bouncer）。

| SRA 层 | 样例中的实现 | 完整度 |
|--------|-------------|--------|
| L1 | Bouncer 全局角色 + `access-*` 范围 | 高（职能向，非行政职级树） |
| L2 | `dataRoles()`：固定用户字段 → `{model}--{role}` | 中（固定槽位；`c_project_stakeholder` 未接线） |
| L3 | `relatedDataRoles()` 设计 + 授权 UI「上级干系人」 | 低（多接到 Customer→订单；实例检查有缺口） |

样例的代表性不在「已经完美实现」，而在：**产品与表结构已经按 SRA 思考，引擎只实现了子集**——这类「意图超前于实现」在定制交付系统中非常常见。

---

## 5. 其他已知手段能否覆盖？

**短答：能覆盖，但不是「经典手段开箱即覆盖」；缺的是模型层，不是图灵能力。**

| 手段 | 能否表达 SRA | 代价 / 缺口 |
|------|-------------|------------|
| **经典 RBAC**（全局角色 × 权限） | **不能单独覆盖** | 无实例角色、无关联传导；强行用「每项目一个角色」会角色爆炸 |
| **单 Owner / 部门范围**（ownership + org-scope） | **不能单独覆盖** | 盖不住「同项目多具名岗位」与「子单据继承」；[RFC-0001](../docs/rfcs/RFC-0001-permission-composition-algebra.md) 的 OR 代数是必要非充分 |
| **ACL / 共享表**（逐条授权） | 能模拟 L2/L3 | 授权次数爆炸；传导要靠批写共享行；难审计「因何可见」 |
| **ABAC**（属性策略） | 能 | 策略写成「若 user 在 project.members 且 role=经理」即 SRA；难处在**策略治理与列表编译**，不是表达力 |
| **ReBAC / Zanzibar 类** | **原生覆盖** | L2=relation tuple，L3=userset 重写；工程上要关系存储、check/list API、缓存；中小项目成本高 |
| **Salesforce** OWD + 角色层级 + Sharing + Teams/Account Team | **高度同构** | L1≈Profile/角色层级，L2≈Team/Manual share，L3≈Master-Detail / 隐式父共享；平台已付费消化复杂度 |
| **Odoo ir.rule** | 部分 | record rule 可写 `user in record.member_ids`；关联传导靠 domain 手写，缺一等「岗位字典」 |
| **样例式 Policy + dataRoles** | 特化实现 | 表达力够用到中等复杂度；扩展靠改代码；L3 易出现「配置了不生效」 |

### 5.1 容易误判的两点

1. **「只有我们这种写法才撑得住」** —— 不成立。Google Zanzibar、Salesforce、以及认真做的 ABAC/ReBAC 都能表达同等或更强的图关系权限。  
2. **「RBAC/Owner 稍加扩展就够」** —— 对项目制交付场景通常不成立。缺 L2 具名岗位与 L3 传导时，业务只能靠「把人加进每个子单据」或「全部开成部门可见」，前者运维崩、后者泄密。

### 5.2 真正难的是什么

不是「有没有一种权限理论盖得住」，而是同时满足：

| 要求 | 为何难 |
|------|--------|
| **可配置的岗位字典** | 财务/资料员随客户变，不能写死三个 FK——属 [BM-SPEC §1.5](BM-SPEC.md)「企业个性化」；BIR 只定角色码词汇与策略包络 |
| **可声明的传导规则** | 合同读 ≠ 合同改；传导必须显式、可审计 |
| **列表级性能** | check(u,r) 易做；list(u) 必须集合化 |
| **与状态机正交** | 「经理可编」但「审批中冻结」 |
| **可理解的授权 UI** | 三层叠合后，管理员要能回答「他为什么能看到」 |

SRA 的价值是把需求**说清楚**，从而避免用错误的简化模型（纯 RBAC / 纯 Owner）硬扛，也避免无代数地堆 Policy 分支。

---

## 6. 与学派权限族的关系（对照，非入库）

| POEA / RFC 概念 | 与 SRA 的关系 |
|-----------------|---------------|
| `rbac` | 主要覆盖 **L1** |
| `ownership` | L2 的**退化特例**（唯一角色 = owner） |
| `assignment` | 同质派单/认领；**`multiplicity`** 管同质多人；异质岗位见 **`stakeholder` Pattern**（实现可 L2） |
| `stakeholder` | Pattern Spec **proposal-draft**（Expand Unspecified）；BIR 声明具名岗位（L2-E）及可选 L2-D（`derived` / `org_edge_matrix`）；**SRA L2 为实现蓝本之一** |
| `org-scope` | L1 的范围维，或 L2 的「部门」型主体；写侧 WSB 见 [RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`） |
| `sharing` / G10 | L2/L3 的**扁平授权**特例（无具名岗位，只有 grant） |
| `permission-propagation` | Pattern Spec **proposal-draft**（Expand Unspecified）；**SRA L3-P**；与 master-detail `controlled_by_parent`（L3-C）互斥 |
| `field-security` | 横切，与 SRA 正交；BIR 包络 + 租户 FLS overlay（[BM-SPEC §1.5](BM-SPEC.md) / X7） |
| RFC-0001 单调 OR | **组合代数**（`accepted`）；SRA 三层产出的 grant 都应服从该代数 |
| RFC-0002 | L3-P / L3-C / WSB / L2-D 落点纪律（`accepted`）；**禁止** BIR Pattern 名 `sra` |

建议：SRA 继续作为**观察命名与需求标尺 / Target 求值蓝本**，**不**升格为单一 Pattern；缺口已按正交 Pattern 分解（`stakeholder` + `permission-propagation` 等）。各 Pattern 的 `normative_status` 升格仍建议满足 ≥2 独立完整实现。

---

## 7. 最小充分条件（实现清单）

一个实现若声称「支持 SRA」，至少应具备：

1. **L1** 全局角色（或等价）与记录级检查分离；  
2. **L2** 以 `(entity, role_code, subject)` 或等价物建模，角色码可配置（任命与字典扩展属租户配置面，见 BM-SPEC §1.5）；  
3. **L3** 显式传导规则（源实体角色 → 目标实体操作），禁止仅靠约定；  
4. **单一求值函数**（或可证明等价的 check + list）；  
5. **解释接口**：给定 `(u, op, r)` 能返回命中的是 L1 / L2 / L3 哪条路径；  
6. 列表路径有索引或物化策略说明。

样例项目满足 1、部分 2；3–6 不完整——故称为 **SRA 意图样例**，不是 SRA 参考实现。

---

## 8. 增强形态（子形态 + 横切，非平行新境）

> 实施对照：[SRA Laravel 计划](../docs/superpowers/plans/2026-07-15-sra-laravel-authz.md)、包 `packages/sra-laravel`。  
> **纪律：** 不新增平行的 L4/L5「境」；缺口用 L2/L3 **子形态**与横切约束补齐。

### 8.1 形状

| 符号 | 名称 | 回答的问题 |
|------|------|------------|
| L1 | 系统境 | 我在公司是谁？默认可及多大范围？ |
| L2-E | 显式对象境 | 本实例上哪些 **人/部门** 被写成何岗位或关系？（基数 N，主体 `user`\|`org`） |
| L2-D | 推导对象境 | 谁因职务/部门规则**自动**获得岗位权限？（含 org 边 × L1 角色矩阵） |
| L3-P | 岗位传导 | 父上岗位能否读/写子实体？ |
| L3-C | 权限随父 | 子实体是否根本没有独立授权面？ |
| State | 状态门（横切） | 审批中能否改？（失败优先于一切 grant） |
| WSB | 写范围绑定（横切） | create/update 拟写属性是否落在授权范围？ |

求值（增强后）：

```
effective(u, op, r) ⇔
    State.allows(op, r)
    ∧  WSB.allows(op, r, proposed_attrs?)
    ∧  ( G_sys ∨ G_obj ∨ G_rel ∨ G_par )

G_obj  = L2-E 显式边 ∨ L2-D 推导（含 org 边矩阵）
G_rel  = L3-P 沿父角色传导
G_par  = L3-C 时归约为 parent 上的 effective
```

### 8.2 L2-E / L2-D / org 边

- **L2-E**：边 `(entity, role_code, subject_type, subject_id)`；同一 role 允许多 subject；`subject_type ∈ {user, org}`。
- **L2-D（一般规则）**：由 L1 身份 + 实体谓词推导虚拟岗位（例：部门助理 ∧ 项目类型 → `doc_admin`）；**不**为每人每项目落用户边；换人改 L1 成员即可。
- **L2-D（org 边矩阵）**：项目上挂部门关系边（监督/执行/协调），矩阵 `M(rel_code, l1_role) → abilities`；禁止把「部门全员」展开成海量用户级 L2-E。
- **explain reason codes**：`l2e_user` / `l2e_org` / `l2d` / `l2d_org_edge`。

### 8.3 L3-C 与 L3-P

- **L3-C**：实体声明 `controlled_by_parent`（[`master-detail`](../docs/patterns/master-detail.md) × 权限交互）；check/list/subjects 归约到父；与 L3-P **互斥声明**（明细用 C，可独立授权的子实体用 P）。
- **L3-P**：BIR Pattern [`permission-propagation`](../docs/patterns/permission-propagation.md)；声明式 `Parent.role → Child.ability`；列表须集合化（EXISTS / whereHas）；传导路径可叠加底层 L2-D 解释。
- 纪律：[RFC-0002](../docs/rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`）。

### 8.4 WSB（写范围绑定）

- 仅约束 **create/update** 拟写属性（如 `department_id ∈ 授权部门`）；与读侧 org-scope **同源范围、不同挂点**。
- WSB **只能收紧**，不得冒充记录级 deny 去剥夺他人已有的 read（保持单调 OR）。
- 失败路径 reason：`wsb`；与表单校验可并存，但是授权端点。

### 8.5 反向主体审查（R6）

与正向 `check` / `scope*` 对称：

| API | 含义 |
|-----|------|
| `subjectCategories(op, Model\|record)` | 哪类人（必有；path 对齐 explain） |
| `subjects(op, record)` | 有界用户枚举（SQL UNION；禁止逐用户 check） |
| `subjects(op, Model)` | 须 `subject_listable`；含无界源则硬拒绝 |

---

## 9. 一句话

**SRA = 系统身份 × 对象干系人身份 × 关联传导**（可经 L2-D / L3-C / WSB 增强，仍保持三境）；它在项目制业务中具有代表性。经典 RBAC / 单 Owner **难以单独涵盖**；ReBAC、成熟 ABAC 与若干商业平台**可以涵盖**，但必须付出关系模型、列表性能与治理成本。对 BM Spec 而言，SRA 标出了权限族在 ownership/org-scope/sharing 之上的真实缺口，而不是否定 RFC-0001 的组合代数。
