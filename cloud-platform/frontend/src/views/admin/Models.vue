<template>
  <div>
    <div class="page-header">
      <h3>模型管理</h3>
      <div>
        <el-select v-model="filterCategory" placeholder="分类筛选" clearable style="width:140px;margin-right:10px" @change="fetchData">
          <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </el-select>
        <el-button type="primary" @click="showAdd">添加模型</el-button>
        <el-button type="warning" :disabled="!selectedRows.length" @click="handleBatchTest">批量测试</el-button>
        <el-button type="danger" :disabled="!selectedRows.length" @click="handleBatchDelete">批量删除</el-button>
        <el-button @click="showCategoryDialog">管理分类</el-button>
      </div>
    </div>

    <el-table :data="list" border stripe v-loading="loading" @selection-change="selectedRows=$event">
      <el-table-column type="selection" width="45" />
      <el-table-column prop="id" label="ID" width="55" />
      <el-table-column prop="group_name" label="分组" width="100" />
      <el-table-column prop="name" label="模型名称" min-width="130" show-overflow-tooltip />
      <el-table-column prop="model_name" label="接口模型名" min-width="130" show-overflow-tooltip />
      <el-table-column label="分类" width="100">
        <template #default="{ row }">{{ row.category?.name || '-' }}</template>
      </el-table-column>
      <el-table-column label="实际功能" width="90">
        <template #default="{ row }">{{ functionText(row.function) }}</template>
      </el-table-column>
      <el-table-column label="渠道" width="100">
        <template #default="{ row }">{{ row.channel?.name || '-' }}</template>
      </el-table-column>
      <el-table-column label="定价" width="230">
        <template #default="{ row }">
          <div style="font-size:12px;line-height:1.5">
            入{{ row.input_price }}/出{{ row.output_price }}/缓{{ row.cache_price }} 元/1M<br>
            图{{ row.image_price }} 元/张，视频{{ row.video_price }} 元/条
          </div>
        </template>
      </el-table-column>
      <el-table-column label="连通" width="65">
        <template #default="{ row }">
          <el-tooltip :content="connectTip(row)" placement="top">
            <el-tag :type="connectTagType(row)" size="small">{{ connectText(row) }}</el-tag>
          </el-tooltip>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="65">
        <template #default="{ row }">
          <el-tag :type="row.status===1?'success':'info'" size="small">{{ row.status===1?'上架':'下架' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="300" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="success" @click="testModelRow(row)">测试</el-button>
          <el-button size="small" @click="showEdit(row)">编辑</el-button>
          <el-button size="small" :type="row.status===1?'warning':'primary'" @click="toggleStatus(row)">{{ row.status===1?'下架':'上架' }}</el-button>
          <el-popconfirm title="确认删除?" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger">删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination v-model:current-page="page" :total="total" :page-size="pageSize" layout="total,prev,pager,next" @current-change="fetchData" style="margin-top:20px;justify-content:flex-end" />

    <el-dialog :title="isEdit?'编辑模型':'添加模型'" v-model="dialogVisible" width="650px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
        <el-form-item label="归属分类" prop="category_id">
          <el-select v-model="form.category_id" style="width:100%" @change="onCategoryChange">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="实际功能" prop="function">
          <el-select v-model="form.function" style="width:100%">
            <el-option label="聊天文本" value="chat" />
            <el-option label="图片生成" value="image" />
            <el-option label="视频生成" value="video" />
          </el-select>
        </el-form-item>
        <el-form-item label="模型分组名" prop="group_name"><el-input v-model="form.group_name" placeholder="如：GPT系列、Claude系列" /></el-form-item>
        <el-form-item label="关联渠道"><el-select v-model="form.channel_id" style="width:100%" clearable placeholder="可选"><el-option v-for="ch in channels" :key="ch.id" :label="ch.name" :value="ch.id" /></el-select></el-form-item>
        <el-form-item label="模型显示名" prop="name"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="接口模型名" prop="model_name"><el-input v-model="form.model_name" placeholder="gpt-4" /></el-form-item>
        <el-form-item label="简介"><el-input v-model="form.description" type="textarea" /></el-form-item>
        <el-form-item label="最大Token"><el-input-number v-model="form.max_tokens" :min="1" /></el-form-item>
        <template v-if="form.function === 'image' || form.function === 'video'">
          <el-divider>模型能力</el-divider>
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

        <el-divider>模型定价</el-divider>
        <el-alert type="info" show-icon :closable="false" title="实际扣费按模型真实返回数据决定：返回Token扣Token价格，返回图片扣图片价格，返回视频扣视频价格。" style="margin-bottom:12px" />
        <el-form-item label="输入价格"><el-input-number v-model="form.input_price" :min="0" :precision="4" :step="0.001" /><span style="margin-left:8px;color:#909399">元/百万Token</span></el-form-item>
        <el-form-item label="输出价格"><el-input-number v-model="form.output_price" :min="0" :precision="4" :step="0.001" /><span style="margin-left:8px;color:#909399">元/百万Token</span></el-form-item>
        <el-form-item label="缓存价格"><el-input-number v-model="form.cache_price" :min="0" :precision="4" :step="0.001" /><span style="margin-left:8px;color:#909399">元/百万Token</span></el-form-item>
        <el-form-item label="图片价格"><el-input-number v-model="form.image_price" :min="0" :precision="4" :step="0.01" /><span style="margin-left:8px;color:#909399">元/张</span></el-form-item>
        <el-form-item label="视频价格"><el-input-number v-model="form.video_price" :min="0" :precision="4" :step="0.01" /><span style="margin-left:8px;color:#909399">元/条</span></el-form-item>

        <el-form-item label="上架"><el-switch v-model="form.status" :active-value="1" :inactive-value="0" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible=false">取消</el-button><el-button type="primary" @click="handleSave" :loading="saving">保存</el-button></template>
    </el-dialog>

    <el-dialog title="分类管理" v-model="catDialog" width="500px">
      <el-table :data="categories" border>
        <el-table-column prop="id" label="ID" width="55" />
        <el-table-column prop="name" label="名称"><template #default="{ row }"><el-input v-model="row.name" size="small" /></template></el-table-column>
        <el-table-column prop="code" label="编码" width="100"><template #default="{ row }"><el-input v-model="row.code" size="small" /></template></el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button size="small" @click="saveCat(row)">保存</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="margin-top:10px;display:flex;gap:10px">
        <el-input v-model="newCat.name" placeholder="分类名称" size="small" style="width:140px" />
        <el-input v-model="newCat.code" placeholder="编码(chat/image/video)" size="small" style="width:140px" />
        <el-button size="small" type="primary" @click="addCat">添加分类</el-button>
      </div>
    </el-dialog>

    <el-dialog title="测试结果" v-model="testDialog" width="600px">
      <el-result :icon="testResult.success?'success':'error'" :title="testResult.success?'测试通过':'测试失败'">
        <template #extra>
          <div style="text-align:left;white-space:pre-wrap;background:#f5f7fa;padding:12px;border-radius:4px;font-size:13px;max-height:300px;overflow:auto">{{ testResult.message }}</div>
        </template>
      </el-result>
      <template #footer><el-button @click="testDialog=false">关闭</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getModels, createModel, updateModel, deleteModel, batchDeleteModels, batchTestModels, getAdminTask, testModel, getCategories, getChannels, createCategory, updateCategory } from '../../api'

const loading = ref(false)
const saving = ref(false)
const list = ref([])
const selectedRows = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filterCategory = ref('')
const categories = ref([])
const channels = ref([])
const selectedCatCode = ref('chat')

const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const formRef = ref(null)
const form = ref(emptyForm())
const capabilityList = computed({
  get: () => String(form.value.capabilities || '').split(',').map(s => s.trim()).filter(Boolean),
  set: (value) => { form.value.capabilities = (value || []).join(',') }
})
const rules = { category_id: [{ required: true }], name: [{ required: true }], model_name: [{ required: true }] }

const catDialog = ref(false)
const newCat = ref({ name: '', code: '' })

onMounted(async () => {
  const [catRes, chRes] = await Promise.all([getCategories(), getChannels({ page_size: 200 })])
  categories.value = catRes.data || []
  channels.value = (chRes.data || []).filter(c => c.connect_status === 1)
  fetchData()
})

const fetchData = async () => {
  loading.value = true
  const params = { page: page.value, page_size: pageSize.value }
  if (filterCategory.value) params.category_id = filterCategory.value
  const res = await getModels(params)
  list.value = res.data; total.value = res.total
  loading.value = false
}

const onCategoryChange = (id) => {
  const cat = categories.value.find(c => c.id === id)
  selectedCatCode.value = cat?.code || ''
}

const showAdd = () => {
  isEdit.value = false; editId.value = null
  form.value = { ...emptyForm(), category_id: categories.value[0]?.id || null }
  selectedCatCode.value = categories.value[0]?.code || 'chat'
  dialogVisible.value = true
}

const showEdit = (row) => {
  isEdit.value = true; editId.value = row.id
  form.value = { category_id: row.category_id, function: row.function || 'chat', channel_id: row.channel_id || null, group_name: row.group_name || '', name: row.name, model_name: row.model_name, description: row.description || '', max_tokens: row.max_tokens, input_price: row.input_price, output_price: row.output_price, cache_price: row.cache_price, image_price: row.image_price, video_price: row.video_price, status: row.status, capabilities: row.capabilities || defaultCapabilities(row.function), support_reference: !!row.support_reference, max_reference_images: row.max_reference_images || 1, supported_sizes: row.supported_sizes || '', supported_durations: row.supported_durations || '' }
  onCategoryChange(row.category_id)
  dialogVisible.value = true
}

const handleSave = async () => {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  saving.value = true
  try {
    const data = { ...form.value }
    if (isEdit.value) { await updateModel(editId.value, data) } else { await createModel(data) }
    ElMessage.success('保存成功'); dialogVisible.value = false; fetchData()
  } catch (e) { ElMessage.error('操作失败') }
  saving.value = false
}

const handleDelete = async (id) => { await deleteModel(id); ElMessage.success('删除成功'); fetchData() }

const handleBatchDelete = async () => {
  const ids = selectedRows.value.map(row => row.id)
  if (!ids.length) return
  await ElMessageBox.confirm(`确认删除选中的 ${ids.length} 个模型吗？`, '批量删除确认', { type: 'warning' })
  const res = await batchDeleteModels({ ids })
  ElMessage.success(res.data?.id ? `批量删除任务已提交：${res.data.id}` : (res.msg || '批量删除任务已提交'))
  selectedRows.value = []
  if (res.data?.id) pollTask(res.data.id)
  else fetchData()
}

const handleBatchTest = async () => {
  const ids = selectedRows.value.map(row => row.id)
  if (!ids.length) return
  const res = await batchTestModels({ ids })
  ElMessage.success(res.data?.id ? `批量测试任务已提交：${res.data.id}` : (res.msg || '批量测试任务已提交'))
  if (res.data?.id) pollTask(res.data.id)
  else fetchData()
}

const pollTask = async (taskID, times = 0) => {
  if (times > 20) { fetchData(); return }
  setTimeout(async () => {
    const res = await getAdminTask(taskID).catch(() => null)
    if (res?.data?.status === 'success') {
      ElMessage.success('批量删除完成')
      fetchData()
    } else if (res?.data?.status === 'failed') {
      ElMessage.error(res.data.message || '批量删除失败')
      fetchData()
    } else {
      pollTask(taskID, times + 1)
    }
  }, 1000)
}

const toggleStatus = async (row) => {
  await updateModel(row.id, { status: row.status === 1 ? 0 : 1 })
  ElMessage.success(row.status === 1 ? '已下架' : '已上架')
  fetchData()
}

const testDialog = ref(false)
const testResult = ref({ success: false, message: '' })
const testModelRow = async (row) => {
  const res = await testModel(row.id)
  testResult.value = {
    success: res.data?.success || false,
    message: res.data?.message || res.data?.Message || JSON.stringify(res.data, null, 2)
  }
  testDialog.value = true
  fetchData()
}

const connectText = (row) => row.connect_status === 1 ? '通' : row.connect_status === 2 ? '失败' : '未测'
const connectTagType = (row) => row.connect_status === 1 ? 'success' : row.connect_status === 2 ? 'danger' : 'info'
const connectTip = (row) => row.connect_msg || (row.connect_status === 1 ? '连接正常' : row.connect_status === 2 ? '连接失败' : '尚未测试')
const functionText = (fn) => ({ chat: '聊天', image: '图片', video: '视频' }[fn || 'chat'] || '聊天')
function emptyForm() { return { category_id: null, function: 'chat', channel_id: null, group_name: '', name: '', model_name: '', description: '', max_tokens: 4096, input_price: 0, output_price: 0, cache_price: 0, image_price: 0, video_price: 0, status: 1, capabilities: 'chat', support_reference: false, max_reference_images: 0, supported_sizes: '', supported_durations: '' } }
function defaultCapabilities(fn) { return fn === 'image' ? 'image' : fn === 'video' ? 'video' : 'chat' }

const showCategoryDialog = () => { catDialog.value = true }
const addCat = async () => {
  if (!newCat.value.name || !newCat.value.code) { ElMessage.warning('名称和编码必填'); return }
  await createCategory(newCat.value)
  ElMessage.success('添加成功')
  const res = await getCategories(); categories.value = res.data || []
  newCat.value = { name: '', code: '' }
}
const saveCat = async (row) => { await updateCategory(row.id, row); ElMessage.success('已保存') }
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
</style>
