<template>
    <div v-if="record" class="space-y-4 max-w-3xl">
        <div class="bg-white rounded-lg border p-6 flex flex-wrap gap-3 items-center">
            <h2 class="text-lg font-semibold mr-auto">收款单 #{{ record.id }}</h2>
            <span class="text-xs px-2 py-1 rounded-full bg-gray-100">{{ record.state }}</span>
            <button
                v-if="record.state === 'pending'"
                type="button"
                class="bg-green-600 text-white rounded px-4 py-2 text-sm"
                @click="doComplete"
            >
                确认收款
            </button>
            <router-link :to="{ name: 'receipt.index' }" class="text-sm text-gray-600">返回</router-link>
        </div>
        <div class="bg-white rounded-lg border p-6 grid grid-cols-2 gap-4 text-sm">
            <div><span class="text-gray-500">金额(分)：</span>{{ record.amount_cents }}</div>
            <div><span class="text-gray-500">支付方式：</span>{{ record.payment_method }}</div>
            <div><span class="text-gray-500">订货单：</span>#{{ record.sales_order_id }}</div>
            <div><span class="text-gray-500">经销商：</span>#{{ record.partner_id }}</div>
        </div>
    </div>
</template>

<script>
import { defineComponent, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import ReceiptService from '../../../../services/ReceiptService';

export default defineComponent({
    name: 'ReceiptEdit',
    setup() {
        const route = useRoute();
        const id = Number(route.params.id);
        const service = new ReceiptService();
        const record = ref(null);

        async function load() {
            const res = await service.find(id);
            record.value = res.data?.data || res.data?.record;
        }

        async function doComplete() {
            await service.transition(id, 'complete');
            await load();
        }

        onMounted(load);

        return { record, doComplete };
    },
});
</script>
