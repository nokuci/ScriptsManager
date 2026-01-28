import { createRouter, createWebHistory } from 'vue-router'
import Home from './components/Home.vue'
import ApiDbCheck from './components/ApiDbCheck.vue'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home
  },
  {
    path: '/api-db-check',
    name: 'ApiDbCheck',
    component: ApiDbCheck
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
