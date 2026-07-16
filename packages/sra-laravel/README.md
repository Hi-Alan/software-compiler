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
use SoftwareCompiler\SraLaravel\StateConstraints\FieldStateConstraint;
use SoftwareCompiler\SraLaravel\GrantSources\ArrayGrantSource;

$authz = new SraAuthorizer(
    stateConstraints: [
        new FieldStateConstraint(rules: [
            'update' => ['status' => ['!=' => 'pending_approval']],
        ]),
    ],
    grantSources: [/* GrantSource implementations */],
);

$authz->check($user, 'update', $order);
$authz->explain($user, 'read', $project);
$authz->subjectCategories('read', Contract::class);
```

## Phase 0 (current)

- [x] `Authorizer` pipeline: State → OR(Grants) → Decision
- [x] `FieldStateConstraint` (abilityLogic-style field predicates + `@fn`)
- [x] `RoleGrantSource` / `BouncerGrantSource` (L1 adapter surface)
- [x] `ArrayGrantSource` (test / L2-E simulation)
- [x] `check` / `abilities` / `explain`
- [x] R6 stubs: `subjectCategories` / `subjects` + bounded/unbounded discipline
- [x] Golden fixtures in [`packages/sra-schema`](../sra-schema)

## Tests

```bash
cd packages/sra-laravel
composer install
./vendor/bin/phpunit
```

## Plan

See [docs/superpowers/plans/2026-07-15-sra-laravel-authz.md](../../docs/superpowers/plans/2026-07-15-sra-laravel-authz.md).

| Phase | Status |
|-------|--------|
| 0 — Kernel & contracts | **done** |
| 1 — L2 slots + scopeVisible | pending |
| 2 — Stakeholder table | pending |
| 3 — L3-P / L3-C + listable | pending |
| 4 — WSB + L2-D | pending |
| 5 — Cross-language hardening | pending |
