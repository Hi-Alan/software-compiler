<?php

namespace App\Policies;

use App\Models\DeliveryOrder;

class DeliveryOrderPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';
    public const SHIP = 'ship';
    public const CONFIRM_DELIVERED = 'confirm_delivered';

    public const ModelClass = DeliveryOrder::class;
    public const Title = '发货单';

    public function abilityNames()
    {
        return [
            'view' => ['name' => '查看'],
            'create' => ['name' => '创建'],
            'update' => ['name' => '编辑'],
            'delete' => ['name' => '删除'],
            'list' => ['name' => '列表'],
            'ship' => ['name' => '发货'],
            'confirm_delivered' => ['name' => '确认送达'],
        ];
    }

    public function abilityLogic()
    {
        return [];
    }

    public function dataRoles(): array
    {
        return [
            [
                'role' => 'owner',
                'field' => 'owner',
                'type' => 'user',
                'title' => '负责人',
            ],
        ];
    }
}
