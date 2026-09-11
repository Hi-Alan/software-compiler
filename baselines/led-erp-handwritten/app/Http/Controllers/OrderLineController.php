<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreOrderLineRequest;
use App\Http\Requests\UpdateOrderLineRequest;
use App\Models\OrderLine;
use App\Models\SalesOrder;
use App\Policies\OrderLinePolicy;
use App\Policies\SalesOrderPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

/**
 * Track A OrderLine controller (master-detail detail).
 *
 * Lines are maintained through the parent SalesOrder's UPDATE ability:
 *   - store / update / destroy authorize against the parent header
 *     (SalesOrderPolicy::UPDATE) — owner data-role for sales, wide grant
 *     for manager. Keeps the RB-02 ownership invariant on the header.
 *   - index lists lines through ModelList with OrderLinePolicy data scope
 *     (salesOrder.owner) so users only see their own documents' lines.
 *   - line_total_cents is computed server-side (model booted), never
 *     accepted from the request (StoreOrderLineRequest, CM-01).
 */
class OrderLineController extends Controller
{
    use ModelList;

    /** 模糊搜索字段 */
    protected $searchFields = [];

    /** 分页白名单 */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单 */
    protected $allowFilter = ['sales_order_id', 'product_id'];

    /** 排序白名单 */
    protected $allowSortBy = ['seq', 'id', 'qty', 'unit_price_cents'];

    /** 关联预加载白名单 */
    protected $allowWith = ['product'];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = OrderLine::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(OrderLinePolicy::LIST, OrderLine::class);

        $this->modelWithDefaultScope($request);
        $this->applyRoleScope($request); // related data role: salesOrder.owner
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

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), OrderLine::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StoreOrderLineRequest $request): JsonResponse
    {
        // 授权以父订单为准：能改订单头的人才能加行
        $salesOrder = SalesOrder::query()->findOrFail($request->validated('sales_order_id'));
        $this->authorize(SalesOrderPolicy::UPDATE, $salesOrder);

        // master-detail 行序：同单 max(seq)+1（BIR line_order_field: seq）
        $data = $request->validated();
        if (! array_key_exists('seq', $data) || is_null($data['seq'])) {
            $maxSeq = OrderLine::query()
                ->where('sales_order_id', $salesOrder->id)
                ->max('seq');
            $data['seq'] = is_null($maxSeq) ? 1 : $maxSeq + 1;
        }

        $data['tenant_id'] = $salesOrder->tenant_id;
        // computed line_total_cents 由模型 booted 计算
        $record = OrderLine::create($data);

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record->refresh()]);
        }

        return $this->responseStoreFail();
    }

    public function show(OrderLine $orderLine, Request $request): JsonResponse
    {
        // 父订单可见性即行可见性
        $this->authorize(SalesOrderPolicy::VIEW, $orderLine->salesOrder);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $orderLine->salesOrder);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $orderLine,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdateOrderLineRequest $request, OrderLine $orderLine): JsonResponse
    {
        $this->authorize(SalesOrderPolicy::UPDATE, $orderLine->salesOrder);

        $updated = $orderLine->update($request->validated());

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $orderLine->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(OrderLine $orderLine): JsonResponse
    {
        $this->authorize(SalesOrderPolicy::UPDATE, $orderLine->salesOrder);

        if ($orderLine->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }
}
