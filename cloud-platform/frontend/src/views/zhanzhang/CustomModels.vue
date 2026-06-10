<template>
  <div>
    <div class="page-header"><h3>自定义模型管理</h3></div>

    <el-card v-if="showWarn" style="margin-bottom:16px;background:#fdf6ec;border-color:#e6a23c">
      <el-icon :size="18" color="#e6a23c"><WarningFilled /></el-icon>
      <span style="margin-left:8px;color:#e6a23c">
        月租{{ monthlyFee }}元/月，{{ monthlyFeeActive ? '将于 ' + feeExpText + ' 到期，到期后无法使用自定义模型' : expiredNotice }}。
      </span>
      <el-button size="small" type="warning" @click="$router.push('/zz/recharge')" style="margin-left:16px">立即续费</el-button>
    </el-card>

    <div style="margin-bottom:10px;display:flex;justify-content:space-between;align-items:center">
      <h4 style="margin:0">渠道商列表</h4>
      <el-button type="primary" size="small" @click="showAddChannel" :disabled="!monthlyFeeActive">+ 添加渠道商</el-button>
    </div>
    <el-table :data="zzChannelList" border stripe v-loading="channelLoading" style="margin-bottom:20px">
      <el-table-column prop="id" label="ID" width="55" />
      <el-table-column label="类型" width="60">
        <template #default="{row}"><el-tag :type="row.is_own?'warning':'success'" size="small">{{ row.is_own?'自建':'系统' }}</el-tag></template>
      </el-table-column>
      <el-table-column prop="name" label="渠道名称" width="150" />
      <el-table-column prop="api_url" label="API地址" min-width="200" show-overflow-tooltip />
      <el-table-column prop="model_count" label="已添加模型" width="90" />
      <el-table-column prop="total_calls" label="调用" width="70" />
      <el-table-column label="成功率" width="80">
        <template #default="{row}">{{ ((row.success_rate || 0) * 100).toFixed(1) }}%</template>
      </el-table-column>
      <el-table-column label="连接状态" width="80">
        <template #default="{row}"><el-tag :type="row.connect_status===1?'success':'danger'" size="small">{{ row.connect_status===1?'正常':'异常' }}</el-tag></template>
      </el-table-column>
      <el-table-column label="操作" width="180">
        <template #default="{row}">
          <el-button size="small" type="primary" @click="pullAndAdd(row)" :disabled="!monthlyFeeActive">拉取并添加</el-button>
          <el-popconfirm v-if="row.is_own" title="确认删除此渠道?" @confirm="deleteChannel(row.id)">
            <template #reference><el-button size="small" type="danger">删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <div v-if="!zzChannelList.length" style="text-align:center;color:#909399;padding:20px">
      暂无渠道商，点击上方"添加渠道商"添加OpenAI兼容格式的API
    </div>

    <h4 style="margin-bottom:10px">我的模型</h4>
    <el-table :data="list" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="55" />
      <el-table-column prop="name" label="模型名称" width="130" />
      <el-table-column prop="model_name" label="接口模型名" width="130" />
      <el-table-column label="渠道" min-width="150" show-overflow-tooltip>
        <template #default="{ row }">{{ channelName(row.channel_id) }}</template>
      </el-table-column>
      <el-table-column label="分类" width="90">
        <template #default="{ row }">{{ row.category?.name || '-' }}</template>
      </el-table-column>
      <el-table-column label="实际功能" width="90">
        <template #default="{ row }">{{ functionText(row.function) }}</template>
      </el-table-column>
      <el-table-column label="能力" min-width="130">
        <template #default="{ row }">{{ abilityText(row) }}</template>
      </el-table-column>
      <el-table-column label="上传图片" width="120">
        <template #default="{ row }">
          <span v-if="row.function === 'chat'" class="muted">-</span>
          <span v-else>{{ row.support_reference ? `支持，最多${row.max_reference_images || 1}张` : '不支持' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="支持尺寸" min-width="140">
        <template #default="{ row }"><span v-if="row.function === 'chat'" class="muted">-</span><span v-else>{{ row.supported_sizes || '-' }}</span></template>
      </el-table-column>
      <el-table-column label="支持时长" min-width="120">
        <template #default="{ row }"><span v-if="row.function === 'video'">{{ row.supported_durations || '不支持设置' }}</span><span v-else class="muted">-</span></template>
      </el-table-column>
      <el-table-column prop="total_calls" label="调用次数" width="80" />
      <el-table-column label="连通" width="80">
        <template #default="{ row }">
          <el-tooltip :content="connectTip(row)" placement="top">
            <el-tag :type="connectTagType(row)" size="small">{{ connectText(row) }}</el-tag>
          </el-tooltip>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="65">
        <template #default="{ row }"><el-tag :type="row.status===1?'success':'info'" size="small">{{ row.status===1?'启用':'停用' }}</el-tag></template>
      </el-table-column>
      <el-table-column label="操作" width="250" fixed="right">
        <template #default="{ row }">
          <el-button size="small" :type="row.status===1?'warning':'primary'" @click="toggleModel(row)">{{ row.status===1?'停用':'启用' }}</el-button>
          <el-button size="small" @click="showEdit(row)">编辑</el-button>
          <el-popconfirm title="确认删除?" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger">删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog title="添加渠道商" v-model="channelDialog" width="520px">
      <el-form ref="channelFormRef" :model="channelForm" :rules="channelRules" label-width="100px">
        <el-form-item label="渠道名称" prop="name"><el-input v-model="channelForm.name" placeholder="如：我的代理" /></el-form-item>
        <el-form-item label="API地址" prop="api_url"><el-input v-model="channelForm.api_url" placeholder="https://api.openai.com/v1" /></el-form-item>
        <el-form-item label="API Key" prop="api_key"><el-input v-model="channelForm.api_key" type="password" show-password /></el-form-item>
      </el-form>
      <template #footer><el-button @click="channelDialog=false">取消</el-button><el-button type="primary" @click="handleAddChannel" :loading="channelSaving">保存</el-button></template>
    </el-dialog>

    <el-dialog :title="isEdit?'编辑模型':'添加模型'" v-model="dialogVisible" width="650px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <template v-if="!isEdit">
          <el-form-item label="选择渠道">
            <el-select v-model="selectedChannel" placeholder="选择渠道" style="width:100%" @change="onChannelChange">
              <el-option v-for="ch in zzChannelList" :key="ch.id" :label="`${ch.name} (${ch.api_url})`" :value="ch.id" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="pulling">
            <span style="color:#909399">正在从渠道拉取模型...</span>
          </el-form-item>
          <el-form-item v-if="pulledModelList.length > 0" label="选择模型">
            <el-select v-model="selectedPullModel" filterable placeholder="请选择模型" style="width:100%" @change="fillSelectedModel">
              <el-option v-for="m in pulledModelList" :key="m.id" :label="m.id" :value="m.id" />
            </el-select>
          </el-form-item>
        </template>

        <el-form-item label="显示名称" prop="name"><el-input v-model="form.name" placeholder="站长端展示的模型名称，可自定义" /></el-form-item>
        <el-form-item label="接口模型名" prop="model_name"><el-input v-model="form.model_name" placeholder="从渠道拉取后自动填充" :disabled="!isEdit" /></el-form-item>
        <el-form-item label="归属分类" prop="category_id">
          <el-select v-model="form.category_id" style="width:100%">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id">
              <span>{{ c.name }}</span>
              <span style="float:right;color:#909399;font-size:12px">{{ {chat:'对话',image:'图片',video:'视频'}[c.code] || '' }}</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="实际功能" prop="function">
          <el-select v-model="form.function" style="width:100%">
            <el-option label="聊天文本" value="chat" />
            <el-option label="图片生成" value="image" />
            <el-option label="视频生成" value="video" />
          </el-select>
        </el-form-item>
        <template v-if="form.function === 'image' || form.function === 'video'">
          <el-form-item label="支持能力">
            <el-checkbox-group v-model="capabilityList">
              <template v-if="form.function === 'image'">
                <el-checkbox label="image">文生图</el-checkbox>
                <el-checkbox label="image_edit">图生图/改图</el-checkbox>
              </template>
              <template v-else>
                <el-checkbox label="video">文生视频</el-checkbox>
                <el-checkbox label="image_to_video">图生视频</el-checkbox>
              </template>
            </el-checkbox-group>
          </el-form-item>
          <el-form-item label="参考图上传"><el-switch v-model="form.support_reference" /></el-form-item>
          <el-form-item v-if="form.support_reference" label="参考图数量"><el-input-number v-model="form.max_reference_images" :min="1" :max="20" /><span style="margin-left:8px;color:#909399">张</span></el-form-item>
          <el-form-item label="支持尺寸"><el-input v-model="form.supported_sizes" placeholder="多个用英文逗号分隔" /></el-form-item>
          <el-form-item v-if="form.function === 'video'" label="支持时长"><el-input v-model="form.supported_durations" placeholder="不支持设置时长则留空，如：10s,15s" /></el-form-item>
        </template>
        <el-form-item label="最大Token"><el-input-number v-model="form.max_tokens" :min="1" /></el-form-item>
        <el-form-item label="参数JSON"><el-input v-model="form.params" type="textarea" rows="3" /></el-form-item>
        <el-form-item label="启用"><el-switch v-model="form.status" :active-value="1" :inactive-value="0" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible=false">取消</el-button><el-button type="primary" @click="handleSave" :loading="saving">保存</el-button></template>
    </el-dialog>

  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { WarningFilled } from '@element-plus/icons-vue'
import { zzCustomModels, zzCreateCustomModel, zzUpdateCustomModel, zzDeleteCustomModel, zzCategories, zzChannels, zzPullModels, zzCreateChannel, zzDeleteChannel, zzMonthlyFeeStatus, fetchZZConfig } from '../../api'

const loading = ref(false)
const saving = ref(false)
const list = ref([])
const monthlyFeeActive = ref(false)
const monthlyFee = ref(99)
const warnDays = ref(3)
const feeExpText = ref('')
const expiredNotice = ref('已过期，请续费后使用自定义模型功能')

const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const formRef = ref(null)
const form = ref(emptyForm())
const capabilityList = computed({
  get: () => String(form.value.capabilities || '').split(',').map(s => s.trim()).filter(Boolean),
  set: (value) => { form.value.capabilities = (value || []).join(',') }
})
const rules = { name: [{ required: true }], model_name: [{ required: true }], category_id: [{ required: true }] }
const categories = ref([])

const channelLoading = ref(false)
const zzChannelList = ref([])
const selectedChannel = ref(null)
const pulledModelList = ref([])
const selectedPullModel = ref('')
const pulling = ref(false)

const channelDialog = ref(false)
const channelFormRef = ref(null)
const channelForm = ref({ name: '', api_url: '', api_key: '' })
const channelRules = { name: [{ required: true }], api_url: [{ required: true }], api_key: [{ required: true }] }
const channelSaving = ref(false)

const showWarn = computed(() => {
  if (!monthlyFeeActive.value) return true
  const cfg = window._zzConfigCache
  if (!cfg?.monthly_fee_exp) return false
  const exp = new Date(cfg.monthly_fee_exp)
  const now = new Date()
  const diffDays = Math.ceil((exp - now) / (1000 * 60 * 60 * 24))
  return diffDays <= warnDays.value
})

onMounted(async () => {
  const [models, cats, fee, chs, cfg] = await Promise.all([
    zzCustomModels(), zzCategories(), zzMonthlyFeeStatus(), zzChannels(), fetchZZConfig()
  ])
  list.value = models.data || []
  categories.value = cats.data || []
  monthlyFeeActive.value = fee.data?.monthly_fee_paid || false
  expiredNotice.value = fee.data?.notice || cfg.data?.custom_model_expired_notice || expiredNotice.value
  zzChannelList.value = chs.data || []
  monthlyFee.value = parseInt(cfg.data?.monthly_fee || '99')
  warnDays.value = parseInt(cfg.data?.monthly_fee_warn_days || '3')
  window._zzConfigCache = cfg.data || {}
  if (cfg.data?.monthly_fee_exp) {
    const d = new Date(cfg.data.monthly_fee_exp)
    feeExpText.value = `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')}`
  }
})

const showAddChannel = () => {
  channelForm.value = { name: '', api_url: '', api_key: '' }
  channelDialog.value = true
}

const handleAddChannel = async () => {
  const valid = await channelFormRef.value.validate().catch(() => false)
  if (!valid) return
  channelSaving.value = true
  try {
    await zzCreateChannel(channelForm.value)
    ElMessage.success('添加成功，正在后台检测连通性')
    channelDialog.value = false
    const res = await zzChannels(); zzChannelList.value = res.data || []
  } catch (e) {
    if (e.response?.status === 404) {
      ElMessage.error('后端未部署最新版本：缺少 /api/zz/channels 接口，请重新编译并重启服务')
    } else {
      ElMessage.error(e.response?.data?.msg || e.message || '添加失败')
    }
  }
  channelSaving.value = false
}

const deleteChannel = async (id) => {
  await zzDeleteChannel(id)
  ElMessage.success('已删除')
  const res = await zzChannels(); zzChannelList.value = res.data || []
}

const showEdit = (row) => { isEdit.value = true; editId.value = row.id; form.value = { name: row.name, model_name: row.model_name, category_id: row.category_id, function: row.function || 'chat', channel_id: row.channel_id, params: row.params || '', max_tokens: row.max_tokens || 4096, status: row.status, capabilities: row.capabilities || defaultCapabilities(row.function), support_reference: !!row.support_reference, max_reference_images: row.max_reference_images || 1, supported_sizes: row.supported_sizes || '', supported_durations: row.supported_durations || '' }; dialogVisible.value = true }

const pullAndAdd = async (ch) => {
  if (!monthlyFeeActive.value) { ElMessage.warning('月租已过期，无法添加自定义模型'); return }
  isEdit.value = false; editId.value = null
  form.value = { ...emptyForm(), category_id: categories.value[0]?.id || null, channel_id: ch.id }
  selectedChannel.value = ch.id
  pulledModelList.value = []; selectedPullModel.value = ''
  dialogVisible.value = true
  await onChannelChange(ch.id)
}

const pullModelsFromChannel = async () => {
  if (!selectedChannel.value) { ElMessage.warning('请选择渠道'); return }
  pulling.value = true
  try {
    const res = await zzPullModels(selectedChannel.value)
    pulledModelList.value = res.data || []
    if (pulledModelList.value.length === 1) {
      selectedPullModel.value = pulledModelList.value[0].id
      fillSelectedModel(selectedPullModel.value)
    }
    ElMessage.success(`拉取到 ${pulledModelList.value.length} 个模型`)
  } catch (e) {
    pulledModelList.value = []
    ElMessage.error(e.response?.data?.msg || '拉取模型失败')
  }
  pulling.value = false
}

const onChannelChange = async (channelID) => {
  form.value.channel_id = channelID
  form.value.model_name = ''
  form.value.name = ''
  selectedPullModel.value = ''
  pulledModelList.value = []
  await pullModelsFromChannel()
}

const fillSelectedModel = (modelName) => {
  form.value.model_name = modelName
  if (!form.value.name) form.value.name = modelName
  form.value.channel_id = selectedChannel.value
  const caps = inferCapabilities(modelName)
  const preferred = caps.includes('image_generation') ? 'image' : caps.includes('video_generation') ? 'video' : 'chat'
  const cat = categories.value.find(c => c.code === preferred)
  if (cat) form.value.category_id = cat.id
  form.value.function = preferred
  form.value.capabilities = defaultCapabilities(preferred)
}

const channelName = (id) => zzChannelList.value.find(c => c.id === id)?.name || '-'

const handleSave = async () => {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  saving.value = true
  try {
    if (isEdit.value) {
      const data = { ...form.value }
      await zzUpdateCustomModel(editId.value, data)
      ElMessage.success('保存成功')
    } else {
      if (!form.value.channel_id || !form.value.model_name) {
        ElMessage.warning('请先选择渠道并拉取模型')
        saving.value = false
        return
      }
      await zzCreateCustomModel({ ...form.value })
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    const res = await zzCustomModels(); list.value = res.data || []
  } catch (e) { ElMessage.error(e.response?.data?.msg || '操作失败') }
  saving.value = false
}

const handleDelete = async (id) => { await zzDeleteCustomModel(id); ElMessage.success('删除成功'); const res = await zzCustomModels(); list.value = res.data || [] }

const toggleModel = async (row) => {
  await zzUpdateCustomModel(row.id, { status: row.status === 1 ? 0 : 1 })
  ElMessage.success(row.status === 1 ? '已停用' : '已启用')
  const res = await zzCustomModels(); list.value = res.data || []
}

const refreshModels = async () => {
  const res = await zzCustomModels(); list.value = res.data || []
}

const connectText = (row) => row.connect_status === 1 ? '正常' : row.connect_status === 2 ? '失败' : '未测试'
const connectTagType = (row) => row.connect_status === 1 ? 'success' : row.connect_status === 2 ? 'danger' : 'info'
const connectTip = (row) => row.connect_msg || (row.connect_status === 1 ? '连接正常' : row.connect_status === 2 ? '连接失败' : '尚未测试')
const functionText = (fn) => ({ chat: '聊天', image: '图片', video: '视频' }[fn || 'chat'] || '聊天')
const abilityText = (row) => {
  const names = { chat: '聊天', image: '文生图', image_edit: '图生图/改图', video: '文生视频', image_to_video: '图生视频' }
  const caps = String(row.capabilities || defaultCapabilities(row.function)).split(',').map(s => s.trim()).filter(Boolean)
  return caps.map(v => names[v] || v).join('、') || '-'
}
const inferCapabilities = (name) => {
  const lower = (name || '').toLowerCase()
  const caps = ['chat']
  if (lower.includes('image') || lower.includes('dall') || lower.includes('flux') || lower.includes('stable') || lower.includes('mj')) caps.push('image_generation')
  if (lower.includes('vision') || lower.includes('vl') || lower.includes('4o')) caps.push('vision')
  if (lower.includes('video') || lower.includes('kling') || lower.includes('veo')) caps.push('video_generation')
  return [...new Set(caps)]
}
function emptyForm() { return { name: '', model_name: '', category_id: null, function: 'chat', channel_id: null, params: '', max_tokens: 4096, status: 1, capabilities: 'chat', support_reference: false, max_reference_images: 0, supported_sizes: '', supported_durations: '' } }
function defaultCapabilities(fn) { return fn === 'image' ? 'image' : fn === 'video' ? 'video' : 'chat' }
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.muted { color: #909399; }
</style>
