<template>
  <el-container class="admin-shell">
    <div v-if="mobileOpen" class="mobile-mask" @click="mobileOpen = false"></div>
    <el-aside width="238px" :class="['sidebar', { open: mobileOpen }]">
      <div class="logo">
        <div class="logo-mark">AI</div>
        <div><strong>站长客户端</strong><span>Site Console</span></div>
        <el-button class="side-close" text @click="mobileOpen = false">收起</el-button>
      </div>
      <el-menu router :default-active="$route.path" class="side-menu" @select="mobileOpen = false">
        <el-menu-item index="/dashboard"><el-icon><DataBoard /></el-icon><span>后台首页</span></el-menu-item>
        <el-menu-item index="/cloud"><el-icon><Connection /></el-icon><span>云端配置</span></el-menu-item>
        <el-menu-item index="/models"><el-icon><Operation /></el-icon><span>模型管理</span></el-menu-item>
        <el-menu-item index="/users"><el-icon><User /></el-icon><span>用户管理</span></el-menu-item>
        <el-menu-item index="/orders"><el-icon><Tickets /></el-icon><span>订单套餐</span></el-menu-item>
        <el-menu-item index="/logs"><el-icon><Document /></el-icon><span>使用日志</span></el-menu-item>
        <el-menu-item index="/operations"><el-icon><Bell /></el-icon><span>运营中心</span></el-menu-item>
        <el-menu-item index="/settings"><el-icon><Setting /></el-icon><span>站点设置</span></el-menu-item>
      </el-menu>
      <div class="sidebar-footer">
        <a href="/h5" target="_blank" class="h5-link">
          <el-icon><Monitor /></el-icon>
          <span>H5 预览</span>
          <el-icon class="ext-icon"><TopRight /></el-icon>
        </a>
      </div>
    </el-aside>
    <el-container>
      <el-header class="topbar">
        <div class="top-title">
          <el-button class="menu-toggle" type="primary" plain @click="mobileOpen = true">菜单</el-button>
          <div>
            <h2>{{ pageTitle }}</h2>
            <p>{{ pageDesc }}</p>
          </div>
        </div>
        <el-button @click="logout">退出登录</el-button>
      </el-header>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { DataBoard, Connection, Operation, User, Tickets, Document, Setting, Monitor, TopRight, Bell } from '@element-plus/icons-vue'
import { post } from '../api'

const route = useRoute()
const router = useRouter()
const mobileOpen = ref(false)

const pageMeta = {
  '/dashboard': { title: '后台首页', desc: '查看云端连接状态、统计数据和最近调用记录' },
  '/cloud': { title: '云端配置', desc: '配置 PID、API Key 和云端地址，完成授权验证' },
  '/models': { title: '模型管理', desc: '同步云端模型，配置本地售卖价格和显示设置' },
  '/users': { title: '用户管理', desc: '管理 H5 用户账户、余额和钻石资产' },
  '/orders': { title: '订单套餐', desc: '配置 H5 用户可购买的充值套餐' },
  '/logs': { title: '使用日志', desc: '查看 H5 用户的调用记录和扣费明细' },
  '/operations': { title: '运营中心', desc: '任务巡检、资产流水、补单、备份、通知和操作日志' },
  '/settings': { title: '站点设置', desc: '配置 H5 站点名称、公告和功能开关' },
}
const pageTitle = computed(() => pageMeta[route.path]?.title || '站长后台')
const pageDesc = computed(() => pageMeta[route.path]?.desc || '')

async function logout() {
  await post('/api/logout')
  localStorage.removeItem('zz_token')
  router.replace('/login')
}
</script>

<style>
.sidebar-footer {
  margin-top: auto;
  padding: 12px;
  border-top: 1px solid rgba(255,255,255,.08);
}
.h5-link {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 12px;
  color: #94a3b8;
  text-decoration: none;
  font-size: 14px;
  transition: background .15s, color .15s;
}
.h5-link:hover { background: rgba(255,255,255,.08); color: #fff; }
.h5-link .ext-icon { margin-left: auto; font-size: 12px; }
.sidebar { display: flex; flex-direction: column; }
.side-menu { flex: 1; }
</style>
