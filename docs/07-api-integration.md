# API 对接说明

本项目主要 API 分为云端官方后台、云端站长后台、云端客户端接口、站长端后台接口和站长端 H5 接口。

## 云端客户端接口

站长客户端主要调用以下云端接口。

### 客户端连接

```text
POST /api/deploy/client/connect
```

用途：站长客户端首次或配置变更后连接云端，校验 PID、API Key、授权码和域名。

常见参数：

- `pid`
- `api_key`
- `auth_code`
- `domain`
- `site_url`

### 授权验证

```text
POST /api/deploy/verify
POST /api/deploy/verify-auth-code
```

用途：验证站长授权状态和授权码有效性。

### 云端状态

```text
GET /api/cloud/status
```

用途：站长客户端检测云端连接是否正常。

### 心跳

```text
POST /api/cloud/heartbeat
```

用途：站长客户端定期上报在线状态、版本和基础状态。

### 获取云端配置

```text
GET /api/cloud/config
```

用途：站长客户端拉取权限、余额额度、版本、价格和开关配置。

### 获取模型

```text
GET /api/cloud/models
```

用途：站长客户端同步云端官方模型。

### 聊天

```text
POST /api/cloud/chat
```

用途：调用云端聊天模型。

### 图片生成

```text
POST /api/cloud/images
```

用途：创建图片生成任务。

### 视频生成

```text
POST /api/cloud/videos
```

用途：创建视频生成任务。

### 任务查询

```text
GET /api/cloud/tasks/:task_no
GET /api/cloud/client-tasks/:request_id
```

用途：查询图片、视频或异步模型任务状态。

### 域名查询

```text
GET /api/public/domain-query?domain=example.com
POST /api/public/domain-query
```

用途：公开查询域名授权状态。

## 站长端后台接口

站长本地后台主要接口：

- `GET /api/install/status`：安装状态。
- `POST /api/install`：安装。
- `POST /api/login`：后台登录。
- `GET/POST /api/cloud-config`：云端连接配置。
- `POST /api/cloud/verify`：验证云端授权。
- `GET /api/cloud/status`：云端状态检测。
- `POST /api/cloud/models/sync`：同步模型。
- `GET /api/models`：模型列表。
- `GET /api/users`：H5 用户列表。
- `GET /api/pay/orders`：支付订单。
- `GET /api/asset-flows`：资产流水。
- `GET/POST /api/site-settings`：站点设置。
- `POST /api/ops/pay-orders/repair`：订单修复。
- `GET /api/ops/backup/export`：备份导出。
- `POST /api/ops/backup/import`：备份导入。

## 站长端 H5 接口

H5 前台主要接口：

- `GET /api/h5/config`：H5 站点配置。
- `POST /api/h5/auth/register`：H5 用户注册。
- `POST /api/h5/auth/login`：H5 用户登录。
- `POST /api/h5/auth/email-code`：邮箱验证码。
- `GET/PUT /api/h5/profile`：用户资料。
- `GET /api/h5/packages`：套餐列表。
- `GET /api/h5/models`：可用模型。
- `POST /api/h5/call`：图片/视频等任务调用。
- `POST /api/h5/chat/stream`：聊天流式接口。
- `GET /api/h5/tasks/`：任务列表和详情。
- `GET /api/h5/client-tasks/:id`：客户端任务查询。
- `GET /api/h5/records`：记录列表。
- `GET /api/h5/asset-flows`：资产流水。
- `GET/POST /api/h5/works`：作品列表和保存。
- `POST /api/h5/pay/create`：创建支付订单。

## 鉴权说明

- 云端官方后台使用管理员 JWT。
- 云端站长后台使用站长 JWT。
- 站长端后台使用本地后台 Token。
- H5 前台使用 H5 用户 Token。
- 云端客户端接口会校验 PID、API Key、授权码、域名和 license token。

## 错误排查

- `域名未授权`：检查请求域名和云端绑定域名。
- `授权码无效`：检查 PID、API Key、域名和授权码是否匹配。
- `云端接口异常`：检查云端地址、反向代理、服务状态和网络。
- `模型不可用`：检查云端模型启用状态、渠道配置和上游 API Key。
