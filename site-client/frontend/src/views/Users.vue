<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head">
        <span>用户管理</span>
        <el-button type="primary" @click="openUser({ status: 1 })">新增用户</el-button>
      </div>
    </template>
    <div class="filter-bar">
      <el-input v-model="keyword" placeholder="搜索用户名/邮箱" clearable style="width:220px" @input="filterUsers" />
      <el-tag type="info" style="margin-left:auto">共 {{ filtered.length }} 个用户</el-tag>
    </div>
    <el-table :data="filtered" stripe>
      <el-table-column prop="username" label="用户名" min-width="130" />
      <el-table-column prop="email" label="邮箱" min-width="180" show-overflow-tooltip />
      <el-table-column label="余额" width="110">
        <template #default="{row}"><span class="amount">¥{{ money(row.balance) }}</span></template>
      </el-table-column>
      <el-table-column label="钻石" width="100">
        <template #default="{row}"><span class="diamonds">◆ {{ row.diamonds || 0 }}</span></template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{row}">
          <el-tag :type="row.status===1?'success':'danger'" size="small">{{ row.status===1?'正常':'禁用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="170" />
      <el-table-column label="操作" width="160">
        <template #default="{row}">
          <el-button type="primary" link @click="openUser(row)">编辑</el-button>
          <el-button type="success" link @click="openRecharge(row)">充值</el-button>
          <el-popconfirm title="确认删除该用户？" @confirm="deleteUser(row)">
            <template #reference>
              <el-button type="danger" link>删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialog" title="用户资料" width="520px">
      <el-form :model="editing" label-width="100px">
        <el-form-item label="用户名"><el-input v-model="editing.username" /></el-form-item>
        <el-form-item label="邮箱"><el-input v-model="editing.email" /></el-form-item>
        <el-form-item label="余额"><el-input-number v-model="editing.balance" :min="0" :precision="2" /><span class="muted price-unit">元</span></el-form-item>
        <el-form-item label="钻石"><el-input-number v-model="editing.diamonds" :min="0" /><span class="muted price-unit">颗</span></el-form-item>
        <el-form-item label="状态"><el-switch v-model="editing.status" :active-value="1" :inactive-value="0" active-text="正常" inactive-text="禁用" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog=false">取消</el-button>
        <el-button type="primary" @click="saveUser">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="rechargeDialog" :title="`充值 - ${rechargeTarget?.username}`" width="440px">
      <el-alert title="充值会在原有余额/钻石基础上累加，并记录一条充值日志。" type="info" show-icon :closable="false" class="mb" />
      <el-form :model="rechargeForm" label-width="100px">
        <el-form-item label="增加余额"><el-input-number v-model="rechargeForm.balance_add" :min="0" :precision="2" /><span class="muted price-unit">元</span></el-form-item>
        <el-form-item label="增加钻石"><el-input-number v-model="rechargeForm.diamonds_add" :min="0" /><span class="muted price-unit">颗</span></el-form-item>
        <el-form-item label="备注"><el-input v-model="rechargeForm.remark" placeholder="后台手动充值" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rechargeDialog=false">取消</el-button>
        <el-button type="primary" @click="doRecharge">确认充值</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { request, post } from '../api'

const users = ref([])
const keyword = ref('')
const dialog = ref(false)
const editing = ref({})
const rechargeDialog = ref(false)
const rechargeTarget = ref(null)
const rechargeForm = ref({ balance_add: 0, diamonds_add: 0, remark: '' })

const filtered = computed(() => {
  const kw = keyword.value.toLowerCase()
  if (!kw) return users.value
  return users.value.filter(u => u.username?.toLowerCase().includes(kw) || u.email?.toLowerCase().includes(kw))
})

async function load() {
  const res = await request('/api/users')
  if (res.code === 200) users.value = res.data || []
}
function openUser(row) { editing.value = { balance: 0, diamonds: 0, status: 1, ...row }; dialog.value = true }
async function saveUser() {
  const res = await post('/api/users', editing.value)
  if (res.code === 200) { ElMessage.success(res.msg || '保存成功'); dialog.value = false; load() }
}
async function deleteUser(row) {
  const res = await request(`/api/users/${row.id}`, { method: 'DELETE' })
  if (res.code === 200) { ElMessage.success('用户已删除'); load() }
}
function openRecharge(row) {
  rechargeTarget.value = row
  rechargeForm.value = { balance_add: 0, diamonds_add: 0, remark: '' }
  rechargeDialog.value = true
}
async function doRecharge() {
  if (!rechargeTarget.value) return
  const res = await post(`/api/users/${rechargeTarget.value.id}/recharge`, rechargeForm.value)
  if (res.code === 200) { ElMessage.success('充值成功'); rechargeDialog.value = false; load() }
}
function filterUsers() {}
function money(v) { return Number(v || 0).toFixed(2) }
onMounted(load)
</script>

<style scoped>
.filter-bar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.amount { color: #059669; font-weight: 700; }
.diamonds { color: #7c3aed; font-weight: 700; }
</style>
