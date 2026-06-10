# 配置说明

## 配置文件原则

- `config.example.json` 可以提交到 Git。
- `config.json` 是本地运行配置，不能提交到 Git。
- `data/` 是本地运行数据目录，不能提交到 Git。
- API Key、授权码、支付密钥、SMTP 密码、JWT Secret 都属于敏感信息。

## 云端配置

路径：

```text
cloud-platform/backend/config.example.json
```

字段说明：

- `server.port`：后端监听端口，默认 `8080`。
- `server.mode`：运行模式，生产建议 `release`。
- `database.type`：数据库类型，正式运营建议 `mysql`。
- `database.host`：数据库地址。
- `database.port`：数据库端口。
- `database.user`：数据库用户名。
- `database.password`：数据库密码。
- `database.name`：数据库名。
- `database.file`：SQLite 文件路径，仅测试使用。
- `jwt.secret`：JWT 密钥，生产必须改成随机长字符串。
- `jwt.expire_hour`：登录过期小时数。
- `redis.host`：Redis 地址。
- `redis.port`：Redis 端口。
- `redis.password`：Redis 密码。
- `redis.db`：Redis DB。

## 站长端配置

路径：

```text
site-client/config.example.json
```

字段说明：

- `server.port`：站长客户端监听端口，默认 `8090`。
- `server.mode`：运行模式，生产建议 `release`。
- `database.type`：正式运营使用 `mysql`。
- `database.host`：站长端本地 MySQL 地址。
- `database.port`：MySQL 端口。
- `database.user`：MySQL 用户。
- `database.password`：MySQL 密码。
- `database.name`：MySQL 数据库名。
- `database.file`：本地测试文件路径。
- `jwt.secret`：JWT 密钥，生产必须改成随机长字符串。
- `redis`：预留运行配置。

## 站长端环境变量

- `AI_CLOUD_AUTH_CODE`：可用于提供授权码。
- `AI_CLOUD_ZZ_MYSQL_DSN`：可用于提供 MySQL DSN。

示例：

```bash
export AI_CLOUD_AUTH_CODE=your-auth-code
export AI_CLOUD_ZZ_MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/ai_cloud_zz?charset=utf8mb4&parseTime=True&loc=Local'
```

## 数据库准备

云端示例：

```sql
CREATE DATABASE ai_cloud DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

站长端示例：

```sql
CREATE DATABASE ai_cloud_zz DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

## 反向代理关键头

域名授权依赖真实访问域名，Nginx 必须传递：

```nginx
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

## 不要提交的文件

- `config.json`
- `data/`
- `*.db`
- `*.sqlite`
- `*.sqlite3`
- `*.dsn`
- `*.auth`
- `*.log`
- `dist/`
- `bin/`
- `node_modules/`
