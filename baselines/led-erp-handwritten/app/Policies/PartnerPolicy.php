<?php

namespace App\Policies;

use App\Models\Partner;
use App\Policies\PolicyBase;

/**
 * Track A Partner policy (realsee PartnerPolicy port, M1-trimmed).
 *
 * Partner is public master data: accessAll() === true, so the ModelList
 * applyRoleScope short-circuits to access-all (no tenant/owner dimension in
 * M1). Authorization is role×ability only (C12): whoever holds the ability
 * on Partner may act, regardless of the record owner.
 *
 * Business-condition gates (abilityLogic) and data roles are declared but
 * empty in M1 — they activate on Quotation/SalesOrder (owner + lifecycle).
 */
class PartnerPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';

    public const ModelClass = Partner::class;
    public const Title = '经销商';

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
        // 公共主档数据：列表/详情不做 owner/tenant 过滤
        return true;
    }
}
