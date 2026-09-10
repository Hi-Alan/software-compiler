<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A QuotationLine update validation — same business constraints as
 * store; computed line_total_cents stays read-only (CM-01).
 */
class UpdateQuotationLineRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'quotation_id' => ['sometimes', 'required', 'integer'],
            'product_id' => ['sometimes', 'required', 'integer'],
            'qty' => ['sometimes', 'required', 'integer', 'min:1'],
            'unit_price_cents' => ['sometimes', 'required', 'integer', 'min:0'],
            'seq' => ['nullable', 'integer', 'min:0'],
            'line_total_cents' => ['prohibited'],
        ];
    }
}
