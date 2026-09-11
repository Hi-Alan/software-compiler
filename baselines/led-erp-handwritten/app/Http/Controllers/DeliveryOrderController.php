<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreDeliveryOrderRequest;
use App\Http\Requests\UpdateDeliveryOrderRequest;
use App\Models\DeliveryOrder;
use App\Policies\DeliveryOrderPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Validation\ValidationException;

class DeliveryOrderController extends Controller
{
    use ModelList;

    protected $searchFields = ['delivery_no', 'tracking_no'];
    protected $allowPageSize = [5, 10, 20, 50, 100];
    protected $allowFilter = ['state', 'owner', 'partner_id', 'sales_order_id'];
    protected $allowSortBy = ['delivery_no', 'state', 'created_at', 'updated_at', 'id'];
    protected $allowWith = ['partner', 'salesOrder', 'lines'];
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = DeliveryOrder::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(DeliveryOrderPolicy::LIST, DeliveryOrder::class);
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
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), DeliveryOrder::class);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $result,
            'abilities' => $abilities, 'meta' => $meta, 'error' => null,
        ]);
    }

    public function store(StoreDeliveryOrderRequest $request): JsonResponse
    {
        $this->authorize(DeliveryOrderPolicy::CREATE, DeliveryOrder::class);
        $data = $request->validated();
        $data['owner'] = $request->user()->id;
        $data['state'] = 'pending';
        $record = DeliveryOrder::create($data);

        return $record
            ? $this->responseStoreSuccess(['record' => $record->refresh()])
            : $this->responseStoreFail();
    }

    public function show(DeliveryOrder $deliveryOrder, Request $request): JsonResponse
    {
        $this->authorize(DeliveryOrderPolicy::VIEW, $deliveryOrder);
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $deliveryOrder);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $deliveryOrder,
            'abilities' => $abilities, 'error' => null,
        ]);
    }

    public function update(UpdateDeliveryOrderRequest $request, DeliveryOrder $deliveryOrder): JsonResponse
    {
        $this->authorize(DeliveryOrderPolicy::UPDATE, $deliveryOrder);
        $updated = $deliveryOrder->update($request->validated());

        return $updated
            ? $this->responseUpdateSuccess(['record' => $deliveryOrder->refresh()])
            : $this->responseUpdateFail();
    }

    public function destroy(DeliveryOrder $deliveryOrder): JsonResponse
    {
        $this->authorize(DeliveryOrderPolicy::DELETE, $deliveryOrder);

        return $deliveryOrder->delete()
            ? $this->responseDeleteSuccess()
            : $this->responseDeleteFail();
    }

    public function transition(Request $request, DeliveryOrder $deliveryOrder, string $action): JsonResponse
    {
        $transitionMap = [
            'ship' => ['from' => 'pending', 'to' => 'shipped'],
            'confirm_delivered' => ['from' => 'shipped', 'to' => 'delivered'],
        ];

        if (! isset($transitionMap[$action])) {
            throw ValidationException::withMessages([
                'action' => "Unknown lifecycle action: {$action}.",
            ]);
        }

        $ability = $action === 'confirm_delivered' ? DeliveryOrderPolicy::CONFIRM_DELIVERED : DeliveryOrderPolicy::SHIP;
        $this->authorize($ability, $deliveryOrder);

        $allowedFrom = [$transitionMap[$action]['from']];
        if (! in_array($deliveryOrder->state, $allowedFrom, true)) {
            throw ValidationException::withMessages([
                'state' => "Illegal lifecycle transition: {$deliveryOrder->state}:{$action}.",
            ]);
        }

        $deliveryOrder->update(['state' => $transitionMap[$action]['to']]);

        return $this->responseUpdateSuccess(['record' => $deliveryOrder->refresh()]);
    }
}
