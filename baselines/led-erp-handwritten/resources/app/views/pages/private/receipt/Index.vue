<template>
    <EntityIndex
        title="收款单"
        :service="service"
        :columns="columns"
        :filters="filters"
        :can-create="true"
        :create-route="'receipt.create'"
        :edit-route="'receipt.edit'"
        ability-key="receipt"
        :with="['partner', 'salesOrder']"
    >
        <template #cell-partner_id="{ row }">
            {{ row.partner?.name || ('#' + row.partner_id) }}
        </template>
        <template #cell-amount_cents="{ row }">
            {{ (row.amount_cents / 100).toFixed(2) }}
        </template>
    </EntityIndex>
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import ReceiptService from '../../../../services/ReceiptService';

export default defineComponent({
    name: 'ReceiptIndex',
    components: { EntityIndex },
    setup() {
        const service = new ReceiptService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'receipt_no', label: '收款单号' },
            { field: 'partner_id', label: '经销商' },
            { field: 'amount_cents', label: '金额(元)' },
            { field: 'state', label: '状态', type: 'badge' },
        ];
        const filters = [
            {
                field: 'state',
                label: '状态',
                options: [
                    { value: 'pending', label: '待确认' },
                    { value: 'completed', label: '已完成' },
                ],
            },
        ];
        return { service, columns, filters };
    },
});
</script>
