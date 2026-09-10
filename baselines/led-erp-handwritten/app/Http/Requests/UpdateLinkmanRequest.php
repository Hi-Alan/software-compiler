<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * Track A Linkman update validation — same constraints as store.
 */
class UpdateLinkmanRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        return [
            'name' => ['sometimes', 'required', 'string', 'max:60'],
            'phone' => ['nullable', 'string', 'max:40'],
            'email' => ['nullable', 'email', 'max:100'],
            'is_primary' => ['nullable', 'boolean'],
            'partner_id' => ['sometimes', 'required', 'integer'],
        ];
    }
}
