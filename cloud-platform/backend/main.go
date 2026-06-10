package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"ai-cloud/config"
	"ai-cloud/controllers"
	"ai-cloud/models"
	"ai-cloud/routes"
	"ai-cloud/services"
	"ai-cloud/utils"
)

func main() {
	installed := true
	if err := config.LoadConfig("config.json"); err != nil {
		installed = false
		log.Printf("未检测到config.json，进入在线安装模式: %v", err)
	}

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("创建数据目录失败: %v", err)
	}

	var db *gorm.DB
	if installed {
		var err error
		db, err = bootstrapDatabase()
		if err != nil {
			log.Fatalf("数据库初始化失败: %v", err)
		}
	}

	if config.AppConfig.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := routes.SetupRouter(routes.Options{
		Installed: func() bool { return installed },
		Install: func(cfg config.Config, username, password string) error {
			config.AppConfig = &cfg
			newDB, err := bootstrapDatabaseWithAdmin(username, password)
			if err != nil {
				return err
			}
			if err := config.SaveConfig("config.json"); err != nil {
				return err
			}
			db = newDB
			controllers.SetDB(db)
			services.StartDailyGiftJob(db)
			services.StartOrderMaintenanceJob(db)
			services.StartLogCleanupJob(db)
			services.StartModelTaskWorkers(db)
			installed = true
			return nil
		},
	})

	port := runtimePort()

	fmt.Printf("\n  AI Cloud Platform v1.0\n")
	fmt.Printf("  ======================\n")
	fmt.Printf("  Server: http://0.0.0.0:%s\n", port)
	fmt.Printf("  Admin account is created in the install wizard\n")
	fmt.Printf("  ======================\n\n")

	go func() {
		if err := router.Run(":" + port); err != nil {
			log.Fatalf("服务启动失败: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("服务正在关闭...")
}

func runtimePort() string {
	for i, arg := range os.Args[1:] {
		if arg == "-port" || arg == "--port" {
			if len(os.Args) > i+2 && os.Args[i+2] != "" {
				return os.Args[i+2]
			}
		}
		if len(arg) > 7 && arg[:7] == "-port=" {
			return arg[7:]
		}
		if len(arg) > 8 && arg[:8] == "--port=" {
			return arg[8:]
		}
	}
	for _, key := range []string{"AI_CLOUD_PORT", "PORT", "SERVER_PORT"} {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	if config.AppConfig != nil && config.AppConfig.Server.Port != "" {
		return config.AppConfig.Server.Port
	}
	return "8080"
}

func bootstrapDatabase() (*gorm.DB, error) {
	db, err := initDatabase()
	if err != nil {
		return nil, err
	}
	controllers.SetDB(db)
	if err := autoMigrate(db); err != nil {
		return nil, err
	}
	ensureIndexes(db)
	seedData(db)
	services.StartDailyGiftJob(db)
	services.StartOrderMaintenanceJob(db)
	services.StartLogCleanupJob(db)
	services.StartModelTaskWorkers(db)
	return db, nil
}

func bootstrapDatabaseWithAdmin(username, password string) (*gorm.DB, error) {
	db, err := initDatabase()
	if err != nil {
		return nil, err
	}
	controllers.SetDB(db)
	if err := autoMigrate(db); err != nil {
		return nil, err
	}
	ensureIndexes(db)
	seedData(db)
	if username != "" && password != "" {
		hashedPwd, err := utils.HashPassword(password)
		if err != nil {
			return nil, err
		}
		db.Unscoped().Where("1 = 1").Delete(&models.Admin{})
		db.Create(&models.Admin{Username: username, Password: hashedPwd, Nickname: "超级管理员", Role: "admin", Status: 1})
	}
	seedInstallConfigs(db)
	return db, nil
}

func seedInstallConfigs(db *gorm.DB) {
	if config.AppConfig.Redis.Host != "" {
		setSysConfig(db, "redis_status", "1", "Redis开关")
		setSysConfig(db, "redis_host", config.AppConfig.Redis.Host, "Redis地址")
		setSysConfig(db, "redis_port", config.AppConfig.Redis.Port, "Redis端口")
		setSysConfig(db, "redis_password", config.AppConfig.Redis.Password, "Redis密码")
		setSysConfig(db, "redis_db", fmt.Sprintf("%d", config.AppConfig.Redis.DB), "Redis数据库")
	}
}

func setSysConfig(db *gorm.DB, key, value, desc string) {
	var cfg models.SysConfig
	if err := db.Where("`key` = ?", key).First(&cfg).Error; err == nil {
		db.Model(&cfg).Updates(map[string]interface{}{"value": value, "desc": desc})
	} else {
		db.Create(&models.SysConfig{Key: key, Value: value, Desc: desc})
	}
}

func initDatabase() (*gorm.DB, error) {
	dbConfig := config.AppConfig.Database

	var dialector gorm.Dialector
	if dbConfig.Type == "mysql" {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Name)
		dialector = mysql.Open(dsn)
	} else {
		dbFile := dbConfig.File
		if dbFile == "" {
			dbFile = "data/ai-cloud.db"
		}
		dialector = sqlite.Open(dbFile)
	}

	logMode := logger.Warn
	if config.AppConfig.Server.Mode != "release" {
		logMode = logger.Info
	}
	db, err := gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(logMode)})
	if err != nil {
		return nil, err
	}

	sqlDB, _ := db.DB()
	if sqlDB != nil {
		sqlDB.SetMaxIdleConns(50)
		sqlDB.SetMaxOpenConns(500)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	}

	return db, nil
}

func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Admin{},
		&models.Channel{},
		&models.ModelCategory{},
		&models.Model{},
		&models.ZhanZhang{},
		&models.RechargeRecord{},
		&models.RechargePackage{},
		&models.DailyGiftLog{},
		&models.TokenLog{},
		&models.BalanceLog{},
		&models.APIRequestLog{},
		&models.ClientHeartbeat{},
		&models.SysConfig{},
		&models.CustomModel{},
		&models.Announcement{},
		&models.DomainChangeLog{},
		&models.OperationLog{},
		&models.ImageGenerationTask{},
		&models.ModelTaskLog{},
		&models.PayConfig{},
	)
}

func ensureIndexes(db *gorm.DB) {
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_recharge_records_zz_status_created ON recharge_records (zz_id, pay_status, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_recharge_records_pay_time ON recharge_records (pay_time)",
		"CREATE INDEX IF NOT EXISTS idx_token_logs_zz_created ON token_logs (zz_id, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_token_logs_model_created ON token_logs (model_id, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_balance_logs_zz_created ON balance_logs (zz_id, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_balance_logs_action_created ON balance_logs (action, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_api_request_logs_channel_created ON api_request_logs (channel_id, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_client_heartbeats_last_seen ON client_heartbeats (last_seen_at)",
		"CREATE INDEX IF NOT EXISTS idx_operation_logs_created ON operation_logs (created_at)",
		"CREATE INDEX IF NOT EXISTS idx_image_tasks_zz_status_created ON image_generation_tasks (zz_id, status, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_model_task_logs_zz_status_created ON model_task_logs (zz_id, status, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_model_task_logs_function_created ON model_task_logs (function, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_model_task_logs_model_created ON model_task_logs (model_id, created_at)",
	}
	for _, sql := range indexes {
		if err := db.Exec(sql).Error; err != nil {
			log.Printf("创建索引失败: %v", err)
		}
	}
}

func seedData(db *gorm.DB) {
	var count int64
	db.Model(&models.ModelCategory{}).Count(&count)
	if count == 0 {
		categories := []models.ModelCategory{
			{Name: "聊天对话模型", Code: "chat", Sort: 1},
			{Name: "图片生成模型", Code: "image", Sort: 2},
			{Name: "视频生成模型", Code: "video", Sort: 3},
		}
		for _, cat := range categories {
			db.Create(&cat)
		}
		log.Println("已初始化模型分类")
	}

	db.Model(&models.RechargePackage{}).Count(&count)
	if count == 0 {
		packages := []models.RechargePackage{
			{Name: "余额体验包", Amount: 10, Balance: 10, Status: 1, Sort: 1, Description: "充值10元到账10元余额"},
			{Name: "视频组合包", Amount: 10, VideoCount: 50, ChatTokens: 10, Status: 1, Sort: 2, Description: "10元赠送视频次数50和Token10"},
			{Name: "Token赠送包", Amount: 100, Balance: 100, ChatTokens: 1000, Status: 1, Sort: 3, Description: "充值100元到账100元余额并送Token1000"},
		}
		for _, pkg := range packages {
			db.Create(&pkg)
		}
		log.Println("已初始化充值套餐")
	}

	defaultConfigs := []models.SysConfig{
		{Key: "monthly_fee", Value: "99", Desc: "自定义模型月租费(元)"},
		{Key: "auth_upgrade_price", Value: "399", Desc: "站长付费授权版价格(元/年)"},
		{Key: "custom_model_expired_notice", Value: "自定义会员已到期，请续费后继续使用自定义模型功能。", Desc: "自定义模型到期提示"},
		{Key: "chat_token_ratio", Value: "1:10000", Desc: "聊天Token充值比例(元:Token)"},
		{Key: "image_count_ratio", Value: "1:10", Desc: "图片次数充值比例(元:张)"},
		{Key: "video_count_ratio", Value: "1:5", Desc: "视频条数充值比例(元:条)"},
		{Key: "monthly_fee_warn_days", Value: "3", Desc: "月租过期前提醒天数"},
		{Key: "register_email_verify", Value: "0", Desc: "注册邮箱验证开关"},
		{Key: "domain_verify_status", Value: "1", Desc: "授权域名验证开关"},
		{Key: "register_gift_chat_tokens", Value: "10000", Desc: "新用户赠送聊天Token"},
		{Key: "register_gift_image_count", Value: "10", Desc: "新用户赠送图片次数"},
		{Key: "register_gift_video_count", Value: "5", Desc: "新用户赠送视频次数"},
		{Key: "register_gift_balance", Value: "0", Desc: "新用户赠送余额"},
		{Key: "daily_gift_status", Value: "0", Desc: "每日赠送开关"},
		{Key: "daily_gift_chat_tokens", Value: "0", Desc: "每日赠送聊天Token"},
		{Key: "daily_gift_image_count", Value: "0", Desc: "每日赠送图片次数"},
		{Key: "daily_gift_video_count", Value: "0", Desc: "每日赠送视频次数"},
		{Key: "daily_gift_last_date", Value: "", Desc: "每日赠送最后发放日期"},
		{Key: "unpaid_order_timeout_minutes", Value: "30", Desc: "未支付订单超时取消分钟数"},
		{Key: "redis_status", Value: "0", Desc: "Redis开关"},
		{Key: "redis_host", Value: "127.0.0.1", Desc: "Redis地址"},
		{Key: "redis_port", Value: "6379", Desc: "Redis端口"},
		{Key: "redis_password", Value: "", Desc: "Redis密码"},
		{Key: "redis_db", Value: "0", Desc: "Redis数据库"},
		{Key: "zz_concurrency_limit", Value: "5", Desc: "单站长最大并发"},
		{Key: "api_key_rate_per_minute", Value: "120", Desc: "单API Key每分钟请求数"},
		{Key: "login_fail_limit", Value: "10", Desc: "10分钟内登录失败限制次数"},
		{Key: "log_retention_days", Value: "90", Desc: "日志保留天数"},
		{Key: "log_cleanup_interval_hours", Value: "24", Desc: "日志清理间隔小时"},
		{Key: "log_cleanup_batch_size", Value: "1000", Desc: "日志清理批大小"},
		{Key: "log_archive_enabled", Value: "0", Desc: "日志清理前归档开关"},
		{Key: "log_archive_dir", Value: "data/archives", Desc: "日志归档目录"},
		{Key: "monitor_failed_tasks_per_hour", Value: "20", Desc: "监控告警:每小时失败任务阈值"},
		{Key: "monitor_running_tasks", Value: "100", Desc: "监控告警:运行/排队任务阈值"},
		{Key: "model_task_workers", Value: "3", Desc: "模型异步任务Worker数量"},
		{Key: "task_stuck_minutes", Value: "30", Desc: "任务卡住判定分钟数"},
		{Key: "image_task_refresh_timeout", Value: "600", Desc: "图片任务查询上游超时秒数"},
		{Key: "video_task_refresh_timeout", Value: "600", Desc: "视频任务查询上游超时秒数"},
		{Key: "cloud_api_status", Value: "1", Desc: "云端接口开关"},
		{Key: "cloud_maintenance_message", Value: "云端维护中，请稍后再试。", Desc: "云端维护提示"},
		{Key: "models_updated_at", Value: "", Desc: "模型列表更新时间戳"},
		{Key: "suggested_markup_rate", Value: "1.3", Desc: "站长客户端建议售卖倍率"},
		{Key: "upstream_cost_rate", Value: "0", Desc: "上游成本比例(0-1)，用于利润估算"},
		{Key: "client_latest_version", Value: "1.0.0", Desc: "站长客户端最新版本"},
		{Key: "client_min_version", Value: "1.0.0", Desc: "站长客户端最低兼容版本"},
		{Key: "client_download_url", Value: "", Desc: "站长客户端下载地址"},
		{Key: "client_force_update", Value: "0", Desc: "站长客户端是否强制更新"},
		{Key: "client_update_notes", Value: "", Desc: "站长客户端更新说明"},
		{Key: "official_input_price", Value: "20", Desc: "官方模型输入价格(元/百万Token)"},
		{Key: "official_output_price", Value: "10", Desc: "官方模型输出价格(元/百万Token)"},
		{Key: "official_cache_price", Value: "10", Desc: "官方模型缓存价格(元/百万Token)"},
		{Key: "official_image_price", Value: "0.05", Desc: "官方模型图片价格(元/张)"},
		{Key: "official_video_price", Value: "0.2", Desc: "官方模型视频价格(元/条)"},
		{Key: "pay_gateway", Value: "https://mzf.jzmohe.com/submit.php", Desc: "支付接口地址"},
		{Key: "pay_pid", Value: "", Desc: "支付商户ID(PID)"},
		{Key: "pay_key", Value: "", Desc: "支付商户密钥(Key)"},
		{Key: "pay_status", Value: "1", Desc: "在线支付总开关"},
		{Key: "pay_alipay_status", Value: "1", Desc: "支付宝支付开关"},
		{Key: "pay_wxpay_status", Value: "1", Desc: "微信支付开关"},
		{Key: "smtp_host", Value: "", Desc: "SMTP服务器"},
		{Key: "smtp_port", Value: "465", Desc: "SMTP端口"},
		{Key: "smtp_email", Value: "", Desc: "SMTP发件邮箱"},
		{Key: "smtp_from_name", Value: "AI Cloud", Desc: "SMTP发件人昵称"},
		{Key: "smtp_password", Value: "", Desc: "SMTP邮箱密码"},
		{Key: "balance_warn_threshold", Value: "1", Desc: "余额不足提醒阈值"},
		{Key: "chat_token_warn_threshold", Value: "1000", Desc: "Token不足提醒阈值"},
		{Key: "image_count_warn_threshold", Value: "1", Desc: "图片次数不足提醒阈值"},
		{Key: "video_count_warn_threshold", Value: "1", Desc: "视频次数不足提醒阈值"},
		{Key: "mail_tpl_monthly_fee", Value: defaultMailTemplate("月租到期提醒", "您的自定义模型月租将于 {{expire_time}} 到期，剩余 {{days_left}} 天。请及时续费，以免影响自定义模型请求。"), Desc: "月租提醒邮件模板"},
		{Key: "mail_tpl_balance", Value: defaultMailTemplate("余额不足提醒", "您的账户余额为 {{balance}} 元，已低于安全阈值 {{threshold}} 元。{{reason}}"), Desc: "余额提醒邮件模板"},
		{Key: "mail_tpl_quota", Value: defaultMailTemplate("额度不足提醒", "您的模型额度不足或低于安全阈值。当前 Token: {{chat_tokens}}，图片: {{image_count}}，视频: {{video_count}}。{{reason}}"), Desc: "额度提醒邮件模板"},
	}
	for _, cfg := range defaultConfigs {
		var existing models.SysConfig
		if db.Where("`key` = ?", cfg.Key).First(&existing).Error != nil {
			db.Create(&cfg)
		}
	}
	log.Println("已检查系统配置")

	log.Println("数据库迁移完成")
}

func defaultMailTemplate(title, content string) string {
	return `<div style="max-width:640px;margin:0 auto;padding:28px;background:#f6f8fb;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Arial,sans-serif;color:#1f2937;">
  <div style="background:#ffffff;border-radius:16px;overflow:hidden;box-shadow:0 10px 30px rgba(15,23,42,.08);">
    <div style="padding:22px 28px;background:linear-gradient(135deg,#2563eb,#7c3aed);color:#fff;">
      <div style="font-size:13px;opacity:.85;letter-spacing:.08em;text-transform:uppercase;">AI Cloud</div>
      <h2 style="margin:8px 0 0;font-size:22px;line-height:1.35;">` + title + `</h2>
    </div>
    <div style="padding:28px;font-size:15px;line-height:1.8;">
      <p style="margin:0 0 16px;">您好，{{username}}</p>
      <p style="margin:0;">` + content + `</p>
      <div style="margin-top:24px;padding:14px 16px;background:#f8fafc;border:1px solid #e5e7eb;border-radius:12px;color:#64748b;font-size:13px;">此邮件由系统在您触发相关服务时自动发送，请勿直接回复。</div>
    </div>
  </div>
</div>`
}
