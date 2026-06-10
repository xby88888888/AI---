<template>
  <div class="bills-page">
    <h3>账单流水</h3>
    <el-tabs v-model="activeTab" @tab-change="fetchData">
      <el-tab-pane label="模型扣费记录" name="token" />
      <el-tab-pane label="到账记录" name="balance" />
      <el-tab-pane label="我的订单" name="orders" />
      <el-tab-pane label="操作日志" name="operation" />
    </el-tabs>

    <div class="filters">
      <el-date-picker v-if="activeTab !== 'orders'" v-model="dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" @change="fetchData" />
      <template v-if="activeTab === 'orders'">
        <el-input v-model="orderFilter.order_no" placeholder="订单号" clearable style="width:220px" @change="fetchData" />
        <el-select v-model="orderFilter.type" placeholder="充值类型" clearable style="width:150px" @change="fetchData">
          <el-option label="套餐" value="package" />
          <el-option label="余额" value="balance" />
          <el-option label="月租" value="monthly" />
          <el-option label="Token" value="chat" />
          <el-option label="图片" value="image" />
          <el-option label="视频" value="video" />
        </el-select>
        <el-select v-model="orderFilter.status" placeholder="订单状态" clearable style="width:140px" @change="fetchData">
          <el-option label="待支付" value="0" />
          <el-option label="已支付" value="1" />
          <el-option label="已取消" value="2" />
        </el-select>
      </template>
      <template v-if="activeTab === 'balance'">
        <el-select v-model="balanceFilter.action" placeholder="记录类型" clearable style="width:170px" @change="fetchData">
          <el-option label="后台发放" value="admin_adjust" />
          <el-option label="后台设置" value="admin_set" />
          <el-option label="每日赠送" value="daily_gift" />
          <el-option label="额度充值到账" value="quota_add" />
          <el-option label="余额充值到账" value="balance_add" />
          <el-option label="套餐权益到账" value="package_add" />
          <el-option label="月租开通/续费" value="monthly_open" />
          <el-option label="授权升级" value="auth_upgrade" />
        </el-select>
      </template>
      <template v-if="activeTab === 'token'">
        <el-select v-model="tokenFilter.model_source" placeholder="模型类型" clearable style="width:150px" @change="fetchData">
          <el-option label="官方模型" value="official" />
          <el-option label="自定义模型" value="custom" />
        </el-select>
      </template>
      <el-button @click="resetFilters">重置</el-button>
    </div>

    <el-table :data="list" border stripe v-loading="loading">
      <template v-if="activeTab==='token'">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column label="模型类型" width="100"><template #default="{row}"><el-tag :type="row.model_source === 'custom' ? 'warning' : 'success'" size="small">{{ modelSourceText(row.model_source) }}</el-tag></template></el-table-column>
        <el-table-column prop="category" label="分类" width="80"><template #default="{row}">{{ typeText(row.category) }}</template></el-table-column>
        <el-table-column prop="model_name" label="模型" min-width="150" />
        <el-table-column prop="input_tokens" label="输入Token" width="100" />
        <el-table-column prop="output_tokens" label="输出Token" width="100" />
        <el-table-column prop="cache_tokens" label="缓存Token" width="100" />
        <el-table-column label="扣费/退费明细" min-width="260"><template #default="{row}"><span :class="chargeClass(row)">{{ chargeText(row) }}</span></template></el-table-column>
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeRow(row.id)">删除</el-button></template></el-table-column>
      </template>

      <template v-else-if="activeTab==='balance'">
        <el-table-column label="记录类型" width="130"><template #default="{row}"><el-tag :type="balanceTagType(row.action)" size="small">{{ actionText(row.action) }}</el-tag></template></el-table-column>
        <el-table-column label="来源" width="110"><template #default="{row}">{{ sourceText(row.source) }}</template></el-table-column>
        <el-table-column prop="ref_id" label="关联" width="150" show-overflow-tooltip />
        <el-table-column label="变动明细" min-width="260"><template #default="{row}"><div class="change-lines"><span v-for="item in changeItems(row)" :key="item" :class="item.startsWith('扣除') ? 'deduct-text' : 'add-text'">{{ item }}</span></div></template></el-table-column>
        <el-table-column prop="remark" label="备注" min-width="180" show-overflow-tooltip />
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeRow(row.id)">删除</el-button></template></el-table-column>
      </template>

      <template v-else-if="activeTab==='orders'">
        <el-table-column prop="order_no" label="订单号" width="190" show-overflow-tooltip />
        <el-table-column label="类型" width="90"><template #default="{row}">{{ typeText(row.type) }}</template></el-table-column>
        <el-table-column label="支付金额" width="120"><template #default="{row}"><span class="pay-text">+{{ money(row.amount) }} 元</span></template></el-table-column>
        <el-table-column label="到账/权益" min-width="240"><template #default="{row}"><div class="benefit-tags"><span v-for="item in benefitItems(row)" :key="item.text" :class="['benefit', item.cls]">{{ item.text }}</span></div></template></el-table-column>
        <el-table-column label="支付方式" width="90"><template #default="{row}">{{ {balance:'余额',alipay:'支付宝',wxpay:'微信'}[row.pay_method] || '-' }}</template></el-table-column>
        <el-table-column label="状态" width="90"><template #default="{row}"><el-tag :type="row.pay_status===1?'success':row.pay_status===2?'info':'warning'" size="small">{{ row.pay_status===1?'已支付':row.pay_status===2?'已取消':'待支付' }}</el-tag></template></el-table-column>
        <el-table-column label="支付倒计时" width="160"><template #default="{row}"><span v-if="row.pay_status===0" :class="row.expire_seconds<=0?'expired':'countdown'">{{ countdownText(row.expire_seconds) }}</span><span v-else>-</span></template></el-table-column>
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
      </template>

      <template v-else>
        <el-table-column prop="id" label="ID" width="60" />
		<el-table-column label="动作" width="120"><template #default="{row}">{{ operationActionText(row.action) }}</template></el-table-column>
        <el-table-column label="对象" width="120"><template #default="{row}">{{ targetTypeText(row.target_type) }}</template></el-table-column>
        <el-table-column prop="detail" label="详情" min-width="260" show-overflow-tooltip />
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeRow(row.id)">删除</el-button></template></el-table-column>
      </template>
    </el-table>
    <el-pagination v-model:current-page="page" :total="total" :page-size="pageSize" layout="total,prev,pager,next" @current-change="fetchData" class="pager" />
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { zzBills, zzOperationLogs, zzDeleteBill, zzDeleteOperationLog, zzOrders } from '../../api'
import { ElMessage } from 'element-plus'
import { formatDateTime, formatMoney } from '../../utils/format'

const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const dateRange = ref(null)
const activeTab = ref('token')
const orderFilter = ref({ type: '', status: '' })
const balanceFilter = ref({ action: '' })
const tokenFilter = ref({ model_source: '' })
const route = useRoute()
let timer = null

onMounted(() => {
  if (route.query.tab === 'orders') activeTab.value = 'orders'
  if (route.query.order_no) orderFilter.value.order_no = route.query.order_no
  fetchData()
  timer = setInterval(tickCountdown, 1000)
})

onUnmounted(() => { if (timer) clearInterval(timer) })

async function fetchData() {
  loading.value = true
  const params = { page: page.value, page_size: pageSize.value }
  if (activeTab.value !== 'orders' && dateRange.value) { params.start_date = dateRange.value[0]; params.end_date = dateRange.value[1] }
  if (activeTab.value === 'orders') {
    if (orderFilter.value.type) params.type = orderFilter.value.type
    if (orderFilter.value.status !== '') params.status = orderFilter.value.status
    if (orderFilter.value.order_no) params.order_no = orderFilter.value.order_no
  }
  if (activeTab.value === 'balance') params.view = 'balance'
  if (activeTab.value === 'balance' && balanceFilter.value.action) params.action = balanceFilter.value.action
  if (activeTab.value === 'token' && tokenFilter.value.model_source) params.model_source = tokenFilter.value.model_source
  const res = activeTab.value === 'token' || activeTab.value === 'balance' ? await zzBills(params) : activeTab.value === 'orders' ? await zzOrders(params) : await zzOperationLogs(params)
  list.value = res.data || []
  total.value = res.total || 0
  loading.value = false
}

function tickCountdown() {
  if (activeTab.value !== 'orders') return
  list.value.forEach(row => {
    if (row.pay_status === 0 && row.expire_seconds > 0) row.expire_seconds -= 1
  })
}

function countdownText(seconds) {
  if (!seconds || seconds <= 0) return '已超时，等待取消'
  const m = Math.floor(seconds / 60)
  const s = seconds % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

async function removeRow(id) {
  if (activeTab.value === 'token' || activeTab.value === 'balance') await zzDeleteBill(id)
  else if (activeTab.value === 'operation') await zzDeleteOperationLog(id)
  ElMessage.success('已删除')
  fetchData()
}

function resetFilters() {
  dateRange.value = null
  orderFilter.value = { type: '', status: '', order_no: '' }
  balanceFilter.value = { action: '' }
  tokenFilter.value = { model_source: '' }
  fetchData()
}

function actionText(action) {
  return {
    admin_adjust: '后台发放',
    admin_set: '后台设置',
    daily_gift: '每日赠送',
    quota_add: '额度充值到账',
    balance_add: '余额充值到账',
    package_add: '套餐权益到账',
    monthly_open: '月租开通/续费',
    auth_upgrade: '授权升级',
    recharge_paid: '订单支付成功',
    balance_pay: '余额支付订单',
    refund: '退款'
  }[action] || action || '-'
}

function operationActionText(action) {
  return { create: '创建', update: '更新', edit: '编辑', delete: '删除', test: '测试', retry: '重试', refresh_upstream: '查询上游', fail_refund: '失败退款', quota: '调整额度', authorize: '授权', toggle_status: '切换状态', clear: '清理', confirm: '确认', cancel: '取消' }[action] || action || '-'
}

function targetTypeText(type) {
  return { custom_model: '自定义模型', official_model: '官方模型', channel: '渠道', zhanzhang: '站长', order: '订单', log: '日志', model_task: '模型任务' }[type] || type || '-'
}

function sourceText(source) {
  return {
    admin: '后台',
    daily_gift: '每日赠送',
    order: '订单',
    deploy_report: '客户端上报'
  }[source] || source || '-'
}

function balanceTagType(action) {
  return {
    admin_adjust: 'success',
    admin_set: 'warning',
    daily_gift: 'success',
    quota_add: 'success',
    balance_add: 'success',
    package_add: 'success',
    monthly_open: 'success',
    auth_upgrade: 'success',
    recharge_paid: 'success',
    balance_pay: 'warning',
    refund: 'info'
  }[action] || 'info'
}

function typeText(type) {
  return { package: '套餐', balance: '余额', monthly: '月租', chat: '聊天', image: '图片', video: '视频' }[type] || type || '-'
}

function modelSourceText(source) {
  return { official: '官方模型', custom: '自定义模型' }[source] || '模型'
}

function benefitItems(row) {
  const items = []
  if (row.balance > 0) items.push({ text: `余额 +${money(row.balance)}元`, cls: 'balance' })
  if (row.chat_tokens > 0) items.push({ text: `Token +${row.chat_tokens}`, cls: 'token' })
  if (row.image_count > 0) items.push({ text: `图片 +${row.image_count}`, cls: 'image' })
  if (row.video_count > 0) items.push({ text: `视频 +${row.video_count}`, cls: 'video' })
  if (row.months > 0) items.push({ text: `月租 +${row.months}月`, cls: 'month' })
  return items.length ? items : [{ text: '-', cls: '' }]
}

function chargeText(row) {
  if (row.cost < 0) return `退回余额 ${money(Math.abs(row.cost))} 元`
  if (row.model_source === 'official') {
    return `扣除余额 ${money(row.cost || 0)} 元`
  }
  const tokens = (row.input_tokens || 0) + (row.output_tokens || 0) + (row.cache_tokens || 0)
  if (tokens > 0) return `扣除 ${tokens} Token`
  if (row.category === 'image') return `扣除图片次数 ${row.image_count || 1} 次`
  if (row.category === 'video') return '扣除视频次数 1 次'
  if ((row.cost || 0) > 0) return `扣除余额 ${money(row.cost)} 元`
  return '0'
}

function chargeClass(row) {
  if ((row.cost || 0) > 0) return 'cost-text'
  if (row.category === 'image') return 'quota-text image'
  if (row.category === 'video') return 'quota-text video'
  return 'quota-text token'
}

function signed(value, unit = '') {
  const n = Number(value || 0)
  if (n === 0) return '-'
  return `${n > 0 ? '+' : ''}${money(n)}${unit}`
}

function changeItems(row) {
  const items = []
  addChange(items, row.balance_change, '余额', '元', row.balance_before, row.balance_after)
  addChange(items, row.chat_token_change, 'Token', '个', row.chat_token_before, row.chat_token_after)
  addChange(items, row.image_change, '图片次数', '次', row.image_before, row.image_after)
  addChange(items, row.video_change, '视频次数', '次', row.video_before, row.video_after)
  return items.length ? items : ['无额度变动']
}

function addChange(items, value, name, unit, before, after) {
  const n = Number(value || 0)
  if (n > 0) items.push(`${name}原${formatAbs(before)}${unit}，增加${formatAbs(n)}${unit}，现剩${formatAbs(after)}${unit}`)
  if (n < 0) items.push(`${name}原${formatAbs(before)}${unit}，扣除${formatAbs(n)}${unit}，现剩${formatAbs(after)}${unit}`)
}

function formatAbs(value) {
  const n = Math.abs(Number(value || 0))
  return Number.isInteger(n) ? `${n}` : money(n)
}
function money(value) { return formatMoney(value) }
</script>

<style scoped>
.filters { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 16px; }
.cost-text { color: #dc2626; font-weight: 800; }
.quota-text { font-weight: 800; }
.quota-text.token { color: #1d4ed8; }
.quota-text.image { color: #7e22ce; }
.quota-text.video { color: #c2410c; }
.pay-text { color: #16a34a; font-weight: 800; }
.change-lines { display: flex; flex-wrap: wrap; gap: 6px; }
.change-lines span { padding: 4px 8px; border-radius: 999px; font-size: 12px; font-weight: 800; }
.add-text { color: #047857; background: #ecfdf5; }
.deduct-text { color: #b91c1c; background: #fef2f2; }
.countdown { color: #d97706; font-weight: 800; }
.expired { color: #dc2626; font-weight: 800; }
.benefit-tags { display: flex; flex-wrap: wrap; gap: 6px; }
.benefit { padding: 4px 8px; border-radius: 999px; font-size: 12px; font-weight: 700; background: #f3f4f6; color: #374151; }
.benefit.balance { background: #ecfdf5; color: #047857; }
.benefit.token { background: #eff6ff; color: #1d4ed8; }
.benefit.image { background: #faf5ff; color: #7e22ce; }
.benefit.video { background: #fff7ed; color: #c2410c; }
.benefit.month { background: #fef2f2; color: #b91c1c; }
.pager { margin-top: 20px; justify-content: flex-end; }
</style>
