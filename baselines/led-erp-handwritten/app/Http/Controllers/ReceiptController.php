<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreReceiptRequest;
use App\Http\Requests\UpdateReceiptRequest;
use App\Models\Receipt;
use App\Models\SalesOrder;
use App\Policies\ReceiptPolicy;
use App\Services\PartnerBalanceService;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\ValidationException;

class ReceiptController extends Controller
{
    use ModelList;

    protected $searchFields = ['receipt_no'];
    protected $allowPageSize = [5, 10, 20, 50, 100];
    protected $allowFilter = ['state', 'operator', 'partner_id', 'sales_order_id'];
    protected $allowSortBy = ['receipt_no', 'state', 'amount_cents', 'created_at', 'id'];
    protected $allowWith = ['partner', 'salesOrder'];
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = Receipt::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(ReceiptPolicy::LIST, Receipt::class);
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
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), Receipt::class);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $result,
            'abilities' => $abilities, 'meta' => $meta, 'error' => null,
        ]);
    }

    public function store(StoreReceiptRequest $request): JsonResponse
    {
        $this->authorize(ReceiptPolicy::CREATE, Receipt::class);
        $data = $request->validated();
        $data['operator'] = $request->user()->id;
        $data['state'] = 'pending';
        $record = Receipt::create($data);

        return $record
            ? $this->responseStoreSuccess(['record' => $record->refresh()])
            : $this->responseStoreFail();
    }

    public function show(Receipt $receipt, Request $request): JsonResponse
    {
        $this->authorize(ReceiptPolicy::VIEW, $receipt);
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $receipt);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $receipt,
            'abilities' => $abilities, 'error' => null,
        ]);
    }

    public function update(UpdateReceiptRequest $request, Receipt $receipt): JsonResponse
    {
        $this->authorize(ReceiptPolicy::UPDATE, $receipt);
        $updated = $receipt->update($request->validated());

        return $updated
            ? $this->responseUpdateSuccess(['record' => $receipt->refresh()])
            : $this->responseUpdateFail();
    }

    public function destroy(Receipt $receipt): JsonResponse
    {
        $this->authorize(ReceiptPolicy::DELETE, $receipt);

        return $receipt->delete()
            ? $this->responseDeleteSuccess()
            : $this->responseDeleteFail();
    }

    public function transition(Request $request, Receipt $receipt, string $action): JsonResponse
    {
        if ($action !== 'complete') {
            throw ValidationException::withMessages([
                'action' => "Unknown lifecycle action: {$action}.",
            ]);
        }

        $this->authorize(ReceiptPolicy::COMPLETE, $receipt);

        if ($receipt->state !== 'pending') {
            throw ValidationException::withMessages([
                'state' => "Illegal lifecycle transition: {$receipt->state}:{$action}.",
            ]);
        }

        DB::transaction(function () use ($receipt) {
            $receipt->update(['state' => 'completed']);

            if ($receipt->sales_order_id) {
                $order = SalesOrder::lockForUpdate()->find($receipt->sales_order_id);
                if ($order) {
                    $order->increment('received_cents', $receipt->amount_cents);
                }
            } else {
                app(PartnerBalanceService::class)->addBalanceAmount(
                    $receipt->partner_id,
                    $receipt->amount_cents
                );
            }
        });

        return $this->responseUpdateSuccess(['record' => $receipt->refresh()]);
    }
}
