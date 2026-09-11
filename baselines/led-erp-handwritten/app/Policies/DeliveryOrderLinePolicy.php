<?php

namespace App\Policies;

use App\Models\DeliveryOrderLine;

class DeliveryOrderLinePolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = DeliveryOrderLine::class;
    public const Title = '发货行';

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

    public function abilityLogic()
    {
        return [];
    }

    public function relatedDataRoles(): array
    {
        return [
            [
                'role' => 'owner',
                'field' => 'deliveryOrder.owner',
                'type' => 'user',
                'title' => '发货单负责人',
            ],
        ];
    }
}
