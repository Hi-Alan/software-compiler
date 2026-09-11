<?php

namespace App\Http\Controllers;

use App\Http\Requests\StorePartnerBalanceRequest;
use App\Http\Requests\UpdatePartnerBalanceRequest;
use App\Models\PartnerBalance;
use App\Policies\PartnerBalancePolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

class PartnerBalanceController extends Controller
{
    use ModelList;

    protected $searchFields = [];
    protected $allowPageSize = [5, 10, 20, 50, 100];
    protected $allowFilter = ['partner_id'];
    protected $allowSortBy = ['balance_cents', 'created_at', 'id'];
    protected $allowWith = ['partner'];
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = PartnerBalance::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(PartnerBalancePolicy::LIST, PartnerBalance::class);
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
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), PartnerBalance::class);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $result,
            'abilities' => $abilities, 'meta' => $meta, 'error' => null,
        ]);
    }

    public function store(StorePartnerBalanceRequest $request): JsonResponse
    {
        $this->authorize(PartnerBalancePolicy::CREATE, PartnerBalance::class);
        $record = PartnerBalance::create($request->validated());

        return $record
            ? $this->responseStoreSuccess(['record' => $record->refresh()])
            : $this->responseStoreFail();
    }

    public function show(PartnerBalance $partnerBalance, Request $request): JsonResponse
    {
        $this->authorize(PartnerBalancePolicy::VIEW, $partnerBalance);
        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $partnerBalance);

        return $this->responseDataSuccess([
            'status' => 0, 'message' => '', 'data' => $partnerBalance,
            'abilities' => $abilities, 'error' => null,
        ]);
    }

    public function update(UpdatePartnerBalanceRequest $request, PartnerBalance $partnerBalance): JsonResponse
    {
        $this->authorize(PartnerBalancePolicy::UPDATE, $partnerBalance);
        $updated = $partnerBalance->update($request->validated());

        return $updated
            ? $this->responseUpdateSuccess(['record' => $partnerBalance->refresh()])
            : $this->responseUpdateFail();
    }

    public function destroy(PartnerBalance $partnerBalance): JsonResponse
    {
        $this->authorize(PartnerBalancePolicy::DELETE, $partnerBalance);

        return $partnerBalance->delete()
            ? $this->responseDeleteSuccess()
            : $this->responseDeleteFail();
    }
}
