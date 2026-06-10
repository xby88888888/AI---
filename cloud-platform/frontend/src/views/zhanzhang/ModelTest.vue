<template>
  <div class="model-test-page">
    <div class="page-header">
      <div>
        <h3>模型测试</h3>
        <p>独立测试聊天和图片生成，按模型真实返回结果展示和扣费。</p>
      </div>
      <el-button @click="loadModels" :loading="loading">刷新模型</el-button>
    </div>

    <el-card class="selector-card">
      <el-form label-width="90px">
        <el-form-item label="模型来源">
          <el-radio-group v-model="source">
            <el-radio-button label="official">官方模型</el-radio-button>
            <el-radio-button label="custom">自定义模型</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="选择模型">
          <el-select v-model="selectedModelID" filterable placeholder="请选择要测试的模型" style="width:100%">
            <el-option v-for="model in currentModels" :key="model.id" :label="`${model.name || model.model_name} (${model.model_name})`" :value="model.id" />
          </el-select>
        </el-form-item>
      </el-form>
    </el-card>

    <el-row :gutter="18">
      <el-col :xs="24" :lg="12">
        <el-card class="test-card">
          <template #header>
            <div class="card-header">
              <span>聊天测试</span>
              <el-tag type="success">Token 计费</el-tag>
            </div>
          </template>
          <el-input v-model="chatText" type="textarea" :rows="5" placeholder="输入聊天内容" />
          <div class="actions">
            <el-button type="primary" :loading="chatLoading" :disabled="!selectedModel" @click="sendChat">发送聊天</el-button>
            <el-button @click="clearMemory">清空记忆</el-button>
            <span class="hint">已记忆 {{ chatHistory.length }} 条上下文</span>
          </div>
          <div v-if="chatHistory.length" class="memory-panel">
            <div v-for="(item, index) in chatHistory" :key="index" class="memory-item">
              <b>{{ item.role === 'user' ? '我' : '模型' }}：</b>{{ item.content }}
            </div>
          </div>
          <ResultPanel :result="chatResult" />
        </el-card>
      </el-col>

      <el-col :xs="24" :lg="12">
        <el-card class="test-card">
          <template #header>
            <div class="card-header">
              <span>图片生成</span>
              <el-tag type="warning">图片次数/图片价格计费</el-tag>
            </div>
          </template>
          <el-input v-model="imagePrompt" type="textarea" :rows="5" placeholder="输入图片提示词" />
          <div class="image-options">
            <el-input-number v-model="imageCount" :min="1" :max="4" label="数量" />
            <el-select v-model="imageSize" style="width:150px">
              <el-option label="1024x1024" value="1024x1024" />
              <el-option label="1024x1792" value="1024x1792" />
              <el-option label="1792x1024" value="1792x1024" />
            </el-select>
          </div>
          <div class="actions">
            <el-button type="primary" :loading="imageLoading" :disabled="!selectedModel" @click="sendImage">生成图片</el-button>
            <el-button @click="loadImageTasks">刷新任务</el-button>
          </div>
          <ResultPanel :result="imageResult" />
          <div class="task-list">
            <div v-for="task in imageTasks" :key="task.id" class="task-item">
              <div class="task-head">
                <b>#{{ task.id }} {{ task.model_name }}</b>
                <div class="task-actions">
                  <el-tag :type="task.status === 'succeeded' ? 'success' : task.status === 'failed' ? 'danger' : 'warning'">{{ taskStatusText(task.status) }}</el-tag>
                  <el-popconfirm title="确认删除这条图片记录?" @confirm="deleteImageTask(task.id)">
                    <template #reference><el-button size="small" type="danger">删除</el-button></template>
                  </el-popconfirm>
                </div>
              </div>
              <div class="task-prompt">{{ task.prompt }}</div>
              <el-progress :percentage="task.progress || 0" :status="task.status === 'failed' ? 'exception' : task.status === 'succeeded' ? 'success' : undefined" />
              <div v-if="task.error_msg" class="task-error">{{ task.error_msg }}</div>
              <div v-if="parseList(task.images).length" class="image-list">
                <img v-for="img in parseList(task.images)" :key="img" :src="img" class="result-image" />
              </div>
              <div class="usage">{{ formatTime(task.created_at) }} | 费用：{{ money(task.cost) }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { computed, defineComponent, h, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { zzCreateImageTask, zzCustomModels, zzDeleteImageTask, zzImageTaskDetail, zzImageTasks, zzOfficialModels } from '../../api'
import { formatDateTime, formatMoney } from '../../utils/format'

const ResultPanel = defineComponent({
  props: { result: Object },
  setup(props) {
    return () => {
      const result = props.result
      if (!result) return h('div', { class: 'empty-result' }, '等待测试结果')
      const data = result.data || {}
      const ok = result.ok && data.success !== false
      return h('div', { class: ['result-panel', ok ? 'success' : 'failed'] }, [
        h('div', { class: 'result-title' }, ok ? '返回成功' : '返回失败'),
        h('div', { class: 'result-message' }, data.message || result.message || '无返回消息'),
        data.images?.length ? h('div', { class: 'image-list' }, data.images.map((img) => h('img', { src: img, class: 'result-image' }))) : null,
        data.videos?.length ? h('div', { class: 'image-list' }, data.videos.map((video) => h('video', { src: video, controls: true, class: 'result-video' }))) : null,
        h('div', { class: 'usage' }, `类型：${data.output_type || '-'} | 流式：${data.stream ? '是' : '否'} | 输入：${data.input_tokens || 0} | 输出：${data.output_tokens || 0} | 缓存：${data.cache_tokens || 0} | 图片：${data.image_count || 0} | 费用：${formatMoney(data.cost)}`),
        data.raw_response ? h('details', { class: 'raw-response' }, [h('summary', null, '查看原始响应'), h('pre', null, data.raw_response)]) : null
      ])
    }
  }
})

const route = useRoute()
const loading = ref(false)
const source = ref(route.query.source === 'custom' ? 'custom' : 'official')
const selectedModelID = ref(Number(route.query.model_id) || null)
const officialModels = ref([])
const customModels = ref([])
const chatText = ref('你好，请简单介绍一下你自己')
const imagePrompt = ref('一只坐在窗边的橘猫，电影感光影')
const imageCount = ref(1)
const imageSize = ref('1024x1024')
const chatLoading = ref(false)
const imageLoading = ref(false)
const chatResult = ref(null)
const imageResult = ref(null)
const chatHistory = ref([])
const imageTasks = ref([])
let imageTaskTimer = null

const currentModels = computed(() => source.value === 'official' ? officialModels.value : customModels.value)
const selectedModel = computed(() => currentModels.value.find((item) => item.id === selectedModelID.value))

const memoryKey = computed(() => `model_test_memory_${source.value}_${selectedModelID.value || 0}`)

onMounted(async () => {
  await loadModels()
  loadMemory()
  loadImageTasks()
  imageTaskTimer = setInterval(refreshRunningImageTasks, 3000)
})

onUnmounted(() => {
  if (imageTaskTimer) clearInterval(imageTaskTimer)
})

watch(source, () => {
  selectedModelID.value = currentModels.value[0]?.id || null
  chatResult.value = null
  imageResult.value = null
  loadMemory()
})

watch(selectedModelID, loadMemory)

async function loadModels() {
  loading.value = true
  try {
    const [official, custom] = await Promise.allSettled([zzOfficialModels(), zzCustomModels()])
    officialModels.value = official.status === 'fulfilled' ? (official.value.data || []) : []
    customModels.value = custom.status === 'fulfilled' ? (custom.value.data || []) : []
    if (!selectedModelID.value) selectedModelID.value = currentModels.value[0]?.id || null
  } finally {
    loading.value = false
  }
}

async function sendChat() {
  if (!selectedModel.value) return ElMessage.warning('请选择模型')
  if (!chatText.value.trim()) return ElMessage.warning('请输入聊天内容')
  chatLoading.value = true
  chatResult.value = null
  try {
    const question = chatText.value.trim()
    const result = await streamSelectedModel({ mode: 'chat', message: buildMemoryPrompt(question), max_tokens: 512 })
    const answer = result?.data?.message || result?.message || ''
    if (result?.ok && answer) appendMemory(question, answer)
  } catch (e) {
    chatResult.value = { ok: false, message: e.response?.data?.msg || e.message || '请求失败', data: {} }
  } finally {
    chatLoading.value = false
  }
}

async function sendImage() {
  if (!selectedModel.value) return ElMessage.warning('请选择模型')
  if (!imagePrompt.value.trim()) return ElMessage.warning('请输入图片提示词')
  imageLoading.value = true
  imageResult.value = null
  try {
    const res = await zzCreateImageTask({ source: source.value, model_id: selectedModelID.value, prompt: imagePrompt.value, n: imageCount.value, size: imageSize.value })
    if (res.code !== 200) {
      imageResult.value = { ok: false, message: res.msg || '创建任务失败', data: {} }
      return
    }
    imageResult.value = { ok: true, message: '图片任务已创建，可刷新或稍后回来查看进度', data: { success: true, message: '图片任务已创建', output_type: 'image' } }
    await loadImageTasks()
  } catch (e) {
    imageResult.value = { ok: false, message: e.response?.data?.msg || e.message || '请求失败', data: {} }
  } finally {
    imageLoading.value = false
  }
}

async function streamSelectedModel(payload) {
  const token = localStorage.getItem('token')
  const url = source.value === 'official' ? `/api/zz/official-models/${selectedModelID.value}/test` : `/api/zz/custom-models/${selectedModelID.value}/test`
  chatResult.value = { ok: true, message: '流式输出中...', data: { success: true, message: '', stream: true } }
  const resp = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'Accept': 'text/event-stream', 'Authorization': `Bearer ${token}` },
    body: JSON.stringify(payload)
  })
  const contentType = resp.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const data = await resp.json()
    const result = { ok: data.code === 200 && data.data?.success !== false, message: data.msg || '请求失败', data: data.data || { success: false, message: data.msg || '请求失败' } }
    chatResult.value = result
    return result
  }
  if (!resp.ok || !resp.body) throw new Error(`HTTP ${resp.status}`)
  const reader = resp.body.getReader()
  const decoder = new TextDecoder('utf-8')
  let buffer = ''
  let text = ''
  while (true) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const parts = buffer.split('\n\n')
    buffer = parts.pop() || ''
    for (const part of parts) {
      const evt = parseSSEPart(part)
      if (!evt.data) continue
      if (evt.event === 'ai_cloud_done') {
        const data = safeJSON(evt.data)
        const result = { ok: data?.success !== false, message: '测试完成', data: { ...data, message: text || data?.message || '' } }
        chatResult.value = result
        return result
      }
      if (evt.event === 'error' || evt.event === 'billing_error') {
        const result = { ok: false, message: evt.data, data: { success: false, message: evt.data, stream: true } }
        chatResult.value = result
        return result
      }
      if (evt.data === '[DONE]') continue
      const chunk = safeJSON(evt.data)
      const delta = chunk?.choices?.[0]?.delta?.content || chunk?.choices?.[0]?.message?.content || ''
      if (delta) {
        text += delta
        chatResult.value = { ok: true, message: '流式输出中...', data: { success: true, message: text, stream: true } }
      }
    }
  }
  return chatResult.value
}

function buildMemoryPrompt(question) {
  if (!chatHistory.value.length) return question
  const context = chatHistory.value.slice(-10).map(item => `${item.role === 'user' ? '用户' : '助手'}：${item.content}`).join('\n')
  return `以下是历史对话，请结合上下文回答。\n${context}\n用户：${question}`
}

function appendMemory(question, answer) {
  chatHistory.value.push({ role: 'user', content: question }, { role: 'assistant', content: answer })
  if (chatHistory.value.length > 20) chatHistory.value = chatHistory.value.slice(-20)
  localStorage.setItem(memoryKey.value, JSON.stringify(chatHistory.value))
}

function loadMemory() {
  chatHistory.value = safeJSON(localStorage.getItem(memoryKey.value)) || []
}

function clearMemory() {
  chatHistory.value = []
  localStorage.removeItem(memoryKey.value)
}

async function loadImageTasks() {
  const res = await zzImageTasks()
  imageTasks.value = res.data || []
}

async function refreshRunningImageTasks() {
  const running = imageTasks.value.filter(task => task.status === 'queued' || task.status === 'running')
  if (!running.length) return
  const results = await Promise.allSettled(running.map(task => zzImageTaskDetail(task.id)))
  results.forEach((result) => {
    if (result.status !== 'fulfilled' || result.value.code !== 200) return
    const updated = result.value.data
    const index = imageTasks.value.findIndex(task => task.id === updated.id)
    if (index >= 0) imageTasks.value[index] = updated
  })
}

async function deleteImageTask(id) {
  await zzDeleteImageTask(id)
  ElMessage.success('已删除')
  await loadImageTasks()
}

function parseList(value) {
  if (!value) return []
  if (Array.isArray(value)) return value
  return safeJSON(value) || []
}

function taskStatusText(status) {
  return { queued: '排队中', running: '生成中', succeeded: '已完成', failed: '失败' }[status] || status
}

function formatTime(value) {
  return formatDateTime(value)
}
function money(value) { return formatMoney(value) }

function parseSSEPart(part) {
  const evt = { event: '', data: '' }
  part.split('\n').forEach(line => {
    if (line.startsWith('event:')) evt.event = line.slice(6).trim()
    if (line.startsWith('data:')) evt.data += (evt.data ? '\n' : '') + line.slice(5).trim()
  })
  return evt
}

function safeJSON(text) {
  try { return JSON.parse(text) } catch { return null }
}

</script>

<style>
.model-test-page { max-width: 1280px; margin: 0 auto; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header h3 { margin: 0 0 6px; }
.page-header p { margin: 0; color: #606266; }
.selector-card { margin-bottom: 18px; }
.test-card { margin-bottom: 18px; min-height: 560px; }
.card-header { display: flex; align-items: center; justify-content: space-between; }
.actions { display: flex; align-items: center; gap: 12px; margin: 14px 0; }
.hint { color: #e6a23c; font-size: 13px; }
.image-options { display: flex; gap: 12px; margin-top: 12px; }
.empty-result { color: #909399; background: #f5f7fa; padding: 18px; border-radius: 8px; }
.result-panel { border-radius: 8px; padding: 14px; border: 1px solid #dcdfe6; background: #fff; }
.result-panel.success { border-color: #67c23a; }
.result-panel.failed { border-color: #f56c6c; }
.result-title { font-weight: 700; margin-bottom: 8px; }
.result-message { white-space: pre-wrap; line-height: 1.7; }
.image-list { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 12px; }
.result-image { width: 180px; height: 180px; object-fit: cover; border-radius: 8px; border: 1px solid #dcdfe6; }
.result-video { max-width: 320px; border-radius: 8px; border: 1px solid #dcdfe6; }
.usage { color: #606266; font-size: 12px; margin-top: 12px; }
.raw-response { margin-top: 12px; }
.raw-response pre { white-space: pre-wrap; max-height: 220px; overflow: auto; background: #1f2937; color: #e5e7eb; padding: 12px; border-radius: 6px; }
.memory-panel { margin: 12px 0; max-height: 180px; overflow: auto; background: #f8fafc; border: 1px solid #e5e7eb; border-radius: 8px; padding: 10px; }
.memory-item { font-size: 13px; line-height: 1.6; margin-bottom: 6px; color: #374151; }
.task-list { display: flex; flex-direction: column; gap: 12px; margin-top: 14px; }
.task-item { border: 1px solid #e5e7eb; border-radius: 8px; padding: 12px; background: #fff; }
.task-head { display: flex; justify-content: space-between; gap: 10px; align-items: center; margin-bottom: 8px; }
.task-actions { display: flex; align-items: center; gap: 8px; }
.task-prompt { color: #606266; font-size: 13px; margin-bottom: 8px; white-space: pre-wrap; }
.task-error { color: #f56c6c; margin-top: 8px; font-size: 13px; }
</style>
