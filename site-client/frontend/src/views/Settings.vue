<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head">
        <span>站点设置</span>
        <el-button type="primary" @click="save">保存设置</el-button>
      </div>
    </template>
    <el-form :model="form" label-width="130px">
      <el-divider content-position="left">基本信息</el-divider>
      <el-form-item label="站点名称"><el-input v-model="form.site_name" /></el-form-item>
      <el-form-item label="Logo 地址"><el-input v-model="form.logo_url" placeholder="https://..." /></el-form-item>
      <el-form-item label="公告内容"><el-input v-model="form.announcement" type="textarea" rows="4" placeholder="显示在 H5 首页的公告文字" /></el-form-item>
      <el-divider content-position="left">关于我们</el-divider>
      <el-form-item label="关于标题"><el-input v-model="form.about_title" placeholder="关于我们" /></el-form-item>
      <el-form-item label="关于内容"><el-input v-model="form.about_content" type="textarea" rows="6" placeholder="显示在 H5 我的 - 关于我们，可填写平台介绍、客服微信、联系方式、用户协议等" /></el-form-item>
      <el-divider content-position="left">H5 功能开关</el-divider>
      <el-form-item label="H5 开关">
        <el-switch v-model="form.h5_enabled" active-text="开启" inactive-text="关闭" />
        <span class="muted form-hint">关闭后 H5 页面所有接口返回 403</span>
      </el-form-item>
      <el-form-item label="开放注册">
        <el-switch v-model="form.register_enabled" active-text="开启" inactive-text="关闭" />
        <span class="muted form-hint">关闭后 H5 不允许新用户注册</span>
      </el-form-item>
      <el-form-item label="强制登录浏览">
        <el-switch v-model="form.force_login_browse" active-text="开启" inactive-text="关闭" />
        <span class="muted form-hint">开启后访问 H5 必须先登录；关闭后可浏览，提交时提示登录</span>
      </el-form-item>
      <el-form-item label="邮箱注册"><el-switch v-model="form.email_register_enabled" active-text="开启" inactive-text="关闭" /></el-form-item>
      <el-form-item label="默认主题"><el-radio-group v-model="form.theme_mode"><el-radio-button label="dark">暗色</el-radio-button><el-radio-button label="light">明亮</el-radio-button></el-radio-group></el-form-item>
      <el-form-item label="聊天空标题"><el-input v-model="form.chat_empty_title" placeholder="今天想创作什么？" /></el-form-item>
      <el-form-item label="聊天空描述"><el-input v-model="form.chat_empty_subtitle" placeholder="输入想法，我会帮你扩写、策划和生成内容。" /></el-form-item>
      <el-divider content-position="left">运营与风控</el-divider>
      <el-form-item label="任务自动处理"><el-switch v-model="form.task_auto_fix_enabled" active-text="开启" inactive-text="关闭" /></el-form-item>
      <el-form-item label="图片超时"><el-input-number v-model="form.image_task_timeout_minutes" :min="1" /><span class="muted form-hint">分钟后失败退款</span></el-form-item>
      <el-form-item label="视频超时"><el-input-number v-model="form.video_task_timeout_minutes" :min="1" /><span class="muted form-hint">分钟后失败退款</span></el-form-item>
      <el-form-item label="同步间隔"><el-input-number v-model="form.task_sync_interval_seconds" :min="2" /><span class="muted form-hint">秒</span></el-form-item>
      <el-form-item label="注册送余额"><el-input-number v-model="form.signup_bonus_balance" :min="0" :precision="2" /></el-form-item>
      <el-form-item label="注册送钻石"><el-input-number v-model="form.signup_bonus_diamonds" :min="0" /></el-form-item>
      <el-form-item label="敏感词"><el-input v-model="form.sensitive_words" type="textarea" rows="3" placeholder="用逗号或换行分隔" /></el-form-item>
      <el-form-item label="频率限制"><el-input-number v-model="form.user_rate_limit_per_minute" :min="1" /><span class="muted form-hint">每分钟每 IP 调用次数</span></el-form-item>
      <el-divider content-position="left">AI 帮写提示词</el-divider>
      <el-form-item label="AI帮写开关"><el-switch v-model="form.prompt_rewrite_enabled" active-text="开启" inactive-text="关闭" /></el-form-item>
      <el-form-item label="帮写模型">
        <el-select v-model="rewriteModelKey" filterable placeholder="选择聊天模型" style="width: 360px" @change="selectRewriteModel">
          <el-option v-for="m in chatModels" :key="modelKey(m)" :label="`${displayName(m)}（${m.source === 'custom' ? '自定义' : '官方'}）`" :value="modelKey(m)" />
        </el-select>
      </el-form-item>
      <el-form-item label="计费方式"><el-radio-group v-model="form.prompt_rewrite_billing"><el-radio-button label="free">免费</el-radio-button><el-radio-button label="diamonds">固定钻石</el-radio-button><el-radio-button label="tokens">按Token计费</el-radio-button></el-radio-group></el-form-item>
      <el-form-item v-if="form.prompt_rewrite_billing==='diamonds'" label="每次钻石"><el-input-number v-model="form.prompt_rewrite_diamonds" :min="0" /></el-form-item>
      <template v-if="form.prompt_rewrite_billing==='tokens'">
        <el-form-item label="输入价格"><el-input-number v-model="form.prompt_rewrite_input_price" :min="0" :precision="6" /><span class="muted form-hint">元 / 1M input tokens，例如 0.1</span></el-form-item>
        <el-form-item label="输出价格"><el-input-number v-model="form.prompt_rewrite_output_price" :min="0" :precision="6" /><span class="muted form-hint">元 / 1M output tokens，例如 0.1</span></el-form-item>
        <el-form-item label="缓存价格"><el-input-number v-model="form.prompt_rewrite_cache_price" :min="0" :precision="6" /><span class="muted form-hint">元 / 1M cache tokens，例如 0.1</span></el-form-item>
        <span class="muted form-hint block">不配置价格或填 0 时，按所选模型管理中的售卖价格扣费</span>
      </template>
      <el-divider content-position="left">邮箱 SMTP</el-divider>
      <el-form-item label="SMTP Host"><el-input v-model="form.smtp_host" /></el-form-item>
      <el-form-item label="SMTP Port"><el-input-number v-model="form.smtp_port" :min="0" /></el-form-item>
      <el-form-item label="SMTP 用户"><el-input v-model="form.smtp_user" /></el-form-item>
      <el-form-item label="SMTP 密码"><el-input v-model="form.smtp_pass" show-password /></el-form-item>
      <el-form-item label="发件邮箱"><el-input v-model="form.smtp_from" /></el-form-item>
      <el-divider content-position="left">H5 访问入口</el-divider>
      <el-form-item label="H5 访问地址">
        <el-input :value="h5Url" readonly>
          <template #append>
            <el-button @click="openH5">预览</el-button>
          </template>
        </el-input>
      </el-form-item>
    </el-form>
  </el-card>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { request, post } from '../api'

const form = ref({ site_name: 'AI Cloud H5', logo_url: '', announcement: '', about_title: '关于我们', about_content: '', h5_enabled: true, register_enabled: true, email_register_enabled: false, force_login_browse: false, theme_mode: 'dark', chat_empty_title: '今天想创作什么？', chat_empty_subtitle: '输入想法，我会帮你扩写、策划和生成内容。', task_auto_fix_enabled: false, image_task_timeout_minutes: 15, video_task_timeout_minutes: 30, task_sync_interval_seconds: 3, signup_bonus_balance: 0, signup_bonus_diamonds: 0, sensitive_words: '', user_rate_limit_per_minute: 20, smtp_host: '', smtp_port: 465, smtp_user: '', smtp_pass: '', smtp_from: '', prompt_rewrite_enabled: false, prompt_rewrite_model_id: 0, prompt_rewrite_model_source: 'official', prompt_rewrite_model_name: '', prompt_rewrite_billing: 'free', prompt_rewrite_diamonds: 0, prompt_rewrite_input_price: 0, prompt_rewrite_output_price: 0, prompt_rewrite_cache_price: 0 })
const models = ref([])
const rewriteModelKey = ref('')
const h5Url = computed(() => `${location.origin}/h5`)
const chatModels = computed(() => models.value.filter(m => (m.function || 'chat') === 'chat'))

async function load() {
  const [res, ms] = await Promise.all([request('/api/site-settings'), request('/api/models')])
  if (res.code === 200) form.value = { ...form.value, ...(res.data || {}) }
  if (ms.code === 200) models.value = ms.data || []
  rewriteModelKey.value = `${form.value.prompt_rewrite_model_source || 'official'}:${form.value.prompt_rewrite_model_id || form.value.prompt_rewrite_model_name}`
}
async function save() {
  const res = await post('/api/site-settings', form.value)
  if (res.code === 200) ElMessage.success('保存成功')
}
function openH5() { window.open('/h5', '_blank') }
function modelKey(m) { return `${m.source || 'official'}:${m.id || m.model_name}` }
function displayName(m) { return m.local_name || m.name || m.model_name || '模型' }
function selectRewriteModel(key) { const m = chatModels.value.find(x => modelKey(x) === key); if (!m) return; form.value.prompt_rewrite_model_id = m.id || 0; form.value.prompt_rewrite_model_source = m.source || 'official'; form.value.prompt_rewrite_model_name = m.model_name }
onMounted(load)
</script>

<style scoped>
.form-hint { margin-left: 10px; font-size: 12px; }
.form-hint.block { display: block; margin-left: 130px; margin-top: -8px; margin-bottom: 12px; }
</style>
