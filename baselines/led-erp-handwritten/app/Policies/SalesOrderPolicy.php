<?php

namespace App\Policies;

use App\Models\SalesOrder;
use App\Policies\PolicyBase;

/**
 * Track A SalesOrder policy (owner-scoped business document).
 *
 * Same M1 authorization model as QuotationPolicy, with the three-state
 * vocabulary (draft → approved | cancelled):
 *   - `sales` global role is granted ONLY class-level actions (list/create).
 *     Owner-sensitive actions (view / update / delete / cancel) resolve
 *     through the OWNER data-role `sales-order--owner` — a sales user acting
 *     on somebody else's order is denied by the data-role machinery (RB-02).
 *     approve is deliberately NOT on the owner role: only `manager` holds it
 *     (RB-01: sales trying to approve → 403).
 *   - `manager` global role is granted every action (wide grant).
 *   - lifecycle state machine lives in the transition endpoint's allowedFrom
 *     table (approve: draft→approved direct; cancel: draft|approved→cancelled)
 *     — authorization layer only checks role × action (Track B semantics).
 */
class SalesOrderPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';
    public const APPROVE = 'approve';
    public const CANCEL = 'cancel';

    public const ModelClass = SalesOrder::class;
    public const Title = '销售订单';

    public function abilityNames()
    {
        return [
            'view' => ['name' => '查看'],
            'create' => ['name' => '创建'],
            'update' => ['name' => '编辑'],
            'delete' => ['name' => '删除'],
            'list' => ['name' => '列表'],
            'approve' => ['name' => '审核'],
            'cancel' => ['name' => '取消'],
        ];
    }

    public function abilityLogic()
    {
        // 状态机不在授权层（与 Track B 语义对齐）：转移合法性由
        // transition 端点的 allowedFrom 表承担 → 422。
        return [];
    }

    /**
     * Owner data-role: 订单记录 owner == 当前用户 → sales-order--owner 角色。
     * getActorUserIdFields() 自动投影到 applyRoleScope 的列表 owner 过滤
     * （RB-03：sales 只见本人订单；manager 持 AccessAll 全量）。
     */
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
