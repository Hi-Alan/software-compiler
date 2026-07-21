# SRA Laravel 使用手册

面向在 Laravel 应用中装配并调用 `SraAuthorizer` 的开发者。理论背景见 [theory/SRA.md](../../../theory/SRA.md) 与 [RFC-0001](../../../docs/rfcs/RFC-0001-permission-composition-algebra.md)；本手册只讲「怎么装、怎么用」。

| 专题 | 文档 |
|------|------|
| 从 PolicyBase 迁移 | [MIGRATION-POLICYBASE.md](MIGRATION-POLICYBASE.md) |
| 授权 UI 文案与 explain | [AUTHZ-UI-EXPLAIN.md](AUTHZ-UI-EXPLAIN.md) |
| 缓存与物化 | [CACHING-AND-MATERIALIZATION.md](CACHING-AND-MATERIALIZATION.md) |
| 与编译器 / templates 衔接 | [COMPILER-BRIDGE.md](COMPILER-BRIDGE.md)（informative） |

---

## 1. 这是什么 / 何时用

`software-compiler/sra-laravel` 是 SRA 的 Laravel 运行时库：

- **State 先拒**：业务状态门不通过则短路 deny，不再看 grant。
- **Grant 单调 OR**：任一 grant 源放行即 allow；源之间不可互相「否决」。
- **WSB 只能收紧**：create/update 的拟写属性范围只能缩小授权，不能扩大。

适合用它替代「继承 PolicyBase 上帝类 + 列表逐行 `Gate::allows`」的模式。从旧 Policy 迁过来见 [MIGRATION-POLICYBASE.md](MIGRATION-POLICYBASE.md)。

本包**独立于**编译器权限 MVP：`scc` 不生成 Policy；运行时由应用代码装配。

**推荐入口：** 用 [§3.3 `AuthzCompiler`](#33-推荐声明式-authzcompiler) 按模型写声明；需要细调或自定义 `GrantSource` 时再手写装配（§3.4）。

---

## 2. 管道心智模型

```
effective(u, ability, r) ⇔
    [若 L3-C 控制] 归约到 parent，再走下方
    StateConstraint.allows(ability, r)     -- 业务门；deny 短路
    ∧  WriteScopeBinding.allows(...)       -- create/update 属性范围
    ∧  ( G_l1 ∨ G_l2e ∨ G_l2d ∨ G_l3p ∨ … )
```

判定入口是 `SraAuthorizer::explain`（`check` 只是读 `Decision::allowed`）：

1. 若资源登记在 `ControlledByParent` → 先归约到父，再递归 explain。
2. 否则依次跑 State → WSB → 对各 `GrantSource` 做 OR，收集全部命中 path。

`explain` 返回的 `paths` 可能有多条（例如同时命中 L3-P 与 L1）；UI 应全部展示，见 [AUTHZ-UI-EXPLAIN.md](AUTHZ-UI-EXPLAIN.md)。

---

## 3. 安装与装配

### 3.1 Composer（path 仓库）

**尚未发布到 Packagist。** 不要依赖公开索引上的 `composer require software-compiler/sra-laravel`。

消费端（例如 monorepo 内 `output/backend`）示例：

```json
{
    "repositories": [
        {
            "type": "path",
            "url": "../../packages/sra-laravel"
        }
    ],
    "require": {
        "software-compiler/sra-laravel": "*"
    }
}
```

若消费端与 `packages/sra-laravel` 为同级 sibling，则 `"url": "../sra-laravel"`。

要求：PHP `^8.2`，Laravel illuminate 组件 `^11|^12`。可选：`silber/bouncer`（经 `BouncerGrantSource` 适配）。

### 3.2 Service Provider

包通过 `composer.json` extra 自动发现 `SraServiceProvider`，一般无需手写注册。

当前行为：

- `mergeConfigFrom` 合并 [`config/sra.php`](../config/sra.php)
- `loadMigrationsFrom` 加载 `sra_stakeholders` 迁移
- **没有** `publishes()`：无需 `vendor:publish`；直接改应用侧 `config/sra.php`（若你自行复制），或在代码里 `new SraAuthorizer(...)`

默认 config：

```php
return [
    'state_constraints' => [],
    'grant_sources' => [],
    'write_scope_bindings' => [],
    'register_gate_before' => false,
];
```

### 3.3 推荐：声明式 AuthzCompiler

按模型填声明，由 `AuthzCompiler` 编译成单一 `SraAuthorizer`（多模型共享，与 Gate `before` 一致）。**不必**先学全部 GrantSource 选型表。

```php
use SoftwareCompiler\SraLaravel\Facade\AuthzCompiler;
use SoftwareCompiler\SraLaravel\Facade\AuthzHooks;
use SoftwareCompiler\SraLaravel\Gate\SraGate;

$hooks = new AuthzHooks(
    managedOrgs: fn ($user) => $user->managed_orgs ?? [],
    userRoles: fn ($user) => $user->roles ?? [],
    // L3-P / L3-C：非 Eloquent 或需缓存时提供父实体加载
    resolveParent: fn (string $class, string $id) => $class::query()->find($id),
    // data_roles admin=overlay 时：从 Bouncer 读岗位模板矩阵（复用授权 UI）
    bouncerRoleAbilities: fn (string $roleName) => \Bouncer::role($roleName)
        ?->getAbilities()->pluck('name')->all() ?? [],
);

$authz = (new AuthzCompiler($hooks))->compile([
    SalesOrder::class => [
        'abilities' => ['read', 'update', 'create'],
        'listable' => ['approve'],
        'state' => [
            'update' => ['status' => ['!=' => 'pending_approval']],
        ],
        'data_roles' => [
            // 代码锁死矩阵（不读 Bouncer）
            'assistant' => [
                'field' => 'assistant_ids',
                'type' => 'array',
                'admin' => 'off',
                'abilities' => ['read'],
            ],
            // 管理员可在 Bouncer UI 配置 SalesOrder--owner 的 abilities
            'owner' => [
                'field' => 'owner_id',
                'type' => 'scalar',
                'admin' => 'overlay',
                'floor' => ['read'],                 // 最小：不可被配置取消
                'recommend' => ['read', 'update'],   // Bouncer 无行时的缺省
                'ceiling' => ['read', 'update'],     // 管理员不可越权勾选
            ],
        ],
        'org_scope' => [
            'abilities' => ['read'],
            'department_column' => 'department_id',
        ],
    ],
]);

app()->instance(\SoftwareCompiler\SraLaravel\Contracts\Authorizer::class, $authz);
SraGate::registerBefore($authz);
```

#### 声明键（日常）

| 键 | 含义 |
|----|------|
| `abilities` | **必填**；`abilities()` 遍历 |
| `listable` / `subject_listable` | 允许 `scopeAbility` / 类型级 `subjects` |
| `state` | 字段状态门（≈ abilityLogic） |
| `data_roles` | 模型字段岗位（≈ dataRoles）；见下节治理 |
| `org_scope` | 部门范围读（本版矩阵仍代码声明，不接 Bouncer） |
| `roles` | L1 系统角色 × 能力（`'sales' => ['read','create']`） |

#### `data_roles` 管理员可配置性（复用 Bouncer UI）

| | 任命（谁是 owner） | 矩阵（owner 有哪些 ability） |
|--|-------------------|------------------------------|
| 存放 | 模型字段 / 干系人表 | **`admin: overlay` → Bouncer 角色** `{ModelShort}--{role}` |
| 谁改 | 业务操作 | 系统管理员（与 L1 同一套 Bouncer UI） |

| `admin` | 行为 |
|---------|------|
| `off`（默认） | **不读** Bouncer；用 `abilities`（或 `floor`） |
| `overlay` | 有效 = `clamp(floor ∪ bouncer, ceiling)`；Bouncer 空则用 `recommend ?? floor` |

- 不要把用户全局挂上 `SalesOrder--owner` 当成 L2 任命（角色会爆炸）。Bouncer 里只配**模板角色的能力**。
- 实施核对可用 `DataRoleTemplateRoles::names($definitions)` 列出应存在的 Bouncer 角色名。
- L1 仍用声明 `roles` 或 `BouncerGrantSource`；与 L2 矩阵分工：前者是「用户是谁」，后者是「岗位模板能干什么」。

#### 声明键（进阶）

| 键 | 含义 |
|----|------|
| `propagate` | L3-P：父岗位 → 子 ability |
| `controlled_by_parent` | L3-C：子无独立授权面 |
| `stakeholders` | 干系人表 `role => abilities` |
| `write_scope` | WSB：`create`/`update` 属性 ∈ `managed_orgs` |
| `state_fns` | ability → `AuthzHooks` 具名 callable |

未知键或缺少 `abilities` 时抛 `InvalidAuthzDefinitionException`（启动期失败，优于静默错权）。

可将每个模型的数组放进 `SomethingAuthz::definition()`，再 `compile([...])`，心智接近「每模型一个 Policy 文件」，但**无继承上帝类**。

### 3.4 手写装配（细调 / 自定义源）

需要自定义 `GrantSource`、或暂时不走 Compiler 时，直接 `new SraAuthorizer(...)`：

```php
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;

$resolver = new DataRoleStakeholderResolver([
    'owner' => ['field' => 'owner_id', 'type' => 'scalar'],
    'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
]);

$authz = new SraAuthorizer(
    stateConstraints: [
        new FieldStateConstraint(rules: [
            'update' => ['status' => ['!=' => 'pending_approval']],
        ]),
    ],
    grantSources: [
        new DataRoleGrantSource($resolver, [
            'owner' => ['read' => true, 'update' => true],
            'assistant' => ['read' => true],
        ]),
        new OrgScopeGrantSource(
            abilities: ['read' => true],
            managedOrgs: fn ($user) => $user->managed_orgs ?? [],
        ),
    ],
    registeredAbilities: ['read', 'update', 'create'],
    listableAbilities: ['approve'],
    subjectListableAbilities: ['read'],
);
```

构造参数一览：

| 参数 | 作用 |
|------|------|
| `stateConstraints` | `StateConstraint[]` |
| `grantSources` | `GrantSource[]`，OR 组合 |
| `writeScopeBindings` | `WriteScopeBinding[]` |
| `registeredAbilities` | `abilities()` 会遍历这些名字 |
| `listableAbilities` | 允许 `scopeAbility` |
| `subjectListableAbilities` | 允许类型级 `subjects(Model::class)` |
| `controlledByParent` | 可选 `ControlledByParent` |

### 3.5 DI + config + AbilityRegistry

`SraServiceProvider` 将 `Authorizer` 绑为 singleton（别名 `sra`），从 config 取三类数组，并从 `AbilityRegistry` 取能力元数据。默认 `config/sra.php` 为空；生产里建议在 `register` 里用 `AuthzCompiler` 的结果 `instance` 覆盖绑定：

```php
$authz = (new AuthzCompiler($hooks))->compile([...]);
$this->app->instance(Authorizer::class, $authz);
```

解析方式：

```php
$authz = app(\SoftwareCompiler\SraLaravel\Contracts\Authorizer::class);
// 或
$authz = app('sra');
```

### 3.6 迁移：`sra_stakeholders`

包自带迁移，`migrate` 后会建表。唯一键：

`(entity_type, entity_id, role_code, subject_type, subject_id)`

| 列 | 含义 |
|----|------|
| `entity_type` / `entity_id` | 资源类型与主键 |
| `role_code` | 岗位码（如 `owner`、`doc_admin`） |
| `subject_type` | `user` 或 `org` |
| `subject_id` | 用户或部门 id |

模型：`SoftwareCompiler\SraLaravel\Models\Stakeholder`。

---

## 4. 核心 API 速查

接口：`SoftwareCompiler\SraLaravel\Contracts\Authorizer`。

| API | 用途 |
|-----|------|
| `check($user, $ability, $resource, ?$attributes)` | 单点布尔判定 |
| `abilities($user, $resource, ?$attributes)` | 当前资源上允许的能力列表（遍历 `registeredAbilities`） |
| `explain(...)` | 返回 `Decision`：`allowed` / `paths` / `denyReason` |
| `scopeVisible($user, $query)` | 列表可见集：各 grant `compileScope` 的 SQL OR |
| `scopeAbility($user, $ability, $query)` | 仅 `listable`；否则抛 `AbilityNotListableException` |
| `subjectCategories($ability, $target)` | R6：哪类人可能有权（配置级描述） |
| `subjects($ability, $target, $page, $perPage)` | R6：有界用户 id 列表；无界源在类型级会硬错误 |

`Decision::toArray()` 便于 API 返回。

典型分流：

```php
// 列表 / 搜索 / 导出
$authz->scopeVisible($user, SalesOrder::query())->paginate();

// 行内按钮（当前页少量记录）
$buttons = $authz->abilities($user, $order);

// 详情「为什么能看」
$decision = $authz->explain($user, 'read', $order);

// 「待我审批」队列（必须先 registerListable）
$authz->scopeAbility($user, 'approve', SalesOrder::query());
```

---

## 5. StateConstraint（业务门）

纪律：**只能收紧，不能用 State 扩大 grant。**

### FieldStateConstraint

```php
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;

new FieldStateConstraint(
    rules: [
        // 字段等值
        'delete' => ['status' => 'draft'],
        // 不等于
        'update' => ['status' => ['!=' => 'pending_approval']],
    ],
    callables: [
        // 复杂谓词：($subject, $resource, $attributes) => bool
        'submit' => fn ($subject, $resource, $attrs) => ($subject->lines_count ?? 0) > 0,
    ],
);
```

- 同一 ability 下多个字段规则 **AND**。
- 未声明的 ability：`supports` 为 false，视为「本约束不管」→ 放行到下一层。
- 传入 `attributes` 时，字段从 attributes 读（便于 create 场景）；否则从 resource 读。

### CompositeStateConstraint

多个约束 AND：

```php
use SoftwareCompiler\SraLaravel\StateConstraints\CompositeStateConstraint;

new CompositeStateConstraint([$constraintA, $constraintB]);
```

State deny 时 `explain` 的 path 为 `state`。

---

## 6. Grant 源配方

每个源：何时用 → 最小装配 → `explain` path。多源并列进 `grantSources`，OR 组合。

### 何时用（选型总览）

| 源 | 层级 | 何时用 | 典型场景 | 不宜用 |
|----|------|--------|----------|--------|
| `RoleGrantSource` | L1 | 权限跟**系统角色**走，与具体记录无关（或仅弱相关） | `sales` 可建单、`tenant-admin` 全局读 | 需要「这条单的负责人」这类实例岗位 |
| `BouncerGrantSource` | L1 | 宿主已用 Silber\Bouncer，想复用其角色矩阵 | 已有 Bouncer ability，包一层进 SRA | 没有 Bouncer；此时直接用 `RoleGrantSource` |
| `OrgScopeGrantSource` | L1 | 「我管的部门里的单都能看」 | 部门经理看本部门订单/项目列表 | 要按单指派个人；要 org 关系边 × 角色矩阵（用 OrgEdge） |
| `ArrayGrantSource` | — | 单测 / 原型，内存写死矩阵 | PHPUnit 模拟 L2 | 生产授权 |
| `DataRoleGrantSource` | L2-E | 岗位写在**模型字段**上（FK 或 JSON 数组） | `owner_id`、`assistant_ids` | 多人同岗要审计表、或主体是部门（用 Stakeholder 表） |
| `StakeholderGrantSource` | L2-E | 岗位是**显式边**：多人同岗、主体 `user`/`org` | `sra_stakeholders`；审核人可增删 | 岗位只是一个 FK 且永远单人（DataRole 更简单） |
| `DerivedStakeholderGrantSource` | L2-D | 「满足规则的人自动有岗」，**不按实体存人** | 「特殊项目类型 → 该部门助理当 doc_admin」 | 需要稳定 list SQL 且未自研 compile/物化（`compileScope` 仍 deferred） |
| `OrgEdgeMatrixGrantSource` | L2-D | 记录挂了**部门关系边**，再按「部门内 L1 角色」放权 | 监督部门的 auditor 可读项目 | 只是「department_id ∈ managed_orgs」（用 OrgScope）；list 同 deferred |
| `PropagationGrantSource` | L3-P | **父上有岗 → 子上获能力**，子仍有独立授权面 | 项目 `doc_admin` → 合同 `read` | 子完全无独立权限面（用 L3-C） |
| `ControlledByParent` | L3-C | 子**无独立授权**，一律跟父 | 订单行 / 明细行 | 子可单独授权或单独传导（用 L3-P + 子上的 grant） |
| `FieldScopeGrantSource` | 工具型 | **单列等值**且要进 listable SQL | 「待我审批」`assignee_id = me` | 复杂岗位/组织逻辑（用上面各 L1/L2） |

选型可记三条：

1. **跟角色走** → L1；**跟这条记录上的人/岗走** → L2-E；**跟规则/部门边推导走** → L2-D。
2. 父子关系：子无独立面 → L3-C；父岗传导到子能力 → L3-P。
3. L2-D 两路目前 **check/explain 可用，默认不进 `scopeVisible`**。

### 6.1 L1 — RoleGrantSource

系统角色 × 能力矩阵。

```php
use SoftwareCompiler\SraLaravel\GrantSources\RoleGrantSource;

new RoleGrantSource(
    roleAbilities: [
        'sales' => ['read' => true, 'create' => true, 'update' => true],
        'tenant-admin' => ['read' => true, 'update' => true, 'delete' => true],
    ],
    userRoles: fn ($user, $resource) => $user->roles ?? [],
    // boundedForTypeLevelSubjects: false 时表示无界角色（如 tenant-admin），
    // 类型级 subjects() 会硬拒绝
    boundedForTypeLevelSubjects: true,
);
```

- path：`l1`（附 `l1_role`）
- `compileScope`：默认无 SQL（依赖 scopePredicate 时由宿主提供）；无界角色勿假装可枚举全集

### 6.2 L1 — BouncerGrantSource

对 Silber\Bouncer 的薄包装：把已实现 `GrantSource` 的 delegate 包一层，explain 标 `via Bouncer`。

```php
use SoftwareCompiler\SraLaravel\GrantSources\BouncerGrantSource;

new BouncerGrantSource($someRoleGrantSource);
```

### 6.3 L1 — OrgScopeGrantSource

资源部门 ∈ 用户管辖组织。

```php
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;

new OrgScopeGrantSource(
    abilities: ['read' => true],
    departmentColumn: 'department_id',
    managedOrgs: fn ($user) => $user->managed_orgs ?? [],
    l1Role: 'org_scope',
    // 可选：org → 用户列表，供实例 subjects
    orgMembers: fn (string $orgId) => Org::members($orgId),
);
```

- path：`l1`
- `compileScope`：可编译为 `WHERE department_id IN (...)`，参与 `scopeVisible`

### 6.4 ArrayGrantSource（测试 / 简单模拟）

内存矩阵，生产少用。

```php
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;
use SoftwareCompiler\SraLaravel\Support\ReasonCode;

new ArrayGrantSource(
    matrix: [
        // resourceKey => ability => userId => allowed
        SalesOrder::class.':42' => ['read' => ['u1' => true]],
    ],
    reasonCode: ReasonCode::L2eUser,
    roleCodes: [SalesOrder::class.':42' => 'assistant'],
);
```

### 6.5 L2-E — DataRole（模型字段槽位）

资源上的 scalar FK 或数组字段表示岗位。

```php
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;

$resolver = new DataRoleStakeholderResolver([
    'owner' => ['field' => 'owner_id', 'type' => 'scalar'],
    'assistant' => ['field' => 'assistant_ids', 'type' => 'array'], // 或 json
]);

new DataRoleGrantSource($resolver, [
    'owner' => ['read' => true, 'update' => true],
    'assistant' => ['read' => true],
]);
```

- path：`l2e_user`
- 数组槽位支持多人同岗（基数 N）
- `compileScope`：可编译进 `scopeVisible`

### 6.6 L2-E — Stakeholder 表

多人同岗、主体可为 `user` 或 `org`。

```php
use SoftwareCompiler\SraLaravel\Stakeholders\TableStakeholderResolver;
use SoftwareCompiler\SraLaravel\GrantSources\StakeholderGrantSource;
use SoftwareCompiler\SraLaravel\Models\Stakeholder;
use SoftwareCompiler\SraLaravel\Support\SubjectType;

$resolver = new TableStakeholderResolver; // 默认表 sra_stakeholders

new StakeholderGrantSource(
    resolver: $resolver,
    roleAbilities: [
        'owner' => ['read' => true, 'update' => true],
        'reviewer' => ['read' => true],
    ],
    roleDictionary: ['owner', 'reviewer'], // 类型级 subjectCategories
);

// 写边示例
Stakeholder::query()->create([
    'entity_type' => SalesOrder::class,
    'entity_id' => (string) $order->id,
    'role_code' => 'owner',
    'subject_type' => SubjectType::User->value, // 'user' | 'org'
    'subject_id' => (string) $user->id,
]);
```

- 用户边：直接参与 check / list SQL（EXISTS）
- org 边：出现在 `subjectCategories` / 元数据；用户展开靠 Phase 4 `OrgEdgeMatrixGrantSource`
- path：用户边 `l2e_user`；类别描述可含 `l2e_org`

### 6.7 L2-D — DerivedStakeholderGrantSource

推导规则：不按实体存人边，换人改部门成员即可。

```php
use SoftwareCompiler\SraLaravel\GrantSources\DerivedStakeholderGrantSource;

new DerivedStakeholderGrantSource(rules: [
    [
        'id' => 'rule_dept_asst_doc_admin',
        'entity' => Project::class,
        'virtual_role' => 'doc_admin',
        'abilities' => ['read' => true],
        'match' => function ($user, $project): bool {
            return $project->type === 'special_type'
                && in_array($user->id, Dept::assistants($project->department_id), true);
        },
        'subjects' => fn ($project) => Dept::assistants($project->department_id),
    ],
]);
```

- path：`l2d`（附 `rule_id`）
- **限制**：`compileScope` 当前恒为 `null`，**不会**进入 `scopeVisible` 的 SQL OR。列表若要覆盖推导结果，需自研 compile 或旁路物化，见 [CACHING-AND-MATERIALIZATION.md](CACHING-AND-MATERIALIZATION.md)。

### 6.8 L2-D — OrgEdgeMatrixGrantSource

组织关系边 × 部门内 L1 角色 → 能力（R5）。

```php
use SoftwareCompiler\SraLaravel\GrantSources\OrgEdgeMatrixGrantSource;

new OrgEdgeMatrixGrantSource(
    matrix: [
        ['rel' => 'supervising_dept', 'l1_role' => 'auditor', 'abilities' => ['project.read', 'project.audit']],
        ['rel' => 'executing_dept', 'l1_role' => 'pm', 'abilities' => ['project.read', 'project.update']],
    ],
    entityClass: Project::class,
    membership: fn (string $dept, string $l1Role): array => /* 部门内该角色用户 id */ [],
    userMemberships: fn ($user): array => [
        // ['dept' => 'dept_A', 'l1_role' => 'auditor'], ...
    ],
);
```

资源上须有 `subject_type=org` 的 stakeholder 边，`role_code` 等于矩阵里的 `rel`，`subject_id` 为部门 id。

- path：`l2d_org_edge`（附 `org_rel`、`l1_role`）
- **限制**：与 Derived 相同，`compileScope` 仍 **deferred**，list SQL 不自动覆盖。

### 6.9 L3-P — PropagationGrantSource

父实体岗位传导到子实体能力。

```php
use SoftwareCompiler\SraLaravel\GrantSources\PropagationGrantSource;

new PropagationGrantSource(
    rules: [
        [
            'from_entity' => Project::class,
            'from_role' => 'doc_admin',
            'to_entity' => Contract::class,
            'ability' => 'read',
            'parent_id_field' => 'project_id',
        ],
    ],
    resolver: new TableStakeholderResolver,
    // 可选：把 Derived 等挂成 ParentRoleProvider，父岗位可来自推导
    parentRoleProviders: [$derivedSource],
);
```

- path：`l3p`；可与 L1 等同时出现在 `paths`（R3 双路径）
- 可编译部分 list 场景；复杂派生依赖宿主

### 6.10 L3-C — ControlledByParent

子实体无独立授权面，全部归约到父。

```php
use SoftwareCompiler\SraLaravel\Parent\ControlledByParent;

$cbp = new ControlledByParent([
    OrderLine::class => [
        'parent' => SalesOrder::class,
        'parent_id_field' => 'order_id',
        // 或 'resolve' => fn ($line) => $line->order,
    ],
]);

$authz = new SraAuthorizer(
    grantSources: [/* 针对父的 grants */],
    controlledByParent: $cbp,
);
```

- `explain` 会先插入 path `l3c`，再附上父决策的 paths
- `scopeVisible` / `scopeAbility`：对子表做父可见集半连接（`whereIn` 子查询）

### 6.11 FieldScopeGrantSource

列等值（如 `assignee_id = user`），适合 listable 队列。

```php
use SoftwareCompiler\SraLaravel\GrantSources\FieldScopeGrantSource;

new FieldScopeGrantSource(
    abilities: ['approve' => true],
    column: 'assignee_id',
    userValue: fn ($user) => (string) $user->id,
);
```

配合：

```php
$authz = new SraAuthorizer(
    grantSources: [$fieldScope],
    listableAbilities: ['approve'],
);
$authz->scopeAbility($user, 'approve', Ticket::query());
```

---

## 7. WriteScopeBinding（WSB）

create/update 时，拟写属性必须落在授权集合内；**只能收紧**。

```php
use SoftwareCompiler\SraLaravel\WriteScope\AttributeWriteScopeBinding;

$wsb = new AttributeWriteScopeBinding(
    abilities: ['create', 'update'],
    resourceTypes: [Contract::class],
    attribute: 'department_id',
    allowedValues: fn ($user) => $user->managed_orgs ?? [],
);

$authz = new SraAuthorizer(
    grantSources: [$l1],
    writeScopeBindings: [$wsb],
);

// create：resource 可为类名，attributes 为拟写入字段
$authz->check($user, 'create', Contract::class, ['department_id' => 'OrgEast']);

// update：带拟改字段
$authz->check($user, 'update', $contract, ['department_id' => 'OrgWest']);
```

- 未传 `attributes`，或 attributes 不含绑定字段 → WSB 不拦截
- deny 时 path / `denyReason` 为 `wsb`

---

## 8. Laravel Gate 集成

```php
use SoftwareCompiler\SraLaravel\Gate\SraGate;

SraGate::registerBefore($authz);

// 或 config
// 'register_gate_before' => true  （boot 时自动注册容器内 Authorizer）
```

语义（重要）：

- `Gate::before` 在 **allow** 时返回 `true`（短路后续 Policy）
- **deny 时返回 `null`**，让后续 Policy / ability 回调继续——不是返回 `false` 一票否决

调用约定：`Gate::allows('update', [$order])` 或 `Gate::allows('update', [$order, $attributes])`；无 user 或无 arguments 时回调返回 `null`。

---

## 9. 列表与性能纪律

| 场景 | 正确做法 | 错误做法 |
|------|----------|----------|
| 列表可见集 | `scopeVisible` | 每行 `check` / `Gate::allows` |
| 行内按钮 | 当前页 `abilities` | 全表预计算 |
| 待办队列 | `listable` + `scopeAbility` | 未声明 listable 却扫表 |
| L2-D 列表 | 自研 compile / 物化 | 假设 Derived/OrgEdge 已进 SQL |

例外与缓存边界见 [CACHING-AND-MATERIALIZATION.md](CACHING-AND-MATERIALIZATION.md)。

`scopeAbility` 未声明 listable → `AbilityNotListableException`。  
类型级 `subjects` 未声明 subject_listable → `AbilityNotSubjectListableException`。  
类型级含无界 L1 → `UnboundedSubjectLookupException`。

---

## 10. 可解释性与 UI

最短对照：

| API | UI 问题 |
|-----|---------|
| `explain` | 他为什么能看到 / 为什么被拒 |
| `subjectCategories` | 哪类人可能有权（配置审计） |
| `subjects`（实例） | 当前记录有权用户（有界 UNION） |

常见 path：`state` / `wsb` / `l1` / `l2e_user` / `l2e_org` / `l2d` / `l2d_org_edge` / `l3p` / `l3c`。

产品文案与交互稿见 [AUTHZ-UI-EXPLAIN.md](AUTHZ-UI-EXPLAIN.md)，此处不重复。

```php
$decision = $authz->explain($user, 'read', $order);
if ($decision->allowed) {
    foreach ($decision->paths as $path) {
        // $path->path->value, roleCode, ruleId, l1Role, orgRel, ...
    }
}
```

---

## 11. 端到端最小示例

虚构销售订单：状态门 + 数据岗位 + 组织范围 + Gate + 列表。

```php
<?php

use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Gate\SraGate;
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;

// —— 装配（可放进 AppServiceProvider）——

$resolver = new DataRoleStakeholderResolver([
    'owner' => ['field' => 'owner_id', 'type' => 'scalar'],
    'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
]);

$authz = new SraAuthorizer(
    stateConstraints: [
        new FieldStateConstraint(rules: [
            'update' => ['status' => ['!=' => 'pending_approval']],
        ]),
    ],
    grantSources: [
        new DataRoleGrantSource($resolver, [
            'owner' => ['read' => true, 'update' => true],
            'assistant' => ['read' => true],
        ]),
        new OrgScopeGrantSource(
            abilities: ['read' => true],
            departmentColumn: 'department_id',
            managedOrgs: fn ($user) => $user->managed_orgs ?? [],
        ),
    ],
    registeredAbilities: ['read', 'update'],
);

SraGate::registerBefore($authz);

// —— 单点 ——

$authz->check($user, 'update', $order);
$authz->explain($user, 'read', $order)->toArray();

// —— 列表（SQL OR，勿逐行 check）——

$orders = $authz->scopeVisible($user, SalesOrder::query())
    ->latest()
    ->paginate(20);

// —— 行内按钮 ——

foreach ($orders as $row) {
    $can = $authz->abilities($user, $row); // ['read'] 或 ['read','update']
}
```

字段名按你的模型改即可。需要干系人表、传导、WSB 时，把对应源追加进 `grantSources` / `writeScopeBindings` / `controlledByParent`。

---

## 12. 已知限制 / FAQ

**未上 Packagist？**  
是。用 path / 私有源安装。

**`scopeVisible` 会不会包含 Derived / OrgEdge？**  
不会自动包含。两者 `compileScope` 仍返回 `null`（list SQL deferred）。实例 `check` / `explain` / 有界 `subjects` 已可用。

**类型级 `subjects(Contract::class)` 报错？**  
能力需登记 `subject_listable`；且所有参与源必须有界。tenant-admin 这类无界 L1 只能出现在 `subjectCategories`，不能假装枚举全部用户。

**和 SoftwareCompiler 编译器什么关系？**  
本库可独立使用。未来 Permission Pass → 声明资产 → 运行时装配的映射见 [COMPILER-BRIDGE.md](COMPILER-BRIDGE.md)；当前应用代码自行装配。

**State / WSB 能不能「特批」扩大权限？**  
不能。纪律是只能收紧；扩大授权只能加 grant 源。

**Gate deny 后 Policy 还会跑吗？**  
会。`SraGate` 仅在 allow 时短路；deny 返回 `null`。

**如何测？**

```bash
cd packages/sra-laravel
composer install
./vendor/bin/phpunit
```

更多设计演进见仓库计划文档与 README Phase status。
