import { createRouter, createWebHashHistory } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'

const routes = [
  {
    path: '/',
    component: AppLayout,
    children: []
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

export default router
