<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A Linkman store validation (BIR): name required, partner reference
 * required, phone/email optional, is_primary optional boolean.
 */
class StoreLinkmanRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:60'],
            'phone' => ['nullable', 'string', 'max:40'],
            'email' => ['nullable', 'email', 'max:100'],
            'is_primary' => ['nullable', 'boolean'],
            'partner_id' => ['required', 'integer'],
        ];
    }
}
