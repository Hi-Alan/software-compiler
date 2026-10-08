import { createApp } from 'vue'
import { createPinia } from 'pinia'
import TDesign from 'tdesign-vue-next'
import 'tdesign-vue-next/es/style/index.css'
import App from './App.vue'
import router from './router'
import { i18n } from './plugins/i18n'

createApp(App).use(createPinia()).use(router).use(TDesign).use(i18n).mount('#app')
