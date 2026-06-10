<template>
  <div>
    <h3>日志中心</h3>
    <el-tabs v-model="activeTab" @tab-change="fetchData">
      <el-tab-pane label="Token消耗日志" name="token" />
      <el-tab-pane label="资金/额度流水" name="balance" />
      <el-tab-pane label="接口请求日志" name="api-request" />
      <el-tab-pane label="充值扣费日志" name="recharge" />
      <el-tab-pane label="模型任务记录" name="model-task" />
      <el-tab-pane label="异常扣费保护" name="anomaly" />
      <el-tab-pane label="图片/视频生成记录" name="image-task" />
      <el-tab-pane label="操作日志" name="operation" />
    </el-tabs>
    <el-popconfirm title="确认清理当前类型日志?" @confirm="clearCurrentLogs">
      <template #reference><el-button type="danger" style="margin-bottom:10px">清理当前日志</el-button></template>
    </el-popconfirm>

    <el-row v-if="activeTab === 'token'" :gutter="16" style="margin:10px 0">
      <el-col :span="8"><el-card><div class="sl">总Token</div><div class="sv">{{ summary.total_tokens }}</div></el-card></el-col>
      <el-col :span="8"><el-card><div class="sl">总费用/余额扣费</div><div class="sv">{{ money(summary.total_cost) }}元</div></el-card></el-col>
      <el-col :span="8"><el-card><div class="sl">调用次数</div><div class="sv">{{ summary.total_calls }}</div></el-card></el-col>
    </el-row>

    <div v-if="activeTab === 'anomaly'" style="margin:10px 0;display:flex;gap:10px;align-items:center;flex-wrap:wrap">
      <el-select v-model="anomalyType" style="width:220px" @change="fetchData">
        <el-option label="扣费为0但调用成功" value="zero_cost_success" />
        <el-option label="有预扣但未完成" value="reserved_unfinished" />
        <el-option label="任务长时间排队/运行" value="stuck_running" />
        <el-option label="成功但无用量" value="success_no_usage" />
      </el-select>
      <el-button @click="fetchData">刷新</el-button>
    </div>

    <div v-if="activeTab === 'model-task'" class="task-search-bar">
      <el-input v-model="taskFilter.task_no" placeholder="任务号" clearable style="width:220px" @keyup.enter="resetTaskSearch" @clear="resetTaskSearch" />
      <el-input v-model="taskFilter.zz_id" placeholder="站长ID" clearable style="width:120px" @keyup.enter="resetTaskSearch" @clear="resetTaskSearch" />
      <el-input v-model="taskFilter.model" placeholder="模型名称" clearable style="width:180px" @keyup.enter="resetTaskSearch" @clear="resetTaskSearch" />
      <el-select v-model="taskFilter.function" placeholder="类型" clearable style="width:120px" @change="resetTaskSearch"><el-option label="聊天" value="chat" /><el-option label="图片" value="image" /><el-option label="视频" value="video" /></el-select>
      <el-select v-model="taskFilter.status" placeholder="状态" clearable style="width:140px" @change="resetTaskSearch"><el-option label="成功" value="succeeded" /><el-option label="失败" value="failed" /><el-option label="生成中" value="running" /><el-option label="排队中" value="queued" /></el-select>
      <el-date-picker v-model="taskDateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" @change="resetTaskSearch" />
      <el-button @click="resetTaskSearch">搜索</el-button>
    </div>

    <el-table :data="list" border stripe v-loading="loading" style="margin-top:10px">
      <template v-if="activeTab === 'token'">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="zz_id" label="站长ID" width="80" />
        <el-table-column prop="model_name" label="模型" width="140" />
        <el-table-column prop="input_tokens" label="输入Token" width="100" />
        <el-table-column prop="output_tokens" label="输出Token" width="100" />
        <el-table-column prop="cache_tokens" label="缓存Token" width="100" />
        <el-table-column label="费用(元)" width="120"><template #default="{row}">{{ money(row.cost) }}</template></el-table-column>
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeLog(row.id)">删除</el-button></template></el-table-column>
      </template>
      <template v-if="activeTab === 'operation'">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="operator" label="操作人" width="120" />
        <el-table-column label="对象" width="120"><template #default="{row}">{{ targetTypeText(row.target_type) }}</template></el-table-column>
        <el-table-column prop="target_id" label="对象ID" width="90" />
        <el-table-column label="动作" width="120"><template #default="{row}">{{ operationActionText(row.action) }}</template></el-table-column>
        <el-table-column prop="detail" label="详情" min-width="260" show-overflow-tooltip />
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeLog(row.id)">删除</el-button></template></el-table-column>
      </template>
      <template v-if="activeTab === 'balance'">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="zz_id" label="站长ID" width="80" />
        <el-table-column prop="zz_username" label="站长" width="110" />
        <el-table-column prop="action" label="动作" width="130" />
        <el-table-column prop="source" label="来源" width="100" />
        <el-table-column prop="ref_id" label="关联" width="160" show-overflow-tooltip />
        <el-table-column label="余额变动" width="130"><template #default="{row}">{{ signed(row.balance_change, '元') }}</template></el-table-column>
        <el-table-column label="Token" width="100"><template #default="{row}">{{ signed(row.chat_token_change) }}</template></el-table-column>
        <el-table-column label="图片" width="80"><template #default="{row}">{{ signed(row.image_change) }}</template></el-table-column>
        <el-table-column label="视频" width="80"><template #default="{row}">{{ signed(row.video_change) }}</template></el-table-column>
        <el-table-column prop="remark" label="备注" min-width="180" show-overflow-tooltip />
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeLog(row.id)">删除</el-button></template></el-table-column>
      </template>
      <template v-if="activeTab === 'api-request'">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="channel_name" label="渠道" width="120" />
        <el-table-column prop="request_url" label="请求地址" min-width="200" show-overflow-tooltip />
        <el-table-column prop="status_code" label="状态码" width="80" />
        <el-table-column prop="response_time" label="耗时(ms)" width="90" />
        <el-table-column label="结果" width="70">
          <template #default="{ row }"><el-tag :type="row.success===1?'success':'danger'" size="small">{{ row.success===1?'成功':'失败' }}</el-tag></template>
        </el-table-column>
        <el-table-column prop="error_msg" label="错误信息" min-width="150" show-overflow-tooltip />
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeLog(row.id)">删除</el-button></template></el-table-column>
      </template>
      <template v-if="activeTab === 'recharge'">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="zz_id" label="站长ID" width="80" />
        <el-table-column prop="order_no" label="订单号" width="200" />
        <el-table-column prop="type" label="类型" width="100" />
        <el-table-column label="金额" width="100"><template #default="{row}">{{ money(row.amount) }}</template></el-table-column>
        <el-table-column label="支付状态" width="90">
          <template #default="{ row }"><el-tag :type="row.pay_status===1?'success':'warning'" size="small">{{ row.pay_status===1?'已支付':'待支付' }}</el-tag></template>
        </el-table-column>
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeLog(row.id)">删除</el-button></template></el-table-column>
      </template>
      <template v-if="activeTab === 'image-task'">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="zz_id" label="站长ID" width="80" />
        <el-table-column prop="source" label="来源" width="100">
          <template #default="{ row }"><el-tag size="small">{{ sourceText(row.source) }}</el-tag></template>
        </el-table-column>
        <el-table-column label="类型" width="80"><template #default="{row}">{{ functionText(row.function || 'image') }}</template></el-table-column>
        <el-table-column prop="model_name" label="模型" width="150" />
        <el-table-column prop="prompt" label="提示词" min-width="220" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }"><el-tag :type="row.status === 'succeeded' ? 'success' : row.status === 'failed' ? 'danger' : 'warning'" size="small">{{ taskStatusText(row.status) }}</el-tag></template>
        </el-table-column>
        <el-table-column prop="progress" label="进度" width="80">
          <template #default="{ row }">{{ row.progress || 0 }}%</template>
        </el-table-column>
        <el-table-column label="费用" width="120"><template #default="{row}">{{ money(row.cost) }}</template></el-table-column>
        <el-table-column label="结果" width="90">
          <template #default="{ row }"><el-button v-if="parseTaskMedia(row).images.length || parseTaskMedia(row).video" size="small" @click="previewGeneration(row)">查看</el-button><span v-else>-</span></template>
        </el-table-column>
        <el-table-column prop="error_msg" label="错误" min-width="160" show-overflow-tooltip />
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="80"><template #default="{row}"><el-button size="small" type="danger" @click="removeLog(row.id)">删除</el-button></template></el-table-column>
      </template>
      <template v-if="activeTab === 'model-task'">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="task_no" label="任务号" width="180" show-overflow-tooltip />
        <el-table-column prop="zz_id" label="站长ID" width="80" />
        <el-table-column label="来源" width="90"><template #default="{row}"><el-tag size="small">{{ sourceText(row.source) }}</el-tag></template></el-table-column>
        <el-table-column label="类型" width="80"><template #default="{row}">{{ functionText(row.function) }}</template></el-table-column>
        <el-table-column prop="model_name" label="模型" width="150" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="90"><template #default="{row}"><el-tag :type="row.status==='succeeded'?'success':row.status==='failed'?'danger':'warning'" size="small">{{ taskStatusText(row.status) }}</el-tag></template></el-table-column>
        <el-table-column prop="progress" label="进度" width="120"><template #default="{row}"><el-progress :percentage="row.progress || 0" :status="row.status==='failed'?'exception':row.status==='succeeded'?'success':undefined" /></template></el-table-column>
        <el-table-column label="费用" width="120"><template #default="{row}">{{ money(row.cost) }}</template></el-table-column>
        <el-table-column prop="error_msg" label="错误" min-width="160" show-overflow-tooltip />
        <el-table-column label="创建时间" width="170"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
        <el-table-column label="操作" width="360"><template #default="{row}"><el-button size="small" @click="viewTask(row)">详情</el-button><el-button v-if="canQueryUpstream(row)" size="small" type="primary" @click="refreshTask(row)">查询上游/补单</el-button><el-button v-if="canRepair(row)" size="small" type="warning" :disabled="taskRunning(row)" @click="retryTask(row)">重试</el-button><el-button v-if="canRepair(row)" size="small" type="danger" @click="failRefundTask(row)">失败退款</el-button><el-button size="small" type="danger" @click="removeLog(row.id)">删除</el-button></template></el-table-column>
      </template>
      <template v-if="activeTab === 'anomaly'">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="task_no" label="任务号" width="180" show-overflow-tooltip />
        <el-table-column prop="zz_id" label="站长ID" width="80" />
        <el-table-column label="类型" width="80"><template #default="{row}">{{ functionText(row.function) }}</template></el-table-column>
        <el-table-column prop="model_name" label="模型" width="150" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="90"><template #default="{row}"><el-tag :type="row.status==='succeeded'?'success':row.status==='failed'?'danger':'warning'" size="small">{{ taskStatusText(row.status) }}</el-tag></template></el-table-column>
        <el-table-column label="预扣" width="110"><template #default="{row}">{{ money(row.reserved) }}</template></el-table-column>
        <el-table-column label="费用" width="120"><template #default="{row}">{{ money(row.cost) }}</template></el-table-column>
        <el-table-column prop="error_msg" label="错误" min-width="160" show-overflow-tooltip />
        <el-table-column label="更新时间" width="170"><template #default="{row}">{{ formatDateTime(row.updated_at) }}</template></el-table-column>
        <el-table-column label="操作" width="360"><template #default="{row}"><el-button size="small" @click="viewTask(row)">详情</el-button><el-button v-if="canQueryUpstream(row)" size="small" type="primary" @click="refreshTask(row)">查询上游/补单</el-button><el-button v-if="canRepair(row)" size="small" type="warning" :disabled="taskRunning(row)" @click="retryTask(row)">重试</el-button><el-button v-if="canRepair(row)" size="small" type="danger" @click="failRefundTask(row)">失败退款</el-button></template></el-table-column>
      </template>
    </el-table>
    <el-pagination v-model:current-page="page" :total="total" :page-size="pageSize" layout="total,prev,pager,next" @current-change="fetchData" style="margin-top:20px;justify-content:flex-end" />
    <el-dialog title="生成结果" v-model="imageDialog" width="720px">
      <div class="image-preview-list"><img v-for="img in previewList" :key="img" :src="img" /></div>
      <video v-if="previewVideo" :src="previewVideo" controls class="video-preview" />
    </el-dialog>
    <el-dialog title="模型任务详情" v-model="taskDialog" width="820px">
      <el-descriptions :column="2" border v-if="currentTask">
        <el-descriptions-item label="任务号">{{ currentTask.task_no }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ taskStatusText(currentTask.status) }}</el-descriptions-item>
        <el-descriptions-item label="来源">{{ sourceText(currentTask.source) }}</el-descriptions-item>
        <el-descriptions-item label="类型">{{ functionText(currentTask.function) }}</el-descriptions-item>
        <el-descriptions-item label="模型">{{ currentTask.model_name }}</el-descriptions-item>
        <el-descriptions-item label="费用">{{ money(currentTask.cost) }}</el-descriptions-item>
      </el-descriptions>
      <el-tabs style="margin-top:16px">
        <el-tab-pane label="解析预览">
          <div v-if="parsedTask.images.length" class="image-preview-list"><img v-for="img in parsedTask.images" :key="img" :src="img" /></div>
          <video v-if="parsedTask.video" :src="parsedTask.video" controls class="video-preview" />
          <el-empty v-if="!parsedTask.images.length && !parsedTask.video" description="暂无可预览结果" />
        </el-tab-pane>
        <el-tab-pane label="请求"><pre>{{ pretty(currentTask?.request_body) }}</pre></el-tab-pane>
        <el-tab-pane label="结果"><pre>{{ pretty(currentTask?.result) }}</pre></el-tab-pane>
        <el-tab-pane label="原始响应"><pre>{{ currentTask?.raw_response || '-' }}</pre></el-tab-pane>
        <el-tab-pane label="错误"><pre>{{ currentTask?.error_msg || '-' }}</pre></el-tab-pane>
      </el-tabs>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, ref, onMounted } from 'vue'
import { getLogs, getModelTaskDetail, clearLogs, deleteLog, getBillingAnomalies, refreshModelTask, retryModelTask, failRefundModelTask } from '../../api'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formatDateTime, formatMoney } from '../../utils/format'

const activeTab = ref('token')
const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const summary = ref({ total_tokens: 0, total_cost: 0, total_calls: 0 })
const anomalyType = ref('zero_cost_success')
const imageDialog = ref(false)
const previewList = ref([])
const previewVideo = ref('')
const taskDialog = ref(false)
const currentTask = ref(null)
const taskFilter = ref({ task_no: '', zz_id: '', model: '', function: '', status: '' })
const taskDateRange = ref(null)

onMounted(() => fetchData())

const fetchData = async () => {
  loading.value = true
  const params = { page: page.value, page_size: pageSize.value }
  if (activeTab.value === 'model-task') {
    Object.entries(taskFilter.value).forEach(([k, v]) => { if (v) params[k] = v })
    if (taskDateRange.value) { params.start_date = taskDateRange.value[0]; params.end_date = taskDateRange.value[1] }
  }
  const res = activeTab.value === 'anomaly'
    ? await getBillingAnomalies({ type: anomalyType.value, page: page.value, page_size: pageSize.value })
    : await getLogs(activeTab.value, params)
  list.value = res.data; total.value = res.total
  summary.value = res.summary || { total_tokens: 0, total_cost: 0, total_calls: 0 }
  loading.value = false
}
const resetTaskSearch = () => { page.value = 1; fetchData() }
const clearCurrentLogs = async () => {
  await clearLogs(activeTab.value)
  ElMessage.success('已清理')
  fetchData()
}
const removeLog = async (id) => {
  await deleteLog(activeTab.value, id)
  ElMessage.success('已删除')
  fetchData()
}
const parseList = (value) => {
  if (!value) return []
  if (Array.isArray(value)) return value
  try { return JSON.parse(value) } catch { return [] }
}
const previewImages = (row) => {
  previewList.value = parseList(row.images)
  previewVideo.value = ''
  imageDialog.value = true
}
const previewGeneration = (row) => {
  const media = parseTaskMedia(row)
  previewList.value = media.images
  previewVideo.value = media.video
  imageDialog.value = true
}
const viewTask = async (row) => {
  if (row.id) {
    const res = await getModelTaskDetail(row.id)
    currentTask.value = res.data || row
  } else {
    currentTask.value = row
  }
  taskDialog.value = true
}
const canRepair = (row) => ['cloud', 'client'].includes(row.source) && ['queued', 'running', 'failed'].includes(row.status) && ['image', 'video'].includes(row.function)
const canQueryUpstream = (row) => {
  const text = `${row.source || ''} ${row.function || ''} ${row.error_msg || ''} ${row.raw_response || ''} ${row.request_body || ''}`.toLowerCase()
  const imageVideo = ['image', 'video'].includes(row.function) || text.includes('images/generations') || text.includes('videos/generations') || text.includes('/images/') || text.includes('/videos/')
  return imageVideo && ['cloud', 'client', '', undefined, null].includes(row.source)
}
const taskRunning = (row) => ['queued', 'running'].includes(row.status)
const refreshTask = async (row) => {
  const res = await refreshModelTask(row.id)
  if (res.code === 200) ElMessage.success(res.msg || '已同步上游结果')
  else ElMessage.warning(res.msg || '未查询到完成结果')
  fetchData()
}
const retryTask = async (row) => {
  if (taskRunning(row)) return ElMessage.warning('任务仍在进行中，不能重试，请等待完成或失败后再操作')
  const refresh = await refreshModelTask(row.id)
  if (refresh.code === 200) { ElMessage.success(refresh.msg || '已同步上游结果'); fetchData(); return }
  await ElMessageBox.confirm(refresh.msg || '未从上游查询到完成结果，是否重新入队生成新任务？', `确认重新入队 ${row.task_no || row.id}`, { confirmButtonText: '确认重新入队', cancelButtonText: '取消', type: 'warning' })
  const res = await retryModelTask(row.id)
  if (res.code === 200) ElMessage.success(res.msg || '已重新入队')
  else ElMessage.error(res.msg || '操作失败')
  fetchData()
}
const failRefundTask = async (row) => { await failRefundModelTask(row.id); ElMessage.success('已标记失败并退款'); fetchData() }
const taskStatusText = (status) => ({ queued: '排队中', running: '生成中', succeeded: '已完成', failed: '失败' }[status] || status)
const sourceText = (source) => ({ cloud: '云端', client: '客户端', client_custom: '客户端自定义', official: '官方', custom: '自定义', admin: '后台' }[source] || source)
const functionText = (fn) => ({ chat: '聊天', image: '图片', video: '视频' }[fn] || fn)
const operationActionText = (action) => ({ create: '创建', update: '更新', edit: '编辑', delete: '删除', test: '测试', retry: '重试', refresh_upstream: '查询上游', fail_refund: '失败退款', quota: '调整额度', authorize: '授权', toggle_status: '切换状态', clear: '清理', confirm: '确认', cancel: '取消' }[action] || action || '-')
const targetTypeText = (type) => ({ custom_model: '自定义模型', official_model: '官方模型', channel: '渠道', zhanzhang: '站长', order: '订单', log: '日志', model_task: '模型任务', daily_gift: '每日赠送' }[type] || type || '-')
const pretty = (value) => { if (!value) return '-'; try { return JSON.stringify(JSON.parse(value), null, 2) } catch { return value } }
const parsedTask = computed(() => parseTaskMedia(currentTask.value))
const parseTaskMedia = (task) => {
  const urls = []
  collectUrls(safeJSON(task?.result), urls)
  collectUrls(safeJSON(task?.raw_response), urls)
  const video = urls.find(u => /\.(mp4|webm|mov|m3u8)(\?|$)/i.test(u)) || ''
  const images = urls.filter(u => !/\.(mp4|webm|mov|m3u8)(\?|$)/i.test(u))
  return { images, video }
}
const safeJSON = (value) => { if (!value) return null; if (typeof value !== 'string') return value; try { return JSON.parse(value) } catch { return value } }
const collectUrls = (value, out) => {
  value = safeJSON(value)
  if (!value) return
  if (typeof value === 'string') { if (/^(https?:\/\/|data:image\/)/.test(value)) out.push(value); return }
  if (Array.isArray(value)) return value.forEach(v => collectUrls(v, out))
  if (typeof value === 'object') return Object.values(value).forEach(v => collectUrls(v, out))
}
const signed = (value, unit = '') => {
  const n = Number(value || 0)
  if (n === 0) return '-'
  return `${n > 0 ? '+' : ''}${money(n)}${unit}`
}
const money = formatMoney
</script>

<style scoped>
.sl { font-size: 13px; color: #909399; }
.sv { font-size: 20px; font-weight: bold; color: #303133; margin-top: 4px; }
.image-preview-list { display: flex; flex-wrap: wrap; gap: 12px; }
.image-preview-list img { width: 200px; height: 200px; object-fit: cover; border-radius: 8px; border: 1px solid #dcdfe6; }
.video-preview { width: 100%; max-height: 460px; border-radius: 8px; background: #111827; }
.task-search-bar { margin:10px 0; display:flex; gap:10px; align-items:center; flex-wrap:wrap; }
pre { max-height: 360px; overflow: auto; background: #0f172a; color: #e5e7eb; padding: 12px; border-radius: 8px; white-space: pre-wrap; word-break: break-word; }
</style>
