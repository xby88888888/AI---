# AI Cloud 云端平台

云端平台是 AI Cloud 的官方管理端，负责站长账号、域名授权、官方模型、渠道、计费、订单、日志、公告和系统配置。

## 主要功能

- 官方管理员后台：站长、渠道、模型、套餐、订单、公告、日志、系统配置。
- 站长后台：注册登录、充值、官方模型、自定义模型、账单、AI 日志、个人资料、域名变更。
- 授权系统：PID、API Key、授权码、授权版本、绑定域名、license token。
- 模型能力：聊天、图片、视频、异步任务、任务查询。
- 运维能力：日志清理、异常监控、任务刷新、任务重试、失败退款。
- 公共接口：域名授权查询、公告、模型列表。

## 本地运行

构建前端：

```bash
cd frontend
npm install
npm run build
```

启动后端：

```bash
cd ../backend
cp config.example.json config.json
go run .
```

Windows PowerShell：

```powershell
cd frontend
npm install
npm run build
cd ..\backend
Copy-Item config.example.json config.json
go run .
```

访问：

```text
http://127.0.0.1:8080
```

## 页面入口

- 首页：`/`
- 安装向导：`/install`
- 官方管理员登录：`/admin/login`
- 官方管理员后台：`/admin/dashboard`
- 站长登录：`/zz/login`
- 站长注册：`/zz/register`
- 站长后台：`/zz/dashboard`

## 生产部署

生产部署时先构建前端，再将 `frontend/dist/*` 复制到运行目录的 `public/`，然后运行后端二进制。完整说明见根目录：

```text
docs/06-deployment.md
```

## 配置和安全

- `backend/config.example.json` 是示例配置，可提交。
- `config.json` 是本地运行配置，不要提交。
- 生产环境必须修改 `jwt.secret`。
- MySQL 和 Redis 不要暴露公网。
- 上游模型渠道 API Key、支付 Key、SMTP 密码必须只保存在服务端配置或数据库中。

更多说明见根目录 `docs/`。

## 免责声明

本项目仅供学习研究和技术参考，不提供法律、财务、支付、合规或其他专业服务。云端平台涉及站长授权、模型调用、订单、支付配置、日志和用户数据处理，生产使用前请自行完成安全、合规、隐私、支付和内容审核评估。完整声明见根目录 `DISCLAIMER.md`。
