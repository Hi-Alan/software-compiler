<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

class UpdatePartnerBalanceRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'partner_id' => ['sometimes', 'integer'],
            'balance_cents' => ['sometimes', 'integer', 'min:0'],
            'credit_limit_cents' => ['nullable', 'integer', 'min:0'],
        ];
    }
}
