<template>
  <div>
    <div class="page-header"><h3>公告管理</h3><el-button type="primary" @click="showAdd">发布公告</el-button></div>
    <el-table :data="list" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="55" />
      <el-table-column prop="title" label="标题" min-width="200" show-overflow-tooltip />
      <el-table-column prop="type" label="类型" width="80">
        <template #default="{ row }"><el-tag :type="row.type==='warning'?'warning':row.type==='danger'?'danger':'info'" size="small">{{ row.type }}</el-tag></template>
      </el-table-column>
      <el-table-column label="目标" width="100"><template #default="{ row }">{{ targetText(row.target_type) }}</template></el-table-column>
      <el-table-column label="邮件" width="70"><template #default="{ row }"><el-tag :type="row.email_notify===1?'success':'info'" size="small">{{ row.email_notify===1?'是':'否' }}</el-tag></template></el-table-column>
      <el-table-column label="状态" width="70">
        <template #default="{ row }"><el-tag :type="row.status===1?'success':'info'" size="small">{{ row.status===1?'发布':'隐藏' }}</el-tag></template>
      </el-table-column>
      <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
      <el-table-column label="操作" width="180">
        <template #default="{ row }">
          <el-button size="small" @click="showEdit(row)">编辑</el-button>
          <el-popconfirm title="确认删除?" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger">删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog :title="isEdit?'编辑公告':'发布公告'" v-model="dialogVisible" width="600px">
      <el-form ref="formRef" :model="form" label-width="80px">
        <el-form-item label="标题" prop="title"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="类型"><el-select v-model="form.type"><el-option label="通知(info)" value="info" /><el-option label="警告(warning)" value="warning" /><el-option label="重要(danger)" value="danger" /></el-select></el-form-item>
        <el-form-item label="发布目标"><el-select v-model="form.target_type" style="width:100%"><el-option label="全部站长" value="all" /><el-option label="授权版站长" value="pro" /><el-option label="免费版站长" value="free" /><el-option label="指定站长ID" value="selected" /></el-select></el-form-item>
        <el-form-item v-if="form.target_type==='selected'" label="站长ID"><el-input v-model="targetIDsText" placeholder="多个ID用英文逗号分隔，如 1,2,3" /></el-form-item>
        <el-form-item label="邮件通知"><el-switch v-model="form.email_notify" :active-value="1" :inactive-value="0" /></el-form-item>
        <el-form-item label="内容" prop="content"><el-input v-model="form.content" type="textarea" rows="5" /></el-form-item>
        <el-form-item label="发布"><el-switch v-model="form.status" :active-value="1" :inactive-value="0" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible=false">取消</el-button><el-button type="primary" @click="handleSave" :loading="saving">保存</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getAnnouncements, createAnnouncement, updateAnnouncement, deleteAnnouncement } from '../../api'
import { formatDateTime } from '../../utils/format'

const loading = ref(false)
const saving = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const formRef = ref(null)
const form = ref({ title: '', content: '', type: 'info', target_type: 'all', target_ids: '', email_notify: 0, status: 1 })
const targetIDsText = ref('')

onMounted(() => fetchData())

const fetchData = async () => {
  loading.value = true
  const res = await getAnnouncements({ page: page.value, page_size: pageSize.value })
  list.value = res.data; total.value = res.total
  loading.value = false
}

const showAdd = () => { isEdit.value = false; editId.value = null; targetIDsText.value = ''; form.value = { title: '', content: '', type: 'info', target_type: 'all', target_ids: '', email_notify: 0, status: 1 }; dialogVisible.value = true }
const showEdit = (row) => { isEdit.value = true; editId.value = row.id; form.value = { ...row }; targetIDsText.value = parseTargetIDs(row.target_ids); dialogVisible.value = true }

const handleSave = async () => {
  saving.value = true
  try {
    if (form.value.target_type === 'selected') form.value.target_ids = JSON.stringify(targetIDsText.value.split(',').map(v => Number(v.trim())).filter(Boolean))
    else form.value.target_ids = ''
    if (isEdit.value) { await updateAnnouncement(editId.value, form.value) } else { await createAnnouncement(form.value) }
    ElMessage.success('保存成功'); dialogVisible.value = false; fetchData()
  } catch (e) { ElMessage.error('操作失败') }
  saving.value = false
}

const handleDelete = async (id) => { await deleteAnnouncement(id); ElMessage.success('删除成功'); fetchData() }
const targetText = (type) => ({ all: '全部', pro: '授权版', free: '免费版', selected: '指定' }[type || 'all'] || '全部')
const parseTargetIDs = (raw) => { try { return (JSON.parse(raw || '[]') || []).join(',') } catch { return '' } }
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
</style>
