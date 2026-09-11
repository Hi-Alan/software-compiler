<template>
    <EntityIndex
        title="发货单"
        :service="service"
        :columns="columns"
        :filters="filters"
        :can-create="true"
        :create-route="'delivery-order.create'"
        :edit-route="'delivery-order.edit'"
        ability-key="delivery-order"
        :with="['partner', 'salesOrder']"
    >
        <template #cell-partner_id="{ row }">
            {{ row.partner?.name || ('#' + row.partner_id) }}
        </template>
    </EntityIndex>
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import DeliveryOrderService from '../../../../services/DeliveryOrderService';

export default defineComponent({
    name: 'DeliveryOrderIndex',
    components: { EntityIndex },
    setup() {
        const service = new DeliveryOrderService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'delivery_no', label: '发货单号' },
            { field: 'partner_id', label: '经销商' },
            { field: 'state', label: '状态', type: 'badge' },
            { field: 'created_at', label: '创建时间' },
        ];
        const filters = [
            {
                field: 'state',
                label: '状态',
                options: [
                    { value: 'pending', label: '待发货' },
                    { value: 'shipped', label: '已发货' },
                    { value: 'delivered', label: '已送达' },
                ],
            },
        ];
        return { service, columns, filters };
    },
});
</script>
