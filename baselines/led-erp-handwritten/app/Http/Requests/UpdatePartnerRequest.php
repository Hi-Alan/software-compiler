<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

/**
 * Track A Partner update validation (C10).
 */
class UpdatePartnerRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true; // Controller Policy 检查承担
    }

    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:100'],
            'code' => [
                'nullable', 'string', 'max:40',
                Rule::unique('m_partner', 'code')->ignore($this->route('partner')),
            ],
            'level' => ['nullable', 'string', 'in:regular,silver,gold'],
            'phone' => ['nullable', 'string', 'max:40'],
            'region' => ['nullable', 'string', 'max:60'],
        ];
    }
}
