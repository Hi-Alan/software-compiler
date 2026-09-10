<?php

namespace App\Policies;

use App\Models\Linkman;
use App\Policies\PolicyBase;

/**
 * Track A Linkman policy — public master data (accessAll).
 */
class LinkmanPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = Linkman::class;
    public const Title = '联系人';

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
