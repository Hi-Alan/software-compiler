<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreQuotationLineRequest;
use App\Http\Requests\UpdateQuotationLineRequest;
use App\Models\Quotation;
use App\Models\QuotationLine;
use App\Policies\QuotationLinePolicy;
use App\Policies\QuotationPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

/**
 * Track A QuotationLine controller (master-detail detail).
 *
 * Lines are maintained through the parent Quotation's UPDATE ability:
 *   - store / update / destroy authorize against the parent header
 *     (QuotationPolicy::UPDATE) — owner data-role for sales, wide grant for
 *     manager. This keeps the RB-02 ownership invariant on the header.
 *   - index lists lines through ModelList with QuotationLinePolicy data
 *     scope (quotation.owner) so users only ever see their own documents'
 *     lines.
 *   - line_total_cents is computed server-side (model booted), never
 *     accepted from the request (StoreQuotationLineRequest, CM-01).
 */
class QuotationLineController extends Controller
{
    use ModelList;

    /** 模糊搜索字段 */
    protected $searchFields = [];

    /** 分页白名单 */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单 */
    protected $allowFilter = ['quotation_id', 'product_id'];

    /** 排序白名单 */
    protected $allowSortBy = ['seq', 'id', 'qty', 'unit_price_cents'];

    /** 关联预加载白名单 */
    protected $allowWith = ['product'];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = QuotationLine::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(QuotationLinePolicy::LIST, QuotationLine::class);

        $this->modelWithDefaultScope($request);
        $this->applyRoleScope($request); // related data role: quotation.owner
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

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), QuotationLine::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StoreQuotationLineRequest $request): JsonResponse
    {
        // 授权以父报价单为准：能改报价头的人才能加行
        $quotation = Quotation::query()->findOrFail($request->validated('quotation_id'));
        $this->authorize(QuotationPolicy::UPDATE, $quotation);

        // master-detail 行序：同单 max(seq)+1（BIR line_order_field: seq）
        $data = $request->validated();
        if (! array_key_exists('seq', $data) || is_null($data['seq'])) {
            $maxSeq = QuotationLine::query()
                ->where('quotation_id', $quotation->id)
                ->max('seq');
            $data['seq'] = is_null($maxSeq) ? 1 : $maxSeq + 1;
        }

        // computed line_total_cents 由模型 booted 计算
        $record = QuotationLine::create($data);

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record->refresh()]);
        }

        return $this->responseStoreFail();
    }

    public function show(QuotationLine $quotationLine, Request $request): JsonResponse
    {
        // 父报价可见性即行可见性
        $this->authorize(QuotationPolicy::VIEW, $quotationLine->quotation);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $quotationLine->quotation);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $quotationLine,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdateQuotationLineRequest $request, QuotationLine $quotationLine): JsonResponse
    {
        $this->authorize(QuotationPolicy::UPDATE, $quotationLine->quotation);

        $updated = $quotationLine->update($request->validated());

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $quotationLine->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(QuotationLine $quotationLine): JsonResponse
    {
        $this->authorize(QuotationPolicy::UPDATE, $quotationLine->quotation);

        if ($quotationLine->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }
}
