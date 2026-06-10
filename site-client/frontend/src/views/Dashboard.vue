<template>
  <div>
    <el-row :gutter="18">
      <el-col :xs="12" :sm="12" :lg="6" v-for="item in metrics" :key="item.label">
        <el-card class="metric-card" shadow="never">
          <div class="metric-inner">
            <div class="metric-icon" :style="{ background: item.color }">
              <component :is="item.icon" style="width:22px;height:22px;color:#fff" />
            </div>
            <div>
              <p>{{ item.label }}</p>
              <strong>{{ item.value }}</strong>
              <span>{{ item.sub }}</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="18" class="section-row">
      <el-col :xs="12" :sm="8" :lg="4" v-for="item in opsMetrics" :key="item.label">
        <el-card shadow="never" class="mini-stat"><span>{{ item.label }}</span><b>{{ item.value }}</b></el-card>
      </el-col>
    </el-row>

    <el-row :gutter="18" class="section-row">
      <el-col :xs="24" :lg="15">
        <el-card shadow="never">
          <template #header>
            <div class="card-head">
              <span>云端连接</span>
              <el-tag :type="cloudTagType">{{ cloudTagText }}</el-tag>
            </div>
          </template>
          <div :class="['status-panel', cloudOk ? 'status-ok' : 'status-bad', domainUnauthorized ? 'status-unauthorized' : '']">
            <div class="status-orb"></div>
            <div>
              <h3>{{ statusTitle }}</h3>
              <p>{{ statusMsg }}</p>
            </div>
            <strong>{{ latencyText }}</strong>
          </div>
          <el-descriptions :column="2" border>
            <el-descriptions-item label="云端地址">{{ dashboard.cloud_base_url || '-' }}</el-descriptions-item>
            <el-descriptions-item label="PID">{{ dashboard.pid || '-' }}</el-descriptions-item>
            <el-descriptions-item label="请求域名">{{ cloudStatus?.request_domain || dashboard.site_domain || '-' }}</el-descriptions-item>
            <el-descriptions-item label="绑定域名">{{ cloudStatus?.bound_domain || '-' }}</el-descriptions-item>
            <el-descriptions-item label="授权版本">
              <el-tag size="small" :type="dashboard.license_valid ? 'success' : 'info'">{{ dashboard.license_plan || '免费版本' }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="最后更新">{{ dashboard.updated_at || '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="9">
        <el-card shadow="never">
          <template #header><div class="card-head"><span>快捷操作</span></div></template>
          <div class="quick-actions">
            <el-button type="primary" @click="heartbeat">立即上报心跳</el-button>
            <el-button @click="$router.push('/models')">同步模型</el-button>
            <el-button @click="openCloudDialog">修改云端配置</el-button>
            <el-button type="success" @click="openH5">H5 预览</el-button>
          </div>
          <el-alert v-if="domainUnauthorized" :title="domainAlertText" type="error" show-icon :closable="false" />
          <el-alert v-else title="模型管理需要云端授权验证成功后使用" type="info" show-icon :closable="false" />
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="18" class="section-row">
      <el-col :span="24">
        <el-card shadow="never">
          <template #header><div class="card-head"><span>最近调用记录</span><el-button link @click="$router.push('/logs')">查看全部</el-button></div></template>
          <el-table :data="dashboard.recent_logs || []" stripe size="small">
            <el-table-column prop="created_at" label="时间" width="160" />
            <el-table-column prop="username" label="用户" width="110" />
            <el-table-column label="类型" width="80">
              <template #default="{row}">
                <el-tag size="small" :type="typeTagType(row.type)">{{ typeText(row.type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="model_name" label="模型" min-width="140" show-overflow-tooltip />
            <el-table-column label="状态" width="90">
              <template #default="{row}">
                <el-tag size="small" :type="statusTagType(row.status)">{{ statusText(row.status) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="金额" width="90">
              <template #default="{row}">{{ row.amount ? money(row.amount)+'元' : (row.diamonds ? row.diamonds+'钻' : '-') }}</template>
            </el-table-column>
            <el-table-column prop="prompt" label="提示词" min-width="180" show-overflow-tooltip />
          </el-table>
          <el-empty v-if="!dashboard.recent_logs?.length" description="暂无调用记录" :image-size="60" />
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="cloudDialog" title="云端授权配置" width="720px" :close-on-click-modal="dashboard.cloud_configured">
      <el-alert v-if="!dashboard.cloud_configured" title="首次使用需要完成云端配置。验证成功后会自动关闭弹窗，后续登录不再强制配置。" type="warning" show-icon :closable="false" class="mb" />
      <el-form :model="cloudForm" label-position="top">
        <el-row :gutter="18">
          <el-col :xs="24" :md="12"><el-form-item label="云端地址"><el-input v-model="cloudForm.cloud_base_url" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="PID"><el-input v-model="cloudForm.pid" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="API Key"><el-input v-model="cloudForm.api_key" show-password placeholder="留空或保留掩码则不修改" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="当前访问域名"><el-input :model-value="cloudForm.site_domain || '-'" disabled /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="后台账号"><el-input v-model="cloudForm.admin_user" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="后台密码"><el-input v-model="cloudForm.admin_pass" show-password placeholder="留空不修改" /></el-form-item></el-col>
        </el-row>
      </el-form>
      <el-alert title="授权码由服务端按 PID、API Key 和当前访问域名自动生成；更换域名后需先在云端绑定新域名。" type="info" show-icon :closable="false" />
      <template #footer>
        <el-button v-if="dashboard.cloud_configured" @click="cloudDialog=false">关闭</el-button>
        <el-button @click="saveCloudConfig">保存</el-button>
        <el-button type="primary" @click="verifyCloudConfig">保存并验证</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { DataBoard, User, Document, Money } from '@element-plus/icons-vue'
import { request, post } from '../api'

const dashboard = reactive({})
const cloudStatus = ref(null)
const cloudDialog = ref(false)
const cloudForm = reactive({ cloud_base_url: '', pid: '', api_key: '', site_domain: '', site_url: '', admin_user: '', admin_pass: '' })
const domainUnauthorized = computed(() => cloudStatus.value?.domain_authorized === false || cloudStatus.value?.code === 10002)
const cloudMaintenance = computed(() => cloudStatus.value?.status === 'maintenance' || cloudStatus.value?.cloud_api?.maintenance === true)
const cloudOk = computed(() => !cloudMaintenance.value && !!cloudStatus.value?.connected && ['ok', 'normal', 'warning', 'online'].includes(cloudStatus.value?.status))
const cloudTagType = computed(() => cloudOk.value ? 'success' : (cloudMaintenance.value ? 'warning' : 'danger'))
const cloudTagText = computed(() => cloudOk.value ? '运行正常' : (cloudMaintenance.value ? '维护中' : '连接异常'))
const statusTitle = computed(() => domainUnauthorized.value ? '域名未授权' : (cloudMaintenance.value ? '云端维护中' : (cloudOk.value ? '云端接口正常' : '云端接口异常')))
const statusMsg = computed(() => {
  if (domainUnauthorized.value) return domainAlertText.value
  if (cloudMaintenance.value) return cloudStatus.value?.cloud_api?.message || cloudStatus.value?.msg || '云端维护中，请稍后再试。'
  return cloudStatus.value?.message || cloudStatus.value?.msg || (cloudOk.value ? '授权域名和云端接口验证通过。' : '正在自动检测云端状态，异常时请检查 PID、API Key、授权码和访问域名。')
})
const domainAlertText = computed(() => {
  const requestDomain = cloudStatus.value?.request_domain || dashboard.site_domain || '-'
  const boundDomain = cloudStatus.value?.bound_domain || '-'
  const reason = cloudStatus.value?.reason || cloudStatus.value?.msg || '当前访问域名未授权'
  return `${reason}。请求域名：${requestDomain}，云端绑定域名：${boundDomain}`
})
const latencyText = computed(() => cloudStatus.value?.local_latency_ms ? `${cloudStatus.value.local_latency_ms}ms` : '--')
const metrics = computed(() => [
  { label: '授权版本', value: dashboard.license_plan || '免费版本', sub: dashboard.license_valid ? `到期：${dashboard.license_exp_at_text || '-'}` : '未验证或授权已过期', icon: DataBoard, color: 'linear-gradient(135deg,#2563eb,#1d4ed8)' },
  { label: '模型数量', value: dashboard.model_count || 0, sub: '已同步官方/自定义模型', icon: DataBoard, color: 'linear-gradient(135deg,#7c3aed,#6d28d9)' },
  { label: '用户数量', value: dashboard.user_count || 0, sub: 'H5 用户总数', icon: User, color: 'linear-gradient(135deg,#059669,#047857)' },
  { label: '总消费', value: `¥${money(dashboard.total_spend)}`, sub: `共 ${dashboard.log_count || 0} 条调用记录`, icon: Money, color: 'linear-gradient(135deg,#d97706,#b45309)' },
])
const opsMetrics = computed(() => [
  { label: '今日注册', value: dashboard.today_users || 0 },
  { label: '今日充值', value: `¥${money(dashboard.today_recharge)}` },
  { label: '今日图片', value: dashboard.today_images || 0 },
  { label: '今日视频', value: dashboard.today_videos || 0 },
  { label: '失败任务', value: dashboard.today_failed || 0 },
  { label: '支付成功率', value: `${money(dashboard.payment_success_rate)}%` },
])

async function load() {
  const res = await request('/api/dashboard')
  if (res.code === 200) Object.assign(dashboard, res.data)
  if (!dashboard.cloud_configured) await openCloudDialog()
}
async function checkStatus() {
  const res = await request('/api/cloud/status', { silent: true })
  cloudStatus.value = { ...(res.data || {}), code: res.code, msg: res.msg }
  if (res.code !== 200 && !cloudDialog.value) await openCloudDialog()
}
async function heartbeat() {
  const res = await post('/api/cloud/heartbeat')
  if (res.code === 200) ElMessage.success('心跳上报成功')
  checkStatus()
}
async function openCloudDialog() {
  const res = await request('/api/cloud-config', { silent: true })
  if (res.code === 200) Object.assign(cloudForm, res.data, { admin_pass: '' })
  cloudDialog.value = true
}
async function saveCloudConfig() {
  const res = await post('/api/cloud-config', cloudForm)
  if (res.code === 200) { Object.assign(cloudForm, res.data || {}, { admin_pass: '' }); ElMessage.success('保存成功') }
}
async function verifyCloudConfig() {
  const saved = await post('/api/cloud-config', cloudForm)
  if (saved.code !== 200) return
  const res = await post('/api/cloud/verify')
  if (res.code === 200) {
    ElMessage.success('云端配置验证成功')
    cloudDialog.value = false
    await load()
  }
}
function openH5() { window.open('/h5', '_blank') }
function money(v) { return Number(v || 0).toFixed(2) }
function typeText(v) { return ({ chat: '问答', image: '生图', video: '视频', recharge: '充值' })[v] || v || '-' }
function typeTagType(v) { return ({ chat: 'primary', image: 'success', video: 'warning', recharge: 'info' })[v] || '' }
function statusText(v) { return ({ succeeded: '成功', failed: '失败', running: '进行中', queued: '排队中', submitted: '已提交', submitting: '提交中', recharge: '充值' })[v] || v || '-' }
function statusTagType(v) { return ({ succeeded: 'success', failed: 'danger', running: 'warning', queued: 'info', submitted: 'info' })[v] || '' }
onMounted(() => {
  load()
})
</script>

<style scoped>
.metric-inner { display: flex; align-items: center; gap: 14px; }
.metric-icon { width: 48px; height: 48px; border-radius: 14px; display: grid; place-items: center; flex-shrink: 0; }
.mini-stat { text-align: center; }
.mini-stat span { display:block; color:#64748b; font-size:12px; margin-bottom:6px; }
.mini-stat b { font-size:22px; }
</style>
