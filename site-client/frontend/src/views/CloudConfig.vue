<template>
  <el-card shadow="never">
    <el-alert v-if="!verified" title="云端配置未验证，云端同步和心跳等功能会提示不可用，但不影响进入本地后台。" type="warning" show-icon :closable="false" class="mb" />
    <template #header><div class="card-head"><span>云端授权配置</span><div><el-button @click="load">刷新</el-button><el-button type="primary" @click="save">保存配置</el-button><el-button type="success" @click="verify">重新验证</el-button><el-button type="warning" @click="debugConnect">调试连接</el-button></div></div></template>
    <el-form :model="form" label-position="top">
      <el-row :gutter="18">
        <el-col :xs="24" :md="12"><el-form-item label="云端地址"><el-input v-model="form.cloud_base_url" /></el-form-item></el-col>
        <el-col :xs="24" :md="12"><el-form-item label="PID"><el-input v-model="form.pid" /></el-form-item></el-col>
        <el-col :xs="24" :md="12"><el-form-item label="API Key"><el-input v-model="form.api_key" show-password placeholder="留空或保留掩码则不修改" /></el-form-item></el-col>
        <el-col :xs="24" :md="12"><el-form-item label="当前访问域名"><el-input :model-value="form.site_domain || '-'" disabled /></el-form-item></el-col>
        <el-col :xs="24" :md="12"><el-form-item label="后台账号"><el-input v-model="form.admin_user" /></el-form-item></el-col>
        <el-col :xs="24" :md="12"><el-form-item label="后台密码"><el-input v-model="form.admin_pass" show-password placeholder="留空不修改" /></el-form-item></el-col>
      </el-row>
    </el-form>
    <el-alert title="数据库连接只从 config.json、环境变量或安装引导文件读取，不写入业务数据库，也不在后台配置页修改。" type="info" show-icon :closable="false" class="mb" />
    <el-alert title="授权域名按当前访问后台的域名自动识别；更换域名后，请先到云端站长账号修改绑定域名，再回到这里重新验证。" type="warning" show-icon :closable="false" class="mb" />
    <el-descriptions v-if="debugData" :column="2" border class="mb">
      <el-descriptions-item label="请求域名">{{ debugData.request_domain || '-' }}</el-descriptions-item>
      <el-descriptions-item label="云端绑定域名">{{ debugData.bound_domain || '-' }}</el-descriptions-item>
      <el-descriptions-item label="PID">{{ debugData.request_pid || debugData.pid || '-' }}</el-descriptions-item>
      <el-descriptions-item label="原因">{{ debugData.reason || debugData.msg || '-' }}</el-descriptions-item>
    </el-descriptions>
    <el-result v-if="result" :icon="resultOk ? 'success' : 'error'" :title="resultTitle" :sub-title="resultMsg" />
  </el-card>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { request, post } from '../api'

const result = ref('')
const resultOk = ref(false)
const resultTitle = ref('')
const resultMsg = ref('')
const verified = ref(false)
const debugData = ref(null)
const router = useRouter()
const form = reactive({ cloud_base_url: '', pid: '', api_key: '', site_domain: '', site_url: '', admin_user: '', admin_pass: '' })

async function load() {
  const res = await request('/api/cloud-config')
  if (res.code === 200) Object.assign(form, res.data, { admin_pass: '' })
  verified.value = !!res.data?.cloud_configured
}
async function save() {
  const res = await post('/api/cloud-config', form)
  if (res.code === 200) {
    Object.assign(form, res.data || {}, { admin_pass: '' })
    ElMessage.success('保存成功')
    result.value = true
    resultOk.value = true
    resultTitle.value = '当前已保存地址'
    resultMsg.value = res.data?.current_saved_address || form.cloud_base_url || '未配置'
  }
}
async function verify() {
  const res = await post('/api/cloud/verify')
  result.value = true
  resultOk.value = res.code === 200
  resultTitle.value = res.code === 200 ? '验证成功' : '验证失败'
  resultMsg.value = res.msg || ''
  debugData.value = res.data || null
  if (res.code === 200) {
    verified.value = true
    ElMessage.success('授权验证成功')
    router.replace('/dashboard')
  }
}
async function debugConnect() {
  const res = await request('/api/debug/cloud-connect', { silent: true })
  debugData.value = res.data || null
  if (res.code === 200) ElMessage.success(res.msg || '调试连接成功')
  else ElMessage.error(`${res.msg || '调试连接失败'}：${debugData.value?.reason || ''}`)
}
onMounted(load)
</script>
