<template>
  <el-container class="layout">
    <div v-if="isMobile && !isCollapsed" class="mobile-mask" @click="isCollapsed=true"></div>
    <el-aside :width="isCollapsed?'64px':'200px'" class="aside" :class="{ collapsed: isCollapsed, mobile: isMobile }">
      <div class="logo" v-show="!isCollapsed">站长面板</div>
      <div class="logo-mini" v-show="isCollapsed">站</div>
      <el-menu :default-active="activeMenu" router :collapse="menuCollapsed" background-color="#304156" text-color="#bfcbd9" active-text-color="#409EFF" @select="handleMenuSelect">
        <el-menu-item index="/zz/dashboard"><el-icon><DataLine /></el-icon><template #title>首页总览</template></el-menu-item>
        <el-menu-item index="/zz/recharge"><el-icon><Wallet /></el-icon><template #title>在线充值</template></el-menu-item>
        <el-menu-item v-if="permissions.can_manage_custom_model" index="/zz/custom-models"><el-icon><SetUp /></el-icon><template #title>自定义模型</template></el-menu-item>
        <el-menu-item index="/zz/official-models"><el-icon><View /></el-icon><template #title>官方模型</template></el-menu-item>
        <el-menu-item index="/zz/ai-logs"><el-icon><Tickets /></el-icon><template #title>AI日志</template></el-menu-item>
        <el-menu-item index="/zz/bills"><el-icon><Tickets /></el-icon><template #title>账单流水</template></el-menu-item>
        <el-menu-item index="/zz/profile"><el-icon><User /></el-icon><template #title>个人中心</template></el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <el-button class="menu-toggle" @click="isCollapsed=!isCollapsed" text>
          <el-icon :size="20"><Fold v-if="!isCollapsed" /><Expand v-else /></el-icon>
        </el-button>
        <span style="flex:1;font-size:14px">站长控制台 - {{ username }}</span>
        <el-dropdown @command="handleCommand">
          <span class="user-info">{{ username }} <el-icon><ArrowDown /></el-icon></span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>
      <el-main class="layout-main"><router-view /></el-main>
    </el-container>
    <el-dialog v-model="bindEmailDialog" title="绑定邮箱" width="460px" :close-on-click-modal="false" :show-close="false">
      <el-alert title="为了保障账户安全，请先绑定邮箱后继续使用站长面板。" type="warning" show-icon style="margin-bottom:14px" />
      <el-form label-width="90px">
        <el-form-item label="邮箱"><el-input v-model="bindEmailForm.email" placeholder="请输入邮箱" /></el-form-item>
        <el-form-item label="验证码"><el-input v-model="bindEmailForm.new_email_code" style="width:180px;margin-right:8px" /><el-button @click="sendBindEmailCode">发送验证码</el-button></el-form-item>
      </el-form>
      <template #footer><el-button type="primary" @click="bindEmail">完成绑定</el-button></template>
    </el-dialog>
    <el-dialog v-model="upgradeTipDialog" title="功能受限" width="460px">
      <el-alert :title="permissions.free_reason || '免费版不支持该功能，请升级授权版'" type="warning" show-icon :closable="false" />
      <template #footer><el-button @click="upgradeTipDialog=false">稍后</el-button><el-button type="primary" @click="goUpgrade">去升级</el-button></template>
    </el-dialog>
  </el-container>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Fold, Expand } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { zzPermissions, zzSendProfileEmailCode, zzUpdateProfile } from '../../api'

const route = useRoute()
const router = useRouter()
const username = localStorage.getItem('username') || 'user'
const activeMenu = computed(() => route.path)
const isMobile = ref(window.innerWidth < 768)
const isCollapsed = ref(isMobile.value)
const menuCollapsed = computed(() => !isMobile.value && isCollapsed.value)
const permissions = ref({ can_manage_custom_model: false, can_use_custom_model: false, can_test_model: false, can_use_cloud_api: true })
const bindEmailDialog = ref(false)
const upgradeTipDialog = ref(false)
const bindEmailForm = ref({ email: '', new_email_code: '' })

onMounted(async () => {
  try {
    const res = await zzPermissions()
    permissions.value = res.data || permissions.value
    bindEmailDialog.value = permissions.value.email_bound === false
    guardFeatureRoute()
  } catch {}
})

function guardFeatureRoute() {
  if (route.path === '/zz/model-test') {
    router.replace('/zz/dashboard')
    return
  }
  const blocked = route.path === '/zz/custom-models' && !permissions.value.can_manage_custom_model
  if (blocked) {
    upgradeTipDialog.value = true
    router.replace('/zz/dashboard')
  }
}

function goUpgrade() {
  upgradeTipDialog.value = false
  router.push('/zz/dashboard')
}

const sendBindEmailCode = async () => {
  if (!bindEmailForm.value.email) return ElMessage.warning('请输入邮箱')
  const res = await zzSendProfileEmailCode({ email: bindEmailForm.value.email, type: 'new' })
  if (res.code === 200) ElMessage.success(res.msg || '验证码已发送')
  else ElMessage.error(res.msg || '发送失败')
}

const bindEmail = async () => {
  if (!bindEmailForm.value.email || !bindEmailForm.value.new_email_code) return ElMessage.warning('请填写邮箱和验证码')
  const res = await zzUpdateProfile({ email: bindEmailForm.value.email, new_email_code: bindEmailForm.value.new_email_code })
  if (res.code === 200) {
    ElMessage.success('邮箱绑定成功')
    bindEmailDialog.value = false
    permissions.value.email_bound = true
  } else {
    ElMessage.error(res.msg || '绑定失败')
  }
}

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
  if (cmd === 'logout') { localStorage.clear(); router.push('/zz/login') }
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
  .aside { position: fixed; left: 0; top: 0; bottom: 0; z-index: 100; width: 200px !important; box-shadow: 2px 0 10px rgba(0,0,0,.18); transform: translateX(0); transition: transform .25s ease; }
  .aside.collapsed { transform: translateX(-100%); }
  .aside.mobile .el-menu { width: 200px !important; }
  .header { height: 52px; padding-left: 12px; }
  .header > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .layout-main { padding-top: 12px; }
  .mobile-mask { position: fixed; inset: 0; background: rgba(0,0,0,.35); z-index: 90; }
}
</style>
