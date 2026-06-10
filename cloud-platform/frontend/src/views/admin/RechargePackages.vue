<template>
  <div>
    <div class="page-header">
      <h3>充值套餐设置</h3>
      <el-button type="primary" @click="showAdd">新增套餐</el-button>
    </div>
    <el-table :data="list" border stripe v-loading="loading">
      <el-table-column prop="name" label="套餐名称" width="150" />
      <el-table-column prop="amount" label="支付金额" width="90" />
      <el-table-column prop="balance" label="到账余额" width="90" />
      <el-table-column prop="chat_tokens" label="Token" width="100" />
      <el-table-column prop="image_count" label="图片" width="80" />
      <el-table-column prop="video_count" label="视频" width="80" />
      <el-table-column prop="months" label="月租(月)" width="90" />
      <el-table-column prop="buy_limit" label="每人限购" width="90"><template #default="{row}">{{ row.buy_limit > 0 ? row.buy_limit : '不限' }}</template></el-table-column>
      <el-table-column label="库存" width="110"><template #default="{row}">{{ row.stock > 0 ? `${row.sold_count || 0}/${row.stock}` : `已售 ${row.sold_count || 0}` }}</template></el-table-column>
      <el-table-column prop="sort" label="排序" width="70" />
      <el-table-column label="状态" width="80"><template #default="{row}"><el-tag :type="row.status===1?'success':'info'">{{ row.status===1?'启用':'停用' }}</el-tag></template></el-table-column>
      <el-table-column prop="description" label="说明" min-width="180" show-overflow-tooltip />
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{row}">
          <el-button size="small" @click="showEdit(row)">编辑</el-button>
          <el-popconfirm title="确认删除?" @confirm="remove(row.id)"><template #reference><el-button size="small" type="danger">删除</el-button></template></el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog :title="isEdit ? '编辑套餐' : '新增套餐'" v-model="dialogVisible" width="620px">
      <el-form label-width="110px">
        <el-form-item label="套餐名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="支付金额"><el-input-number v-model="form.amount" :min="0" :precision="2" /></el-form-item>
        <el-form-item label="到账余额"><el-input-number v-model="form.balance" :min="0" :precision="2" /></el-form-item>
        <el-form-item label="赠送Token"><el-input-number v-model="form.chat_tokens" :min="0" /></el-form-item>
        <el-form-item label="赠送图片"><el-input-number v-model="form.image_count" :min="0" /></el-form-item>
        <el-form-item label="赠送视频"><el-input-number v-model="form.video_count" :min="0" /></el-form-item>
        <el-form-item label="月租月数"><el-input-number v-model="form.months" :min="0" /></el-form-item>
        <el-form-item label="每人限购"><el-input-number v-model="form.buy_limit" :min="0" /><span class="form-tip">0 表示不限购</span></el-form-item>
        <el-form-item label="总库存"><el-input-number v-model="form.stock" :min="0" /><span class="form-tip">0 表示不限库存</span></el-form-item>
        <el-form-item v-if="isEdit" label="已售数量"><el-input-number v-model="form.sold_count" :min="0" /></el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" /></el-form-item>
        <el-form-item label="状态"><el-switch v-model="form.status" :active-value="1" :inactive-value="0" /></el-form-item>
        <el-form-item label="说明"><el-input v-model="form.description" type="textarea" rows="2" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible=false">取消</el-button><el-button type="primary" @click="save" :loading="saving">保存</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { createRechargePackage, deleteRechargePackage, getRechargePackages, updateRechargePackage } from '../../api'

const list = ref([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const form = ref(defaultForm())

onMounted(load)

function defaultForm() {
  return { id: 0, name: '', description: '', amount: 10, balance: 0, chat_tokens: 0, image_count: 0, video_count: 0, months: 0, buy_limit: 0, stock: 0, sold_count: 0, sort: 0, status: 1 }
}

async function load() {
  loading.value = true
  const res = await getRechargePackages()
  list.value = res.data || []
  loading.value = false
}

function showAdd() {
  isEdit.value = false
  form.value = defaultForm()
  dialogVisible.value = true
}

function showEdit(row) {
  isEdit.value = true
  form.value = { ...row }
  dialogVisible.value = true
}

async function save() {
  saving.value = true
  try {
    const res = isEdit.value ? await updateRechargePackage(form.value.id, form.value) : await createRechargePackage(form.value)
    if (res.code !== 200) return ElMessage.error(res.msg || '保存失败')
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function remove(id) {
  await deleteRechargePackage(id)
  ElMessage.success('已删除')
  await load()
}
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header h3 { margin: 0; }
.form-tip { margin-left: 10px; color: #909399; font-size: 12px; }
</style>
