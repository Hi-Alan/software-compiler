<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreQuotationRequest;
use App\Http\Requests\UpdateQuotationRequest;
use App\Models\Quotation;
use App\Models\User;
use App\Policies\QuotationPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Validation\ValidationException;

/**
 * Track A Quotation controller (realsee practice, M1-trimmed).
 *
 * Owner-scoped document + lifecycle state machine:
 *   - store fills owner = current user and state = initial 'draft'.
 *   - state changes ONLY through transition(submit|approve|cancel), gated by
 *     QuotationPolicy abilityLogic (lifecycle table) + record-level authorize
 *     (owner data-role for sales; wide grant for manager).
 *   - line maintenance happens on QuotationLineController (master-detail).
 *
 * List protocol identical to PartnerController (POST + @body, see ModelList).
 */
class QuotationController extends Controller
{
    use ModelList;

    /** 模糊搜索字段 */
    protected $searchFields = ['quote_no'];

    /** 分页白名单 */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单 */
    protected $allowFilter = ['state', 'owner', 'partner_id'];

    /** 排序白名单 */
    protected $allowSortBy = ['quote_no', 'state', 'created_at', 'updated_at', 'id'];

    /** 关联预加载白名单 */
    protected $allowWith = ['partner', 'lines'];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = Quotation::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(QuotationPolicy::LIST, Quotation::class);

        $this->modelWithDefaultScope($request);
        $this->applyRoleScope($request); // sales → owner scope；manager → access-all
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

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), Quotation::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StoreQuotationRequest $request): JsonResponse
    {
        $this->authorize(QuotationPolicy::CREATE, Quotation::class);

        $data = $request->validated();
        $data['owner'] = $request->user()->id;      // 负责人 = 创建者（BIR principal）
        $data['state'] = 'draft';                    // BIR lifecycle initial

        $record = Quotation::create($data);

        // A-only AutoCode：quote_no 未提供时按规则生成（无规则保持空，不自造单号）
        if (empty($record->quote_no)) {
            $code = \App\Models\AutoCodeRule::genCode($record, 'quote_no');
            if ($code !== '-no-rule-') {
                $record->update(['quote_no' => $code]);
            }
        }

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record->refresh()]);
        }

        return $this->responseStoreFail();
    }

    public function show(Quotation $quotation, Request $request): JsonResponse
    {
        $this->authorize(QuotationPolicy::VIEW, $quotation);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $quotation);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $quotation,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdateQuotationRequest $request, Quotation $quotation): JsonResponse
    {
        $this->authorize(QuotationPolicy::UPDATE, $quotation);

        $updated = $quotation->update($request->validated());

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $quotation->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(Quotation $quotation): JsonResponse
    {
        $this->authorize(QuotationPolicy::DELETE, $quotation);

        // master-detail：m_quotation_line.quotation_id 带 cascadeOnDelete（QA-01）
        if ($quotation->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }

    /**
     * Lifecycle transition endpoint（RB-01 / lifecycle C13）.
     * POST /api/quotations/{quotation}/transitions/{submit|approve|cancel}
     *
     * 授权（Policy）：approve 仅 manager（sales 全局与 owner data role 均无
     * approve grant）；submit/cancel owner 本人或 manager。
     * 状态门（abilityLogic）：submit 仅 draft、approve 仅 pending_approval、
     * cancel 限 draft/pending_approval/approved —— 非法转移抛 422。
     */
    public function transition(Request $request, Quotation $quotation, string $action): JsonResponse
    {
        $transitionMap = [
            'submit' => ['from' => 'draft', 'to' => 'pending_approval'],
            'approve' => ['from' => 'pending_approval', 'to' => 'approved'],
            'cancel' => ['from' => ['draft', 'pending_approval', 'approved'], 'to' => 'cancelled'],
        ];

        if (! isset($transitionMap[$action])) {
            throw ValidationException::withMessages([
                'action' => "Unknown lifecycle action: {$action}.",
            ]);
        }

        // 记录级授权：manager（全局 grant）或 owner（data role）可执行；
        // sales 尝试 approve 时无 grant → 403（RB-01）。
        $this->authorize(constant(QuotationPolicy::class.'::'.strtoupper($action)), $quotation);

        $from = $transitionMap[$action]['from'];
        $allowedFrom = is_array($from) ? $from : [$from];

        if (! in_array($quotation->state, $allowedFrom, true)) {
            throw ValidationException::withMessages([
                'state' => "Illegal lifecycle transition: {$quotation->state}:{$action}.",
            ]);
        }

        $quotation->update(['state' => $transitionMap[$action]['to']]);

        return $this->responseUpdateSuccess(['record' => $quotation->refresh()]);
    }
}
