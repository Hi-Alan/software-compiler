<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreProductCategoryRequest;
use App\Http\Requests\UpdateProductCategoryRequest;
use App\Models\ProductCategory;
use App\Policies\ProductCategoryPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

/**
 * Track A ProductCategory controller — flat lookup dictionary (accessAll).
 *
 * List doubles as the lookup source for Product forms: default sort by
 * sort_order (BIR lookup sort_field). List protocol identical to
 * PartnerController (POST + @body).
 */
class ProductCategoryController extends Controller
{
    use ModelList;

    /** 模糊搜索字段 */
    protected $searchFields = ['name'];

    /** 分页白名单 */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单 */
    protected $allowFilter = ['is_sentinel'];

    /** 排序白名单 */
    protected $allowSortBy = ['sort_order', 'name', 'created_at', 'id'];

    /** 关联预加载白名单 */
    protected $allowWith = [];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = ProductCategory::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(ProductCategoryPolicy::LIST, ProductCategory::class);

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

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), ProductCategory::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StoreProductCategoryRequest $request): JsonResponse
    {
        $this->authorize(ProductCategoryPolicy::CREATE, ProductCategory::class);

        $record = ProductCategory::create($request->validated());

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record->refresh()]);
        }

        return $this->responseStoreFail();
    }

    public function show(ProductCategory $productCategory, Request $request): JsonResponse
    {
        $this->authorize(ProductCategoryPolicy::VIEW, $productCategory);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $productCategory);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $productCategory,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdateProductCategoryRequest $request, ProductCategory $productCategory): JsonResponse
    {
        $this->authorize(ProductCategoryPolicy::UPDATE, $productCategory);

        $updated = $productCategory->update($request->validated());

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $productCategory->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(ProductCategory $productCategory): JsonResponse
    {
        $this->authorize(ProductCategoryPolicy::DELETE, $productCategory);

        if ($productCategory->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }
}
