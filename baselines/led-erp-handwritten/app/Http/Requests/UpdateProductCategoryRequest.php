<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A ProductCategory update validation — same constraints as store.
 */
class UpdateProductCategoryRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'name' => ['sometimes', 'required', 'string', 'max:60'],
            'sort_order' => ['sometimes', 'required', 'integer'],
            'is_sentinel' => ['nullable', 'boolean'],
        ];
    }
}
