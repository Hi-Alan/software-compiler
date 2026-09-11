<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

class UpdateReceiptRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'receipt_no' => ['nullable', 'string', 'max:40'],
            'sales_order_id' => ['sometimes', 'integer'],
            'partner_id' => ['sometimes', 'integer'],
            'amount_cents' => ['sometimes', 'integer', 'min:1'],
            'payment_method' => ['sometimes', 'string', 'max:40'],
        ];
    }
}
