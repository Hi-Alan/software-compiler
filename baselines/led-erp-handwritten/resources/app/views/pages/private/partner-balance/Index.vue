<template>
    <EntityIndex
        title="经销商余额"
        :service="service"
        :columns="columns"
        :can-create="true"
        :create-route="'partner-balance.create'"
        :edit-route="'partner-balance.edit'"
        ability-key="partner-balance"
        :with="['partner']"
    >
        <template #cell-partner_id="{ row }">
            {{ row.partner?.name || ('#' + row.partner_id) }}
        </template>
        <template #cell-balance_cents="{ row }">
            {{ (row.balance_cents / 100).toFixed(2) }}
        </template>
    </EntityIndex>
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import PartnerBalanceService from '../../../../services/PartnerBalanceService';

export default defineComponent({
    name: 'PartnerBalanceIndex',
    components: { EntityIndex },
    setup() {
        const service = new PartnerBalanceService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'partner_id', label: '经销商' },
            { field: 'balance_cents', label: '余额(元)' },
            { field: 'updated_at', label: '更新时间' },
        ];
        return { service, columns };
    },
});
</script>
