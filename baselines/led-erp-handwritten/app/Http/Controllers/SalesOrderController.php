<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreSalesOrderRequest;
use App\Http\Requests\UpdateSalesOrderRequest;
use App\Models\DeliveryOrder;
use App\Models\DeliveryOrderLine;
use App\Models\SalesOrder;
use App\Policies\DeliveryOrderPolicy;
use App\Policies\SalesOrderPolicy;
use App\Traits\ModelList;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\ValidationException;

/**
 * Track A SalesOrder controller (realsee practice, M1-trimmed).
 *
 * Owner-scoped document + three-state lifecycle (draft → approved |
 * cancelled): state changes ONLY through transition(approve|cancel).
 * approve is direct from draft (unlike Quotation's submit-gated flow).
 *
 * List protocol identical to Partner/Quotation controllers (POST + @body).
 */
class SalesOrderController extends Controller
{
    use ModelList;

    /** 模糊搜索字段 */
    protected $searchFields = ['order_no'];

    /** 分页白名单 */
    protected $allowPageSize = [5, 10, 20, 50, 100];

    /** 字段过滤白名单 */
    protected $allowFilter = ['state', 'owner', 'partner_id'];

    /** 排序白名单 */
    protected $allowSortBy = ['order_no', 'state', 'created_at', 'updated_at', 'id'];

    /** 关联预加载白名单 */
    protected $allowWith = ['partner', 'lines'];

    /** 响应列 */
    protected $defaultColumns = ['*'];

    public function modelWithDefaultScope(Request $request): Builder
    {
        return $this->modelQueryBuilder = SalesOrder::query();
    }

    public function index(Request $request): JsonResponse
    {
        $this->authorize(SalesOrderPolicy::LIST, SalesOrder::class);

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

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), SalesOrder::class);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $result,
            'abilities' => $abilities,
            'meta' => $meta,
            'error' => null,
        ]);
    }

    public function store(StoreSalesOrderRequest $request): JsonResponse
    {
        $this->authorize(SalesOrderPolicy::CREATE, SalesOrder::class);

        $data = $request->validated();
        $data['tenant_id'] = $request->user()->tenant_id;
        $data['owner'] = $request->user()->id;      // 负责人 = 创建者（BIR principal）
        $data['state'] = 'draft';                    // BIR lifecycle initial

        $record = SalesOrder::create($data);

        // A-only AutoCode：order_no 未提供时按规则生成（无规则保持空，不自造单号）
        if (empty($record->order_no)) {
            $code = \App\Models\AutoCodeRule::genCode($record, 'order_no');
            if ($code !== '-no-rule-') {
                $record->update(['order_no' => $code]);
            }
        }

        if (! is_null($record)) {
            return $this->responseStoreSuccess(['record' => $record->refresh()]);
        }

        return $this->responseStoreFail();
    }

    public function show(SalesOrder $salesOrder, Request $request): JsonResponse
    {
        $this->authorize(SalesOrderPolicy::VIEW, $salesOrder);

        $abilities = $this->getFrontEndAbilitiesOf($request->user(), $salesOrder);

        return $this->responseDataSuccess([
            'status' => 0,
            'message' => '',
            'data' => $salesOrder,
            'abilities' => $abilities,
            'error' => null,
        ]);
    }

    public function update(UpdateSalesOrderRequest $request, SalesOrder $salesOrder): JsonResponse
    {
        $this->authorize(SalesOrderPolicy::UPDATE, $salesOrder);

        $data = $request->validated();
        unset($data['tenant_id']);
        $updated = $salesOrder->update($data);

        if ($updated) {
            return $this->responseUpdateSuccess(['record' => $salesOrder->refresh()]);
        }

        return $this->responseUpdateFail();
    }

    public function destroy(SalesOrder $salesOrder): JsonResponse
    {
        $this->authorize(SalesOrderPolicy::DELETE, $salesOrder);

        // master-detail：m_sales_order_line.sales_order_id 带 cascadeOnDelete
        if ($salesOrder->delete()) {
            return $this->responseDeleteSuccess();
        }

        return $this->responseDeleteFail();
    }

    /**
     * Lifecycle transition endpoint（RB-01 / SO-01 / lifecycle C13）.
     * POST /api/sales-orders/{salesOrder}/transitions/{approve|cancel}
     *
     * 三态语义（BIR lifecycle）：
     *   - approve: draft → approved（直达，无需中间态）
     *   - cancel:  draft | approved → cancelled
     * 授权：approve/cancel 均仅 manager 全局 grant（RB-01：sales 越权 403；
     * owner data-role 不含 approve/cancel —— owner 无权审核或取消自己的单）。
     * 状态门：非法 from 态抛 422（授权层只管角色×动作）。
     */
    public function transition(Request $request, SalesOrder $salesOrder, string $action): JsonResponse
    {
        $transitionMap = [
            'approve' => ['from' => 'draft', 'to' => 'approved'],
            'cancel' => ['from' => ['draft', 'approved'], 'to' => 'cancelled'],
        ];

        if (! isset($transitionMap[$action])) {
            throw ValidationException::withMessages([
                'action' => "Unknown lifecycle action: {$action}.",
            ]);
        }

        // 记录级授权：仅 manager 有 approve/cancel grant → sales 403（RB-01）。
        $this->authorize(constant(SalesOrderPolicy::class.'::'.strtoupper($action)), $salesOrder);

        $from = $transitionMap[$action]['from'];
        $allowedFrom = is_array($from) ? $from : [$from];

        if (! in_array($salesOrder->state, $allowedFrom, true)) {
            throw ValidationException::withMessages([
                'state' => "Illegal lifecycle transition: {$salesOrder->state}:{$action}.",
            ]);
        }

        $salesOrder->update(['state' => $transitionMap[$action]['to']]);

        return $this->responseUpdateSuccess(['record' => $salesOrder->refresh()]);
    }

    /**
     * Document-flow derive: approved 订货 → 发货单（整单拷贝行）.
     * POST /api/sales-orders/{salesOrder}/derive/ship_from_order
     */
    public function derive(Request $request, SalesOrder $salesOrder, string $action): JsonResponse
    {
        if ($action !== 'ship_from_order') {
            throw ValidationException::withMessages([
                'action' => "Unknown derive action: {$action}.",
            ]);
        }

        $this->authorize(DeliveryOrderPolicy::CREATE, DeliveryOrder::class);

        return DB::transaction(function () use ($request, $salesOrder) {
            $source = SalesOrder::query()
                ->whereKey($salesOrder->getKey())
                ->lockForUpdate()
                ->firstOrFail();

            if ($source->state !== 'approved') {
                throw ValidationException::withMessages([
                    'state' => 'Source document is not in the required state for derive.',
                ]);
            }

            if (DeliveryOrder::query()->where('sales_order_id', $source->getKey())->exists()) {
                throw ValidationException::withMessages([
                    'action' => 'Document already derived from this source.',
                ]);
            }

            $delivery = DeliveryOrder::create([
                'sales_order_id' => $source->getKey(),
                'partner_id' => $source->partner_id,
                'owner' => $request->user()->id,
                'state' => 'pending',
            ]);

            foreach ($source->lines()->orderBy('id')->get() as $line) {
                DeliveryOrderLine::create([
                    'delivery_order_id' => $delivery->getKey(),
                    'product_id' => $line->product_id,
                    'shipped_qty' => $line->qty,
                    'seq' => $line->seq,
                ]);
            }

            return $this->responseStoreSuccess(['record' => $delivery->fresh(['partner'])]);
        });
    }
}
