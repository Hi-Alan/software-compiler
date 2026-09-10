<template>
    <div>
        <p class="text-gray-500 mb-4">
            LED ERP · 订货-履约演示（Track A 手写基线）。
        </p>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            <router-link
                v-for="card in cards"
                :key="card.route"
                :to="{ name: card.route }"
                class="bg-white rounded-lg shadow-sm border border-gray-200 p-5 hover:border-blue-300 hover:shadow"
            >
                <h3 class="font-semibold text-gray-800">{{ card.label }}</h3>
                <p class="mt-1 text-xs text-gray-400">{{ card.desc }}</p>
            </router-link>
        </div>
    </div>
</template>

<script>
import { defineComponent } from 'vue';

/**
 * Track A dashboard landing (module entry grid). Rendered inside
 * PrivateLayout: the sidebar/top-bar/logout live in the layout shell.
 */
export default defineComponent({
    name: 'Dashboard',

    setup() {
        const cards = [
            { label: '单位/合作伙伴', desc: '主档 · 公共数据', route: 'partner.index' },
            { label: '联系人', desc: '主档 · 归属客户', route: 'linkman.index' },
            { label: '产品分类', desc: '主档 · 字典', route: 'product-category.index' },
            { label: '产品', desc: '主档 · 公共数据', route: 'product.index' },
            { label: '报价单', desc: '单据 · 四态流转', route: 'quotation.index' },
            { label: '销售订单', desc: '单据 · 三态流转', route: 'sales-order.index' },
        ];

        return { cards };
    },
});
</script>
