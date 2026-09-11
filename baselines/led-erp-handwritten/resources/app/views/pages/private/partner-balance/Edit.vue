<template>
    <EntityForm
        title="编辑经销商余额"
        :service="service"
        :fields="fields"
        :record-id="id"
        back-route="partner-balance.index"
    />
</template>

<script>
import { defineComponent, computed } from 'vue';
import { useRoute } from 'vue-router';
import EntityForm from '../../../components/EntityForm.vue';
import PartnerBalanceService from '../../../../services/PartnerBalanceService';

export default defineComponent({
    name: 'PartnerBalanceEdit',
    components: { EntityForm },
    setup() {
        const route = useRoute();
        const id = computed(() => Number(route.params.id));
        const service = new PartnerBalanceService();
        const fields = [
            { name: 'partner_id', label: '经销商', type: 'number', readonly: true },
            { name: 'balance_cents', label: '余额(分)', type: 'number', required: true },
        ];
        return { service, fields, id };
    },
});
</script>
