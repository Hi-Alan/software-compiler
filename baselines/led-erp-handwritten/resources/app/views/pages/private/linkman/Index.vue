<template>
    <EntityIndex
        title="联系人"
        :service="service"
        :columns="columns"
        :can-create="true"
        :create-route="'linkman.create'"
        :edit-route="'linkman.edit'"
        ability-key="linkman"
        :with="['partner']"
        search-placeholder="姓名 / 电话 / 邮箱"
    >
        <template #cell-partner_id="{ row }">
            {{ row.partner?.name || row.partner_id }}
        </template>
        <template #cell-is_primary="{ row }">
            <span
                class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full"
                :class="row.is_primary ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-700'"
            >
                {{ row.is_primary ? '是' : '否' }}
            </span>
        </template>
    </EntityIndex>
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import LinkmanService from '../../../../services/LinkmanService';

export default defineComponent({
    name: 'LinkmanIndex',
    components: { EntityIndex },
    setup() {
        const service = new LinkmanService();
        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'name', label: '姓名' },
            { field: 'partner_id', label: '所属单位' },
            { field: 'phone', label: '电话' },
            { field: 'email', label: '邮箱' },
            { field: 'is_primary', label: '主联系人' },
        ];
        return { service, columns };
    },
});
</script>
