<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A Product store validation (C10). Mirrors BIR: sku/name required,
 * unit_price_cents required non-negative, category lookup reference
 * nullable, status enum [active, discontinued] with default active.
 */
class StoreProductRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true; // 授权由 Controller 的 Policy 检查承担（authorize:create）
    }

    public function rules(): array
    {
        return [
            'sku' => ['required', 'string', 'max:60'],
            'name' => ['required', 'string', 'max:100'],
            'unit_price_cents' => ['required', 'integer', 'min:0'],
            'product_category_id' => ['nullable', 'integer'],
            'status' => ['nullable', 'in:active,discontinued'],
        ];
    }
}
