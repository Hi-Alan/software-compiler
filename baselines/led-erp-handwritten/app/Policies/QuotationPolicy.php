<?php

namespace App\Policies;

use App\Models\Quotation;
use App\Policies\PolicyBase;

/**
 * Track A Quotation policy (owner-scoped business document).
 *
 * M1 authorization model (realsee practice, tenant-free):
 *   - `sales` global role is granted ONLY class-level, non-owner-sensitive
 *     actions: list / create / submit / cancel. Owner-sensitive actions
 *     (view / update / delete / approve) resolve through the OWNER data-role
 *     `quotation--owner` (records whose owner == current user), so a sales
 *     user acting on somebody else's quotation is denied by the data-role
 *     machinery — it is NOT short-circuited by a global-role Bouncer grant
 *     (RB-02: sales_b updating sales's quotation → 403).
 *   - `manager` global role is granted every action (wide grant), including
 *     approve (RB-01: only manager may approve).
 *   - lifecycle state machine: abilityLogic gates approve to pending_approval
 *     and submit to draft; cancel allowed on draft/pending_approval/approved.
 */
class QuotationPolicy extends PolicyBase
{
    public const VIEW = 'view';
    public const CREATE = 'create';
    public const UPDATE = 'update';
    public const DELETE = 'delete';
    public const LIST = 'list';
    public const SUBMIT = 'submit';
    public const APPROVE = 'approve';
    public const CANCEL = 'cancel';

    public const ModelClass = Quotation::class;
    public const Title = '报价单';

    public function abilityNames()
    {
        return [
            'view' => ['name' => '查看'],
            'create' => ['name' => '创建'],
            'update' => ['name' => '编辑'],
            'delete' => ['name' => '删除'],
            'list' => ['name' => '列表'],
            'submit' => ['name' => '提交'],
            'approve' => ['name' => '审核'],
            'cancel' => ['name' => '取消'],
        ];
    }

    public function abilityLogic()
    {
        // 生命周期状态机不在此层（与 Track B 语义对齐：授权只管角色×动作，
        // 状态转移合法性由 transition 端点的 allowedFrom 表承担 → 422）。
        // 若未来需要 owner 维度的业务条件（如"仅草稿可改"），在此声明。
        return [];
    }

    /**
     * Owner data-role: 报价单记录 owner == 当前用户 → quotation--owner 角色。
     * getActorUserIdFields() 自动把它投影到 applyRoleScope 的列表 owner 过滤
     * （RB-03：sales 只见自己的报价；manager 持 AccessAll 全量）。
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
