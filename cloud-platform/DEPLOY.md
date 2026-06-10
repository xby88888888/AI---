# 宝塔单域名部署

部署结果：一个后端二进制 `ai-cloud` 同时提供 API 和前端页面。访问域名后，如果没有 `config.json`，会自动进入在线安装向导。

## 编译

```bash
cd /www/wwwroot/ai-cloud/backend
export GOPROXY=https://goproxy.cn,direct
go mod tidy
gofmt -w .
GOOS=linux GOARCH=amd64 go build -o ai-cloud .

cd /www/wwwroot/ai-cloud/frontend
npm install
npm run build
```

## 运行目录

```text
/www/wwwroot/ai-cloud-run/
  ai-cloud
  public/
    index.html
    assets/
  data/
```

首次安装不要放 `config.json`，让系统在线生成。

## 发布文件

```bash
systemctl stop ai-cloud || true
mkdir -p /www/wwwroot/ai-cloud-run/public /www/wwwroot/ai-cloud-run/data
cp -f /www/wwwroot/ai-cloud/backend/ai-cloud /www/wwwroot/ai-cloud-run/ai-cloud.new
mv -f /www/wwwroot/ai-cloud-run/ai-cloud.new /www/wwwroot/ai-cloud-run/ai-cloud
chmod +x /www/wwwroot/ai-cloud-run/ai-cloud
rm -rf /www/wwwroot/ai-cloud-run/public/*
cp -r /www/wwwroot/ai-cloud/frontend/dist/* /www/wwwroot/ai-cloud-run/public/
systemctl start ai-cloud
```

## systemd

```ini
[Unit]
Description=AI Cloud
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

## 宝塔反向代理

同一个域名反代到后端端口，例如 `127.0.0.1:8080`。

Nginx 关键配置：

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

## 首次安装

访问：

```text
https://你的域名/
```

系统会进入 `/install`，填写：

- MySQL 数据库信息
- 管理员账号密码
- Redis 信息，可先不启用

安装成功后自动生成 `config.json`，刷新即可登录后台。
