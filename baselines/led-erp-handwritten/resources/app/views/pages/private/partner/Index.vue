<template>
    <EntityIndex
        title="单位/合作伙伴"
        :service="service"
        :columns="columns"
        :filters="filters"
        :can-create="true"
        :create-route="'partner.create'"
        :edit-route="'partner.edit'"
        ability-key="partner"
        search-placeholder="名称 / 编码 / 电话 / 区域"
    />
</template>

<script>
import { defineComponent } from 'vue';
import EntityIndex from '../../../components/EntityIndex.vue';
import PartnerService from '../../../../services/PartnerService';
import { partnerLevelBadge } from '../../../../helpers/data';

/**
 * Track A Partner list page. class-level abilities: both roles hold every
 * action (access-all master data), so the built-in edit/delete row buttons
 * always show for authenticated users.
 */
export default defineComponent({
    name: 'PartnerIndex',

    components: { EntityIndex },

    setup() {
        const service = new PartnerService();

        const columns = [
            { field: 'id', label: 'ID' },
            { field: 'name', label: '单位名' },
            { field: 'code', label: '编码' },
            { field: 'level', label: '等级', type: 'badge' },
            { field: 'phone', label: '电话' },
            { field: 'region', label: '区域' },
            { field: 'created_at', label: '创建时间' },
        ];

        const filters = [
            {
                field: 'level',
                label: '等级',
                options: [
                    { value: 'regular', label: '普通' },
                    { value: 'silver', label: '银牌' },
                    { value: 'gold', label: '金牌' },
                ],
            },
        ];

        // level badge 使用 Partner 专属色板
        const badges = {
            regular: partnerLevelBadge('regular'),
            silver: partnerLevelBadge('silver'),
            gold: partnerLevelBadge('gold'),
        };
        columns.find((c) => c.field === 'level').badgeMap = badges;

        return { service, columns, filters };
    },
});
</script>
