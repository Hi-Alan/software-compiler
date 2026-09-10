import { defineStore } from 'pinia'
import http from '@/services/http'

interface AuthUser {
  id: number
  name: string
  email: string
  role: string
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('scc_token') ?? '',
    user: null as AuthUser | null,
  }),
  getters: {
    authenticated: (state) => state.token !== '',
    role: (state) => state.user?.role ?? '',
  },
  actions: {
    async login(email: string, password: string) {
      const { data } = await http.post('/auth/login', { email, password })
      this.token = data.token
      this.user = data.user
      localStorage.setItem('scc_token', data.token)
      return this.user
    },
    async logout() {
      try {
        await http.post('/auth/logout')
      } finally {
        this.token = ''
        this.user = null
        localStorage.removeItem('scc_token')
      }
    },
    clearSession() {
      this.token = ''
      this.user = null
      localStorage.removeItem('scc_token')
    },
  },
})
