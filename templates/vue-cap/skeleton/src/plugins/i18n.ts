import { createI18n } from 'vue-i18n'
import zhCN from '@/lang/zh_CN.json'
import en from '@/lang/en.json'

const saved = localStorage.getItem('scc_locale')
const locale = saved === 'en' || saved === 'zh_CN' ? saved : 'zh_CN'

export const i18n = createI18n({
  legacy: false,
  locale,
  fallbackLocale: 'zh_CN',
  messages: { zh_CN: zhCN, en },
})
