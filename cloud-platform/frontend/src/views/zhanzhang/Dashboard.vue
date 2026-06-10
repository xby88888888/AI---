<template>
  <div class="zz-dashboard">
    <section class="hero-card">
      <div>
        <p class="eyebrow">AI CLOUD CONSOLE</p>
        <h2>站长云端控制台</h2>
        <p class="hero-desc">统一管理模型、额度、充值和账单消耗，掌握你的 AI 运营状态。</p>
        <div class="hero-actions">
          <el-button type="primary" size="large" @click="$router.push('/zz/recharge')">在线充值</el-button>
          <el-button v-if="permissions.is_free" type="success" size="large" @click="upgradeDialog=true">升级付费版</el-button>
        </div>
      </div>
      <div class="balance-box">
        <span>账户余额</span>
        <strong>{{ money2(info.balance) }}元</strong>
        <div :class="['auth-badge', permissions.is_pro ? 'pro' : (permissions.auth_expired ? 'expired' : 'free')]">
          <b>{{ permissions.auth_expired ? '授权已到期' : (permissions.is_pro ? '付费授权版' : '免费版本') }}</b>
          <small>到期时间：{{ authExpireText }}</small>
        </div>
        <div v-if="!permissions.is_free || permissions.auth_expired" :class="['rent-badge', monthlyFeeActive ? 'active' : 'expired', monthlyPaused ? 'paused' : '']">
          <b>{{ monthlyTitle }}</b>
          <small>{{ monthlySubtitle }}</small>
          <el-button v-if="permissions.is_pro" size="small" :type="monthlyFeeActive ? 'warning' : 'success'" @click="monthlyDialog=true">{{ monthlyFeeActive ? '续费月租' : '开通月租' }}</el-button>
        </div>
      </div>
    </section>

    <el-row :gutter="18" class="metric-grid">
      <el-col :span="6"><MetricCard title="聊天Token" :value="(info.chat_tokens||0).toLocaleString()" tone="blue" /></el-col>
      <el-col :span="6"><MetricCard title="图片额度" :value="`${info.image_count || 0} 张`" tone="purple" /></el-col>
      <el-col :span="6"><MetricCard title="视频额度" :value="`${info.video_count || 0} 条`" tone="orange" /></el-col>
      <el-col :span="6"><MetricCard title="今日费用" :value="`${money(tokenStats.today_cost)} 元`" tone="green" /></el-col>
    </el-row>

    <el-row :gutter="18">
      <el-col :span="16">
        <el-card class="panel-card version-card">
          <template #header><div class="panel-title">版本功能</div></template>
          <el-alert v-if="permissions.is_free || permissions.auth_expired" :title="permissions.free_reason || '当前为免费版，部分高级功能不可用。'" type="warning" show-icon :closable="false" class="mb" />
          <div class="feature-grid">
            <div><b>免费版可用</b><span>首页总览、在线充值、官方模型浏览、账单流水、个人中心</span></div>
            <div><b>授权版解锁</b><span>自定义模型/渠道、图片视频任务、域名变更、API Key重置、站长客户端云端能力</span></div>
          </div>
        </el-card>
        <el-card class="panel-card">
          <template #header><div class="panel-title">消耗概览</div></template>
          <div class="usage-grid">
            <div><span>今日 Token</span><strong>{{ tokenStats.today_tokens?.toLocaleString() }}</strong></div>
            <div><span>累计 Token</span><strong>{{ tokenStats.total_tokens?.toLocaleString() }}</strong></div>
            <div><span>累计费用</span><strong>{{ money(tokenStats.total_cost) }} 元</strong></div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="panel-card quick-card">
          <template #header><div class="panel-title">快捷操作</div></template>
          <el-button type="primary" @click="$router.push('/zz/recharge')">在线充值</el-button>
          <el-button @click="$router.push('/zz/profile')">个人中心</el-button>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="18">
      <el-col :span="24">
        <el-card class="panel-card">
          <template #header><div class="panel-title">公告通知</div></template>
          <div v-if="!announcements.length" class="empty">暂无公告</div>
          <div v-for="ann in announcements" :key="ann.id" class="notice-item">
            <strong>{{ ann.title }}</strong>
            <p>{{ ann.content }}</p>
          </div>
        </el-card>
      </el-col>
    </el-row>
    <el-dialog v-model="importantDialog" title="重要公告" width="560px">
      <div v-for="ann in importantAnnouncements" :key="ann.id" class="important-ann">
        <h3>{{ ann.title }}</h3>
        <p>{{ ann.content }}</p>
      </div>
      <template #footer><el-button type="primary" @click="importantDialog=false">我知道了</el-button></template>
    </el-dialog>
    <el-dialog v-model="upgradeDialog" title="升级付费授权版" width="480px">
      <el-alert title="升级后可使用自定义模型和站长客户端云端能力；授权有效期为 1 年，到期后月租权益会暂停使用。" type="info" show-icon :closable="false" class="mb" />
      <el-descriptions :column="1" border>
        <el-descriptions-item label="授权价格">{{ money2(permissions.auth_upgrade_price || 399) }} 元</el-descriptions-item>
        <el-descriptions-item label="授权期限">1 年</el-descriptions-item>
        <el-descriptions-item label="当前余额">{{ money(info.balance) }} 元</el-descriptions-item>
      </el-descriptions>
      <el-alert v-if="payMethod === 'balance' && balanceNotEnough(authUpgradeAmount)" :title="`余额不足，还差 ${money(authUpgradeAmount - Number(info.balance || 0))} 元，请先充值或选择在线支付。`" type="warning" show-icon :closable="false" class="mb" />
      <el-radio-group v-model="payMethod" style="margin-top:16px">
        <el-radio-button label="alipay">支付宝</el-radio-button>
        <el-radio-button label="wxpay">微信</el-radio-button>
        <el-radio-button label="balance">余额支付</el-radio-button>
      </el-radio-group>
      <template #footer><el-button @click="upgradeDialog=false">取消</el-button><el-button type="primary" :loading="paying" @click="upgradeAuth">确认升级</el-button></template>
    </el-dialog>
    <el-dialog v-model="monthlyDialog" :title="monthlyFeeActive ? '续费自定义模型月租' : '开通自定义模型月租'" width="480px">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="月租价格">{{ money2(monthlyFee) }} 元/月</el-descriptions-item>
        <el-descriptions-item label="购买月数"><el-input-number v-model="monthlyMonths" :min="1" :max="36" /></el-descriptions-item>
        <el-descriptions-item label="应付金额">{{ money2(monthlyFee * monthlyMonths) }} 元</el-descriptions-item>
        <el-descriptions-item label="当前余额">{{ money(info.balance) }} 元</el-descriptions-item>
      </el-descriptions>
      <el-alert v-if="monthlyPayMethod === 'balance' && balanceNotEnough(monthlyAmount)" :title="`余额不足，还差 ${money(monthlyAmount - Number(info.balance || 0))} 元，请先充值或选择在线支付。`" type="warning" show-icon :closable="false" class="mb" />
      <el-radio-group v-model="monthlyPayMethod" style="margin-top:16px">
        <el-radio-button label="alipay">支付宝</el-radio-button>
        <el-radio-button label="wxpay">微信</el-radio-button>
        <el-radio-button label="balance">余额支付</el-radio-button>
      </el-radio-group>
      <template #footer><el-button @click="monthlyDialog=false">取消</el-button><el-button type="primary" :loading="paying" @click="payMonthly">确认支付</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, defineComponent, h, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { zzDashboard, zzMonthlyFeeStatus, getLatestAnnouncements, zzDailyStats, zzPermissions, zzPayCreate, zzPayBalance } from '../../api'
import { formatDateTime, formatMoney, formatMoney2 } from '../../utils/format'

const MetricCard = defineComponent({
  props: { title: String, value: String, tone: String },
  setup(props) {
    return () => h('div', { class: ['metric-card', props.tone] }, [h('span', props.title), h('strong', props.value)])
  }
})

const info = ref({})
const monthlyFeeActive = ref(false)
const monthlyPaused = ref(false)
const monthlyFee = ref(99)
const monthlyExpireText = ref('-')
const announcements = ref([])
const importantDialog = ref(false)
const importantAnnouncements = ref([])
const tokenStats = ref({ today_tokens: 0, today_cost: 0, total_tokens: 0, total_cost: 0 })
const permissions = ref({ can_test_model: false })
const upgradeDialog = ref(false)
const payMethod = ref('alipay')
const monthlyDialog = ref(false)
const monthlyMonths = ref(1)
const monthlyPayMethod = ref('alipay')
const paying = ref(false)
const authUpgradeAmount = computed(() => Number(permissions.value.auth_upgrade_price || 399))
const monthlyAmount = computed(() => Number((monthlyFee.value * monthlyMonths.value).toFixed(2)))
const authExpireText = computed(() => {
  if (permissions.value.is_free && !permissions.value.auth_expired) return '永久'
  if (!info.value.auth_expire_time) return '永久'
  return formatDateTime(info.value.auth_expire_time)
})
const monthlyTitle = computed(() => monthlyPaused.value ? '月租暂停使用' : (monthlyFeeActive.value ? '月租已开通' : '月租未开通'))
const monthlySubtitle = computed(() => {
  if (monthlyPaused.value) return `月租到期时间：${monthlyExpireText.value}，授权续费后恢复使用`
  if (monthlyFeeActive.value) return `到期时间：${monthlyExpireText.value}`
  return '开通后可使用自定义模型能力'
})

onMounted(async () => {
  const [dash, fee, ann, stats, perms] = await Promise.all([zzDashboard(), zzMonthlyFeeStatus(), getLatestAnnouncements(5), zzDailyStats(), zzPermissions()])
  info.value = dash.data || {}
  monthlyFeeActive.value = fee.data?.monthly_fee_active || false
  monthlyPaused.value = fee.data?.monthly_fee_paused || false
  monthlyFee.value = Number(perms.data?.monthly_fee || fee.data?.monthly_fee || 99)
  monthlyExpireText.value = formatTime(fee.data?.monthly_fee_exp)
  announcements.value = ann.data || []
  importantAnnouncements.value = announcements.value.filter(item => item.type === 'danger')
  importantDialog.value = importantAnnouncements.value.length > 0
  tokenStats.value = { today_tokens: stats.data?.today_tokens || 0, today_cost: stats.data?.today_cost || 0, total_tokens: stats.data?.total_tokens || 0, total_cost: stats.data?.total_cost || 0 }
  permissions.value = perms.data || permissions.value
})

const upgradeAuth = async () => {
  if (paying.value) return
  const payload = { type: 'auth_upgrade', amount: authUpgradeAmount.value, months: 12 }
  if (payMethod.value === 'balance' && balanceNotEnough(authUpgradeAmount.value)) {
    ElMessage.warning(`余额不足，当前余额 ${money(info.value.balance)} 元，请先充值或选择在线支付`)
    return
  }
  paying.value = true
  if (payMethod.value === 'balance') {
    const res = await zzPayBalance(payload).finally(() => { paying.value = false })
    if (res.code === 200) { ElMessage.success('升级成功'); upgradeDialog.value = false; location.reload() }
    else ElMessage.error(res.msg || '余额支付失败')
    return
  }
  const res = await zzPayCreate({ ...payload, pay_method: payMethod.value }).finally(() => { paying.value = false })
  if (res.code === 200 && res.data?.pay_url) location.href = res.data.pay_url
  else ElMessage.error(res.msg || '创建支付订单失败')
}

const payMonthly = async () => {
  if (paying.value) return
  const amount = monthlyAmount.value
  const payload = { type: 'monthly', amount, months: monthlyMonths.value }
  if (monthlyPayMethod.value === 'balance' && balanceNotEnough(amount)) {
    ElMessage.warning(`余额不足，当前余额 ${money(info.value.balance)} 元，请先充值或选择在线支付`)
    return
  }
  paying.value = true
  if (monthlyPayMethod.value === 'balance') {
    const res = await zzPayBalance(payload).finally(() => { paying.value = false })
    if (res.code === 200) { ElMessage.success('月租开通成功'); monthlyDialog.value = false; location.reload() }
    else ElMessage.error(res.msg || '余额支付失败')
    return
  }
  const res = await zzPayCreate({ ...payload, pay_method: monthlyPayMethod.value }).finally(() => { paying.value = false })
  if (res.code === 200 && res.data?.pay_url) location.href = res.data.pay_url
  else ElMessage.error(res.msg || '创建支付订单失败')
}

function balanceNotEnough(amount) {
  return Number(info.value.balance || 0) < Number(amount || 0)
}

function money(value) {
  return formatMoney(value)
}

function money2(value) {
  return formatMoney2(value)
}

function formatTime(value) {
  if (!value) return '-'
  return formatDateTime(value)
}

</script>

<style>
.zz-dashboard { display: flex; flex-direction: column; gap: 18px; }
.hero-card { display: flex; justify-content: space-between; gap: 24px; padding: 28px; border-radius: 22px; color: #fff; background: radial-gradient(circle at top left, #60a5fa, transparent 34%), linear-gradient(135deg, #111827 0%, #1d4ed8 55%, #7c3aed 100%); box-shadow: 0 18px 50px rgba(37, 99, 235, .25); }
.eyebrow { margin: 0 0 8px; color: #bfdbfe; letter-spacing: .16em; font-size: 12px; }
.hero-card h2 { margin: 0; font-size: 30px; }
.hero-desc { color: #dbeafe; max-width: 560px; line-height: 1.7; }
.hero-actions { display: flex; gap: 10px; flex-wrap: wrap; }
.balance-box { min-width: 210px; padding: 20px; border-radius: 18px; background: rgba(255,255,255,.13); backdrop-filter: blur(10px); display: flex; flex-direction: column; gap: 12px; }
.balance-box span { color: #dbeafe; }
.balance-box strong { font-size: 32px; }
.auth-badge { padding: 12px; border-radius: 14px; display: grid; gap: 4px; background: rgba(255,255,255,.16); border: 1px solid rgba(255,255,255,.22); }
.auth-badge b { font-size: 18px; }
.auth-badge small { color: #dbeafe; }
.auth-badge.pro { background: linear-gradient(135deg, rgba(34,197,94,.28), rgba(59,130,246,.18)); }
.auth-badge.free { background: linear-gradient(135deg, rgba(148,163,184,.26), rgba(255,255,255,.12)); }
.auth-badge.expired { background: linear-gradient(135deg, rgba(239,68,68,.34), rgba(249,115,22,.18)); }
.rent-badge { padding: 12px; border-radius: 14px; display: grid; gap: 6px; background: rgba(255,255,255,.14); border: 1px solid rgba(255,255,255,.22); }
.rent-badge b { font-size: 16px; }
.rent-badge small { color: #dbeafe; }
.rent-badge.active { background: linear-gradient(135deg, rgba(59,130,246,.25), rgba(34,197,94,.18)); }
.rent-badge.expired { background: linear-gradient(135deg, rgba(249,115,22,.28), rgba(239,68,68,.18)); }
.rent-badge.paused { background: linear-gradient(135deg, rgba(239,68,68,.32), rgba(124,58,237,.16)); }
.metric-card { padding: 18px; min-height: 110px; border-radius: 18px; background: #fff; box-shadow: 0 10px 30px rgba(15,23,42,.06); border: 1px solid #eef2ff; display: flex; flex-direction: column; justify-content: space-between; }
.metric-card span { color: #64748b; }
.metric-card strong { font-size: 26px; color: #0f172a; }
.metric-card.blue { border-top: 4px solid #3b82f6; }
.metric-card.purple { border-top: 4px solid #8b5cf6; }
.metric-card.orange { border-top: 4px solid #f97316; }
.metric-card.green { border-top: 4px solid #22c55e; }
.panel-card { border-radius: 18px; }
.mb { margin-bottom: 14px; }
.version-card { margin-bottom: 18px; }
.feature-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 14px; }
.feature-grid div { padding: 16px; border-radius: 14px; background: #f8fafc; border: 1px solid #eef2ff; display: grid; gap: 8px; }
.feature-grid b { color: #111827; }
.feature-grid span { color: #64748b; line-height: 1.7; }
.panel-title { font-weight: 700; color: #111827; }
.usage-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 14px; }
.usage-grid div { padding: 16px; border-radius: 14px; background: #f8fafc; }
.usage-grid span { display: block; color: #64748b; margin-bottom: 8px; }
.usage-grid strong { font-size: 22px; }
.quick-card .el-card__body { display: grid; gap: 10px; }
.notice-item { padding: 12px 0; border-bottom: 1px solid #eef2f7; }
.notice-item p { color: #64748b; margin: 6px 0 0; line-height: 1.6; }
.important-ann { padding: 8px 0; }
.important-ann h3 { margin: 0 0 8px; color: #dc2626; }
.important-ann p { margin: 0; line-height: 1.7; color: #374151; white-space: pre-wrap; }
.empty { color: #94a3b8; }
@media (max-width: 768px) {
  .hero-card { flex-direction: column; padding: 20px; }
  .hero-card h2 { font-size: 24px; }
  .balance-box { min-width: 0; }
  .usage-grid { grid-template-columns: 1fr; }
}
</style>
