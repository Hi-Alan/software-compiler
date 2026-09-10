<template>
    <EntityForm
        title="新建销售订单"
        :service="service"
        :fields="fields"
        :async-options="asyncOptions"
        back-route="sales-order.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import SalesOrderService from '../../../../services/SalesOrderService';
import PartnerService from '../../../../services/PartnerService';

/**
 * Track A SalesOrder create page (header only; lines are added on the
 * detail/edit page once the order exists — realsee master-detail flow).
 * order_no is left empty to let the A-only AutoCode rule generate
 * SO-yyyyMMdd-#### on store; a manual value is respected when provided.
 */
export default defineComponent({
    name: 'SalesOrderCreate',
    components: { EntityForm },
    setup() {
        const service = new SalesOrderService();
        const partnerService = new PartnerService();

        async function loadPartners() {
            const response = await partnerService.index({ '@pageSize': 100 });
            const records = response.data?.data || [];
            return records.map((p) => ({ value: p.id, label: p.name }));
        }

        const fields = [
            {
                name: 'order_no',
                label: '订单号',
                help: '留空自动生成（SO-yyyyMMdd-####，AutoCode A-only）',
            },
            { name: 'partner_id', label: '客户', type: 'select', required: true, full: true },
        ];

        const asyncOptions = { partner_id: loadPartners };

        return { service, fields, asyncOptions };
    },
});
</script>
