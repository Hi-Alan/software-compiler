<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

class StoreReceiptRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'receipt_no' => ['nullable', 'string', 'max:40'],
            'sales_order_id' => ['required', 'integer'],
            'partner_id' => ['required', 'integer'],
            'amount_cents' => ['required', 'integer', 'min:1'],
            'payment_method' => ['required', 'string', 'max:40'],
        ];
    }
}
