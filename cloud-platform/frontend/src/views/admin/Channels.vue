<template>
  <div>
    <div class="page-header">
      <h3>渠道商管理</h3>
      <el-button type="primary" @click="showAdd">新增渠道</el-button>
    </div>
    <el-row :gutter="16" style="margin-bottom:16px">
      <el-col :span="6"><el-card><div class="sl">系统渠道</div><div class="sv">{{ systemList.length }}</div></el-card></el-col>
      <el-col :span="6"><el-card><div class="sl">站长渠道</div><div class="sv">{{ zzList.length }}</div></el-card></el-col>
      <el-col :span="6"><el-card><div class="sl">总模型数</div><div class="sv">{{ totalModels }}</div></el-card></el-col>
      <el-col :span="6"><el-card><div class="sl">总调用数</div><div class="sv">{{ totalCalls }}</div></el-card></el-col>
    </el-row>

    <el-tabs v-model="activeTab">
      <el-tab-pane label="我的系统渠道" name="system" />
      <el-tab-pane label="站长自建渠道" name="zhanzhang" />
    </el-tabs>
    <el-table :data="displayList" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column v-if="activeTab==='zhanzhang'" prop="owner_name" label="所属站长" width="120" />
      <el-table-column prop="name" label="渠道名称" />
      <el-table-column prop="api_url" label="API地址" min-width="200" show-overflow-tooltip />
      <el-table-column prop="model_count" label="模型数" width="80" />
      <el-table-column prop="total_calls" label="调用数" width="90" />
      <el-table-column label="连通状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.connect_status === 1 ? 'success' : 'danger'" size="small">
            {{ row.connect_status === 1 ? '正常' : '异常' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="success_rate" label="成功率" width="80">
        <template #default="{ row }">{{ ((row.success_rate || 0) * 100).toFixed(1) }}%</template>
      </el-table-column>
      <el-table-column prop="max_concurrency" label="最大并发" width="80" />
      <el-table-column prop="load_weight" label="权重" width="70" />
      <el-table-column label="启用" width="70">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '是' : '否' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="440" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="testConn(row)">检测</el-button>
          <el-button size="small" type="warning" @click="concurrencyTest(row)">并发测试</el-button>
          <el-button v-if="activeTab==='system'" size="small" type="success" @click="pullModel(row)">拉取模型</el-button>
          <el-button v-if="activeTab==='system'" size="small" @click="showEdit(row)">编辑</el-button>
          <el-popconfirm title="确认删除?" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger">删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog :title="isEdit ? '编辑渠道' : '新增渠道'" v-model="dialogVisible" width="600px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="120px">
        <el-form-item label="渠道名称" prop="name"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="API接口地址" prop="api_url"><el-input v-model="form.api_url" placeholder="https://api.openai.com/v1" /></el-form-item>
        <el-form-item label="APIKey" prop="api_key"><el-input v-model="form.api_key" type="password" show-password /></el-form-item>
        <el-form-item label="Secret"><el-input v-model="form.secret" /></el-form-item>
        <el-form-item label="超时时间(秒)" prop="timeout"><el-input-number v-model="form.timeout" :min="5" :max="300" /></el-form-item>
        <el-form-item label="最大并发" prop="max_concurrency"><el-input-number v-model="form.max_concurrency" :min="1" :max="1000" /></el-form-item>
        <el-form-item label="负载权重" prop="load_weight"><el-input-number v-model="form.load_weight" :min="1" :max="1000" /></el-form-item>
        <el-form-item label="启用状态"><el-switch v-model="form.status" :active-value="1" :inactive-value="0" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="saving">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog title="检测结果" v-model="testDialog" width="600px">
      <el-result :icon="testResult.success?'success':'error'" :title="testResult.success?'连接正常':'连接失败'">
        <template #extra>
          <div style="text-align:left;white-space:pre-wrap;background:#f5f7fa;padding:12px;border-radius:4px;font-size:13px;max-height:300px;overflow:auto">{{ testResult.message }}</div>
        </template>
      </el-result>
      <template #footer><el-button @click="testDialog=false">关闭</el-button></template>
    </el-dialog>

    <el-dialog title="拉取模型列表" v-model="pullDialog" width="800px">
      <el-table :data="pulledModels" border max-height="400" @selection-change="onSelectionChange">
        <el-table-column type="selection" width="50" />
        <el-table-column prop="id" label="模型ID" min-width="200" show-overflow-tooltip />
        <el-table-column prop="owned_by" label="所属" width="150" />
      </el-table>
      <div style="margin-top:15px">
        归属分类：
        <el-select v-model="importCategory" placeholder="选择分类" style="width:180px">
          <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </el-select>
        <el-button type="primary" @click="batchImport" :loading="importing" style="margin-left:10px">批量导入</el-button>
      </div>
      <template #footer><el-button @click="pullDialog = false">关闭</el-button></template>
    </el-dialog>

    <el-dialog title="并发测试结果" v-model="concurrencyDialog" width="750px" :close-on-click-modal="false">
      <div v-if="testingConcurrency" style="text-align:center;padding:40px">
        <el-icon class="is-loading" :size="32"><Loading /></el-icon>
        <p style="margin-top:12px;color:#909399">正在并发测试，请稍候...</p>
      </div>
      <template v-else-if="concurrencyResult">
        <el-row :gutter="20" style="margin-bottom:16px">
          <el-col :span="6"><el-card><div class="sl">并发数</div><div class="sv">{{ concurrencyResult.concurrency }}</div></el-card></el-col>
          <el-col :span="6"><el-card><div class="sl">成功</div><div class="sv" style="color:#67c23a">{{ concurrencyResult.success_count }}</div></el-card></el-col>
          <el-col :span="6"><el-card><div class="sl">失败</div><div class="sv" style="color:#f56c6c">{{ concurrencyResult.fail_count }}</div></el-card></el-col>
          <el-col :span="6"><el-card><div class="sl">总耗时</div><div class="sv" style="font-size:16px">{{ concurrencyResult.total_duration }}ms</div></el-card></el-col>
        </el-row>
        <el-table :data="concurrencyResult.results" border max-height="350">
          <el-table-column label="序号" width="55">
            <template #default="{row,$index}">{{ $index + 1 }}</template>
          </el-table-column>
          <el-table-column label="结果" width="70">
            <template #default="{row}"><el-tag :type="row.success?'success':'danger'" size="small">{{ row.success?'成功':'失败' }}</el-tag></template>
          </el-table-column>
          <el-table-column prop="duration_ms" label="耗时(ms)" width="90" />
          <el-table-column prop="message" label="详细信息" min-width="300" show-overflow-tooltip />
        </el-table>
      </template>
      <template #footer><el-button @click="concurrencyDialog=false">关闭</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import { getChannels, createChannel, updateChannel, deleteChannel, testChannel, pullModels, batchImportModels, getCategories, testChannelConcurrency } from '../../api'

const loading = ref(false)
const saving = ref(false)
const list = ref([])
const activeTab = ref('system')
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const formRef = ref(null)
const form = ref({ name: '', api_url: '', api_key: '', secret: '', timeout: 30, max_concurrency: 10, load_weight: 100, status: 1 })
const rules = {
  name: [{ required: true, message: '请输入渠道名称' }],
  api_url: [{ required: true, message: '请输入API地址' }],
  api_key: [{ required: true, message: '请输入APIKey' }],
}

const pullDialog = ref(false)
const pulledModels = ref([])
const selectedModels = ref([])
const importCategory = ref(null)
const importing = ref(false)
const categories = ref([])
const currentChannel = ref(null)

const systemList = computed(() => list.value.filter(item => item.owner_type === 'system'))
const zzList = computed(() => list.value.filter(item => item.owner_type === 'zhanzhang'))
const displayList = computed(() => activeTab.value === 'system' ? systemList.value : zzList.value)
const totalModels = computed(() => list.value.reduce((sum, item) => sum + (item.model_count || 0), 0))
const totalCalls = computed(() => list.value.reduce((sum, item) => sum + (item.total_calls || 0), 0))

onMounted(() => { fetchData(); loadCategories() })

const fetchData = async () => {
  loading.value = true
  const res = await getChannels({ page: 1, page_size: 1000 })
  list.value = res.data || []
  loading.value = false
}

const loadCategories = async () => { const r = await getCategories(); categories.value = r.data || [] }

const showAdd = () => {
  isEdit.value = false; editId.value = null
  form.value = { name: '', api_url: '', api_key: '', secret: '', timeout: 30, max_concurrency: 10, load_weight: 100, status: 1 }
  dialogVisible.value = true
}

const showEdit = (row) => {
  isEdit.value = true; editId.value = row.id
  form.value = { ...row }
  dialogVisible.value = true
}

const handleSave = async () => {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  saving.value = true
  try {
    if (isEdit.value) {
      const data = { ...form.value }
      if (data.api_key?.includes('****')) delete data.api_key
      if (data.secret?.includes('****')) delete data.secret
      await updateChannel(editId.value, data)
      ElMessage.success('更新成功')
    } else {
      await createChannel(form.value)
      ElMessage.success('创建成功，正在检测连通性...')
    }
    dialogVisible.value = false
    fetchData()
  } catch (e) { ElMessage.error('操作失败') }
  saving.value = false
}

const handleDelete = async (id) => {
  await deleteChannel(id)
  ElMessage.success('删除成功')
  fetchData()
}

const testDialog = ref(false)
const testResult = ref({ success: false, message: '' })
const testConn = async (row) => {
  const res = await testChannel(row.id)
  testResult.value = {
    success: res.data?.success || false,
    message: res.data?.message || JSON.stringify(res.data, null, 2)
  }
  testDialog.value = true
  fetchData()
}

const concurrencyDialog = ref(false)
const concurrencyResult = ref(null)

const testingConcurrency = ref(false)
const concurrencyTest = async (row) => {
  testingConcurrency.value = true
  concurrencyResult.value = null
  concurrencyDialog.value = true
  try {
    const res = await testChannelConcurrency(row.id, 5)
    concurrencyResult.value = res.data
  } catch (e) {
    concurrencyResult.value = { concurrency: 5, success_count: 0, fail_count: 5, results: [], error: e.message }
  }
  testingConcurrency.value = false
}

const pullModel = async (row) => {
  currentChannel.value = row
  ElMessage.info('正在拉取模型列表...')
  const res = await pullModels(row.id)
  pulledModels.value = res.data || []
  importCategory.value = null
  selectedModels.value = []
  pullDialog.value = true
}

const onSelectionChange = (rows) => { selectedModels.value = rows }

const batchImport = async () => {
  if (!importCategory.value) { ElMessage.warning('请选择归属分类'); return }
  if (selectedModels.value.length === 0) { ElMessage.warning('请选择要导入的模型'); return }
  importing.value = true
  try {
    await batchImportModels({
      channel_id: currentChannel.value.id,
      category_id: importCategory.value,
      models: selectedModels.value.map(m => ({ id: m.id }))
    })
    ElMessage.success('导入成功')
    pullDialog.value = false
  } catch (e) { ElMessage.error('导入失败') }
  importing.value = false
}
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.sl { font-size: 13px; color: #909399; }
.sv { font-size: 22px; font-weight: bold; color: #303133; margin-top: 4px; }
</style>
