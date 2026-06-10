<template>
  <div class="auth-page">
    <el-card class="auth-card install-card" shadow="never">
      <div class="brand-line">
        <div>
          <p class="eyebrow">AI Cloud Commercial Console</p>
          <h1>初始化商业运营后台</h1>
          <p>安装时填写数据库、授权码和管理员账号即可。程序会自动建表，数据库连接仅保存为本地启动引导配置。</p>
        </div>
        <el-tag type="success" effect="dark">MySQL 主存储</el-tag>
      </div>
      <el-form :model="form" label-position="top" class="install-form">
        <el-row :gutter="18">
          <el-col :xs="24" :md="12"><el-form-item label="云端地址"><el-input v-model="form.cloud_base_url" placeholder="https://your-cloud-domain.com" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="授权码"><el-input v-model="form.auth_code" show-password /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="数据库地址"><el-input v-model="form.mysql_host" placeholder="127.0.0.1" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="数据库端口"><el-input-number v-model="form.mysql_port" :min="1" :max="65535" style="width:100%" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="数据库名"><el-input v-model="form.mysql_database" placeholder="ai_cloud_zz" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="数据库用户名"><el-input v-model="form.mysql_user" placeholder="root" /></el-form-item></el-col>
          <el-col :xs="24"><el-form-item label="数据库密码"><el-input v-model="form.mysql_pass" show-password placeholder="请输入数据库密码" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="后台账号"><el-input v-model="form.admin_user" /></el-form-item></el-col>
          <el-col :xs="24" :md="12"><el-form-item label="后台密码"><el-input v-model="form.admin_pass" show-password /></el-form-item></el-col>
        </el-row>
        <el-alert title="只需先创建 MySQL 数据库，例如 CREATE DATABASE ai_cloud_zz DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci; 数据库账号密码不会写入业务数据表。" type="info" show-icon :closable="false" class="mb" />
        <el-button type="primary" size="large" :loading="loading" @click="install">连接数据库并安装</el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { post } from '../api'

const router = useRouter()
const loading = ref(false)
const form = reactive({
  cloud_base_url: '',
  auth_code: '',
  mysql_host: '127.0.0.1',
  mysql_port: 3306,
  mysql_database: 'ai_cloud_zz',
  mysql_user: 'root',
  mysql_pass: '',
  admin_user: 'admin',
  admin_pass: ''
})

async function install() {
  if (loading.value) return
  loading.value = true
  const res = await post('/api/install', form).finally(() => { loading.value = false })
  if (res.code === 200) {
    ElMessage.success('安装成功，请登录后台')
    router.replace('/login')
  }
}
</script>
