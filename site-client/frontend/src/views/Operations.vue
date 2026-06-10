<template>
  <div class="ops-page">
    <el-row :gutter="16">
      <el-col :xs="24" :lg="8">
        <el-card shadow="never">
          <template #header><div class="card-head"><span>任务异常处理</span><el-button type="primary" @click="inspectTasks">立即巡检</el-button></div></template>
          <el-alert title="自动巡检会把超时未完成的图片/视频任务标记失败并按本地记录退款。" type="info" show-icon :closable="false" />
          <div class="ops-hint">巡检结果：{{ inspectText }}</div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="8">
        <el-card shadow="never">
          <template #header><div class="card-head"><span>支付补单</span><el-button type="success" @click="repairOrder">手动补单</el-button></div></template>
          <el-input v-model="repair.order_no" placeholder="输入订单号" clearable />
          <el-input v-model="repair.remark" placeholder="备注" clearable style="margin-top:10px" />
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="8">
        <el-card shadow="never">
          <template #header><div class="card-head"><span>备份迁移</span></div></template>
          <div class="backup-actions">
            <el-button @click="exportBackup">导出配置</el-button>
            <el-upload :show-file-list="false" :auto-upload="false" accept="application/json" @change="importBackup"><el-button>导入配置</el-button></el-upload>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card shadow="never" class="section-card">
      <template #header><div class="card-head"><span>站内通知</span><el-button @click="markRead">全部已读</el-button></div></template>
      <el-table :data="notifications" stripe size="small">
        <el-table-column label="级别" width="90"><template #default="{row}"><el-tag :type="row.level==='warning'?'warning':row.level==='error'?'danger':'info'">{{ row.level || 'info' }}</el-tag></template></el-table-column>
        <el-table-column prop="title" label="标题" width="180" />
        <el-table-column prop="content" label="内容" min-width="260" show-overflow-tooltip />
        <el-table-column label="状态" width="80"><template #default="{row}">{{ row.read ? '已读' : '未读' }}</template></el-table-column>
        <el-table-column prop="created_at" label="时间" width="170" />
      </el-table>
    </el-card>

    <el-card shadow="never" class="section-card">
      <template #header><div class="card-head"><span>资产流水</span></div></template>
      <el-table :data="flows" stripe size="small">
        <el-table-column prop="created_at" label="时间" width="170" />
        <el-table-column prop="username" label="用户" width="120" />
        <el-table-column prop="type" label="类型" width="100" />
        <el-table-column prop="scene" label="场景" width="120" />
        <el-table-column label="余额变动" width="120"><template #default="{row}">{{ money(row.balance_delta) }}</template></el-table-column>
        <el-table-column label="钻石变动" width="120"><template #default="{row}">{{ row.diamonds_delta || 0 }}</template></el-table-column>
        <el-table-column prop="remark" label="备注" min-width="220" show-overflow-tooltip />
      </el-table>
    </el-card>

    <el-card shadow="never" class="section-card">
      <template #header><div class="card-head"><span>管理员操作日志</span></div></template>
      <el-table :data="adminLogs" stripe size="small">
        <el-table-column prop="created_at" label="时间" width="170" />
        <el-table-column prop="action" label="操作" width="150" />
        <el-table-column prop="target" label="对象" width="170" show-overflow-tooltip />
        <el-table-column prop="remark" label="备注" min-width="220" show-overflow-tooltip />
        <el-table-column prop="ip" label="IP" width="130" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { request, post } from '../api'

const flows = ref([])
const adminLogs = ref([])
const notifications = ref([])
const inspectText = ref('尚未巡检')
const repair = ref({ order_no: '', remark: '' })

async function load() {
  const [f, a, n] = await Promise.all([request('/api/asset-flows'), request('/api/admin-logs'), request('/api/notifications')])
  if (f.code === 200) flows.value = f.data || []
  if (a.code === 200) adminLogs.value = a.data || []
  if (n.code === 200) notifications.value = n.data || []
}
async function inspectTasks() {
  const res = await post('/api/ops/inspect-tasks')
  if (res.code === 200) { inspectText.value = `已修复 ${res.data?.fixed || 0} 个任务`; ElMessage.success(res.msg); load() }
}
async function repairOrder() {
  const res = await post('/api/ops/pay-orders/repair', repair.value)
  if (res.code === 200) { ElMessage.success('补单成功'); repair.value = { order_no: '', remark: '' }; load() }
}
function exportBackup() { window.open('/api/ops/backup/export', '_blank') }
async function importBackup(file) {
  const text = await file.raw.text()
  const res = await request('/api/ops/backup/import', { method: 'POST', body: text, headers: { 'Content-Type': 'application/json' } })
  if (res.code === 200) { ElMessage.success('导入成功'); load() }
}
async function markRead() { const res = await post('/api/notifications'); if (res.code === 200) load() }
function money(v) { const n = Number(v || 0); return `${n >= 0 ? '+' : ''}${n.toFixed(4)}` }
onMounted(load)
</script>

<style scoped>
.section-card { margin-top: 16px; }
.ops-hint { margin-top: 12px; color: #64748b; font-size: 13px; }
.backup-actions { display: flex; gap: 10px; flex-wrap: wrap; }
</style>
