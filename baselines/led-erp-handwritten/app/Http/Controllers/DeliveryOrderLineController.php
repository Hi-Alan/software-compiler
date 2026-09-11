<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreDeliveryOrderLineRequest;
use App\Http\Requests\UpdateDeliveryOrderLineRequest;
use App\Models\DeliveryOrder;
use App\Models\DeliveryOrderLine;
use App\Policies\DeliveryOrderLinePolicy;
use App\Policies\DeliveryOrderPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

class DeliveryOrderLineController extends Controller
{
    use ModelList;

    protected $searchFields = [];
    protected $allowPageSize = [5, 10, 20, 50, 100];
    protected $allowFilter = ['delivery_order_id', 'product_id'];
    protected $allowSortBy = ['seq', 'id', 'shipped_qty'];
    protected $allowWith = ['product'];
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = DeliveryOrderLine::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(DeliveryOrderLinePolicy::LIST, DeliveryOrderLine::class);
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
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), DeliveryOrderLine::class);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $result,
            'abilities' => $abilities, 'meta' => $meta, 'error' => null,
        ]);
    }

    public function store(StoreDeliveryOrderLineRequest $request): JsonResponse
    {
        $parent = DeliveryOrder::findOrFail($request->input('delivery_order_id'));
        $this->authorize(DeliveryOrderPolicy::UPDATE, $parent);
        $record = DeliveryOrderLine::create($request->validated());

        return $record
            ? $this->responseStoreSuccess(['record' => $record->refresh()])
            : $this->responseStoreFail();
    }

    public function show(DeliveryOrderLine $deliveryOrderLine, Request $request): JsonResponse
    {
        $this->authorize(DeliveryOrderLinePolicy::VIEW, $deliveryOrderLine);
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $deliveryOrderLine);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $deliveryOrderLine,
            'abilities' => $abilities, 'error' => null,
        ]);
    }

    public function update(UpdateDeliveryOrderLineRequest $request, DeliveryOrderLine $deliveryOrderLine): JsonResponse
    {
        $this->authorize(DeliveryOrderPolicy::UPDATE, $deliveryOrderLine->deliveryOrder);
        $updated = $deliveryOrderLine->update($request->validated());

        return $updated
            ? $this->responseUpdateSuccess(['record' => $deliveryOrderLine->refresh()])
            : $this->responseUpdateFail();
    }

    public function destroy(DeliveryOrderLine $deliveryOrderLine): JsonResponse
    {
        $this->authorize(DeliveryOrderPolicy::UPDATE, $deliveryOrderLine->deliveryOrder);

        return $deliveryOrderLine->delete()
            ? $this->responseDeleteSuccess()
            : $this->responseDeleteFail();
    }
}
