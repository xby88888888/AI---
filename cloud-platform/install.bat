@echo off
chcp 65001 >nul
echo ========================================
echo   AI Cloud Platform 一键安装部署脚本
echo ========================================
echo.

set "INSTALL_DIR=C:\www\ai-cloud"
set "PORT=8080"

echo [1/5] 检查环境...
where go >nul 2>&1 || (echo 错误: 未找到 Go，请先安装 Go 1.21+ && pause && exit /b 1)
where node >nul 2>&1 || (echo 错误: 未找到 Node.js，请先安装 Node.js 18+ && pause && exit /b 1)

echo [2/5] 创建安装目录...
if not exist "%INSTALL_DIR%" mkdir "%INSTALL_DIR%"

echo [3/5] 编译后端...
cd /d "%~dp0backend"
go mod tidy
go build -o "%INSTALL_DIR%\ai-cloud.exe" .
echo 后端编译完成

echo [4/5] 编译前端...
cd /d "%~dp0frontend"
if not exist "node_modules" call npm install
call npm run build
echo 前端编译完成

echo [5/5] 复制文件...
xcopy /E /Y "dist\*" "%INSTALL_DIR%\public\" >nul
copy "%~dp0backend\config.example.json" "%INSTALL_DIR%\config.json" >nul 2>&1

echo.
echo ========================================
echo   安装完成!
echo   启动命令: cd %INSTALL_DIR% ^&^& ai-cloud.exe
echo   访问地址: http://localhost:%PORT%
echo   默认管理员账号密码请在安装向导中设置
echo ========================================
pause
