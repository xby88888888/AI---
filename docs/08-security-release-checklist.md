# 安全发布检查清单

发布到 GitHub 或其他公开仓库前，请逐项确认。

## 免责声明入口

发布前请保留并阅读根目录 `DISCLAIMER.md`。本项目仅供学习研究和技术参考，不构成法律、财务、支付、合规、医疗或其他专业建议。使用者应自行承担生产部署、商业运营、数据处理、支付接入和 AI 生成内容相关风险。

## 不应提交的文件

- `config.json`
- `data/`
- `node_modules/`
- `dist/`
- `bin/`
- `*.exe`
- `*.db`
- `*.sqlite`
- `*.sqlite3`
- `*.dsn`
- `*.auth`
- `*.log`
- 备份包和压缩包

## 不应提交的敏感信息

- 云端真实域名和测试域名。
- 服务器公网 IP。
- PID。
- API Key。
- 授权码。
- license token。
- 支付商户 PID 和 Key。
- SMTP 账号和密码。
- JWT Secret。
- 数据库账号密码。
- Redis 密码。
- 上游模型渠道 Key。

## Git 检查命令

```bash
git init
git status --ignored
git add .
git status --short
```

重点确认暂存区没有：

```text
config.json
data/
node_modules/
dist/
bin/
*.exe
*.db
*.log
```

## 文本扫描建议

发布前搜索以下关键词：

```text
password
secret
api_key
auth_code
license_token
pay_key
smtp_password
mysql
redis
PID-
sk-
AKIA
BEGIN PRIVATE KEY
```

## 生产安全建议

- 使用 HTTPS。
- 修改所有默认密钥。
- 管理后台使用强密码。
- MySQL 和 Redis 不要暴露公网。
- 支付回调必须验证签名。
- 上游模型渠道 Key 只保存在服务端。
- 定期备份数据库。
- 定期清理日志，避免日志泄露请求体和密钥。

## 许可证提醒

本项目采用 `AGPL-3.0` 许可证，公开发布时必须保留根目录 `LICENSE` 文件。若基于本项目提供网络服务并修改了代码，需要按 `AGPL-3.0` 要求向服务用户提供对应源代码。
