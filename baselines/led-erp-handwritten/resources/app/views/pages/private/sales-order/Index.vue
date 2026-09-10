<template>
    <EntityIndex
        title="销售订单"
        :service="service"
        :columns="columns"
        :filters="filters"
        :can-create="true"
        :create-route="'sales-order.create'"
        :edit-route="'sales-order.edit'"
        ability-key="sales-order"
        :with="['partner']"
        search-placeholder="订单号"
    >
        <template #cell-partner_id="{ row }">
            {{ row.partner?.name || ('#' + row.partner_id) }}
        </template>
        <template #cell-owner="{ row }">
            用户#{{ row.owner }}
        </template>
    </EntityIndex>
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import SalesOrderService from '../../../../services/SalesOrderService';

/**
 * Track A SalesOrder list page (owner-scoped document, three-state).
 * RB-03 list scope is enforced server-side (applyRoleScope owner whereHas);
 * class-level abilities come back in the payload (list_sales-order /
 * create_sales-order …) so the built-in edit/delete buttons only render for
 * the current user when they actually hold the ability.
 */
export default defineComponent({
    name: 'SalesOrderIndex',
    components: { EntityIndex },
    setup() {
        const service = new SalesOrderService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'order_no', label: '订单号' },
            { field: 'partner_id', label: '客户' },
            { field: 'owner', label: '负责人' },
            { field: 'state', label: '状态', type: 'badge' },
            { field: 'created_at', label: '创建时间' },
        ];
        const filters = [
            {
                field: 'state',
                label: '状态',
                options: [
                    { value: 'draft', label: '草稿' },
                    { value: 'approved', label: '已审核' },
                    { value: 'cancelled', label: '已取消' },
                ],
            },
        ];
        return { service, columns, filters };
    },
});
</script>
