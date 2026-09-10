<template>
    <EntityForm
        title="编辑联系人"
        :service="service"
        :fields="fields"
        :async-options="asyncOptions"
        back-route="linkman.index"
        :edit-id="route.params.id"
    />
</template>

<script>
import { defineComponent } from 'vue';
import { useRoute } from 'vue-router';
import EntityForm from '../../../components/EntityForm.vue';
import LinkmanService from '../../../../services/LinkmanService';
import PartnerService from '../../../../services/PartnerService';

export default defineComponent({
    name: 'LinkmanEdit',
    components: { EntityForm },
    setup() {
        const route = useRoute();
        const service = new LinkmanService();
        const partnerService = new PartnerService();

        async function loadPartners() {
            const response = await partnerService.index({ '@pageSize': 100 });
            const records = response.data?.data || [];
            return records.map((p) => ({ value: p.id, label: p.name }));
        }

        const fields = [
            { name: 'name', label: '姓名', required: true },
            { name: 'partner_id', label: '所属单位', type: 'select', required: true },
            { name: 'phone', label: '电话' },
            { name: 'email', label: '邮箱' },
            { name: 'is_primary', label: '主联系人', type: 'switch' },
        ];

        const asyncOptions = { partner_id: loadPartners };

        return { route, service, fields, asyncOptions };
    },
});
</script>
