<template>
  <div class="login-shell pro-login">
    <div class="aurora a1"></div><div class="aurora a2"></div>
    <section class="brand-panel">
      <div class="brand-mark"><span>AI</span></div>
      <p class="eyebrow">COMMERCIAL AI OPERATIONS</p>
      <h1>把 AI 能力变成可运营的生意</h1>
      <p class="lead">统一管理模型、支付、用户资产、任务风控和 H5 商业化转化，适合站长独立部署长期运营。</p>
      <div class="metric-grid">
        <div><strong>Revenue</strong><span>套餐与支付</span></div>
        <div><strong>Risk</strong><span>任务巡检退款</span></div>
        <div><strong>Ledger</strong><span>资产流水可查</span></div>
      </div>
    </section>

    <section class="login-card">
      <div class="card-head"><span>站长控制台</span><small>PRIVATE ACCESS</small></div>
      <h2>登录运营后台</h2>
      <p class="muted">请输入管理员凭据，进入本地商业化管理系统。</p>
      <el-form :model="form" label-position="top" @keyup.enter="login">
        <el-form-item label="账号">
          <el-input v-model="form.username" size="large" placeholder="请输入管理员账号" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" size="large" type="password" show-password placeholder="请输入管理员密码" />
        </el-form-item>
        <el-button type="primary" size="large" :loading="loading" class="login-btn" @click="login">进入控制台</el-button>
      </el-form>
      <div class="security-note"><span></span> 本地私有入口，建议上线后立即修改默认密码。</div>
    </section>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { post } from '../api'

const router = useRouter()
const loading = ref(false)
const form = reactive({ username: '', password: '' })

async function login() {
  if (loading.value) return
  loading.value = true
  const res = await post('/api/login', form).finally(() => { loading.value = false })
  if (res.code === 200) {
    localStorage.setItem('zz_token', res.data.token)
    ElMessage.success('登录成功')
    router.replace('/dashboard')
  }
}
</script>

<style scoped>
.login-shell {
  position: relative;
  min-height: 100vh;
  min-height: 100dvh;
  overflow: hidden;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 420px;
  gap: 56px;
  align-items: center;
  padding: 56px clamp(24px, 7vw, 96px);
  background: linear-gradient(135deg, #070a12 0%, #0d1424 45%, #12101b 100%);
  color: #eef4ff;
}
.login-shell::before {
  content: "";
  position: absolute;
  inset: 0;
  background-image: linear-gradient(rgba(255,255,255,.045) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,.045) 1px, transparent 1px);
  background-size: 56px 56px;
  mask-image: linear-gradient(90deg, rgba(0,0,0,.75), transparent 72%);
}
.aurora{position:absolute;border-radius:999px;filter:blur(22px);opacity:.7;animation:float 7s ease-in-out infinite}.a1{width:360px;height:360px;left:-120px;bottom:10%;background:rgba(37,99,235,.38)}.a2{width:300px;height:300px;right:8%;top:10%;background:rgba(168,85,247,.28);animation-delay:-2s}
.brand-panel, .login-card { position: relative; z-index: 1; }
.brand-panel { max-width: 720px; }
.brand-mark {
  width: 68px;
  height: 68px;
  display: grid;
  place-items: center;
  border-radius: 22px;
  margin-bottom: 28px;
  color: #101827;
  font-weight: 900;
  letter-spacing: -.06em;
  background: linear-gradient(135deg, #93c5fd, #8b5cf6 52%, #f0abfc);
  box-shadow: 0 18px 60px rgba(139, 92, 246, .3);
}
.brand-mark span{filter:drop-shadow(0 1px 0 rgba(255,255,255,.35))}
.eyebrow {
  margin: 0 0 16px;
  color: #c6d3ee;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: .24em;
}
.brand-panel h1 {
  margin: 0;
  max-width: 680px;
  font-size: clamp(42px, 5.4vw, 76px);
  line-height: .98;
  letter-spacing: -.06em;
}
.lead {
  max-width: 620px;
  margin: 24px 0 0;
  color: #aab8d2;
  font-size: 18px;
  line-height: 1.8;
}
.metric-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  max-width: 620px;
  margin-top: 42px;
}
.metric-grid div {
  padding: 18px;
  border: 1px solid rgba(255,255,255,.12);
  border-radius: 20px;
  background: rgba(255,255,255,.055);
  backdrop-filter: blur(16px);
}
.metric-grid strong { display: block; color: #fff; font-size: 18px; margin-bottom: 6px; }
.metric-grid span { color: #94a3b8; font-size: 13px; }
.login-card {
  padding: 34px;
  border: 1px solid rgba(255,255,255,.18);
  border-radius: 30px;
  background: rgba(248, 250, 252, .94);
  color: #111827;
  box-shadow: 0 30px 90px rgba(2, 6, 23, .38);
  backdrop-filter: blur(24px);
}
.card-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 26px; }
.card-head span { font-weight: 800; color: #111827; }
.card-head small { color: #7c3aed; font-weight: 800; letter-spacing: .08em; text-transform: uppercase; }
.login-card h2 { margin: 0 0 8px; font-size: 34px; letter-spacing: -.04em; }
.muted { margin: 0 0 28px; color: #64748b; line-height: 1.7; }
.login-card :deep(.el-form-item__label) { color: #334155; font-weight: 700; }
.login-card :deep(.el-input__wrapper) {
  border-radius: 14px;
  background: #f8fafc;
  box-shadow: 0 0 0 1px #e2e8f0 inset;
}
.login-card :deep(.el-input__wrapper.is-focus) { box-shadow: 0 0 0 1px #2563eb inset, 0 0 0 4px rgba(37, 99, 235, .12); }
.login-btn {
  width: 100%;
  height: 48px;
  margin-top: 6px;
  border: none;
  border-radius: 14px;
  font-weight: 800;
  background: linear-gradient(135deg, #2563eb, #7c3aed 58%, #111827);
  box-shadow: 0 16px 34px rgba(29, 78, 216, .24);
}
.security-note {
  margin-top: 22px;
  padding-top: 18px;
  border-top: 1px solid #e2e8f0;
  color: #94a3b8;
  font-size: 13px;
  text-align: center;
}
.security-note span{display:inline-block;width:8px;height:8px;border-radius:50%;background:#22c55e;box-shadow:0 0 12px #22c55e;margin-right:6px}
@keyframes float{50%{transform:translate3d(18px,-16px,0) scale(1.04)}}
@media (max-width: 900px) {
  .login-shell { grid-template-columns: 1fr; gap: 28px; padding: 28px 18px; align-content: center; overflow-y: auto; }
  .login-card { order: 1; width: min(100%, 460px); justify-self: center; }
  .brand-panel { order: 2; width: min(100%, 520px); justify-self: center; }
  .brand-panel h1 { font-size: 38px; }
  .lead { font-size: 15px; }
  .metric-grid { grid-template-columns: 1fr; margin-top: 24px; }
  .login-card { padding: 26px 20px; }
}
@media (max-width: 640px) {
  .login-shell { padding: 18px 14px; gap: 16px; align-content: start; }
  .brand-panel { display: none; }
  .login-card { margin-top: max(20px, env(safe-area-inset-top)); border-radius: 24px; }
  .card-head { margin-bottom: 18px; }
  .card-head small { display: none; }
  .login-card h2 { font-size: 28px; }
  .muted { margin-bottom: 20px; }
}
</style>
