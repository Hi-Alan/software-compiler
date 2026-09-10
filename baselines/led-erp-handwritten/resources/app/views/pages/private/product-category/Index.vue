<template>
    <EntityIndex
        title="产品分类"
        :service="service"
        :columns="columns"
        :can-create="true"
        :create-route="'product-category.create'"
        :edit-route="'product-category.edit'"
        ability-key="product-category"
        search-placeholder="分类名称"
    >
        <template #cell-is_sentinel="{ row }">
            <span
                class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full"
                :class="row.is_sentinel ? 'bg-indigo-100 text-indigo-800' : 'bg-gray-100 text-gray-700'"
            >
                {{ row.is_sentinel ? '内置' : '普通' }}
            </span>
        </template>
    </EntityIndex>
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import ProductCategoryService from '../../../../services/ProductCategoryService';

export default defineComponent({
    name: 'ProductCategoryIndex',
    components: { EntityIndex },
    setup() {
        const service = new ProductCategoryService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'name', label: '分类名' },
            { field: 'sort_order', label: '排序' },
            { field: 'is_sentinel', label: '内置标记' },
        ];
        return { service, columns };
    },
});
</script>
