<template>
    <div class="min-h-screen bg-gray-50 flex">
        <!-- 侧边菜单 -->
        <aside class="w-56 bg-gray-800 text-gray-200 flex flex-col shrink-0">
            <div class="px-5 py-4 border-b border-gray-700 font-semibold text-white">
                LED ERP
            </div>
            <nav class="flex-1 py-3 overflow-y-auto">
                <router-link
                    v-for="item in menuItems"
                    :key="item.name"
                    :to="{ name: item.route }"
                    class="block px-5 py-2.5 text-sm hover:bg-gray-700"
                    active-class="bg-gray-700 text-white"
                    exact-active-class="bg-gray-700 text-white"
                >
                    {{ item.label }}
                </router-link>
            </nav>
            <div class="px-5 py-3 border-t border-gray-700 text-xs text-gray-400">
                Track A · realsee practice
            </div>
        </aside>

        <!-- 主区 -->
        <div class="flex-1 flex flex-col min-w-0">
            <header class="bg-white border-b border-gray-200 px-6 py-3 flex justify-between items-center">
                <h1 class="font-semibold text-gray-800">{{ $t('app_title') }}</h1>
                <div class="flex items-center gap-4 text-sm">
                    <span class="text-gray-600">
                        {{ authStore.user?.name || authStore.user?.email || '-' }}
                    </span>
                    <button
                        type="button"
                        class="text-gray-500 hover:text-gray-800"
                        @click="logout"
                    >
                        {{ $t('logout') }}
                    </button>
                </div>
            </header>

            <!-- 全局 alert -->
            <div v-if="alertStore.messages.length" class="px-6 pt-3">
                <div
                    v-for="(message, index) in alertStore.messages"
                    :key="index"
                    class="rounded px-4 py-2.5 text-sm mb-2 flex justify-between items-center"
                    :class="message.type === 'error'
                        ? 'bg-red-50 border border-red-200 text-red-700'
                        : 'bg-green-50 border border-green-200 text-green-700'"
                >
                    <span>{{ message.message }}</span>
                    <button type="button" class="opacity-60 hover:opacity-100" @click="dismiss(index)">
                        ✕
                    </button>
                </div>
            </div>

            <main class="flex-1 p-6 overflow-auto">
                <router-view />
            </main>
        </div>
    </div>
</template>

<script>
import { defineComponent, computed } from 'vue';
import { useRouter } from 'vue-router';
import axios from '../../plugins/axios';
import { useAuthStore } from '../../stores/auth';
import { useAlertStore } from '../../stores/alert';

/**
 * Track A private layout (realsee practice, M1-trimmed).
 * Sidebar + top bar wrap the authenticated module routes; alerts surfaced
 * from the alert store are rendered here so pages/components stay dumb.
 */
export default defineComponent({
    name: 'PrivateLayout',

    setup() {
        const router = useRouter();
        const authStore = useAuthStore();
        const alertStore = useAlertStore();

        const menuItems = computed(() => [
            { label: '工作台', route: 'dashboard' },
            { label: '单位/合作伙伴', route: 'partner.index' },
            { label: '联系人', route: 'linkman.index' },
            { label: '产品分类', route: 'product-category.index' },
            { label: '产品', route: 'product.index' },
            { label: '报价单', route: 'quotation.index' },
            { label: '订货单', route: 'sales-order.index' },
            { label: '发货单', route: 'delivery-order.index' },
            { label: '收款单', route: 'receipt.index' },
            { label: '经销商余额', route: 'partner-balance.index' },
        ]);

        async function logout() {
            try {
                await axios.post('/logout');
            } finally {
                authStore.clearBrowserData();
                router.push({ name: 'login' });
            }
        }

        function dismiss(index) {
            alertStore.messages.splice(index, 1);
        }

        return { authStore, alertStore, menuItems, logout, dismiss };
    },
});
</script>
