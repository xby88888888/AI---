<template>
  <div class="login-container">
    <el-card class="login-card">
      <h2>站长注册</h2>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="0">
        <el-form-item prop="username"><el-input v-model="form.username" placeholder="用户名" prefix-icon="User" size="large" /></el-form-item>
        <el-form-item prop="password"><el-input v-model="form.password" type="password" placeholder="密码(至少6位)" prefix-icon="Lock" size="large" show-password /></el-form-item>
        <el-form-item :prop="emailVerify ? 'email' : ''"><el-input v-model="form.email" placeholder="邮箱" prefix-icon="Message" size="large" /></el-form-item>
        <el-form-item v-if="emailVerify" prop="email_code">
          <div style="display:flex;width:100%;gap:8px">
            <el-input v-model="form.email_code" placeholder="邮箱验证码" size="large" />
            <el-button size="large" :loading="sending" @click="sendCode">发送验证码</el-button>
          </div>
        </el-form-item>
        <el-form-item><el-input v-model="form.domain" placeholder="绑定域名(选填)" prefix-icon="Link" size="large" /></el-form-item>
        <el-form-item><el-button type="primary" size="large" :loading="loading" style="width:100%" @click="handleRegister">注 册</el-button></el-form-item>
        <el-form-item><el-button size="large" style="width:100%" @click="$router.push('/zz/login')">已有账号? 去登录</el-button></el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { zzRegister, zzRegisterConfig, zzSendRegisterEmailCode } from '../../api'

const router = useRouter(); const loading = ref(false); const formRef = ref(null)
const sending = ref(false)
const emailVerify = ref(false)
const form = reactive({ username: '', password: '', email: '', email_code: '', domain: '' })
const rules = { username: [{ required: true }], password: [{ required: true, min: 6 }], email: [{ required: true, message: '请输入邮箱' }], email_code: [{ required: true, message: '请输入验证码' }] }

onMounted(async () => {
  const res = await zzRegisterConfig().catch(() => null)
  emailVerify.value = !!res?.data?.email_verify
})

const sendCode = async () => {
  if (!form.email) { ElMessage.warning('请先填写邮箱'); return }
  sending.value = true
  try {
    const res = await zzSendRegisterEmailCode({ email: form.email })
    if (res.code === 200) ElMessage.success('验证码已发送')
    else ElMessage.error(res.msg || '发送失败')
  } catch (e) { ElMessage.error('发送失败') }
  sending.value = false
}

const handleRegister = async () => {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  loading.value = true
  try {
    const res = await zzRegister(form)
    if (res.code === 200) {
      ElMessage.success(`注册成功! 您的PID: ${res.data.pid}`)
      router.push('/zz/login')
    } else { ElMessage.error(res.msg) }
  } catch (e) { ElMessage.error('注册失败') }
  loading.value = false
}
</script>

<style scoped>
.login-container { display: flex; justify-content: center; align-items: center; min-height: 100vh; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
.login-card { width: 420px; padding: 20px; }
.login-card h2 { text-align: center; margin-bottom: 30px; }
</style>
