<template>
    <EntityIndex
        title="报价单"
        :service="service"
        :columns="columns"
        :filters="filters"
        :can-create="true"
        :create-route="'quotation.create'"
        :edit-route="'quotation.edit'"
        ability-key="quotation"
        :with="['partner']"
        search-placeholder="报价单号"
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
import QuotationService from '../../../../services/QuotationService';

export default defineComponent({
    name: 'QuotationIndex',
    components: { EntityIndex },
    setup() {
        const service = new QuotationService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'quote_no', label: '报价单号' },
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
                    { value: 'pending_approval', label: '待审核' },
                    { value: 'approved', label: '已审核' },
                    { value: 'cancelled', label: '已取消' },
                ],
            },
        ];
        return { service, columns, filters };
    },
});
</script>
