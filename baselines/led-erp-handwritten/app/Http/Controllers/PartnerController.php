<?php

namespace App\Http\Controllers;

use App\Http\Requests\StorePartnerRequest;
use App\Http\Requests\UpdatePartnerRequest;
use App\Models\Partner;
use App\Models\Tenant;
use App\Policies\PartnerPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

/**
 * Track A Partner controller (realsee PartnerController port, M1-trimmed).
 *
 * List protocol: POST /api/partners with a JSON body carrying `@`-prefixed
 * keys (@pageNum/@pageSize/@sort/@filter/@keywords/@with/@column), served by
 * the apiResource GET index via the `_method=GET` override. Pipeline follows
 * realsee: authorize → modelWithDefaultScope → applyRoleScope →
 * applyDefaultJoin → applyRequestFilter → applyRequestKeywords →
 * applyRequestScope → applyRequestedSortColumn → applyRequestedWith →
 * applyRequestedColumns → count → applyRequestedPagination → get.
 */
class PartnerController extends Controller
{
    use ModelList;

    /** 模糊搜索字段（C1） */
    protected $searchFields = ['name', 'code', 'phone', 'region'];

    /** 分页白名单（C4） */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单（C2） */
    protected $allowFilter = ['level', 'region'];

    /** 排序白名单（C3） */
    protected $allowSortBy = ['name', 'code', 'level', 'created_at', 'updated_at', 'id'];

    /** 关联预加载白名单（C5）— M1 无关联展示需求，留空即可 */
    protected $allowWith = [];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    /**
     * 模型入口，可在此内置固定条件（继承扩展点）。
     */
    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = Partner::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(PartnerPolicy::LIST, Partner::class);

        $this->modelWithDefaultScope($request);
        $this->applyRoleScope($request);
        $this->applyDefaultJoin();
        $this->applyRequestFilter($request);
        $this->applyRequestKeywords($request);
        $this->applyRequestScope($request);
        $this->applyRequestedSortColumn($request);
        $this->applyRequestedWith($request);
        $this->applyRequestedColumns($request);

        $total = $this->modelQueryBuilder->count();

        $meta = $this->applyRequestedPagination($request, $total);
        $result = $this->modelQueryBuilder->get();

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), Partner::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StorePartnerRequest $request): JsonResponse
    {
        $this->authorize(PartnerPolicy::CREATE, Partner::class);

        $data = $request->validated();
        $data['tenant_id'] = $request->user()->tenant_id;
        $record = Partner::create($data);

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record]);
        }

        return $this->responseStoreFail();
    }

    public function show(Partner $partner, Request $request): JsonResponse
    {
        $this->authorize(PartnerPolicy::VIEW, $partner);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $partner);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $partner,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdatePartnerRequest $request, Partner $partner): JsonResponse
    {
        $this->authorize(PartnerPolicy::UPDATE, $partner);

        $updated = $partner->update($request->validated());

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $partner->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(Partner $partner): JsonResponse
    {
        $this->authorize(PartnerPolicy::DELETE, $partner);

        if ($partner->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }
}
