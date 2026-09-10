import { defineStore } from 'pinia';
import axios from '../plugins/axios';

/**
 * Track A auth store (realsee practice, M1-trimmed).
 * Same-origin cookie auth: getCurrentUser() probes the session; hasAbilities
 * consults the persisted ability list returned by the backend (/api/user or
 * a module abilities payload). Persisted to localStorage under currentUser.
 */
export const useAuthStore = defineStore('auth', {
    state: () => ({
        user: null,
        abilities: [],
    }),

    actions: {
        setUser(user) {
            this.user = user;
            if (user) {
                window.localStorage.setItem('currentUser', JSON.stringify(user));
            } else {
                window.localStorage.removeItem('currentUser');
            }
        },

        setAbilities(abilities) {
            this.abilities = abilities || [];
        },

        async getCurrentUser() {
            try {
                const { data } = await axios.get('/api/user');
                if (data && data.id) {
                    this.setUser(data);
                    return data;
                }
            } catch (error) {
                // 401/419 handled by the axios interceptor (redirect to /login)
            }
            this.setUser(null);
            return null;
        },

        hasAbilities(abilityNames) {
            const names = Array.isArray(abilityNames) ? abilityNames : [abilityNames];
            return names.every((name) => this.abilities.includes(name));
        },

        clearBrowserData() {
            this.setUser(null);
            this.abilities = [];
        },
    },
});
