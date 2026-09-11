<template>
    <EntityForm
        title="新建发货单"
        :service="service"
        :fields="fields"
        :async-options="asyncOptions"
        back-route="delivery-order.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import DeliveryOrderService from '../../../../services/DeliveryOrderService';
import PartnerService from '../../../../services/PartnerService';
import SalesOrderService from '../../../../services/SalesOrderService';

export default defineComponent({
    name: 'DeliveryOrderCreate',
    components: { EntityForm },
    setup() {
        const service = new DeliveryOrderService();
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
            { name: 'sales_order_id', label: '来源订货单', type: 'select', required: true, full: true },
            { name: 'partner_id', label: '经销商', type: 'select', required: true, full: true },
            { name: 'carrier', label: '承运商' },
            { name: 'tracking_no', label: '物流单号' },
        ];

        return {
            service,
            fields,
            asyncOptions: { partner_id: loadPartners, sales_order_id: loadOrders },
        };
    },
});
</script>
