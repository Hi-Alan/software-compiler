<template>
    <div class="border border-gray-200 rounded-lg p-4">
        <div class="flex items-center justify-between mb-3">
            <h3 class="font-medium text-gray-800">明细行（{{ parentFieldLabel }}）</h3>
            <button
                v-if="canManage"
                type="button"
                class="text-sm text-blue-600 hover:text-blue-800"
                @click="startCreate"
            >
                + 添加行
            </button>
        </div>

        <!-- 行列表 -->
        <table class="min-w-full divide-y divide-gray-200 text-sm">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-3 py-2 text-left text-xs font-medium text-gray-500">产品</th>
                    <th class="px-3 py-2 text-right text-xs font-medium text-gray-500">数量</th>
                    <th class="px-3 py-2 text-right text-xs font-medium text-gray-500">单价</th>
                    <th class="px-3 py-2 text-right text-xs font-medium text-gray-500">行金额</th>
                    <th v-if="canManage" class="px-3 py-2 text-right text-xs font-medium text-gray-500">
                        {{ $t('actions') }}
                    </th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
                <tr v-if="loadingLines">
                    <td colspan="5" class="px-3 py-6 text-center text-gray-400">加载中…</td>
                </tr>
                <tr v-else-if="!lines.length">
                    <td colspan="5" class="px-3 py-6 text-center text-gray-400">暂无明细行</td>
                </tr>
                <tr v-for="line in lines" :key="line.id" class="hover:bg-gray-50">
                    <td class="px-3 py-2">{{ line.product?.name || ('#' + line.product_id) }}</td>
                    <td class="px-3 py-2 text-right">{{ line.qty }}</td>
                    <td class="px-3 py-2 text-right">{{ formatMoney(line.unit_price_cents) }}</td>
                    <td class="px-3 py-2 text-right font-medium">{{ formatMoney(line.line_total_cents) }}</td>
                    <td v-if="canManage" class="px-3 py-2 text-right">
                        <button type="button" class="text-blue-600 hover:text-blue-800 mr-2" @click="startEdit(line)">
                            编辑
                        </button>
                        <button type="button" class="text-red-500 hover:text-red-700" @click="removeLine(line)">
                            删除
                        </button>
                    </td>
                </tr>
            </tbody>
        </table>

        <!-- 行编辑/新增表单 -->
        <div v-if="canManage && formVisible" class="mt-4 border-t border-gray-100 pt-4 grid grid-cols-1 md:grid-cols-4 gap-3">
            <div>
                <label class="block text-xs text-gray-500 mb-1">产品 *</label>
                <select v-model="form.product_id" class="w-full border rounded px-2 py-1.5 text-sm" required>
                    <option value="">{{ $t('please_select') }}</option>
                    <option v-for="opt in productOptions" :key="String(opt.value)" :value="opt.value">
                        {{ opt.label }}
                    </option>
                </select>
            </div>
            <div>
                <label class="block text-xs text-gray-500 mb-1">数量 *</label>
                <input v-model.number="form.qty" type="number" min="1" class="w-full border rounded px-2 py-1.5 text-sm" />
            </div>
            <div>
                <label class="block text-xs text-gray-500 mb-1">单价（元）*</label>
                <input v-model.number="form.unit_price_yuan" type="number" min="0" step="0.01" class="w-full border rounded px-2 py-1.5 text-sm" />
            </div>
            <div class="flex items-end gap-2">
                <button
                    type="button"
                    class="bg-blue-600 text-white rounded px-3 py-1.5 text-sm hover:bg-blue-700"
                    :disabled="savingLine"
                    @click="saveLine"
                >
                    {{ savingLine ? '保存中…' : (form.id ? '保存' : '添加') }}
                </button>
                <button type="button" class="border rounded px-3 py-1.5 text-sm text-gray-600" @click="formVisible = false">
                    取消
                </button>
            </div>
        </div>
    </div>
</template>

<script>
import { defineComponent, reactive, ref, onMounted } from 'vue';
import { useAlertStore } from '../../stores/alert';
import { formatMoney } from '../../helpers/data';
import { prepareParam } from '../../helpers/api';

/**
 * Track A master-detail lines editor (realsee practice, M1-trimmed).
 * Embedded in the header Edit page. Lines are maintained through the parent
 * header's UPDATE ability — the page only renders this editor when
 * canManage (derived from record-level abilities) is true; the backend also
 * enforces QuotationPolicy::UPDATE / SalesOrderPolicy::UPDATE on every line
 * store/update/destroy call.
 *
 * Server envelope for index: {status, message, data, meta, error}.
 */
export default defineComponent({
    name: 'DocumentLines',

    props: {
        /** 行 Service 实例（quotation-line / order-line） */
        lineService: { type: Object, required: true },
        /** 父外键字段名（quotation_id / sales_order_id） */
        parentField: { type: String, required: true },
        /** 父记录 id */
        parentId: { type: [Number, String], required: true },
        /** 父外键中文标签（报价单 / 销售订单） */
        parentFieldLabel: { type: String, default: '上级单据' },
        /** 是否可维护（父单记录级 update 能力） */
        canManage: { type: Boolean, default: false },
        /** 产品下拉 loader：() => Promise<[{value,label}]> */
        productLoader: { type: Function, default: null },
        /** 行号生成后是否立即 reload（父单只读视图传 false） */
        autoReload: { type: Boolean, default: true },
    },

    setup(props) {
        const alertStore = useAlertStore();
        const lines = ref([]);
        const loadingLines = ref(false);
        const productOptions = ref([]);
        const formVisible = ref(false);
        const savingLine = ref(false);
        const form = reactive({ id: null, product_id: '', qty: 1, unit_price_yuan: 0 });

        async function loadLines() {
            loadingLines.value = true;
            try {
                const filter = {};
                filter[props.parentField] = { value: props.parentId, comparison: '=' };
                const params = prepareParam({ page: 1, filters: filter });
                params['@pageSize'] = 50;
                params['@with'] = ['product'];
                const response = await props.lineService.index(params);
                lines.value = response.data?.data || [];
            } catch (error) {
                alertStore.error('加载明细行失败');
            } finally {
                loadingLines.value = false;
            }
        }

        async function loadProducts() {
            if (!props.productLoader) {
                return;
            }
            try {
                productOptions.value = await props.productLoader();
            } catch (error) {
                alertStore.error('加载产品失败');
            }
        }

        function resetForm() {
            form.id = null;
            form.product_id = '';
            form.qty = 1;
            form.unit_price_yuan = 0;
        }

        function startCreate() {
            resetForm();
            formVisible.value = true;
        }

        function startEdit(line) {
            form.id = line.id;
            form.product_id = line.product_id;
            form.qty = line.qty;
            form.unit_price_yuan = (line.unit_price_cents || 0) / 100;
            formVisible.value = true;
        }

        async function saveLine() {
            if (!form.product_id || !form.qty || form.qty < 1) {
                alertStore.error('请选择产品并填写数量');
                return;
            }
            savingLine.value = true;
            try {
                const payload = {};
                payload[props.parentField] = props.parentId;
                payload.product_id = form.product_id;
                payload.qty = form.qty;
                payload.unit_price_cents = Math.round((Number(form.unit_price_yuan) || 0) * 100);

                if (form.id) {
                    await props.lineService.update(form.id, payload);
                } else {
                    await props.lineService.store(payload);
                }
                alertStore.success(form.id ? '行已更新' : '行已添加');
                formVisible.value = false;
                if (props.autoReload) {
                    await loadLines();
                }
            } catch (error) {
                alertStore.error('保存行失败');
            } finally {
                savingLine.value = false;
            }
        }

        async function removeLine(line) {
            if (!window.confirm('确认删除该明细行？')) {
                return;
            }
            try {
                await props.lineService.delete(line.id);
                alertStore.success('行已删除');
                if (props.autoReload) {
                    await loadLines();
                }
            } catch (error) {
                alertStore.error('删除行失败');
            }
        }

        onMounted(async () => {
            await Promise.all([loadLines(), loadProducts()]);
        });

        return {
            lines,
            loadingLines,
            productOptions,
            formVisible,
            savingLine,
            form,
            formatMoney,
            loadLines,
            startCreate,
            startEdit,
            saveLine,
            removeLine,
        };
    },
});
</script>
