<template>
    <EntityForm
        title="新建单位/合作伙伴"
        :service="service"
        :fields="fields"
        back-route="partner.index"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityForm from '../../../components/EntityForm.vue';
import PartnerService from '../../../../services/PartnerService';

export default defineComponent({
    name: 'PartnerCreate',
    components: { EntityForm },
    setup() {
        const service = new PartnerService();
        const fields = [
            { name: 'name', label: '单位名', required: true },
            { name: 'code', label: '编码', help: '留空自动生成（AutoCode A-only）' },
            {
                name: 'level',
                label: '等级',
                type: 'select',
                value: 'regular',
                options: [
                    { value: 'regular', label: '普通' },
                    { value: 'silver', label: '银牌' },
                    { value: 'gold', label: '金牌' },
                ],
            },
            { name: 'phone', label: '电话' },
            { name: 'region', label: '区域' },
        ];
        return { service, fields };
    },
});
</script>
