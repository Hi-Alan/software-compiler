<template>
    <EntityForm
        title="新建收款单"
        :service="service"
        :fields="fields"
        :async-options="asyncOptions"
        back-route="receipt.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import ReceiptService from '../../../../services/ReceiptService';
import PartnerService from '../../../../services/PartnerService';
import SalesOrderService from '../../../../services/SalesOrderService';

export default defineComponent({
    name: 'ReceiptCreate',
    components: { EntityForm },
    setup() {
        const service = new ReceiptService();
        const partnerService = new PartnerService();
        const salesOrderService = new SalesOrderService();

        async function loadPartners() {
            const response = await partnerService.index({ '@pageSize': 100 });
            return (response.data?.data || []).map((p) => ({ value: p.id, label: p.name }));
        }

        async function loadOrders() {
            const response = await salesOrderService.index({ '@pageSize': 100 });
            return (response.data?.data || []).map((o) => ({
                value: o.id,
                label: o.order_no || ('订货#' + o.id),
            }));
        }

        const fields = [
            { name: 'sales_order_id', label: '关联订货单', type: 'select', required: true, full: true },
            { name: 'partner_id', label: '经销商', type: 'select', required: true, full: true },
            { name: 'amount_cents', label: '收款金额(分)', type: 'number', required: true },
            { name: 'payment_method', label: '支付方式', required: true },
        ];

        return {
            service,
            fields,
            asyncOptions: { partner_id: loadPartners, sales_order_id: loadOrders },
        };
    },
});
</script>
