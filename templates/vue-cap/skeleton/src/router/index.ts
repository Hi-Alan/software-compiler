import { createRouter, createWebHistory } from 'vue-router'
import { routes } from './scc_routes'
import Login from '@/views/auth/Login.vue'

// Hand-owned entry: wrap or extend router here.
// IR-generated route table lives in scc_routes.ts (overwritten on compile).
const router = createRouter({
  history: createWebHistory(),
  routes: [
    ...routes,
    { path: '/login', name: 'login', component: Login, meta: { public: true } },
  ],
})

const PUBLIC_PATHS = ['/login']

router.beforeEach((to) => {
  if (PUBLIC_PATHS.includes(to.path)) {
    return true
  }
  const token = localStorage.getItem('scc_token')
  if (to.meta.requiresAuth !== false && !token) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router
