<?php

namespace App\Policies;

use App\Models\QuotationLine;
use App\Policies\PolicyBase;

/**
 * Track A QuotationLine policy — master-detail detail record.
 *
 * A line has no owner column of its own: its data scope is inherited from
 * the parent Quotation through relatedDataRoles (quotation.owner). This
 * keeps applyRoleScope/list filtering consistent with RB-03 semantics
 * (a sales user only sees lines under their own quotations).
 *
 * Line create/update/delete are authorized at the controller level against
 * the parent Quotation's UPDATE ability (owner data-role / manager wide
 * grant) — modifying a detail row IS modifying the header document.
 * Class-level `list` is granted to both roles in the seeder.
 */
class QuotationLinePolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = QuotationLine::class;
    public const Title = '报价行';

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
        // 行的数据范围 = 所属报价单的负责人（quotation.owner）
        return [
            [
                'title' => '所属报价单',
                'policy' => QuotationPolicy::class,
                'belongsTo' => 'quotation',
            ],
        ];
    }
}
