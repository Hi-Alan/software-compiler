<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

class UpdateDeliveryOrderRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'delivery_no' => ['nullable', 'string', 'max:40'],
            'sales_order_id' => ['sometimes', 'integer'],
            'partner_id' => ['sometimes', 'integer'],
            'carrier' => ['nullable', 'string', 'max:60'],
            'tracking_no' => ['nullable', 'string', 'max:60'],
        ];
    }
}
