<template>
    <EntityForm
        title="登记经销商余额"
        :service="service"
        :fields="fields"
        :async-options="asyncOptions"
        back-route="partner-balance.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import PartnerBalanceService from '../../../../services/PartnerBalanceService';
import PartnerService from '../../../../services/PartnerService';

export default defineComponent({
    name: 'PartnerBalanceCreate',
    components: { EntityForm },
    setup() {
        const service = new PartnerBalanceService();
        const partnerService = new PartnerService();

        async function loadPartners() {
            const response = await partnerService.index({ '@pageSize': 100 });
            return (response.data?.data || []).map((p) => ({ value: p.id, label: p.name }));
        }

        const fields = [
            { name: 'partner_id', label: '经销商', type: 'select', required: true, full: true },
            { name: 'balance_cents', label: '余额(分)', type: 'number', required: true },
        ];

        return { service, fields, asyncOptions: { partner_id: loadPartners } };
    },
});
</script>
