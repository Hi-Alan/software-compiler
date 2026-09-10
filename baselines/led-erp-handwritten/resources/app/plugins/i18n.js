import { createI18n } from 'vue-i18n';

import zhCN from '../lang/zh_CN.json';
import en from '../lang/en.json';

/**
 * Track A i18n plugin (realsee practice: trans('key;fallback') style keys).
 * M1 skeleton ships zh_CN + en minimal catalogs; UI copy is expanded per
 * module in M1-4.
 */
export default createI18n({
    legacy: false,
    locale: 'zh_CN',
    fallbackLocale: 'en',
    messages: {
        zh_CN: zhCN,
        en: en,
    },
});
