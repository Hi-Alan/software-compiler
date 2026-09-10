<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A Quotation store validation (C10). Mirrors BIR constraints:
 * partner required (reference), quote_no nullable string.
 * owner / state are not client-writable — the controller fills them
 * (owner = current user; state = initial 'draft', BIR lifecycle initial).
 */
class StoreQuotationRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true; // 授权由 Controller 的 Policy 检查承担（authorize:create）
    }

    public function rules(): array
    {
        return [
            'quote_no' => ['nullable', 'string', 'max:60'],
            'partner_id' => ['required', 'integer'],
        ];
    }
}
