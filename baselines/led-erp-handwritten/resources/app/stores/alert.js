import { defineStore } from 'pinia';

/**
 * Track A alert store (realsee practice). Global success/error messages
 * surfaced by the layout shell; M1-3 skeleton keeps it minimal.
 */
export const useAlertStore = defineStore('alert', {
    state: () => ({
        messages: [],
    }),

    actions: {
        success(message) {
            this.push('success', message);
        },

        error(message) {
            this.push('error', message);
        },

        push(type, message) {
            if (!message) {
                return;
            }
            this.messages.push({ type, message });
        },

        clear() {
            this.messages = [];
        },
    },
});
