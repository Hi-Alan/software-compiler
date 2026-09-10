<?php

namespace App\Policies;

use App\Models\Product;
use App\Policies\PolicyBase;

/**
 * Track A Product policy — public master data (accessAll).
 *
 * Same shape as PartnerPolicy: whoever holds the ability may act,
 * regardless of record ownership (no owner/tenant dimension in M1).
 * status is an enum (active|discontinued) — validated at the FormRequest.
 */
class ProductPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = Product::class;
    public const Title = '产品';

    public function abilityNames()
    {
        return [
            'view' => ['name' => '查看'],
            'create' => ['name' => '创建'],
            'update' => ['name' => '编辑'],
            'delete' => ['name' => '删除'],
            'list' => ['name' => '列表'],
        ];
    }

    public function accessAll(): bool
    {
        return true;
    }
}
