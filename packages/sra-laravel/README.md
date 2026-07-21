# SRA Laravel

Laravel authorization library implementing [SRA](../../theory/SRA.md) with RFC-0001 monotone OR composition.

## Pipeline

```
effective(u, ability, r) ⇔
    StateConstraint.allows(ability, r)     -- business-first; deny short-circuits
    ∧  WriteScopeBinding.allows(...)       -- create/update attribute scope (Phase 4)
    ∧  ( G_l1 ∨ G_l2e ∨ G_l2d ∨ G_l3p ∨ G_l3c )
```

## Install

**尚未发布到 Packagist。** 请勿依赖 `composer require software-compiler/sra-laravel`（公开索引上不存在）。

从本 monorepo 用 path 仓库安装。消费端在仓库根下的应用（例如 `output/backend`）示例：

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

本包独立于编译器权限 MVP：`scc` **不**生成 Policy；运行时装配由应用代码完成。见 [docs/COMPILER-BRIDGE.md](docs/COMPILER-BRIDGE.md)。

## Quick start

详细使用手册：[docs/USAGE.md](docs/USAGE.md)。**推荐**用声明式 `AuthzCompiler`（按模型填表，无需手拼 GrantSource）：

```php
use SoftwareCompiler\SraLaravel\Facade\AuthzCompiler;
use SoftwareCompiler\SraLaravel\Facade\AuthzHooks;
use SoftwareCompiler\SraLaravel\Gate\SraGate;

$hooks = new AuthzHooks(
    managedOrgs: fn ($user) => $user->managed_orgs ?? [],
);

$authz = (new AuthzCompiler($hooks))->compile([
    Order::class => [
        'abilities' => ['read', 'update'],
        'state' => [
            'update' => ['status' => ['!=' => 'pending_approval']],
        ],
        'data_roles' => [
            'owner' => [
                'field' => 'owner_id',
                'type' => 'scalar',
                'abilities' => ['read', 'update'],
            ],
            'assistant' => [
                'field' => 'assistant_ids',
                'type' => 'array',
                'abilities' => ['read'],
            ],
        ],
        'org_scope' => ['abilities' => ['read']],
    ],
]);

$authz->check($user, 'update', $order);
$authz->explain($user, 'read', $project);
$authz->scopeVisible($user, Contract::query());
SraGate::registerBefore($authz);
```

手写 `SraAuthorizer` + 各 `GrantSource` 见 USAGE §3.4。

## Phase status

| Phase | Status |
|-------|--------|
| 0 — Kernel & contracts | **done** |
| 1 — L2 slots + scopeVisible | **done** |
| 2 — Stakeholder table | **done** |
| 3 — L3-P / L3-C + listable | **done** |
| 4 — WSB + L2-D | **done**（实例路径 / explain / R6；L2-D org 边与 Derived 的 **list SQL `compileScope` 仍 deferred**） |
| 5 — Docs + schema structure checks | **done**（文档与 Go golden **结构**校验；**非**跨语言授权语义同学份） |

### Phase 0

- `Authorizer` pipeline: State → OR(Grants) → Decision
- `FieldStateConstraint`, `RoleGrantSource` / `BouncerGrantSource`, `ArrayGrantSource`
- `check` / `abilities` / `explain` + R6 stubs

### Phase 1

- `DataRoleStakeholderResolver` — dataRoles 固定槽位（scalar / array）
- `DataRoleGrantSource` — L2-E；支持多人同岗（数组槽位基数 N）
- `OrgScopeGrantSource` — L1 org-scope + `compileScope`
- `scopeVisible` / `ScopeCompiler` — grant 谓词 OR 进 SQL
- `scopeAbility` — 非 listable 硬拒绝（`AbilityNotListableException`）
- `SraGate::registerBefore` — Gate 组合集成
- 迁移指南：[docs/MIGRATION-POLICYBASE.md](docs/MIGRATION-POLICYBASE.md)

### Phase 2

- `sra_stakeholders` 表：`(entity_type, entity_id, role_code, subject_type, subject_id)` 唯一
- `Stakeholder` 模型 + `TableStakeholderResolver` + `StakeholderGrantSource`
- 基数 N（多人同岗）+ 主体多态 `user` | `org`
- `explain` / `subjectCategories` 区分 `l2e_user` / `l2e_org`
- `scopeVisible`：用户边 `EXISTS`；org 边实例路径由 Phase 4 `OrgEdgeMatrixGrantSource` 覆盖；**list SQL 全量 compile 仍 deferred**
- 实例级 `subjects`：仅有界用户边

### Phase 3

- `ControlledByParent`（L3-C）：check/explain/list 归约到父；paths 含 `l3c`
- `PropagationGrantSource`（L3-P）：如 `Project.doc_admin → Contract.read`
- `FieldScopeGrantSource`：列等值 + listable `scopeAbility` SQL 编译
- L3-C `scopeVisible`：父可见集半连接（`whereIn` 子查询）
- R3 / R6：`subjectCategories` 含 `l3p`+`l1`；实例 `subjects` UNION 有界源

### Phase 4

- `AttributeWriteScopeBinding`（WSB / R2）：create/update 属性范围，只能收紧
- `DerivedStakeholderGrantSource`（L2-D / R4）：推导规则 + 换人无需改项目用户边
- `OrgEdgeMatrixGrantSource`（L2-D org 边 / R5）：`M(rel, l1_role) → abilities`
- L3-P 可叠加 L2-D：`explain` 同时返回 `l3p` + `l2d`
- 理论回写：[theory/SRA.md §8](../../theory/SRA.md)

### Phase 5

- [缓存与物化策略](docs/CACHING-AND-MATERIALIZATION.md)
- [授权 UI 可解释性](docs/AUTHZ-UI-EXPLAIN.md)
- [编译器 / templates 衔接](docs/COMPILER-BRIDGE.md)（informative）
- Go golden runner：`go test ./internal/sra/golden/...` / `go run ./cmd/sra-golden` — **仅**校验 schema 可解析与 golden case 含 `id`；PHPUnit **未**对同一 fixture 跑授权判定。跨语言「同学份语义」尚未接线。

### Declarative facade

- `AuthzCompiler` + `AuthzHooks`：按模型声明 → `SraAuthorizer`（日常推荐入口）
- `data_roles.admin`：`off`（代码矩阵）| `overlay`（Bouncer 模板角色 `{Model}--{role}` + floor/recommend/ceiling）
- `DataRoleTemplateRoles`：列出应在 Bouncer UI 配置的模板角色名
- `ResourceTypedGrantSource` / `ResourceTypedStateConstraint`：多模型声明互不串权
- `CompositeStakeholderResolver` + `ResolverParentRoleProvider`：dataRoles 父岗可走 L3-P

## Tests

```bash
cd packages/sra-laravel
composer install
./vendor/bin/phpunit
```

## Plan

See [docs/superpowers/plans/2026-07-15-sra-laravel-authz.md](../../docs/superpowers/plans/2026-07-15-sra-laravel-authz.md).
