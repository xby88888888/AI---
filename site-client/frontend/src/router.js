import { createRouter, createWebHistory } from 'vue-router'
import { request } from './api'
import Layout from './views/Layout.vue'
import Install from './views/Install.vue'
import Login from './views/Login.vue'
import Dashboard from './views/Dashboard.vue'
import CloudConfig from './views/CloudConfig.vue'
import Models from './views/Models.vue'
import Users from './views/Users.vue'
import Orders from './views/Orders.vue'
import Logs from './views/Logs.vue'
import Settings from './views/Settings.vue'
import Operations from './views/Operations.vue'
import H5Home from './views/H5Home.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/h5' },
    { path: '/h5', component: H5Home },
    { path: '/install', component: Install },
    { path: '/login', component: Login },
    { path: '/admin', redirect: '/dashboard' },
    {
      path: '/',
      component: Layout,
      children: [
        { path: 'dashboard', component: Dashboard },
        { path: 'cloud', component: CloudConfig },
        { path: 'models', component: Models },
        { path: 'users', component: Users },
        { path: 'orders', component: Orders },
        { path: 'logs', component: Logs },
        { path: 'operations', component: Operations },
        { path: 'settings', component: Settings }
      ]
    }
  ]
})

router.beforeEach(async (to) => {
  if (to.query?.domain) localStorage.setItem('zz_site_domain', String(to.query.domain))
  if (to.path === '/login' && !localStorage.getItem('zz_token')) {
    localStorage.removeItem('zz_token')
  }
  const res = await fetch('/api/install/status').then((r) => r.json()).catch(() => ({ data: { installed: false } }))
  const installed = !!res.data?.installed
  const token = localStorage.getItem('zz_token')
  if (!installed && !['/install', '/h5', '/'].includes(to.path)) return '/install'
  if (installed && to.path === '/install') return '/h5'
  const adminPaths = ['/dashboard', '/cloud', '/models', '/users', '/orders', '/logs', '/operations', '/settings', '/admin']
  if (installed && !token && adminPaths.includes(to.path)) return '/login'
})

export default router
