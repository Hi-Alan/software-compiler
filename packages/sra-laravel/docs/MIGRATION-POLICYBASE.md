# PolicyBase → SRA Laravel 迁移对照

从「继承 PolicyBase 上帝类」迁到「按模型声明 + `AuthzCompiler`」。底层仍是组合 Authorizer；日常不必手拼 GrantSource。

## 对照表

| PolicyBase 模式 | SRA Laravel（推荐） |
|-----------------|---------------------|
| `PolicyBase::before` + 全局短路 | `SraGate::registerBefore($authz)` |
| `abilityLogic` 字段谓词 | 声明 `state`（或手写 `FieldStateConstraint`） |
| `dataRoles()` 槽位 | 声明 `data_roles` |
| Bouncer / 全局角色 | 声明 `roles`（或 `BouncerGrantSource`） |
| `ModelList::applyRoleScope` | `$authz->scopeVisible($user, Model::query())` |
| 行内按钮权限 | `$authz->abilities($user, $record)` |
| 队列「待我审批」 | `listable` + `scopeAbility` |
| `relatedDataRoles` / 上级干系人 | 声明 `propagate` |
| 明细随父 | 声明 `controlled_by_parent` |
| 干系人表多人同岗 | 声明 `stakeholders`（或 Phase 1 `data_roles` 数组槽位） |

## 最小迁移步骤

1. 安装包，注册 `SraServiceProvider`。
2. 用 `AuthzCompiler` 按模型写声明（≈ 原 Policy 里的钩子）：

```php
use SoftwareCompiler\SraLaravel\Facade\AuthzCompiler;
use SoftwareCompiler\SraLaravel\Facade\AuthzHooks;
use SoftwareCompiler\SraLaravel\Gate\SraGate;

$hooks = new AuthzHooks(
    managedOrgs: fn ($user) => $user->managed_orgs ?? [],
    userRoles: fn ($user) => $user->getRoles()->pluck('name')->all(), // 或 Bouncer
);

$authz = (new AuthzCompiler($hooks))->compile([
    SalesOrder::class => [
        'abilities' => ['read', 'update', 'create'],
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
        'org_scope' => [
            'abilities' => ['read'],
            'department_column' => 'department_id',
        ],
    ],
]);

app()->instance(\SoftwareCompiler\SraLaravel\Contracts\Authorizer::class, $authz);
SraGate::registerBefore($authz);
```

3. 列表改为集合化：

```php
// 旧：逐行 Policy::check → N+1
// 新：
$authz->scopeVisible($user, SalesOrder::query());
```

4. 删除或瘦身 Policy 类；业务授权走 `$authz->check / explain`。

完整声明键与进阶项见 [USAGE.md §3.3](USAGE.md)。

## 纪律（勿回退）

- 未声明 `listable` 时禁止 `scopeAbility`（抛 `AbilityNotListableException`）。
- 状态门只能收紧，不得用 State/WSB 扩大 grant。
- `explain` 的 `path` 必须可审计（`l1` / `l2e_user` / `state` …）。
