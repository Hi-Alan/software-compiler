<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A SalesOrder update validation. Owner-scoped document: a sales user
 * may only update own drafts (RB-02 enforced by policy); state transitions
 * happen exclusively through the lifecycle transition endpoint, so `state`
 * is not client-writable here.
 */
class UpdateSalesOrderRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true; // 授权由 Controller 的 Policy 检查承担（authorize:update）
    }

    public function rules(): array
    {
        return [
            'order_no' => ['nullable', 'string', 'max:60'],
            'partner_id' => ['sometimes', 'required', 'integer'],
            'source_quote_id' => ['nullable', 'integer'],
        ];
    }
}
