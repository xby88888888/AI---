# 本地快速启动

## 前置环境

```bash
go version
node -v
npm -v
mysql --version
```

建议版本：Go 1.21+、Node.js 18+、MySQL 5.7/8.0+。

## 启动云端平台

### 1. 构建云端前端

```bash
cd cloud-platform/frontend
npm install
npm run build
```

### 2. 启动云端后端

```bash
cd ../backend
cp config.example.json config.json
go run .
```

Windows PowerShell 可使用：

```powershell
Copy-Item config.example.json config.json
go run .
```

### 3. 完成安装

访问：

```text
http://127.0.0.1:8080
```

如果没有 `config.json`，系统会进入 `/install` 安装向导。填写 MySQL、管理员账号和运行配置后即可进入后台。

## 启动站长客户端

### 1. 构建站长端前端

```bash
cd site-client/frontend
npm install
npm run build
```

### 2. 启动站长端后端

```bash
cd ..
cp config.example.json config.json
go run . -port 8090
```

Windows PowerShell 可使用：

```powershell
Copy-Item config.example.json config.json
go run . -port 8090
```

### 3. 完成安装

访问：

```text
http://127.0.0.1:8090
```

默认打开 H5 前台。后台登录入口：

```text
http://127.0.0.1:8090/login
```

第一次使用后台会进入安装向导，填写云端地址、授权信息、MySQL 和后台账号。

## 云端与站长端联调流程

1. 启动云端平台。
2. 进入云端官方后台，创建站长或开放站长注册。
3. 给站长授权域名并获取 `PID`、`API Key`、授权码。
4. 启动站长客户端。
5. 在站长客户端后台填写云端地址、`PID`、`API Key`、授权码。
6. 点击调试连接，确认请求域名和云端绑定域名一致。
7. 同步模型，设置本地售价。
8. 用 H5 用户注册登录并发起聊天、图片或视频任务。

## 常用端口

- 云端平台：默认 `8080`。
- 站长客户端：默认 `8090`。
- 云端前端开发服务：默认 `3000`。
- 站长端前端开发服务：默认 `5173`。

## 构建验证

```bash
cd cloud-platform/backend && go build ./...
cd cloud-platform/frontend && npm install && npm run build
cd site-client/frontend && npm install && npm run build
cd site-client && go build ./...
```

站长客户端 Go 后端依赖 `frontend/dist` 的 Go `embed`，必须先构建站长端前端再执行 `go build`。
