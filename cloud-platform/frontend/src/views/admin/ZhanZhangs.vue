<template>
  <div>
    <div class="page-header">
      <h3>站长用户管理</h3>
      <div>
        <el-select v-model="filterAuth" placeholder="授权状态" clearable style="width:120px;margin-right:10px" @change="fetchData">
          <el-option label="免费版" value="free" /><el-option label="授权版" value="pro" />
        </el-select>
        <el-select v-model="filterStatus" placeholder="账号状态" clearable style="width:120px;margin-right:10px" @change="fetchData">
          <el-option label="正常" :value="1" /><el-option label="冻结" :value="0" />
        </el-select>
        <el-input v-model="keyword" placeholder="用户名/邮箱/手机/域名/PID/Key" clearable style="width:260px;margin-right:10px" @keyup.enter="fetchData" @clear="fetchData" />
        <el-button @click="fetchData">搜索</el-button>
        <el-button type="primary" @click="showAdd">添加站长</el-button>
      </div>
    </div>

    <el-table :data="list" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="45" />
      <el-table-column prop="username" label="用户名" width="100" />
      <el-table-column prop="pid" label="PID" width="170" show-overflow-tooltip />
      <el-table-column prop="api_key" label="API Key" width="120" show-overflow-tooltip />
      <el-table-column prop="email" label="邮箱" width="140" show-overflow-tooltip />
      <el-table-column prop="domain" label="域名" width="150" show-overflow-tooltip />
      <el-table-column label="版本" width="70">
        <template #default="{ row }"><el-tag :type="row.auth_version==='pro'?'success':'info'" size="small">{{ row.auth_version==='pro'?'Pro':'免费' }}</el-tag></template>
      </el-table-column>
      <el-table-column prop="auth_expire_time" label="授权到期" width="100">
        <template #default="{ row }">{{ formatDate(row.auth_expire_time) }}</template>
      </el-table-column>
      <el-table-column prop="monthly_fee_exp" label="月租到期" width="100">
        <template #default="{ row }">{{ formatDate(row.monthly_fee_exp) }}</template>
      </el-table-column>
      <el-table-column prop="chat_tokens" label="Token" width="80" />
      <el-table-column prop="image_count" label="图片" width="60" />
      <el-table-column prop="video_count" label="视频" width="60" />
      <el-table-column label="余额" width="100"><template #default="{row}">{{ money(row.balance) }}</template></el-table-column>
      <el-table-column label="累计充值" width="100"><template #default="{row}">{{ money(row.total_recharge) }}</template></el-table-column>
      <el-table-column label="累计消费" width="100"><template #default="{row}">{{ money(row.total_consume) }}</template></el-table-column>
      <el-table-column label="调用次数" width="90"><template #default="{row}">{{ row.total_calls || 0 }}</template></el-table-column>
      <el-table-column prop="last_login_at" label="最后登录" width="160" show-overflow-tooltip>
        <template #default="{row}">{{ formatDateTime(row.last_login_at) }}</template>
      </el-table-column>
      <el-table-column prop="last_call_at" label="最后调用" width="160" show-overflow-tooltip>
        <template #default="{row}">{{ formatDateTime(row.last_call_at) }}</template>
      </el-table-column>
      <el-table-column label="客户端" width="170" show-overflow-tooltip>
        <template #default="{row}">
          <div v-if="row.client_heartbeat">
            <el-tag :type="clientOnline(row.client_heartbeat) ? 'success' : 'info'" size="small">{{ clientOnline(row.client_heartbeat) ? '在线' : '离线' }}</el-tag>
            <span style="margin-left:6px">{{ row.client_heartbeat.client_version || '-' }}</span>
          </div>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column label="注册时间" width="170" show-overflow-tooltip><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
      <el-table-column label="更新时间" width="170" show-overflow-tooltip><template #default="{row}">{{ formatDateTime(row.updated_at) }}</template></el-table-column>
      <el-table-column label="状态" width="60">
        <template #default="{ row }"><el-tag :type="row.status===1?'success':'danger'" size="small">{{ row.status===1?'正常':'冻结' }}</el-tag></template>
      </el-table-column>
      <el-table-column label="操作" width="440" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="success" @click="loginAs(row)">登录面板</el-button>
          <el-button size="small" @click="showAuthorize(row)">授权</el-button>
          <el-button size="small" @click="showEdit(row)">编辑</el-button>
          <el-button size="small" @click="showAddQuota(row)">额度</el-button>
          <el-button size="small" @click="toggleStatus(row)" :type="row.status===1?'warning':'primary'">{{ row.status===1?'冻结':'解冻' }}</el-button>
          <el-button size="small" @click="regenerateKey(row)">重置Key</el-button>
          <el-button size="small" @click="viewModels(row)">查看模型</el-button>
          <el-button size="small" @click="viewStats(row)">每日数据</el-button>
          <el-popconfirm title="确认删除此站长?" @confirm="handleDelete(row)">
            <template #reference><el-button size="small" type="danger">删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination v-model:current-page="page" :total="total" :page-size="pageSize" layout="total,prev,pager,next" @current-change="fetchData" style="margin-top:20px;justify-content:flex-end" />

    <el-dialog title="添加站长" v-model="addDialog" width="500px">
      <el-form ref="addFormRef" :model="addForm" :rules="addRules" label-width="100px">
        <el-form-item label="用户名" prop="username"><el-input v-model="addForm.username" /></el-form-item>
        <el-form-item label="密码" prop="password"><el-input v-model="addForm.password" type="password" show-password /></el-form-item>
        <el-form-item label="邮箱" prop="email"><el-input v-model="addForm.email" /></el-form-item>
        <el-form-item label="手机号"><el-input v-model="addForm.phone" /></el-form-item>
        <el-form-item label="域名"><el-input v-model="addForm.domain" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="addDialog=false">取消</el-button><el-button type="primary" @click="handleAdd">确定</el-button></template>
    </el-dialog>

    <el-dialog title="授权管理" v-model="authDialog" width="400px">
      <el-form label-width="80px">
        <el-form-item label="版本"><el-select v-model="authForm.auth_version" style="width:100%"><el-option label="免费版" value="free" /><el-option label="授权版 Pro" value="pro" /></el-select></el-form-item>
        <el-form-item label="月数"><el-input-number v-model="authForm.months" :min="authForm.auth_version==='free'?0:1" :max="120" style="width:100%" /></el-form-item>
        <el-form-item label="域名"><el-input v-model="authForm.domain" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="authDialog=false">取消</el-button><el-button type="primary" @click="handleAuthorize">确认授权</el-button></template>
    </el-dialog>

    <el-dialog title="编辑站长" v-model="editDialog" width="500px">
      <el-form label-width="100px">
        <el-form-item label="用户名"><el-input v-model="editForm.username" /></el-form-item>
        <el-form-item label="新密码"><el-input v-model="editForm.password" type="password" show-password placeholder="留空则不修改" /></el-form-item>
        <el-form-item label="邮箱"><el-input v-model="editForm.email" /></el-form-item>
        <el-form-item label="手机号"><el-input v-model="editForm.phone" /></el-form-item>
        <el-form-item label="域名"><el-input v-model="editForm.domain" /></el-form-item>
        <el-form-item label="月租到期"><el-date-picker v-model="editForm.monthly_fee_exp" type="date" value-format="YYYY-MM-DD HH:mm:ss" placeholder="选择月租到期时间" style="width:100%" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="editDialog=false">取消</el-button><el-button type="primary" @click="handleEdit">保存</el-button></template>
    </el-dialog>

    <el-dialog title="调整额度" v-model="quotaDialog" width="400px">
      <el-form label-width="100px">
        <el-form-item label="调整方式">
          <el-radio-group v-model="quotaForm.mode">
            <el-radio label="add">增加/扣减</el-radio>
            <el-radio label="set">设为指定值</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="聊天Token"><el-input-number v-model="quotaForm.chat_tokens" style="width:100%" /></el-form-item>
        <el-form-item label="图片次数"><el-input-number v-model="quotaForm.image_count" style="width:100%" /></el-form-item>
        <el-form-item label="视频条数"><el-input-number v-model="quotaForm.video_count" style="width:100%" /></el-form-item>
        <el-form-item label="余额"><el-input-number v-model="quotaForm.balance" :precision="2" style="width:100%" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="quotaDialog=false">取消</el-button>
        <el-button type="danger" @click="clearQuota">全部清零</el-button>
        <el-button type="primary" @click="handleAddQuota">确认</el-button>
      </template>
    </el-dialog>

    <el-dialog title="站长自定义模型" v-model="modelsDialog" width="800px">
      <el-table :data="viewingModels" border max-height="400">
        <el-table-column prop="id" label="ID" width="55" />
        <el-table-column prop="name" label="名称" width="130" />
        <el-table-column prop="model_name" label="接口名" width="130" />
        <el-table-column label="分类" width="80"><template #default="{row}">{{ row.category?.name }}</template></el-table-column>
        <el-table-column prop="api_url" label="API地址" min-width="180" show-overflow-tooltip />
        <el-table-column prop="total_calls" label="调用" width="70" />
      </el-table>
    </el-dialog>

    <el-dialog title="每日数据" v-model="statsDialog" width="700px">
      <el-row :gutter="20">
        <el-col :span="6"><el-card><div class="sl">今日Token</div><div class="sv">{{ statsToday.tokens }}</div></el-card></el-col>
        <el-col :span="6"><el-card><div class="sl">今日费用</div><div class="sv">{{ money(statsToday.cost) }}元</div></el-card></el-col>
        <el-col :span="6"><el-card><div class="sl">总Token</div><div class="sv">{{ statsTotal.tokens }}</div></el-card></el-col>
        <el-col :span="6"><el-card><div class="sl">总费用</div><div class="sv">{{ money(statsTotal.cost) }}元</div></el-card></el-col>
      </el-row>
      <el-table :data="dailyList" border style="margin-top:16px">
        <el-table-column prop="date" label="日期" width="120" />
        <el-table-column prop="input_tokens" label="输入Token" /><el-table-column prop="output_tokens" label="输出Token" /><el-table-column prop="cache_tokens" label="缓存Token" />
        <el-table-column label="费用" width="110"><template #default="{row}">{{ money(row.cost) }}</template></el-table-column><el-table-column prop="calls" label="调用" width="80" />
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getZhanZhangs, createZZ, toggleZZStatus, authorizeZZ, updateZZ, addZZQuota, loginAsZZ, regenerateZZKey, getAdminZZCustomModels, getAdminZZDailyStats, deleteZZ } from '../../api'
import { formatDate, formatDateTime, formatMoney } from '../../utils/format'

const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const filterAuth = ref('')
const filterStatus = ref('')
const addDialog = ref(false)
const addFormRef = ref(null)
const addForm = ref({ username: '', password: '', email: '', phone: '', domain: '' })
const addRules = { username: [{ required: true }], password: [{ required: true, min: 6 }], email: [{ required: true, message: '邮箱必填' }] }
const authDialog = ref(false)
const authForm = ref({ auth_version: 'pro', months: 1, domain: '' })
const authId = ref(null)
const editDialog = ref(false)
const editForm = ref({ username: '', password: '', email: '', phone: '', domain: '', monthly_fee_exp: null })
const editId = ref(null)
const quotaDialog = ref(false)
const quotaForm = ref({ mode: 'add', chat_tokens: 0, image_count: 0, video_count: 0, balance: 0 })
const quotaId = ref(null)

onMounted(() => fetchData())

const fetchData = async () => {
  loading.value = true
  const params = { page: page.value, page_size: pageSize.value }
  if (keyword.value) params.keyword = keyword.value
  if (filterAuth.value) params.auth_version = filterAuth.value
  if (filterStatus.value !== '') params.status = filterStatus.value
  const res = await getZhanZhangs(params)
  list.value = res.data; total.value = res.total
  loading.value = false
}

const showAdd = () => { addForm.value = { username: '', password: '', email: '', phone: '', domain: '' }; addDialog.value = true }
const handleAdd = async () => {
  const valid = await addFormRef.value.validate().catch(() => false)
  if (!valid) return
  await createZZ(addForm.value)
  ElMessage.success('创建成功'); addDialog.value = false; fetchData()
}

const toggleStatus = async (row) => { await toggleZZStatus(row.id); ElMessage.success('操作成功'); fetchData() }
const handleDelete = async (row) => { await deleteZZ(row.id); ElMessage.success('删除成功'); fetchData() }

const showEdit = (row) => {
  editId.value = row.id
  editForm.value = { username: row.username, password: '', email: row.email, phone: row.phone, domain: row.domain, monthly_fee_exp: row.monthly_fee_exp || null }
  editDialog.value = true
}
const handleEdit = async () => {
  const data = { username: editForm.value.username, email: editForm.value.email, phone: editForm.value.phone, domain: editForm.value.domain }
  if (editForm.value.password) data.password = editForm.value.password
  if (editForm.value.monthly_fee_exp) data.monthly_fee_exp = editForm.value.monthly_fee_exp
  await updateZZ(editId.value, data)
  ElMessage.success('保存成功'); editDialog.value = false; fetchData()
}

const showAuthorize = (row) => { authId.value = row.id; authForm.value = { auth_version: row.auth_version || 'pro', months: row.auth_version === 'free' ? 0 : 1, domain: row.domain || '' }; authDialog.value = true }
const handleAuthorize = async () => {
  const res = await authorizeZZ(authId.value, authForm.value)
  ElMessage.success(`授权成功! PID: ${res.data.pid}`); authDialog.value = false; fetchData()
}

const showAddQuota = (row) => { quotaId.value = row.id; quotaForm.value = { mode: 'add', chat_tokens: 0, image_count: 0, video_count: 0, balance: 0 }; quotaDialog.value = true }
const handleAddQuota = async () => { await addZZQuota(quotaId.value, quotaForm.value); ElMessage.success('调整成功'); quotaDialog.value = false; fetchData() }
const clearQuota = async () => {
  await addZZQuota(quotaId.value, { mode: 'set', chat_tokens: 0, image_count: 0, video_count: 0, balance: 0 })
  ElMessage.success('已清零')
  quotaDialog.value = false
  fetchData()
}

const loginAs = async (row) => {
  const res = await loginAsZZ(row.id)
  localStorage.setItem('token', res.data.token); localStorage.setItem('role', 'zhanzhang'); localStorage.setItem('username', res.data.username)
  window.open('/#/zz/dashboard', '_blank')
}

const regenerateKey = async (row) => {
  const res = await regenerateZZKey(row.id)
  ElMessage.success(`新Key: ${res.data.api_key}`)
  fetchData()
}

const modelsDialog = ref(false)
const viewingModels = ref([])
const viewModels = async (row) => {
  const res = await getAdminZZCustomModels(row.id)
  viewingModels.value = res.data || []
  modelsDialog.value = true
}

const statsDialog = ref(false)
const dailyList = ref([])
const statsToday = ref({ tokens: 0, cost: 0 })
const statsTotal = ref({ tokens: 0, cost: 0 })
const viewStats = async (row) => {
  const res = await getAdminZZDailyStats(row.id)
  dailyList.value = res.data?.daily || []
  statsToday.value = { tokens: res.data?.today_tokens||0, cost: res.data?.today_cost || 0 }
  statsTotal.value = { tokens: res.data?.total_tokens||0, cost: res.data?.total_cost || 0 }
  statsDialog.value = true
}

const money = (value) => formatMoney(value)
const clientOnline = (heartbeat) => {
  if (!heartbeat?.last_seen_at) return false
  return Date.now() - new Date(heartbeat.last_seen_at).getTime() < 5 * 60 * 1000
}
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header > div { display: flex; flex-wrap: wrap; gap: 8px; justify-content: flex-end; }
.page-header .el-input, .page-header .el-select { margin-right: 0 !important; }
.sl { font-size: 13px; color: #909399; }
.sv { font-size: 22px; font-weight: bold; color: #303133; margin-top: 4px; }
</style>
