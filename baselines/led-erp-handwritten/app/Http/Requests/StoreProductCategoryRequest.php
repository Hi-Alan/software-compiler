<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A ProductCategory store validation (BIR lookup dictionary):
 * name required, sort_order required integer (lookup sort_field),
 * is_sentinel optional boolean (lookup sentinel_field).
 */
class StoreProductCategoryRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:60'],
            'sort_order' => ['required', 'integer'],
            'is_sentinel' => ['nullable', 'boolean'],
        ];
    }
}
