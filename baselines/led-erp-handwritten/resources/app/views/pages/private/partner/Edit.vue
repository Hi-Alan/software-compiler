<template>
    <EntityForm
        title="编辑单位/合作伙伴"
        :service="service"
        :fields="fields"
        back-route="partner.index"
        :edit-id="route.params.id"
    />
</template>

<script>
import { defineComponent } from 'vue';
import { useRoute } from 'vue-router';
import EntityForm from '../../../components/EntityForm.vue';
import PartnerService from '../../../../services/PartnerService';

export default defineComponent({
    name: 'PartnerEdit',
    components: { EntityForm },
    setup() {
        const route = useRoute();
        const service = new PartnerService();
        const fields = [
            { name: 'name', label: '单位名', required: true },
            { name: 'code', label: '编码' },
            {
                name: 'level',
                label: '等级',
                type: 'select',
                options: [
                    { value: 'regular', label: '普通' },
                    { value: 'silver', label: '银牌' },
                    { value: 'gold', label: '金牌' },
                ],
            },
            { name: 'phone', label: '电话' },
            { name: 'region', label: '区域' },
        ];
        return { route, service, fields };
    },
});
</script>
