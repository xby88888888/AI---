<template>
  <div class="recharge-page">
    <div class="page-title">
      <div>
        <h3>在线充值中心</h3>
        <p>支持余额、Token、图片、视频和月租续费，充值成功后自动到账。</p>
      </div>
      <el-button @click="refreshAll">刷新</el-button>
    </div>

    <el-card class="recharge-card">
      <template #header><b>选择充值内容</b></template>
      <el-alert type="info" show-icon :closable="false" title="订单创建后会预占套餐库存，请在倒计时内完成支付；超时未支付将自动取消并释放库存。" style="margin-bottom:14px" />
      <div class="packages">
        <div v-for="pkg in packages" :key="pkg.id" class="package-card" :class="{ active: selectedPackage?.id === pkg.id, disabled: isSoldOut(pkg) }" @click="selectPackage(pkg)">
          <div v-if="isSoldOut(pkg)" class="sold-out">缺货</div>
          <div class="package-top">
            <div class="package-title">{{ pkg.name }}</div>
            <div class="package-price">¥{{ pkg.amount }}</div>
          </div>
          <div class="benefit-list">
            <span v-if="pkg.balance > 0" class="benefit balance">余额 +{{ pkg.balance }}元</span>
            <span v-if="pkg.chat_tokens > 0" class="benefit token">Token +{{ pkg.chat_tokens }}</span>
            <span v-if="pkg.image_count > 0" class="benefit image">图片 +{{ pkg.image_count }}</span>
            <span v-if="pkg.video_count > 0" class="benefit video">视频 +{{ pkg.video_count }}</span>
            <span v-if="pkg.months > 0" class="benefit month">月租 +{{ pkg.months }}月</span>
          </div>
          <div class="package-meta">
            <span v-if="pkg.buy_limit > 0">每人限购 {{ pkg.buy_limit }} 次</span>
            <span v-if="pkg.stock > 0">剩余 {{ Math.max(pkg.stock - (pkg.sold_count || 0), 0) }} 份</span>
          </div>
          <div class="muted">{{ pkg.description }}</div>
        </div>
      </div>

      <el-form label-width="120px" class="recharge-form">
        <el-form-item label="已选套餐"><span class="hint">{{ selectedPackage ? packageBenefit(selectedPackage) : '请选择套餐' }}</span></el-form-item>
        <el-form-item label="支付方式">
          <el-radio-group v-model="payMethod">
            <el-radio v-if="onlinePayEnabled && alipayEnabled" label="alipay">支付宝</el-radio>
            <el-radio v-if="onlinePayEnabled && wxpayEnabled" label="wxpay">微信支付</el-radio>
          </el-radio-group>
          <div v-if="!onlinePayEnabled" class="muted">管理员已关闭在线支付。</div>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" size="large" @click="handleRecharge" :loading="loading">立即充值</el-button>
        </el-form-item>
      </el-form>
    </el-card>

  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { zzPayCreate, fetchZZConfig, zzRechargePackages } from '../../api'

const config = ref({})
const payMethod = ref('alipay')
const loading = ref(false)
const selectedPackage = ref(null)
const packages = ref([])

const onlinePayEnabled = computed(() => config.value.pay_status !== '0')
const alipayEnabled = computed(() => config.value.pay_alipay_status !== '0')
const wxpayEnabled = computed(() => config.value.pay_wxpay_status !== '0')

onMounted(refreshAll)

async function refreshAll() {
  const [cfg, pkgRes] = await Promise.all([fetchZZConfig(), zzRechargePackages()])
  config.value = cfg.data || {}
  packages.value = pkgRes.data || []
  if (!selectedPackage.value || isSoldOut(selectedPackage.value)) selectedPackage.value = packages.value.find(pkg => !isSoldOut(pkg)) || null
  if (!onlinePayEnabled.value || (payMethod.value === 'alipay' && !alipayEnabled.value) || (payMethod.value === 'wxpay' && !wxpayEnabled.value)) payMethod.value = firstOnlinePayMethod()
  await nextTick()
}

async function handleRecharge() {
  loading.value = true
  if (!selectedPackage.value) {
    ElMessage.warning('请选择充值套餐')
    loading.value = false
    return
  }
  if (isSoldOut(selectedPackage.value)) {
    ElMessage.warning('该套餐已缺货')
    loading.value = false
    return
  }
  if (!payMethod.value) {
    ElMessage.warning('暂无可用在线支付方式')
    loading.value = false
    return
  }
  const data = buildRechargeData()
  try {
    const res = await zzPayCreate({ ...data, pay_method: payMethod.value })
    if (res.code === 200 && res.data?.pay_url) {
      ElMessage.success('订单已创建，请在倒计时内完成支付')
      window.location.href = res.data.pay_url
      return
    }
    ElMessage.error(res.msg || '创建支付订单失败')
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || e.message || '操作失败')
  } finally {
    loading.value = false
  }
}

function buildRechargeData() {
  if (!selectedPackage.value) return { type: 'package', amount: 0, package_id: 0 }
  return {
    package_id: selectedPackage.value.id,
    type: 'package',
    amount: selectedPackage.value.amount
  }
}

function selectPackage(pkg) {
  if (isSoldOut(pkg)) return ElMessage.warning('该套餐已缺货')
  selectedPackage.value = pkg
}

function isSoldOut(pkg) {
  return pkg?.stock > 0 && (pkg.sold_count || 0) >= pkg.stock
}

function firstOnlinePayMethod() {
  if (onlinePayEnabled.value && alipayEnabled.value) return 'alipay'
  if (onlinePayEnabled.value && wxpayEnabled.value) return 'wxpay'
  return ''
}

function packageBenefit(pkg) {
  const parts = []
  if (pkg.balance > 0) parts.push(`余额 +${pkg.balance} 元`)
  if (pkg.chat_tokens > 0) parts.push(`Token +${pkg.chat_tokens}`)
  if (pkg.image_count > 0) parts.push(`图片 +${pkg.image_count}`)
  if (pkg.video_count > 0) parts.push(`视频 +${pkg.video_count}`)
  if (pkg.months > 0) parts.push(`月租 +${pkg.months} 月`)
  return parts.join('，') || '-'
}
</script>

<style scoped>
.recharge-page { max-width: 1280px; margin: 0 auto; }
.page-title { display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px; }
.page-title h3 { margin: 0 0 6px; }
.page-title p { margin: 0; color: #606266; }
.recharge-card { margin-bottom: 18px; }
.packages { display: grid; grid-template-columns: repeat(auto-fit, minmax(230px, 1fr)); gap: 14px; margin-bottom: 18px; }
.package-card { border: 1px solid #e5e7eb; border-radius: 18px; padding: 18px; cursor: pointer; background: linear-gradient(180deg,#fff,#f8fafc); transition: .2s; position: relative; overflow: hidden; }
.package-card.active { border-color: #409eff; box-shadow: 0 14px 34px rgba(64,158,255,.18); transform: translateY(-2px); }
.package-card.active:before { content: '已选择'; position: absolute; right: -30px; top: 14px; width: 110px; text-align: center; transform: rotate(35deg); background: #409eff; color: #fff; font-size: 12px; padding: 3px 0; }
.package-card.disabled { cursor: not-allowed; opacity: .58; filter: grayscale(.25); }
.sold-out { position: absolute; right: 14px; bottom: 14px; border: 1px solid #ef4444; color: #ef4444; border-radius: 999px; padding: 4px 12px; font-weight: 800; transform: rotate(-8deg); background: rgba(255,255,255,.86); }
.package-top { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; }
.package-title { font-size: 18px; font-weight: 700; }
.package-price { font-size: 26px; font-weight: 800; color: #111827; }
.benefit-list { display: flex; flex-wrap: wrap; gap: 8px; margin: 16px 0 8px; }
.benefit { padding: 5px 9px; border-radius: 999px; font-size: 12px; font-weight: 700; }
.package-meta { display: flex; flex-wrap: wrap; gap: 8px; color: #64748b; font-size: 12px; margin-top: 8px; }
.benefit.balance { background: #ecfdf5; color: #047857; }
.benefit.token { background: #eff6ff; color: #1d4ed8; }
.benefit.image { background: #faf5ff; color: #7e22ce; }
.benefit.video { background: #fff7ed; color: #c2410c; }
.benefit.month { background: #fef2f2; color: #b91c1c; }
.hint { margin-left: 10px; color: #909399; }
.muted { color: #909399; font-size: 12px; margin-top: 6px; }
@media (max-width: 768px) {
  .page-title { display: block; }
  .hint { display: block; margin-left: 0; margin-top: 8px; }
}
</style>
