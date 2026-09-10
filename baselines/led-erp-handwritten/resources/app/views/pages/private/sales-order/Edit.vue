<template>
    <div class="space-y-4">
        <!-- 加载失败（无查看权限） -->
        <div v-if="loadError" class="bg-red-50 border border-red-200 text-red-700 rounded p-6 text-center">
            {{ loadError }}
        </div>

        <template v-else-if="record">
            <!-- 头部：状态 + 生命周期动作 -->
            <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6 flex flex-wrap items-center gap-3">
                <div class="mr-auto">
                    <h2 class="text-lg font-semibold text-gray-800">
                        销售订单 {{ record.order_no || ('#' + record.id) }}
                    </h2>
                    <span class="mt-1 inline-block px-2 py-0.5 text-xs font-semibold rounded-full" :class="stateBadge(record.state).cls">
                        {{ stateBadge(record.state).text }}
                    </span>
                    <span class="ml-2 text-xs text-gray-400">负责人：用户#{{ record.owner }}</span>
                </div>

                <button
                    v-if="can('approve_sales-order') && record.state === 'draft'"
                    type="button"
                    class="bg-green-600 text-white rounded px-4 py-2 text-sm hover:bg-green-700"
                    :disabled="transitioning"
                    @click="transition('approve')"
                >
                    审核通过
                </button>
                <button
                    v-if="can('cancel_sales-order') && ['draft', 'approved'].includes(record.state)"
                    type="button"
                    class="border border-red-300 text-red-600 rounded px-4 py-2 text-sm hover:bg-red-50"
                    :disabled="transitioning"
                    @click="transition('cancel')"
                >
                    取消
                </button>
                <button
                    v-if="can('delete_sales-order')"
                    type="button"
                    class="border border-gray-300 text-gray-500 rounded px-4 py-2 text-sm hover:bg-gray-50"
                    @click="remove"
                >
                    {{ $t('delete') }}
                </button>
                <button
                    type="button"
                    class="border border-gray-300 text-gray-600 rounded px-4 py-2 text-sm hover:bg-gray-50"
                    @click="$router.push({ name: 'sales-order.index' })"
                >
                    返回列表
                </button>
            </div>

            <!-- 头部表单 -->
            <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6 max-w-3xl">
                <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
                    <div>
                        <label class="block text-sm font-medium text-gray-700 mb-1">客户 *</label>
                        <select v-model="form.partner_id" class="w-full border rounded px-3 py-2 text-sm" :disabled="!can('update_sales-order')">
                            <option value="">请选择</option>
                            <option v-for="opt in partnerOptions" :key="String(opt.value)" :value="opt.value">
                                {{ opt.label }}
                            </option>
                        </select>
                    </div>
                    <div>
                        <label class="block text-sm font-medium text-gray-700 mb-1">来源报价单</label>
                        <select v-model="form.source_quote_id" class="w-full border rounded px-3 py-2 text-sm" :disabled="!can('update_sales-order')">
                            <option value="">无</option>
                            <option v-for="opt in quoteOptions" :key="String(opt.value)" :value="opt.value">
                                {{ opt.label }}
                            </option>
                        </select>
                    </div>
                    <div>
                        <label class="block text-sm font-medium text-gray-700 mb-1">订单号</label>
                        <input v-model="form.order_no" type="text" class="w-full border rounded px-3 py-2 text-sm bg-gray-50" disabled />
                    </div>
                </div>

                <div class="mt-6 flex gap-3">
                    <button
                        v-if="can('update_sales-order')"
                        type="button"
                        class="bg-blue-600 text-white rounded px-5 py-2 text-sm hover:bg-blue-700 disabled:opacity-50"
                        :disabled="saving"
                        @click="save"
                    >
                        {{ saving ? '保存中…' : $t('save') }}
                    </button>
                    <span v-if="!can('update_sales-order')" class="text-xs text-gray-400 self-center">
                        当前用户无编辑权限（仅负责人或经理可编辑）
                    </span>
                </div>
            </div>

            <!-- 明细行（master-detail） -->
            <DocumentLines
                :line-service="orderLineService"
                parent-field="sales_order_id"
                :parent-id="record.id"
                parent-field-label="销售订单"
                :can-manage="can('update_sales-order')"
                :product-loader="loadProducts"
            />
        </template>
    </div>
</template>

<script>
import { defineComponent, onMounted, reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import SalesOrderService from '../../../../services/SalesOrderService';
import OrderLineService from '../../../../services/OrderLineService';
import PartnerService from '../../../../services/PartnerService';
import QuotationService from '../../../../services/QuotationService';
import ProductService from '../../../../services/ProductService';
import DocumentLines from '../../../components/DocumentLines.vue';
import { useAlertStore } from '../../../../stores/alert';
import { stateBadge } from '../../../../helpers/data';
import { getResponseError } from '../../../../helpers/api';

/**
 * Track A SalesOrder detail/edit page (owner-scoped document, three-state).
 *
 * record-level abilities come from the show() payload (abilities[]): the
 * owner of the order holds update/delete; approve/cancel are manager-only
 * (RB-01) so they never render for a sales owner. Buttons render only when
 * the ability AND the current state allow the transition — mirrors the
 * backend transition allowedFrom table (422 on illegal moves is still
 * enforced server-side).
 */
export default defineComponent({
    name: 'SalesOrderEdit',
    components: { DocumentLines },

    setup() {
        const route = useRoute();
        const router = useRouter();
        const alertStore = useAlertStore();

        const salesOrderService = new SalesOrderService();
        const orderLineService = new OrderLineService();
        const partnerService = new PartnerService();
        const quotationService = new QuotationService();
        const productService = new ProductService();

        const record = ref(null);
        const abilities = ref([]);
        const loadError = ref('');
        const form = reactive({ order_no: '', partner_id: '', source_quote_id: '' });
        const partnerOptions = ref([]);
        const quoteOptions = ref([]);
        const saving = ref(false);
        const transitioning = ref(false);

        function can(ability) {
            return abilities.value.includes(ability);
        }

        async function load() {
            loadError.value = '';
            try {
                const response = await salesOrderService.find(route.params.id);
                const payload = response.data || {};
                record.value = payload.data || null;
                abilities.value = payload.abilities || [];
                if (record.value) {
                    form.order_no = record.value.order_no || '';
                    form.partner_id = record.value.partner_id;
                    form.source_quote_id = record.value.source_quote_id || '';
                }
            } catch (error) {
                loadError.value = getResponseError(error) || '无权查看或记录不存在';
            }
        }

        async function loadPartners() {
            try {
                const response = await partnerService.index({ '@pageSize': 100 });
                const records = response.data?.data || [];
                partnerOptions.value = records.map((p) => ({ value: p.id, label: p.name }));
            } catch (error) {
                alertStore.error('加载客户失败');
            }
        }

        async function loadQuotes() {
            try {
                const response = await quotationService.index({ '@pageSize': 100 });
                const records = response.data?.data || [];
                quoteOptions.value = records.map((q) => ({
                    value: q.id,
                    label: `${q.quote_no || ('#' + q.id)}（${stateBadge(q.state).text}）`,
                }));
            } catch (error) {
                alertStore.error('加载报价单失败');
            }
        }

        async function loadProducts() {
            const response = await productService.index({ '@pageSize': 100 });
            const products = response.data?.data || [];
            return products.map((p) => ({
                value: p.id,
                label: `${p.sku} · ${p.name}`,
                unit_price_cents: p.unit_price_cents,
            }));
        }

        async function save() {
            saving.value = true;
            try {
                await salesOrderService.update(record.value.id, {
                    partner_id: form.partner_id,
                    source_quote_id: form.source_quote_id || null,
                    order_no: form.order_no,
                });
                alertStore.success('已保存');
                await load();
            } catch (error) {
                alertStore.error(getResponseError(error) || '保存失败');
            } finally {
                saving.value = false;
            }
        }

        async function transition(action) {
            transitioning.value = true;
            try {
                await salesOrderService.transition(record.value.id, action);
                alertStore.success('状态已更新');
                await load();
            } catch (error) {
                alertStore.error(getResponseError(error) || '状态变更失败');
            } finally {
                transitioning.value = false;
            }
        }

        async function remove() {
            if (!window.confirm('确认删除该销售订单（含明细行）？')) {
                return;
            }
            try {
                await salesOrderService.delete(record.value.id);
                alertStore.success('已删除');
                router.push({ name: 'sales-order.index' });
            } catch (error) {
                alertStore.error(getResponseError(error) || '删除失败');
            }
        }

        onMounted(async () => {
            await Promise.all([load(), loadPartners(), loadQuotes()]);
        });

        return {
            record,
            abilities,
            loadError,
            form,
            partnerOptions,
            quoteOptions,
            saving,
            transitioning,
            orderLineService,
            stateBadge,
            can,
            save,
            transition,
            remove,
            loadProducts,
        };
    },
});
</script>
