<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

class StoreDeliveryOrderLineRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'delivery_order_id' => ['required', 'integer'],
            'product_id' => ['required', 'integer'],
            'shipped_qty' => ['required', 'integer', 'min:1'],
            'seq' => ['nullable', 'integer', 'min:0'],
        ];
    }
}
