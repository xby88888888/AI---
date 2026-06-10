# AI Cloud Open Source

AI Cloud 是一个双端 AI SaaS 项目，用于搭建“云端平台 + 站长客户端 + H5 用户端”的多租户 AI 商业系统。

## 项目结构

```text
ai-cloud-open-source/
  cloud-platform/   云端平台：官方后台、站长后台、授权、模型渠道、计费、订单、日志
  site-client/      站长端：本地运营后台、H5 前台、用户、套餐、任务、流水、支付
  docs/             完整安装、部署、功能、配置、安全和 API 文档
```

## 技术栈

- 后端：Go。
- 前端：Vue 3 + Vite + Element Plus。
- 数据库：MySQL 为正式运营主存储，SQLite 仅适合云端本地测试。
- 缓存/限流：Redis 可选。
- 发布方式：前端构建后由后端服务托管静态页面；站长端后端使用 Go `embed` 打包 `frontend/dist`。

## 核心功能

- 云端官方后台：站长账号、授权域名、API Key、模型渠道、官方模型、套餐、订单、公告、日志、系统配置。
- 云端站长后台：站长注册登录、充值、官方模型查看、自定义渠道/模型、账单、AI 日志、个人资料和域名变更。
- 云端接口：客户端连接、授权校验、心跳、模型同步、聊天、图片、视频、任务查询、公开域名查询。
- 站长本地后台：安装向导、云端连接配置、模型定价、H5 用户管理、套餐、订单、资金流水、站点设置、任务运维。
- H5 用户端：注册登录、聊天流式输出、图片/视频任务、任务列表、充值套餐、资产流水、作品保存、关于我们。

## 快速开始

### 1. 启动云端平台

```bash
cd cloud-platform/frontend
npm install
npm run build

cd ../backend
cp config.example.json config.json
go run .
```

访问 `http://127.0.0.1:8080`。首次没有 `config.json` 时会进入在线安装向导，按页面填写数据库和管理员账号。

### 2. 启动站长客户端

```bash
cd site-client/frontend
npm install
npm run build

cd ..
cp config.example.json config.json
go run . -port 8090
```

访问 `http://127.0.0.1:8090`。默认入口是 H5 前台，后台入口为 `/login` 或 `/dashboard`。

### 3. 连接云端和站长端

1. 在云端官方后台创建或审核站长账号。
2. 在云端站长资料页获取 `PID`、`API Key` 和授权码。
3. 在站长端后台的云端配置页填写云端地址、`PID`、`API Key` 和授权码。
4. 调试连接成功后同步模型，设置本地售价，开放 H5 用户使用。

## 文档目录

- `docs/01-overview.md`：项目总览和架构说明。
- `docs/02-quick-start.md`：本地启动教程。
- `docs/03-cloud-platform-guide.md`：云端平台使用教程。
- `docs/04-site-client-guide.md`：站长端和 H5 使用教程。
- `docs/05-configuration.md`：配置项、环境变量和数据目录说明。
- `docs/06-deployment.md`：生产部署和反向代理说明。
- `docs/07-api-integration.md`：核心接口和对接流程。
- `docs/08-security-release-checklist.md`：开源发布安全检查清单。
- `docs/09-faq.md`：常见问题。

## 免责声明

本项目仅用于学习、研究、技术交流和二次开发参考，不构成法律、财务、税务、支付、合规、医疗或其他专业建议，也不提供任何法律服务、支付清结算服务或监管合规服务。生产部署、商业运营、支付接入、数据处理、AI 内容生成和第三方服务接入产生的全部风险与责任由使用者自行承担。

使用前请完整阅读：`DISCLAIMER.md`。

## 开源包说明

本目录只保留源码、依赖清单、示例配置和文档，已排除：

- `node_modules/`
- `dist/`
- `bin/`
- `data/`
- `config.json`
- 数据库文件、日志、压缩包、本地运行产物

## 发布到 GitHub 前

```bash
git init
git status --ignored
git add .
git status --short
```

确认没有真实 `config.json`、`data/`、数据库、授权码、API Key、支付密钥、SMTP 密码、JWT Secret 被加入暂存区。

## 许可证

本项目采用 `AGPL-3.0` 许可证，详见 `LICENSE`。如果你基于本项目提供网络服务并修改了代码，需要按 `AGPL-3.0` 要求向服务用户提供对应源代码。
