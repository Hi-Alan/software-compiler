<?php

namespace App\Policies;

use App\Models\OrderLine;
use App\Policies\PolicyBase;

/**
 * Track A OrderLine policy — master-detail detail record.
 *
 * A line has no owner column: its data scope is inherited from the parent
 * SalesOrder through relatedDataRoles (salesOrder.owner) — keep
 * applyRoleScope/list filtering consistent with RB-03 (a sales user only
 * sees lines under their own orders).
 *
 * Line create/update/delete are authorized at the controller level against
 * the parent SalesOrder's UPDATE ability (owner data-role / manager wide
 * grant). Class-level `list` is granted to both roles in the seeder.
 */
class OrderLinePolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = OrderLine::class;
    public const Title = '订单行';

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

    public function relatedDataRoles(): array
    {
        // 行的数据范围 = 所属订单的负责人（salesOrder.owner）
        return [
            [
                'title' => '所属订单',
                'policy' => SalesOrderPolicy::class,
                'belongsTo' => 'salesOrder',
            ],
        ];
    }
}
