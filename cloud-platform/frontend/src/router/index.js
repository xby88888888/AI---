import { createRouter, createWebHashHistory } from 'vue-router'
import { installStatus } from '../api'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: () => import('../views/Home.vue')
  },
  {
    path: '/install',
    name: 'Install',
    component: () => import('../views/Install.vue')
  },
  {
    path: '/admin/login',
    name: 'AdminLogin',
    component: () => import('../views/admin/Login.vue')
  },
  {
    path: '/zz/login',
    name: 'ZZLogin',
    component: () => import('../views/zhanzhang/Login.vue')
  },
  {
    path: '/zz/register',
    name: 'ZZRegister',
    component: () => import('../views/zhanzhang/Register.vue')
  },
  {
    path: '/admin',
    component: () => import('../views/admin/Layout.vue'),
    children: [
      { path: '', redirect: '/admin/dashboard' },
      { path: 'dashboard', name: 'Dashboard', component: () => import('../views/admin/Dashboard.vue') },
      { path: 'channels', name: 'Channels', component: () => import('../views/admin/Channels.vue') },
      { path: 'models', name: 'Models', component: () => import('../views/admin/Models.vue') },
      { path: 'zhanzhangs', name: 'ZhanZhangs', component: () => import('../views/admin/ZhanZhangs.vue') },
      { path: 'announcements', name: 'Announcements', component: () => import('../views/admin/Announcements.vue') },
      { path: 'orders', name: 'Orders', component: () => import('../views/admin/Orders.vue') },
      { path: 'recharge-packages', name: 'RechargePackages', component: () => import('../views/admin/RechargePackages.vue') },
      { path: 'config', name: 'SysConfig', component: () => import('../views/admin/SysConfig.vue') },
      { path: 'api-docs', name: 'ApiDocs', component: () => import('../views/admin/ApiDocs.vue') },
      { path: 'ai-logs', name: 'AdminAILogs', component: () => import('../views/admin/AILogs.vue') },
      { path: 'logs', name: 'Logs', component: () => import('../views/admin/Logs.vue') }
    ]
  },
  {
    path: '/zz',
    component: () => import('../views/zhanzhang/Layout.vue'),
    children: [
      { path: '', redirect: '/zz/dashboard' },
      { path: 'dashboard', name: 'ZZDashboard', component: () => import('../views/zhanzhang/Dashboard.vue') },
      { path: 'recharge', name: 'ZZRecharge', component: () => import('../views/zhanzhang/Recharge.vue') },
      { path: 'custom-models', name: 'ZZCustomModels', component: () => import('../views/zhanzhang/CustomModels.vue') },
      { path: 'official-models', name: 'ZZOfficialModels', component: () => import('../views/zhanzhang/OfficialModels.vue') },
      { path: 'ai-logs', name: 'ZZAILogs', component: () => import('../views/zhanzhang/AILogs.vue') },
      { path: 'profile', name: 'ZZProfile', component: () => import('../views/zhanzhang/Profile.vue') },
      { path: 'bills', name: 'ZZBills', component: () => import('../views/zhanzhang/Bills.vue') }
    ]
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach(async (to, from, next) => {
  if (!localStorage.getItem('installed')) {
    try {
      const res = await installStatus()
      localStorage.setItem('installed', res.data?.installed ? '1' : '0')
    } catch (e) {
      localStorage.setItem('installed', '1')
    }
  }
  if (localStorage.getItem('installed') === '0' && to.path !== '/install') {
    next('/install')
    return
  }
  const token = localStorage.getItem('token')
  const role = localStorage.getItem('role')
  if (to.path.startsWith('/admin') && to.path !== '/admin/login') {
    if (!token || role !== 'admin') {
      next('/admin/login')
      return
    }
  }
  if (to.path.startsWith('/zz') && to.path !== '/zz/login' && to.path !== '/zz/register') {
    if (!token || role !== 'zhanzhang') {
      next('/zz/login')
      return
    }
  }
  next()
})

export default router
