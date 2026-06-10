<template>
  <div class="admin-dashboard">
    <section class="ops-hero">
      <div>
        <p class="eyebrow">AI CLOUD OPS</p>
        <h2>运营驾驶舱</h2>
        <p>监控站长增长、模型调用、今日收入和云端服务状态。</p>
      </div>
      <div class="revenue-card">
        <span>今日收入</span>
        <strong>{{ money(adminStats.today_revenue) }}元</strong>
        <small>今日调用 {{ adminStats.today_calls || 0 }} 次</small>
      </div>
    </section>

    <el-row :gutter="18" class="metric-grid">
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric cyan"><span>渠道商</span><strong>{{ stats.channels }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric indigo"><span>上架模型</span><strong>{{ stats.models }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric emerald"><span>站长总数</span><strong>{{ stats.zhanzhangs }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric amber"><span>活跃站长</span><strong>{{ adminStats.active_zz||0 }} / {{ adminStats.total_zz||0 }}</strong></div></el-col>
    </el-row>
    <el-row :gutter="18" class="metric-grid">
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric emerald"><span>今日支付订单</span><strong>{{ adminStats.paid_orders || 0 }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric cyan"><span>今日订单收入</span><strong>{{ money(adminStats.today_order_amount) }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric amber"><span>待支付订单</span><strong>{{ adminStats.pending_orders || 0 }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric indigo"><span>模型扣费收入</span><strong>{{ money(adminStats.today_revenue) }}</strong></div></el-col>
    </el-row>
    <el-row :gutter="18" class="metric-grid">
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric cyan"><span>今日成本</span><strong>{{ money(adminStats.today_cost) }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric emerald"><span>今日利润</span><strong>{{ money(adminStats.today_profit) }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric amber"><span>今日新增站长</span><strong>{{ adminStats.today_new_zz || 0 }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric indigo"><span>活跃站长</span><strong>{{ adminStats.active_zz||0 }}</strong></div></el-col>
    </el-row>
    <el-alert v-if="monitor.alerts?.length" type="warning" show-icon :closable="false" :title="monitor.alerts.join('；')" />
    <el-row :gutter="18" class="metric-grid">
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric cyan"><span>运行/排队任务</span><strong>{{ monitor.tasks?.running || 0 }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric amber"><span>1小时失败任务</span><strong>{{ monitor.tasks?.failed_last_hour || 0 }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric emerald"><span>DB连接</span><strong>{{ monitor.db?.open || 0 }}</strong></div></el-col>
      <el-col :xs="24" :sm="12" :lg="6"><div class="ops-metric indigo"><span>Goroutine</span><strong>{{ monitor.runtime?.goroutines || 0 }}</strong></div></el-col>
    </el-row>

    <el-row :gutter="18">
      <el-col :xs="24" :lg="16">
        <el-card class="panel-card">
          <template #header><div class="panel-title">近7天趋势</div></template>
          <el-table :data="adminStats.daily_trend||[]" stripe>
            <el-table-column prop="date" label="日期" width="120" />
            <el-table-column prop="tokens" label="Token消耗" />
            <el-table-column prop="calls" label="调用次数" />
            <el-table-column label="收入(元)" width="120"><template #default="{row}">{{ money(row.cost) }}</template></el-table-column>
          </el-table>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="8">
        <el-card class="panel-card action-card">
          <template #header><div class="panel-title">运营动作</div></template>
          <el-button type="primary" @click="$router.push('/admin/models')">管理模型价格</el-button>
          <el-button @click="$router.push('/admin/channels')">检查渠道状态</el-button>
          <el-button @click="$router.push('/admin/zhanzhangs')">站长授权/额度</el-button>
          <el-button @click="$router.push('/admin/config')">支付与系统配置</el-button>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="18">
      <el-col :xs="24" :lg="12">
        <el-card class="panel-card">
          <template #header><div class="panel-title">今日关键数据</div></template>
          <div class="data-list">
            <div><span>Token 消耗</span><strong>{{ (adminStats.today_tokens||0).toLocaleString() }}</strong></div>
            <div><span>调用次数</span><strong>{{ adminStats.today_calls||0 }}</strong></div>
            <div><span>公告数量</span><strong>{{ announcements.length }}</strong></div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="12">
        <el-card class="panel-card">
          <template #header><div class="panel-title">最新公告</div></template>
          <div v-if="!announcements.length" class="empty">暂无公告</div>
          <div v-for="ann in announcements" :key="ann.id" class="notice-item">
            <el-tag size="small" :type="ann.type==='danger'?'danger':ann.type==='warning'?'warning':'primary'">{{ ann.type }}</el-tag>
            <strong>{{ ann.title }}</strong>
            <p>{{ ann.content }}</p>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="panel-card">
      <template #header><div class="panel-title">近7天模型利润排行</div></template>
      <el-table :data="adminStats.model_profits||[]" stripe>
        <el-table-column prop="model_name" label="模型" min-width="180" />
        <el-table-column prop="calls" label="调用次数" width="120" />
        <el-table-column prop="tokens" label="Token" width="140" />
        <el-table-column label="扣费收入" width="140"><template #default="{row}">{{ money(row.revenue) }} 元</template></el-table-column>
      </el-table>
    </el-card>

    <el-card class="panel-card">
      <template #header><div class="panel-title">近7天渠道失败排行</div></template>
      <el-table :data="adminStats.channel_failures||[]" stripe>
        <el-table-column prop="channel_name" label="渠道" min-width="180" />
        <el-table-column prop="failures" label="失败次数" width="120" />
        <el-table-column prop="total" label="总请求" width="120" />
        <el-table-column label="失败率" width="120"><template #default="{row}">{{ ((row.failure_rate || 0) * 100).toFixed(1) }}%</template></el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getChannels, getModels, getZhanZhangs, getLatestAnnouncements, getAdminDashboardStats, getMonitorStatus } from '../../api'
import { formatMoney } from '../../utils/format'

const stats = ref({ channels: 0, models: 0, zhanzhangs: 0 })
const adminStats = ref({})
const monitor = ref({})
const announcements = ref([])

onMounted(async () => {
  const [c, m, z, ann, dash, mon] = await Promise.all([
    getChannels({ page_size: 1 }), getModels({ page_size: 1, status: 1 }),
    getZhanZhangs({ page_size: 1 }), getLatestAnnouncements(5), getAdminDashboardStats(), getMonitorStatus()
  ])
  stats.value = { channels: c.total, models: m.total, zhanzhangs: z.total }
  announcements.value = ann.data || []
  adminStats.value = dash.data || {}
  monitor.value = mon.data || {}
})
const money = formatMoney
</script>

<style scoped>
.admin-dashboard { display: flex; flex-direction: column; gap: 18px; }
.ops-hero { display: flex; justify-content: space-between; align-items: stretch; gap: 24px; padding: 28px; border-radius: 22px; color: #fff; background: radial-gradient(circle at top right, #22d3ee, transparent 35%), linear-gradient(135deg, #020617 0%, #0f172a 48%, #1e40af 100%); box-shadow: 0 18px 48px rgba(15, 23, 42, .22); }
.eyebrow { margin: 0 0 8px; color: #67e8f9; letter-spacing: .16em; font-size: 12px; }
.ops-hero h2 { margin: 0; font-size: 30px; }
.ops-hero p { color: #cbd5e1; }
.revenue-card { min-width: 240px; padding: 20px; border-radius: 18px; background: rgba(255,255,255,.12); display: flex; flex-direction: column; gap: 10px; }
.revenue-card strong { font-size: 34px; }
.revenue-card small { color: #cbd5e1; }
.ops-metric { padding: 18px; min-height: 116px; border-radius: 18px; color: #0f172a; background: #fff; border: 1px solid #e2e8f0; box-shadow: 0 10px 30px rgba(15,23,42,.06); display: flex; flex-direction: column; justify-content: space-between; }
.ops-metric span { color: #64748b; }
.ops-metric strong { font-size: 28px; }
.ops-metric.cyan { border-top: 4px solid #06b6d4; }
.ops-metric.indigo { border-top: 4px solid #6366f1; }
.ops-metric.emerald { border-top: 4px solid #10b981; }
.ops-metric.amber { border-top: 4px solid #f59e0b; }
.panel-card { border-radius: 18px; }
.panel-title { font-weight: 700; color: #111827; }
.action-card .el-card__body { display: grid; gap: 10px; }
.action-card .el-button { margin-left: 0; }
.data-list { display: grid; gap: 12px; }
.data-list div { display: flex; justify-content: space-between; align-items: center; padding: 14px; border-radius: 14px; background: #f8fafc; }
.data-list span { color: #64748b; }
.data-list strong { font-size: 22px; }
.notice-item { padding: 12px 0; border-bottom: 1px solid #eef2f7; }
.notice-item strong { margin-left: 8px; }
.notice-item p { color: #64748b; margin: 8px 0 0; line-height: 1.6; }
.empty { color: #94a3b8; }
@media (max-width: 768px) {
  .ops-hero { flex-direction: column; padding: 20px; }
  .ops-hero h2 { font-size: 24px; }
  .revenue-card { min-width: 0; }
}
</style>
