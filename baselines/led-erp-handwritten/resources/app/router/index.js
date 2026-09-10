import { createRouter, createWebHistory } from 'vue-router';
import { useAuthStore } from '../stores/auth';
import routes from './routes';

/**
 * Track A router (realsee guard chain, M1-trimmed to C18 subset):
 *   requiresAuth    -> must be authenticated
 *   requiresAbility -> auth + ability (from backend-provided list)
 * Owner-level guard (meta.isOwner) and 3-tier route abilities expand with
 * entity policies in M1-4.
 */
const router = createRouter({
    history: createWebHistory('/panel'),
    routes,
});

router.beforeEach(async (to) => {
    const authStore = useAuthStore();

    const requiresAuth = to.meta.requiresAuth ?? false;
    const requiresAbility = to.meta.requiresAbility ?? null;

    if (!authStore.user) {
        await authStore.getCurrentUser();
    }

    if (requiresAuth && !authStore.user) {
        return { name: 'login', query: { redirect: to.fullPath } };
    }

    if (requiresAbility && requiresAuth && !authStore.hasAbilities(requiresAbility)) {
        return { name: 'dashboard' };
    }

    return true;
});

export default router;
