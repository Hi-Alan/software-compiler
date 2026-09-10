<?php

namespace App\Policies;

use App\Models\BaseModel;
use App\Models\Role;
use App\Models\User;
use Bouncer;
use Illuminate\Auth\Access\AuthorizationException;
use Illuminate\Support\Arr;
use Illuminate\Support\Env;
use Illuminate\Support\Str;

/**
 * Track A policy base (realsee PolicyBase.php 1005-line port, M1-trimmed).
 *
 * Four-layer authorization on top of Bouncer:
 *   1. ability layer  : abilityNames() 声明式动作词汇
 *   2. business logic : abilityLogic() 按记录状态/字段的算子条件（C13）
 *   3. data roles     : dataRoles()/relatedDataRoles() 记录级角色授权
 *   4. lifecycle hook : before()/__call()/after() 接入 Laravel Gate
 *
 * If a policy defines a method named after the ability itself, that method
 * bypasses this machinery entirely (Laravel default behaviour).
 *
 * Role/ability names are case-sensitive, kebab-case. Data-role full names are
 * `model-name--role-name`; Bouncer scope is used for multi-tenant isolation.
 *
 * M1 trims: realsee debug `Log::info('X-Policy-Before_...')` residue removed;
 * tenant cross-checks (isAccessableTenant) are kept but short-circuit to null
 * because M1 models expose no tenant field (see BaseModel::getTenantIdField).
 */
class PolicyBase
{
    protected $errorMessage = null;
    protected const BlockedInLogic = '当前状态下不允许执行此操作';
    protected const BlockedInAuthor = '当前用户未授权此操作, 请联系管理员';
    protected const BlockedCrossTenant = '禁止访问, 请联系管理员';

    protected const OP_EQ = 'eq';
    protected const OP_NEQ = 'neq';
    protected const OP_GT = 'gt';
    protected const OP_GTE = 'gte';
    protected const OP_LT = 'lt';
    protected const OP_LTE = 'lte';
    protected const OP_IN = 'in'; // $field in $value
    protected const OP_NOT_IN = 'notIn';
    protected const OP_INCLUDE = 'include'; // $value in $field
    protected const OP_NOT_INCLUDE = 'notInclude';
    protected const OP_INCLUDE_ANY = 'includeAny'; // 两个数组存在交集
    protected const OP_NOT_INCLUDE_ANY = 'notIncludeAny'; // 两个数组不存在交集
    protected const OP_CONTAIN = 'contain'; // 类似 $field like '%abc%'
    protected const OP_NOT_CONTAIN = 'notContain';
    protected const OP_NULL = 'isNull';
    protected const OP_NOT_NULL = 'isNotNull';
    protected const OP_EMPTY = 'isEmpty'; // null, 0, ''
    protected const OP_NOT_EMPTY = 'isNotEmpty';
    protected const OP_IS_TRUE = 'isTrue'; // true, 1
    protected const OP_IS_FALSE = 'isNotTrue'; // not in [true, 1]

    // 能力
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list'; // laravel 默认是 viewAny, 有歧义, 故使用 list

    protected $modelName = '';

    public function abilityNames()
    {
        return [
            'list' => ['name' => '列表'],
            'create' => ['name' => '创建'],
            'update' => ['name' => '编辑'],
            'delete' => ['name' => '删除'],
            'view' => ['name' => '查看'],
        ];
    }

    /**
     * Business-condition authorization map. Default: no conditions.
     * Example shape (whitelist of ops):
     *   ['update' => ['status' => ['in', 'draft'], 'tenant_id' => '=' ]]
     */
    public function abilityLogic()
    {
        return []; // 子类实现, 默认无条件限制
    }

    // 当业务逻辑上禁止了该条件, 返回自定义错误提示消息
    public function abilityLogicMessage()
    {
        return [];
    }

    public function dataRoles(): array
    {
        return [];
    }

    // 返回关联的上一级模型, 以便根据上级模型的数据角色, 进行授权
    public function relatedDataRoles(): array
    {
        return [];
    }

    public function accessAllWhenEmptyActors(): bool
    {
        // 当无参与者字段时, 是否允许访问所有数据
        return true;
    }

    public function accessAll(): bool
    {
        // 是否允许访问所有数据; 公共数据模型(如 Product)返回 true
        return false;
    }

    public function title(): string
    {
        return static::Title;
    }

    public function setModelName(string $modelName)
    {
        $this->modelName = $modelName;

        return $this;
    }

    public function getModelName(): string
    {
        // modelName 默认 ''（空串），?? 不会回退 → 用空判断（realsee 总走
        // setModelName 所以未暴露；M1 直接实例化子类须回退 ModelClass）
        return ! empty($this->modelName) ? $this->modelName : class_basename(static::ModelClass);
    }

    public function getRoleNamePrefix(): string
    {
        return Str::kebab($this->getModelName()) . '--';
    }

    public function getDefaultAbilityName(string $abilityName): string
    {
        return Str::kebab($abilityName) . '_' . Str::kebab(str_replace('App\Model\\', '', $this->getModelName()));
    }

    // 前台能力名称, 用于返回给前端, 若未定义, 则返回默认的 ability-name_model-name
    public function abilityNamesForFrontEnd(array $abilities = [])
    {
        $modelName = Str::kebab(class_basename($this->getModelName()));
        if (empty($abilities)) {
            $abilities = array_keys($this->abilityNames());
        }

        $abilityNames = [];
        foreach ($abilities as $abilityName) {
            $abilityNames[] = Str::kebab($abilityName) . '_' . $modelName;
        }

        return $abilityNames;
    }

    public function getDataRolesOfUser(User $user, BaseModel $resource): array
    {
        // 暂时不检查部门
        // 根据 dataRoles 定义, 返回当前用户对当前对象是否属于某个 data role
        $dataRoles = $this->dataRoles();
        if (empty($dataRoles)) {
            return [];
        }

        $prefix = $this->getRoleNamePrefix();

        $hasRoles = [];
        foreach ($dataRoles as $role) {
            if (empty($role['type'])) {
                // 定义不正确, 跳过; 记录错误日志
                \Illuminate\Support\Facades\Log::error(static::class . ' dataRoles 定义不正确, 缺少 type : ' . ($role['role'] ?? 'unknown'));
                continue;
            }
            $roleName = $role['role'];
            $role['role-full-name'] = $prefix . $roleName; // 拼装一个角色全名, 用于查询权限

            switch ($role['type']) {
                case 'user':
                    $value = $resource->getAttribute($role['field']);
                    if ($value == $user->id) {
                        $hasRoles[] = $role;
                    }
                    break;
                case 'users':
                    $value = $resource->getAttribute($role['field']);
                    if (is_array($value) && in_array($user->id, $value)) {
                        $hasRoles[] = $role;
                    }
                    break;
                case 'tenant':
                    $value = $resource->getAttribute($role['field']);
                    if ($value == $user->id) {
                        $hasRoles[] = $role;
                    }
                    break;
                case 'tenants':
                    $value = $resource->getAttribute($role['field']);
                    if (is_array($value) && in_array($user->tenant_id, $value)) {
                        $hasRoles[] = $role;
                    }
                    break;
                case 'role':
                    $value = $resource->getAttribute($role['field']);
                    if ($value == $user->role_id) {
                        $hasRoles[] = $role;
                    }
                    break;
                case 'roles':
                    $value = $resource->getAttribute($role['field']);
                    if (is_array($value) && in_array($user->role_id, $value)) {
                        $hasRoles[] = $role;
                    }
                    break;
                case 'func':
                    $func = $role['field'];
                    $value = $resource->$func($user);
                    if ($value($user)) {
                        $hasRoles[] = $role;
                    }
                    break;
                default:
                    // 定义不正确, 跳过; 记录错误日志
                    \Illuminate\Support\Facades\Log::error(static::class . ' dataRoles 定义不正确, 类型未知: ' . $roleName);
                    break;
            }
        }

        return $hasRoles;
    }

    public function getReleateDataRolesOfUser(User $user, BaseModel $resource): array
    {
        $dataRoles = $this->relatedDataRoles();

        if (empty($dataRoles)) {
            return [];
        }

        $hasRoles = [];
        foreach ($dataRoles as $key => $item) {
            $belongsTo = $item['belongsTo'] ?? null;
            if (empty($belongsTo)) {
                continue;
            }
            $value = $resource->$belongsTo;

            if (empty($value)) {
                continue;
            }

            if (! $value instanceof BaseModel) {
                // 只支持 belongsTo 关联的模型, 不支持 hasMany 关联的模型
                continue;
            }

            $modelClass = get_class($value);
            $policyClassName = 'App\Policies\\'.class_basename($modelClass).'Policy';
            if (! class_exists($policyClassName)) {
                continue;
            }

            $policyClass = new $policyClassName();
            $relatedDataRoles = $policyClass->dataRoles();
            if (empty($relatedDataRoles)) {
                continue;
            }

            // 保存关联信息，以便后续检查时使用
            foreach ($relatedDataRoles as $role) {
                $role['_belongsTo'] = $belongsTo;
                $hasRoles[] = $role;
            }
        }

        return $hasRoles;
    }

    // 若有 tenant_id 是否不一致
    public function isAccessableTenant(User $user, BaseModel $resource): ?bool
    {
        $this->errorMessage = '';

        $userTenantId = $user->tenant_id ?? null;
        if (empty($userTenantId)) {
            return null; // 无租户限制用户, 如超级管理员
        }
        $tenantField = $resource->getTenantIdField();
        if (empty($tenantField)) {
            return null; // 无租户限制的公共数据模型
        }
        $tenantId = $resource->getAttribute($tenantField);
        if ($tenantId == $userTenantId) {
            return null; // 本租户的数据
        }
        $rootTenantIds = explode(',', (string) Env::get('ROOT_TENANT_ID', ''));
        if (in_array($userTenantId, $rootTenantIds)) {
            return null; // 用户是根租户
        }

        return false;
    }

    // 检查业务逻辑上是否允许某个能力
    public function hasAbilityInLogic(string $abilityName, BaseModel $resource): ?bool
    {
        $this->errorMessage = '';

        // 未定义业务逻辑, 默认不禁止
        $abilityLogics = $this->abilityLogic();
        if (empty($abilityLogics) || ! isset($abilityLogics[$abilityName])) {
            return null;
        }

        $logic = $abilityLogics[$abilityName];

        // 无具体逻辑, 默认不禁止
        if (empty($logic) || ! is_array($logic)) {
            return null;
        }

        // 有业务逻辑定义, 检查每一条逻辑, 都要满足
        foreach ($logic as $key => $value) {
            if ($key == '@fn') {
                if (is_string($value)) {
                    $value = [$value];
                }
                foreach ($value as $fn) {
                    if (is_callable([$resource, $fn])) {
                        $allow = ($resource->$fn($this)); // 传入当前策略对象, 以便在函数中写入错误消息
                    } else {
                        // 若函数不存在, 不可调用, 则不允许, 更容易暴露错误; 通常存在于调试阶段
                        $this->errorMessage = "业务逻辑判定函数 $fn 不存在, 无法判当前状态执行操作";
                        $allow = false;
                    }
                    if (! $allow) {
                        if (empty($this->errorMessage)) {
                            // 若函数中写入了错误消息, 则使用定义的默认错误消息
                            $message = $this->abilityLogicMessage();
                            $this->errorMessage = $message[$abilityName][$key] ?? static::BlockedInLogic;
                        }

                        return false;
                    }
                }
                continue;
            }

            // 字段: [操作符, 参数]
            $op = array_shift($value);

            $fn = $this->op($op);
            if (empty($fn)) {
                // 定义不正确, 跳过; 记录错误日志
                $this->errorMessage = "业务逻辑 {$key} 比较操作符 {$op} 不存在, 无法判当前状态执行操作";

                return false;
            }

            $fieldValue = $resource->getAttribute($key); // 字段值

            $allow = $this->$fn($fieldValue, ...$value); // 比较
            if (! $allow) {
                $message = $this->abilityLogicMessage();
                $names = $this->abilityNames();
                $name = $names[$abilityName]['name'] ?? $abilityName;
                $this->errorMessage = $message[$abilityName][$key] ?? (static::BlockedInLogic . ':' . $name);

                return false;
            }
        }

        return true;
    }

    // 返回业务逻辑上允许的所有能力
    public function getAbilityNamesInLogic(BaseModel $resource, $queryAbilities = []): array
    {
        // 未定义逻辑, 默认允许所有能力
        $abilities = array_keys($this->abilityNames());
        if (empty($abilities) && empty($queryAbilities)) {
            return array_keys($this->abilityNames());
        }
        if (empty($abilities) && ! empty($queryAbilities)) {
            return $queryAbilities;
        }

        // 仅检查指定的能力
        if (! empty($queryAbilities)) {
            $abilities = array_intersect($abilities, $queryAbilities);
        }

        $blockedAbilities = [];
        foreach ($this->abilityLogic() as $abilityName => $logic) {
            // 无该逻辑, 默认允许
            if (empty($logic) || ! is_array($logic)) {
                $allowAbilities[] = $abilityName;
                continue;
            }

            $bool = $this->hasAbilityInLogic($abilityName, $resource);
            if (! $bool) {
                $blockedAbilities[] = $abilityName;
            }
        }

        return $blockedAbilities
            ? array_values(array_diff($abilities, $blockedAbilities))
            : $abilities;
    }

    // 检查在全局角色上是否允许该能力
    public function hasAbilitiesGlobalRole(User $user, $ability, BaseModel $resource)
    {
        $allow = Bouncer::can($ability, $this->getModelName());
        if (! $allow) {
            return false;
        }

        if (Bouncer::is($user)->a(Role::AccessAll)) {
            return true;
        }

        if (Bouncer::is($user)->a(Role::AccessTentant)) {
            $tenantField = $resource->getTenantIdField();
            if (empty($tenantField)) {
                return true; // 无租户限制的公共数据模型
            }
            $tenantId = $resource->getAttribute($tenantField);
            $userTenantId = $user->tenant_id ?? null;
            if (empty($userTenantId)) {
                return true; // 无租户限制用户
            }
            if ($tenantId == $userTenantId) {
                return true; // 本租户的数据
            }

            $rootTenantIds = explode(',', (string) Env::get('ROOT_TENANT_ID', ''));
            if (in_array($userTenantId, $rootTenantIds)) {
                return true; // 用户是根租户
            }

            return (bool) Bouncer::can($ability, $resource->tenant_id);
        }

        return false;
    }

    // 检查在全局角色上允许的所有能力
    public function getAbilitiesGlobalRole(User $user, $resource, $abilityNames)
    {
        $allowedAbilities = [];
        foreach ($abilityNames as $abilityName) {
            // 直接检查 Bouncer 角色，避免递归调用
            if (Bouncer::can($abilityName, $resource)) {
                $allowedAbilities[] = $abilityName;
            }
        }

        return $allowedAbilities;
    }

    // 检查在数据角色上允许的所有能力
    public function getAbilitiesOfDataRole(User $user, $resource, $abilityNames, $dataRoles): array
    {
        $allowedAbilities = [];
        foreach ($dataRoles as $dataRole) {
            if (empty($dataRole['role-full-name'])) {
                continue;
            }
            $role = Bouncer::role()->where('name', $dataRole['role-full-name'])->first();
            if (empty($role)) {
                continue;
            }

            $modelClass = is_string($resource) ? $resource : get_class($resource);
            foreach ($abilityNames as $abilityName) {
                if ($role->can($abilityName, $modelClass) || $role->can($abilityName)) {
                    $allowedAbilities[] = $abilityName;
                }
            }
        }

        return $allowedAbilities;
    }

    // 过滤出允许的所有能力
    public function abilitiesFilter(User $user, $resource, $queryAbilities = []): array
    {
        if (is_string($resource)) {
            if (empty($queryAbilities)) {
                $queryAbilities = array_keys($this->abilityNames());
            }
            $hasAbility = $this->getAbilitiesGlobalRole($user, $resource, $queryAbilities);

            return $hasAbility;
        }

        $abilities = $this->getAbilityNamesInLogic($resource, $queryAbilities);
        if (empty($abilities)) {
            return [];
        }

        // 检查全局角色
        $hasAbility = $this->getAbilitiesGlobalRole($user, $resource, $abilities);

        // 未授权的, 进一步检查
        $leftAbilities = array_diff($abilities, $hasAbility);

        // 检查数据角色
        $dataRoles = $this->getDataRolesOfUser($user, $resource);
        $additional = $this->getAbilitiesOfDataRole($user, $resource, $leftAbilities, $dataRoles);

        // 检查关联数据角色
        $dataRoles = $this->getReleateDataRolesOfUser($user, $resource);
        $additional2 = $this->getAbilitiesOfDataRole($user, $resource, $leftAbilities, $dataRoles);

        return array_values(array_merge($hasAbility, $additional, $additional2));
    }

    public function hasAbilityOfDataRoles(User $user, $resource, $abilityName, $dataRoles): ?bool
    {
        foreach ($dataRoles as $dataRole) {
            if (empty($dataRole['role-full-name'])) {
                continue;
            }

            $role = Bouncer::role()->where('name', $dataRole['role-full-name'])->first();
            if (empty($role)) {
                continue;
            }
            // 能力按实体模型授予（setAbilitiesOfRole 带 modelClass），故此处
            // 以模型类为 entity 检查；仅 role->can(name) 不带 entity 匹配不到。
            $modelClass = is_string($resource) ? $resource : get_class($resource);
            if ($role->can($abilityName, $modelClass) || $role->can($abilityName)) {
                return true;
            }
        }

        return null;
    }

    // 检查是否允许某个能力
    public function abilityCheck(User $user, $abilityName, $resource): ?bool
    {
        if (! is_object($resource) || ! $resource instanceof BaseModel) {
            // 不是实例, 默认不允许
            return null;
        }

        // 检查业务逻辑
        $hasAbility = $this->hasAbilityInLogic($abilityName, $resource);
        if ($hasAbility === false) {
            return false;
        }

        // 检查数据角色
        $dataRoles = $this->getDataRolesOfUser($user, $resource);
        $hasAbility = $this->hasAbilityOfDataRoles($user, $resource, $abilityName, $dataRoles);
        if ($hasAbility === true) {
            return true;
        }

        $dataRoles = $this->getReleateDataRolesOfUser($user, $resource);
        $hasAbility = $this->hasAbilityOfDataRoles($user, $resource, $abilityName, $dataRoles);
        if ($hasAbility === true) {
            return true;
        }

        return null;
    }

    public function getPolicyClasses(): array
    {
        $classNames = [];
        // 遍历所有策略类
        $policyFiles = glob(app_path('Policies/*.php'));
        foreach ($policyFiles as $file) {
            $className = pathinfo(basename($file), PATHINFO_FILENAME);
            $policyClass = 'App\\Policies\\' . $className;

            $classNames[] = $policyClass;
        }

        return $classNames;
    }

    // ---- 比较算子 ----

    public function eq($value, $param): bool
    {
        return $value == $param;
    }

    public function neq($value, $param): bool
    {
        return $value != $param;
    }

    public function gt($value, $param): bool
    {
        return $value > $param;
    }

    public function gte($value, $param): bool
    {
        return $value >= $param;
    }

    public function lt($value, $param): bool
    {
        return $value < $param;
    }

    public function lte($value, $param): bool
    {
        return $value <= $param;
    }

    // 字段值 是 param 数组的成员
    public function in($value, $param): bool
    {
        return is_array($param) && in_array($value, $param);
    }

    // 字段值 不是 param 数组的成员
    public function notIn($value, $param): bool
    {
        return is_array($param) && ! in_array($value, $param);
    }

    // 数组字段, 包含 param
    public function include($value, $param): bool
    {
        return is_array($value) && in_array($param, $value);
    }

    // 数组字段, 不包含 param
    public function notInclude($value, $param): bool
    {
        return is_array($value) && ! in_array($param, $value);
    }

    // 两个数组存在交集
    public function includeAny($value, $param): bool
    {
        return is_array($value) && is_array($param) && count(array_intersect($param, $value)) > 0;
    }

    // 两个数组不存在交集
    public function notIncludeAny($value, $param): bool
    {
        return ! $this->includeAny($value, $param);
    }

    // value contains param, 类似 like '%abc%'
    public function contain($value, $param): bool
    {
        return strpos($param, $value) !== false;
    }

    // value not contains param
    public function notContain($value, $param): bool
    {
        return strpos($param, $value) === false;
    }

    public function isNull($value): bool
    {
        return is_null($value);
    }

    public function isNotNull($value): bool
    {
        return ! is_null($value);
    }

    public function isEmpty($value): bool
    {
        return empty($value);
    }

    public function isNotEmpty($value): bool
    {
        return ! empty($value);
    }

    public function isTrue($value): bool
    {
        return $value === true || $value === 1;
    }

    public function isNotTrue($value): bool
    {
        return $value !== true && $value !== 1;
    }

    public function op($op): ?string
    {
        $opMap = [
            '=' => 'eq',
            '==' => 'eq',
            'eq' => 'eq',
            '!=' => 'neq',
            'neq' => 'neq',
            'gt' => 'gt',
            '>' => 'gt',
            'gte' => 'gte',
            '>=' => 'gte',
            'lt' => 'lt',
            '<' => 'lt',
            'lte' => 'lte',
            '<=' => 'lte',
            'in' => 'in', // $field in [1,2,3]
            'not in' => 'notIn',
            'notin' => 'notIn',
            'include' => 'include', // $value in $fieldValue
            'notInclude' => 'notInclude',
            'not include' => 'notInclude',
            'includeAny' => 'includeAny', // 两个数组存在交集
            'include any' => 'includeAny',
            'not include any' => 'notIncludeAny', // 两个数组不存在交集
            'notIncludeAny' => 'notIncludeAny',
            'contain' => 'contain', // 类似 $field like '%abc%'
            'not contain' => 'notContain',
            'notContain' => 'notContain',
            'null' => 'isNull',
            'not null' => 'isNotNull',
            'empty' => 'isEmpty',
            'isEmpty' => 'isEmpty',
            'not empty' => 'isNotEmpty',
            'isNotEmpty' => 'isNotEmpty',
            'isTrue' => 'isTrue',
            'isFalse' => 'isNotTrue',
            'isNotTrue' => 'isNotTrue',
        ];

        if (empty($opMap[$op])) {
            return null;
        }

        return $opMap[$op];
    }

    /**
     * 根据指定能力名称, 获取授权能力选项; 用于前端展示
     */
    public function getAbilityOptions(array $abilityNames): array
    {
        $options = [];
        $map = static::abilityNames();
        foreach ($abilityNames as $abilityName) {
            $ability = $map[$abilityName] ?? null;

            if (empty($ability)) {
                continue;
            }

            $options[] = [
                'id' => $abilityName,
                'title' => $ability['name'],
            ];
        }

        return $options;
    }

    /**
     * 保存角色授权；自动清理未授权能力
     */
    public function setAbilitiesOfRole($role, array $allowAbilities, string $modelClass = '')
    {
        if (empty($modelClass)) {
            $modelClass = $this->getModelName();
        }

        $abilities = $role->getAbilities()->where('entity_type', $modelClass)->select(['name'])->toArray();
        $abilities = Arr::flatten($abilities);
        $asignedCodes = [];

        if (empty($allowAbilities)) {
            // clear it
            foreach ($abilities as $ability) {
                Bouncer::disallow($role)->to($ability, $modelClass);
            }

            // 清除缓存
            Bouncer::refresh();

            return 'clear';
        }

        foreach ($allowAbilities as $ability) {
            $code = is_string($ability) ? $ability : $ability['id'];
            Bouncer::allow($role)->to($code, $modelClass);
            $asignedCodes[] = $code;
        }

        $unassigned = array_values(array_diff($abilities, $asignedCodes));
        foreach ($unassigned as $abilityCode) {
            Bouncer::disallow($role)->to($abilityCode, $modelClass);
        }

        // 清除缓存以确保权限变更立即生效
        Bouncer::refresh();

        return [
            'role' => $role->name,
            'asigned' => $asignedCodes,
            'blocked' => $unassigned,
            'modelClass' => $modelClass,
        ];
    }

    /**
     * 所有权限方法执行前的钩子（优先检查 Bouncer）
     * 不得使用 Bouncer 的 can 方法, 避免递归调用形成死循环
     *
     * @return bool|null 返回 true 则短路后续逻辑，返回 null 则继续执行
     */
    public function before(User $user, string $ability, $resource = null): ?bool
    {
        if (is_object($resource) && $resource instanceof BaseModel) {
            // 禁止跨租户
            if (false === $this->isAccessableTenant($user, $resource)) {
                throw new AuthorizationException(self::BlockedCrossTenant);
            }

            // 检查业务逻辑
            if (false === $this->hasAbilityInLogic($ability, $resource)) {
                throw new AuthorizationException($this->errorMessage ?? self::BlockedInLogic);
            }
        }

        return null; // 由 Bouncer 内置机制继续检查权限
    }

    /**
     * 当定义了 $abilityName 命名的方法后, 此逻辑不再执行, 请在对应 abilityName 方法中实现
     *
     * @return bool|null
     */
    public function __call($ability, $arguments): ?bool
    {
        // 确保参数正确：$user 和可选模型
        if (count($arguments) < 1 || ! $arguments[0] instanceof User) {
            return null;
        }

        /** @var User $user */
        $user = $arguments[0];
        $model = $arguments[1] ?? null; // 可能为 null

        return $this->after($user, $ability, $model);
    }

    /**
     * @return bool|null 返回 true 则短路后续逻辑，返回 null 则继续执行
     */
    public function after(User $user, string $ability, $resource = null): ?bool
    {
        // 由 Bouncer 内置机制检查在先, 此处仅检查数据角色等新增的权限逻辑
        if ($resource instanceof BaseModel) {
            $bool = $this->abilityCheck($user, $ability, $resource);
            if ($bool === false) {
                // 直接 Return 不会显示自定义的消息
                throw new AuthorizationException($this->errorMessage ?? self::BlockedInLogic);
            }

            return $bool;
        }

        return null;
    }

    public function getOwnerUserIdField()
    {
        return [];
    }

    public function getActorUserIdFields()
    {
        // 无参与者限制的公共数据模型则返回空数组; 该字段多人参与则在 $casts 中定义为 array 类型
        $dataRoles = $this->dataRoles();
        $return = [];
        if (count($dataRoles) > 0) {
            foreach ($dataRoles as $key => $value) {
                if (($value['type'] ?? null) == 'user') {
                    $return[] = $value['field'];
                }
            }
        }

        // 同时从 relatedDataRoles 中获取关联模型的字段 (通过关联关系前缀)
        $relatedDataRoles = $this->relatedDataRoles();
        if (count($relatedDataRoles) > 0) {
            foreach ($relatedDataRoles as $item) {
                $belongsTo = $item['belongsTo'] ?? null;
                $policyClass = $item['policy'] ?? null;
                if (empty($belongsTo) || empty($policyClass)) {
                    continue;
                }
                $policy = new $policyClass();
                $actorFields = $policy->getActorUserIdFields();
                // 添加关联前缀，如 "purchaser.manager"
                foreach ($actorFields as $field) {
                    $return[] = $belongsTo . '.' . $field;
                }
            }
        }

        return $return;
    }
}
