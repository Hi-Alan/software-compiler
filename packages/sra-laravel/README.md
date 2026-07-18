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

```bash
composer require software-compiler/sra-laravel
```

Monorepo path repository:

```json
{
    "repositories": [
        { "type": "path", "url": "../sra-laravel" }
    ]
}
```

## Quick start

```php
use SoftwareCompiler\SraLaravel\SraAuthorizer;
use SoftwareCompiler\SraLaravel\Gate\SraGate;
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;
use SoftwareCompiler\SraLaravel\Stakeholders\DataRoleStakeholderResolver;
use SoftwareCompiler\SraLaravel\GrantSources\DataRoleGrantSource;
use SoftwareCompiler\SraLaravel\GrantSources\OrgScopeGrantSource;

$resolver = new DataRoleStakeholderResolver([
    'assistant' => ['field' => 'assistant_ids', 'type' => 'array'],
    'owner' => ['field' => 'owner_id', 'type' => 'scalar'],
]);

$authz = new SraAuthorizer(
    stateConstraints: [
        new FieldStateConstraint(rules: [
            'update' => ['status' => ['!=' => 'pending_approval']],
        ]),
    ],
    grantSources: [
        new DataRoleGrantSource($resolver, [
            'assistant' => ['read' => true],
            'owner' => ['read' => true, 'update' => true],
        ]),
        new OrgScopeGrantSource(abilities: ['read' => true]),
    ],
);

$authz->check($user, 'update', $order);
$authz->explain($user, 'read', $project);
$authz->scopeVisible($user, Contract::query());   // SQL OR of grants
SraGate::registerBefore($authz);                  // Gate composition
```

## Phase status

| Phase | Status |
|-------|--------|
| 0 — Kernel & contracts | **done** |
| 1 — L2 slots + scopeVisible | **done** |
| 2 — Stakeholder table | **done** |
| 3 — L3-P / L3-C + listable | **done** |
| 4 — WSB + L2-D | **done** |
| 5 — Cross-language hardening | **done** |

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
- `scopeVisible`：用户边 `EXISTS`；org 边用户展开留待 Phase 4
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
- Go golden runner：`go test ./internal/sra/golden/...` / `go run ./cmd/sra-golden`

## Tests

```bash
cd packages/sra-laravel
composer install
./vendor/bin/phpunit
```

## Plan

See [docs/superpowers/plans/2026-07-15-sra-laravel-authz.md](../../docs/superpowers/plans/2026-07-15-sra-laravel-authz.md).
