# SRA Laravel 权限库总体规划

| Field | Value |
|-------|-------|
| **Status** | `in-progress` — Phase 1 完成，待 Phase 2 |
| **Created** | 2026-07-15 |
| **Theory** | [theory/SRA.md](../../../theory/SRA.md) |
| **Algebra** | [RFC-0001](../../rfcs/RFC-0001-permission-composition-algebra.md) |
| **Reference app** | `/Users/Alan/Projects/realsee-salse-order-workspace`（PolicyBase + Bouncer + ModelList） |

> 本文是**实施计划**（总体规划、分步落地），不是 BM Spec 规范性文本。实施时从 Phase 0 开始；未完成前勿声称「完整支持 SRA」。

---

## 1. 已锁定决策

| 决策 | 选择 |
|------|------|
| 运行时 | Laravel Composer 包（对照 realsee 的 PolicyBase + Bouncer + ModelList） |
| 组合代数 | RFC-0001 **单调 OR**：`allowed_grant = ∨ grants`；状态门**只能收紧** |
| 业务优先 | 状态/业务约束在 grant 之前短路；开放扩展点；禁止静默 deny 旁路伪装成授权 |
| List 策略 | **读可见性集合化** + **声明为 listable 的队列 ability**；任意 ability 的全集 list 不作为 v1 承诺 |
| 交付节奏 | **总体规划、分步实现**（非一次做满 ReBAC） |
| 跨语言 | 先冻结可移植 **schema + 求值语义**；首版只实现 PHP；Go/其他语言后续做 adapter 或 conformance runner |
| SRA 增强形态 | **子形态 + 横切**（已确认）：L2-E/L2-D、L3-P/L3-C；State + WSB 横切。**不**新增平行 L4/L5「境」 |
| 存储 | **仅关系数据库**（MySQL/PostgreSQL 等，与业务库同事务）；**不**引入图数据库作为授权主存或在线依赖 |
| 反向主体审查（R6） | **类别 + 用户都要**：`subjectCategories`（类型级必有）+ `subjects`（实例级默认；类型级仅 `subject_listable` 且有界源） |
| R6 类型级用户枚举 | **有界 + 显式声明**：无界 L1（如全租户）只出现在类别描述，禁止盲目全表展开 |

> **已确认（2026-07-16）：** R6 采用对称反查 API（方案 A），与 `scope*` / `listable` 纪律同构。

---

## 2. 问题结构（SRA）

```mermaid
flowchart TB
  subgraph pipeline [Authorize Pipeline]
    State["StateConstraint 业务状态门"]
    Grants["GrantSources OR"]
    L1["L1 Organizational"]
    L2["L2 Stakeholder"]
    L3["L3 Propagation"]
    L1 --> Grants
    L2 --> Grants
    L3 --> Grants
    State -->|"deny short-circuit"| Decision
    Grants -->|"allow if any"| Decision["Decision + Explain"]
  end
```

最终真值（实例级）：

```
effective(u, ability, r) ⇔
    StateConstraint.allows(ability, r)     -- 业务优先；失败则整单拒绝
    ∧  ( G_sys ∨ G_obj ∨ G_rel ∨ … )     -- 单调 OR；可插拔 grant 源
```

与 [SRA §3](../../../theory/SRA.md)、[RFC-0001](../../rfcs/RFC-0001-permission-composition-algebra.md) 对齐。field-security 仍正交：本库首版可不实现字段 ACL，但 API 不得与记录级耦合。

---

## 2.1 现实需求对照：SRA 能否覆盖？如何增强？

对四类常见交付需求的判定：**三层骨架保留**；缺口用 **L2/L3 子形态 + 横切约束** 补齐，而不是再堆平行的「L4/L5 境」——境太多会让管理员无法回答「他为什么能看到」。

> **已确认（2026-07-15）：** 采用「子形态 + 横切」，不升格独立第四/第五境。

| # | 需求 | 现 SRA 能否覆盖 | 增强点 |
|---|------|-----------------|--------|
| R1 | 订单明细无独立权限，权限来自订单 | **部分**：L3 传导可模拟「父角色→子 ability」，但语义是「继承岗位权限」，不是「子实体无授权面」 | **L3-C Controlled-by-Parent**：子实体不跑独立 grant；一切 `check/list` 归约到父记录（对齐 SF-25 / master-detail） |
| R2 | 可起草本部门合同，保存时部门字段必须 ∈ 用户所在/授权部门 | **不能**：现模型偏 `check(u,op,r)` 对**已有记录**；缺「create/update 时属性取值必须落在授权范围」 | **横切 WSB（Write-Scope Binding）**：允许 `create` 的 grant 附带属性谓词；保存时校验拟写字段 |
| R3 | 能看合同：因是项目「文档管理员」，或因能看本部门全部合同 | **能**：典型 `G_rel ∨ G_sys`（L3 传导 ∨ L1 org-scope），单调 OR | 无需新层；`explain` 必须能区分两条路径 |
| R4 | 授予「某部门助理」为某类型项目的文档管理员；助理换人后新人自动具备 | **不能**：现 L2 是**显式** `(entity, role, subject)`；换人要改每条项目干系人 | **L2-D Derived Stakeholder**：由 L1 身份 + 实体谓词**推导**出虚拟 L2 角色，不落库或只作缓存 |
| R5 | 项目可设多人同岗（多助理）；并可挂多个部门且关系类型不同（监督/执行/协调），部门内不同 L1 角色获不同权限 | **部分**：多人同岗只需 L2-E 基数放开；**部门型干系人 + 按关系分权** 需主体多态 + 推导桥 | **L2-E 多态主体**（user \| org）+ **关系类型 role_code** + **L2-D：org 边 × 部门内 L1 角色 → 用户有效权限** |
| R6 | 哪些人或哪类人（符合什么身份/条件）在某模型上具有某 ability | **不能**：现 API 仅正向（给定用户 → 查记录/能力）；缺反向主体审查 | **对称反查**：`subjectCategories`（类别/谓词）+ `subjects`（有界用户枚举）；`subject_listable` 对齐 `listable` 纪律 |

### 增强后的 SRA 形状（仍是三境 + 横切）

```mermaid
flowchart TB
  subgraph L1 ["L1 Organizational"]
    Rbac["全局角色 / 职能"]
    Scope["范围: 部门 / 租户 / 自己"]
  end
  subgraph L2 ["L2 Object-Stakeholder"]
    L2E["L2-E Explicit 显式干系人"]
    L2D["L2-D Derived 推导干系人"]
  end
  subgraph L3 ["L3 Relational"]
    L3P["L3-P Propagation 岗位传导"]
    L3C["L3-C Controlled-by-Parent 权限随父"]
  end
  subgraph X ["横切 Constraints"]
    State["StateConstraint 业务状态"]
    WSB["WSB 写范围绑定"]
  end
  L1 --> Eval["effective = State ∧ WSB ∧ OR grants"]
  L2E --> Eval
  L2D --> Eval
  L3P --> Eval
  L3C --> Eval
  State --> Eval
  WSB --> Eval
```

| 符号 | 名称 | 回答的问题 | 与经典手段关系 |
|------|------|------------|----------------|
| L1 | 系统境 | 我在公司是谁？默认可及多大范围？ | rbac + org-scope |
| L2-E | 显式对象境 | 在这个项目上，哪些**人/部门**被写成何岗位或关系？ | stakeholder 表；**基数 N**；**主体多态** |
| L2-D | 推导对象境 | 谁**因职务/部门关系规则**自动获得项目岗位权限？ | criteria sharing / computed userset；含 **org 边 → 用户** 桥 |
| L3-P | 岗位传导 | 项目文档管理员能否读下属合同？ | SRA 原文 L3 |
| L3-C | 权限随父 | 明细行是否根本没有独立授权面？ | SF Controlled by Parent × master-detail |
| State | 状态门 | 审批中能否改？ | 已有；业务优先 |
| WSB | 写范围绑定 | 起草时部门字段能否写成外部门？ | 授权型校验；非 field-security 只读隐藏 |

**求值草图（增强后）：**

```
# L2-E 显式边（主体可为 user 或 org/department）
stakeholder_edge = (entity, role_code, subject_type, subject_id)
# 例： (ProjectA, assistant, user, 张三)
# 例： (ProjectA, supervising_dept, org, 部门A)

roles_on(u, entity) =
    ExplicitUserRoles(u, entity)                          -- L2-E subject=user
    ∪ DerivedFromRules(u, entity)                         -- L2-D 一般规则（R4）
    ∪ DerivedViaOrgEdges(u, entity)                       -- L2-D：经部门干系人边（R5）

DerivedViaOrgEdges(u, entity) ⇐
    ∃ edge (entity, rel_code, org, D)
    ∧ u ∈ members(D) 且 u 在 D 上持有 L1 角色 ρ
    ∧ 矩阵 M(rel_code, ρ) 产出项目岗位/ability

G_sys  = L1 范围覆盖 r 且授予 op
G_obj  = roles_on(u, r) 授予 op
G_rel  = 沿 L3-P：父上 roles_on 按传导规则授予 op
G_par  = 若实体声明 L3-C：则归约为 parent 上的 effective(u, op, parent)

effective(u, op, r) ⇔
    State.allows(op, r)
    ∧  WSB.allows(op, r, proposed_attrs?)     -- create/update 时必评；read 常为 true
    ∧  ( G_sys ∨ G_obj ∨ G_rel ∨ G_par )
```

### 案例如何落到增强模型

**R1 — 订单明细**

- 实体 `OrderLine` 声明 `permission: controlled_by_parent → Order`
- `check(u, update, line)` ≡ `check(u, update, line.order)`（再经 Order 的 State/WSB/grants）
- `scopeVisible(u, OrderLine)` ≡ 父 Order 可见集的半连接 / `whereHas('order', visibleScope)`
- **不要**给明细配置独立 L2；避免「明细也派人」的运维爆炸

**R2 — 本部门起草合同**

- L1（或专项 grant）授予 `Contract.create`，并带 WSB：`department_id ∈ user.dept_ids ∪ user.authorized_dept_ids`
- 保存时：`authorize('create', Contract::class, $attrs)` 或 `authorize('update', $contract)` 时 WSB 读拟写属性
- 与「能看本部门合同」的 org-scope **同源范围、不同挂点**（读用 scope 过滤；写用 WSB 约束字段）
- 注意：WSB 失败是授权失败，不是普通 Form Validation 的替代品——两者可同时存在，但库必须有明确端点

**R3 — 文档管理员 ∨ 本部门合同**

- L2-E/L2-D：`doc_admin` on Project
- L3-P：`Project.doc_admin → Contract.read`
- L1：`org-scope` on Contract via `department_id`
- `explain` 返回 `path: propagation|org_scope` 之一（或二者皆命中）

**R4 — 部门助理自动成为某类项目的文档管理员**

- 推导规则（示意）：

```
derive doc_admin on Project p for user u when
  u has L1 role dept_assistant scoped to department D
  ∧ p.department_id = D
  ∧ p.type ∈ { ... }
```

- **不**在每个项目上写死 `subject_id=旧助理`；助理岗位换人 → L1 成员变更 → `Derived` 自动指向新人
- List/check 必须能把 Derived 编译进 SQL（`EXISTS` 匹配规则谓词），或对高频规则物化「虚拟干系人」并在 L1 变更时失效
- `explain`：`path: derived_stakeholder, rule_id: …`

**R5 — 多人同岗 + 部门关系型干系人（事实与应对）**

事实（交付中反复出现）：

1. **多人同岗**：项目 A 可同时设置张三、李四…为「项目助理」——同一 `role_code` 对多个 `subject`（用户）。
2. **部门挂接且分型**：同一项目可挂多个部门，且关系类型不同，例如：
   - 部门 A = 监督部门（`supervising_dept`）
   - 部门 B = 执行部门（`executing_dept`）
   - 部门 C = 协调部门（`coordinating_dept`）
3. **按「关系类型 × 部门内角色」分权**：并非「部门里所有人权限相同」，而是例如：
   - 监督部门的「审计员」→ 项目只读 + 审计 ability
   - 执行部门的「项目经理」→ 项目读写
   - 协调部门的「助理」→ 项目只读 / 评论
   - 换人不改项目配置：人从部门调出/调入或部门内 L1 角色变更后，有效权限自动变

应对（仍在 L2-E + L2-D，不新开境）：

| 事实片 | 建模 | 存储 / 求值 |
|--------|------|-------------|
| 多人助理 | L2-E，`subject_type=user`，**同一 role 多行** | 禁止再用单一 `assistant_id` FK 表达多助理；固定槽位仅作退化特例 |
| 部门分型挂接 | L2-E，`subject_type=org`，`role_code` = 关系类型 | `(project_id, role_code, org, dept_id)`；一项目多部门多类型 |
| 部门内角色不同权 | **不**给部门里每个人写 L2-E 用户行；用 **L2-D 矩阵** | `M(rel_code, l1_role) → project_abilities 或虚拟岗位` |
| 换人自动生效 | 改的是部门成员 / L1 角色，不是项目干系人用户行 | 与 R4 同构；`explain` 指出 `org_edge + l1_role + matrix_id` |

示意配置：

```yaml
# 显式边（项目上配置一次）
stakeholders:
  - { role: assistant, subject_type: user, subject_ids: [张三, 李四] }   # 基数 N
  - { role: supervising_dept, subject_type: org, subject_id: 部门A }
  - { role: executing_dept, subject_type: org, subject_id: 部门B }
  - { role: coordinating_dept, subject_type: org, subject_id: 部门C }

# 推导矩阵（租户/系统级，非每个项目抄一份）
org_edge_matrix:
  - { rel: supervising_dept, l1_role: auditor,   grants: [project.read, project.audit] }
  - { rel: executing_dept,   l1_role: pm,        grants: [project.read, project.update] }
  - { rel: coordinating_dept, l1_role: assistant, grants: [project.read, project.comment] }
```

List 编译要点：

```
可见/授权 ⇐
  用户显式 L2-E
  OR EXISTS (stakeholder org边 JOIN 用户部门成员 JOIN 矩阵)
```

索引建议：干系人表 `(entity_type, entity_id, role_code, subject_type, subject_id)` 唯一；反向 `(subject_type, subject_id, role_code)`；成员表 `(dept_id, user_id)`。

**反模式（避免）：**

- 把「监督部门所有人」展开成成百上千条用户级 L2-E——运维与换人成本爆炸
- 用三个 FK（`supervising_dept_id` 等）且无法扩展第四种关系类型——关系类型应进 `role_code` 字典
- 把部门关系当成 L1 org-scope（「能看本部门所有项目」）——R5 是**项目实例上的部门边**，与「用户默认部门范围」不同；二者可 OR 并存（类 R3），但 `explain` 必须分开

**R6 — 反向主体审查（谁 / 哪类人）**

与 `explain`（给定用户 → 因何）正交；回答「给定 ability + 模型 → 谁具备权限」。

```mermaid
flowchart LR
  forward["check / scopeAbility"] -->|"user to records"| records
  reverse["subjectCategories / subjects"] -->|"ability to subjects"| subjects
  explainApi["explain"] -->|"user x record why"| path
```

- **类别（必有）**：`subjectCategories(op, Model::class)` 返回 `SubjectCategory[]`——L1 角色、L2 role、L2-D 规则 id、org 边矩阵项等；`path` 复用 reason codes
- **用户枚举（有界）**：`subjects(op, $record)` 从有界 grant 源 UNION 用户（L2-E 用户边、org 边 ⋈ 成员、可编译 L2-D）；**禁止**逐用户 `check` 冒充全集
- **类型级 `subjects`**：须 `subjectListableAbilities()` 声明且各参与源可 `compileSubjects`；含无界 L1 → **硬拒绝**（与无 listable 时一致）
- **实例级 `subjects`**：只含有界源命中用户；无界 L1 仅出现在 `subjectCategories`，不进 UNION
- **L3-C**：`subjects(op, child)` 归约到父上同一 ability（与 check 对称）
- **State**：实例级 `subjects` 可排除状态门已拒绝的路径；类型级 `subjectCategories` **仍列出**可能 grant 源（状态随实例变）

案例映射：

| 场景 | subjectCategories | subjects（实例） |
|------|-------------------|------------------|
| R3 合同 read | `l3p: Project.doc_admin`；`l1: org-scope` | doc_admin 用户 ∪ 本部门用户 |
| R4 推导 | `l2d: rule_dept_asst_doc_admin` | 匹配规则的部门助理 |
| R5 org 边 | `l2d_org_edge: supervising×auditor` 等 | 矩阵展开的部门成员 |
| 无界 L1 | `l1: tenant-admin` | 类型级 `subjects` 异常；实例级 subjects 不含该源用户 |

### 设计纪律（避免增强失控）

1. **不新增平行「境」**：L2-D / L3-C / WSB / 多态主体都是既有境或横切的**子形态**；`explain` reason code 保持可数枚举（含 `l2e_user` / `l2e_org` / `l2d_org_edge`）。
2. **Derived 必须可编译或可物化**：与 list 纪律相同；禁止「列表时对每行跑推导闭包」。
3. **L3-C 与 L3-P 互斥声明**：同一实体要么「无独立授权面」，要么「独立实体 + 可被传导」；明细用 C，合同用 P。
4. **WSB 只约束写**：不得用 WSB 冒充记录级 deny 去收紧他人已有的 read（保持单调 OR）。
5. **L2-E 基数与主体**：同一 `(entity, role_code)` 允许多 subject；`subject_type` 至少支持 `user` 与 `org`；org 边对用户的生效必须走 L2-D 矩阵，禁止隐式「部门全员同一权限」。
6. **理论文档**：实施前用独立小节回写 [theory/SRA.md](../../../theory/SRA.md)（L2-D / L3-C / WSB / 多态主体与 org 边），本计划先冻结意图。
7. **R6 与 list 对称**：`subjectCategories` / `subjects` 与 `scopeVisible` / `scopeAbility` 同构；无 `compileSubjects` 且非有界 → 不得静默扫全用户表；`subjectCategories.path` 与 `explain` reason codes 对齐。

---

## 3. 库边界与包形态

**建议落点**（实施阶段再建目录）：

| 路径 | 内容 |
|------|------|
| `docs/superpowers/plans/`（本文） | 实施计划 |
| `docs/superpowers/specs/` | 设计冻结稿（实施前可再细化） |
| `packages/sra-laravel/` | PHP 包；Composer 名暂定 `software-compiler/sra-laravel` |
| `packages/sra-schema/` | 可移植 JSON Schema / YAML（非可执行） |

Schema 宜覆盖：ability 元数据、stakeholder 角色字典、propagation 规则、listable / subject_listable 声明、state constraint DSL、SubjectCategory 形状。

**明确不做（首期）：**

- 不替换业务状态机实现本身
- 不做「任意 ability」通用物化引擎（可留扩展）
- 不强制脱离 Bouncer（L1 以 adapter 接入，接口可替换）
- **不引入图数据库**作为授权主存或在线依赖（仅关系数据库）

---

## 4. 核心 API（使用简单）

```php
// 实例
$authz->check($user, 'update', $order);           // bool / 抛 AuthorizationException
$authz->abilities($user, $order);                 // 当前实例可用 abilities（含状态过滤）
$authz->explain($user, 'update', $order);         // 命中路径（含 l2d/l3c/wsb）

// 创建/更新：带拟写属性，触发 WSB（R2）
$authz->check($user, 'create', Contract::class, $attrs);
$authz->check($user, 'update', $contract, $attrs);

// 集合（性能关键）
$authz->scopeVisible($user, SalesOrder::query()); // 读可见性 → 编译进 SQL
$authz->scopeAbility($user, 'sales_appr', SalesOrder::query());
// 仅当 sales_appr 声明 listable；否则显式异常，禁止静默 N+1

// 反向主体审查（R6）
$authz->subjectCategories('read', Contract::class);   // 类型级：哪类人（必有）
$authz->subjectCategories('read', $contract);         // 实例级：本实例上生效的类别
$authz->subjects('read', $contract);                  // 实例级：有界用户枚举（分页）
$authz->subjects('read', Contract::class);            // 类型级：须 subject_listable；含无界源 → 异常
```

声明式配置（从 Policy 子类迁出或并存）：

- `abilities()` / 元数据
- `stateConstraints(ability → predicates | @fn)` — 开放端点
- `writeScopeBindings(ability → attr predicates)` — WSB（R2）
- `stakeholders()` / `dataRoles()` — L2-E
- `derivedStakeholders(rules)` — L2-D（R4）
- `propagations()` — L3-P
- `controlledByParent(parent)` — L3-C（R1）
- `listableAbilities()` — 允许进入 `scopeAbility` 的集合
- `subjectListableAbilities()` — 允许类型级 `subjects` 的 ability 集合（R6）

`SubjectCategory` 返回形状（草图）：`{ path, role_code?, rule_id?, l1_role?, org_rel?, description }`；`path` 与 explain reason codes 一致。

---

## 5. 开放端点（业务优先）

从参考项目 `PolicyBase::before` + `abilityLogic` 产品化：

| 端点 | 语义 | 实现要点 |
|------|------|----------|
| `StateConstraint` | 实例上 ability 是否被业务状态允许 | 字段谓词 AND + 可选 `Closure`/`@fn`；**失败优先于一切 grant** |
| `WriteScopeBinding` | create/update 拟写属性是否落在授权范围 | 与 grant 同源范围；保存路径必调（R2） |
| `GrantSource` | 可插拔授权源 | `supports`, `check`, `compileScope?`, `describeSubjects`, `compileSubjects?`（R6） |
| `StakeholderResolver` | L2-E 显式 + L2-D 推导 | Derived 规则注册表；可编译 |
| `ParentPermission` | L3-C 归约到父 | master-detail 实体声明 |
| `Decision` / Explain | 审计「因何可见/不可」 | reason：`state` / `wsb` / `l1` / `l2e` / `l2d` / `l3p` / `l3c` |
| `ScopeCompiler` | list 谓词编译 | Visible 必选；Ability 仅 listable；Derived/L3-C 必须有集合化路径 |
| `SubjectLookup` | 反向主体审查（R6） | `subjectCategories` 聚合各源 `describeSubjects`；`subjects` 聚合有界 `compileSubjects` UNION |
| 生命周期钩子 | L1 变更使 Derived 物化失效 | Phase 后期 |

**纪律：**

- `StateConstraint` / `WriteScopeBinding` 不得实现「扩大授权」
- `GrantSource` 不得实现静默全局 deny（revoke 未定，见 RFC-0001 §6.5）
- L3-C 实体禁止再挂独立 L2-E（配置期报错）

---

## 6. List 性能模型（核心）

两类查询成本差一个数量级：

| API | 含义 | 性能 |
|-----|------|------|
| `check(u, ability, record)` | 单实例是否允许 | 可控 |
| `abilities(u, record)` | 单实例上有哪些能力 | 可控 |
| `list(u, ability, Model)` | 哪些实体拥有该 ability | 必须集合化，禁止逐行 check |

```mermaid
flowchart LR
  checkApi["check / abilities"] --> instancePath["实例路径: 缓存 L1 + 查 L2 + 有界 L3"]
  listRead["scopeVisible"] --> sqlOr["SQL: OR of compiled grants"]
  listAbl["scopeAbility listable"] --> sqlAbl["SQL: grant 谓词 AND 可编译的状态谓词"]
  pageUi["页内按钮"] --> abilitiesApi["abilities 当前页"]
```

规则：

1. **`check` / `abilities`**：页内 UI 只走实例路径。
2. **`scopeVisible`**：各 `GrantSource::compileScope` 结果 OR 进查询；对齐现网 `ModelList::applyRoleScope`，但接口化、可测。
3. **`scopeAbility`**：仅 `listable`；可 SQL 化的状态谓词编进 WHERE；`@fn` 默认不进全集。listable ability 须在注册期保证可编译，或明确「SQL 粗筛 + 页内精筛」并在 explain 标记。
4. **禁止**：未声明 listable 时对查询结果逐行 `check` 冒充 list。
5. **后期可选物化**：高频队列 ability 可维护 `(subject, entity_type, entity_id, ability)`；与状态强耦合的 ability 慎用全量物化，优先谓词编译。

**存储边界（已锁定：仅关系数据库）：**

| 方案 | 结论 |
|------|------|
| MySQL/Postgres 干系人表 + EXISTS/IN 编译 | **采用** — 与 Laravel/业务数据同事务；点查与 list 均可索引 |
| 图数据库（Neo4j 等）作在线授权主存 | **不采用** — SRA 传导有界、边类型声明式，关系模型足够；双写/一致性/运维成本高于收益 |
| 图库作旁路分析 | **不做承诺**；若未来有无界关系探索需求，另开议题，不得阻塞主路径 |

图库常被高估的原因：SRA 的难在「list 集合化 + 推导可编译」，不在「任意深图遍历」。无界图漫步反而破坏可解释性与性能预算。

**产品分流（与现网一致并硬化）：**

- 列表/搜索/导出 → `scopeVisible`
- 行内按钮 → 当前页 `abilities`
- 「待我审批」等队列 → 声明 listable 后走 `scopeAbility`

### 6.1 Subject Lookup 性能模型（R6，与 list 对称）

| API | 含义 | 性能 |
|-----|------|------|
| `subjectCategories(op, Model\|record)` | 哪类人具备该 ability | 配置/规则可静态描述；类型级必有 |
| `subjects(op, record)` | 哪些用户（实例） | 有界源 SQL UNION；禁止逐用户 check |
| `subjects(op, Model)` | 哪些用户（类型） | 须 subject_listable；无界源硬拒绝 |

```mermaid
flowchart LR
  catApi["subjectCategories"] --> describe["GrantSource.describeSubjects"]
  subInst["subjects on record"] --> compileSub["compileSubjects UNION"]
  subType["subjects on Model"] --> listableCheck["subject_listable gate"]
  listableCheck --> compileSub
```

规则：

1. **`subjectCategories`**：类型级与实例级均支持；实例级可收窄到本实例生效的类别。
2. **`subjects`（实例）**：L2-E 用户边、org 边 ⋈ 成员、可编译 L2-D、L3-P/C 有界展开；无界 L1 不进 UNION，仅留 categories。
3. **`subjects`（类型）**：与 `scopeAbility` 对称——须 `subjectListableAbilities()`；任一参与源 `Unbounded` → 硬拒绝。
4. **禁止**：未声明 subject_listable 时类型级 `subjects`；无 `compileSubjects` 时静默全表扫用户。
5. **后期可选物化**：Phase 5 可加速实例级 `subjects`；非 v1 主路径。

**产品分流：**

- 授权配置审计 / 「谁能审批」说明 → `subjectCategories`
- 实例详情页「当前有权用户」→ `subjects`（实例）
- 类型级用户名单 → 仅 subject_listable + 有界 ability

---

## 7. 跨语言可能性

| 层 | 可移植？ | 说明 |
|----|----------|------|
| 求值语义 + Decision/Explain/SubjectCategory 形状 | 是 | 规范段落 + golden fixtures（YAML：user×record×ability→allow+path；ability×target→categories/subjects） |
| State / Grant / Propagation schema | 是 | JSON Schema；PHP 与未来 Go conformance 同学份 |
| Eloquent `scope*` / Gate 集成 | 否 | Laravel 专有 |
| SQL 方言编译 | 部分 | 抽象 AST（AND/OR/EXISTS/IN）→ 各语言 emitter |

Phase 0 即产出 schema + 若干 golden（可从 [quote-to-cash permission-matrix](../../../conformance/level-2/quote-to-cash/permission-matrix.yaml) 与 realsee 场景各抽一部分）。

---

## 8. 分阶段实现

### Phase 0 — 内核与契约（地基）

- Composer 包骨架、接口：`Authorizer`, `StateConstraint`, `GrantSource`, `Decision`, `Explain`
- 管线：`State → OR(Grants) → Decision`
- Bouncer（或薄包装）作为 **L1 GrantSource**
- 移植 `abilityLogic` 为默认 `FieldStateConstraint`（含 `@fn` 回调注册）
- `check` / `abilities` / `explain`；PHPUnit 覆盖状态优先与单调 OR
- R6 接口桩：`subjectCategories` / `subjects` + `SubjectCategory`；L1 `describeSubjects`；无界类型级 `subjects` 失败测试
- 冻结 schema 初稿 + 2–3 个 golden

### Phase 1 — L2 固定槽位 + 读可见 list

- `dataRoles` 风格 StakeholderResolver（字段 / JSON 数组）
- `scopeVisible` + ScopeCompiler（actor 字段、`whereHas`）
- 与 Laravel Gate `before` 集成；迁移指南：PolicyBase 继承 → 组合本库
- 可选：在 realsee 选 1 个模型试点（如 PurchaseOrder）

### Phase 2 — 可配置干系人表（含多人同岗 + org 主体）

- `(entity_type, entity_id, role_code, subject_type, subject_id)` 迁移与模型
- **基数 N**：同一 role 多 user（R5 助理）；**主体多态**：`user` | `org`
- 角色/关系类型字典可配置（含 `assistant`、`supervising_dept` 等）
- `explain` 能指出 `l2e_user` / `l2e_org` 与具体 role_code
- 列表编译：用户边 EXISTS；org 边的用户展开留待 Phase 4 矩阵
- 索引：`(entity_type, entity_id, role_code, subject_type, subject_id)` 唯一；`(subject_type, subject_id, role_code)`
- R6：实例级 `subjects` 从干系人表反查；`subjectCategories` 含 `l2e_user` / `l2e_org`

### Phase 3 — L3-P 传导 + L3-C 随父 + listable 队列

- 声明式 L3-P：如 `Project.doc_admin → Contract.read`（覆盖 R3）
- **L3-C**：`OrderLine` 等声明 `controlled_by_parent`；check/list 归约到父（覆盖 R1）
- `check` 有界路径；`scopeVisible` / `scopeAbility` 编译 EXISTS / `whereHas` 父路径
- `listableAbilities` 注册与校验（不可编译则注册期报错）
- 对齐 SRA 最小充分条件，并验收 R1/R3 golden
- R6：`subjectCategories` / 实例级 `subjects` 沿 L3-P/C 归约与传导描述 + 有界展开

### Phase 4 — WSB + L2-D（含 org 边矩阵 R5）

- **WSB**：`create`/`update` 属性谓词；与 L1 授权部门同源（覆盖 R2）
- **L2-D 一般规则**：覆盖 R4
- **L2-D org 边矩阵**：`M(rel_code, l1_role) → grants`；SQL 编译 org 边 ⋈ 部门成员（覆盖 R5）
- `explain` 区分 `l2e_user` / `l2e_org` / `l2d` / `l2d_org_edge` / `wsb`
- R6：`describeSubjects` + `compileSubjects` 覆盖 L2-D / org 矩阵；`subjectListableAbilities` 注册与校验；R6 golden 与 R2–R5 对齐
- 回写 [theory/SRA.md](../../../theory/SRA.md) 增强小节（或 RFC 草案）

### Phase 5 — 硬化与跨语言

- 可选物化队列 / Derived 物化、**R6 subjects 加速**、缓存策略文档
- Go 侧：schema validator 或 golden runner（非完整运行时）
- 文档：授权 UI「他为什么能看到 / 谁能看到」（含 R3 双路径、R4 规则 id、R6 subjectCategories）
- 与 SoftwareCompiler Permission Pass / templates 衔接（informative）
- 若语料与第二实现就绪，再考虑 SRA Pattern RFC 入库（**不阻塞**本库）

---

## 9. 实施清单（跟踪用）

| ID | 内容 | Status |
|----|------|--------|
| phase-0-kernel | Authorizer 管线 + StateConstraint + GrantSource + Bouncer L1 + check/abilities/explain + schema/golden | done |
| phase-1-l2-visible | L2-E dataRoles 槽位 + scopeVisible + Gate 集成 + PolicyBase 迁移指南 | done |
| phase-2-stakeholder-table | 干系人表：基数 N + subject_type user/org；explain l2e_* | pending |
| phase-3-l3 | L3-P 传导 + L3-C 随父 + listable scopeAbility；R1/R3 golden | pending |
| phase-4-wsb-derived | WSB + L2-D（含 org 边矩阵 R5）+ R2/R4/R5 golden；回写 SRA | pending |
| phase-5-crosslang | 物化/缓存文档 + Go golden runner + 编译器/templates 衔接 | pending |
| phase-r6-subjects | R6 反向主体审查：subjectCategories + subjects + subject_listable + GrantSource describe/compileSubjects（分 Phase 0–4 落地） | pending |
| golden-dialogue-cases | 对话案例 golden：[sra-laravel-authz-cases.md](../fixtures/sra-laravel-authz-cases.md) 按 Phase 落地为可执行测试 | pending |

---

## 9.1 对话案例 → 测试用例

本次对话沉淀的案例已整理为 golden，见：

**[docs/superpowers/fixtures/sra-laravel-authz-cases.md](../fixtures/sra-laravel-authz-cases.md)**

| 对话主题 | 用例 ID 前缀 |
|----------|--------------|
| 业务状态优先（审批中不可改） | TC-STATE-* |
| explain 可解释性 | TC-EXPLAIN-01 |
| R1 明细随父 | TC-R1-* |
| R2 本部门起草 / WSB | TC-R2-* |
| R3 文档管理员 ∨ 本部门 | TC-R3-* |
| R4 部门助理推导换人 | TC-R4-* |
| R5 多人助理 + 部门边矩阵 | TC-R5-MULTI-* / TC-R5-ORG-* |
| list 可见性 + listable | TC-LIST-* |
| R6 反向主体审查 | TC-R6-* |
| 仅关系数据库 / 单调纪律 | TC-NEG-* |

验收纪律：对应 Phase 完成前，上表该 Phase 用例必须从 pending 变为可执行且通过。

## 10. 与现有仓库的关系

| 资产 | 关系 |
|------|------|
| [theory/SRA.md](../../../theory/SRA.md) | 需求标尺；实现清单验收 |
| [RFC-0001](../../rfcs/RFC-0001-permission-composition-algebra.md) | OR 代数；本库 grant 必须服从 |
| [examples/quote-to-cash](../../../examples/quote-to-cash) / permission-matrix | L1 四谓词 golden；SRA L2/L3 另补案例 |
| realsee PolicyBase | 行为参考与迁移源；库是抽取+硬化，非再复制上帝类 |
| Go 编译器 Permission Pass | 后期：BIR Pattern → 生成本库声明；本计划不阻塞先做运行时库 |
| [SRA vs Casbin](../../../theory/SRA-vs-Casbin.md) | 引擎对照；L1 可选用 Casbin `GrantSource`，L2/L3/list/explain 仍为本库职责 |

---

## 11. 成功标准

- **功能**：SRA §7 六条在 Phase 3 末可声称支持；Phase 4 末 R1–R6 均有 golden；状态门与 WSB 与 grant 正交且只能收紧
- **简单**：应用侧主要写声明 + 少量 `@fn` / 推导规则 / org 边矩阵；常用路径三行完成 authorize / 列表 scope
- **性能**：`scopeVisible` / `scopeAbility(listable)` / Derived / org 边 / L3-C 均有集合化路径；无 listable 时失败可见而非慢查询
- **可解释**：`explain` 区分 `state` / `wsb` / `l1` / `l2e_user` / `l2e_org` / `l2d` / `l2d_org_edge` / `l3p` / `l3c`；R6 `subjectCategories.path` 与 explain 对齐
- **可审计（R6）**：类型级必能回答「哪类人」；实例级可回答「哪些人」（有界）；无界类型级 `subjects` 失败可见
- **可演进**：GrantSource / StateConstraint / WSB / schema 支持跨语言第二实现

---

## 12. 首期工程产物（Phase 0–1 完成时）

1. `packages/sra-laravel` 可安装包 + README（管线、端点、list 纪律）
2. `packages/sra-schema`（或同包 `schema/`）+ golden fixtures
3. 设计冻结文档（可选细化）：`docs/superpowers/specs/2026-07-15-sra-laravel-authz-design.md`
4. PolicyBase → 新 API 迁移对照表
5. 对话案例 golden 已就位：[sra-laravel-authz-cases.md](../fixtures/sra-laravel-authz-cases.md)；Phase 0 起按映射表逐步可执行化

---

## 13. 何时开始实施

本文状态为 `planned`。开始实施时建议：

1. 将本文件 Status 改为 `in-progress`
2. 从 **Phase 0** 开工，不要跳过 schema/golden
3. 每完成一 Phase，更新 §9 清单状态并补 README 示例
