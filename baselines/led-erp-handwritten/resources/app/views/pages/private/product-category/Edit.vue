<template>
    <EntityForm
        title="编辑产品分类"
        :service="service"
        :fields="fields"
        back-route="product-category.index"
        :edit-id="route.params.id"
    />
</template>

<script>
import { defineComponent } from 'vue';
import { useRoute } from 'vue-router';
import EntityForm from '../../../components/EntityForm.vue';
import ProductCategoryService from '../../../../services/ProductCategoryService';

export default defineComponent({
    name: 'ProductCategoryEdit',
    components: { EntityForm },
    setup() {
        const route = useRoute();
        const service = new ProductCategoryService();
        const fields = [
            { name: 'name', label: '分类名', required: true },
            { name: 'sort_order', label: '排序值', type: 'number' },
            { name: 'is_sentinel', label: '内置标记', type: 'switch' },
        ];
        return { route, service, fields };
    },
});
</script>
