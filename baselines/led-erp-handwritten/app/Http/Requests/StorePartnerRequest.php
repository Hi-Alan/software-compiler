<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A Partner store validation (C10). Mirrors BIR constraints:
 * name required, code unique (BR-09), level in enum vocabulary.
 */
class StorePartnerRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true; // 授权由 Controller 的 Policy 检查承担（authorize:create）
    }

    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:100'],
            'code' => ['nullable', 'string', 'max:40', 'unique:m_partner,code'],
            'level' => ['nullable', 'string', 'in:regular,silver,gold'],
            'phone' => ['nullable', 'string', 'max:40'],
            'region' => ['nullable', 'string', 'max:60'],
        ];
    }
}
