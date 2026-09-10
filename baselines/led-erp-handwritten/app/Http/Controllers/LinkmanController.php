<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreLinkmanRequest;
use App\Http\Requests\UpdateLinkmanRequest;
use App\Models\Linkman;
use App\Policies\LinkmanPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

/**
 * Track A Linkman controller — public master data (accessAll) with a
 * required parent reference to Partner. List protocol identical to
 * PartnerController (POST + @body).
 */
class LinkmanController extends Controller
{
    use ModelList;

    /** 模糊搜索字段 */
    protected $searchFields = ['name', 'phone', 'email'];

    /** 分页白名单 */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单 */
    protected $allowFilter = ['partner_id', 'is_primary'];

    /** 排序白名单 */
    protected $allowSortBy = ['name', 'is_primary', 'created_at', 'updated_at', 'id'];

    /** 关联预加载白名单 */
    protected $allowWith = ['partner'];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = Linkman::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(LinkmanPolicy::LIST, Linkman::class);

        $this->modelWithDefaultScope($request);
        $this->applyRoleScope($request); // accessAll 短路（公共主档）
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

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), Linkman::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StoreLinkmanRequest $request): JsonResponse
    {
        $this->authorize(LinkmanPolicy::CREATE, Linkman::class);

        $record = Linkman::create($request->validated());

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record->refresh()]);
        }

        return $this->responseStoreFail();
    }

    public function show(Linkman $linkman, Request $request): JsonResponse
    {
        $this->authorize(LinkmanPolicy::VIEW, $linkman);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $linkman);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $linkman,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdateLinkmanRequest $request, Linkman $linkman): JsonResponse
    {
        $this->authorize(LinkmanPolicy::UPDATE, $linkman);

        $updated = $linkman->update($request->validated());

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $linkman->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(Linkman $linkman): JsonResponse
    {
        $this->authorize(LinkmanPolicy::DELETE, $linkman);

        if ($linkman->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }
}
