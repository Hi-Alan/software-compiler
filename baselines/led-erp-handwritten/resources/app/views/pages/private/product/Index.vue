<template>
    <EntityIndex
        title="产品"
        :service="service"
        :columns="columns"
        :filters="filters"
        :can-create="true"
        :create-route="'product.create'"
        :edit-route="'product.edit'"
        ability-key="product"
        :with="['category']"
        search-placeholder="SKU / 名称"
    >
        <template #cell-product_category_id="{ row }">
            {{ row.category?.name || row.product_category_id || '-' }}
        </template>
    </EntityIndex>
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import ProductService from '../../../../services/ProductService';

export default defineComponent({
    name: 'ProductIndex',
    components: { EntityIndex },
    setup() {
        const service = new ProductService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'sku', label: 'SKU' },
            { field: 'name', label: '产品名' },
            { field: 'unit_price_cents', label: '单价', type: 'money' },
            { field: 'product_category_id', label: '分类' },
            { field: 'status', label: '状态', type: 'badge' },
        ];
        const filters = [
            {
                field: 'status',
                label: '状态',
                options: [
                    { value: 'active', label: '启用' },
                    { value: 'discontinued', label: '停用' },
                ],
            },
        ];
        return { service, columns, filters };
    },
});
</script>
