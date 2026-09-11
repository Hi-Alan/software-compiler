<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

class UpdateDeliveryOrderLineRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'product_id' => ['sometimes', 'integer'],
            'shipped_qty' => ['sometimes', 'integer', 'min:1'],
            'seq' => ['nullable', 'integer', 'min:0'],
        ];
    }
}
