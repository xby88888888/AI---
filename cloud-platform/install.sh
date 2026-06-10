#!/bin/bash
set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

INSTALL_DIR="/www/wwwroot/ai-cloud"
PORT=8080

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  AI Cloud Platform 一键安装部署脚本${NC}"
echo -e "${GREEN}  适用于: 宝塔面板 / Linux 服务器${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

check_command() {
    if ! command -v $1 &> /dev/null; then
        echo -e "${RED}错误: 未找到 $1，请先安装${NC}"
        exit 1
    fi
}

echo -e "${YELLOW}[1/6] 检查系统环境...${NC}"
check_command go
check_command node
check_command npm

echo -e "${YELLOW}[2/6] 创建安装目录...${NC}"
mkdir -p "$INSTALL_DIR"
mkdir -p "$INSTALL_DIR/data"
mkdir -p "$INSTALL_DIR/public"

echo -e "${YELLOW}[3/6] 编译后端服务...${NC}"
cd backend
go mod tidy 2>/dev/null || true
go build -o "$INSTALL_DIR/ai-cloud" .
echo -e "${GREEN}后端编译完成${NC}"

echo -e "${YELLOW}[4/6] 编译前端...${NC}"
cd ../frontend
npm install --silent 2>/dev/null || npm install
npm run build
echo -e "${GREEN}前端编译完成${NC}"

echo -e "${YELLOW}[5/6] 复制静态文件...${NC}"
cp -r dist/* "$INSTALL_DIR/public/"
cp ../backend/config.example.json "$INSTALL_DIR/config.json" 2>/dev/null || true

echo -e "${YELLOW}[6/6] 创建系统服务...${NC}"

cat > /etc/systemd/system/ai-cloud.service << EOF
[Unit]
Description=AI Cloud Platform
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=$INSTALL_DIR
ExecStart=$INSTALL_DIR/ai-cloud
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable ai-cloud
systemctl start ai-cloud

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  安装完成!${NC}"
echo -e "${GREEN}  服务状态: systemctl status ai-cloud${NC}"
echo -e "${GREEN}  访问地址: http://服务器IP:${PORT}${NC}"
echo -e "${GREEN}  默认管理员账号密码请在安装向导中设置${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}宝塔面板用户请执行以下操作:${NC}"
echo -e "${YELLOW}1. 在宝塔【网站】中添加站点，绑定域名${NC}"
echo -e "${YELLOW}2. 在【配置文件】中添加反向代理:${NC}"
echo -e "${YELLOW}   location / {${NC}"
echo -e "${YELLOW}     proxy_pass http://127.0.0.1:${PORT};${NC}"
echo -e "${YELLOW}     proxy_set_header Host \$host;${NC}"
echo -e "${YELLOW}     proxy_set_header X-Real-IP \$remote_addr;${NC}"
echo -e "${YELLOW}   }${NC}"
echo -e "${YELLOW}3. 直接访问域名即可进入安装引导页${NC}"
