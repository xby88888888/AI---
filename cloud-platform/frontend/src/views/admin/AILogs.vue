<template>
  <div class="ai-logs-page">
    <div class="page-head"><div><h3>AI日志</h3><p>按任务号查询聊天、图片、视频调用记录</p></div><el-button type="primary" @click="fetchData">刷新</el-button></div>
    <div class="filters">
      <el-input v-model="filter.task_no" placeholder="任务号" clearable style="width:240px" @keyup.enter="resetFetch" @clear="resetFetch" />
      <el-input v-model="filter.zz_id" placeholder="站长ID" clearable style="width:120px" @keyup.enter="resetFetch" @clear="resetFetch" />
      <el-input v-model="filter.model" placeholder="模型名称" clearable style="width:180px" @keyup.enter="resetFetch" @clear="resetFetch" />
      <el-select v-model="filter.type" placeholder="类型" clearable style="width:120px" @change="resetFetch"><el-option label="聊天" value="chat" /><el-option label="图片" value="image" /><el-option label="视频" value="video" /></el-select>
      <el-select v-model="filter.status" placeholder="状态" clearable style="width:140px" @change="resetFetch"><el-option label="成功" value="succeeded" /><el-option label="失败/退款" value="failed" /><el-option label="生成中" value="running" /><el-option label="排队中" value="queued" /></el-select>
      <el-date-picker v-model="dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" @change="resetFetch" />
      <el-button @click="resetFetch">搜索</el-button>
    </div>
    <el-table :data="list" border stripe v-loading="loading">
      <el-table-column prop="task_no" label="任务号" width="210" show-overflow-tooltip />
      <el-table-column prop="zz_id" label="站长ID" width="90" />
      <el-table-column label="类型" width="80"><template #default="{row}"><el-tag size="small" :type="typeTag(row.type)">{{ typeText(row.type) }}</el-tag></template></el-table-column>
      <el-table-column prop="model_name" label="模型" min-width="150" show-overflow-tooltip />
      <el-table-column label="状态" width="110"><template #default="{row}"><el-tag size="small" :type="statusTag(row.status)">{{ statusText(row.status) }}</el-tag></template></el-table-column>
      <el-table-column label="进度" width="120"><template #default="{row}"><el-progress :percentage="row.progress || (row.status==='succeeded'?100:0)" :status="row.status==='failed'?'exception':row.status==='succeeded'?'success':undefined" /></template></el-table-column>
      <el-table-column label="消费" width="120"><template #default="{row}"><span :class="['cost-pill', row.cost > 0 ? 'cost-on' : 'cost-free']">{{ money(row.cost) }}</span></template></el-table-column>
      <el-table-column label="Token" width="210"><template #default="{row}"><div class="token-box"><span><b>输入</b>{{ row.input_tokens || 0 }}</span><span><b>输出</b>{{ row.output_tokens || 0 }}</span><span v-if="row.cache_tokens"><b>缓存</b>{{ row.cache_tokens }}</span></div></template></el-table-column>
      <el-table-column prop="ip" label="IP" width="140" show-overflow-tooltip />
      <el-table-column prop="user_agent" label="请求头" min-width="160" show-overflow-tooltip />
      <el-table-column label="耗时" width="90"><template #default="{row}">{{ durationText(row.duration_seconds) }}</template></el-table-column>
      <el-table-column label="调用时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
      <el-table-column prop="error_msg" label="失败原因" min-width="180" show-overflow-tooltip />
    </el-table>
    <el-pagination v-model:current-page="page" :total="total" :page-size="pageSize" layout="total,prev,pager,next" @current-change="fetchData" class="pager" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getAdminAILogs } from '../../api'
import { formatDateTime, formatMoney } from '../../utils/format'

const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filter = ref({ task_no: '', zz_id: '', model: '', type: '', status: '' })
const dateRange = ref(null)

onMounted(fetchData)
async function fetchData() {
  loading.value = true
  const params = { page: page.value, page_size: pageSize.value }
  Object.entries(filter.value).forEach(([k, v]) => { if (v) params[k] = v })
  if (dateRange.value) { params.start_date = dateRange.value[0]; params.end_date = dateRange.value[1] }
  const res = await getAdminAILogs(params)
  list.value = res.data || []
  total.value = res.total || 0
  loading.value = false
}
function resetFetch() { page.value = 1; fetchData() }
function typeText(v) { return { chat: '聊天', image: '图片', video: '视频' }[v] || v || '-' }
function typeTag(v) { return { chat: 'success', image: 'primary', video: 'warning' }[v] || 'info' }
function statusText(v) { return { succeeded: '成功', failed: '失败/退款', running: '生成中', queued: '排队中' }[v] || v || '-' }
function statusTag(v) { return { succeeded: 'success', failed: 'danger', running: 'warning', queued: 'info' }[v] || 'info' }
function durationText(v) { if (!v) return '-'; return v < 60 ? `${v}s` : `${Math.floor(v / 60)}m ${v % 60}s` }
const money = formatMoney
</script>

<style scoped>
.page-head { display:flex; justify-content:space-between; align-items:center; margin-bottom:14px; }
.page-head h3 { margin:0 0 4px; }
.page-head p { margin:0; color:#909399; font-size:13px; }
.filters { display:flex; gap:10px; flex-wrap:wrap; margin-bottom:12px; }
.cost-pill { display:inline-flex; justify-content:center; min-width:72px; padding:5px 10px; border-radius:999px; font-weight:700; font-size:13px; }
.cost-on { color:#b45309; background:#fff7ed; border:1px solid #fed7aa; }
.cost-free { color:#64748b; background:#f8fafc; border:1px solid #e2e8f0; }
.token-box { display:flex; gap:6px; flex-wrap:wrap; }
.token-box span { display:inline-flex; gap:4px; padding:4px 8px; border-radius:10px; background:#f6f8ff; color:#3b4260; border:1px solid #e5e9ff; font-size:12px; }
.token-box b { color:#7c89b0; font-weight:600; }
.pager { margin-top:20px; justify-content:flex-end; }
</style>
