<template>
  <div class="home-page">
    <section class="hero">
      <h1>AI Cloud 授权查询</h1>
      <p>输入域名，查询是否已获得本站授权。</p>
      <div class="query-box">
        <el-input v-model="domain" placeholder="example.com" @keyup.enter="query" />
        <el-button type="primary" :loading="loading" @click="query">查询授权</el-button>
        <el-button @click="$router.push('/zz/login')">站长登录</el-button>
      </div>
      <el-alert v-if="result" :type="result.authorized ? 'success' : 'error'" :title="resultText" show-icon class="result" />
    </section>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { publicDomainQuery } from '../api'

const domain = ref('')
const loading = ref(false)
const result = ref(null)
const resultText = computed(() => {
  if (!result.value) return ''
  if (!result.value.authorized) return `${result.value.domain} 未授权`
  return `${result.value.domain} 已授权，版本：${result.value.auth_version}，到期：${result.value.expire_time}`
})

async function query() {
  if (!domain.value) return ElMessage.warning('请输入域名')
  loading.value = true
  try {
    const res = await publicDomainQuery({ domain: domain.value.trim() })
    result.value = res.data || { authorized: false, domain: domain.value.trim() }
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.home-page { min-height: 100vh; display: grid; place-items: center; background: linear-gradient(135deg,#0f172a,#2563eb); padding: 24px; }
.hero { width: min(760px,100%); background: rgba(255,255,255,.96); border-radius: 24px; padding: 38px; box-shadow: 0 24px 80px rgba(0,0,0,.25); }
.hero h1 { margin: 0 0 10px; font-size: 34px; color: #0f172a; }
.hero p { color: #64748b; }
.query-box { display: flex; gap: 10px; margin-top: 22px; }
.result { margin-top: 18px; }
@media (max-width: 768px) { .query-box { flex-direction: column; } }
</style>
