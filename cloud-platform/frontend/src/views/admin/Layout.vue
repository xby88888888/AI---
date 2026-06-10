<template>
  <el-container class="layout">
    <div v-if="isMobile && !isCollapsed" class="mobile-mask" @click="isCollapsed=true"></div>
    <el-aside :width="isCollapsed?'64px':'220px'" class="aside" :class="{ collapsed: isCollapsed, mobile: isMobile }">
      <div class="logo" v-show="!isCollapsed">AI Cloud 管理平台</div>
      <div class="logo-mini" v-show="isCollapsed">AI</div>
      <el-menu :default-active="activeMenu" router :collapse="menuCollapsed" background-color="#304156" text-color="#bfcbd9" active-text-color="#409EFF" @select="handleMenuSelect">
        <el-menu-item index="/admin/dashboard"><el-icon><DataLine /></el-icon><template #title>首页总览</template></el-menu-item>
        <el-menu-item index="/admin/channels"><el-icon><Connection /></el-icon><template #title>渠道商管理</template></el-menu-item>
        <el-menu-item index="/admin/models"><el-icon><Cpu /></el-icon><template #title>模型管理</template></el-menu-item>
        <el-menu-item index="/admin/zhanzhangs"><el-icon><UserFilled /></el-icon><template #title>站长管理</template></el-menu-item>
        <el-menu-item index="/admin/announcements"><el-icon><Bell /></el-icon><template #title>公告管理</template></el-menu-item>
        <el-menu-item index="/admin/orders"><el-icon><Sell /></el-icon><template #title>订单管理</template></el-menu-item>
        <el-menu-item index="/admin/recharge-packages"><el-icon><Sell /></el-icon><template #title>套餐设置</template></el-menu-item>
        <el-menu-item index="/admin/config"><el-icon><Setting /></el-icon><template #title>系统配置</template></el-menu-item>
        <el-menu-item index="/admin/api-docs"><el-icon><Document /></el-icon><template #title>接口文档</template></el-menu-item>
        <el-menu-item index="/admin/ai-logs"><el-icon><Document /></el-icon><template #title>AI日志</template></el-menu-item>
        <el-menu-item index="/admin/logs"><el-icon><Document /></el-icon><template #title>日志中心</template></el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <el-button class="menu-toggle" @click="isCollapsed=!isCollapsed" text>
          <el-icon :size="20"><Fold v-if="!isCollapsed" /><Expand v-else /></el-icon>
        </el-button>
        <span style="flex:1;font-size:14px">{{ $route.meta?.title || $route.name }}</span>
        <el-dropdown @command="handleCommand">
          <span class="user-info">{{ username }} <el-icon><ArrowDown /></el-icon></span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="profile">账号设置</el-dropdown-item>
              <el-dropdown-item command="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>
      <el-main class="layout-main"><router-view /></el-main>
    </el-container>
  </el-container>

  <el-dialog title="管理员账号设置" v-model="profileDialog" width="460px">
    <el-form label-width="100px">
      <el-form-item label="用户名"><el-input v-model="profileForm.username" /></el-form-item>
      <el-form-item label="昵称"><el-input v-model="profileForm.nickname" /></el-form-item>
      <el-form-item label="原密码"><el-input v-model="profileForm.old_password" type="password" show-password placeholder="修改密码时必填" /></el-form-item>
      <el-form-item label="新密码"><el-input v-model="profileForm.password" type="password" show-password placeholder="留空则不修改" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="profileDialog=false">取消</el-button>
      <el-button type="primary" @click="saveProfile">保存</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Fold, Expand } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { adminProfile, updateAdminProfile } from '../../api'

const route = useRoute()
const router = useRouter()
const username = ref(localStorage.getItem('username') || 'admin')
const activeMenu = computed(() => route.path)
const isMobile = ref(window.innerWidth < 768)
const isCollapsed = ref(isMobile.value)
const menuCollapsed = computed(() => !isMobile.value && isCollapsed.value)
const profileDialog = ref(false)
const profileForm = ref({ username: '', nickname: '', old_password: '', password: '' })

const handleResize = () => {
  isMobile.value = window.innerWidth < 768
  if (isMobile.value) isCollapsed.value = true
}

onMounted(() => window.addEventListener('resize', handleResize))
onBeforeUnmount(() => window.removeEventListener('resize', handleResize))

const handleMenuSelect = () => {
  if (isMobile.value) isCollapsed.value = true
}

const handleCommand = (cmd) => {
  if (cmd === 'profile') {
    openProfile()
    return
  }
  if (cmd === 'logout') {
    localStorage.clear()
    router.push('/admin/login')
  }
}

const openProfile = async () => {
  const res = await adminProfile()
  profileForm.value = { username: res.data?.username || '', nickname: res.data?.nickname || '', old_password: '', password: '' }
  profileDialog.value = true
}

const saveProfile = async () => {
  await updateAdminProfile(profileForm.value)
  if (profileForm.value.username) {
    localStorage.setItem('username', profileForm.value.username)
    username.value = profileForm.value.username
  }
  ElMessage.success('保存成功，重新登录后账号信息完全生效')
  profileDialog.value = false
}
</script>

<style scoped>
.layout { min-height: 100vh; }
.aside { background: #304156; overflow-y: auto; transition: width 0.3s; flex-shrink: 0; }
.aside.collapsed { overflow: hidden; }
.logo { height: 60px; line-height: 60px; text-align: center; color: #fff; font-size: 16px; font-weight: bold; border-bottom: 1px solid #1f2d3d; overflow: hidden; white-space: nowrap; }
.logo-mini { height: 60px; line-height: 60px; text-align: center; color: #fff; font-size: 20px; font-weight: bold; }
.header { display: flex; align-items: center; background: #fff; border-bottom: 1px solid #e6e6e6; padding: 0 12px; font-size: 14px; gap: 8px; position: sticky; top: 0; z-index: 20; }
.menu-toggle { border: none; }
.user-info { cursor: pointer; display: flex; align-items: center; gap: 4px; }
.layout-main { background: #f5f7fa; }
@media (max-width: 768px) {
  .layout { display: block; }
  .aside { position: fixed; left: 0; top: 0; bottom: 0; z-index: 100; width: 220px !important; box-shadow: 2px 0 10px rgba(0,0,0,.18); transform: translateX(0); transition: transform .25s ease; }
  .aside.collapsed { transform: translateX(-100%); }
  .aside.mobile .el-menu { width: 220px !important; }
  .header { height: 52px; padding-left: 12px; }
  .header > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .layout-main { padding-top: 12px; }
  .mobile-mask { position: fixed; inset: 0; background: rgba(0,0,0,.35); z-index: 90; }
}
</style>
