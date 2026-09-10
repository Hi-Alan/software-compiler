<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A Product update validation — same business constraints as store.
 */
class UpdateProductRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'sku' => ['sometimes', 'required', 'string', 'max:60'],
            'name' => ['sometimes', 'required', 'string', 'max:100'],
            'unit_price_cents' => ['sometimes', 'required', 'integer', 'min:0'],
            'product_category_id' => ['nullable', 'integer'],
            'status' => ['nullable', 'in:active,discontinued'],
        ];
    }
}
