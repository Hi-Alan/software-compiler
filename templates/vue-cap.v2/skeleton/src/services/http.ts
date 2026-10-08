import axios from 'axios'

// Central HTTP client (vue-cap). Attaches the Sanctum bearer token on every
// request and routes 401 responses to the login screen. UI surfaces errors via
// the scc:http-error event consumed by App.vue / list pages.
const http = axios.create({
  baseURL: '',
  timeout: 15000,
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem('scc_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = Number(error.response?.status ?? 0)
    if (status === 401) {
      localStorage.removeItem('scc_token')
      if (!window.location.pathname.startsWith('/login')) {
        window.location.href = '/login'
      }
    }
    const fallback = status === 401
      ? '需要认证后才能执行此操作'
      : status === 403
        ? '当前用户无权执行此操作'
        : status === 422
          ? '提交的数据未通过校验'
          : '请求失败，请稍后重试'
    const message = String(error.response?.data?.message ?? fallback)
    window.dispatchEvent(new CustomEvent('scc:http-error', {
      detail: { status, message },
    }))
    return Promise.reject(error)
  },
)

export default http
