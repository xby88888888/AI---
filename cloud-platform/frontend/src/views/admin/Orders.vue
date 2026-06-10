<template>
  <div>
    <div class="page-header">
      <h3>订单管理</h3>
      <el-select v-model="filterStatus" placeholder="支付状态" clearable style="width:120px;margin-right:10px" @change="fetchData">
        <el-option label="待支付" value="0" /><el-option label="已支付" value="1" /><el-option label="已取消" value="2" />
      </el-select>
      <el-popconfirm title="确认清理当前筛选状态下的订单?" @confirm="clearCurrentOrders">
        <template #reference><el-button type="danger">清理订单</el-button></template>
      </el-popconfirm>
    </div>
    <el-table :data="list" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="55" />
      <el-table-column prop="zz_id" label="站长ID" width="70" />
      <el-table-column prop="order_no" label="订单号" width="190" show-overflow-tooltip />
      <el-table-column prop="type" label="类型" width="80">
        <template #default="{ row }">{{ {monthly:'月租',chat:'Token',image:'图片',video:'视频'}[row.type] }}</template>
      </el-table-column>
      <el-table-column label="金额(元)" width="110"><template #default="{row}">{{ money(row.amount) }}</template></el-table-column>
      <el-table-column label="支付方式" width="90">
        <template #default="{ row }">{{ {balance:'余额',alipay:'支付宝',wxpay:'微信'}[row.pay_method] || '未选' }}</template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.pay_status===1?'success':row.pay_status===2?'info':'warning'" size="small">{{ row.pay_status===1?'已支付':row.pay_status===2?'已取消':'待支付' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
      <el-table-column label="操作" width="220">
        <template #default="{ row }">
          <el-button v-if="row.pay_status===0" size="small" type="success" @click="confirmPay(row.id)">确认支付</el-button>
          <el-button v-if="row.pay_status===0" size="small" type="danger" @click="cancelOrder(row.id)">取消</el-button>
          <el-popconfirm title="确认删除此订单?" @confirm="removeOrder(row.id)">
            <template #reference><el-button size="small" type="danger">删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-model:current-page="page" :total="total" :page-size="pageSize" layout="total,prev,pager,next" @current-change="fetchData" style="margin-top:20px;justify-content:flex-end" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getOrders, confirmOrder, cancelOrder as cancelOrderApi, deleteOrder, clearOrders } from '../../api'
import { formatDateTime, formatMoney } from '../../utils/format'

const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filterStatus = ref('')

onMounted(() => fetchData())

const fetchData = async () => {
  loading.value = true
  const params = { page: page.value, page_size: pageSize.value }
  if (filterStatus.value) params.status = filterStatus.value
  const res = await getOrders(params)
  list.value = res.data; total.value = res.total
  loading.value = false
}

const confirmPay = async (id) => { await confirmOrder(id); ElMessage.success('已确认支付'); fetchData() }
const cancelOrder = async (id) => { await cancelOrderApi(id); ElMessage.success('已取消'); fetchData() }
const removeOrder = async (id) => { await deleteOrder(id); ElMessage.success('已删除'); fetchData() }
const clearCurrentOrders = async () => { await clearOrders(filterStatus.value ? { status: filterStatus.value } : {}); ElMessage.success('已清理'); fetchData() }
const money = formatMoney
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
</style>
