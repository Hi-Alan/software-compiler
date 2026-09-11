<?php

namespace App\Traits;

use App\Models\BaseModel;
use App\Models\Role;
use Bouncer;
use Illuminate\Auth\Access\AuthorizationException;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Gate;

/**
 * Track A trait (realsee ModelList.php 573-line port, M1-trimmed).
 *
 * Declarative list pipeline driven by a POST body carrying `@`-prefixed keys:
 *   @pageNum / @pageSize / @sort / @filter / @keywords / @scope / @with / @column
 * Pipeline order (realsee verified): modelWithDefaultScope → applyRoleScope →
 * applyDefaultJoin → applyRequestFilter → applyRequestKeywords →
 * applyRequestScope → applyRequestedSortColumn → applyRequestedWith →
 * applyRequestedColumns → count → applyRequestedPagination → get.
 *
 * M1 trims (deferred to M2, see capability-matrix.md): translatable column
 * branches (TranslationModel), join helper stubs ($JoinType/$fieldsFromJoin),
 * and realsee's debug `header('data:...')` residue. applyRoleScope machinery
 * is kept verbatim: with M1 BaseModel::getTenantIdField() returning '' it
 * short-circuits to access-all (public data), and becomes active only for
 * tenant-scoped A-only models added in M1-4.
 */
trait ModelList
{
    /**
     * @var \Illuminate\Database\Eloquent\Builder|null
     */
    protected $modelQueryBuilder = null;

    /**
     * Fixed values injected when creating records, paired with
     * modelWithDefaultScope() (e.g. a task always belongs to the caller's
     * department). Override in the controller when needed.
     */
    protected function getFixedValue($request): array
    {
        return [];
    }

    /**
     * Pass when the user holds ANY of the given abilities.
     */
    protected function authorizeAny(array $abilities, $arguments = [])
    {
        $user = Auth()->user();
        $gate = Gate::forUser($user);
        foreach ($abilities as $ability) {
            [$ability, $arguments] = $this->parseAbilityAndArguments($ability, $arguments);

            $hasPermission = $gate->allows($ability, $arguments);
            if ($hasPermission) {
                return true;
            }
        }

        throw new AuthorizationException();
    }

    /**
     * Entry point producing the model instance; subclasses override to bake
     * in fixed conditions (page-level or business-level defaults).
     */
    abstract public function modelWithDefaultScope(Request $request): Builder;

    /**
     * Data-scope application. M1 public models (getTenantIdField() === '')
     * short-circuit to access-all. Tenant / actor branches stay active for
     * tenant-scoped A-only models in M1-4.
     */
    protected function applyRoleScope($request, $orWhere = false)
    {
        $user = $request->user();
        if (empty($user)) {
            $this->modelQueryBuilder->whereRaw('1=2/*empty-request-user*/');

            return 'access-guest';
        }
        $userTenantId = $request->user()->tenant_id ?? null;

        $model = $this->modelQueryBuilder->getModel();
        if (! ($model instanceof BaseModel)) {
            return 'access-all';
        }

        $tenantField = $model->getTenantIdField();
        if (empty($tenantField)) {
            // M1: 无租户列模型。公共主档（policy accessAll）短路全量；
            // 带 owner/actor 维度的单据模型（Quotation/SalesOrder）按用户数据角色过滤：
            //   - 持 AccessAll（manager）→ 全量
            //   - 否则 owner/actor 字段 = 当前用户（access-mine）
            $klass = class_basename(get_class($model));
            $policyKlass = '\App\Policies\\'.$klass.'Policy';
            $policy = class_exists($policyKlass) ? new $policyKlass() : null;
            $fields = $policy ? array_merge($policy->getOwnerUserIdField(), $policy->getActorUserIdFields()) : [];

            if (empty($fields) || ($policy && $policy->accessAll())) {
                return 'access-all';
            }

            $wide = Bouncer::is($user)->a(Role::AccessAll) || Bouncer::can(Role::AccessAll, $model::class);
            if ($wide) {
                return 'access-all';
            }

            $this->modelQueryBuilder->where(function ($query) use ($fields, $user) {
                foreach ($fields as $field) {
                    if (str_contains($field, '.')) {
                        // 关联路径 actor 字段（如 quotation.owner）：whereHas 限定
                        [$relation, $relatedField] = explode('.', $field, 2);
                        $query->orWhereHas($relation, function ($q) use ($relatedField, $user) {
                            $q->where($relatedField, $user->id);
                        });
                    } else {
                        $query->orWhere($field, $user->id);
                    }
                }
            });

            return 'access-mine';
        }

        $requestTenantId = $request->json('@tenant_id', null);
        if ($requestTenantId) {
            $this->modelQueryBuilder->where($tenantField, $requestTenantId);
        }

        // 本公司数据
        $inTenant = Bouncer::is($user)->a(Role::AccessTentant) || Bouncer::can(Role::AccessTentant, $model::class);
        if ($inTenant) {
            // 将 tenant 与 orWhere 包在同一组括号内，避免后续 @filter 的 AND 仅绑定最后一个 OR 分支
            $this->modelQueryBuilder->where(function ($query) use ($tenantField, $userTenantId, $orWhere, $user) {
                $query->where($tenantField, $userTenantId);
                if ($orWhere && is_callable($orWhere)) {
                    $orWhere($query, $user->id);
                }
            });

            return 'access-tenant';
        }

        // 个人数据, 默认
        $actor = true;
        if ($actor) {
            $klass = class_basename(get_class($model));
            if (! empty($tenantField)) {
                $this->modelQueryBuilder->where($tenantField, $userTenantId);
            }

            $policyKlass = '\App\Policies\\' . $klass . 'Policy';
            if (! class_exists($policyKlass)) {
                return null;
            }
            $policy = new $policyKlass();
            if ($policy->accessAll()) {
                return 'access-all';
            }

            // manager 宽授权：在本 tenant 内可见全量（对齐 Track B all_within_tenant）
            $wide = Bouncer::is($user)->a(Role::AccessAll) || Bouncer::can(Role::AccessAll, $model::class);
            if ($wide) {
                return 'access-tenant';
            }

            $actorFields = $policy->getActorUserIdFields();
            $ownerFields = $policy->getOwnerUserIdField();
            $actorFields = array_merge($ownerFields, $actorFields); // 拥有者视为参与者
            if (empty($actorFields)) {
                // 无参与者的字段, 由业务自己管理范围, 此处视为人人可参与
                if ($policy->accessAllWhenEmptyActors()) {
                    return 'access-all';
                }
                $this->modelQueryBuilder->whereRaw('1=4/*access-none*/');

                return 'access-none';
            }
            $this->modelQueryBuilder->where(function ($query) use ($actorFields, $user, $model, $orWhere) {
                foreach ($actorFields as $field) {
                    // 处理关联字段，如 "purchaser.manager"
                    if (str_contains($field, '.')) {
                        [$relation, $relatedField] = explode('.', $field, 2);
                        $query->orWhereHas($relation, function ($q) use ($relatedField, $user) {
                            $q->where($relatedField, $user->id);
                        });
                    } elseif (isset($model->casts[$field]) && $model->casts[$field] == 'array') {
                        // 字段类型为 json 时, 需要特殊处理
                        $query->orWhereJsonContains($field, $user->id);
                    } else {
                        $query->orWhere($field, $user->id);
                    }
                }

                // 增加满足其他条件的个人数据
                if ($orWhere && is_callable($orWhere)) {
                    $orWhere($query, $user->id);
                }
            });

            return 'access-mine';
        }

        // 用户无管理范围授权, 不允许访问
        $this->modelQueryBuilder->whereRaw('1=3/*access-none*/');

        return 'access-none';
    }

    /**
     * @todo M2: multi-language field filtering (translatable deferred).
     */
    protected function applyRequestFilter($request)
    {
        $filter = $request->json('@filter', []);
        if (empty($filter)) {
            return;
        }

        foreach ($filter as $value) {
            if (count($value) < 2) {
                continue;
            }
            $column = array_shift($value);
            $allowFilter = property_exists($this, 'allowFilter') ? $this->allowFilter : [];
            if (! empty($allowFilter) && ! in_array($column, $allowFilter)) {
                \Illuminate\Support\Facades\Log::debug("ignore filter column $column, outof this->allowFilter");
                continue;
            }

            if (count($value) == 1) {
                $comparison = is_array($value[0]) ? 'in' : '=';
                $values = $value[0];
            } else {
                $comparison = array_shift($value);
                $values = array_shift($value);
            }

            $this->builderOp($this->modelQueryBuilder, $column, $comparison, $values);
        }
    }

    protected function builderOp(Builder $query, string $key, string $op, $values)
    {
        if (empty($values)) {
            return; // 空值不用于过滤
        }

        switch ($op) {
            case '>':
            case '>=':
            case '<':
            case '<=':
            case '<>':
            case '!=':
                $query->where($key, $op, $values);
                break;
            case 'eq':
            case 'equal':
            case '=':
                $query->where($key, '=', $values);
                break;
            case 'in':
                $query->whereIn($key, $values);
                break;
            case 'notin':
            case 'not in':
                $query->whereNotIn($key, $values);
                break;
            case 'isnull':
            case 'is null':
                $query->whereNull($key);
                break;
            case 'isnotnull':
            case 'is not null':
            case 'isnot null':
            case 'not null':
                $query->whereNotNull($key);
                break;
            case 'between':
                $query->whereBetween($key, $values);
                break;
            case 'between-column':
            case 'betweenColumn':
            case 'bt-col':
                $query->whereBetweenColumns($key, $values);
                break;
            case '%':
            case 'like':
                $query->where($key, 'like', '%'.$values.'%');
                break;
            case '?': // json contains
            case 'contains': // json contains
                $query->whereJsonContains($key, $values);
                break;
            default:
                \Illuminate\Support\Facades\Log::debug("ignore filter operation {$op}. column $key");
        }
    }

    protected function applyRequestKeywords($request)
    {
        $keywords = $request->json('@keywords', '');
        if (empty($keywords)) {
            return;
        }

        $searchFields = property_exists($this, 'searchFields') ? $this->searchFields : [];
        if (empty($searchFields)) {
            \Illuminate\Support\Facades\Log::debug('searchFields is empty. ignore @keywords filter');

            return;
        }

        $fields = $searchFields;

        $this->modelQueryBuilder->where(function ($query) use ($keywords, $fields) {
            $inputVal = '%'.$keywords.'%';
            foreach ($fields as $field) {
                $query->orWhere($field, 'like', $inputVal);
            }
        });
    }

    protected function applyRequestScope($request)
    {
        $scope = $request->json('@scope', []);
        if (empty($scope)) {
            return;
        }

        foreach ($scope as $name => $params) {
            if (! $this->modelQueryBuilder->hasNamedScope($name)) {
                \Illuminate\Support\Facades\Log::debug("ignore @scope {$name}. not defined");
                continue;
            }

            $this->modelQueryBuilder->scopes([$name => $params]);
        }
    }

    protected function applyRequestedSortColumn($request)
    {
        $order = (array) $request->json('@sort', []);

        // 安全地获取 allowSortBy 属性，如果未定义则使用空数组
        $allowSortBy = property_exists($this, 'allowSortBy') ? $this->allowSortBy : [];

        if (empty($order) && ! empty($allowSortBy)) {
            $order = [current($allowSortBy)];
        }

        if (empty($order)) {
            return;
        }

        foreach ($order as $name) {
            [$field, $asc] = explode(' ', $name . ' ');
            if (empty($asc)) {
                $asc = 'asc';
            }

            if (empty($allowSortBy)) {
                $this->modelQueryBuilder->orderBy($field, $asc);
                continue;
            }
            if (in_array($field, $allowSortBy)) {
                $this->modelQueryBuilder->orderBy($field, $asc);
                continue;
            }
            if (isset($allowSortBy[$field])) {
                $this->modelQueryBuilder->orderBy($allowSortBy[$field], $asc);
                continue;
            }
            \Illuminate\Support\Facades\Log::debug("ignore @sort {$field}. out of allowOrderBy");
        }
    }

    protected function preloadRelation($collection, array $fields)
    {
        $model = $collection->first();
        if (empty($model)) {
            return $collection;
        }

        $methods = method_exists($model, 'getBelongFields') ? $model->getBelongFields() : [];

        foreach ($fields as $field) {
            if (isset($methods[$field])) {
                $collection->loadMissing($methods[$field]);
            }
        }

        return $collection;
    }

    protected function applyRequestedPagination($request, int $total)
    {
        $page = (int) $request->json('@pageNum', 1);
        $pageSize = (int) $request->json('@pageSize', 20);

        $allowPageSize = property_exists($this, 'allowPageSize') ? $this->allowPageSize : [5, 10, 20, 50, 100];
        if ($pageSize < min($allowPageSize)) {
            $pageSize = min($allowPageSize);
        }
        if ($pageSize > max($allowPageSize)) {
            $pageSize = max($allowPageSize);
        }

        $max = (int) ceil($total / $pageSize);
        $page = max($page, 1); // 避免过小
        $offset = ($page - 1) * $pageSize;

        $this->modelQueryBuilder->limit($pageSize)->offset($offset);

        return [
            'total' => $total,
            'pageSize' => $pageSize,
            'pageNum' => $page,
            'current_page' => $page,
            'last_page' => $max,
            'per_page' => $pageSize,
            'from' => $offset,
            'to' => $offset + $pageSize,
        ];
    }

    protected function applyRequestedWith($request)
    {
        $with = (array) $request->json('@with', []);
        if (empty($with)) {
            return;
        }

        // 此用法可能会将敏感字段的泄漏，或敏感的关联表泄漏。对权限进行检查或逻辑上限定
        $allowWith = property_exists($this, 'allowWith') ? $this->allowWith : [];
        foreach ($with as $relation) {
            [$name, $fields] = explode(':', $relation . ':');
            if (! isset($allowWith[$name])) { // 不在 with 白名单
                \Illuminate\Support\Facades\Log::debug("ignore @with {$name}. out of allowWith");
                continue;
            }
            if (! empty($allowWith[$name])) { // 不允许任意字段
                $block = false;
                $fields = explode(',', $fields);
                foreach ($fields as $field) {
                    if (! in_array($field, $allowWith[$name])) {
                        $block = true;
                        break;
                    }
                }
                if ($block) {
                    \Illuminate\Support\Facades\Log::debug("ignore @with {$name}. out of allowWith fields");
                    continue;
                }
            }
            $this->modelQueryBuilder->with($name);
        }

        // with 语法；
        // ['author','contacts'] // 多个关联
        // ['author.contacts'] // 级联
        // ['author:id,name,contacts_id','author.contacts:id,phone'] // 指定字段
    }

    protected function applyRequestedColumns($request)
    {
        $column = (array) $request->json('@column', []);
        $defaultColumns = property_exists($this, 'defaultColumns') ? $this->defaultColumns : ['*'];
        $allowColumns = property_exists($this, 'allowColumns') ? $this->allowColumns : [];

        if (empty($column)) {
            $this->modelQueryBuilder->select($defaultColumns);

            return;
        }
        if (empty($allowColumns)) {
            $this->modelQueryBuilder->select($column);

            return;
        }

        $columns = [];
        // 此用法可能会将敏感字段的泄漏，或敏感的关联表泄漏。对权限进行检查或逻辑上限定
        foreach ($column as $field) {
            $key = array_search($field, $allowColumns, true);
            if ($key === false) {
                \Illuminate\Support\Facades\Log::debug("ignore @column {$field}. out of allowColumns fields");
                continue;
            }
            if (is_int($key)) {
                $columns[] = $field;
                continue;
            }
            $columns[] = "$key as $field"; // 此处可导致返回 stdClass 而不是 Model
        }

        if (empty($columns)) {
            $this->modelQueryBuilder->select($defaultColumns);

            return;
        }

        $this->modelQueryBuilder->select($columns);
    }

    /**
     * Join helper stubs kept as no-ops (realsee: real joins are model-scope
     * concerns; join-driven list fields are deferred to M2).
     */
    protected function applyDefaultJoin()
    {
        // return $productVariant;
    }

    protected function applyJoinForField()
    {
        // return $productVariant;
    }
}
