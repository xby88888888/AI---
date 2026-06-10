<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head"><span>模型管理</span><el-button type="primary" :loading="syncing" @click="syncModels">同步云端模型</el-button></div>
    </template>
    <el-alert title="官方模型成本价只读；站长可本地设置分组、介绍和售卖价，供后续 H5 客户端按聊天/图片/视频版块选择。" type="info" show-icon :closable="false" class="mb" />
    <el-tabs v-model="activeTab">
      <el-tab-pane label="聊天模型" name="chat" />
      <el-tab-pane label="图片模型" name="image" />
      <el-tab-pane label="视频模型" name="video" />
    </el-tabs>
    <el-table :data="filteredModels" stripe :row-key="rowKey">
      <el-table-column label="模型" min-width="240">
        <template #default="{ row }">
          <strong>{{ displayName(row) }}</strong><p class="muted">{{ row.name }} · {{ row.model_name }}</p>
          <el-tag size="small" :type="row.source === 'custom' ? 'warning' : 'primary'">{{ row.source === 'custom' ? '自定义' : '官方' }}</el-tag>
          <el-tag size="small" style="margin-left:6px">{{ row.local_group || row.category || '默认分组' }}</el-tag>
          <el-tag v-if="row.recommend" size="small" type="danger" style="margin-left:6px">推荐</el-tag>
          <el-tag v-if="row.vip_only" size="small" type="warning" style="margin-left:6px">会员</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="能力" min-width="150"><template #default="{ row }">{{ abilityOnlyText(row) }}</template></el-table-column>
      <el-table-column v-if="activeTab !== 'chat'" label="上传图片" width="130"><template #default="{ row }">{{ row.support_reference ? `支持，最多${row.max_reference_images || 1}张` : '不支持' }}</template></el-table-column>
      <el-table-column v-if="activeTab !== 'chat'" label="支持尺寸" min-width="150"><template #default="{ row }">{{ row.supported_sizes || '-' }}</template></el-table-column>
      <el-table-column v-if="activeTab === 'video'" label="支持时长" min-width="130"><template #default="{ row }">{{ row.supported_durations || '不支持设置' }}</template></el-table-column>
      <el-table-column label="介绍" min-width="220"><template #default="{ row }">{{ row.local_description || row.description || '-' }}</template></el-table-column>
      <el-table-column label="状态" width="220"><template #default="{ row }"><el-tag :type="row.available ? 'success' : 'danger'">{{ row.available ? '可用' : '已停止' }}</el-tag><p v-if="!row.available" class="muted status-reason">{{ row.unavailable_reason || '模型不可用' }}</p></template></el-table-column>
      <el-table-column label="H5显示" width="120"><template #default="{ row }"><el-switch v-model="row.visible" :disabled="!row.available" @change="toggleVisible(row)" /></template></el-table-column>
      <el-table-column label="成本价" min-width="210"><template #default="{ row }"><span v-if="row.source === 'custom'" class="muted">自定义模型不下发渠道成本</span><div v-else>{{ costText(row) }}</div></template></el-table-column>
      <el-table-column label="售卖价" min-width="210"><template #default="{ row }">{{ sellText(row) }}</template></el-table-column>
      <el-table-column label="操作" width="110"><template #default="{ row }"><el-button type="primary" link :disabled="!row.available" @click="openConfig(row)">配置</el-button></template></el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" title="模型配置" width="560px">
      <el-form :model="editing" label-width="110px">
        <el-form-item label="H5显示名称"><el-input v-model="editing.local_name" placeholder="留空则使用云端模型名称" /></el-form-item>
        <el-form-item label="本地分组"><el-input v-model="editing.local_group" placeholder="如：推荐、GPT、绘图、视频" /></el-form-item>
        <el-form-item label="用户介绍"><el-input v-model="editing.local_description" type="textarea" rows="3" placeholder="留空则使用云端模型介绍" /></el-form-item>
        <el-form-item label="运营标签"><el-input v-model="editing.tags" placeholder="快,高清,人物" /></el-form-item>
        <el-form-item label="排序权重"><el-input-number v-model="editing.sort_order" /></el-form-item>
        <el-form-item label="推荐模型"><el-switch v-model="editing.recommend" /></el-form-item>
        <el-form-item label="会员专属"><el-switch v-model="editing.vip_only" /></el-form-item>
        <el-form-item label="新用户可见"><el-switch v-model="editing.new_user_visible" /></el-form-item>
        <el-form-item label="H5显示"><el-switch v-model="editing.visible" /></el-form-item>
        <el-divider>售卖价</el-divider>
        <template v-if="editing.function === 'chat'">
          <el-form-item label="输入价格"><el-input-number v-model="editing.sell_input_price" :min="0" :precision="4" /><span class="muted price-unit">元/百万Token</span></el-form-item>
          <el-form-item label="输出价格"><el-input-number v-model="editing.sell_output_price" :min="0" :precision="4" /><span class="muted price-unit">元/百万Token</span></el-form-item>
          <el-form-item label="缓存价格"><el-input-number v-model="editing.sell_cache_price" :min="0" :precision="4" /><span class="muted price-unit">元/百万Token</span></el-form-item>
        </template>
        <template v-else-if="editing.function === 'image'">
          <el-form-item label="云端能力"><div class="muted">{{ abilityText(editing) }}</div></el-form-item>
          <el-form-item label="图片消耗"><el-input-number v-model="editing.image_diamonds" :min="0" /><span class="muted price-unit">钻石/次</span></el-form-item>
        </template>
        <template v-else>
          <el-form-item label="云端能力"><div class="muted">{{ abilityText(editing) }}</div></el-form-item>
          <el-form-item label="视频消耗"><el-input-number v-model="editing.video_diamonds" :min="0" /><span class="muted price-unit">钻石/次</span></el-form-item>
        </template>
      </el-form>
      <template #footer><el-button @click="dialogVisible=false">取消</el-button><el-button type="primary" @click="savePrice(editing)">保存</el-button></template>
    </el-dialog>
  </el-card>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { request, post } from '../api'

const models = ref([])
const syncing = ref(false)
const activeTab = ref('chat')
const dialogVisible = ref(false)
const editing = ref({})
const filteredModels = computed(() => models.value.filter((m) => (m.function || 'chat') === activeTab.value))

async function load() {
  const res = await request('/api/models')
  if (res.code === 200) models.value = res.data || []
}
async function syncModels() {
  if (syncing.value) return
  syncing.value = true
  const res = await post('/api/cloud/models/sync').finally(() => { syncing.value = false })
  if (res.code === 200) { ElMessage.success(`同步成功，共 ${res.data.count} 个模型`); load() }
  else if (res.code === 10002 || res.data?.domain_authorized === false) ElMessage.error('当前访问域名未授权，不能同步模型')
}
function openConfig(row) {
  editing.value = {
    ...row,
    enabled_abilities: Array.isArray(row.enabled_abilities) && row.enabled_abilities.length ? [...row.enabled_abilities] : defaultAbilities(row.function),
    max_reference_images: row.max_reference_images || 1,
    image_diamonds: row.image_diamonds || 10,
    video_diamonds: row.video_diamonds || 50,
    supported_sizes: row.supported_sizes || defaultSizes(row.function)
  }
  dialogVisible.value = true
}
async function savePrice(row) {
  const res = await post('/api/models/pricing', row)
  if (res.code === 200) { ElMessage.success('模型配置已保存'); dialogVisible.value = false; load() }
}
async function toggleVisible(row) {
  const res = await post('/api/models/pricing', row)
  if (res.code === 200) ElMessage.success(row.visible ? '模型已显示' : '模型已隐藏')
  else load()
}
function rowKey(row) { return `${row.source || 'official'}:${row.id || row.model_name}` }
function displayName(row) { return row.local_name || row.name || row.model_name }
function costText(row) {
  if (row.price_type === 'free') return '免费'
  if (row.function === 'image') return `云端成本：${row.cost_image_price} 元/次`
  if (row.function === 'video') return `云端成本：${row.cost_video_price} 元/次`
  return `输入/输出：${row.cost_input_price} / ${row.cost_output_price} 元/百万Token`
}
function sellText(row) {
  if (row.function === 'image') return `图片：${row.image_diamonds || 0} 钻石/次`
  if (row.function === 'video') return `视频：${row.video_diamonds || 0} 钻石/次`
  return `输入/输出/缓存：${row.sell_input_price} / ${row.sell_output_price} / ${row.sell_cache_price || 0} 元/百万Token`
}
function abilityText(row) {
  const names = { image: '文生图', image_edit: '图生图/改图', video: '文生视频', image_to_video: '图生视频', chat: '聊天' }
  const caps = Array.isArray(row.enabled_abilities) ? row.enabled_abilities : []
  const lines = [caps.map(v => names[v] || v).join('、') || '-']
  if (row.support_reference) lines.push(`参考图 ${row.max_reference_images || 1} 张`)
  if (row.supported_sizes) lines.push(`尺寸：${row.supported_sizes}`)
  if (row.function === 'video') lines.push(`时长：${row.supported_durations || '不支持设置'}`)
  return lines.join('；')
}
function abilityOnlyText(row) {
  const names = { image: '文生图', image_edit: '图生图/改图', video: '文生视频', image_to_video: '图生视频', chat: '聊天' }
  const caps = Array.isArray(row.enabled_abilities) ? row.enabled_abilities : []
  return caps.map(v => names[v] || v).join('、') || '-'
}
function defaultAbilities(fn) { return fn === 'image' ? ['image'] : fn === 'video' ? ['video'] : ['chat'] }
function defaultSizes(fn) { return fn === 'image' ? '1024x1024, 1024x1792, 1792x1024' : fn === 'video' ? '16:9, 9:16, 1:1' : '' }
onMounted(load)
</script>
