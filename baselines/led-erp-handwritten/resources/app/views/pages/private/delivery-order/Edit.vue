<template>
    <div v-if="record" class="space-y-4 max-w-3xl">
        <div class="bg-white rounded-lg border p-6 flex flex-wrap gap-3 items-center">
            <h2 class="text-lg font-semibold mr-auto">发货单 #{{ record.id }}</h2>
            <span class="text-xs px-2 py-1 rounded-full bg-gray-100">{{ record.state }}</span>
            <button
                v-if="record.state === 'pending'"
                type="button"
                class="bg-blue-600 text-white rounded px-4 py-2 text-sm"
                @click="doTransition('ship')"
            >
                发货
            </button>
            <button
                v-if="record.state === 'shipped'"
                type="button"
                class="bg-green-600 text-white rounded px-4 py-2 text-sm"
                @click="doTransition('confirm_delivered')"
            >
                确认送达
            </button>
            <router-link :to="{ name: 'delivery-order.index' }" class="text-sm text-gray-600">返回</router-link>
        </div>
        <EntityForm
            title=""
            :service="service"
            :fields="fields"
            :record-id="id"
            :show-back="false"
            back-route="delivery-order.index"
        />
    </div>
</template>

<script>
import { defineComponent, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import EntityForm from '../../../components/EntityForm.vue';
import DeliveryOrderService from '../../../../services/DeliveryOrderService';

export default defineComponent({
    name: 'DeliveryOrderEdit',
    components: { EntityForm },
    setup() {
        const route = useRoute();
        const id = Number(route.params.id);
        const service = new DeliveryOrderService();
        const record = ref(null);
        const fields = [
            { name: 'partner_id', label: '经销商', type: 'number', readonly: true },
            { name: 'sales_order_id', label: '订货单', type: 'number', readonly: true },
            { name: 'carrier', label: '承运商' },
            { name: 'tracking_no', label: '物流单号' },
        ];

        async function load() {
            const res = await service.find(id);
            record.value = res.data?.data || res.data?.record;
        }

        async function doTransition(action) {
            await service.transition(id, action);
            await load();
        }

        onMounted(load);

        return { service, fields, id, record, doTransition };
    },
});
</script>
