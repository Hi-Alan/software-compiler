<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A SalesOrder store validation (C10). Mirrors BIR constraints:
 * partner required (reference), order_no nullable string, source_quote
 * nullable reference to a quotation. owner / state are not client-writable —
 * the controller fills them (owner = current user; state = initial 'draft').
 */
class StoreSalesOrderRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true; // 授权由 Controller 的 Policy 检查承担（authorize:create）
    }

    public function rules(): array
    {
        return [
            'order_no' => ['nullable', 'string', 'max:60'],
            'partner_id' => ['required', 'integer'],
            'source_quote_id' => ['nullable', 'integer'],
        ];
    }
}
