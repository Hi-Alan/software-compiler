<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

class StorePartnerBalanceRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'partner_id' => ['required', 'integer', 'unique:m_partner_balance,partner_id'],
            'balance_cents' => ['required', 'integer', 'min:0'],
            'credit_limit_cents' => ['nullable', 'integer', 'min:0'],
        ];
    }
}
