<template>
    <EntityForm
        title="新建报价单"
        :service="service"
        :fields="fields"
        :async-options="asyncOptions"
        back-route="quotation.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import QuotationService from '../../../../services/QuotationService';
import PartnerService from '../../../../services/PartnerService';

export default defineComponent({
    name: 'QuotationCreate',
    components: { EntityForm },
    setup() {
        const service = new QuotationService();
        const partnerService = new PartnerService();

        async function loadPartners() {
            const response = await partnerService.index({ '@pageSize': 100 });
            const records = response.data?.data || [];
            return records.map((p) => ({ value: p.id, label: p.name }));
        }

        const fields = [
            {
                name: 'quote_no',
                label: '报价单号',
                help: '留空自动生成（QT-yyyyMMdd-####，AutoCode A-only）',
            },
            { name: 'partner_id', label: '客户', type: 'select', required: true, full: true },
        ];

        const asyncOptions = { partner_id: loadPartners };

        return { service, fields, asyncOptions };
    },
});
</script>
