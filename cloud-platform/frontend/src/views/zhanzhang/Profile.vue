<template>
  <div class="profile-page">
    <div class="profile-hero">
      <div>
        <p class="eyebrow">ACCOUNT CENTER</p>
        <h3>个人中心</h3>
        <p>管理账户资料、通知偏好和授权域名。</p>
      </div>
      <div class="hero-balance">
        <span>账户余额</span>
        <strong>{{ money(info.balance) }} 元</strong>
      </div>
    </div>

    <el-row :gutter="16" class="status-grid">
      <el-col :xs="24" :sm="12" :lg="6"><StatusCard title="月租状态" :value="monthlyFeeActive ? '已开通' : '未开通'" :danger="!monthlyFeeActive" /></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><StatusCard title="月租到期" :value="formatDate(info.monthly_fee_exp)" :danger="isExpired" /></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><StatusCard title="授权版本" :value="info.auth_version==='pro'?'授权版':'免费版'" /></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><StatusCard title="域名修改次数" :value="`${info.domain_change_left || 0} 次`" /></el-col>
    </el-row>

    <el-row :gutter="18">
      <el-col :xs="24" :lg="14">
        <el-card class="panel-card">
          <template #header><b>账户资料</b></template>
          <el-form label-width="100px">
            <el-form-item label="用户名"><el-input :model-value="info.username" disabled /></el-form-item>
            <el-form-item label="PID"><el-input :model-value="info.pid" disabled /></el-form-item>
            <el-form-item label="API Key">
              <el-input :model-value="info.api_key || '未生成'" disabled>
                <template #append><el-button :disabled="!permissions.can_regenerate_key" @click="regenerateKey">{{ info.api_key ? '重新生成' : '点击生成' }}</el-button></template>
              </el-input>
            </el-form-item>
            <el-form-item label="授权码"><el-input :model-value="info.auth_code || '-'" disabled /></el-form-item>
            <el-form-item label="邮箱"><el-input v-model="info.email" placeholder="用于接收通知提醒" /></el-form-item>
            <el-form-item v-if="emailChanged && originalEmail" label="旧邮箱验证码"><el-input v-model="emailCodes.old_email_code" class="code-input" /><el-button @click="sendProfileCode('old')">发送旧邮箱验证码</el-button></el-form-item>
            <el-form-item v-if="emailChanged" label="新邮箱验证码"><el-input v-model="emailCodes.new_email_code" class="code-input" /><el-button @click="sendProfileCode('new')">发送新邮箱验证码</el-button></el-form-item>
            <el-form-item label="手机号"><el-input v-model="info.phone" /></el-form-item>
            <el-form-item label="绑定域名"><el-input :model-value="info.domain || '-'" disabled /></el-form-item>
            <el-form-item label="新密码"><el-input v-model="newPassword" type="password" show-password placeholder="留空不修改" /></el-form-item>
            <el-form-item><el-button type="primary" @click="handleSave" :loading="saving">保存资料</el-button></el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <el-col :xs="24" :lg="10">
        <el-card class="panel-card notify-card">
          <template #header><b>通知偏好</b></template>
          <div v-for="item in notifyItems" :key="item.key" class="notify-item">
            <div>
              <strong>{{ item.title }}</strong>
              <p>{{ item.desc }}</p>
            </div>
            <el-switch v-model="info[item.key]" :active-value="1" :inactive-value="0" />
          </div>
          <el-button type="primary" plain class="notify-save" @click="handleSave" :loading="saving">保存通知设置</el-button>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="18">
      <el-col :xs="24" :lg="12">
        <el-card class="panel-card">
          <template #header><b>修改授权域名</b></template>
          <el-alert :title="permissions.can_change_domain ? '修改域名需验证邮箱，请确保邮箱可用。' : (permissions.free_reason || '免费版不支持修改授权域名，请升级授权版。')" :type="permissions.can_change_domain ? 'info' : 'warning'" show-icon class="domain-alert" />
          <el-form label-width="110px">
            <el-form-item label="当前域名"><el-input :model-value="info.domain || '-'" disabled /></el-form-item>
            <el-form-item label="新域名"><el-input v-model="domainForm.new_domain" :disabled="!permissions.can_change_domain" placeholder="输入新的绑定域名" /></el-form-item>
            <el-form-item label="邮箱验证码"><el-input v-model="domainForm.email_code" :disabled="!permissions.can_change_domain" placeholder="输入验证码" class="code-input" /><el-button :disabled="!permissions.can_change_domain" @click="sendEmailCode">发送验证码</el-button></el-form-item>
            <el-form-item><el-button type="warning" :disabled="!permissions.can_change_domain" @click="requestDomainChange" :loading="domainLoading">提交修改申请</el-button></el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <el-col :xs="24" :lg="12">
        <el-card class="panel-card">
          <template #header><b>域名修改记录</b></template>
          <el-table :data="domainLogs" border>
            <el-table-column prop="old_domain" label="原域名" min-width="150" show-overflow-tooltip />
            <el-table-column prop="new_domain" label="新域名" min-width="150" show-overflow-tooltip />
            <el-table-column label="状态" width="80"><template #default="{ row }"><el-tag :type="row.status===1?'success':'info'" size="small">{{ row.status===1?'成功':'待审核' }}</el-tag></template></el-table-column>
            <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { computed, defineComponent, h, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { zzProfile, zzUpdateProfile, zzRegenerateApiKey, zzRequestDomainChange, zzDomainChangeLogs, zzMonthlyFeeStatus, zzSendDomainEmailCode, zzSendProfileEmailCode, zzPermissions } from '../../api'
import { formatDate, formatDateTime, formatMoney2 } from '../../utils/format'

const StatusCard = defineComponent({
  props: { title: String, value: String, danger: Boolean },
  setup(props) {
    return () => h('div', { class: ['status-card', props.danger ? 'danger' : ''] }, [h('span', props.title), h('strong', props.value)])
  }
})

const info = ref({})
const newPassword = ref('')
const saving = ref(false)
const domainLoading = ref(false)
const domainForm = ref({ new_domain: '', email_code: '' })
const originalEmail = ref('')
const emailCodes = ref({ old_email_code: '', new_email_code: '' })
const domainLogs = ref([])
const monthlyFeeActive = ref(false)
const permissions = ref({ can_change_domain: false, can_regenerate_key: false })

const notifyItems = [
  { key: 'notify_email', title: '邮箱通知总开关', desc: '关闭后不再通过邮箱接收平台提醒。' },
  { key: 'notify_monthly_fee', title: '月租到期提醒', desc: '月租临近到期或已到期时提醒。' },
  { key: 'notify_balance', title: '余额不足提醒', desc: '余额低于安全阈值或扣费失败时提醒。' },
  { key: 'notify_quota', title: '额度不足提醒', desc: 'Token、图片次数、视频次数不足时提醒。' },
  { key: 'notify_model_error', title: '模型异常提醒', desc: '云端客户调用某个模型异常时提醒。' }
]

const isExpired = computed(() => !info.value.monthly_fee_exp || new Date(info.value.monthly_fee_exp) < new Date())
const emailChanged = computed(() => !!info.value.email && info.value.email !== originalEmail.value)

onMounted(async () => {
  const [profile, logs, fee, perms] = await Promise.all([zzProfile(), zzDomainChangeLogs(), zzMonthlyFeeStatus(), zzPermissions()])
  info.value = { notify_email: 1, notify_monthly_fee: 1, notify_balance: 1, notify_quota: 1, notify_model_error: 1, ...(profile.data || {}) }
  originalEmail.value = info.value.email || ''
  domainLogs.value = logs.data || []
  monthlyFeeActive.value = fee.data?.monthly_fee_paid || false
  permissions.value = perms.data || permissions.value
})

async function handleSave() {
  saving.value = true
  try {
    const data = {
      email: info.value.email,
      old_email_code: emailCodes.value.old_email_code,
      new_email_code: emailCodes.value.new_email_code,
      phone: info.value.phone,
      notify_email: info.value.notify_email,
      notify_monthly_fee: info.value.notify_monthly_fee,
      notify_balance: info.value.notify_balance,
      notify_quota: info.value.notify_quota,
      notify_model_error: info.value.notify_model_error
    }
    if (newPassword.value) data.password = newPassword.value
    await zzUpdateProfile(data)
    ElMessage.success('保存成功')
    originalEmail.value = info.value.email || ''
    emailCodes.value = { old_email_code: '', new_email_code: '' }
    newPassword.value = ''
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

async function sendProfileCode(type) {
  const email = type === 'old' ? originalEmail.value : info.value.email
  if (!email) return ElMessage.warning('邮箱不能为空')
  const res = await zzSendProfileEmailCode({ email, type })
  if (res.code === 200) ElMessage.success(res.msg || '验证码已发送')
  else ElMessage.error(res.msg || '发送失败')
}

async function regenerateKey() {
  if (!permissions.value.can_regenerate_key) return ElMessage.warning(permissions.value.free_reason || '免费版不支持重新生成 API Key')
  const res = await zzRegenerateApiKey()
  info.value.api_key = res.data.api_key
  ElMessage.success('Key已重新生成')
}

async function sendEmailCode() {
  if (!permissions.value.can_change_domain) return ElMessage.warning(permissions.value.free_reason || '免费版不支持修改授权域名')
  if (!info.value.email) return ElMessage.warning('请先绑定邮箱')
  const res = await zzSendDomainEmailCode()
  if (res.code === 200) ElMessage.success(res.msg || '验证码已发送')
  else ElMessage.error(res.msg || '发送失败')
}

async function requestDomainChange() {
  if (!permissions.value.can_change_domain) return ElMessage.warning(permissions.value.free_reason || '免费版不支持修改授权域名')
  if (!domainForm.value.new_domain) return ElMessage.warning('请输入新域名')
  domainLoading.value = true
  try {
    const res = await zzRequestDomainChange(domainForm.value)
    ElMessage.success(res.msg || '域名修改成功')
    info.value.domain = res.data?.domain || domainForm.value.new_domain
    info.value.domain_change_left = res.data?.change_left
    domainForm.value = { new_domain: '', email_code: '' }
    const logs = await zzDomainChangeLogs()
    domainLogs.value = logs.data || []
  } catch (e) {
    ElMessage.error('操作失败')
  } finally {
    domainLoading.value = false
  }
}

function money(value) {
  return formatMoney2(value)
}
</script>

<style scoped>
.profile-page { max-width: 1280px; margin: 0 auto; }
.profile-hero { display: flex; justify-content: space-between; gap: 18px; padding: 24px; border-radius: 22px; color: #fff; background: linear-gradient(135deg,#111827,#2563eb 58%,#7c3aed); margin-bottom: 18px; }
.eyebrow { margin: 0 0 8px; color: #bfdbfe; letter-spacing: .16em; font-size: 12px; }
.profile-hero h3 { margin: 0; font-size: 28px; }
.profile-hero p { margin: 8px 0 0; color: #dbeafe; }
.hero-balance { min-width: 190px; background: rgba(255,255,255,.14); border-radius: 18px; padding: 18px; display: flex; flex-direction: column; gap: 8px; }
.hero-balance span { color: #dbeafe; }
.hero-balance strong { font-size: 28px; }
.status-grid { margin-bottom: 18px; }
.status-card { min-height: 96px; padding: 18px; border-radius: 16px; background: #fff; border: 1px solid #e5e7eb; box-shadow: 0 10px 28px rgba(15,23,42,.05); display: flex; flex-direction: column; justify-content: space-between; }
.status-card span { color: #64748b; }
.status-card strong { font-size: 21px; color: #111827; }
.status-card.danger { border-color: #fecaca; background: #fff7f7; }
.status-card.danger strong { color: #dc2626; }
.panel-card { border-radius: 18px; margin-bottom: 18px; }
.notify-card :deep(.el-card__body) { display: flex; flex-direction: column; gap: 12px; }
.notify-item { display: flex; justify-content: space-between; gap: 12px; align-items: center; padding: 14px; border: 1px solid #edf2f7; border-radius: 14px; background: #f8fafc; }
.notify-item p { margin: 5px 0 0; color: #64748b; font-size: 13px; line-height: 1.5; }
.notify-save { margin-top: 4px; }
.domain-alert { margin-bottom: 14px; }
.code-input { width: 190px; margin-right: 10px; }
@media (max-width: 768px) {
  .profile-hero { flex-direction: column; }
  .hero-balance { min-width: 0; }
  .code-input { width: 100%; margin: 0 0 8px; }
}
</style>
