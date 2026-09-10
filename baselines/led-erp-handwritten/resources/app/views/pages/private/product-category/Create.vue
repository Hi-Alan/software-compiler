<template>
    <EntityForm
        title="新建产品分类"
        :service="service"
        :fields="fields"
        back-route="product-category.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import ProductCategoryService from '../../../../services/ProductCategoryService';

export default defineComponent({
    name: 'ProductCategoryCreate',
    components: { EntityForm },
    setup() {
        const service = new ProductCategoryService();
        const fields = [
            { name: 'name', label: '分类名', required: true },
            { name: 'sort_order', label: '排序值', type: 'number', value: 0 },
            { name: 'is_sentinel', label: '内置标记', type: 'switch' },
        ];
        return { service, fields };
    },
});
</script>
