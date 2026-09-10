<template>
    <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6 max-w-3xl">
        <h2 class="text-lg font-semibold text-gray-800 mb-6">{{ title }}</h2>

        <form @submit.prevent="submit">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
                <div
                    v-for="field in fields"
                    :key="field.name"
                    class="md:col-span-2"
                    :class="{ 'md:col-span-1': !field.full }"
                >
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                        {{ field.label }}
                        <span v-if="field.required" class="text-red-500">*</span>
                    </label>

                    <select
                        v-if="field.type === 'select'"
                        v-model="form[field.name]"
                        class="w-full border rounded px-3 py-2 text-sm"
                        :required="field.required"
                    >
                        <option value="">{{ $t('please_select') }}</option>
                        <option
                            v-for="opt in resolvedOptions(field)"
                            :key="String(opt.value)"
                            :value="opt.value"
                        >
                            {{ opt.label }}
                        </option>
                    </select>

                    <textarea
                        v-else-if="field.type === 'textarea'"
                        v-model="form[field.name]"
                        rows="3"
                        class="w-full border rounded px-3 py-2 text-sm"
                        :required="field.required"
                    ></textarea>

                    <label
                        v-else-if="field.type === 'switch'"
                        class="inline-flex items-center gap-2 cursor-pointer"
                    >
                        <input v-model="form[field.name]" type="checkbox" class="rounded" />
                        <span class="text-sm text-gray-600">{{ field.trueLabel || '是' }}</span>
                    </label>

                    <input
                        v-else
                        v-model="form[field.name]"
                        :type="field.type === 'number' ? 'number' : 'text'"
                        :step="field.step"
                        :required="field.required"
                        class="w-full border rounded px-3 py-2 text-sm"
                    />

                    <div v-if="field.help" class="mt-1 text-xs text-gray-400">{{ field.help }}</div>
                </div>
            </div>

            <div v-if="serverErrors" class="mt-4 bg-red-50 border border-red-200 text-red-700 text-sm rounded p-3">
                <div v-for="(message, key) in serverErrors" :key="key">{{ message }}</div>
            </div>

            <div class="mt-6 flex gap-3">
                <button
                    type="submit"
                    :disabled="saving"
                    class="bg-blue-600 text-white rounded px-5 py-2 text-sm hover:bg-blue-700 disabled:opacity-50"
                >
                    {{ saving ? $t('saving') : $t('save') }}
                </button>
                <button
                    type="button"
                    class="border border-gray-300 text-gray-600 rounded px-5 py-2 text-sm hover:bg-gray-50"
                    @click="cancel"
                >
                    {{ $t('cancel') }}
                </button>
            </div>
        </form>
    </div>
</template>

<script>
import { defineComponent, reactive, ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useAlertStore } from '../../stores/alert';
import { getResponseError } from '../../helpers/api';

/**
 * Track A generic create/edit form (realsee Form/Fieldset practice, M1-trimmed).
 *
 * Fields are declared by the concrete page:
 *   { name, label, type: text|number|textarea|select|switch, required,
 *     options: [{value,label}] (static) | async via asyncOptions loader,
 *     full: boolean (span both grid columns), help }
 *
 * Create mode submits service.store; edit mode loads the record via
 * service.find and submits service.update. Errors from Laravel validation
 * ({errors: {field:[...]}}) are flattened into serverErrors.
 */
export default defineComponent({
    name: 'EntityForm',

    props: {
        title: { type: String, required: true },
        service: { type: Object, required: true },
        fields: { type: Array, required: true },
        /** route name to return to after save/cancel */
        backRoute: { type: String, required: true },
        /** edit mode: record id from route params */
        editId: { type: [Number, String], default: null },
        /** prefill defaults for create mode (e.g. parent quotation_id) */
        defaults: { type: Object, default: () => ({}) },
        /** async select options: { [fieldName]: () => Promise<[{value,label}]> } */
        asyncOptions: { type: Object, default: () => ({}) },
    },

    setup(props) {
        const router = useRouter();
        const { t } = useI18n();
        const alertStore = useAlertStore();

        const form = reactive({});
        const serverErrors = ref(null);
        const saving = ref(false);

        function initForm() {
            for (const field of props.fields) {
                if (field.type === 'switch') {
                    form[field.name] = false;
                    continue;
                }
                if (field.type === 'number') {
                    form[field.name] = field.value ?? 0;
                    continue;
                }
                form[field.name] = field.value ?? '';
            }
            Object.assign(form, props.defaults);
            if (props.asyncOptions && props.asyncOptions.fillDefaults) {
                // reserved hook for pages that need the loaded record later
            }
        }

        function resolvedOptions(field) {
            if (Array.isArray(field.options)) {
                return field.options;
            }
            if (props.asyncOptions && typeof props.asyncOptions[field.name] === 'function') {
                return props.asyncOptions[field.name].result || [];
            }
            return [];
        }

        async function loadRecord() {
            try {
                const response = await props.service.find(props.editId);
                const record = response.data?.data || {};
                for (const field of props.fields) {
                    if (record[field.name] !== undefined) {
                        // moneyAsYuan：后端存分，表单按元展示/编辑
                        form[field.name] = field.moneyAsYuan
                            ? (Number(record[field.name]) || 0) / 100
                            : record[field.name];
                    }
                }
            } catch (error) {
                alertStore.error(getResponseError(error) || '加载失败');
            }
        }

        function extractServerErrors(error) {
            const data = error.response?.data;
            if (data?.errors) {
                const messages = {};
                for (const key of Object.keys(data.errors)) {
                    messages[key] = Array.isArray(data.errors[key])
                        ? data.errors[key].join('; ')
                        : data.errors[key];
                }
                return messages;
            }
            if (data?.message) {
                return { _: data.message };
            }
            return { _: getResponseError(error) };
        }

        async function submit() {
            saving.value = true;
            serverErrors.value = null;
            try {
                const payload = { ...form };
                // moneyAsYuan 字段提交前转回分
                for (const field of props.fields) {
                    if (field.moneyAsYuan && payload[field.name] !== undefined) {
                        payload[field.name] = Math.round((Number(payload[field.name]) || 0) * 100);
                    }
                }
                if (props.editId) {
                    await props.service.update(props.editId, payload);
                } else {
                    await props.service.store(payload);
                }
                alertStore.success(t(props.editId ? 'record_updated' : 'record_created'));
                router.push({ name: props.backRoute });
            } catch (error) {
                serverErrors.value = extractServerErrors(error);
            } finally {
                saving.value = false;
            }
        }

        function cancel() {
            router.push({ name: props.backRoute });
        }

        onMounted(async () => {
            initForm();
            // preload async option loaders (parallel, fill their .result)
            const loaders = Object.keys(props.asyncOptions)
                .filter((name) => typeof props.asyncOptions[name] === 'function')
                .map(async (name) => {
                    const promise = props.asyncOptions[name]();
                    props.asyncOptions[name].result = await promise;
                });
            await Promise.all(loaders);
            if (props.editId) {
                await loadRecord();
            }
        });

        return {
            form,
            serverErrors,
            saving,
            resolvedOptions,
            submit,
            cancel,
        };
    },
});
</script>
