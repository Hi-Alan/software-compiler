<?php

namespace App\Policies;

use App\Models\Receipt;

class ReceiptPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';
    public const COMPLETE = 'complete';

    public const ModelClass = Receipt::class;
    public const Title = '收款单';

    public function abilityNames()
    {
        return [
            'view' => ['name' => '查看'],
            'create' => ['name' => '创建'],
            'update' => ['name' => '编辑'],
            'delete' => ['name' => '删除'],
            'list' => ['name' => '列表'],
            'complete' => ['name' => '确认收款'],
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
                'field' => 'operator',
                'type' => 'user',
                'title' => '操作员',
            ],
        ];
    }
}
