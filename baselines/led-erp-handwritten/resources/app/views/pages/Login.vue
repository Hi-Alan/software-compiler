<template>
    <div class="min-h-screen flex items-center justify-center bg-gray-100">
        <div class="bg-white p-8 rounded shadow-md w-96">
            <h1 class="text-xl font-semibold mb-6 text-center">
                {{ $t('login') }} — LED ERP
            </h1>

            <form @submit.prevent="submit">
                <div class="mb-4">
                    <label class="block text-sm mb-1">{{ $t('username') }}</label>
                    <input
                        v-model="form.email"
                        type="email"
                        class="w-full border rounded px-3 py-2"
                        required
                    />
                </div>

                <div class="mb-6">
                    <label class="block text-sm mb-1">{{ $t('password') }}</label>
                    <input
                        v-model="form.password"
                        type="password"
                        class="w-full border rounded px-3 py-2"
                        required
                    />
                </div>

                <div v-if="error" class="text-red-600 text-sm mb-4">{{ error }}</div>

                <button type="submit" class="w-full bg-blue-600 text-white rounded py-2">
                    {{ $t('login') }}
                </button>
            </form>
        </div>
    </div>
</template>

<script>
import { defineComponent, reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import axios from '../../plugins/axios';
import { useAuthStore } from '../../stores/auth';

/**
 * Track A login page (Fortify cookie session, realsee practice).
 * POST /login (web guard, CSRF cookie auto-attached by same-origin axios);
 * on success the auth store refreshes the session user and returns to the
 * originally requested page.
 */
export default defineComponent({
    name: 'Login',

    setup() {
        const route = useRoute();
        const router = useRouter();
        const authStore = useAuthStore();

        const form = reactive({
            email: '',
            password: '',
        });
        const error = ref('');

        async function submit() {
            error.value = '';
            try {
                await axios.post('/login', {
                    email: form.email,
                    password: form.password,
                });
                await authStore.getCurrentUser();
                router.push(route.query.redirect || { name: 'dashboard' });
            } catch (e) {
                error.value = e.response?.data?.message || '登录失败';
            }
        }

        return { form, error, submit };
    },
});
</script>
