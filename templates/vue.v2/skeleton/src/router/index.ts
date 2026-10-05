import { createRouter, createWebHistory } from 'vue-router'
import { routes } from './scc_routes'

// Hand-owned entry: wrap or extend router here.
// IR-generated route table lives in scc_routes.ts (overwritten on compile).
const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
