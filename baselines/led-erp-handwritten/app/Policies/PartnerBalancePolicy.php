<?php

namespace App\Policies;

use App\Models\PartnerBalance;

class PartnerBalancePolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = PartnerBalance::class;
    public const Title = '经销商余额';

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

    public function accessAll(): bool
    {
        return true;
    }
}
