<template>
    <div class="bg-white rounded-lg shadow-sm border border-gray-200">
        <!-- 工具栏：标题 / 搜索 / 过滤 / 新建 -->
        <div class="px-6 py-4 border-b border-gray-100 flex flex-wrap items-center gap-3">
            <h2 class="text-lg font-semibold text-gray-800 mr-auto">{{ title }}</h2>

            <select
                v-for="f in filters"
                :key="'filter-' + f.field"
                v-model="filterValues[f.field]"
                class="border rounded px-2 py-1.5 text-sm text-gray-700"
                @change="onSearch"
            >
                <option value="">{{ f.label }}：全部</option>
                <option v-for="opt in f.options" :key="opt.value" :value="opt.value">
                    {{ opt.label }}
                </option>
            </select>

            <div class="flex items-center gap-2">
                <input
                    v-model="keywords"
                    type="text"
                    :placeholder="searchPlaceholder || '关键字搜索'"
                    class="border rounded px-3 py-1.5 text-sm w-56"
                    @keyup.enter="onSearch"
                />
                <button
                    type="button"
                    class="border border-gray-300 text-gray-600 rounded px-3 py-1.5 text-sm hover:bg-gray-50"
                    @click="onReset"
                >
                    {{ $t('reset') }}
                </button>
            </div>

            <button
                v-if="canCreate"
                type="button"
                class="bg-blue-600 text-white rounded px-4 py-1.5 text-sm hover:bg-blue-700"
                @click="onCreate"
            >
                {{ $t('create') }}
            </button>
        </div>

        <!-- 数据表 -->
        <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 text-sm">
                <thead class="bg-gray-50">
                    <tr>
                        <th
                            v-for="col in columns"
                            :key="col.field"
                            class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
                        >
                            {{ col.label }}
                        </th>
                        <th v-if="hasRowActions" class="px-6 py-3 text-right text-xs font-medium text-gray-500">
                            {{ $t('actions') }}
                        </th>
                    </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-100">
                    <tr v-if="loading">
                        <td :colspan="totalCols" class="px-6 py-10 text-center text-gray-400">
                            {{ $t('loading') }}
                        </td>
                    </tr>
                    <tr v-else-if="!records.length">
                        <td :colspan="totalCols" class="px-6 py-10 text-center text-gray-400">
                            {{ $t('no_records') }}
                        </td>
                    </tr>
                    <tr v-for="row in records" :key="row.id" class="hover:bg-gray-50">
                        <td
                            v-for="col in columns"
                            :key="col.field"
                            class="px-6 py-3 whitespace-nowrap text-gray-700"
                        >
                            <slot :name="'cell-' + col.field" :row="row">
                                <template v-if="col.type === 'money'">
                                    {{ formatMoney(row[col.field]) }}
                                </template>
                                <template v-else-if="col.type === 'badge'">
                                    <span
                                        class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full"
                                        :class="badgeOf(col, row)[1]"
                                    >
                                        {{ badgeOf(col, row)[0] }}
                                    </span>
                                </template>
                                <template v-else>
                                    {{ row[col.field] ?? '-' }}
                                </template>
                            </slot>
                        </td>
                        <td v-if="hasRowActions" class="px-6 py-3 whitespace-nowrap text-right text-sm">
                            <button
                                v-if="editVisible"
                                type="button"
                                class="ml-3 text-blue-600 hover:text-blue-800"
                                @click="onEdit(row)"
                            >
                                {{ $t('edit') }}
                            </button>
                            <button
                                v-if="deleteVisible"
                                type="button"
                                class="ml-3 text-red-500 hover:text-red-700"
                                @click="onDelete(row)"
                            >
                                {{ $t('delete') }}
                            </button>
                            <template v-for="action in extraActions" :key="action.key">
                                <button
                                    v-if="actionVisible(action, row)"
                                    type="button"
                                    class="ml-3 text-indigo-600 hover:text-indigo-800"
                                    @click="action.onClick(row)"
                                >
                                    {{ action.label }}
                                </button>
                            </template>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>

        <!-- 分页 -->
        <div class="px-6 py-3 border-t border-gray-100 flex items-center justify-between text-sm text-gray-500">
            <span>
                {{ $t('total_records', { total: meta.total || 0 }) }}
            </span>
            <div class="flex items-center gap-1">
                <button
                    type="button"
                    :disabled="!meta.current_page || meta.current_page <= 1"
                    class="px-2 py-1 border rounded disabled:opacity-40 hover:bg-gray-50"
                    @click="changePage(meta.current_page - 1)"
                >
                    {{ $t('prev_page') }}
                </button>
                <span class="px-2">{{ meta.current_page || 1 }} / {{ meta.last_page || 1 }}</span>
                <button
                    type="button"
                    :disabled="!meta.last_page || meta.current_page >= meta.last_page"
                    class="px-2 py-1 border rounded disabled:opacity-40 hover:bg-gray-50"
                    @click="changePage(meta.current_page + 1)"
                >
                    {{ $t('next_page') }}
                </button>
            </div>
        </div>
    </div>
</template>

<script>
import { computed, defineComponent, onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../../stores/auth';
import { useAlertStore } from '../../stores/alert';
import { prepareParam } from '../../helpers/api';
import { formatMoney, stateBadge } from '../../helpers/data';

/**
 * Track A generic list page (realsee Table/Pager practice, M1-trimmed).
 *
 * Owns the ModelList protocol for one entity:
 *   POST url + body {_method:GET, @pageNum, @pageSize, @keywords, @filter}
 * and renders a keyword/filter-enabled table.
 *
 * Columns are declared by the concrete page. Built-in edit/delete row
 * actions are gated by the abilities returned in the list payload
 * (ability_model kebab keys, e.g. edit_partner / delete_partner).
 *
 * Envelope: {status, message, data, abilities, meta, error}.
 */
export default defineComponent({
    name: 'EntityIndex',

    props: {
        title: { type: String, required: true },
        service: { type: Object, required: true },
        columns: { type: Array, required: true },
        /** [{field,label,options:[{value,label}]}] 与后端 allowFilter 对齐 */
        filters: { type: Array, default: () => [] },
        /** 新建按钮是否显示（按后端 class-level abilities 判定） */
        canCreate: { type: Boolean, default: false },
        /** 新建跳转 route name */
        createRoute: { type: String, default: '' },
        /** 编辑跳转 route name（需带 id param） */
        editRoute: { type: String, default: '' },
        /** 内置按钮依赖的 ability key 前缀（如 partner → update_partner / delete_partner） */
        abilityKey: { type: String, default: '' },
        searchPlaceholder: { type: String, default: '' },
        /** 自定义行内动作：[{key,label,show(row),onClick(row)}] */
        extraActions: { type: Array, default: () => [] },
        /** 列表关联预加载白名单（透传 @with，C5） */
        with: { type: Array, default: () => [] },
        /** 初始过滤值（如父单跳转 { quotation_id: 1 }） */
        initialFilters: { type: Object, default: () => ({}) },
    },

    setup(props) {
        const router = useRouter();
        const authStore = useAuthStore();
        const alertStore = useAlertStore();

        const records = ref([]);
        const meta = reactive({ total: 0, current_page: 1, last_page: 1 });
        const loading = ref(false);
        const keywords = ref('');
        const filterValues = reactive({ ...props.initialFilters });
        const abilities = ref([]);
        const deleting = ref(false);

        const editAbility = computed(() => props.abilityKey ? `update_${props.abilityKey}` : '');
        const deleteAbility = computed(() => props.abilityKey ? `delete_${props.abilityKey}` : '');
        const editVisible = computed(() => Boolean(props.editRoute));
        const deleteVisible = computed(() => Boolean(props.abilityKey) && can(`delete_${props.abilityKey}`));
        const hasRowActions = computed(() =>
            Boolean(props.editRoute) || Boolean(props.abilityKey) || props.extraActions.length > 0
        );
        const totalCols = computed(() => props.columns.length + (hasRowActions.value ? 1 : 0));

        function can(ability) {
            return !ability || abilities.value.includes(ability);
        }

        async function load() {
            loading.value = true;
            try {
                const params = prepareParam({
                    page: meta.current_page,
                    search: keywords.value || null,
                    filters: filterValues,
                });
                params['@pageSize'] = 10;
                if (props.with.length) {
                    params['@with'] = props.with;
                }

                const response = await props.service.index(params);
                const payload = response.data || {};
                records.value = payload.data || [];
                if (payload.meta) {
                    meta.total = payload.meta.total ?? 0;
                    meta.current_page = payload.meta.current_page ?? 1;
                    meta.last_page = payload.meta.last_page ?? 1;
                }
                if (payload.abilities) {
                    abilities.value = payload.abilities;
                    authStore.setAbilities(payload.abilities);
                }
            } catch (error) {
                alertStore.error('加载列表失败');
            } finally {
                loading.value = false;
            }
        }

        function onSearch() {
            meta.current_page = 1;
            load();
        }

        function onReset() {
            keywords.value = '';
            for (const key of Object.keys(filterValues)) {
                filterValues[key] = '';
            }
            onSearch();
        }

        function changePage(page) {
            if (page < 1) {
                return;
            }
            meta.current_page = page;
            load();
        }

        function onCreate() {
            if (props.createRoute) {
                router.push({ name: props.createRoute });
            }
        }

        function onEdit(row) {
            if (props.editRoute) {
                router.push({ name: props.editRoute, params: { id: row.id } });
            }
        }

        async function onDelete(row) {
            if (!window.confirm('确认删除该记录？')) {
                return;
            }
            deleting.value = true;
            try {
                await props.service.delete(row.id);
                alertStore.success('删除成功');
                load();
            } catch (error) {
                alertStore.error('删除失败，请重试');
            } finally {
                deleting.value = false;
            }
        }

        function actionVisible(action, row) {
            return typeof action.show === 'function' ? action.show(row) : true;
        }

        function badgeOf(col, row) {
            const value = row[col.field];
            const badge = stateBadge(value);
            if (col.badgeMap && col.badgeMap[value]) {
                const mapped = col.badgeMap[value];
                return [mapped.text, mapped.cls];
            }
            return [badge.text, badge.cls];
        }

        onMounted(load);

        return {
            records,
            meta,
            loading,
            keywords,
            filterValues,
            abilities,
            editVisible,
            deleteVisible,
            hasRowActions,
            totalCols,
            formatMoney,
            stateBadge,
            can,
            onSearch,
            onReset,
            changePage,
            onCreate,
            onEdit,
            onDelete,
            actionVisible,
            badgeOf,
        };
    },
});
</script>
