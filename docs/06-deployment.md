# 生产部署说明

## 推荐部署结构

云端平台和站长客户端可以部署在不同服务器，也可以部署在同一服务器不同域名下。

```text
cloud.example.com      -> 云端平台
site.example.com       -> 某个站长客户端
```

## 云端平台部署

### 1. 构建前端

```bash
cd cloud-platform/frontend
npm install
npm run build
```

### 2. 构建后端

```bash
cd ../backend
go build -o ai-cloud .
```

### 3. 准备运行目录

```text
/www/wwwroot/ai-cloud-run/
  ai-cloud
  config.json
  public/
    index.html
    assets/
  data/
```

将 `cloud-platform/frontend/dist/*` 复制到运行目录的 `public/`。

### 4. systemd 示例

```ini
[Unit]
Description=AI Cloud Platform
After=network.target

[Service]
Type=simple
WorkingDirectory=/www/wwwroot/ai-cloud-run
ExecStart=/www/wwwroot/ai-cloud-run/ai-cloud
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

## 站长客户端部署

### 1. 构建前端

```bash
cd site-client/frontend
npm install
npm run build
```

### 2. 构建后端

```bash
cd ..
go build -o ai-cloud-zz-client .
```

站长客户端后端会把 `frontend/dist` 嵌入二进制。重新构建前端后，需要重新构建 Go 后端。

### 3. 准备运行目录

```text
/www/wwwroot/ai-cloud-zz-run/
  ai-cloud-zz-client
  config.json
  data/
```

### 4. systemd 示例

```ini
[Unit]
Description=AI Cloud Site Client
After=network.target

[Service]
Type=simple
WorkingDirectory=/www/wwwroot/ai-cloud-zz-run
ExecStart=/www/wwwroot/ai-cloud-zz-run/ai-cloud-zz-client -port 8090
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

## Nginx 反向代理

云端示例：

```nginx
server {
    listen 80;
    server_name cloud.example.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

站长端示例：

```nginx
server {
    listen 80;
    server_name site.example.com;

    location / {
        proxy_pass http://127.0.0.1:8090;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## HTTPS

生产环境建议开启 HTTPS。域名授权、支付回调、H5 登录态和浏览器安全策略都更适合在 HTTPS 下运行。

## 升级流程

1. 备份数据库和运行目录。
2. 拉取新代码。
3. 构建前端和后端。
4. 停止服务。
5. 替换二进制和静态文件。
6. 启动服务。
7. 检查日志和页面。

## 备份建议

- 定期备份 MySQL。
- 定期备份 `config.json` 和 `data/`。
- 支付、授权、订单、流水相关表必须重点备份。

## 常见部署问题

- 页面刷新 404：反向代理需要把所有前端路由交给后端服务。
- 云端授权失败：检查 Nginx 是否传递 `Host`。
- 站长端 Go 构建失败：先执行 `site-client/frontend/npm run build`。
- 支付回调失败：确认支付平台能访问站长端公网回调地址。
