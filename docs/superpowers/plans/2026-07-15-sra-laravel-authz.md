# SRA Laravel 权限库总体规划

| Field | Value |
|-------|-------|
| **Status** | `planned` — 待择期实施 |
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

## 3. 库边界与包形态

**建议落点**（实施阶段再建目录）：

| 路径 | 内容 |
|------|------|
| `docs/superpowers/plans/`（本文） | 实施计划 |
| `docs/superpowers/specs/` | 设计冻结稿（实施前可再细化） |
| `packages/sra-laravel/` | PHP 包；Composer 名暂定 `software-compiler/sra-laravel` |
| `packages/sra-schema/` | 可移植 JSON Schema / YAML（非可执行） |

Schema 宜覆盖：ability 元数据、stakeholder 角色字典、propagation 规则、listable 声明、state constraint DSL。

**明确不做（首期）：**

- 不替换业务状态机实现本身
- 不做「任意 ability」通用物化引擎（可留扩展）
- 不强制脱离 Bouncer（L1 以 adapter 接入，接口可替换）

---

## 4. 核心 API（使用简单）

```php
// 实例
$authz->check($user, 'update', $order);           // bool / 抛 AuthorizationException
$authz->abilities($user, $order);                 // 当前实例可用 abilities（含状态过滤）
$authz->explain($user, 'update', $order);         // 命中 L1/L2/L3/State 哪条路径

// 集合（性能关键）
$authz->scopeVisible($user, SalesOrder::query()); // 读可见性 → 编译进 SQL
$authz->scopeAbility($user, 'sales_appr', SalesOrder::query());
// 仅当 sales_appr 声明 listable；否则显式异常，禁止静默 N+1
```

声明式配置（从 Policy 子类迁出或并存）：

- `abilities()` / 元数据
- `stateConstraints(ability → predicates | @fn)` — 开放端点
- `stakeholders()` / `dataRoles()` — L2
- `propagations()` — L3（源实体角色 → 目标 ability）
- `listableAbilities()` — 允许进入 `scopeAbility` 的集合

---

## 5. 开放端点（业务优先）

从参考项目 `PolicyBase::before` + `abilityLogic` 产品化：

| 端点 | 语义 | 实现要点 |
|------|------|----------|
| `StateConstraint` | 实例上 ability 是否被业务状态允许 | 字段谓词 AND + 可选 `Closure`/`@fn`；**失败优先于一切 grant** |
| `GrantSource` | 可插拔授权源 | `supports`, `check`, `compileScope?` |
| `Decision` / Explain | 审计「因何可见/不可」 | 每层返回 reason code |
| `ScopeCompiler` | list 谓词编译 | Visible 必选；Ability 仅 listable |
| 生命周期钩子 | 干系人变更时可选刷新物化 | Phase 后期 |

**纪律：**

- `StateConstraint` 不得实现「扩大授权」
- `GrantSource` 不得实现静默全局 deny（revoke 未定，见 RFC-0001 §6.5）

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

**产品分流（与现网一致并硬化）：**

- 列表/搜索/导出 → `scopeVisible`
- 行内按钮 → 当前页 `abilities`
- 「待我审批」等队列 → 声明 listable 后走 `scopeAbility`

---

## 7. 跨语言可能性

| 层 | 可移植？ | 说明 |
|----|----------|------|
| 求值语义 + Decision/Explain 形状 | 是 | 规范段落 + golden fixtures（YAML：user×record×ability→allow+path） |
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
- 冻结 schema 初稿 + 2–3 个 golden

### Phase 1 — L2 固定槽位 + 读可见 list

- `dataRoles` 风格 StakeholderResolver（字段 / JSON 数组）
- `scopeVisible` + ScopeCompiler（actor 字段、`whereHas`）
- 与 Laravel Gate `before` 集成；迁移指南：PolicyBase 继承 → 组合本库
- 可选：在 realsee 选 1 个模型试点（如 PurchaseOrder）

### Phase 2 — 可配置干系人表

- `(entity_type, entity_id, role_code, subject_id)` 迁移与模型
- 角色字典可配置；同一用户跨实例不同角色
- `explain` 能指出具体 `role_code`
- 列表编译改为 EXISTS 干系人表  
  索引建议：`(entity_type, entity_id, subject_id)` / `(subject_id, role_code)`

### Phase 3 — L3 显式传导 + listable 队列

- 声明式 propagation：如 `Project.manager → Contract.read`
- `check` 有界路径求值；`scopeVisible` / `scopeAbility` 编译 EXISTS 父路径
- `listableAbilities` 注册与校验（不可编译则注册期报错）
- 对齐 SRA [最小充分条件 1–6](../../../theory/SRA.md)（§7）

### Phase 4 — 硬化与跨语言

- 可选物化队列、缓存策略文档（L1 abilities 缓存、租户 scope）
- Go 侧：schema validator 或 golden runner（非完整运行时）
- 文档：授权 UI「他为什么能看到」；与 SoftwareCompiler Permission Pass / templates 衔接（informative）
- 若语料与第二实现就绪，再考虑 SRA Pattern RFC 入库（**不阻塞**本库）

---

## 9. 实施清单（跟踪用）

| ID | 内容 | Status |
|----|------|--------|
| phase-0-kernel | Authorizer 管线 + StateConstraint + GrantSource + Bouncer L1 + check/abilities/explain + schema/golden | pending |
| phase-1-l2-visible | L2 dataRoles 槽位 + scopeVisible + Gate 集成 + PolicyBase 迁移指南 | pending |
| phase-2-stakeholder-table | 可配置干系人表 + 角色字典 + EXISTS 列表 + explain role_code | pending |
| phase-3-l3-listable | L3 传导 + listable scopeAbility + SRA §7 验收 | pending |
| phase-4-crosslang | 物化/缓存文档 + Go golden runner + 编译器/templates 衔接 | pending |

---

## 10. 与现有仓库的关系

| 资产 | 关系 |
|------|------|
| [theory/SRA.md](../../../theory/SRA.md) | 需求标尺；实现清单验收 |
| [RFC-0001](../../rfcs/RFC-0001-permission-composition-algebra.md) | OR 代数；本库 grant 必须服从 |
| [examples/quote-to-cash](../../../examples/quote-to-cash) / permission-matrix | L1 四谓词 golden；SRA L2/L3 另补案例 |
| realsee PolicyBase | 行为参考与迁移源；库是抽取+硬化，非再复制上帝类 |
| Go 编译器 Permission Pass | 后期：BIR Pattern → 生成本库声明；本计划不阻塞先做运行时库 |

---

## 11. 成功标准

- **功能**：SRA §7 六条在 Phase 3 末可声称支持；状态门与 grant 正交且业务优先
- **简单**：应用侧主要写声明 + 少量 `@fn`；常用路径三行完成 authorize / 列表 scope
- **性能**：`scopeVisible` / `scopeAbility(listable)` 均有集合化路径与索引建议；无 listable 时失败可见而非慢查询
- **可解释**：`explain` 区分 State / L1 / L2 / L3
- **可演进**：GrantSource / StateConstraint / schema 支持跨语言第二实现

---

## 12. 首期工程产物（Phase 0–1 完成时）

1. `packages/sra-laravel` 可安装包 + README（管线、端点、list 纪律）
2. `packages/sra-schema`（或同包 `schema/`）+ golden fixtures
3. 设计冻结文档（可选细化）：`docs/superpowers/specs/2026-07-15-sra-laravel-authz-design.md`
4. PolicyBase → 新 API 迁移对照表

---

## 13. 何时开始实施

本文状态为 `planned`。开始实施时建议：

1. 将本文件 Status 改为 `in-progress`
2. 从 **Phase 0** 开工，不要跳过 schema/golden
3. 每完成一 Phase，更新 §9 清单状态并补 README 示例
