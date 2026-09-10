<template>
    <EntityForm
        title="新建产品"
        :service="service"
        :fields="fields"
        :async-options="asyncOptions"
        back-route="product.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import ProductService from '../../../../services/ProductService';
import ProductCategoryService from '../../../../services/ProductCategoryService';

export default defineComponent({
    name: 'ProductCreate',
    components: { EntityForm },
    setup() {
        const service = new ProductService();
        const categoryService = new ProductCategoryService();

        async function loadCategories() {
            const response = await categoryService.index({ '@pageSize': 100 });
            const records = response.data?.data || [];
            return records.map((c) => ({ value: c.id, label: c.name }));
        }

        const fields = [
            { name: 'sku', label: 'SKU', required: true },
            { name: 'name', label: '产品名', required: true, full: true },
            { name: 'unit_price_cents', label: '单价（元）', type: 'number', moneyAsYuan: true, required: true },
            { name: 'product_category_id', label: '产品分类', type: 'select' },
            {
                name: 'status',
                label: '状态',
                type: 'select',
                value: 'active',
                options: [
                    { value: 'active', label: '启用' },
                    { value: 'discontinued', label: '停用' },
                ],
            },
        ];

        const asyncOptions = { product_category_id: loadCategories };

        return { service, fields, asyncOptions };
    },
});
</script>
