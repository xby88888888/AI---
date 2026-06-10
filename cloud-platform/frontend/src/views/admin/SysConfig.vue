<template>
  <div>
    <h3>全局系统配置</h3>
    <el-card style="margin-top:20px">
      <template #header><span>支付配置 (易支付)</span></template>
      <el-form label-width="140px">
        <el-form-item label="支付接口地址"><el-input v-model="config.pay_gateway" placeholder="https://mzf.jzmohe.com/submit.php" /></el-form-item>
        <el-form-item label="商户ID(PID)"><el-input v-model="config.pay_pid" /></el-form-item>
        <el-form-item label="商户密钥(Key)"><el-input v-model="config.pay_key" type="password" show-password /></el-form-item>
        <el-form-item label="在线支付总开关"><el-switch v-model="config.pay_status" active-value="1" inactive-value="0" active-text="开启" inactive-text="关闭" /></el-form-item>
        <el-form-item label="支付宝支付"><el-switch v-model="config.pay_alipay_status" active-value="1" inactive-value="0" active-text="显示" inactive-text="隐藏" /></el-form-item>
        <el-form-item label="微信支付"><el-switch v-model="config.pay_wxpay_status" active-value="1" inactive-value="0" active-text="显示" inactive-text="隐藏" /></el-form-item>
      </el-form>
    </el-card>
    <el-card style="margin-top:20px">
      <template #header><span>自定义模型配置</span></template>
      <el-form label-width="160px">
        <el-form-item label="月租费(元)"><el-input-number v-model="config.monthly_fee" :min="0" :precision="2" /></el-form-item>
        <el-form-item label="授权版价格(元/年)"><el-input-number v-model="config.auth_upgrade_price" :min="0" :precision="2" /></el-form-item>
        <el-form-item label="到期提示文案"><el-input v-model="config.custom_model_expired_notice" type="textarea" rows="2" /></el-form-item>
        <el-form-item label="聊天Token比例(元:Token)"><el-input v-model="config.chat_token_ratio" placeholder="1:10000" /></el-form-item>
        <el-form-item label="图片次数比例(元:张)"><el-input v-model="config.image_count_ratio" placeholder="1:10" /></el-form-item>
        <el-form-item label="视频条数比例(元:条)"><el-input v-model="config.video_count_ratio" placeholder="1:5" /></el-form-item>
        <el-form-item label="月租过期提醒天数"><el-input-number v-model="config.monthly_fee_warn_days" :min="0" :max="30" /></el-form-item>
      </el-form>
    </el-card>
    <el-card style="margin-top:20px">
      <template #header><span>注册配置</span></template>
      <el-form label-width="170px">
        <el-form-item label="注册邮箱验证"><el-switch v-model="config.register_email_verify" active-value="1" inactive-value="0" /></el-form-item>
        <el-form-item label="授权域名验证"><el-switch v-model="config.domain_verify_status" active-value="1" inactive-value="0" active-text="开启" inactive-text="关闭" /></el-form-item>
        <el-form-item label="赠送聊天Token"><el-input-number v-model="config.register_gift_chat_tokens" :min="0" /></el-form-item>
        <el-form-item label="赠送图片次数"><el-input-number v-model="config.register_gift_image_count" :min="0" /></el-form-item>
        <el-form-item label="赠送视频次数"><el-input-number v-model="config.register_gift_video_count" :min="0" /></el-form-item>
        <el-form-item label="赠送余额(元)"><el-input-number v-model="config.register_gift_balance" :min="0" :precision="2" /></el-form-item>
      </el-form>
    </el-card>
    <el-card style="margin-top:20px">
      <template #header><span>每日赠送配置</span></template>
      <el-form label-width="170px">
        <el-form-item label="每日赠送开关"><el-switch v-model="config.daily_gift_status" active-value="1" inactive-value="0" active-text="开启" inactive-text="关闭" /></el-form-item>
        <el-form-item label="每日赠送Token"><el-input-number v-model="config.daily_gift_chat_tokens" :min="0" /></el-form-item>
        <el-form-item label="每日赠送图片"><el-input-number v-model="config.daily_gift_image_count" :min="0" /></el-form-item>
        <el-form-item label="每日赠送视频"><el-input-number v-model="config.daily_gift_video_count" :min="0" /></el-form-item>
        <el-form-item label="未支付订单超时"><el-input-number v-model="config.unpaid_order_timeout_minutes" :min="0" /><span style="margin-left:8px;color:#909399">分钟，0 表示不自动取消</span></el-form-item>
        <el-form-item label="手动发放"><el-button :loading="runningGift" @click="runGiftNow">立即执行每日赠送</el-button></el-form-item>
      </el-form>
      <el-table :data="giftLogs" border stripe style="margin-top:12px">
        <el-table-column prop="gift_date" label="日期" width="110" />
        <el-table-column prop="user_count" label="人数" width="80" />
        <el-table-column prop="chat_tokens" label="Token" width="100" />
        <el-table-column prop="image_count" label="图片" width="80" />
        <el-table-column prop="video_count" label="视频" width="80" />
        <el-table-column prop="operator" label="触发" width="90" />
        <el-table-column prop="message" label="结果" min-width="160" />
        <el-table-column label="时间" width="180"><template #default="{row}">{{ formatDateTime(row.created_at) }}</template></el-table-column>
      </el-table>
    </el-card>
    <el-card style="margin-top:20px">
      <template #header><span>上线运营稳定性配置</span></template>
      <el-form label-width="180px">
        <el-form-item label="Redis缓存/限流"><el-switch v-model="config.redis_status" active-value="1" inactive-value="0" active-text="开启" inactive-text="关闭" /></el-form-item>
        <el-form-item label="Redis地址"><el-input v-model="config.redis_host" placeholder="127.0.0.1" /></el-form-item>
        <el-form-item label="Redis端口"><el-input-number v-model="config.redis_port" :min="1" /></el-form-item>
        <el-form-item label="Redis密码"><el-input v-model="config.redis_password" type="password" show-password placeholder="无密码可留空" /></el-form-item>
        <el-form-item label="Redis DB"><el-input-number v-model="config.redis_db" :min="0" /></el-form-item>
        <el-form-item label="单站长最大并发"><el-input-number v-model="config.zz_concurrency_limit" :min="0" /><span style="margin-left:8px;color:#909399">0 表示不限</span></el-form-item>
        <el-form-item label="API Key每分钟请求"><el-input-number v-model="config.api_key_rate_per_minute" :min="0" /><span style="margin-left:8px;color:#909399">0 表示不限</span></el-form-item>
        <el-form-item label="登录失败限制"><el-input-number v-model="config.login_fail_limit" :min="0" /><span style="margin-left:8px;color:#909399">10分钟内失败次数，0 表示不限</span></el-form-item>
        <el-form-item label="模型任务Worker"><el-input-number v-model="config.model_task_workers" :min="1" :max="50" /><span style="margin-left:8px;color:#909399">图片/视频异步任务并发处理数量</span></el-form-item>
        <el-form-item label="任务卡住判定"><el-input-number v-model="config.task_stuck_minutes" :min="1" /><span style="margin-left:8px;color:#909399">分钟，用于异常筛选</span></el-form-item>
        <el-form-item label="图片上游查询超时"><el-input-number v-model="config.image_task_refresh_timeout" :min="10" /><span style="margin-left:8px;color:#909399">秒，后台点击查询上游/补单时使用</span></el-form-item>
        <el-form-item label="视频上游查询超时"><el-input-number v-model="config.video_task_refresh_timeout" :min="10" /><span style="margin-left:8px;color:#909399">秒，后台点击查询上游/补单时使用</span></el-form-item>
        <el-form-item label="维护模式"><el-switch v-model="config.cloud_api_status" active-value="0" inactive-value="1" active-text="维护中" inactive-text="正常运行" /></el-form-item>
        <el-form-item label="维护提示"><el-input v-model="config.cloud_maintenance_message" type="textarea" rows="2" /></el-form-item>
        <el-form-item label="建议售卖倍率"><el-input-number v-model="config.suggested_markup_rate" :min="0" :precision="2" :step="0.1" /></el-form-item>
        <el-form-item label="上游成本比例"><el-input-number v-model="config.upstream_cost_rate" :min="0" :max="1" :precision="4" :step="0.01" /><span style="margin-left:8px;color:#909399">用于利润估算，如 0.6 表示成本占收入60%</span></el-form-item>
        <el-form-item label="日志保留天数"><el-input-number v-model="config.log_retention_days" :min="0" /><span style="margin-left:8px;color:#909399">0 表示不自动清理</span></el-form-item>
      </el-form>
    </el-card>
    <el-card style="margin-top:20px">
      <template #header><span>站长客户端版本</span></template>
      <el-form label-width="160px">
        <el-form-item label="最新版本"><el-input v-model="config.client_latest_version" placeholder="1.0.0" /></el-form-item>
        <el-form-item label="最低兼容版本"><el-input v-model="config.client_min_version" placeholder="1.0.0" /></el-form-item>
        <el-form-item label="下载地址"><el-input v-model="config.client_download_url" placeholder="https://..." /></el-form-item>
        <el-form-item label="强制更新"><el-switch v-model="config.client_force_update" active-value="1" inactive-value="0" /></el-form-item>
        <el-form-item label="更新说明"><el-input v-model="config.client_update_notes" type="textarea" rows="3" /></el-form-item>
      </el-form>
    </el-card>
    <el-card style="margin-top:20px">
      <template #header><span>通知配置</span></template>
      <el-form label-width="140px">
        <el-form-item label="SMTP服务器"><el-input v-model="config.smtp_host" /></el-form-item>
        <el-form-item label="SMTP端口"><el-input-number v-model="config.smtp_port" /></el-form-item>
        <el-form-item label="发件邮箱"><el-input v-model="config.smtp_email" /></el-form-item>
        <el-form-item label="发件人昵称"><el-input v-model="config.smtp_from_name" placeholder="如：AI Cloud运营团队" /></el-form-item>
        <el-form-item label="邮箱密码"><el-input v-model="config.smtp_password" type="password" show-password /></el-form-item>
        <el-form-item label="余额提醒阈值"><el-input-number v-model="config.balance_warn_threshold" :min="0" :precision="2" /><span style="margin-left:8px;color:#909399">元</span></el-form-item>
        <el-form-item label="Token提醒阈值"><el-input-number v-model="config.chat_token_warn_threshold" :min="0" /></el-form-item>
        <el-form-item label="图片提醒阈值"><el-input-number v-model="config.image_count_warn_threshold" :min="0" /></el-form-item>
        <el-form-item label="视频提醒阈值"><el-input-number v-model="config.video_count_warn_threshold" :min="0" /></el-form-item>
        <el-divider>邮件模板</el-divider>
        <el-alert type="info" show-icon :closable="false" title="支持变量：{{username}}、{{reason}}、{{balance}}、{{threshold}}、{{chat_tokens}}、{{image_count}}、{{video_count}}、{{expire_time}}、{{days_left}}。可填写HTML。" style="margin-bottom:12px" />
        <el-form-item label="月租提醒模板"><el-input v-model="config.mail_tpl_monthly_fee" type="textarea" rows="5" /></el-form-item>
        <el-form-item label="余额提醒模板"><el-input v-model="config.mail_tpl_balance" type="textarea" rows="5" /></el-form-item>
        <el-form-item label="额度提醒模板"><el-input v-model="config.mail_tpl_quota" type="textarea" rows="5" /></el-form-item>
        <el-form-item label="测试邮箱">
          <el-input v-model="testEmail" placeholder="输入收件邮箱" style="max-width:360px" />
          <el-button style="margin-left:10px" :loading="testingEmail" @click="sendTestEmail">发送测试邮件</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card style="margin-top:20px">
      <template #header><span>风控配置</span></template>
      <el-form label-width="160px">
        <el-form-item label="并发阈值"><el-input-number v-model="config.max_concurrency" :min="1" /></el-form-item>
        <el-form-item label="低价拦截阈值(元)"><el-input-number v-model="config.low_price_threshold" :min="0" :precision="4" /></el-form-item>
        <el-form-item label="站长月域名修改次数"><el-input-number v-model="config.domain_change_limit" :min="0" :max="100" /></el-form-item>
      </el-form>
    </el-card>
    <el-button type="primary" size="large" style="margin-top:20px;width:100%" @click="handleSave" :loading="saving">保存配置</el-button>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getConfigs, updateConfigs, testEmailConfig, getDailyGiftLogs, runDailyGift } from '../../api'
import { formatDateTime } from '../../utils/format'

const saving = ref(false)
const config = ref({})
const maskedPayKey = ref('')
const maskedSmtpPassword = ref('')
const testEmail = ref('')
const testingEmail = ref(false)
const runningGift = ref(false)
const giftLogs = ref([])

const numberValue = (value, defaultValue) => {
  if (value === undefined || value === null || value === '') return defaultValue
  const n = Number(value)
  return Number.isNaN(n) ? defaultValue : n
}

onMounted(async () => {
  const res = await getConfigs()
  config.value = {
    pay_gateway: res.data?.pay_gateway || 'https://mzf.jzmohe.com/submit.php',
    pay_pid: res.data?.pay_pid || '',
    pay_key: res.data?.pay_key || '',
    pay_status: res.data?.pay_status || '1',
    pay_alipay_status: res.data?.pay_alipay_status || '1',
    pay_wxpay_status: res.data?.pay_wxpay_status || '1',
    monthly_fee: numberValue(res.data?.monthly_fee, 99),
    auth_upgrade_price: numberValue(res.data?.auth_upgrade_price, 399),
    custom_model_expired_notice: res.data?.custom_model_expired_notice || '自定义会员已到期，请续费后继续使用自定义模型功能。',
    chat_token_ratio: res.data?.chat_token_ratio || '1:10000',
    image_count_ratio: res.data?.image_count_ratio || '1:10',
    video_count_ratio: res.data?.video_count_ratio || '1:5',
    monthly_fee_warn_days: numberValue(res.data?.monthly_fee_warn_days, 3),
    register_email_verify: res.data?.register_email_verify || '0',
    domain_verify_status: res.data?.domain_verify_status || '1',
    register_gift_chat_tokens: numberValue(res.data?.register_gift_chat_tokens, 10000),
    register_gift_image_count: numberValue(res.data?.register_gift_image_count, 10),
    register_gift_video_count: numberValue(res.data?.register_gift_video_count, 5),
    register_gift_balance: numberValue(res.data?.register_gift_balance, 0),
    daily_gift_status: res.data?.daily_gift_status || '0',
    daily_gift_chat_tokens: numberValue(res.data?.daily_gift_chat_tokens, 0),
    daily_gift_image_count: numberValue(res.data?.daily_gift_image_count, 0),
    daily_gift_video_count: numberValue(res.data?.daily_gift_video_count, 0),
    unpaid_order_timeout_minutes: numberValue(res.data?.unpaid_order_timeout_minutes, 30),
    redis_status: res.data?.redis_status || '0',
    redis_host: res.data?.redis_host || '127.0.0.1',
    redis_port: numberValue(res.data?.redis_port, 6379),
    redis_password: res.data?.redis_password || '',
    redis_db: numberValue(res.data?.redis_db, 0),
    zz_concurrency_limit: numberValue(res.data?.zz_concurrency_limit, 5),
    api_key_rate_per_minute: numberValue(res.data?.api_key_rate_per_minute, 120),
    login_fail_limit: numberValue(res.data?.login_fail_limit, 10),
    model_task_workers: numberValue(res.data?.model_task_workers, 3),
    task_stuck_minutes: numberValue(res.data?.task_stuck_minutes, 30),
    image_task_refresh_timeout: numberValue(res.data?.image_task_refresh_timeout, 600),
    video_task_refresh_timeout: numberValue(res.data?.video_task_refresh_timeout, 600),
    cloud_api_status: res.data?.cloud_api_status || '1',
    cloud_maintenance_message: res.data?.cloud_maintenance_message || '云端维护中，请稍后再试。',
    suggested_markup_rate: numberValue(res.data?.suggested_markup_rate, 1.3),
    upstream_cost_rate: numberValue(res.data?.upstream_cost_rate, 0),
    log_retention_days: numberValue(res.data?.log_retention_days, 90),
    client_latest_version: res.data?.client_latest_version || '1.0.0',
    client_min_version: res.data?.client_min_version || '1.0.0',
    client_download_url: res.data?.client_download_url || '',
    client_force_update: res.data?.client_force_update || '0',
    client_update_notes: res.data?.client_update_notes || '',
    smtp_host: res.data?.smtp_host || '',
    smtp_port: numberValue(res.data?.smtp_port, 465),
    smtp_email: res.data?.smtp_email || '',
    smtp_from_name: res.data?.smtp_from_name || 'AI Cloud',
    smtp_password: res.data?.smtp_password || '',
    balance_warn_threshold: numberValue(res.data?.balance_warn_threshold, 1),
    chat_token_warn_threshold: numberValue(res.data?.chat_token_warn_threshold, 1000),
    image_count_warn_threshold: numberValue(res.data?.image_count_warn_threshold, 1),
    video_count_warn_threshold: numberValue(res.data?.video_count_warn_threshold, 1),
    mail_tpl_monthly_fee: res.data?.mail_tpl_monthly_fee || '',
    mail_tpl_balance: res.data?.mail_tpl_balance || '',
    mail_tpl_quota: res.data?.mail_tpl_quota || '',
    max_concurrency: numberValue(res.data?.max_concurrency, 100),
    low_price_threshold: numberValue(res.data?.low_price_threshold, 0),
    domain_change_limit: numberValue(res.data?.domain_change_limit, 3),
  }
  maskedPayKey.value = config.value.pay_key
  maskedSmtpPassword.value = config.value.smtp_password
  loadGiftLogs()
})

const loadGiftLogs = async () => {
  const res = await getDailyGiftLogs({ page: 1, page_size: 10 })
  giftLogs.value = res.data || []
}

const runGiftNow = async () => {
  runningGift.value = true
  try {
    const res = await runDailyGift()
    if (res.code === 200) ElMessage.success(res.msg || '执行完成')
    else ElMessage.error(res.msg || '执行失败')
    await loadGiftLogs()
  } finally { runningGift.value = false }
}

const handleSave = async () => {
  saving.value = true
  try {
    const data = {}
    Object.entries(config.value).forEach(([k, v]) => { data[k] = String(v) })
    if (data.pay_key === maskedPayKey.value && data.pay_key.includes('****')) {
      delete data.pay_key
    }
    if (data.smtp_password === maskedSmtpPassword.value && data.smtp_password.includes('****')) {
      delete data.smtp_password
    }
    await updateConfigs(data)
    ElMessage.success('保存成功')
  } catch (e) { ElMessage.error('保存失败') }
  saving.value = false
}

const sendTestEmail = async () => {
  if (!testEmail.value) return ElMessage.warning('请输入测试邮箱')
  testingEmail.value = true
  try {
    const res = await testEmailConfig({ email: testEmail.value })
    if (res.code === 200) ElMessage.success(res.msg || '测试邮件已发送')
    else ElMessage.error(res.msg || '发送失败')
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '发送失败')
  } finally {
    testingEmail.value = false
  }
}
</script>
