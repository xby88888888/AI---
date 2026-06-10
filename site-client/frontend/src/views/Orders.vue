<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head">
        <span>订单套餐</span>
        <el-button type="primary" @click="openPackage({ status: 1 })">新增套餐</el-button>
      </div>
    </template>
    <el-alert title="配置 H5 用户可购买的充值套餐；支付配置为站长客户端本地独立配置，不调用云端支付接口。" type="info" show-icon :closable="false" class="mb" />
    <el-card shadow="never" class="pay-card">
      <template #header><div class="card-head"><span>本地支付配置</span><el-button type="primary" @click="savePaySettings">保存支付配置</el-button></div></template>
      <el-form :model="paySettings" label-width="120px">
        <el-form-item label="启用支付"><el-switch v-model="paySettings.enabled" /></el-form-item>
        <el-form-item label="支付网关"><el-input v-model="paySettings.gateway" placeholder="https://pay.example.com 或 submit.php完整地址" /></el-form-item>
        <el-form-item label="商户PID"><el-input v-model="paySettings.pid" /></el-form-item>
        <el-form-item label="商户Key"><el-input v-model="paySettings.key" show-password placeholder="留空或掩码则不修改" /></el-form-item>
        <el-form-item label="支付方式">
          <el-checkbox v-model="paySettings.alipay_enabled">支付宝</el-checkbox>
          <el-checkbox v-model="paySettings.wxpay_enabled">微信</el-checkbox>
        </el-form-item>
        <el-form-item label="站点名称"><el-input v-model="paySettings.site_name" /></el-form-item>
      </el-form>
    </el-card>
    <el-table :data="packages" stripe>
      <el-table-column prop="name" label="套餐名称" min-width="160" />
      <el-table-column label="价格" width="100">
        <template #default="{row}"><span class="price">¥{{ money(row.price) }}</span></template>
      </el-table-column>
      <el-table-column label="权益" min-width="260">
        <template #default="{row}">
          <div class="benefits">
            <el-tag v-if="row.balance > 0" size="small" type="success">余额 +{{ money(row.balance) }}元</el-tag>
            <el-tag v-if="row.diamonds > 0" size="small" type="warning">钻石 +{{ row.diamonds }}</el-tag>
            <el-tag v-if="row.days > 0" size="small" type="primary">会员 {{ row.days }} 天</el-tag>
            <el-tag v-if="row.daily_free > 0" size="small" type="info">每日免费 {{ row.daily_free }}</el-tag>
            <span v-if="!row.balance && !row.diamonds && !row.days && !row.daily_free" class="muted">-</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{row}">
          <el-tag :type="row.status===1?'success':'info'" size="small">{{ row.status===1?'上架':'下架' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="170" />
      <el-table-column label="操作" width="130">
        <template #default="{row}">
          <el-button type="primary" link @click="openPackage(row)">编辑</el-button>
          <el-popconfirm title="确认删除该套餐？" @confirm="deletePackage(row)">
            <template #reference>
              <el-button type="danger" link>删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-divider>支付订单</el-divider>
    <el-table :data="payOrders" stripe>
      <el-table-column prop="created_at" label="时间" width="160" />
      <el-table-column prop="order_no" label="订单号" width="190" show-overflow-tooltip />
      <el-table-column prop="username" label="用户" width="110" />
      <el-table-column prop="package_name" label="套餐" min-width="150" />
      <el-table-column label="金额" width="100"><template #default="{row}">¥{{ money(row.amount) }}</template></el-table-column>
      <el-table-column label="状态" width="100"><template #default="{row}"><el-tag :type="row.pay_status===1?'success':'info'">{{ row.pay_status===1?'已支付':'待支付' }}</el-tag></template></el-table-column>
      <el-table-column prop="pay_method" label="方式" width="100" />
      <el-table-column prop="pay_time" label="支付时间" width="160" />
      <el-table-column label="操作" width="90"><template #default="{row}"><el-button v-if="row.pay_status!==1" link type="success" @click="repair(row)">补单</el-button></template></el-table-column>
    </el-table>

    <el-dialog v-model="dialog" title="套餐配置" width="520px">
      <el-form :model="editing" label-width="100px">
        <el-form-item label="套餐名称"><el-input v-model="editing.name" /></el-form-item>
        <el-form-item label="价格"><el-input-number v-model="editing.price" :min="0" :precision="2" /><span class="muted price-unit">元</span></el-form-item>
        <el-divider>充值权益</el-divider>
        <el-form-item label="余额"><el-input-number v-model="editing.balance" :min="0" :precision="2" /><span class="muted price-unit">元</span></el-form-item>
        <el-form-item label="钻石"><el-input-number v-model="editing.diamonds" :min="0" /><span class="muted price-unit">颗</span></el-form-item>
        <el-form-item label="套餐类型"><el-select v-model="editing.package_type"><el-option label="充值包" value="recharge" /><el-option label="月卡/会员" value="vip" /></el-select></el-form-item>
        <el-form-item label="会员天数"><el-input-number v-model="editing.days" :min="0" /><span class="muted price-unit">天</span></el-form-item>
        <el-form-item label="每日免费"><el-input-number v-model="editing.daily_free" :min="0" /><span class="muted price-unit">次</span></el-form-item>
        <el-form-item label="模型折扣"><el-input-number v-model="editing.model_discount" :min="0" :max="1" :precision="2" /><span class="muted price-unit">0.8 = 8折</span></el-form-item>
        <el-form-item label="状态"><el-switch v-model="editing.status" :active-value="1" :inactive-value="0" active-text="上架" inactive-text="下架" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog=false">取消</el-button>
        <el-button type="primary" @click="savePackage">保存</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { request, post } from '../api'

const packages = ref([])
const payOrders = ref([])
const paySettings = ref({ enabled: false, gateway: '', pid: '', key: '', alipay_enabled: true, wxpay_enabled: true, site_name: 'AI Cloud H5' })
const dialog = ref(false)
const editing = ref({})

async function load() {
  const [res, payRes, orderRes] = await Promise.all([request('/api/packages'), request('/api/pay/settings'), request('/api/pay/orders')])
  if (res.code === 200) packages.value = res.data || []
  if (payRes.code === 200) paySettings.value = { ...paySettings.value, ...(payRes.data || {}) }
  if (orderRes.code === 200) payOrders.value = orderRes.data || []
}
function openPackage(row) { editing.value = { price: 0, balance: 0, diamonds: 0, package_type: 'recharge', days: 0, daily_free: 0, model_discount: 1, status: 1, ...row }; dialog.value = true }
async function savePackage() {
  const res = await post('/api/packages', editing.value)
  if (res.code === 200) { ElMessage.success(res.msg || '保存成功'); dialog.value = false; load() }
}
async function deletePackage(row) {
  const res = await request(`/api/packages/${row.id}`, { method: 'DELETE' })
  if (res.code === 200) { ElMessage.success('套餐已删除'); load() }
}
async function savePaySettings() {
  const res = await post('/api/pay/settings', paySettings.value)
  if (res.code === 200) { ElMessage.success(res.msg || '保存成功'); paySettings.value = { ...paySettings.value, ...(res.data || {}) } }
}
function money(v) { return Number(v || 0).toFixed(2) }
async function repair(row) { const res = await post('/api/ops/pay-orders/repair', { order_no: row.order_no, remark: '订单页手动补单' }); if (res.code === 200) { ElMessage.success('补单成功'); load() } }
onMounted(load)
</script>

<style scoped>
.price { color: #d97706; font-weight: 700; }
.benefits { display: flex; gap: 6px; flex-wrap: wrap; }
.pay-card { margin-bottom: 16px; }
</style>
