<template>
  <div class="api-docs">
    <h3>对外接口文档</h3>
    <el-alert type="warning" show-icon :closable="false" title="PID、API Key、授权码只应配置在站长客户端服务端，不能写进浏览器前端代码。" />

    <el-card class="doc-card">
      <template #header><b>商业授权安装流程</b></template>
      <ol>
        <li>管理后台为站长绑定授权域名。</li>
        <li>站长在个人中心查看 PID、API Key、授权码。</li>
        <li>安装站长客户端时填写 PID、API Key、授权码。</li>
        <li>站长客户端服务端调用 <code>/api/deploy/verify</code> 验证授权并获取短期 <code>license_token</code>。</li>
        <li>后续模型请求由站长客户端服务端转发到云端，传 <code>pid</code> 和 <code>license_token</code>。</li>
      </ol>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>授权验证</b></template>
      <pre class="code">POST /api/deploy/verify
Content-Type: application/json

{
  "pid": "PID-xxxxxxxxxxxxxxxx",
  "api_key": "zz-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "auth_code": "站长个人中心显示的授权码"
}</pre>
      <pre class="code">{
  "code": 200,
  "msg": "验证成功",
  "data": {
    "license_token": "短期授权令牌",
    "license_expires_in": 1800,
    "permissions": {
      "is_free": true,
      "is_pro": false,
      "can_use_cloud_api": true,
      "can_test_model": false,
      "can_open_custom_model": false
    }
  }
}</pre>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>基础接入配置</b></template>
      <pre class="code">GET /api/cloud/config?pid=PID-xxx&license_token=xxx</pre>
      <p>用于站长客户端初始化：获取权限、余额额度、客户端版本、接口地址和定价字段说明。</p>
      <pre class="code">{
  "code": 200,
  "data": {
    "pid": "PID-xxx",
    "domain": "example.com",
    "permissions": { "can_use_cloud_api": true, "can_open_custom_model": true },
    "account": { "balance": 10, "chat_tokens": 0, "image_count": 0, "video_count": 0 },
    "client_version": { "latest_version": "1.0.0", "force_update": false },
    "endpoints": {
      "models": "/api/cloud/models",
      "chat": "/api/cloud/chat",
      "images": "/api/cloud/images",
      "videos": "/api/cloud/videos",
      "task": "/api/cloud/tasks/{task_no}"
    }
  }
}</pre>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>云端连接状态检测</b></template>
      <pre class="code">GET /api/cloud/status?pid=PID-xxx&license_token=xxx</pre>
      <p>用于站长客户端后台显示“云端连接正常/异常”和延迟。PID、API Key、授权域名错误时会返回固定错误码。</p>
      <pre class="code">{
  "code": 200,
  "msg": "云端连接正常",
  "data": {
    "request_id": "conn-xxx",
    "status": "normal",
    "connected": true,
    "latency_ms": 18,
    "pid": "PID-xxx",
    "domain": "example.com",
    "account": { "balance": 10, "chat_tokens": 0, "image_count": 0, "video_count": 0 }
  }
}</pre>
      <pre class="code">{
  "code": 10001,
  "msg": "API Key不匹配，请检查是否重新生成过Key",
  "data": { "connected": false, "status": "abnormal" }
}</pre>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>客户端心跳上报</b></template>
      <pre class="code">POST /api/cloud/heartbeat
Content-Type: application/json

{
  "pid": "PID-xxx",
  "license_token": "xxx",
  "domain": "example.com",
  "client_version": "1.0.0",
  "language": "PHP",
  "runtime": "PHP 8.2",
  "server_ip": "1.2.3.4",
  "os": "Linux",
  "site_url": "https://example.com",
  "latency_ms": 20,
  "last_error": ""
}</pre>
      <p>建议客户端每 1-5 分钟上报一次。管理后台站长列表会显示客户端在线/离线和版本。</p>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>获取模型</b></template>
      <pre class="code">GET /api/cloud/models?pid=PID-xxx&license_token=xxx</pre>
      <p>该接口只返回云端官方模型和官方模型成本价。站长自定义模型不在此接口返回，也不暴露成本价。</p>
      <pre class="code">{
  "model_name": "gpt-4o-mini",
  "function": "chat",
  "available": true,
  "unavailable_reason": "",
  "connect_status": 1,
  "max_tokens": 4096,
  "cost_pricing": {
    "currency": "CNY",
    "input_price_per_million_tokens": 20,
    "output_price_per_million_tokens": 10,
    "cache_price_per_million_tokens": 10,
    "image_price_per_item": 0.05,
    "video_price_per_item": 0.2
  },
  "sell_pricing_template": {
    "note": "站长客户端可基于 cost_pricing 自行设置售卖价，云端只按成本价扣站长余额。",
    "input_price_per_million_tokens": 0,
    "output_price_per_million_tokens": 0,
    "image_price_per_item": 0,
    "video_price_per_item": 0
  }
}</pre>
      <p>响应还包含 <code>models_updated_at</code>，客户端可据此缓存模型列表；<code>suggested_markup_rate</code> 可作为默认售卖倍率参考。</p>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>客户端版本检查</b></template>
      <pre class="code">GET /api/client/version</pre>
      <pre class="code">{
  "code": 200,
  "data": {
    "latest_version": "1.0.0",
    "min_version": "1.0.0",
    "download_url": "https://...",
    "force_update": false,
    "update_notes": "更新说明"
  }
}</pre>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>固定业务错误码</b></template>
      <pre class="code">10000 参数错误
10001 PID/API Key错误
10002 授权域名错误
10003 余额不足或扣费失败
10004 模型不可用
10005 请求限流/并发过高
10006 任务不存在
10007 上游失败</pre>
      <p>站长客户端应优先按 <code>code</code> 判断错误类型，再展示 <code>msg</code>。</p>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>聊天调用</b></template>
      <pre class="code">POST /api/cloud/chat
Content-Type: application/json

{
  "pid": "PID-xxx",
  "license_token": "verify接口返回的令牌",
  "model": "gpt-4o-mini",
  "message": "你好",
  "max_tokens": 512,
  "client_request_id": "站长客户端自己的请求ID",
  "stream": false
}</pre>
      <p>非流式响应统一包含 <code>request_id</code>、<code>usage</code> 和 <code>billing</code>，站长客户端可据此给自己的用户二次扣费。</p>
      <pre class="code">{
  "code": 200,
  "msg": "调用完成",
  "data": {
    "request_id": "mtask-xxx",
    "data": { "success": true, "message": "..." },
    "usage": {
      "input_tokens": 100,
      "output_tokens": 200,
      "cache_tokens": 0,
      "image_count": 0,
      "video_count": 0
    },
    "billing": {
      "cloud_cost": 0.006,
      "currency": "CNY",
      "charged": true,
      "bill_id": 123
    }
  }
}</pre>
      <p>流式响应会透传上游 SSE，结束时追加 <code>event: ai_cloud_done</code>，其 <code>data</code> 也是上述统一结构。</p>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>图片生成</b></template>
      <pre class="code">POST /api/cloud/images
Content-Type: application/json

{
  "pid": "PID-xxx",
  "license_token": "verify接口返回的令牌",
  "model": "dall-e-3",
  "prompt": "一只猫",
  "n": 1,
  "size": "1024x1024"
}</pre>
      <p>图片接口提交后立即返回任务，客户端轮询任务查询接口。</p>
      <pre class="code">{
  "code": 200,
  "data": {
    "request_id": "mtask-xxx",
    "task_no": "mtask-xxx",
    "status": "queued",
    "progress": 0,
    "usage": { "input_tokens": 0, "output_tokens": 0, "cache_tokens": 0, "image_count": 0, "video_count": 0 },
    "billing": { "cloud_cost": 0, "currency": "CNY", "charged": false, "bill_id": 123 }
  }
}</pre>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>视频生成</b></template>
      <pre class="code">POST /api/cloud/videos
Content-Type: application/json

{
  "pid": "PID-xxx",
  "license_token": "verify接口返回的令牌",
  "model": "video-model",
  "prompt": "一只猫在城市里奔跑"
}</pre>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>维护模式</b></template>
      <p>后台“系统配置”可关闭云端接口。维护中时聊天、图片、视频、模型列表会返回：</p>
      <pre class="code">{
  "code": 10008,
  "msg": "云端维护中，请稍后再试。",
  "data": { "connected": false, "status": "abnormal", "maintenance": true }
}</pre>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>任务查询</b></template>
      <pre class="code">GET /api/cloud/tasks/mtask-xxx?pid=PID-xxx&license_token=xxx</pre>
      <p>任务成功后返回统一 <code>usage</code>、<code>billing</code>，图片/视频结果在 <code>result</code> 字段中。</p>
    </el-card>

    <el-card class="doc-card">
      <template #header><b>域名授权查询</b></template>
      <pre class="code">GET /api/public/domain-query?domain=example.com</pre>
      <p>免费版授权到期时间固定返回 <code>永久</code>。</p>
    </el-card>
  </div>
</template>

<style scoped>
.api-docs { display: grid; gap: 16px; }
.doc-card { border-radius: 14px; }
.code { background: #111827; color: #e5e7eb; padding: 14px; border-radius: 8px; overflow: auto; line-height: 1.6; white-space: pre-wrap; }
li { margin: 8px 0; }
</style>
