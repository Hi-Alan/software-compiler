import { createApp } from 'vue';
import { createPinia } from 'pinia';
import i18n from './plugins/i18n';
import App from './App.vue';
import router from './router';

/**
 * Track A frontend entry (realsee practice, M1-trimmed).
 * Blade same-origin shell: the SPA mounts on the page rendered by
 * routes/web.php (view 'app'), auth stays cookie-based via Fortify/Sanctum
 * stateful guards. M1-3 only wires the skeleton; entity pages land in M1-4.
 */
async function bootstrap() {
    const app = createApp(App);

    app.use(createPinia());
    app.use(router);
    app.use(i18n);

    app.mount('#app');
}

bootstrap().catch((err) => {
    console.error('[bootstrap] failed to mount app', err);
});
