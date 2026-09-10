<?php

namespace App\Policies;

use App\Models\ProductCategory;
use App\Policies\PolicyBase;

/**
 * Track A ProductCategory policy — flat lookup dictionary (accessAll).
 *
 * Mirrors BIR lookup pattern (display_field=name, sort_field=sort_order,
 * sentinel_field=is_sentinel): the list endpoint doubles as the lookup
 * source for Product forms, sorted by sort_order.
 */
class ProductCategoryPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = ProductCategory::class;
    public const Title = '产品分类';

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
