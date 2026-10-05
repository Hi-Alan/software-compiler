import axios from 'axios'

const http = axios.create({
  baseURL: '',
  timeout: 15000,
})

http.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = Number(error.response?.status ?? 0)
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
