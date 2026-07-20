# PolicyBase → SRA Laravel 迁移对照

从「继承 PolicyBase 上帝类」迁到「组合 Authorizer + 声明式配置」。

## 对照表

| PolicyBase 模式 | SRA Laravel |
|-----------------|-------------|
| `PolicyBase::before` + 全局短路 | `SraGate::registerBefore($authz)` 或 `config('sra.register_gate_before')` |
| `abilityLogic` 字段谓词 | `FieldStateConstraint`（`rules` / `@fn` callables） |
| `dataRoles()` 槽位（scalar / JSON 数组） | `DataRoleStakeholderResolver` + `DataRoleGrantSource` |
| Bouncer 角色检查 | `RoleGrantSource` / `BouncerGrantSource`（L1 adapter） |
| `ModelList::applyRoleScope` | `$authz->scopeVisible($user, Model::query())` |
| 行内按钮权限 | `$authz->abilities($user, $record)` |
| 队列「待我审批」 | Phase 3：`listableAbilities` + `scopeAbility` |
| 干系人表多人同岗 | Phase 2：`sra_stakeholders` + `StakeholderGrantSource`（基数 N）；Phase 1 可用 `DataRole*` 数组槽位过渡 |

## 最小迁移步骤

1. 安装包，注册 `SraServiceProvider`。
2. 声明槽位与 grant 源：

```php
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
);
```

3. Gate 集成（可选，替代 Policy 继承）：

```php
SraGate::registerBefore($authz);
// 或 config: sra.register_gate_before = true
```

4. 列表改为集合化：

```php
// 旧：逐行 Policy::check → N+1
// 新：
$authz->scopeVisible($user, SalesOrder::query());
```

5. Policy 类瘦身为「能力元数据注册」或直接删除，业务授权走 `$authz->check / explain`。

## 纪律（勿回退）

- 未声明 `listable` 时禁止 `scopeAbility`（抛 `AbilityNotListableException`）。
- 状态门只能收紧，不得用 State/WSB 扩大 grant。
- `explain` 的 `path` 必须可审计（`l1` / `l2e_user` / `state` …）。
