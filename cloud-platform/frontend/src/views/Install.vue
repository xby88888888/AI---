<template>
  <div class="install-page">
    <div class="install-card">
      <div class="brand">
        <span>AI CLOUD</span>
        <h1>在线安装向导</h1>
        <p>首次部署后填写数据库和管理员信息，保存后即可在同一个域名上线运行。</p>
      </div>
      <el-steps :active="step" finish-status="success" simple>
        <el-step title="数据库" />
        <el-step title="管理员" />
        <el-step title="运行配置" />
      </el-steps>
      <el-form label-width="130px" class="form">
        <template v-if="step === 0">
          <el-alert type="warning" show-icon :closable="false" title="正式运营建议使用 MySQL。安装会自动创建表和初始化数据，不迁移旧数据。" />
          <el-form-item label="数据库类型"><el-radio-group v-model="form.database.type"><el-radio label="mysql">MySQL</el-radio><el-radio label="sqlite">SQLite测试</el-radio></el-radio-group></el-form-item>
          <template v-if="form.database.type === 'mysql'">
            <el-form-item label="数据库地址"><el-input v-model="form.database.host" /></el-form-item>
            <el-form-item label="端口"><el-input v-model="form.database.port" /></el-form-item>
            <el-form-item label="数据库名"><el-input v-model="form.database.name" /></el-form-item>
            <el-form-item label="用户名"><el-input v-model="form.database.user" /></el-form-item>
            <el-form-item label="密码"><el-input v-model="form.database.password" type="password" show-password /></el-form-item>
          </template>
          <el-form-item v-else label="SQLite文件"><el-input v-model="form.database.file" /></el-form-item>
        </template>
        <template v-else-if="step === 1">
          <el-form-item label="管理员账号"><el-input v-model="form.admin_username" /></el-form-item>
          <el-form-item label="管理员密码"><el-input v-model="form.admin_password" type="password" show-password /></el-form-item>
        </template>
        <template v-else>
          <el-form-item label="后端端口"><el-input v-model="form.server.port" /></el-form-item>
          <el-form-item label="JWT密钥"><el-input v-model="form.jwt.secret" placeholder="留空自动生成" /></el-form-item>
          <el-form-item label="Redis"><el-switch v-model="redisEnabled" active-text="启用" inactive-text="暂不启用" /></el-form-item>
          <template v-if="redisEnabled">
            <el-form-item label="Redis地址"><el-input v-model="form.redis.host" /></el-form-item>
            <el-form-item label="Redis端口"><el-input v-model="form.redis.port" /></el-form-item>
            <el-form-item label="Redis密码"><el-input v-model="form.redis.password" type="password" show-password /></el-form-item>
            <el-form-item label="Redis DB"><el-input-number v-model="form.redis.db" :min="0" /></el-form-item>
          </template>
        </template>
      </el-form>
      <div class="actions">
        <el-button :disabled="step===0" @click="step--">上一步</el-button>
        <el-button v-if="step<2" type="primary" @click="nextStep">下一步</el-button>
        <el-button v-else type="primary" :loading="installing" @click="install">开始安装</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { installStatus, submitInstall } from '../api'

const router = useRouter()
const step = ref(0)
const installing = ref(false)
const redisEnabled = ref(false)
const form = ref({
  server: { port: '8080', mode: 'release' },
  database: { type: 'mysql', host: '127.0.0.1', port: '3306', user: '', password: '', name: 'ai_cloud', file: 'data/ai-cloud.db' },
  jwt: { secret: '', expire_hour: 72 },
  redis: { host: '127.0.0.1', port: '6379', password: '', db: 0 },
  admin_username: 'admin',
  admin_password: ''
})

onMounted(async () => {
  const res = await installStatus()
  if (res.data?.installed) router.replace('/admin/login')
})

function nextStep() {
  if (step.value === 0 && !checkDatabase()) return
  if (step.value === 1 && !checkAdmin()) return
  step.value++
}

function checkDatabase() {
  const db = form.value.database
  if (db.type === 'mysql' && (!db.host || !db.port || !db.user || !db.name)) return warn('请填写完整MySQL信息')
  if (db.type === 'sqlite' && !db.file) return warn('请填写SQLite文件路径')
  return true
}

function checkAdmin() {
  if (!form.value.admin_username || !form.value.admin_password) return warn('请填写管理员账号和密码')
  if (form.value.admin_password.length < 6) return warn('管理员密码至少6位')
  return true
}

function warn(msg) { ElMessage.warning(msg); return false }

async function install() {
  if (!checkDatabase() || !checkAdmin()) return
  installing.value = true
  try {
    const data = { ...form.value, redis: redisEnabled.value ? form.value.redis : {} }
    const res = await submitInstall(data)
    if (res.code !== 200) return ElMessage.error(res.msg || '安装失败')
    localStorage.setItem('installed', '1')
    ElMessage.success('安装成功')
    router.replace('/admin/login')
  } finally {
    installing.value = false
  }
}
</script>

<style scoped>
.install-page { min-height: 100vh; display: grid; place-items: center; background: radial-gradient(circle at top left,#dbeafe,transparent 32%), linear-gradient(135deg,#020617,#0f172a); padding: 24px; }
.install-card { width: min(860px, 100%); background: #fff; border-radius: 24px; padding: 28px; box-shadow: 0 24px 80px rgba(0,0,0,.28); }
.brand span { color: #2563eb; font-weight: 900; letter-spacing: .16em; font-size: 12px; }
.brand h1 { margin: 8px 0; }
.brand p { margin: 0 0 20px; color: #64748b; }
.form { margin-top: 24px; }
.actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 20px; }
</style>
