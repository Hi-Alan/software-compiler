<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A OrderLine store validation (C10). Mirrors BIR constraints:
 * sales_order (master) required, product required, qty required (qty > 0),
 * unit_price_cents required and non-negative. line_total_cents is computed
 * (qty × unit_price_cents) — CM-01: submitting it must fail validation
 * (read-only computed field).
 */
class StoreOrderLineRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true; // 授权由 Controller 承担（父单 UPDATE）
    }

    public function rules(): array
    {
        return [
            'sales_order_id' => ['required', 'integer'],
            'product_id' => ['required', 'integer'],
            'qty' => ['required', 'integer', 'min:1'],
            'unit_price_cents' => ['required', 'integer', 'min:0'],
            'seq' => ['nullable', 'integer', 'min:0'],
            // computed 字段只读：提交即拒绝（CM-01 → 422）
            'line_total_cents' => ['prohibited'],
        ];
    }
}
