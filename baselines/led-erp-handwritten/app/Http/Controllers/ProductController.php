<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreProductRequest;
use App\Http\Requests\UpdateProductRequest;
use App\Models\Product;
use App\Policies\ProductPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

/**
 * Track A Product controller — public master data (accessAll).
 * List protocol identical to PartnerController (POST + @body).
 */
class ProductController extends Controller
{
    use ModelList;

    /** 模糊搜索字段 */
    protected $searchFields = ['sku', 'name'];

    /** 分页白名单 */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单 */
    protected $allowFilter = ['product_category_id', 'status'];

    /** 排序白名单 */
    protected $allowSortBy = ['sku', 'name', 'unit_price_cents', 'created_at', 'updated_at', 'id'];

    /** 关联预加载白名单 */
    protected $allowWith = ['category'];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = Product::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(ProductPolicy::LIST, Product::class);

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

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), Product::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StoreProductRequest $request): JsonResponse
    {
        $this->authorize(ProductPolicy::CREATE, Product::class);

        $record = Product::create($request->validated());

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record->refresh()]);
        }

        return $this->responseStoreFail();
    }

    public function show(Product $product, Request $request): JsonResponse
    {
        $this->authorize(ProductPolicy::VIEW, $product);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $product);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $product,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdateProductRequest $request, Product $product): JsonResponse
    {
        $this->authorize(ProductPolicy::UPDATE, $product);

        $updated = $product->update($request->validated());

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $product->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(Product $product): JsonResponse
    {
        $this->authorize(ProductPolicy::DELETE, $product);

        if ($product->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }
}
