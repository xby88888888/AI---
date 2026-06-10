<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head">
        <span>使用日志</span>
        <el-button @click="load">刷新</el-button>
      </div>
    </template>
    <div class="filter-bar">
      <el-select v-model="filterType" placeholder="全部类型" clearable style="width:130px" @change="load">
        <el-option label="全部类型" value="" />
        <el-option label="AI 问答" value="chat" />
        <el-option label="AI 生图" value="image" />
        <el-option label="视频生成" value="video" />
        <el-option label="充值记录" value="recharge" />
      </el-select>
      <el-select v-model="filterStatus" placeholder="全部状态" clearable style="width:130px" @change="load">
        <el-option label="全部状态" value="" />
        <el-option label="成功" value="succeeded" />
        <el-option label="失败" value="failed" />
        <el-option label="进行中" value="running" />
        <el-option label="已提交" value="submitted" />
      </el-select>
      <el-input v-model="keyword" placeholder="搜索用户/模型/提示词" clearable style="width:220px" @change="load" />
      <el-tag type="info" style="margin-left:auto">共 {{ logs.length }} 条</el-tag>
    </div>
    <el-table :data="logs" stripe>
      <el-table-column prop="created_at" label="时间" width="160" />
      <el-table-column prop="username" label="用户" width="110" />
      <el-table-column label="类型" width="90">
        <template #default="{row}">
          <el-tag size="small" :type="typeTagType(row.type)">{{ typeText(row.type) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{row}">
          <el-tag size="small" :type="statusTagType(row.status)">{{ statusText(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="model_name" label="模型" min-width="150" show-overflow-tooltip />
      <el-table-column prop="task_no" label="任务号" width="140" show-overflow-tooltip />
      <el-table-column label="Token" width="90">
        <template #default="{row}">{{ row.tokens || '-' }}</template>
      </el-table-column>
      <el-table-column label="钻石" width="80">
        <template #default="{row}">{{ row.diamonds || '-' }}</template>
      </el-table-column>
      <el-table-column label="金额" width="100">
        <template #default="{row}">{{ row.amount ? '¥'+money(row.amount) : '-' }}</template>
      </el-table-column>
      <el-table-column prop="prompt" label="提示词" min-width="180" show-overflow-tooltip />
      <el-table-column prop="remark" label="备注" min-width="200" show-overflow-tooltip />
    </el-table>
  </el-card>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { request } from '../api'

const logs = ref([])
const filterType = ref('')
const filterStatus = ref('')
const keyword = ref('')

async function load() {
  const params = new URLSearchParams()
  if (filterType.value) params.set('type', filterType.value)
  if (filterStatus.value) params.set('status', filterStatus.value)
  if (keyword.value) params.set('keyword', keyword.value)
  const url = '/api/logs' + (params.toString() ? '?' + params.toString() : '')
  const res = await request(url)
  if (res.code === 200) logs.value = res.data || []
}
function money(v) { return Number(v || 0).toFixed(2) }
function typeText(v) { return ({ chat: '问答', image: '生图', video: '视频', recharge: '充值' })[v] || v || '-' }
function typeTagType(v) { return ({ chat: 'primary', image: 'success', video: 'warning', recharge: 'info' })[v] || '' }
function statusText(v) { return ({ succeeded: '成功', failed: '失败', running: '进行中', queued: '排队中', submitted: '已提交', submitting: '提交中' })[v] || v || '-' }
function statusTagType(v) { return ({ succeeded: 'success', failed: 'danger', running: 'warning', queued: 'info', submitted: 'info', submitting: '' })[v] || '' }
onMounted(load)
</script>

<style scoped>
.filter-bar { display: flex; align-items: center; gap: 10px; margin-bottom: 16px; flex-wrap: wrap; }
</style>
