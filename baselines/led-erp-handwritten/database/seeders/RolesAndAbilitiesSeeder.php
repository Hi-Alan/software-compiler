<?php

namespace Database\Seeders;

use App\Policies\PartnerPolicy;
use App\Policies\QuotationPolicy;
use Illuminate\Database\Seeder;
use Silber\Bouncer\Database\Role;

/**
 * M1 role set (Track A vocabulary).
 *
 * Roles mirror the capability matrix actors used by the shared acceptance
 * spec: `sales` (row-level ownership scope) and `manager` (wide grant).
 *
 * Grant matrix (C12 role×action):
 *   - Public master data (Partner/Product): both roles hold every action —
 *     no owner/tenant dimension.
 *   - Owner-scoped documents (Quotation): `sales` global role holds only
 *     class-level actions (list/create). Owner-sensitive actions
 *     (view/update/delete/submit/cancel) are granted to the dynamic data
 *     role `quotation--owner` (records whose owner == current user), so a
 *     sales acting on someone else's document is denied by the data-role
 *     machinery instead of being short-circuited by a global Bouncer grant
 *     (RB-02). `manager` holds every action globally (wide grant, RB-01).
 *
 * Ability grants are applied per entity policy through
 * PolicyBase::setAbilitiesOfRole — the same mechanism realsee's role UI
 * calls — so Bouncer's Gate hookup answers authorize() before hooks run.
 */
class RolesAndAbilitiesSeeder extends Seeder
{
    public function run(): void
    {
        Role::firstOrCreate(['name' => 'sales'], ['title' => '销售']);
        Role::firstOrCreate(['name' => 'manager'], ['title' => '经理']);
        Role::firstOrCreate(['name' => 'warehouse'], ['title' => '仓储']);
        Role::firstOrCreate(['name' => 'finance'], ['title' => '财务']);

        // ---- 公共主档：Partner —— 两角色均持全动作 ----
        $partnerPolicy = new PartnerPolicy();
        foreach (['sales', 'manager'] as $roleName) {
            $role = Role::where('name', $roleName)->first();
            $partnerPolicy->setAbilitiesOfRole($role, array_keys($partnerPolicy->abilityNames()), PartnerPolicy::ModelClass);
        }

        // ---- 公共主档：Product / ProductCategory / Linkman —— 两角色均持全动作 ----
        $masterPolicies = [
            new \App\Policies\ProductPolicy(),
            new \App\Policies\ProductCategoryPolicy(),
            new \App\Policies\LinkmanPolicy(),
        ];
        foreach ($masterPolicies as $masterPolicy) {
            foreach (['sales', 'manager'] as $roleName) {
                $role = Role::where('name', $roleName)->first();
                $masterPolicy->setAbilitiesOfRole($role, array_keys($masterPolicy->abilityNames()), $masterPolicy::ModelClass);
            }
        }

        // ---- 单据：Quotation（owner-scoped）----
        $quotationPolicy = new QuotationPolicy();
        $abilityNames = array_keys($quotationPolicy->abilityNames());

        // manager: 全局宽授权（含 approve —— RB-01）
        $manager = Role::where('name', 'manager')->first();
        $quotationPolicy->setAbilitiesOfRole($manager, $abilityNames, QuotationPolicy::ModelClass);

        // manager 数据范围宽授权：对单据模型授 Role::AccessAll 能力
        // （applyRoleScope 据此短路 access-all —— RB-03 manager 见全部）
        \Silber\Bouncer\BouncerFacade::allow($manager)
            ->to(\App\Models\Role::AccessAll, QuotationPolicy::ModelClass);

        // sales: 仅 class-level 动作走全局；记录级 owner 动作经 data role 判定
        $sales = Role::where('name', 'sales')->first();
        $quotationPolicy->setAbilitiesOfRole($sales, [QuotationPolicy::LIST, QuotationPolicy::CREATE], QuotationPolicy::ModelClass);

        // owner data role（quotation--owner）: owner 本人可执行 owner 敏感动作
        $ownerRole = Role::firstOrCreate(
            ['name' => $quotationPolicy->getRoleNamePrefix().'owner'],
            ['title' => '报价单负责人']
        );
        $quotationPolicy->setAbilitiesOfRole(
            $ownerRole,
            [
                QuotationPolicy::VIEW,
                QuotationPolicy::UPDATE,
                QuotationPolicy::DELETE,
                QuotationPolicy::SUBMIT,
                QuotationPolicy::CANCEL,
            ],
            QuotationPolicy::ModelClass
        );

        // ---- 明细行：QuotationLine ----
        // 行增改删授权在 Controller 层以父报价 UPDATE 为准；此处仅授
        // class-level list/view，保证列表入口可达（数据范围由
        // relatedDataRoles 收紧到 quotation.owner）。
        $linePolicy = new \App\Policies\QuotationLinePolicy();
        foreach (['sales', 'manager'] as $roleName) {
            $role = Role::where('name', $roleName)->first();
            $linePolicy->setAbilitiesOfRole(
                $role,
                [\App\Policies\QuotationLinePolicy::LIST, \App\Policies\QuotationLinePolicy::VIEW],
                \App\Policies\QuotationLinePolicy::ModelClass
            );
        }

        // manager 对明细行同样持数据范围宽授权（行列表随父单全量可见）
        \Silber\Bouncer\BouncerFacade::allow($manager)
            ->to(\App\Models\Role::AccessAll, \App\Policies\QuotationLinePolicy::ModelClass);

        // ---- 单据：SalesOrder（owner-scoped，三态 draft→approved|cancelled）----
        $orderPolicy = new \App\Policies\SalesOrderPolicy();
        $orderAbilityNames = array_keys($orderPolicy->abilityNames());

        // manager: 全局宽授权（含 approve —— RB-01 / SO-01）
        $orderPolicy->setAbilitiesOfRole($manager, $orderAbilityNames, \App\Policies\SalesOrderPolicy::ModelClass);

        // manager 数据范围宽授权（RB-03 manager 列表全量）
        \Silber\Bouncer\BouncerFacade::allow($manager)
            ->to(\App\Models\Role::AccessAll, \App\Policies\SalesOrderPolicy::ModelClass);

        // sales: 仅 class-level 动作走全局（list/create）
        $orderPolicy->setAbilitiesOfRole(
            $sales,
            [\App\Policies\SalesOrderPolicy::LIST, \App\Policies\SalesOrderPolicy::CREATE],
            \App\Policies\SalesOrderPolicy::ModelClass
        );

        // owner data role（sales-order--owner）: owner 本人可执行 owner 敏感动作；
        // approve 故意不在其中 —— 审核仅 manager（RB-01）。
        $orderOwnerRole = Role::firstOrCreate(
            ['name' => $orderPolicy->getRoleNamePrefix().'owner'],
            ['title' => '订单负责人']
        );
        $orderPolicy->setAbilitiesOfRole(
            $orderOwnerRole,
            [
                \App\Policies\SalesOrderPolicy::VIEW,
                \App\Policies\SalesOrderPolicy::UPDATE,
                \App\Policies\SalesOrderPolicy::DELETE,
                \App\Policies\SalesOrderPolicy::CANCEL,
            ],
            \App\Policies\SalesOrderPolicy::ModelClass
        );

        // ---- 明细行：OrderLine ----
        // 行增改删授权在 Controller 层以父订单 UPDATE 为准；此处仅授
        // class-level list/view（数据范围由 relatedDataRoles 收紧到
        // salesOrder.owner）。
        $orderLinePolicy = new \App\Policies\OrderLinePolicy();
        foreach (['sales', 'manager'] as $roleName) {
            $role = Role::where('name', $roleName)->first();
            $orderLinePolicy->setAbilitiesOfRole(
                $role,
                [\App\Policies\OrderLinePolicy::LIST, \App\Policies\OrderLinePolicy::VIEW],
                \App\Policies\OrderLinePolicy::ModelClass
            );
        }

        // manager 对订单行同样持数据范围宽授权（行列表随父单全量可见）
        \Silber\Bouncer\BouncerFacade::allow($manager)
            ->to(\App\Models\Role::AccessAll, \App\Policies\OrderLinePolicy::ModelClass);

        // ---- 发货单：DeliveryOrder（warehouse owner-scoped）----
        $warehouse = Role::where('name', 'warehouse')->first();
        $deliveryPolicy = new \App\Policies\DeliveryOrderPolicy();
        $deliveryAbilities = array_keys($deliveryPolicy->abilityNames());
        $deliveryPolicy->setAbilitiesOfRole($warehouse, $deliveryAbilities, \App\Policies\DeliveryOrderPolicy::ModelClass);
        $deliveryPolicy->setAbilitiesOfRole($manager, $deliveryAbilities, \App\Policies\DeliveryOrderPolicy::ModelClass);
        \Silber\Bouncer\BouncerFacade::allow($manager)
            ->to(\App\Models\Role::AccessAll, \App\Policies\DeliveryOrderPolicy::ModelClass);

        $deliveryOwnerRole = Role::firstOrCreate(
            ['name' => $deliveryPolicy->getRoleNamePrefix().'owner'],
            ['title' => '发货单负责人']
        );
        $deliveryPolicy->setAbilitiesOfRole(
            $deliveryOwnerRole,
            [
                \App\Policies\DeliveryOrderPolicy::VIEW,
                \App\Policies\DeliveryOrderPolicy::UPDATE,
                \App\Policies\DeliveryOrderPolicy::DELETE,
                \App\Policies\DeliveryOrderPolicy::SHIP,
                \App\Policies\DeliveryOrderPolicy::CONFIRM_DELIVERED,
            ],
            \App\Policies\DeliveryOrderPolicy::ModelClass
        );

        $deliveryLinePolicy = new \App\Policies\DeliveryOrderLinePolicy();
        foreach (['warehouse', 'manager'] as $roleName) {
            $role = Role::where('name', $roleName)->first();
            $deliveryLinePolicy->setAbilitiesOfRole(
                $role,
                [\App\Policies\DeliveryOrderLinePolicy::LIST, \App\Policies\DeliveryOrderLinePolicy::VIEW],
                \App\Policies\DeliveryOrderLinePolicy::ModelClass
            );
        }
        \Silber\Bouncer\BouncerFacade::allow($manager)
            ->to(\App\Models\Role::AccessAll, \App\Policies\DeliveryOrderLinePolicy::ModelClass);

        // ---- 收款单：Receipt（finance operator-scoped）----
        $finance = Role::where('name', 'finance')->first();
        $receiptPolicy = new \App\Policies\ReceiptPolicy();
        $receiptAbilities = array_keys($receiptPolicy->abilityNames());
        $receiptPolicy->setAbilitiesOfRole($finance, $receiptAbilities, \App\Policies\ReceiptPolicy::ModelClass);
        $receiptPolicy->setAbilitiesOfRole($manager, $receiptAbilities, \App\Policies\ReceiptPolicy::ModelClass);
        \Silber\Bouncer\BouncerFacade::allow($manager)
            ->to(\App\Models\Role::AccessAll, \App\Policies\ReceiptPolicy::ModelClass);

        $receiptOwnerRole = Role::firstOrCreate(
            ['name' => $receiptPolicy->getRoleNamePrefix().'owner'],
            ['title' => '收款操作员']
        );
        $receiptPolicy->setAbilitiesOfRole(
            $receiptOwnerRole,
            [
                \App\Policies\ReceiptPolicy::VIEW,
                \App\Policies\ReceiptPolicy::UPDATE,
                \App\Policies\ReceiptPolicy::COMPLETE,
            ],
            \App\Policies\ReceiptPolicy::ModelClass
        );

        // ---- 经销商余额：PartnerBalance（finance 主档）----
        $balancePolicy = new \App\Policies\PartnerBalancePolicy();
        foreach (['finance', 'manager'] as $roleName) {
            $role = Role::where('name', $roleName)->first();
            $balancePolicy->setAbilitiesOfRole(
                $role,
                array_keys($balancePolicy->abilityNames()),
                \App\Policies\PartnerBalancePolicy::ModelClass
            );
        }
    }
}
