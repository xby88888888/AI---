<template>
  <div>
    <h3>官方模型列表</h3>
    <el-table :data="list" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="55" />
      <el-table-column prop="name" label="模型名称" min-width="130" />
      <el-table-column prop="model_name" label="接口模型名" min-width="130" />
      <el-table-column prop="category" label="分类" width="90" />
      <el-table-column prop="description" label="介绍" min-width="180" show-overflow-tooltip />
      <el-table-column label="能力/上传/尺寸" min-width="240">
        <template #default="{row}">
          <div>{{ capabilityText(row) }}</div>
          <template v-if="row.function === 'image' || row.function === 'video'">
            <div class="muted">上传图片：{{ row.support_reference ? `支持，最多 ${row.max_reference_images || 1} 张` : '不支持' }}</div>
            <div class="muted">支持尺寸：{{ row.supported_sizes || '-' }}</div>
            <div v-if="row.function === 'video'" class="muted">支持时长：{{ row.supported_durations || '不支持设置' }}</div>
          </template>
        </template>
      </el-table-column>
      <el-table-column label="价格" width="160">
        <template #default="{row}">
          <el-tag v-if="row.price_type==='free'" type="success" size="small">免费</el-tag>
          <span v-else-if="row.function==='chat'">入{{ row.input_price }} / 出{{ row.output_price }} / 缓{{ row.cache_price }}</span>
          <span v-else-if="row.function==='image'">单张{{ row.image_price }}元</span>
          <span v-else-if="row.function==='video'">单条{{ row.video_price }}元</span>
          <el-tag v-else type="warning" size="small">收费</el-tag>
        </template>
      </el-table-column>
    </el-table>

  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { zzOfficialModels } from '../../api'
const loading = ref(false)
const list = ref([])

onMounted(async () => { loading.value = true; const res = await zzOfficialModels(); list.value = res.data || []; loading.value = false })

function capabilityText(row) {
  const caps = String(row.capabilities || '').split(',').map(s => s.trim()).filter(Boolean)
  const map = { chat: '聊天', image: '文生图', image_edit: '图生图/改图', video: '文生视频', image_to_video: '图生视频' }
  return caps.length ? caps.map(v => map[v] || v).join('、') : ({ chat: '聊天', image: '图片生成', video: '视频生成' }[row.function] || '-')
}
</script>

<style scoped>
.muted { color:#909399; font-size:12px; line-height:1.5; }
</style>
