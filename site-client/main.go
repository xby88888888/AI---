package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	mysql "github.com/go-sql-driver/mysql"
)

type AppConfig struct {
	Installed        bool           `json:"installed"`
	CloudBaseURL     string         `json:"cloud_base_url"`
	PID              string         `json:"pid"`
	APIKey           string         `json:"api_key"`
	AuthCode         string         `json:"auth_code"`
	LicenseToken     string         `json:"license_token"`
	LicenseExpAt     int64          `json:"license_exp_at"`
	AuthExpireAt     int64          `json:"auth_expire_at"`
	AuthVersion      string         `json:"auth_version"`
	MonthlyFeeExpAt  int64          `json:"monthly_fee_exp_at"`
	MonthlyFeeActive bool           `json:"monthly_fee_active"`
	SiteDomain       string         `json:"site_domain"`
	SiteURL          string         `json:"site_url"`
	AdminUser        string         `json:"admin_user"`
	AdminPass        string         `json:"admin_pass"`
	MySQLDSN         string         `json:"mysql_dsn"`
	MySQLHost        string         `json:"mysql_host"`
	MySQLPort        int            `json:"mysql_port"`
	MySQLDatabase    string         `json:"mysql_database"`
	MySQLUser        string         `json:"mysql_user"`
	MySQLPass        string         `json:"mysql_pass"`
	Models           []LocalModel   `json:"models"`
	Users            []ClientUser   `json:"users"`
	Packages         []UserPackage  `json:"packages"`
	PaySettings      PaySettings    `json:"pay_settings"`
	PayOrders        []PayOrder     `json:"pay_orders"`
	AssetFlows       []AssetFlow    `json:"asset_flows"`
	AdminLogs        []AdminLog     `json:"admin_logs"`
	Notifications    []Notification `json:"notifications"`
	Works            []UserWork     `json:"works"`
	Logs             []UsageLog     `json:"logs"`
	SiteSettings     SiteSettings   `json:"site_settings"`
	UpdatedAt        string         `json:"updated_at"`
}

type RuntimeConfig struct {
	Server struct {
		Port string `json:"port"`
		Mode string `json:"mode"`
	} `json:"server"`
	Database struct {
		Type     string `json:"type"`
		Host     string `json:"host"`
		Port     string `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		Name     string `json:"name"`
		File     string `json:"file"`
	} `json:"database"`
	JWT struct {
		Secret     string `json:"secret"`
		ExpireHour int    `json:"expire_hour"`
	} `json:"jwt"`
	Redis struct {
		Host     string `json:"host"`
		Port     string `json:"port"`
		Password string `json:"password"`
		DB       int    `json:"db"`
	} `json:"redis"`
}

type ClientUser struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	Nickname    string  `json:"nickname"`
	Email       string  `json:"email"`
	Password    string  `json:"password,omitempty"`
	Balance     float64 `json:"balance"`
	Diamonds    int64   `json:"diamonds"`
	VIPExpireAt string  `json:"vip_expire_at"`
	Status      int     `json:"status"`
	CreatedAt   string  `json:"created_at"`
}

type UserPackage struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	Balance       float64 `json:"balance"`
	Diamonds      int64   `json:"diamonds"`
	PackageType   string  `json:"package_type"`
	Days          int     `json:"days"`
	DailyFree     int64   `json:"daily_free"`
	ModelDiscount float64 `json:"model_discount"`
	Status        int     `json:"status"`
	CreatedAt     string  `json:"created_at"`
}

type PaySettings struct {
	Enabled       bool   `json:"enabled"`
	Gateway       string `json:"gateway"`
	PID           string `json:"pid"`
	Key           string `json:"key"`
	AlipayEnabled bool   `json:"alipay_enabled"`
	WxpayEnabled  bool   `json:"wxpay_enabled"`
	SiteName      string `json:"site_name"`
}

type PayOrder struct {
	ID          string  `json:"id"`
	OrderNo     string  `json:"order_no"`
	UserID      string  `json:"user_id"`
	Username    string  `json:"username"`
	PackageID   string  `json:"package_id"`
	PackageName string  `json:"package_name"`
	Amount      float64 `json:"amount"`
	Balance     float64 `json:"balance"`
	Diamonds    int64   `json:"diamonds"`
	PayMethod   string  `json:"pay_method"`
	PayStatus   int     `json:"pay_status"`
	PayTime     string  `json:"pay_time"`
	CreatedAt   string  `json:"created_at"`
}

type AssetFlow struct {
	ID            string  `json:"id"`
	UserID        string  `json:"user_id"`
	Username      string  `json:"username"`
	Type          string  `json:"type"`
	Scene         string  `json:"scene"`
	BalanceDelta  float64 `json:"balance_delta"`
	DiamondsDelta int64   `json:"diamonds_delta"`
	BalanceAfter  float64 `json:"balance_after"`
	DiamondsAfter int64   `json:"diamonds_after"`
	RefID         string  `json:"ref_id"`
	Remark        string  `json:"remark"`
	CreatedAt     string  `json:"created_at"`
}

type AdminLog struct {
	ID        string `json:"id"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Remark    string `json:"remark"`
	IP        string `json:"ip"`
	CreatedAt string `json:"created_at"`
}

type Notification struct {
	ID        string `json:"id"`
	Level     string `json:"level"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Read      bool   `json:"read"`
	CreatedAt string `json:"created_at"`
}

type UserWork struct {
	ID        string   `json:"id"`
	UserID    string   `json:"user_id"`
	Username  string   `json:"username"`
	LogID     string   `json:"log_id"`
	Type      string   `json:"type"`
	Title     string   `json:"title"`
	Prompt    string   `json:"prompt"`
	Media     []string `json:"media"`
	Public    bool     `json:"public"`
	Likes     int      `json:"likes"`
	CreatedAt string   `json:"created_at"`
}

type UsageLog struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	Username  string  `json:"username"`
	Type      string  `json:"type"`
	ModelName string  `json:"model_name"`
	TaskNo    string  `json:"task_no"`
	Status    string  `json:"status"`
	Amount    float64 `json:"amount"`
	Diamonds  int64   `json:"diamonds"`
	Tokens    int64   `json:"tokens"`
	Prompt    string  `json:"prompt"`
	Result    string  `json:"result"`
	Remark    string  `json:"remark"`
	CreatedAt string  `json:"created_at"`
	SyncedAt  string  `json:"synced_at"`
}

type SiteSettings struct {
	SiteName                 string  `json:"site_name"`
	LogoURL                  string  `json:"logo_url"`
	Announcement             string  `json:"announcement"`
	AboutTitle               string  `json:"about_title"`
	AboutContent             string  `json:"about_content"`
	H5Enabled                bool    `json:"h5_enabled"`
	RegisterEnabled          bool    `json:"register_enabled"`
	EmailRegisterEnabled     bool    `json:"email_register_enabled"`
	ForceLoginBrowse         bool    `json:"force_login_browse"`
	ThemeMode                string  `json:"theme_mode"`
	SMTPHost                 string  `json:"smtp_host"`
	SMTPPort                 int     `json:"smtp_port"`
	SMTPUser                 string  `json:"smtp_user"`
	SMTPPass                 string  `json:"smtp_pass"`
	SMTPFrom                 string  `json:"smtp_from"`
	PromptRewriteEnabled     bool    `json:"prompt_rewrite_enabled"`
	PromptRewriteModelID     uint    `json:"prompt_rewrite_model_id"`
	PromptRewriteModelSource string  `json:"prompt_rewrite_model_source"`
	PromptRewriteModelName   string  `json:"prompt_rewrite_model_name"`
	PromptRewriteBilling     string  `json:"prompt_rewrite_billing"`
	PromptRewriteDiamonds    int64   `json:"prompt_rewrite_diamonds"`
	PromptRewriteInputPrice  float64 `json:"prompt_rewrite_input_price"`
	PromptRewriteOutputPrice float64 `json:"prompt_rewrite_output_price"`
	PromptRewriteCachePrice  float64 `json:"prompt_rewrite_cache_price"`
	ChatEmptyTitle           string  `json:"chat_empty_title"`
	ChatEmptySubtitle        string  `json:"chat_empty_subtitle"`
	TaskAutoFixEnabled       bool    `json:"task_auto_fix_enabled"`
	ImageTaskTimeoutMinutes  int     `json:"image_task_timeout_minutes"`
	VideoTaskTimeoutMinutes  int     `json:"video_task_timeout_minutes"`
	TaskSyncIntervalSeconds  int     `json:"task_sync_interval_seconds"`
	SignupBonusBalance       float64 `json:"signup_bonus_balance"`
	SignupBonusDiamonds      int64   `json:"signup_bonus_diamonds"`
	DailyFreeEnabled         bool    `json:"daily_free_enabled"`
	SensitiveWords           string  `json:"sensitive_words"`
	UserRateLimitPerMinute   int     `json:"user_rate_limit_per_minute"`
	BackupEnabled            bool    `json:"backup_enabled"`
}

type LocalModel struct {
	ID                  uint     `json:"id"`
	Source              string   `json:"source"`
	Name                string   `json:"name"`
	LocalName           string   `json:"local_name"`
	ModelName           string   `json:"model_name"`
	Description         string   `json:"description"`
	LocalDescription    string   `json:"local_description"`
	Function            string   `json:"function"`
	Category            string   `json:"category"`
	LocalGroup          string   `json:"local_group"`
	Available           bool     `json:"available"`
	Visible             bool     `json:"visible"`
	Hidden              bool     `json:"hidden"`
	UnavailableReason   string   `json:"unavailable_reason"`
	MaxTokens           int      `json:"max_tokens"`
	CostInputPrice      float64  `json:"cost_input_price"`
	CostOutputPrice     float64  `json:"cost_output_price"`
	CostCachePrice      float64  `json:"cost_cache_price"`
	CostImagePrice      float64  `json:"cost_image_price"`
	CostVideoPrice      float64  `json:"cost_video_price"`
	SellInputPrice      float64  `json:"sell_input_price"`
	SellOutputPrice     float64  `json:"sell_output_price"`
	SellCachePrice      float64  `json:"sell_cache_price"`
	SellImagePrice      float64  `json:"sell_image_price"`
	SellVideoPrice      float64  `json:"sell_video_price"`
	ImageDiamonds       int64    `json:"image_diamonds"`
	VideoDiamonds       int64    `json:"video_diamonds"`
	EnabledAbilities    []string `json:"enabled_abilities"`
	SupportReference    bool     `json:"support_reference"`
	MaxReferenceImages  int      `json:"max_reference_images"`
	SupportedSizes      string   `json:"supported_sizes"`
	SupportedDurations  string   `json:"supported_durations"`
	Recommend           bool     `json:"recommend"`
	SortOrder           int      `json:"sort_order"`
	Tags                string   `json:"tags"`
	VIPOnly             bool     `json:"vip_only"`
	NewUserVisible      bool     `json:"new_user_visible"`
	SuggestedMarkupRate float64  `json:"suggested_markup_rate"`
	PriceType           string   `json:"price_type"`
}

type Store struct {
	mu     sync.Mutex
	config AppConfig
}

type CloudResp struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type CloudStatus struct {
	Status    string `json:"status"`
	Connected bool   `json:"connected"`
	LatencyMS int64  `json:"latency_ms"`
	PID       string `json:"pid"`
	Domain    string `json:"domain"`
	Account   struct {
		Balance    float64 `json:"balance"`
		ChatTokens int64   `json:"chat_tokens"`
		ImageCount int64   `json:"image_count"`
		VideoCount int64   `json:"video_count"`
	} `json:"account"`
	CloudAPI struct {
		Maintenance bool   `json:"maintenance"`
		Message     string `json:"message"`
	} `json:"cloud_api"`
}

var store *Store
var bizDB *sql.DB
var recordSyncMu sync.Mutex
var sessions = struct {
	sync.Mutex
	items map[string]time.Time
}{items: map[string]time.Time{}}

//go:embed frontend/dist
var frontendFiles embed.FS

func main() {
	port := flag.String("port", "8090", "listen port")
	configPath := flag.String("config", "config.json", "runtime config path")
	flag.Parse()
	runtimeCfg := loadRuntimeConfig(*configPath)
	if runtimeCfg.Server.Port != "" && *port == "8090" {
		*port = runtimeCfg.Server.Port
	}

	var err error
	store, err = NewStore(runtimeCfg)
	if err != nil {
		log.Fatal(err)
	}
	if bizDB == nil {
		log.Printf("MySQL 未配置，等待在线安装写入数据库")
	}
	go startRecordSyncLoop()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/install/status", handleInstallStatus)
	mux.HandleFunc("/api/install", handleInstall)
	mux.HandleFunc("/api/login", handleLogin)
	mux.HandleFunc("/api/logout", handleLogout)
	mux.HandleFunc("/api/config", auth(handleConfig))
	mux.HandleFunc("/api/cloud-config", auth(handleCloudConfigOnly))
	mux.HandleFunc("/api/cloud/verify", auth(handleCloudVerify))
	mux.HandleFunc("/api/debug/cloud-connect", auth(handleDebugCloudConnect))
	mux.HandleFunc("/api/cloud/status", auth(handleCloudStatus))
	mux.HandleFunc("/api/permissions", auth(handlePermissions))
	mux.HandleFunc("/api/cloud/heartbeat", auth(cloudConfigured(handleHeartbeat)))
	mux.HandleFunc("/api/cloud/models/sync", auth(cloudConfigured(handleSyncModels)))
	mux.HandleFunc("/api/models", auth(handleModels))
	mux.HandleFunc("/api/models/pricing", auth(handleModelPricing))
	mux.HandleFunc("/api/users", auth(handleUsers))
	mux.HandleFunc("/api/users/", auth(handleUserAction))
	mux.HandleFunc("/api/packages", auth(handlePackages))
	mux.HandleFunc("/api/packages/", auth(handlePackageAction))
	mux.HandleFunc("/api/pay/settings", auth(handlePaySettings))
	mux.HandleFunc("/api/pay/orders", auth(handlePayOrders))
	mux.HandleFunc("/api/h5/pay/create", handleH5PayCreate)
	mux.HandleFunc("/api/payment/notify", handlePayNotify)
	mux.HandleFunc("/api/payment/return", handlePayReturn)
	mux.HandleFunc("/api/logs", auth(handleLocalLogs))
	mux.HandleFunc("/api/asset-flows", auth(handleAssetFlows))
	mux.HandleFunc("/api/admin-logs", auth(handleAdminLogs))
	mux.HandleFunc("/api/notifications", auth(handleNotifications))
	mux.HandleFunc("/api/ops/inspect-tasks", auth(handleInspectTasks))
	mux.HandleFunc("/api/ops/pay-orders/repair", auth(handleRepairPayOrder))
	mux.HandleFunc("/api/ops/backup/export", auth(handleBackupExport))
	mux.HandleFunc("/api/ops/backup/import", auth(handleBackupImport))
	mux.HandleFunc("/api/site-settings", auth(handleSiteSettings))
	mux.HandleFunc("/api/h5/config", handleH5Config)
	mux.HandleFunc("/api/h5/auth/register", handleH5Register)
	mux.HandleFunc("/api/h5/auth/login", handleH5Login)
	mux.HandleFunc("/api/h5/auth/email-code", handleH5EmailCode)
	mux.HandleFunc("/api/h5/prompt/rewrite", handleH5PromptRewrite)
	mux.HandleFunc("/api/h5/profile", handleH5Profile)
	mux.HandleFunc("/api/h5/users", handleH5Users)
	mux.HandleFunc("/api/h5/packages", handleH5Packages)
	mux.HandleFunc("/api/h5/models", handleH5Models)
	mux.HandleFunc("/api/h5/call", handleH5Call)
	mux.HandleFunc("/api/h5/chat/stream", handleH5ChatStream)
	mux.HandleFunc("/api/h5/tasks/", handleH5Task)
	mux.HandleFunc("/api/h5/client-tasks/", handleH5ClientTask)
	mux.HandleFunc("/api/h5/records", handleH5Records)
	mux.HandleFunc("/api/h5/records/", handleH5RecordDetail)
	mux.HandleFunc("/api/h5/asset-flows", handleH5AssetFlows)
	mux.HandleFunc("/api/h5/works", handleH5Works)
	mux.HandleFunc("/api/h5/works/", handleH5WorkAction)
	mux.HandleFunc("/api/dashboard", auth(handleDashboard))
	mux.HandleFunc("/", serveWeb)

	addr := ":" + *port
	log.Printf("AI Cloud 站长客户端后台启动: http://127.0.0.1%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func NewStore(runtimeCfg RuntimeConfig) (*Store, error) {
	s := &Store{config: AppConfig{AdminUser: "admin", AuthCode: os.Getenv("AI_CLOUD_AUTH_CODE")}}
	dsn := strings.TrimSpace(firstString(os.Getenv("AI_CLOUD_ZZ_MYSQL_DSN"), mysqlDSNFromRuntime(runtimeCfg), readBootstrapDSN()))
	if dsn != "" {
		db, err := openBizDBWithDSN(dsn)
		if err != nil {
			log.Printf("MySQL连接失败，请重新安装或检查 data/mysql.dsn: %v", err)
		} else {
			bizDB = db
			if cfg, ok := loadNormalizedConfigFromDB(db); ok {
				s.config = cfg
			}
		}
	}
	if s.config.AuthCode == "" {
		s.config.AuthCode = os.Getenv("AI_CLOUD_AUTH_CODE")
	}
	if s.config.SiteSettings.SiteName == "" {
		s.config.SiteSettings = SiteSettings{SiteName: "AI Cloud H5", H5Enabled: true, RegisterEnabled: true}
	}
	applyDefaultSettings(&s.config)
	return s, nil
}

func loadRuntimeConfig(filePath string) RuntimeConfig {
	var cfg RuntimeConfig
	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		filePath = "config.json"
	}
	b, err := os.ReadFile(filePath)
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(b, &cfg)
	return cfg
}

func mysqlDSNFromRuntime(cfg RuntimeConfig) string {
	if strings.ToLower(strings.TrimSpace(cfg.Database.Type)) != "mysql" {
		return ""
	}
	port, _ := strconv.Atoi(firstString(cfg.Database.Port, "3306"))
	app := AppConfig{MySQLHost: firstString(cfg.Database.Host, "127.0.0.1"), MySQLPort: port, MySQLDatabase: cfg.Database.Name, MySQLUser: cfg.Database.User, MySQLPass: cfg.Database.Password}
	return mysqlDSNFromConfig(app)
}

func applyDefaultSettings(c *AppConfig) {
	if c.SiteSettings.SiteName == "" {
		c.SiteSettings.SiteName = "AI Cloud H5"
	}
	if c.SiteSettings.AboutTitle == "" {
		c.SiteSettings.AboutTitle = "关于我们"
	}
	if c.SiteSettings.TaskSyncIntervalSeconds <= 0 {
		c.SiteSettings.TaskSyncIntervalSeconds = 3
	}
	if c.SiteSettings.ImageTaskTimeoutMinutes <= 0 {
		c.SiteSettings.ImageTaskTimeoutMinutes = 15
	}
	if c.SiteSettings.VideoTaskTimeoutMinutes <= 0 {
		c.SiteSettings.VideoTaskTimeoutMinutes = 30
	}
	if c.SiteSettings.UserRateLimitPerMinute <= 0 {
		c.SiteSettings.UserRateLimitPerMinute = 20
	}
	if !c.SiteSettings.H5Enabled && !c.Installed {
		c.SiteSettings.H5Enabled = true
	}
	if !c.SiteSettings.RegisterEnabled && !c.Installed {
		c.SiteSettings.RegisterEnabled = true
	}
}

func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	if bizDB == nil {
		return fmt.Errorf("MySQL未连接，数据未写入数据库")
	}
	return saveConfigToDB(bizDB, s.config)
}

func (s *Store) Get() AppConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config
}

func (s *Store) Update(fn func(*AppConfig)) error {
	s.mu.Lock()
	fn(&s.config)
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		log.Printf("保存配置到MySQL失败: %v", err)
		return err
	}
	return nil
}

func updateCloudConfigOnly(fn func(*AppConfig)) error {
	store.mu.Lock()
	fn(&store.config)
	store.config.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	cfg := store.config
	store.mu.Unlock()
	if bizDB == nil {
		return fmt.Errorf("MySQL未连接，数据未写入数据库")
	}
	if _, err := bizDB.Exec(`INSERT INTO system_settings(id, installed, admin_user, admin_pass, updated_at) VALUES(1,?,?,?,NOW()) ON DUPLICATE KEY UPDATE installed=VALUES(installed), admin_user=VALUES(admin_user), admin_pass=VALUES(admin_pass), updated_at=NOW()`, boolInt(cfg.Installed), cfg.AdminUser, cfg.AdminPass); err != nil {
		return fmt.Errorf("保存system_settings失败: %w", err)
	}
	if _, err := bizDB.Exec(`INSERT INTO cloud_settings(id, cloud_base_url, pid, api_key, auth_code, license_token, license_exp_at, auth_expire_at, auth_version, monthly_fee_exp_at, monthly_fee_active, site_domain, site_url, updated_at) VALUES(1,?,?,?,?,?,?,?,?,?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE cloud_base_url=VALUES(cloud_base_url), pid=VALUES(pid), api_key=VALUES(api_key), auth_code=VALUES(auth_code), license_token=VALUES(license_token), license_exp_at=VALUES(license_exp_at), auth_expire_at=VALUES(auth_expire_at), auth_version=VALUES(auth_version), monthly_fee_exp_at=VALUES(monthly_fee_exp_at), monthly_fee_active=VALUES(monthly_fee_active), site_domain=VALUES(site_domain), site_url=VALUES(site_url), updated_at=NOW()`, cfg.CloudBaseURL, cfg.PID, cfg.APIKey, cfg.AuthCode, cfg.LicenseToken, cfg.LicenseExpAt, cfg.AuthExpireAt, cfg.AuthVersion, cfg.MonthlyFeeExpAt, boolInt(cfg.MonthlyFeeActive), cfg.SiteDomain, cfg.SiteURL); err != nil {
		return fmt.Errorf("保存cloud_settings失败: %w", err)
	}
	return nil
}

func bootstrapDSNPath() string { return "data/mysql.dsn" }

func readBootstrapDSN() string {
	b, err := os.ReadFile(bootstrapDSNPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func writeBootstrapDSN(dsn string) error {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return fmt.Errorf("MySQL DSN 不能为空")
	}
	if err := os.MkdirAll("data", 0700); err != nil {
		return err
	}
	return os.WriteFile(bootstrapDSNPath(), []byte(dsn), 0600)
}

func openBizDB() (*sql.DB, error) {
	dsn := strings.TrimSpace(firstString(os.Getenv("AI_CLOUD_ZZ_MYSQL_DSN"), readBootstrapDSN()))
	if dsn == "" {
		return nil, fmt.Errorf("MySQL DSN 未配置")
	}
	return openBizDBWithDSN(dsn)
}

func openBizDBWithDSN(dsn string) (*sql.DB, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, fmt.Errorf("MySQL DSN 未配置")
	}
	db, err := sql.Open("mysql", normalizeMySQLDSN(dsn))
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS system_settings (id TINYINT PRIMARY KEY, installed TINYINT NOT NULL DEFAULT 0, admin_user VARCHAR(64), admin_pass VARCHAR(255), updated_at DATETIME) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS cloud_settings (id TINYINT PRIMARY KEY, cloud_base_url VARCHAR(255), pid VARCHAR(128), api_key VARCHAR(255), auth_code VARCHAR(255), license_token TEXT, license_exp_at BIGINT, auth_expire_at BIGINT, auth_version VARCHAR(32), monthly_fee_exp_at BIGINT, monthly_fee_active TINYINT, site_domain VARCHAR(255), site_url VARCHAR(255), updated_at DATETIME) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS site_settings (id TINYINT PRIMARY KEY, site_name VARCHAR(128), logo_url VARCHAR(500), announcement TEXT, about_title VARCHAR(128), about_content TEXT, h5_enabled TINYINT, register_enabled TINYINT, email_register_enabled TINYINT, force_login_browse TINYINT, theme_mode VARCHAR(32), smtp_host VARCHAR(255), smtp_port INT, smtp_user VARCHAR(255), smtp_pass VARCHAR(255), smtp_from VARCHAR(255), prompt_rewrite_enabled TINYINT, prompt_rewrite_model_id BIGINT, prompt_rewrite_model_source VARCHAR(32), prompt_rewrite_model_name VARCHAR(255), prompt_rewrite_billing VARCHAR(32), prompt_rewrite_diamonds BIGINT, prompt_rewrite_input_price DECIMAL(18,6), prompt_rewrite_output_price DECIMAL(18,6), prompt_rewrite_cache_price DECIMAL(18,6), chat_empty_title VARCHAR(255), chat_empty_subtitle VARCHAR(500), task_auto_fix_enabled TINYINT, image_task_timeout_minutes INT, video_task_timeout_minutes INT, task_sync_interval_seconds INT, signup_bonus_balance DECIMAL(18,6), signup_bonus_diamonds BIGINT, daily_free_enabled TINYINT, sensitive_words TEXT, user_rate_limit_per_minute INT, backup_enabled TINYINT, updated_at DATETIME) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS pay_settings (id TINYINT PRIMARY KEY, enabled TINYINT, gateway VARCHAR(500), pid VARCHAR(128), pay_key VARCHAR(255), alipay_enabled TINYINT, wxpay_enabled TINYINT, site_name VARCHAR(128), updated_at DATETIME) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS local_models (row_key VARCHAR(255) PRIMARY KEY, id BIGINT, source VARCHAR(32), name VARCHAR(255), local_name VARCHAR(255), model_name VARCHAR(255), description TEXT, local_description TEXT, function VARCHAR(32), category VARCHAR(128), local_group VARCHAR(128), available TINYINT, visible TINYINT, hidden TINYINT, unavailable_reason TEXT, max_tokens INT, cost_input_price DECIMAL(18,6), cost_output_price DECIMAL(18,6), cost_cache_price DECIMAL(18,6), cost_image_price DECIMAL(18,6), cost_video_price DECIMAL(18,6), sell_input_price DECIMAL(18,6), sell_output_price DECIMAL(18,6), sell_cache_price DECIMAL(18,6), sell_image_price DECIMAL(18,6), sell_video_price DECIMAL(18,6), image_diamonds BIGINT, video_diamonds BIGINT, enabled_abilities_json TEXT, support_reference TINYINT, max_reference_images INT, supported_sizes VARCHAR(512), supported_durations VARCHAR(256), recommend TINYINT, sort_order INT, tags VARCHAR(255), vip_only TINYINT, new_user_visible TINYINT, suggested_markup_rate DECIMAL(18,6), price_type VARCHAR(32), updated_at DATETIME, INDEX idx_local_models_function_visible(function, hidden, available), INDEX idx_local_models_sort(sort_order)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS client_users (id VARCHAR(64) PRIMARY KEY, username VARCHAR(128), nickname VARCHAR(128), email VARCHAR(255), password VARCHAR(255), balance DECIMAL(18,6), diamonds BIGINT, vip_expire_at DATETIME NULL, status TINYINT, created_at DATETIME, updated_at DATETIME, UNIQUE KEY uk_client_users_username(username), INDEX idx_client_users_status_created(status, created_at)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS user_packages (id VARCHAR(64) PRIMARY KEY, name VARCHAR(128), price DECIMAL(18,6), balance DECIMAL(18,6), diamonds BIGINT, package_type VARCHAR(32), days INT, daily_free BIGINT, model_discount DECIMAL(8,4), status TINYINT, created_at DATETIME, updated_at DATETIME, INDEX idx_user_packages_status(status)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS asset_flows (id VARCHAR(64) PRIMARY KEY, user_id VARCHAR(64), username VARCHAR(128), type VARCHAR(32), scene VARCHAR(64), balance_delta DECIMAL(18,6), diamonds_delta BIGINT, balance_after DECIMAL(18,6), diamonds_after BIGINT, ref_id VARCHAR(128), remark TEXT, created_at DATETIME, INDEX idx_asset_flows_user_time(user_id, created_at)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS pay_orders (id VARCHAR(64) PRIMARY KEY, order_no VARCHAR(64) UNIQUE, user_id VARCHAR(64), username VARCHAR(128), package_id VARCHAR(64), package_name VARCHAR(128), amount DECIMAL(18,6), balance DECIMAL(18,6), diamonds BIGINT, pay_method VARCHAR(32), pay_status TINYINT, pay_time DATETIME NULL, created_at DATETIME, INDEX idx_pay_orders_status_time(pay_status, created_at)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS usage_logs (id VARCHAR(64) PRIMARY KEY, user_id VARCHAR(64), username VARCHAR(128), type VARCHAR(32), model_name VARCHAR(255), task_no VARCHAR(128), status VARCHAR(32), amount DECIMAL(18,6), diamonds BIGINT, tokens BIGINT, prompt TEXT, result LONGTEXT, remark TEXT, created_at DATETIME, synced_at DATETIME NULL, INDEX idx_usage_logs_user_time(user_id, created_at), INDEX idx_usage_logs_status_time(status, created_at)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS works (id VARCHAR(64) PRIMARY KEY, user_id VARCHAR(64), username VARCHAR(128), log_id VARCHAR(64), type VARCHAR(32), title VARCHAR(255), prompt TEXT, media_json LONGTEXT, public TINYINT, likes INT, created_at DATETIME, INDEX idx_works_user_time(user_id, created_at)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS admin_logs (id VARCHAR(64) PRIMARY KEY, action VARCHAR(64), target VARCHAR(128), remark TEXT, ip VARCHAR(64), created_at DATETIME, INDEX idx_admin_logs_time(created_at)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	if err := ensureSiteSettingsColumns(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func ensureSiteSettingsColumns(db *sql.DB) error {
	columns := []struct {
		name string
		def  string
	}{
		{name: "about_title", def: "VARCHAR(128)"},
		{name: "about_content", def: "TEXT"},
	}
	for _, col := range columns {
		_, err := db.Exec(fmt.Sprintf("ALTER TABLE site_settings ADD COLUMN %s %s", col.name, col.def))
		if err != nil && !isDuplicateColumnError(err) {
			return fmt.Errorf("更新site_settings.%s失败: %w", col.name, err)
		}
	}
	return nil
}

func isDuplicateColumnError(err error) bool {
	mysqlErr, ok := err.(*mysql.MySQLError)
	return ok && mysqlErr.Number == 1060
}

func saveConfigToDB(db *sql.DB, cfg AppConfig) error {
	return saveNormalizedConfigToDB(db, cfg)
}

func loadNormalizedConfigFromDB(db *sql.DB) (AppConfig, bool) {
	var cfg AppConfig
	var installed int
	err := db.QueryRow(`SELECT installed, admin_user, admin_pass FROM system_settings WHERE id = 1`).Scan(&installed, &cfg.AdminUser, &cfg.AdminPass)
	if err != nil {
		return AppConfig{}, false
	}
	cfg.Installed = installed == 1
	_ = db.QueryRow(`SELECT cloud_base_url, pid, api_key, auth_code, license_token, license_exp_at, auth_expire_at, auth_version, monthly_fee_exp_at, monthly_fee_active, site_domain, site_url FROM cloud_settings WHERE id = 1`).Scan(&cfg.CloudBaseURL, &cfg.PID, &cfg.APIKey, &cfg.AuthCode, &cfg.LicenseToken, &cfg.LicenseExpAt, &cfg.AuthExpireAt, &cfg.AuthVersion, &cfg.MonthlyFeeExpAt, &cfg.MonthlyFeeActive, &cfg.SiteDomain, &cfg.SiteURL)
	_ = db.QueryRow(`SELECT site_name, logo_url, announcement, h5_enabled, register_enabled, email_register_enabled, force_login_browse, theme_mode, smtp_host, smtp_port, smtp_user, smtp_pass, smtp_from, prompt_rewrite_enabled, prompt_rewrite_model_id, prompt_rewrite_model_source, prompt_rewrite_model_name, prompt_rewrite_billing, prompt_rewrite_diamonds, prompt_rewrite_input_price, prompt_rewrite_output_price, prompt_rewrite_cache_price, chat_empty_title, chat_empty_subtitle, task_auto_fix_enabled, image_task_timeout_minutes, video_task_timeout_minutes, task_sync_interval_seconds, signup_bonus_balance, signup_bonus_diamonds, daily_free_enabled, sensitive_words, user_rate_limit_per_minute, backup_enabled FROM site_settings WHERE id = 1`).Scan(&cfg.SiteSettings.SiteName, &cfg.SiteSettings.LogoURL, &cfg.SiteSettings.Announcement, &cfg.SiteSettings.H5Enabled, &cfg.SiteSettings.RegisterEnabled, &cfg.SiteSettings.EmailRegisterEnabled, &cfg.SiteSettings.ForceLoginBrowse, &cfg.SiteSettings.ThemeMode, &cfg.SiteSettings.SMTPHost, &cfg.SiteSettings.SMTPPort, &cfg.SiteSettings.SMTPUser, &cfg.SiteSettings.SMTPPass, &cfg.SiteSettings.SMTPFrom, &cfg.SiteSettings.PromptRewriteEnabled, &cfg.SiteSettings.PromptRewriteModelID, &cfg.SiteSettings.PromptRewriteModelSource, &cfg.SiteSettings.PromptRewriteModelName, &cfg.SiteSettings.PromptRewriteBilling, &cfg.SiteSettings.PromptRewriteDiamonds, &cfg.SiteSettings.PromptRewriteInputPrice, &cfg.SiteSettings.PromptRewriteOutputPrice, &cfg.SiteSettings.PromptRewriteCachePrice, &cfg.SiteSettings.ChatEmptyTitle, &cfg.SiteSettings.ChatEmptySubtitle, &cfg.SiteSettings.TaskAutoFixEnabled, &cfg.SiteSettings.ImageTaskTimeoutMinutes, &cfg.SiteSettings.VideoTaskTimeoutMinutes, &cfg.SiteSettings.TaskSyncIntervalSeconds, &cfg.SiteSettings.SignupBonusBalance, &cfg.SiteSettings.SignupBonusDiamonds, &cfg.SiteSettings.DailyFreeEnabled, &cfg.SiteSettings.SensitiveWords, &cfg.SiteSettings.UserRateLimitPerMinute, &cfg.SiteSettings.BackupEnabled)
	_ = loadSiteAboutDB(db, &cfg.SiteSettings)
	_ = db.QueryRow(`SELECT enabled, gateway, pid, pay_key, alipay_enabled, wxpay_enabled, site_name FROM pay_settings WHERE id = 1`).Scan(&cfg.PaySettings.Enabled, &cfg.PaySettings.Gateway, &cfg.PaySettings.PID, &cfg.PaySettings.Key, &cfg.PaySettings.AlipayEnabled, &cfg.PaySettings.WxpayEnabled, &cfg.PaySettings.SiteName)
	cfg.Models = loadModelsDB(db)
	cfg.Users = loadUsersDB(db)
	cfg.Packages = loadPackagesDB(db)
	applyDefaultSettings(&cfg)
	return cfg, true
}

func saveNormalizedConfigToDB(db *sql.DB, cfg AppConfig) error {
	if db == nil {
		return fmt.Errorf("MySQL未连接，数据未写入数据库")
	}
	_, err := db.Exec(`INSERT INTO system_settings(id, installed, admin_user, admin_pass, updated_at) VALUES(1,?,?,?,NOW()) ON DUPLICATE KEY UPDATE installed=VALUES(installed), admin_user=VALUES(admin_user), admin_pass=VALUES(admin_pass), updated_at=NOW()`, boolInt(cfg.Installed), cfg.AdminUser, cfg.AdminPass)
	if err != nil {
		return fmt.Errorf("保存system_settings失败: %w", err)
	}
	_, err = db.Exec(`INSERT INTO cloud_settings(id, cloud_base_url, pid, api_key, auth_code, license_token, license_exp_at, auth_expire_at, auth_version, monthly_fee_exp_at, monthly_fee_active, site_domain, site_url, updated_at) VALUES(1,?,?,?,?,?,?,?,?,?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE cloud_base_url=VALUES(cloud_base_url), pid=VALUES(pid), api_key=VALUES(api_key), auth_code=VALUES(auth_code), license_token=VALUES(license_token), license_exp_at=VALUES(license_exp_at), auth_expire_at=VALUES(auth_expire_at), auth_version=VALUES(auth_version), monthly_fee_exp_at=VALUES(monthly_fee_exp_at), monthly_fee_active=VALUES(monthly_fee_active), site_domain=VALUES(site_domain), site_url=VALUES(site_url), updated_at=NOW()`, cfg.CloudBaseURL, cfg.PID, cfg.APIKey, cfg.AuthCode, cfg.LicenseToken, cfg.LicenseExpAt, cfg.AuthExpireAt, cfg.AuthVersion, cfg.MonthlyFeeExpAt, boolInt(cfg.MonthlyFeeActive), cfg.SiteDomain, cfg.SiteURL)
	if err != nil {
		return fmt.Errorf("保存cloud_settings失败: %w", err)
	}
	if err := saveSiteSettingsDB(db, cfg.SiteSettings); err != nil {
		return fmt.Errorf("保存site_settings失败: %w", err)
	}
	if err := saveSiteAboutDB(db, cfg.SiteSettings); err != nil {
		return fmt.Errorf("保存site_settings关于我们失败: %w", err)
	}
	_, err = db.Exec(`INSERT INTO pay_settings(id, enabled, gateway, pid, pay_key, alipay_enabled, wxpay_enabled, site_name, updated_at) VALUES(1,?,?,?,?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE enabled=VALUES(enabled), gateway=VALUES(gateway), pid=VALUES(pid), pay_key=VALUES(pay_key), alipay_enabled=VALUES(alipay_enabled), wxpay_enabled=VALUES(wxpay_enabled), site_name=VALUES(site_name), updated_at=NOW()`, boolInt(cfg.PaySettings.Enabled), cfg.PaySettings.Gateway, cfg.PaySettings.PID, cfg.PaySettings.Key, boolInt(cfg.PaySettings.AlipayEnabled), boolInt(cfg.PaySettings.WxpayEnabled), cfg.PaySettings.SiteName)
	if err != nil {
		return fmt.Errorf("保存pay_settings失败: %w", err)
	}
	for _, m := range cfg.Models {
		if err := upsertModelDB(db, m); err != nil {
			return fmt.Errorf("保存local_models失败: %w", err)
		}
	}
	for _, u := range cfg.Users {
		if err := upsertUserDB(db, u); err != nil {
			return fmt.Errorf("保存client_users失败: %w", err)
		}
	}
	for _, p := range cfg.Packages {
		if err := upsertPackageDB(db, p); err != nil {
			return fmt.Errorf("保存user_packages失败: %w", err)
		}
	}
	return nil
}

func saveSiteSettingsDB(db *sql.DB, s SiteSettings) error {
	_, err := db.Exec(`INSERT INTO site_settings(id, site_name, logo_url, announcement, h5_enabled, register_enabled, email_register_enabled, force_login_browse, theme_mode, smtp_host, smtp_port, smtp_user, smtp_pass, smtp_from, prompt_rewrite_enabled, prompt_rewrite_model_id, prompt_rewrite_model_source, prompt_rewrite_model_name, prompt_rewrite_billing, prompt_rewrite_diamonds, prompt_rewrite_input_price, prompt_rewrite_output_price, prompt_rewrite_cache_price, chat_empty_title, chat_empty_subtitle, task_auto_fix_enabled, image_task_timeout_minutes, video_task_timeout_minutes, task_sync_interval_seconds, signup_bonus_balance, signup_bonus_diamonds, daily_free_enabled, sensitive_words, user_rate_limit_per_minute, backup_enabled, updated_at) VALUES(1,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE site_name=VALUES(site_name), logo_url=VALUES(logo_url), announcement=VALUES(announcement), h5_enabled=VALUES(h5_enabled), register_enabled=VALUES(register_enabled), email_register_enabled=VALUES(email_register_enabled), force_login_browse=VALUES(force_login_browse), theme_mode=VALUES(theme_mode), smtp_host=VALUES(smtp_host), smtp_port=VALUES(smtp_port), smtp_user=VALUES(smtp_user), smtp_pass=VALUES(smtp_pass), smtp_from=VALUES(smtp_from), prompt_rewrite_enabled=VALUES(prompt_rewrite_enabled), prompt_rewrite_model_id=VALUES(prompt_rewrite_model_id), prompt_rewrite_model_source=VALUES(prompt_rewrite_model_source), prompt_rewrite_model_name=VALUES(prompt_rewrite_model_name), prompt_rewrite_billing=VALUES(prompt_rewrite_billing), prompt_rewrite_diamonds=VALUES(prompt_rewrite_diamonds), prompt_rewrite_input_price=VALUES(prompt_rewrite_input_price), prompt_rewrite_output_price=VALUES(prompt_rewrite_output_price), prompt_rewrite_cache_price=VALUES(prompt_rewrite_cache_price), chat_empty_title=VALUES(chat_empty_title), chat_empty_subtitle=VALUES(chat_empty_subtitle), task_auto_fix_enabled=VALUES(task_auto_fix_enabled), image_task_timeout_minutes=VALUES(image_task_timeout_minutes), video_task_timeout_minutes=VALUES(video_task_timeout_minutes), task_sync_interval_seconds=VALUES(task_sync_interval_seconds), signup_bonus_balance=VALUES(signup_bonus_balance), signup_bonus_diamonds=VALUES(signup_bonus_diamonds), daily_free_enabled=VALUES(daily_free_enabled), sensitive_words=VALUES(sensitive_words), user_rate_limit_per_minute=VALUES(user_rate_limit_per_minute), backup_enabled=VALUES(backup_enabled), updated_at=NOW()`, s.SiteName, s.LogoURL, s.Announcement, boolInt(s.H5Enabled), boolInt(s.RegisterEnabled), boolInt(s.EmailRegisterEnabled), boolInt(s.ForceLoginBrowse), s.ThemeMode, s.SMTPHost, s.SMTPPort, s.SMTPUser, s.SMTPPass, s.SMTPFrom, boolInt(s.PromptRewriteEnabled), s.PromptRewriteModelID, s.PromptRewriteModelSource, s.PromptRewriteModelName, s.PromptRewriteBilling, s.PromptRewriteDiamonds, s.PromptRewriteInputPrice, s.PromptRewriteOutputPrice, s.PromptRewriteCachePrice, s.ChatEmptyTitle, s.ChatEmptySubtitle, boolInt(s.TaskAutoFixEnabled), s.ImageTaskTimeoutMinutes, s.VideoTaskTimeoutMinutes, s.TaskSyncIntervalSeconds, s.SignupBonusBalance, s.SignupBonusDiamonds, boolInt(s.DailyFreeEnabled), s.SensitiveWords, s.UserRateLimitPerMinute, boolInt(s.BackupEnabled))
	return err
}

func loadSiteAboutDB(db *sql.DB, s *SiteSettings) error {
	if db == nil || s == nil {
		return nil
	}
	return db.QueryRow(`SELECT COALESCE(about_title,''), COALESCE(about_content,'') FROM site_settings WHERE id = 1`).Scan(&s.AboutTitle, &s.AboutContent)
}

func saveSiteAboutDB(db *sql.DB, s SiteSettings) error {
	if db == nil {
		return fmt.Errorf("MySQL未连接，数据未写入数据库")
	}
	_, err := db.Exec(`INSERT INTO site_settings(id, site_name, about_title, about_content, updated_at) VALUES(1,?,?,?,NOW()) ON DUPLICATE KEY UPDATE about_title=VALUES(about_title), about_content=VALUES(about_content), updated_at=NOW()`, s.SiteName, s.AboutTitle, s.AboutContent)
	return err
}

func modelRowKey(m LocalModel) string {
	return fmt.Sprintf("%s:%d:%s", firstString(m.Source, "official"), m.ID, m.ModelName)
}

func upsertModelDB(db *sql.DB, m LocalModel) error {
	abilities, _ := json.Marshal(m.EnabledAbilities)
	if _, err := db.Exec(`INSERT INTO local_models(row_key,id,source,name,local_name,model_name,description,local_description,function,category,local_group,available,visible,hidden,unavailable_reason,max_tokens,cost_input_price,cost_output_price,cost_cache_price,cost_image_price,cost_video_price,sell_input_price,sell_output_price,sell_cache_price,sell_image_price,sell_video_price,image_diamonds,video_diamonds,enabled_abilities_json,support_reference,max_reference_images,supported_sizes,supported_durations,recommend,sort_order,tags,vip_only,new_user_visible,suggested_markup_rate,price_type,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE local_name=VALUES(local_name), local_description=VALUES(local_description), local_group=VALUES(local_group), available=VALUES(available), visible=VALUES(visible), hidden=VALUES(hidden), sell_input_price=VALUES(sell_input_price), sell_output_price=VALUES(sell_output_price), sell_cache_price=VALUES(sell_cache_price), image_diamonds=VALUES(image_diamonds), video_diamonds=VALUES(video_diamonds), recommend=VALUES(recommend), sort_order=VALUES(sort_order), tags=VALUES(tags), vip_only=VALUES(vip_only), new_user_visible=VALUES(new_user_visible), updated_at=NOW()`, modelRowKey(m), m.ID, firstString(m.Source, "official"), m.Name, m.LocalName, m.ModelName, m.Description, m.LocalDescription, normalizeLocalFunction(m.Function), m.Category, m.LocalGroup, boolInt(m.Available), boolInt(m.Visible), boolInt(m.Hidden), m.UnavailableReason, m.MaxTokens, m.CostInputPrice, m.CostOutputPrice, m.CostCachePrice, m.CostImagePrice, m.CostVideoPrice, m.SellInputPrice, m.SellOutputPrice, m.SellCachePrice, m.SellImagePrice, m.SellVideoPrice, m.ImageDiamonds, m.VideoDiamonds, string(abilities), boolInt(m.SupportReference), m.MaxReferenceImages, m.SupportedSizes, m.SupportedDurations, boolInt(m.Recommend), m.SortOrder, m.Tags, boolInt(m.VIPOnly), boolInt(m.NewUserVisible), m.SuggestedMarkupRate, m.PriceType); err != nil {
		return err
	}
	return nil
}

func loadModelsDB(db *sql.DB) []LocalModel {
	rows, err := db.Query(`SELECT id,source,name,local_name,model_name,description,local_description,function,category,local_group,available,visible,hidden,unavailable_reason,max_tokens,cost_input_price,cost_output_price,cost_cache_price,cost_image_price,cost_video_price,sell_input_price,sell_output_price,sell_cache_price,sell_image_price,sell_video_price,image_diamonds,video_diamonds,enabled_abilities_json,support_reference,max_reference_images,supported_sizes,supported_durations,recommend,sort_order,tags,vip_only,new_user_visible,suggested_markup_rate,price_type FROM local_models ORDER BY sort_order DESC, updated_at DESC`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []LocalModel{}
	for rows.Next() {
		var m LocalModel
		var abilities string
		if rows.Scan(&m.ID, &m.Source, &m.Name, &m.LocalName, &m.ModelName, &m.Description, &m.LocalDescription, &m.Function, &m.Category, &m.LocalGroup, &m.Available, &m.Visible, &m.Hidden, &m.UnavailableReason, &m.MaxTokens, &m.CostInputPrice, &m.CostOutputPrice, &m.CostCachePrice, &m.CostImagePrice, &m.CostVideoPrice, &m.SellInputPrice, &m.SellOutputPrice, &m.SellCachePrice, &m.SellImagePrice, &m.SellVideoPrice, &m.ImageDiamonds, &m.VideoDiamonds, &abilities, &m.SupportReference, &m.MaxReferenceImages, &m.SupportedSizes, &m.SupportedDurations, &m.Recommend, &m.SortOrder, &m.Tags, &m.VIPOnly, &m.NewUserVisible, &m.SuggestedMarkupRate, &m.PriceType) == nil {
			_ = json.Unmarshal([]byte(abilities), &m.EnabledAbilities)
			out = append(out, m)
		}
	}
	return out
}

func upsertUserDB(db *sql.DB, u ClientUser) error {
	_, err := db.Exec(`INSERT INTO client_users(id,username,nickname,email,password,balance,diamonds,vip_expire_at,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,NULLIF(?,''),?,?,NOW()) ON DUPLICATE KEY UPDATE username=VALUES(username), nickname=VALUES(nickname), email=VALUES(email), password=VALUES(password), balance=VALUES(balance), diamonds=VALUES(diamonds), vip_expire_at=VALUES(vip_expire_at), status=VALUES(status), updated_at=NOW()`, u.ID, u.Username, u.Nickname, u.Email, u.Password, u.Balance, u.Diamonds, u.VIPExpireAt, u.Status, u.CreatedAt)
	return err
}
func loadUsersDB(db *sql.DB) []ClientUser {
	rows, err := db.Query(`SELECT id,username,nickname,email,password,balance,diamonds,COALESCE(DATE_FORMAT(vip_expire_at,'%Y-%m-%d %H:%i:%s'),''),status,COALESCE(DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'),'') FROM client_users ORDER BY created_at DESC`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []ClientUser{}
	for rows.Next() {
		var u ClientUser
		if rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Email, &u.Password, &u.Balance, &u.Diamonds, &u.VIPExpireAt, &u.Status, &u.CreatedAt) == nil {
			out = append(out, u)
		}
	}
	return out
}
func upsertPackageDB(db *sql.DB, p UserPackage) error {
	_, err := db.Exec(`INSERT INTO user_packages(id,name,price,balance,diamonds,package_type,days,daily_free,model_discount,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE name=VALUES(name), price=VALUES(price), balance=VALUES(balance), diamonds=VALUES(diamonds), package_type=VALUES(package_type), days=VALUES(days), daily_free=VALUES(daily_free), model_discount=VALUES(model_discount), status=VALUES(status), updated_at=NOW()`, p.ID, p.Name, p.Price, p.Balance, p.Diamonds, p.PackageType, p.Days, p.DailyFree, p.ModelDiscount, p.Status, p.CreatedAt)
	return err
}
func loadPackagesDB(db *sql.DB) []UserPackage {
	rows, err := db.Query(`SELECT id,name,price,balance,diamonds,package_type,days,daily_free,model_discount,status,COALESCE(DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'),'') FROM user_packages ORDER BY created_at DESC`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []UserPackage{}
	for rows.Next() {
		var p UserPackage
		if rows.Scan(&p.ID, &p.Name, &p.Price, &p.Balance, &p.Diamonds, &p.PackageType, &p.Days, &p.DailyFree, &p.ModelDiscount, &p.Status, &p.CreatedAt) == nil {
			out = append(out, p)
		}
	}
	return out
}

func normalizeMySQLDSN(dsn string) string {
	if !strings.Contains(dsn, "parseTime=") {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		dsn += sep + "parseTime=true"
	}
	if !strings.Contains(dsn, "charset=") {
		dsn += "&charset=utf8mb4"
	}
	if !strings.Contains(dsn, "loc=") {
		dsn += "&loc=Local"
	}
	return dsn
}

func mysqlDSNFromConfig(c AppConfig) string {
	if strings.TrimSpace(c.MySQLDSN) != "" {
		return strings.TrimSpace(c.MySQLDSN)
	}
	host := strings.TrimSpace(c.MySQLHost)
	if host == "" {
		host = "127.0.0.1"
	}
	port := c.MySQLPort
	if port <= 0 {
		port = 3306
	}
	user := strings.TrimSpace(c.MySQLUser)
	dbName := strings.TrimSpace(c.MySQLDatabase)
	if user == "" || dbName == "" {
		return ""
	}
	cfg := mysql.NewConfig()
	cfg.User = user
	cfg.Passwd = c.MySQLPass
	cfg.Net = "tcp"
	cfg.Addr = fmt.Sprintf("%s:%d", host, port)
	cfg.DBName = dbName
	cfg.ParseTime = true
	cfg.Loc = time.Local
	cfg.Params = map[string]string{"charset": "utf8mb4"}
	return cfg.FormatDSN()
}

func applyMySQLFieldsFromDSN(c *AppConfig, dsn string) {
	c.MySQLDSN = strings.TrimSpace(dsn)
	parsed, err := mysql.ParseDSN(c.MySQLDSN)
	if err != nil || parsed == nil {
		return
	}
	c.MySQLUser = parsed.User
	c.MySQLPass = parsed.Passwd
	c.MySQLDatabase = parsed.DBName
	if host, port, ok := strings.Cut(parsed.Addr, ":"); ok {
		c.MySQLHost = host
		if p, err := strconv.Atoi(port); err == nil {
			c.MySQLPort = p
		}
	} else if parsed.Addr != "" {
		c.MySQLHost = parsed.Addr
	}
}

func reconnectBizDB() {
	if bizDB != nil {
		_ = bizDB.Close()
		bizDB = nil
	}
	db, err := openBizDB()
	if err != nil {
		log.Printf("业务数据库重连失败: %v", err)
		return
	}
	bizDB = db
}

func maskDSN(dsn string) string {
	if dsn == "" {
		return ""
	}
	at := strings.LastIndex(dsn, "@")
	colon := strings.Index(dsn, ":")
	if at > colon && colon >= 0 {
		return dsn[:colon+1] + "****" + dsn[at:]
	}
	return mask(dsn)
}

func serveWeb(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}
	dist, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		http.Error(w, "frontend dist not embedded", http.StatusInternalServerError)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "." || name == "" {
		name = "index.html"
	}
	b, err := fs.ReadFile(dist, name)
	if err != nil {
		b, err = fs.ReadFile(dist, "index.html")
		if err != nil {
			http.Error(w, "frontend index not found", http.StatusInternalServerError)
			return
		}
		name = "index.html"
	}
	if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	_, _ = w.Write(b)
}

func handleInstallStatus(w http.ResponseWriter, r *http.Request) {
	cfg := store.Get()
	jsonResp(w, 200, "success", map[string]interface{}{"installed": cfg.Installed})
}

func handleInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	if store.Get().Installed {
		jsonResp(w, 400, "系统已安装", nil)
		return
	}
	var req AppConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	req.AuthCode = strings.TrimSpace(req.AuthCode)
	req.CloudBaseURL = strings.TrimRight(strings.TrimSpace(req.CloudBaseURL), "/")
	req.AdminUser = strings.TrimSpace(req.AdminUser)
	req.MySQLHost = strings.TrimSpace(req.MySQLHost)
	req.MySQLDatabase = strings.TrimSpace(req.MySQLDatabase)
	req.MySQLUser = strings.TrimSpace(req.MySQLUser)
	req.MySQLDSN = mysqlDSNFromConfig(req)
	if req.MySQLDSN == "" {
		jsonResp(w, 400, "请填写数据库地址、数据库名、用户名和密码", nil)
		return
	}
	db, err := openBizDBWithDSN(req.MySQLDSN)
	if err != nil {
		jsonResp(w, 500, "MySQL连接或初始化失败: "+err.Error(), nil)
		return
	}
	if err := writeBootstrapDSN(req.MySQLDSN); err != nil {
		_ = db.Close()
		jsonResp(w, 500, "保存数据库引导配置失败: "+err.Error(), nil)
		return
	}
	if bizDB != nil {
		_ = bizDB.Close()
	}
	bizDB = db
	if req.AuthCode == "" {
		req.AuthCode = os.Getenv("AI_CLOUD_AUTH_CODE")
	}
	if req.AuthCode == "" {
		jsonResp(w, 400, "请填写授权码", nil)
		return
	}
	if req.CloudBaseURL == "" || req.AdminUser == "" || req.AdminPass == "" {
		jsonResp(w, 400, "请填写完整安装信息", nil)
		return
	}
	req.SiteDomain = requestDomain(r)
	req.SiteURL = siteURLFromRequest(r)
	if req.PID != "" && req.APIKey != "" {
		req.AuthCode = domainAuthCode(req.PID, req.APIKey, req.SiteDomain)
	}
	resp, err := cloudRequest(req, http.MethodPost, "/api/deploy/client/connect", map[string]string{"auth_code": req.AuthCode, "domain": req.SiteDomain, "site_url": req.SiteURL})
	if err != nil {
		jsonResp(w, 500, "云端验证失败: "+err.Error(), nil)
		return
	}
	if resp.Code != 200 {
		jsonResp(w, resp.Code, resp.Msg, json.RawMessage(resp.Data))
		return
	}
	if err := store.Update(func(c *AppConfig) {
		c.Installed = true
		c.CloudBaseURL = req.CloudBaseURL
		c.AuthCode = req.AuthCode
		c.SiteDomain = req.SiteDomain
		c.SiteURL = req.SiteURL
		c.AdminUser = req.AdminUser
		c.AdminPass = req.AdminPass
		c.LicenseToken = ""
		c.LicenseExpAt = 0
		c.AuthVersion = ""
	}); err != nil {
		jsonResp(w, 500, "安装数据写入MySQL失败: "+err.Error(), nil)
		return
	}
	jsonResp(w, 200, "安装成功，请登录后台", nil)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	if !store.Get().Installed {
		jsonResp(w, 409, "系统未安装", map[string]bool{"installed": false})
		return
	}
	var req struct{ Username, Password string }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	cfg := store.Get()
	if req.Username != cfg.AdminUser || req.Password != cfg.AdminPass {
		jsonResp(w, 400, "账号或密码错误", nil)
		return
	}
	token := randomToken()
	sessions.Lock()
	sessions.items[token] = time.Now().Add(24 * time.Hour)
	sessions.Unlock()
	jsonResp(w, 200, "登录成功", map[string]string{"token": token})
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	token := bearerToken(r)
	sessions.Lock()
	delete(sessions.items, token)
	sessions.Unlock()
	jsonResp(w, 200, "已退出", nil)
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	licenseValid := cfg.LicenseToken != "" && cfg.LicenseExpAt > time.Now().Unix()
	authVersion := cfg.AuthVersion
	licenseValid = authVersion != "" && (cfg.AuthExpireAt == 0 || cfg.AuthExpireAt > time.Now().Unix())
	licensePlan := "免费版本"
	if (authVersion == "pro" || authVersion == "paid") && licenseValid {
		licensePlan = "付费版本"
	}
	authExpAtText := "永久"
	if cfg.AuthExpireAt > 0 {
		authExpAtText = time.Unix(cfg.AuthExpireAt, 0).Format("2006-01-02 15:04:05")
	}
	today := time.Now().Format("2006-01-02")
	usageLogs := cfg.Logs
	if rows, ok := queryAllUsageLogsDB("", "", "", 1000); ok {
		usageLogs = rows
	}
	var totalSpend, todayRecharge float64
	var todayUsers, todayImages, todayVideos, todayChats, todayFailed int
	var todayDiamonds int64
	for _, l := range usageLogs {
		totalSpend += l.Amount
		if strings.HasPrefix(l.CreatedAt, today) {
			if l.Type == "recharge" {
				todayRecharge += l.Amount
			}
			if l.Type == "image" {
				todayImages++
			}
			if l.Type == "video" {
				todayVideos++
			}
			if l.Type == "chat" {
				todayChats++
			}
			if l.Status == "failed" {
				todayFailed++
			}
			todayDiamonds += l.Diamonds
		}
	}
	for _, u := range cfg.Users {
		if strings.HasPrefix(u.CreatedAt, today) {
			todayUsers++
		}
	}
	paid, unpaid := 0, 0
	for _, o := range cfg.PayOrders {
		if o.PayStatus == 1 {
			paid++
		} else {
			unpaid++
		}
	}
	paymentSuccessRate := 0.0
	if paid+unpaid > 0 {
		paymentSuccessRate = float64(paid) * 100 / float64(paid+unpaid)
	}
	recentLogs := usageLogs
	if len(recentLogs) > 5 {
		recentLogs = recentLogs[:5]
	}
	jsonResp(w, 200, "success", map[string]interface{}{
		"cloud_base_url":       cfg.CloudBaseURL,
		"pid":                  cfg.PID,
		"cloud_configured":     cfg.CloudBaseURL != "" && cfg.PID != "" && cfg.APIKey != "" && cfg.AuthCode != "" && licenseValid,
		"license_valid":        licenseValid,
		"license_plan":         licensePlan,
		"auth_version":         authVersion,
		"license_exp_at":       cfg.AuthExpireAt,
		"license_exp_at_text":  authExpAtText,
		"monthly_fee_active":   cfg.MonthlyFeeActive,
		"monthly_fee_exp_at":   cfg.MonthlyFeeExpAt,
		"permissions":          buildClientPermissions(cfg),
		"model_count":          len(cfg.Models),
		"user_count":           len(cfg.Users),
		"log_count":            len(usageLogs),
		"total_spend":          totalSpend,
		"today_users":          todayUsers,
		"today_recharge":       todayRecharge,
		"today_images":         todayImages,
		"today_videos":         todayVideos,
		"today_chats":          todayChats,
		"today_failed":         todayFailed,
		"today_diamonds":       todayDiamonds,
		"payment_success_rate": paymentSuccessRate,
		"unpaid_order_count":   unpaid,
		"notification_count":   unreadNotifications(cfg),
		"recent_logs":          recentLogs,
		"updated_at":           cfg.UpdatedAt,
	})
}

func handlePermissions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	_ = refreshCloudLicense(r)
	jsonResp(w, 200, "success", buildClientPermissions(store.Get()))
}

func buildClientPermissions(cfg AppConfig) map[string]interface{} {
	now := time.Now().Unix()
	isPro := (cfg.AuthVersion == "pro" || cfg.AuthVersion == "paid") && (cfg.AuthExpireAt == 0 || cfg.AuthExpireAt > now)
	authExpired := (cfg.AuthVersion == "pro" || cfg.AuthVersion == "paid") && cfg.AuthExpireAt > 0 && cfg.AuthExpireAt <= now
	reason := "免费版仅支持后台首页和云端配置；请到云端升级授权版解锁模型管理、H5用户、订单、日志和设置功能"
	if authExpired {
		reason = "授权已到期，请到云端续费授权版后继续使用完整功能"
	}
	return map[string]interface{}{
		"auth_version":        cfg.AuthVersion,
		"auth_expire_at":      cfg.AuthExpireAt,
		"is_pro":              isPro,
		"is_free":             !isPro,
		"auth_expired":        authExpired,
		"can_view_dashboard":  true,
		"can_config_cloud":    true,
		"can_manage_models":   isPro,
		"can_manage_users":    isPro,
		"can_manage_orders":   isPro,
		"can_view_logs":       isPro,
		"can_manage_settings": isPro,
		"can_use_h5":          isPro,
		"can_sync_models":     isPro,
		"can_heartbeat":       isPro,
		"free_reason":         reason,
	}
}

func handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		cfg := store.Get()
		jsonResp(w, 200, "success", map[string]interface{}{
			"cloud_base_url":        cfg.CloudBaseURL,
			"pid":                   cfg.PID,
			"api_key":               mask(cfg.APIKey),
			"admin_user":            cfg.AdminUser,
			"admin_pass":            "",
			"installed":             cfg.Installed,
			"auth_version":          cfg.AuthVersion,
			"auth_expire_at":        cfg.AuthExpireAt,
			"monthly_fee_active":    cfg.MonthlyFeeActive,
			"monthly_fee_exp_at":    cfg.MonthlyFeeExpAt,
			"cloud_configured":      cfg.CloudBaseURL != "" && cfg.PID != "" && cfg.APIKey != "",
			"current_saved_address": cfg.CloudBaseURL,
		})
		return
	}
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req AppConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	old := store.Get()
	req.PID = strings.TrimSpace(req.PID)
	req.CloudBaseURL = strings.TrimSpace(req.CloudBaseURL)
	req.APIKey = strings.TrimSpace(req.APIKey)
	req.AdminUser = strings.TrimSpace(req.AdminUser)
	if req.APIKey == "" || strings.Contains(req.APIKey, "****") {
		req.APIKey = old.APIKey
	}
	if req.AdminUser == "" {
		req.AdminUser = old.AdminUser
	}
	if req.AdminPass == "" || strings.Contains(req.AdminPass, "****") {
		req.AdminPass = old.AdminPass
	}
	if req.CloudBaseURL == "" {
		req.CloudBaseURL = old.CloudBaseURL
	}
	req.CloudBaseURL = normalizeCloudBaseURL(req.CloudBaseURL)
	if req.PID == "" {
		req.PID = old.PID
	}
	currentDomain := requestDomain(r)
	currentSiteURL := siteURLFromRequest(r)
	req.AuthCode = domainAuthCode(req.PID, req.APIKey, currentDomain)
	credentialsChanged := req.CloudBaseURL != old.CloudBaseURL || req.PID != old.PID || req.APIKey != old.APIKey || currentDomain != old.SiteDomain
	if err := updateCloudConfigOnly(func(c *AppConfig) {
		c.CloudBaseURL = req.CloudBaseURL
		c.PID = req.PID
		c.APIKey = req.APIKey
		c.AuthCode = req.AuthCode
		c.SiteDomain = currentDomain
		c.SiteURL = currentSiteURL
		c.AdminUser = req.AdminUser
		c.AdminPass = req.AdminPass
		if credentialsChanged {
			c.LicenseToken = ""
			c.LicenseExpAt = 0
			c.AuthVersion = ""
		}
	}); err != nil {
		jsonResp(w, 500, "保存到MySQL失败: "+err.Error(), nil)
		return
	}
	saved := store.Get()
	if saved.CloudBaseURL != req.CloudBaseURL {
		jsonResp(w, 500, fmt.Sprintf("云端地址保存后校验失败，当前仍为%s，请检查MySQL写入", saved.CloudBaseURL), nil)
		return
	}
	jsonResp(w, 200, "保存成功", map[string]interface{}{
		"cloud_base_url":        saved.CloudBaseURL,
		"current_saved_address": saved.CloudBaseURL,
		"pid":                   saved.PID,
		"api_key":               mask(saved.APIKey),
		"admin_user":            saved.AdminUser,
		"admin_pass":            "",
		"auth_version":          saved.AuthVersion,
		"auth_expire_at":        saved.AuthExpireAt,
		"monthly_fee_active":    saved.MonthlyFeeActive,
		"monthly_fee_exp_at":    saved.MonthlyFeeExpAt,
		"site_domain":           saved.SiteDomain,
		"site_url":              saved.SiteURL,
	})
}

func handleCloudConfigOnly(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		cfg := store.Get()
		jsonResp(w, 200, "success", cloudConfigPayload(cfg))
		return
	}
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req AppConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	old := store.Get()
	baseURL := normalizeCloudBaseURL(req.CloudBaseURL)
	if baseURL == "" {
		baseURL = old.CloudBaseURL
	}
	pid := strings.TrimSpace(req.PID)
	if pid == "" {
		pid = old.PID
	}
	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" || strings.Contains(apiKey, "****") {
		apiKey = old.APIKey
	}
	adminUser := strings.TrimSpace(req.AdminUser)
	if adminUser == "" {
		adminUser = old.AdminUser
	}
	adminPass := req.AdminPass
	if adminPass == "" || strings.Contains(adminPass, "****") {
		adminPass = old.AdminPass
	}
	currentDomain := requestDomain(r)
	currentSiteURL := siteURLFromRequest(r)
	authCode := domainAuthCode(pid, apiKey, currentDomain)
	changed := baseURL != old.CloudBaseURL || pid != old.PID || apiKey != old.APIKey || currentDomain != old.SiteDomain
	newCfg := old
	newCfg.CloudBaseURL = baseURL
	newCfg.PID = pid
	newCfg.APIKey = apiKey
	newCfg.AuthCode = authCode
	newCfg.AdminUser = adminUser
	newCfg.AdminPass = adminPass
	newCfg.SiteDomain = currentDomain
	newCfg.SiteURL = currentSiteURL
	newCfg.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	if changed {
		newCfg.LicenseToken = ""
		newCfg.LicenseExpAt = 0
		newCfg.AuthVersion = ""
	}
	if err := saveCloudConfigDirect(newCfg); err != nil {
		jsonResp(w, 500, "保存云端配置失败: "+err.Error(), nil)
		return
	}
	store.mu.Lock()
	store.config.CloudBaseURL = newCfg.CloudBaseURL
	store.config.PID = newCfg.PID
	store.config.APIKey = newCfg.APIKey
	store.config.AuthCode = newCfg.AuthCode
	store.config.AdminUser = newCfg.AdminUser
	store.config.AdminPass = newCfg.AdminPass
	store.config.SiteDomain = newCfg.SiteDomain
	store.config.SiteURL = newCfg.SiteURL
	store.config.UpdatedAt = newCfg.UpdatedAt
	if changed {
		store.config.LicenseToken = ""
		store.config.LicenseExpAt = 0
		store.config.AuthVersion = ""
	}
	saved := store.config
	store.mu.Unlock()
	jsonResp(w, 200, "保存成功", cloudConfigPayload(saved))
}

func cloudConfigPayload(cfg AppConfig) map[string]interface{} {
	return map[string]interface{}{
		"cloud_base_url":        cfg.CloudBaseURL,
		"current_saved_address": cfg.CloudBaseURL,
		"pid":                   cfg.PID,
		"api_key":               mask(cfg.APIKey),
		"admin_user":            cfg.AdminUser,
		"admin_pass":            "",
		"installed":             cfg.Installed,
		"auth_version":          cfg.AuthVersion,
		"auth_expire_at":        cfg.AuthExpireAt,
		"monthly_fee_active":    cfg.MonthlyFeeActive,
		"monthly_fee_exp_at":    cfg.MonthlyFeeExpAt,
		"site_domain":           cfg.SiteDomain,
		"site_url":              cfg.SiteURL,
		"cloud_configured":      cfg.CloudBaseURL != "" && cfg.PID != "" && cfg.APIKey != "",
	}
}

func saveCloudConfigDirect(cfg AppConfig) error {
	if bizDB == nil {
		return fmt.Errorf("MySQL未连接，数据未写入数据库")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := bizDB.ExecContext(ctx, `INSERT INTO system_settings(id, installed, admin_user, admin_pass, updated_at) VALUES(1,?,?,?,NOW()) ON DUPLICATE KEY UPDATE installed=VALUES(installed), admin_user=VALUES(admin_user), admin_pass=VALUES(admin_pass), updated_at=NOW()`, boolInt(cfg.Installed), cfg.AdminUser, cfg.AdminPass); err != nil {
		return fmt.Errorf("保存system_settings失败: %w", err)
	}
	if _, err := bizDB.ExecContext(ctx, `INSERT INTO cloud_settings(id, cloud_base_url, pid, api_key, auth_code, license_token, license_exp_at, auth_expire_at, auth_version, monthly_fee_exp_at, monthly_fee_active, site_domain, site_url, updated_at) VALUES(1,?,?,?,?,?,?,?,?,?,?,?,?,NOW()) ON DUPLICATE KEY UPDATE cloud_base_url=VALUES(cloud_base_url), pid=VALUES(pid), api_key=VALUES(api_key), auth_code=VALUES(auth_code), license_token=VALUES(license_token), license_exp_at=VALUES(license_exp_at), auth_expire_at=VALUES(auth_expire_at), auth_version=VALUES(auth_version), monthly_fee_exp_at=VALUES(monthly_fee_exp_at), monthly_fee_active=VALUES(monthly_fee_active), site_domain=VALUES(site_domain), site_url=VALUES(site_url), updated_at=NOW()`, cfg.CloudBaseURL, cfg.PID, cfg.APIKey, cfg.AuthCode, cfg.LicenseToken, cfg.LicenseExpAt, cfg.AuthExpireAt, cfg.AuthVersion, cfg.MonthlyFeeExpAt, boolInt(cfg.MonthlyFeeActive), cfg.SiteDomain, cfg.SiteURL); err != nil {
		return fmt.Errorf("保存cloud_settings失败: %w", err)
	}
	return nil
}

func domainAuthCode(pid, apiKey, domain string) string {
	pid = strings.TrimSpace(pid)
	apiKey = strings.TrimSpace(apiKey)
	domain = normalizeLocalDomain(domain)
	if pid == "" || apiKey == "" || domain == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(apiKey))
	_, _ = mac.Write([]byte(pid + "|" + domain))
	return hex.EncodeToString(mac.Sum(nil))
}

func handleCloudVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	data, code, msg, err := verifyCloudLicense(r)
	if err != nil {
		jsonResp(w, 500, err.Error(), nil)
		return
	}
	if code != 200 {
		jsonResp(w, code, msg, data)
		return
	}
	jsonResp(w, 200, "验证成功", data)
}

func refreshCloudLicense(r *http.Request) error {
	_, _, _, err := verifyCloudLicense(r)
	if err == nil {
		_, _ = checkCloudOnline(r)
	}
	return err
}

func verifyCloudLicense(r *http.Request) (map[string]interface{}, int, string, error) {
	cfg := store.Get()
	cfg.SiteDomain = requestDomain(r)
	cfg.SiteURL = siteURLFromRequest(r)
	currentAuthCode := domainAuthCode(cfg.PID, cfg.APIKey, cfg.SiteDomain)
	if currentAuthCode != "" {
		cfg.AuthCode = currentAuthCode
	}
	_ = updateCloudConfigOnly(func(c *AppConfig) {
		c.SiteDomain = cfg.SiteDomain
		c.SiteURL = cfg.SiteURL
		if currentAuthCode != "" {
			c.AuthCode = currentAuthCode
		}
	})
	if cfg.PID == "" || cfg.APIKey == "" || cfg.AuthCode == "" || cfg.CloudBaseURL == "" {
		return nil, 400, "请先完善云端配置和服务端授权码", nil
	}
	resp, err := cloudRequest(cfg, http.MethodPost, "/api/deploy/client/connect", map[string]string{"pid": cfg.PID, "api_key": cfg.APIKey, "auth_code": cfg.AuthCode, "domain": cfg.SiteDomain, "site_url": cfg.SiteURL})
	if err != nil {
		return nil, 500, "", err
	}
	if resp.Code != 200 {
		return cloudErrorData(resp.Data, cfg), resp.Code, resp.Msg, nil
	}
	var data struct {
		LicenseToken     string `json:"license_token"`
		LicenseExpiresIn int64  `json:"license_expires_in"`
		AuthVersion      string `json:"auth_version"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, 500, "授权数据解析失败: " + err.Error(), nil
	}
	if data.LicenseExpiresIn <= 0 {
		data.LicenseExpiresIn = 1800
	}
	_ = store.Update(func(c *AppConfig) {
		c.AuthCode = cfg.AuthCode
		c.LicenseToken = data.LicenseToken
		c.LicenseExpAt = time.Now().Unix() + data.LicenseExpiresIn
		c.AuthVersion = data.AuthVersion
		c.SiteDomain = cfg.SiteDomain
		c.SiteURL = cfg.SiteURL
	})
	return map[string]interface{}{"license_token": data.LicenseToken, "license_expires_in": data.LicenseExpiresIn, "auth_version": data.AuthVersion}, 200, "验证成功", nil
}

func cloudErrorData(raw json.RawMessage, cfg AppConfig) map[string]interface{} {
	data := map[string]interface{}{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &data)
	}
	data["request_domain"] = firstString(stringFromAny(data["request_domain"]), cfg.SiteDomain)
	data["site_url"] = cfg.SiteURL
	data["pid"] = cfg.PID
	if _, ok := data["domain_authorized"]; !ok {
		data["domain_authorized"] = false
	}
	return data
}

func handleDebugCloudConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	cfg.SiteDomain = requestDomain(r)
	cfg.SiteURL = siteURLFromRequest(r)
	payload := map[string]string{"pid": cfg.PID, "api_key": cfg.APIKey, "auth_code": cfg.AuthCode, "domain": cfg.SiteDomain, "site_url": cfg.SiteURL}
	debug, err := cloudRequestDebug(cfg, http.MethodPost, "/api/deploy/client/connect", payload)
	if err != nil {
		jsonResp(w, 500, "调试请求失败: "+err.Error(), nil)
		return
	}
	if code, ok := debug["code"].(float64); ok && int(code) != 200 {
		msg, _ := debug["msg"].(string)
		if msg == "" {
			msg = "云端连接验证失败"
		}
		jsonResp(w, int(code), msg, debug)
		return
	}
	jsonResp(w, 200, "云端连接正常", debug)
}

func handleCloudStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	cfg.SiteDomain = requestDomain(r)
	cfg.SiteURL = siteURLFromRequest(r)
	if cfg.PID == "" || cfg.APIKey == "" || cfg.CloudBaseURL == "" {
		jsonResp(w, 400, "请先完善云端配置", map[string]interface{}{"connected": false})
		return
	}
	licenseData, verifyCode, verifyMsg, verifyErr := verifyCloudLicense(r)
	if verifyErr != nil {
		jsonResp(w, 500, verifyErr.Error(), map[string]interface{}{"connected": false, "request_domain": cfg.SiteDomain, "site_url": cfg.SiteURL})
		return
	}
	if verifyCode != 200 {
		if licenseData == nil {
			licenseData = map[string]interface{}{}
		}
		licenseData["connected"] = false
		jsonResp(w, verifyCode, verifyMsg, licenseData)
		return
	}
	cfg = store.Get()
	start := time.Now()
	resp, err := cloudRequest(cfg, http.MethodGet, "/api/cloud/status", nil)
	if err != nil {
		jsonResp(w, 500, err.Error(), map[string]interface{}{"connected": false})
		return
	}
	var data map[string]interface{}
	if len(resp.Data) > 0 {
		_ = json.Unmarshal(resp.Data, &data)
	}
	if data == nil {
		data = map[string]interface{}{}
	}
	updateCloudEntitlements(data)
	data["local_latency_ms"] = time.Since(start).Milliseconds()
	jsonResp(w, resp.Code, resp.Msg, data)
}

func handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	cfg.SiteDomain = requestDomain(r)
	cfg.SiteURL = siteURLFromRequest(r)
	if cfg.PID == "" || cfg.APIKey == "" || cfg.CloudBaseURL == "" {
		jsonResp(w, 400, "请先完善云端配置", nil)
		return
	}
	payload := map[string]interface{}{"domain": cfg.SiteDomain, "client_version": "1.0.0", "language": "Go", "runtime": runtime.Version(), "os": runtime.GOOS + "/" + runtime.GOARCH, "site_url": cfg.SiteURL}
	resp, err := cloudRequest(cfg, http.MethodPost, "/api/cloud/heartbeat", payload)
	if err != nil {
		jsonResp(w, 500, err.Error(), nil)
		return
	}
	jsonResp(w, resp.Code, resp.Msg, json.RawMessage(resp.Data))
}

func handleSyncModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	cfg.SiteDomain = requestDomain(r)
	cfg.SiteURL = siteURLFromRequest(r)
	if cfg.PID == "" || cfg.APIKey == "" || cfg.CloudBaseURL == "" {
		jsonResp(w, 400, "请先完善云端配置", nil)
		return
	}
	resp, err := cloudRequest(cfg, http.MethodGet, "/api/cloud/models", nil)
	if err != nil {
		jsonResp(w, 500, err.Error(), nil)
		return
	}
	if resp.Code != 200 {
		jsonResp(w, resp.Code, resp.Msg, json.RawMessage(resp.Data))
		return
	}
	var data struct {
		SuggestedMarkupRate float64 `json:"suggested_markup_rate"`
		Models              []struct {
			ID                 uint                   `json:"id"`
			Source             string                 `json:"source"`
			Name               string                 `json:"name"`
			ModelName          string                 `json:"model_name"`
			Description        string                 `json:"description"`
			Function           string                 `json:"function"`
			Category           string                 `json:"category"`
			UnavailableReason  string                 `json:"unavailable_reason"`
			PriceType          string                 `json:"price_type"`
			Available          bool                   `json:"available"`
			MaxTokens          int                    `json:"max_tokens"`
			Capabilities       string                 `json:"capabilities"`
			SupportReference   bool                   `json:"support_reference"`
			MaxReferenceImages int                    `json:"max_reference_images"`
			SupportedSizes     string                 `json:"supported_sizes"`
			SupportedDurations string                 `json:"supported_durations"`
			CostPricing        map[string]interface{} `json:"cost_pricing"`
		} `json:"models"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		jsonResp(w, 500, "模型数据解析失败: "+err.Error(), nil)
		return
	}
	var raw map[string]interface{}
	_ = json.Unmarshal(resp.Data, &raw)
	updateCloudEntitlements(raw)
	if data.SuggestedMarkupRate <= 0 {
		data.SuggestedMarkupRate = 1.3
	}
	existing := map[string]LocalModel{}
	for _, item := range cfg.Models {
		existing[modelKey(item.Source, item.ID, item.ModelName)] = item
		if item.ID == 0 {
			existing[legacyModelKey(item.Source, item.ModelName)] = item
		}
	}
	models := make([]LocalModel, 0, len(data.Models))
	for _, m := range data.Models {
		if m.Source == "" {
			m.Source = "official"
		}
		lm := LocalModel{ID: m.ID, Source: m.Source, Name: m.Name, ModelName: m.ModelName, Description: m.Description, Function: normalizeLocalFunction(m.Function), Category: m.Category, Available: m.Available, UnavailableReason: m.UnavailableReason, MaxTokens: m.MaxTokens, SuggestedMarkupRate: data.SuggestedMarkupRate, PriceType: m.PriceType, EnabledAbilities: abilitiesFromCloud(m.Capabilities, m.Function), SupportReference: m.SupportReference, MaxReferenceImages: m.MaxReferenceImages, SupportedSizes: strings.TrimSpace(m.SupportedSizes), SupportedDurations: strings.TrimSpace(m.SupportedDurations)}
		lm.CostInputPrice = mapFloat(m.CostPricing, "input_price_per_million_tokens")
		lm.CostOutputPrice = mapFloat(m.CostPricing, "output_price_per_million_tokens")
		lm.CostCachePrice = mapFloat(m.CostPricing, "cache_price_per_million_tokens")
		lm.CostImagePrice = mapFloat(m.CostPricing, "image_price_per_item")
		lm.CostVideoPrice = mapFloat(m.CostPricing, "video_price_per_item")
		if old, ok := existing[modelKey(lm.Source, lm.ID, lm.ModelName)]; ok {
			lm.LocalName = old.LocalName
			lm.LocalDescription = old.LocalDescription
			lm.LocalGroup = old.LocalGroup
			lm.Hidden = old.Hidden
			lm.Available = m.Available
			lm.UnavailableReason = m.UnavailableReason
			lm.SellInputPrice = old.SellInputPrice
			lm.SellOutputPrice = old.SellOutputPrice
			lm.SellCachePrice = old.SellCachePrice
			lm.SellImagePrice = old.SellImagePrice
			lm.SellVideoPrice = old.SellVideoPrice
			lm.ImageDiamonds = old.ImageDiamonds
			lm.VideoDiamonds = old.VideoDiamonds
		} else {
			lm.SellInputPrice = lm.CostInputPrice * data.SuggestedMarkupRate
			lm.SellOutputPrice = lm.CostOutputPrice * data.SuggestedMarkupRate
			lm.SellCachePrice = lm.CostCachePrice * data.SuggestedMarkupRate
			lm.SellImagePrice = lm.CostImagePrice * data.SuggestedMarkupRate
			lm.SellVideoPrice = lm.CostVideoPrice * data.SuggestedMarkupRate
			lm.ImageDiamonds = 10
			lm.VideoDiamonds = 50
		}
		if len(lm.EnabledAbilities) == 0 {
			lm.EnabledAbilities = defaultAbilities(lm.Function)
		}
		if lm.SupportReference && lm.MaxReferenceImages < 1 {
			lm.MaxReferenceImages = 1
		}
		if lm.SupportedSizes == "" {
			lm.SupportedSizes = defaultSizes(lm.Function)
		}
		models = append(models, lm)
	}
	sort.Slice(models, func(i, j int) bool {
		if models[i].Source == models[j].Source {
			return models[i].ID < models[j].ID
		}
		return models[i].Source < models[j].Source
	})
	if err := store.Update(func(c *AppConfig) { c.Models = models }); err != nil {
		jsonResp(w, 500, "模型写入MySQL失败: "+err.Error(), nil)
		return
	}
	jsonResp(w, 200, "同步成功", map[string]int{"count": len(models)})
}

func handleModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	cloudReason := ""
	cloudDown := false
	customUnavailable := false
	if cfg.CloudBaseURL != "" && cfg.PID != "" && cfg.APIKey != "" && cfg.AuthCode != "" {
		statusOK, statusMsg := checkCloudOnline(r)
		if !statusOK {
			cloudDown = true
			cloudReason = statusMsg
		}
		_, code, msg, err := verifyCloudLicense(r)
		if err != nil {
			if cloudReason == "" {
				cloudReason = err.Error()
			}
		} else if code != 200 {
			if cloudReason == "" {
				cloudReason = msg
			}
			customUnavailable = true
		}
		cfg = store.Get()
	} else {
		cloudDown = true
	}
	if (cfg.AuthVersion != "pro" && cfg.AuthVersion != "paid") || !cfg.MonthlyFeeActive {
		customUnavailable = true
		if cloudReason == "" {
			cloudReason = "自定义模型月租到期，请到云端开通/续费"
		}
	}
	cloudOK := cfg.CloudBaseURL != "" && cfg.PID != "" && cfg.APIKey != "" && cfg.AuthCode != "" && cloudReason == ""
	models := make([]LocalModel, len(cfg.Models))
	copy(models, cfg.Models)
	for i := range models {
		models[i].Visible = !models[i].Hidden
	}
	if !cloudOK || customUnavailable {
		for i := range models {
			if cloudDown || (customUnavailable && models[i].Source == "custom") {
				models[i].Available = false
				models[i].UnavailableReason = cloudUnavailableReason(cfg, cloudReason, cloudDown)
			}
		}
	}
	jsonResp(w, 200, "success", models)
}

func checkCloudOnline(r *http.Request) (bool, string) {
	cfg := store.Get()
	cfg.SiteDomain = requestDomain(r)
	cfg.SiteURL = siteURLFromRequest(r)
	if authCode := domainAuthCode(cfg.PID, cfg.APIKey, cfg.SiteDomain); authCode != "" {
		cfg.AuthCode = authCode
	}
	resp, err := cloudRequest(cfg, http.MethodGet, "/api/cloud/status", nil)
	if err != nil {
		return false, err.Error()
	}
	if resp.Code != 200 {
		return false, resp.Msg
	}
	var data map[string]interface{}
	if len(resp.Data) > 0 {
		_ = json.Unmarshal(resp.Data, &data)
	}
	updateCloudEntitlements(data)
	status := strings.ToLower(fmt.Sprintf("%v", data["status"]))
	connected, _ := data["connected"].(bool)
	if !connected || (status != "ok" && status != "normal" && status != "warning" && status != "online") {
		return false, "云端连接异常"
	}
	if cloudAPI, ok := data["cloud_api"].(map[string]interface{}); ok && cloudAPI["maintenance"] == true {
		return false, "云端维护中"
	}
	return true, ""
}

func updateCloudEntitlements(data map[string]interface{}) {
	if data == nil {
		return
	}
	perms, _ := data["permissions"].(map[string]interface{})
	if perms == nil {
		perms = map[string]interface{}{}
	}
	authVersion := stringFromAny(firstNonNil(perms["auth_version"], data["auth_version"]))
	authExpireAt := unixFromAny(firstNonNil(perms["auth_expire_time"], data["auth_expire_time"]))
	monthlyExpAt := unixFromAny(firstNonNil(perms["monthly_fee_exp"], data["monthly_fee_exp"]))
	monthlyActive := boolFromAny(firstNonNil(perms["monthly_fee_active"], data["monthly_fee_active"]))
	_ = store.Update(func(c *AppConfig) {
		if authVersion != "" {
			c.AuthVersion = authVersion
		}
		c.AuthExpireAt = authExpireAt
		c.MonthlyFeeExpAt = monthlyExpAt
		c.MonthlyFeeActive = monthlyActive
	})
}

func firstNonNil(values ...interface{}) interface{} {
	for _, v := range values {
		if v != nil {
			return v
		}
	}
	return nil
}

func stringFromAny(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func boolFromAny(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

func unixFromAny(v interface{}) int64 {
	s := stringFromAny(v)
	if s == "" {
		return 0
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Unix()
	}
	layouts := []string{"2006-01-02T15:04:05Z07:00", "2006-01-02 15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t.Unix()
		}
	}
	return 0
}

func cloudUnavailableReason(cfg AppConfig, reason string, cloudDown bool) string {
	if cfg.CloudBaseURL == "" || cfg.PID == "" || cfg.APIKey == "" || cfg.AuthCode == "" {
		return "云端配置未完成，模型已暂停使用"
	}
	if cloudDown {
		return "云端连接异常，模型已暂停使用"
	}
	if strings.Contains(reason, "授权") || strings.Contains(reason, "过期") || strings.Contains(reason, "月租") || strings.Contains(reason, "免费") {
		return "自定义模型月租到期，请到云端开通/续费"
	}
	return "云端连接异常，模型已暂停使用"
}

func handleModelPricing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct {
		ID                 uint     `json:"id"`
		Source             string   `json:"source"`
		LocalName          string   `json:"local_name"`
		ModelName          string   `json:"model_name"`
		LocalGroup         string   `json:"local_group"`
		LocalDescription   string   `json:"local_description"`
		SellInputPrice     float64  `json:"sell_input_price"`
		SellOutputPrice    float64  `json:"sell_output_price"`
		SellCachePrice     float64  `json:"sell_cache_price"`
		SellImagePrice     float64  `json:"sell_image_price"`
		SellVideoPrice     float64  `json:"sell_video_price"`
		ImageDiamonds      int64    `json:"image_diamonds"`
		VideoDiamonds      int64    `json:"video_diamonds"`
		EnabledAbilities   []string `json:"enabled_abilities"`
		SupportReference   bool     `json:"support_reference"`
		MaxReferenceImages int      `json:"max_reference_images"`
		SupportedSizes     string   `json:"supported_sizes"`
		Recommend          bool     `json:"recommend"`
		SortOrder          int      `json:"sort_order"`
		Tags               string   `json:"tags"`
		VIPOnly            bool     `json:"vip_only"`
		NewUserVisible     bool     `json:"new_user_visible"`
		Visible            *bool    `json:"visible"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	if req.ModelName == "" && req.ID == 0 {
		jsonResp(w, 400, "模型标识不能为空", nil)
		return
	}
	if req.SellInputPrice < 0 || req.SellOutputPrice < 0 || req.SellCachePrice < 0 || req.SellImagePrice < 0 || req.SellVideoPrice < 0 || req.ImageDiamonds < 0 || req.VideoDiamonds < 0 {
		jsonResp(w, 400, "售卖配置不能小于0", nil)
		return
	}
	if req.Source == "" {
		req.Source = "official"
	}
	found := false
	if err := store.Update(func(c *AppConfig) {
		for i := range c.Models {
			matched := false
			if req.ID > 0 {
				matched = c.Models[i].Source == req.Source && c.Models[i].ID == req.ID
			}
			if !matched && req.ID == 0 {
				matched = c.Models[i].Source == req.Source && c.Models[i].ModelName == req.ModelName
			}
			if matched {
				c.Models[i].LocalName = strings.TrimSpace(req.LocalName)
				c.Models[i].LocalGroup = req.LocalGroup
				c.Models[i].LocalDescription = req.LocalDescription
				if req.Visible != nil {
					c.Models[i].Hidden = !*req.Visible
				}
				c.Models[i].SellInputPrice = req.SellInputPrice
				c.Models[i].SellOutputPrice = req.SellOutputPrice
				c.Models[i].SellCachePrice = req.SellCachePrice
				c.Models[i].SellImagePrice = req.SellImagePrice
				c.Models[i].SellVideoPrice = req.SellVideoPrice
				c.Models[i].ImageDiamonds = req.ImageDiamonds
				c.Models[i].VideoDiamonds = req.VideoDiamonds
				c.Models[i].Recommend = req.Recommend
				c.Models[i].SortOrder = req.SortOrder
				c.Models[i].Tags = strings.TrimSpace(req.Tags)
				c.Models[i].VIPOnly = req.VIPOnly
				c.Models[i].NewUserVisible = req.NewUserVisible
				found = true
			}
		}
	}); err != nil {
		jsonResp(w, 500, "模型配置写入MySQL失败: "+err.Error(), nil)
		return
	}
	if !found {
		jsonResp(w, 404, "模型不存在", nil)
		return
	}
	jsonResp(w, 200, "保存成功", nil)
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		jsonResp(w, 200, "success", store.Get().Users)
		return
	}
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req ClientUser
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	if strings.TrimSpace(req.Username) == "" {
		jsonResp(w, 400, "用户名不能为空", nil)
		return
	}
	if req.ID == "" {
		req.ID = randomToken()
		req.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	}
	if req.Status == 0 {
		req.Status = 1
	}
	old := store.Get()
	updated := false
	if err := store.Update(func(c *AppConfig) {
		for i := range c.Users {
			if c.Users[i].ID == req.ID {
				c.Users[i] = req
				updated = true
				return
			}
		}
		c.Users = append(c.Users, req)
	}); err != nil {
		jsonResp(w, 500, "用户写入MySQL失败: "+err.Error(), nil)
		return
	}
	addAdminLog(r, "save_user", req.ID, req.Username)
	if updated {
		addAssetFlowForUser(req.ID, "adjust", "admin_edit", req.Balance-userBalance(old, req.ID), req.Diamonds-userDiamonds(old, req.ID), "", "后台保存用户资产")
	}
	if updated {
		jsonResp(w, 200, "用户已更新", req)
	} else {
		jsonResp(w, 200, "用户已创建", req)
	}
}

func handlePackages(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		jsonResp(w, 200, "success", store.Get().Packages)
		return
	}
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req UserPackage
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		jsonResp(w, 400, "套餐名称不能为空", nil)
		return
	}
	if req.Price < 0 {
		jsonResp(w, 400, "价格不能小于0", nil)
		return
	}
	if req.ID == "" {
		req.ID = randomToken()
		req.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	}
	if req.Status == 0 {
		req.Status = 1
	}
	updated := false
	if err := store.Update(func(c *AppConfig) {
		for i := range c.Packages {
			if c.Packages[i].ID == req.ID {
				c.Packages[i] = req
				updated = true
				return
			}
		}
		c.Packages = append(c.Packages, req)
	}); err != nil {
		jsonResp(w, 500, "套餐写入MySQL失败: "+err.Error(), nil)
		return
	}
	addAdminLog(r, "save_package", req.ID, req.Name)
	if updated {
		jsonResp(w, 200, "套餐已更新", req)
	} else {
		jsonResp(w, 200, "套餐已创建", req)
	}
}

func handleLocalLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	filterType := strings.TrimSpace(r.URL.Query().Get("type"))
	filterStatus := strings.TrimSpace(r.URL.Query().Get("status"))
	keyword := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("keyword")))
	if logs, ok := queryAllUsageLogsDB(filterType, filterStatus, keyword, 500); ok {
		jsonResp(w, 200, "success", logs)
		return
	}
	logs := store.Get().Logs
	if filterType != "" || filterStatus != "" || keyword != "" {
		filtered := make([]UsageLog, 0, len(logs))
		for _, l := range logs {
			if filterType != "" && l.Type != filterType {
				continue
			}
			if filterStatus != "" && l.Status != filterStatus {
				continue
			}
			if keyword != "" {
				if !strings.Contains(strings.ToLower(l.Username), keyword) &&
					!strings.Contains(strings.ToLower(l.ModelName), keyword) &&
					!strings.Contains(strings.ToLower(l.Prompt), keyword) {
					continue
				}
			}
			filtered = append(filtered, l)
		}
		logs = filtered
	}
	jsonResp(w, 200, "success", logs)
}

func handleAssetFlows(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	if items, ok := queryAssetFlowsDB(strings.TrimSpace(r.URL.Query().Get("user_id")), 300); ok {
		jsonResp(w, 200, "success", items)
		return
	}
	cfg := store.Get()
	items := cfg.AssetFlows
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if userID != "" {
		out := []AssetFlow{}
		for _, f := range items {
			if f.UserID == userID {
				out = append(out, f)
			}
		}
		items = out
	}
	if len(items) > 300 {
		items = items[:300]
	}
	jsonResp(w, 200, "success", items)
}

func queryAssetFlowsDB(userID string, limit int) ([]AssetFlow, bool) {
	if bizDB == nil {
		return nil, false
	}
	if limit <= 0 {
		limit = 100
	}
	q := `SELECT id,user_id,username,type,scene,balance_delta,diamonds_delta,balance_after,diamonds_after,ref_id,remark,COALESCE(DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'),'') FROM asset_flows`
	args := []interface{}{}
	if userID != "" {
		q += ` WHERE user_id = ?`
		args = append(args, userID)
	}
	q += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := bizDB.Query(q, args...)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	out := []AssetFlow{}
	for rows.Next() {
		var f AssetFlow
		if rows.Scan(&f.ID, &f.UserID, &f.Username, &f.Type, &f.Scene, &f.BalanceDelta, &f.DiamondsDelta, &f.BalanceAfter, &f.DiamondsAfter, &f.RefID, &f.Remark, &f.CreatedAt) == nil {
			out = append(out, f)
		}
	}
	return out, true
}

func handleAdminLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	items := store.Get().AdminLogs
	if len(items) > 300 {
		items = items[:300]
	}
	jsonResp(w, 200, "success", items)
}

func handleNotifications(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		items := store.Get().Notifications
		if len(items) > 100 {
			items = items[:100]
		}
		jsonResp(w, 200, "success", items)
		return
	}
	if r.Method == http.MethodPost {
		_ = store.Update(func(c *AppConfig) {
			for i := range c.Notifications {
				c.Notifications[i].Read = true
			}
		})
		jsonResp(w, 200, "已全部标记为已读", nil)
		return
	}
	jsonResp(w, 405, "method not allowed", nil)
}

func handleInspectTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	fixed := inspectStuckTasks(true)
	addAdminLog(r, "inspect_tasks", "tasks", fmt.Sprintf("修复%d个异常任务", fixed))
	jsonResp(w, 200, "巡检完成", map[string]int{"fixed": fixed})
}

func handleRepairPayOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct {
		OrderNo string `json:"order_no"`
		Remark  string `json:"remark"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	req.OrderNo = strings.TrimSpace(req.OrderNo)
	if req.OrderNo == "" {
		jsonResp(w, 400, "订单号不能为空", nil)
		return
	}
	if !repairPayOrder(req.OrderNo, firstString(req.Remark, "后台手动补单")) {
		jsonResp(w, 404, "订单不存在或已支付", nil)
		return
	}
	addAdminLog(r, "repair_pay_order", req.OrderNo, req.Remark)
	jsonResp(w, 200, "补单成功", nil)
}

func handleBackupExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=zz-client-backup.json")
	_ = json.NewEncoder(w).Encode(store.Get())
}

func handleBackupImport(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, 400, "当前版本使用全新商业化表结构，已关闭旧JSON配置导入", nil)
}

func handleSiteSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		jsonResp(w, 200, "success", store.Get().SiteSettings)
		return
	}
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req SiteSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	if strings.TrimSpace(req.SiteName) == "" {
		req.SiteName = "AI Cloud H5"
	}
	if err := store.Update(func(c *AppConfig) { c.SiteSettings = req }); err != nil {
		jsonResp(w, 500, "站点配置写入MySQL失败: "+err.Error(), nil)
		return
	}
	jsonResp(w, 200, "保存成功", req)
}

func handleH5Config(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	rewriteCost := promptRewriteCostText(cfg.SiteSettings)
	jsonResp(w, 200, "success", map[string]interface{}{
		"site":           cfg.SiteSettings,
		"prompt_rewrite": map[string]interface{}{"enabled": cfg.SiteSettings.PromptRewriteEnabled, "billing": cfg.SiteSettings.PromptRewriteBilling, "cost_text": rewriteCost},
		"pay": map[string]interface{}{
			"enabled":        cfg.PaySettings.Enabled,
			"alipay_enabled": cfg.PaySettings.AlipayEnabled,
			"wxpay_enabled":  cfg.PaySettings.WxpayEnabled,
		},
	})
}

func handleH5AssetFlows(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	if items, ok := queryAssetFlowsDB(user.ID, 100); ok {
		jsonResp(w, 200, "success", items)
		return
	}
	items := []AssetFlow{}
	for _, f := range store.Get().AssetFlows {
		if f.UserID == user.ID {
			items = append(items, f)
		}
	}
	if len(items) > 100 {
		items = items[:100]
	}
	jsonResp(w, 200, "success", items)
}

func handleH5Works(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	user, ok := h5CurrentUser(r)
	items := []UserWork{}
	for _, w := range store.Get().Works {
		if w.Public || (ok && w.UserID == user.ID) {
			items = append(items, w)
		}
	}
	if len(items) > 100 {
		items = items[:100]
	}
	jsonResp(w, 200, "success", items)
}

func handleH5WorkAction(w http.ResponseWriter, r *http.Request) {
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	logID := strings.TrimPrefix(r.URL.Path, "/api/h5/works/")
	if logID == "" {
		jsonResp(w, 400, "任务ID不能为空", nil)
		return
	}
	if r.Method == http.MethodPost {
		created := false
		_ = store.Update(func(c *AppConfig) {
			for _, w := range c.Works {
				if w.LogID == logID && w.UserID == user.ID {
					created = true
					return
				}
			}
			for _, l := range c.Logs {
				if l.ID == logID && l.UserID == user.ID && l.Status == "succeeded" {
					media := mediaURLsFromLog(l)
					if len(media) == 0 {
						return
					}
					work := UserWork{ID: randomToken(), UserID: user.ID, Username: user.Username, LogID: l.ID, Type: l.Type, Title: firstString(truncateText(l.Prompt, 32), l.ModelName), Prompt: l.Prompt, Media: media, Public: true, CreatedAt: time.Now().Format("2006-01-02 15:04:05")}
					c.Works = append([]UserWork{work}, c.Works...)
					insertWorkDB(work)
					created = true
					return
				}
			}
		})
		if !created {
			jsonResp(w, 400, "作品不可保存或已保存", nil)
			return
		}
		jsonResp(w, 200, "已保存到作品库", nil)
		return
	}
	jsonResp(w, 405, "method not allowed", nil)
}

func handleH5Users(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	user.Password = ""
	jsonResp(w, 200, "success", []ClientUser{user})
}

var h5EmailCodes = struct {
	sync.Mutex
	Items map[string]struct {
		Code string
		Exp  int64
	}
}{Items: map[string]struct {
	Code string
	Exp  int64
}{}}

func handleH5EmailCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct {
		Email string `json:"email"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" {
		jsonResp(w, 400, "请输入邮箱", nil)
		return
	}
	cfg := store.Get()
	if !cfg.SiteSettings.EmailRegisterEnabled {
		jsonResp(w, 400, "邮箱注册未开启", nil)
		return
	}
	code := fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	if err := sendLocalSMTP(cfg.SiteSettings, req.Email, "H5 注册验证码", "您的验证码是: "+code+"，10分钟内有效。"); err != nil {
		jsonResp(w, 500, "验证码发送失败: "+err.Error(), nil)
		return
	}
	h5EmailCodes.Lock()
	h5EmailCodes.Items[req.Email] = struct {
		Code string
		Exp  int64
	}{code, time.Now().Add(10 * time.Minute).Unix()}
	h5EmailCodes.Unlock()
	jsonResp(w, 200, "验证码已发送", nil)
}

func handleH5Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct{ Username, Nickname, Email, Password, EmailCode string }
	_ = json.NewDecoder(r.Body).Decode(&req)
	settings := store.Get().SiteSettings
	if !settings.RegisterEnabled {
		jsonResp(w, 400, "注册已关闭", nil)
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	if req.Username == "" || req.Password == "" {
		jsonResp(w, 400, "请输入账号和密码", nil)
		return
	}
	if settings.EmailRegisterEnabled {
		if req.Email == "" {
			jsonResp(w, 400, "请输入邮箱", nil)
			return
		}
		if !verifyH5EmailCode(req.Email, req.EmailCode) {
			jsonResp(w, 400, "邮箱验证码错误或已过期", nil)
			return
		}
	}
	var created ClientUser
	errMsg := ""
	if err := store.Update(func(c *AppConfig) {
		for _, u := range c.Users {
			if strings.EqualFold(u.Username, req.Username) || (req.Email != "" && strings.EqualFold(u.Email, req.Email)) {
				errMsg = "账号或邮箱已存在"
				return
			}
		}
		created = ClientUser{ID: randomToken(), Username: req.Username, Nickname: firstString(req.Nickname, req.Username), Email: req.Email, Password: hashPassword(req.Password), Balance: settings.SignupBonusBalance, Diamonds: settings.SignupBonusDiamonds, Status: 1, CreatedAt: time.Now().Format("2006-01-02 15:04:05")}
		c.Users = append([]ClientUser{created}, c.Users...)
		if created.Balance > 0 || created.Diamonds > 0 {
			appendAssetFlow(c, created, "bonus", "signup", created.Balance, created.Diamonds, created.ID, "注册送资产")
		}
	}); err != nil {
		jsonResp(w, 500, "注册写入MySQL失败: "+err.Error(), nil)
		return
	}
	if errMsg != "" {
		jsonResp(w, 400, errMsg, nil)
		return
	}
	created.Password = ""
	jsonResp(w, 200, "注册成功", map[string]interface{}{"token": h5Token(created.ID), "user": created})
}

func handleH5Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct{ Account, Password string }
	_ = json.NewDecoder(r.Body).Decode(&req)
	for _, u := range store.Get().Users {
		if (strings.EqualFold(u.Username, req.Account) || strings.EqualFold(u.Email, req.Account)) && u.Status == 1 && checkPassword(req.Password, u.Password) {
			u.Password = ""
			jsonResp(w, 200, "登录成功", map[string]interface{}{"token": h5Token(u.ID), "user": u})
			return
		}
	}
	jsonResp(w, 400, "账号或密码错误", nil)
}

func handleH5PromptRewrite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct {
		Text     string `json:"text"`
		Scene    string `json:"scene"`
		Previous string `json:"previous"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		jsonResp(w, 400, "请输入要扩写的内容", nil)
		return
	}
	cfg := store.Get()
	set := cfg.SiteSettings
	if !set.PromptRewriteEnabled {
		jsonResp(w, 400, "AI帮写未开启", nil)
		return
	}
	model, ok := findLocalModel(cfg, set.PromptRewriteModelSource, set.PromptRewriteModelName, set.PromptRewriteModelID)
	if !ok {
		jsonResp(w, 400, "AI帮写模型未配置或不可用", nil)
		return
	}
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	userIdx := -1
	for i := range cfg.Users {
		if cfg.Users[i].ID == user.ID {
			userIdx = i
			break
		}
	}
	if userIdx < 0 {
		jsonResp(w, 401, "用户不存在或已禁用", nil)
		return
	}
	costDiamonds := int64(0)
	estimated := 0.0
	if set.PromptRewriteBilling == "diamonds" {
		costDiamonds = set.PromptRewriteDiamonds
		if cfg.Users[userIdx].Diamonds < costDiamonds {
			jsonResp(w, 400, "钻石不足", nil)
			return
		}
	}
	if set.PromptRewriteBilling == "tokens" {
		estimated = estimatePromptRewriteCost(set, model, req.Text)
		if cfg.Users[userIdx].Balance < estimated {
			jsonResp(w, 400, "余额不足", nil)
			return
		}
	}
	scene := strings.ToLower(strings.TrimSpace(req.Scene))
	prefix := "请将下面的简短描述扩写成适合AI生成图片的高质量中文提示词，包含主体、场景、风格、构图、光影、色彩、细节和质感。只输出提示词，不要解释。描述："
	if scene == "video" {
		prefix = "请将下面的简短描述扩写成适合AI生成视频的高质量中文提示词，包含主体、场景、动作变化、镜头运动、节奏、光影、风格和画面细节。只输出提示词，不要解释。描述："
	}
	if strings.TrimSpace(req.Previous) != "" {
		prefix += "\n用户不满意上一版，请保留核心意图但换一种表达和结构，避免重复上一版开头和句式，增加新的细节与创意。上一版：" + strings.TrimSpace(req.Previous) + "\n原始描述："
	}
	prompt := prefix + req.Text
	resp, err := cloudRequest(cfg, http.MethodPost, "/api/cloud/chat", map[string]interface{}{"source": model.Source, "model_id": model.ID, "model": model.ModelName, "message": prompt, "max_tokens": maxInt(model.MaxTokens, 800)})
	if err != nil {
		jsonResp(w, 500, err.Error(), nil)
		return
	}
	if resp.Code != 200 {
		jsonResp(w, resp.Code, resp.Msg, failurePayload("cloud_rejected", resp.Msg, resp.Data))
		return
	}
	text := chatTextFromCloud(resp.Data)
	if text == "" {
		text = req.Text
	}
	charge := 0.0
	if set.PromptRewriteBilling == "tokens" {
		charge = promptRewriteChargeFromCloud(resp.Data, set, model, estimated)
	}
	created := time.Now().Format("2006-01-02 15:04:05")
	if err := store.Update(func(c *AppConfig) {
		if set.PromptRewriteBilling == "diamonds" && userIdx < len(c.Users) && c.Users[userIdx].Diamonds >= costDiamonds {
			c.Users[userIdx].Diamonds -= costDiamonds
			appendAssetFlow(c, c.Users[userIdx], "consume", "prompt_rewrite", 0, -costDiamonds, "", "AI帮写扣除钻石")
		}
		if set.PromptRewriteBilling == "tokens" && userIdx < len(c.Users) && c.Users[userIdx].Balance >= charge {
			c.Users[userIdx].Balance -= charge
			appendAssetFlow(c, c.Users[userIdx], "consume", "prompt_rewrite", -charge, 0, "", "AI帮写扣除余额")
		}
		c.Logs = append([]UsageLog{{ID: randomToken(), UserID: user.ID, Username: user.Username, Type: "prompt_rewrite", ModelName: model.ModelName, Status: "succeeded", Amount: charge, Diamonds: costDiamonds, Prompt: req.Text, Result: string(resp.Data), Remark: "AI帮写提示词", CreatedAt: created}}, c.Logs...)
	}); err != nil {
		jsonResp(w, 500, "AI帮写扣费写入MySQL失败: "+err.Error(), nil)
		return
	}
	tokens := promptRewriteTokensFromCloud(resp.Data)
	msg := "本次改写成功"
	if set.PromptRewriteBilling == "diamonds" {
		msg = fmt.Sprintf("本次消耗%d钻石", costDiamonds)
	}
	if set.PromptRewriteBilling == "tokens" {
		msg = fmt.Sprintf("本次消耗%d token / ¥%.6f", tokens, charge)
	}
	if set.PromptRewriteBilling == "free" || set.PromptRewriteBilling == "" {
		msg = "本次改写成功，免费"
	}
	jsonResp(w, 200, msg, map[string]interface{}{"text": text, "cost_text": promptRewriteCostText(set), "tokens": tokens, "charge": charge, "diamonds": costDiamonds})
}

func handleH5Profile(w http.ResponseWriter, r *http.Request) {
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	if r.Method == http.MethodGet {
		user.Password = ""
		jsonResp(w, 200, "success", user)
		return
	}
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct{ Nickname, Password, OldPassword string }
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := store.Update(func(c *AppConfig) {
		for i := range c.Users {
			if c.Users[i].ID == user.ID {
				if strings.TrimSpace(req.Nickname) != "" {
					c.Users[i].Nickname = strings.TrimSpace(req.Nickname)
				}
				if req.Password != "" && checkPassword(req.OldPassword, c.Users[i].Password) {
					c.Users[i].Password = hashPassword(req.Password)
				}
				return
			}
		}
	}); err != nil {
		jsonResp(w, 500, "用户资料写入MySQL失败: "+err.Error(), nil)
		return
	}
	jsonResp(w, 200, "保存成功", nil)
}

func handleH5Models(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	cfg := store.Get()
	items := []LocalModel{}
	for _, m := range cfg.Models {
		m.Function = normalizeLocalFunction(m.Function)
		if m.Source == "" {
			m.Source = "official"
		}
		if m.Hidden || !m.Available || strings.TrimSpace(m.ModelName) == "" {
			continue
		}
		if m.VIPOnly && !h5UserVIP(r) {
			continue
		}
		items = append(items, m)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].SortOrder > items[j].SortOrder })
	jsonResp(w, 200, "success", items)
}

func handleH5Packages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	items := []UserPackage{}
	for _, p := range store.Get().Packages {
		if p.Status == 1 {
			items = append(items, p)
		}
	}
	jsonResp(w, 200, "success", items)
}

func handleH5Call(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct {
		UserID         string   `json:"user_id"`
		ID             uint     `json:"id"`
		ModelName      string   `json:"model_name"`
		Source         string   `json:"source"`
		Function       string   `json:"function"`
		Prompt         string   `json:"prompt"`
		N              int      `json:"n"`
		Size           string   `json:"size"`
		AspectRatio    string   `json:"aspect_ratio"`
		ResponseFormat string   `json:"response_format"`
		Duration       string   `json:"duration"`
		Image          string   `json:"image"`
		Images         []string `json:"images"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	if req.ModelName == "" && req.ID == 0 {
		jsonResp(w, 400, "请选择模型", nil)
		return
	}
	if req.Prompt == "" {
		jsonResp(w, 400, "请输入内容", nil)
		return
	}
	cfg := store.Get()
	if !cfg.SiteSettings.H5Enabled {
		jsonResp(w, 403, "H5 已关闭", nil)
		return
	}
	if blockedPrompt(cfg.SiteSettings, req.Prompt) {
		jsonResp(w, 400, "内容包含敏感词，请修改后重试", nil)
		return
	}
	if !rateAllow("call:"+clientIP(r), cfg.SiteSettings.UserRateLimitPerMinute) {
		jsonResp(w, 429, "操作太频繁，请稍后再试", nil)
		return
	}
	model, ok := findLocalModel(cfg, req.Source, req.ModelName, req.ID)
	if !ok {
		jsonResp(w, 400, "模型不可用：请先在后台同步模型", nil)
		return
	}
	if model.Hidden {
		jsonResp(w, 400, "模型不可用：后台已隐藏该模型", nil)
		return
	}
	if !model.Available {
		jsonResp(w, 400, firstString(model.UnavailableReason, "模型不可用：云端模型或通道不可用"), nil)
		return
	}
	if strings.TrimSpace(model.ModelName) == "" {
		jsonResp(w, 400, "模型不可用：模型标识为空，请重新同步模型", nil)
		return
	}
	current, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	userIdx := -1
	for i := range cfg.Users {
		if cfg.Users[i].ID == current.ID {
			userIdx = i
			break
		}
	}
	if userIdx < 0 {
		jsonResp(w, 401, "用户不存在或已禁用", nil)
		return
	}
	user := cfg.Users[userIdx]
	if model.VIPOnly && !userVIP(user) {
		jsonResp(w, 403, "该模型仅会员可用", nil)
		return
	}
	fn := normalizeLocalFunction(firstString(req.Function, model.Function))
	referenceImages := normalizeOpenAIImages(req.Image, req.Images, model)
	if fn == "image" {
		cost := model.ImageDiamonds
		if cost <= 0 {
			cost = 10
		}
		if user.Diamonds < cost {
			jsonResp(w, 400, "用户钻石不足", nil)
			return
		}
		logID := randomToken()
		createdAt := time.Now().Format("2006-01-02 15:04:05")
		pendingLog := UsageLog{ID: logID, UserID: user.ID, Username: user.Username, Type: "image", ModelName: model.ModelName, Status: "submitting", Diamonds: cost, Prompt: req.Prompt, Remark: "图片生成提交中", CreatedAt: createdAt}
		if err := store.Update(func(c *AppConfig) { c.Logs = append([]UsageLog{pendingLog}, c.Logs...); insertUsageLogDB(pendingLog) }); err != nil {
			jsonResp(w, 500, "图片任务记录写入MySQL失败: "+err.Error(), nil)
			return
		}
		payload := map[string]interface{}{"source": model.Source, "model_id": model.ID, "model": model.ModelName, "prompt": req.Prompt, "n": maxInt(req.N, 1), "size": req.Size, "aspect_ratio": req.AspectRatio, "response_format": firstString(req.ResponseFormat, "url"), "client_request_id": logID}
		addOpenAIImages(payload, referenceImages)
		resp, err := cloudRequest(cfg, http.MethodPost, "/api/cloud/images", payload)
		if err != nil {
			markLocalLogSubmitted(logID, "云端提交状态未知，正在后台同步确认: "+err.Error())
			jsonResp(w, 202, "提交状态未知：站长客户端未收到云端确认，正在后台按 client_request_id 查询", map[string]interface{}{"request_id": logID, "client_request_id": logID, "status": "submitted", "submission_status": "submit_unknown", "cloud_task_created": false, "upstream_submitted": false, "function": "image", "error_msg": err.Error()})
			return
		}
		if resp.Code != 200 {
			markLocalLogFailedWithResult(logID, resp.Msg, resp.Data)
			jsonResp(w, resp.Code, resp.Msg, failurePayload("cloud_rejected", resp.Msg, resp.Data))
			return
		}
		taskNo := taskNoFromRaw(resp.Data)
		if err := store.Update(func(c *AppConfig) {
			if c.Users[userIdx].Diamonds >= cost {
				c.Users[userIdx].Diamonds -= cost
				appendAssetFlow(c, c.Users[userIdx], "consume", "image", 0, -cost, logID, "图片生成扣除钻石")
			}
			updateLocalLog(c, logID, taskNo, initialRecordStatus(resp.Data), string(resp.Data), "图片生成扣除钻石")
		}); err != nil {
			jsonResp(w, 500, "图片任务扣费写入MySQL失败: "+err.Error(), nil)
			return
		}
		jsonResp(w, 200, "图片任务已提交", json.RawMessage(resp.Data))
		return
	}
	if fn == "video" {
		cost := model.VideoDiamonds
		if cost <= 0 {
			cost = 50
		}
		if user.Diamonds < cost {
			jsonResp(w, 400, "用户钻石不足", nil)
			return
		}
		logID := randomToken()
		createdAt := time.Now().Format("2006-01-02 15:04:05")
		pendingLog := UsageLog{ID: logID, UserID: user.ID, Username: user.Username, Type: "video", ModelName: model.ModelName, Status: "submitting", Diamonds: cost, Prompt: req.Prompt, Remark: "视频生成提交中", CreatedAt: createdAt}
		if err := store.Update(func(c *AppConfig) { c.Logs = append([]UsageLog{pendingLog}, c.Logs...); insertUsageLogDB(pendingLog) }); err != nil {
			jsonResp(w, 500, "视频任务记录写入MySQL失败: "+err.Error(), nil)
			return
		}
		duration := normalizeSupportedLocalDuration(req.Duration, model.SupportedDurations)
		payload := map[string]interface{}{"source": model.Source, "model_id": model.ID, "model": model.ModelName, "prompt": req.Prompt, "size": req.Size, "aspect_ratio": req.AspectRatio, "duration": duration, "client_request_id": logID}
		addOpenAIImages(payload, referenceImages)
		userID := user.ID
		go func(cfg AppConfig, model LocalModel, payload map[string]interface{}, logID, userID string, cost int64) {
			resp, err := cloudRequest(cfg, http.MethodPost, "/api/cloud/videos", payload)
			if err != nil {
				markLocalLogSubmitted(logID, "云端提交状态未知，正在后台同步确认: "+err.Error())
				return
			}
			if resp.Code != 200 {
				markLocalLogFailedWithResult(logID, resp.Msg, resp.Data)
				return
			}
			taskNo := taskNoFromRaw(resp.Data)
			if err := store.Update(func(c *AppConfig) {
				for i := range c.Users {
					if c.Users[i].ID == userID && c.Users[i].Diamonds >= cost {
						c.Users[i].Diamonds -= cost
						appendAssetFlow(c, c.Users[i], "consume", "video", 0, -cost, logID, "视频生成扣除钻石")
						break
					}
				}
				updateLocalLog(c, logID, taskNo, initialRecordStatus(resp.Data), string(resp.Data), "视频生成扣除钻石")
			}); err != nil {
				log.Printf("视频任务扣费写入MySQL失败: %v", err)
				markLocalLogSubmitted(logID, "视频任务已提交，但本地扣费写入MySQL失败: "+err.Error())
			}
		}(cfg, model, payload, logID, userID, cost)
		jsonResp(w, 202, "视频任务已提交，正在后台生成", map[string]interface{}{"request_id": logID, "client_request_id": logID, "status": "submitting", "submission_status": "cloud_queued", "function": "video"})
		return
	}
	estimated := estimateUserChatCost(model, req.Prompt)
	if user.Balance < estimated {
		jsonResp(w, 400, "用户余额不足", nil)
		return
	}
	logID := randomToken()
	createdAt := time.Now().Format("2006-01-02 15:04:05")
	pendingLog := UsageLog{ID: logID, UserID: user.ID, Username: user.Username, Type: "chat", ModelName: model.ModelName, Status: "submitting", Amount: estimated, Prompt: req.Prompt, Remark: "聊天调用提交中", CreatedAt: createdAt}
	if err := store.Update(func(c *AppConfig) { c.Logs = append([]UsageLog{pendingLog}, c.Logs...); insertUsageLogDB(pendingLog) }); err != nil {
		jsonResp(w, 500, "聊天任务记录写入MySQL失败: "+err.Error(), nil)
		return
	}
	resp, err := cloudRequest(cfg, http.MethodPost, "/api/cloud/chat", map[string]interface{}{"source": model.Source, "model_id": model.ID, "model": model.ModelName, "message": req.Prompt, "max_tokens": model.MaxTokens, "client_request_id": logID})
	if err != nil {
		markLocalLogSubmitted(logID, "云端响应超时或失败，正在后台同步结果: "+err.Error())
		jsonResp(w, 200, "聊天任务已提交，正在后台同步结果", map[string]interface{}{"request_id": logID, "client_request_id": logID, "status": "submitted", "function": "chat", "message": "正在等待云端返回结果"})
		return
	}
	if resp.Code != 200 {
		markLocalLogFailedWithResult(logID, resp.Msg, resp.Data)
		jsonResp(w, resp.Code, resp.Msg, failurePayload("cloud_rejected", resp.Msg, resp.Data))
		return
	}
	charge := chatChargeFromCloud(resp.Data, model, estimated)
	taskNo := taskNoFromRaw(resp.Data)
	if err := store.Update(func(c *AppConfig) {
		if c.Users[userIdx].Balance >= charge {
			c.Users[userIdx].Balance -= charge
			appendAssetFlow(c, c.Users[userIdx], "consume", "chat", -charge, 0, logID, "聊天调用扣除余额")
		}
		updateLocalLog(c, logID, taskNo, "succeeded", string(resp.Data), "聊天调用扣除余额", charge)
	}); err != nil {
		jsonResp(w, 500, "聊天扣费写入MySQL失败: "+err.Error(), nil)
		return
	}
	jsonResp(w, 200, "调用完成", json.RawMessage(resp.Data))
}

func handleH5ChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct {
		UserID    string              `json:"user_id"`
		ID        uint                `json:"id"`
		ModelName string              `json:"model_name"`
		Source    string              `json:"source"`
		Prompt    string              `json:"prompt"`
		Messages  []map[string]string `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	if req.Prompt == "" {
		jsonResp(w, 400, "请输入内容", nil)
		return
	}
	cfg := store.Get()
	if !cfg.SiteSettings.H5Enabled {
		jsonResp(w, 403, "H5 已关闭", nil)
		return
	}
	if blockedPrompt(cfg.SiteSettings, req.Prompt) {
		jsonResp(w, 400, "内容包含敏感词，请修改后重试", nil)
		return
	}
	if !rateAllow("chat:"+clientIP(r), cfg.SiteSettings.UserRateLimitPerMinute) {
		jsonResp(w, 429, "操作太频繁，请稍后再试", nil)
		return
	}
	model, ok := findLocalModel(cfg, req.Source, req.ModelName, req.ID)
	if !ok || normalizeLocalFunction(model.Function) != "chat" {
		jsonResp(w, 400, "聊天模型不可用", nil)
		return
	}
	current, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	userIdx := -1
	for i := range cfg.Users {
		if cfg.Users[i].ID == current.ID {
			userIdx = i
			break
		}
	}
	if userIdx < 0 {
		jsonResp(w, 401, "用户不存在或已禁用", nil)
		return
	}
	user := cfg.Users[userIdx]
	if model.VIPOnly && !userVIP(user) {
		jsonResp(w, 403, "该模型仅会员可用", nil)
		return
	}
	estimated := estimateUserChatCost(model, req.Prompt)
	if user.Balance < estimated {
		jsonResp(w, 400, "用户余额不足", nil)
		return
	}
	logID := randomToken()
	createdAt := time.Now().Format("2006-01-02 15:04:05")
	pendingLog := UsageLog{ID: logID, UserID: user.ID, Username: user.Username, Type: "chat", ModelName: model.ModelName, Status: "running", Amount: estimated, Prompt: req.Prompt, Remark: "聊天流式生成中", CreatedAt: createdAt}
	if err := store.Update(func(c *AppConfig) { c.Logs = append([]UsageLog{pendingLog}, c.Logs...); insertUsageLogDB(pendingLog) }); err != nil {
		jsonResp(w, 500, "聊天流式任务记录写入MySQL失败: "+err.Error(), nil)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	if !ok {
		return
	}
	payload := map[string]interface{}{"source": model.Source, "model_id": model.ID, "model": model.ModelName, "message": req.Prompt, "messages": normalizeChatMessages(req.Messages, req.Prompt), "max_tokens": model.MaxTokens, "stream": true, "client_request_id": logID}
	resp, err := cloudRawRequest(cfg, http.MethodPost, "/api/cloud/chat", payload)
	if err != nil {
		markLocalLogSubmitted(logID, "云端连接失败，后台同步中: "+err.Error())
		sseWrite(w, flusher, "error", streamErrorPayload("timeout", err.Error(), ""))
		return
	}
	defer resp.Body.Close()
	sseWrite(w, flusher, "task", map[string]interface{}{"client_request_id": logID, "status": "running"})
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		markLocalLogSubmitted(logID, "云端返回异常，后台同步中: "+string(body))
		sseWrite(w, flusher, "error", streamErrorPayload("submit_failed", "云端提交失败", string(body)))
		return
	}
	streamText := normalizeCloudChatStream(w, flusher, resp.Body)
	if synced := syncChatByClientRequest(cfg, logID, model, userIdx); synced {
		if streamText == "" {
			if text := latestLocalLogText(logID); text != "" {
				sseWrite(w, flusher, "final", map[string]interface{}{"message": text})
			}
		}
		sseWrite(w, flusher, "done", map[string]interface{}{"client_request_id": logID, "status": "succeeded"})
	} else {
		markLocalLogSubmitted(logID, "流式输出结束，等待云端结算同步")
		sseWrite(w, flusher, "submitted", map[string]interface{}{"client_request_id": logID, "status": "submitted"})
	}
}

func handleH5Task(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	taskNo := strings.TrimPrefix(r.URL.Path, "/api/h5/tasks/")
	if taskNo == "" {
		jsonResp(w, 400, "任务号不能为空", nil)
		return
	}
	resp, err := cloudRequest(store.Get(), http.MethodGet, "/api/cloud/tasks/"+taskNo, nil)
	if err != nil {
		jsonResp(w, 500, err.Error(), nil)
		return
	}
	if resp.Code == 200 {
		updateRecordByTask(taskNo, resp.Data)
	}
	jsonResp(w, resp.Code, resp.Msg, json.RawMessage(resp.Data))
}

func handleH5ClientTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	requestID := strings.TrimPrefix(r.URL.Path, "/api/h5/client-tasks/")
	if requestID == "" {
		jsonResp(w, 400, "请求号不能为空", nil)
		return
	}
	resp, err := cloudRequest(store.Get(), http.MethodGet, "/api/cloud/client-tasks/"+requestID, nil)
	if err != nil {
		if local := localTaskPayload(requestID); local != nil {
			jsonResp(w, 200, "success", local)
			return
		}
		jsonResp(w, 500, err.Error(), nil)
		return
	}
	if resp.Code == 200 {
		updateRecordByClientRequest(requestID, resp.Data)
	}
	if resp.Code != 200 {
		if local := localTaskPayload(requestID); local != nil {
			jsonResp(w, 200, "success", local)
			return
		}
	}
	jsonResp(w, resp.Code, resp.Msg, json.RawMessage(resp.Data))
}

func handleH5Records(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	refreshActiveRecords()
	if rows, ok := queryUsageLogsDB(user.ID, "", 100); ok {
		jsonResp(w, 200, "success", rows)
		return
	}
	logs := []UsageLog{}
	for _, item := range store.Get().Logs {
		if item.UserID == user.ID && (item.Type == "image" || item.Type == "video") {
			logs = append(logs, item)
		}
	}
	filterType := strings.TrimSpace(r.URL.Query().Get("type"))
	if filterType != "" {
		filtered := make([]UsageLog, 0, len(logs))
		for _, item := range logs {
			if item.Type == filterType {
				filtered = append(filtered, item)
			}
		}
		logs = filtered
	}
	if len(logs) > 100 {
		logs = logs[:100]
	}
	jsonResp(w, 200, "success", logs)
}

func handleH5RecordDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/h5/records/")
	if id == "" {
		jsonResp(w, 400, "任务ID不能为空", nil)
		return
	}
	refreshActiveRecords()
	if rows, ok := queryUsageLogsDB(user.ID, "", 200); ok {
		for _, item := range rows {
			if item.ID == id || item.TaskNo == id {
				jsonResp(w, 200, "success", map[string]interface{}{"record": item, "media": mediaURLsFromLog(item)})
				return
			}
		}
	}
	for _, item := range store.Get().Logs {
		if (item.ID == id || item.TaskNo == id) && item.UserID == user.ID {
			jsonResp(w, 200, "success", map[string]interface{}{"record": item, "media": mediaURLsFromLog(item)})
			return
		}
	}
	jsonResp(w, 404, "任务不存在", nil)
}

func queryUsageLogsDB(userID, filterType string, limit int) ([]UsageLog, bool) {
	if bizDB == nil || userID == "" {
		return nil, false
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	args := []interface{}{userID, "image", "video"}
	query := `SELECT id,user_id,username,type,model_name,task_no,status,amount,diamonds,tokens,prompt,result,remark,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'),IFNULL(DATE_FORMAT(synced_at,'%Y-%m-%d %H:%i:%s'),'') FROM usage_logs WHERE user_id=? AND type IN (?,?)`
	if filterType == "image" || filterType == "video" {
		query += ` AND type=?`
		args = append(args, filterType)
	}
	query += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := bizDB.Query(query, args...)
	if err != nil {
		log.Printf("查询usage_logs失败: %v", err)
		return nil, false
	}
	defer rows.Close()
	out := []UsageLog{}
	for rows.Next() {
		var item UsageLog
		if err := rows.Scan(&item.ID, &item.UserID, &item.Username, &item.Type, &item.ModelName, &item.TaskNo, &item.Status, &item.Amount, &item.Diamonds, &item.Tokens, &item.Prompt, &item.Result, &item.Remark, &item.CreatedAt, &item.SyncedAt); err == nil {
			out = append(out, item)
		}
	}
	return out, true
}

func queryAllUsageLogsDB(filterType, filterStatus, keyword string, limit int) ([]UsageLog, bool) {
	if bizDB == nil {
		return nil, false
	}
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	args := []interface{}{}
	conds := []string{"1=1"}
	if filterType != "" {
		conds = append(conds, "type=?")
		args = append(args, filterType)
	}
	if filterStatus != "" {
		conds = append(conds, "status=?")
		args = append(args, normalizeTaskStatus(filterStatus))
	}
	if keyword != "" {
		conds = append(conds, "(LOWER(username) LIKE ? OR LOWER(model_name) LIKE ? OR LOWER(prompt) LIKE ? OR LOWER(task_no) LIKE ?)")
		like := "%" + strings.ToLower(keyword) + "%"
		args = append(args, like, like, like, like)
	}
	query := `SELECT id,user_id,username,type,model_name,task_no,status,amount,diamonds,tokens,prompt,result,remark,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'),IFNULL(DATE_FORMAT(synced_at,'%Y-%m-%d %H:%i:%s'),'') FROM usage_logs WHERE ` + strings.Join(conds, " AND ") + ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := bizDB.Query(query, args...)
	if err != nil {
		log.Printf("查询全部usage_logs失败: %v", err)
		return nil, false
	}
	defer rows.Close()
	out := []UsageLog{}
	for rows.Next() {
		var item UsageLog
		if err := rows.Scan(&item.ID, &item.UserID, &item.Username, &item.Type, &item.ModelName, &item.TaskNo, &item.Status, &item.Amount, &item.Diamonds, &item.Tokens, &item.Prompt, &item.Result, &item.Remark, &item.CreatedAt, &item.SyncedAt); err == nil {
			out = append(out, item)
		}
	}
	return out, true
}

func queryActiveUsageLogsDB(limit int) []UsageLog {
	if bizDB == nil {
		return nil
	}
	if limit <= 0 || limit > 1000 {
		limit = 300
	}
	rows, err := bizDB.Query(`SELECT id,user_id,username,type,model_name,task_no,status,amount,diamonds,tokens,prompt,result,remark,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s'),IFNULL(DATE_FORMAT(synced_at,'%Y-%m-%d %H:%i:%s'),'') FROM usage_logs WHERE type IN ('image','video','chat') AND status IN ('submitting','submitted','queued','running','processing','generating','in_progress','pending','waiting') ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		log.Printf("查询活跃usage_logs失败: %v", err)
		return nil
	}
	defer rows.Close()
	out := []UsageLog{}
	for rows.Next() {
		var item UsageLog
		if err := rows.Scan(&item.ID, &item.UserID, &item.Username, &item.Type, &item.ModelName, &item.TaskNo, &item.Status, &item.Amount, &item.Diamonds, &item.Tokens, &item.Prompt, &item.Result, &item.Remark, &item.CreatedAt, &item.SyncedAt); err == nil {
			out = append(out, item)
		}
	}
	return out
}

func refreshActiveRecords() {
	recordSyncMu.Lock()
	defer recordSyncMu.Unlock()
	mergeActiveDBLogsIntoStore()
	cfg := store.Get()
	now := time.Now()
	for _, item := range cfg.Logs {
		if !recordShouldSync(item, now) {
			continue
		}
		path := ""
		if item.TaskNo != "" {
			path = "/api/cloud/tasks/" + item.TaskNo
		} else if item.ID != "" {
			path = "/api/cloud/client-tasks/" + item.ID
		}
		if path == "" {
			continue
		}
		resp, err := cloudRequest(cfg, http.MethodGet, path, nil)
		if err == nil && resp.Code == 200 {
			if item.TaskNo != "" {
				updateRecordByTask(item.TaskNo, resp.Data)
			} else {
				updateRecordByClientRequest(item.ID, resp.Data)
			}
		}
	}
	inspectStuckTasks(false)
}

func mergeActiveDBLogsIntoStore() {
	dbLogs := queryActiveUsageLogsDB(300)
	if len(dbLogs) == 0 {
		return
	}
	if err := store.Update(func(c *AppConfig) {
		seen := map[string]bool{}
		for i := range c.Logs {
			if c.Logs[i].ID != "" {
				seen[c.Logs[i].ID] = true
			}
			if c.Logs[i].TaskNo != "" {
				seen[c.Logs[i].TaskNo] = true
			}
		}
		for _, l := range dbLogs {
			if (l.ID != "" && seen[l.ID]) || (l.TaskNo != "" && seen[l.TaskNo]) {
				continue
			}
			c.Logs = append(c.Logs, l)
			if l.ID != "" {
				seen[l.ID] = true
			}
			if l.TaskNo != "" {
				seen[l.TaskNo] = true
			}
		}
	}); err != nil {
		log.Printf("合并活跃任务到内存失败: %v", err)
	}
}

func startRecordSyncLoop() {
	interval := time.Duration(maxInt(store.Get().SiteSettings.TaskSyncIntervalSeconds, 3)) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		if hasActiveRecords() {
			refreshActiveRecords()
		}
	}
}

func updateRecordByClientRequest(requestID string, raw json.RawMessage) {
	status := statusFromRaw(raw)
	if rawLooksSuccessful(raw) {
		status = "succeeded"
	}
	if status == "" {
		status = "submitted"
	}
	taskNo := taskNoFromRaw(raw)
	errMsg := errorMsgFromRaw(raw)
	updated := false
	var updatedLog UsageLog
	_ = store.Update(func(c *AppConfig) {
		for i := range c.Logs {
			if c.Logs[i].ID == requestID || c.Logs[i].TaskNo == taskNo {
				oldStatus := normalizeTaskStatus(c.Logs[i].Status)
				if taskNo != "" {
					c.Logs[i].TaskNo = taskNo
				}
				c.Logs[i].Status = status
				c.Logs[i].Result = string(raw)
				if status == "succeeded" && (c.Logs[i].Type == "image" || c.Logs[i].Type == "video") {
					if oldStatus != "succeeded" {
						settleSyncedGenerationSuccess(c, &c.Logs[i])
					}
					c.Logs[i].Remark = successChargeRemark(c.Logs[i].Type)
				} else if status == "failed" && (c.Logs[i].Type == "image" || c.Logs[i].Type == "video") {
					refundSyncedGenerationFailure(c, &c.Logs[i], firstString(errMsg, "生成任务失败，已退还钻石"))
					if errMsg != "" {
						c.Logs[i].Remark = errMsg + "，已退还钻石"
					}
				} else if errMsg != "" {
					c.Logs[i].Remark = errMsg
				}
				c.Logs[i].SyncedAt = time.Now().Format("2006-01-02 15:04:05")
				insertUsageLogDB(c.Logs[i])
				updatedLog = c.Logs[i]
				updated = true
				return
			}
		}
	})
	if !updated {
		updateUsageLogDBByRef(requestID, taskNo, status, string(raw), errMsg)
	} else if updatedLog.ID != "" {
		insertUsageLogDB(updatedLog)
	}
}

func hasActiveRecords() bool {
	now := time.Now()
	for _, item := range store.Get().Logs {
		if recordShouldSync(item, now) && (item.TaskNo != "" || item.ID != "") {
			return true
		}
	}
	return false
}

func recordShouldSync(item UsageLog, now time.Time) bool {
	if normalizeTaskStatus(item.Status) == "submitting" {
		return true
	}
	if recordActive(item.Status) {
		return true
	}
	if normalizeTaskStatus(item.Status) != "failed" {
		return false
	}
	created, ok := parseLocalTime(item.CreatedAt)
	if !ok || now.Sub(created) > 24*time.Hour {
		return false
	}
	if item.SyncedAt == "" {
		return true
	}
	synced, ok := parseLocalTime(item.SyncedAt)
	return !ok || now.Sub(synced) >= 10*time.Second
}

func recordActive(status string) bool {
	switch normalizeTaskStatus(status) {
	case "", "queued", "running", "submitted":
		return true
	default:
		return false
	}
}

func updateRecordByTask(taskNo string, raw json.RawMessage) {
	if taskNo == "" {
		taskNo = taskNoFromRaw(raw)
	}
	status := statusFromRaw(raw)
	if rawLooksSuccessful(raw) {
		status = "succeeded"
	}
	if status == "" {
		status = "submitted"
	}
	errMsg := errorMsgFromRaw(raw)
	updated := false
	var updatedLog UsageLog
	_ = store.Update(func(c *AppConfig) {
		for i := range c.Logs {
			if c.Logs[i].TaskNo == taskNo || (taskNo == "" && c.Logs[i].ID == clientRequestIDFromRaw(raw)) {
				oldStatus := normalizeTaskStatus(c.Logs[i].Status)
				if c.Logs[i].TaskNo == "" {
					c.Logs[i].TaskNo = taskNoFromRaw(raw)
				}
				c.Logs[i].Status = status
				c.Logs[i].Result = string(raw)
				if status == "succeeded" && (c.Logs[i].Type == "image" || c.Logs[i].Type == "video") {
					if oldStatus != "succeeded" {
						settleSyncedGenerationSuccess(c, &c.Logs[i])
					}
					c.Logs[i].Remark = successChargeRemark(c.Logs[i].Type)
				} else if status == "failed" && (c.Logs[i].Type == "image" || c.Logs[i].Type == "video") {
					refundSyncedGenerationFailure(c, &c.Logs[i], firstString(errMsg, "生成任务失败，已退还钻石"))
					if errMsg != "" {
						c.Logs[i].Remark = errMsg + "，已退还钻石"
					}
				} else if errMsg != "" {
					c.Logs[i].Remark = errMsg
				}
				c.Logs[i].SyncedAt = time.Now().Format("2006-01-02 15:04:05")
				insertUsageLogDB(c.Logs[i])
				updatedLog = c.Logs[i]
				updated = true
				return
			}
		}
	})
	if !updated {
		updateUsageLogDBByRef("", taskNo, status, string(raw), errMsg)
	} else if updatedLog.ID != "" {
		insertUsageLogDB(updatedLog)
	}
}

func markLocalLogSubmitted(id, msg string) {
	_ = store.Update(func(c *AppConfig) {
		for i := range c.Logs {
			if c.Logs[i].ID == id {
				c.Logs[i].Status = "submitted"
				c.Logs[i].Remark = msg
				c.Logs[i].SyncedAt = time.Now().Format("2006-01-02 15:04:05")
				return
			}
		}
	})
}

func settleSyncedGenerationSuccess(c *AppConfig, logItem *UsageLog) {
	if c == nil || logItem == nil || logItem.UserID == "" || logItem.Diamonds <= 0 {
		return
	}
	for i := range c.Users {
		if c.Users[i].ID != logItem.UserID {
			continue
		}
		if c.Users[i].Diamonds >= logItem.Diamonds {
			c.Users[i].Diamonds -= logItem.Diamonds
			appendAssetFlow(c, c.Users[i], "consume", logItem.Type, 0, -logItem.Diamonds, logItem.ID, successChargeRemark(logItem.Type))
		} else {
			logItem.Remark = fmt.Sprintf("生成成功但用户钻石不足，需补扣%d钻石", logItem.Diamonds)
			pushNotification(c, "warning", "生成任务补扣失败", fmt.Sprintf("用户%s任务%s生成成功但钻石不足，需补扣%d钻石", logItem.Username, logItem.ID, logItem.Diamonds))
		}
		return
	}
}

func successChargeRemark(taskType string) string {
	if taskType == "video" {
		return "视频生成成功，已扣除钻石"
	}
	if taskType == "image" {
		return "图片生成成功，已扣除钻石"
	}
	return "调用成功，已完成扣费"
}

func refundSyncedGenerationFailure(c *AppConfig, logItem *UsageLog, msg string) {
	if c == nil || logItem == nil || logItem.UserID == "" || logItem.Diamonds <= 0 {
		return
	}
	if !hasAssetFlow(c, logItem.ID, "consume") || hasAssetFlow(c, logItem.ID, "refund") {
		return
	}
	for i := range c.Users {
		if c.Users[i].ID != logItem.UserID {
			continue
		}
		c.Users[i].Diamonds += logItem.Diamonds
		appendAssetFlow(c, c.Users[i], "refund", logItem.Type, 0, logItem.Diamonds, logItem.ID, msg)
		pushNotification(c, "warning", "生成失败已退款", fmt.Sprintf("%s任务%s失败，已退还%d钻石", logItem.Type, logItem.ID, logItem.Diamonds))
		return
	}
}

func hasAssetFlow(c *AppConfig, refID, typ string) bool {
	if c == nil || refID == "" {
		return false
	}
	for _, flow := range c.AssetFlows {
		if flow.RefID == refID && flow.Type == typ {
			return true
		}
	}
	return false
}

func updateLocalLog(c *AppConfig, id, taskNo, status, result, remark string, amount ...float64) {
	if status == "" {
		status = "submitted"
	}
	for i := range c.Logs {
		if c.Logs[i].ID == id {
			c.Logs[i].TaskNo = taskNo
			c.Logs[i].Status = status
			c.Logs[i].Result = result
			c.Logs[i].Remark = remark
			if len(amount) > 0 {
				c.Logs[i].Amount = amount[0]
			}
			c.Logs[i].SyncedAt = time.Now().Format("2006-01-02 15:04:05")
			insertUsageLogDB(c.Logs[i])
			return
		}
	}
}

func markLocalLogFailed(id, msg string) {
	_ = store.Update(func(c *AppConfig) {
		for i := range c.Logs {
			if c.Logs[i].ID == id {
				c.Logs[i].Status = "failed"
				c.Logs[i].Remark = msg
				c.Logs[i].SyncedAt = time.Now().Format("2006-01-02 15:04:05")
				return
			}
		}
	})
}

func markLocalLogFailedRefund(c *AppConfig, idx int, msg string) {
	if idx < 0 || idx >= len(c.Logs) {
		return
	}
	logItem := &c.Logs[idx]
	if logItem.Status == "failed" || logItem.Status == "succeeded" {
		return
	}
	logItem.Status = "failed"
	logItem.Remark = msg
	logItem.SyncedAt = time.Now().Format("2006-01-02 15:04:05")
	for i := range c.Users {
		if c.Users[i].ID != logItem.UserID {
			continue
		}
		if logItem.Diamonds > 0 {
			c.Users[i].Diamonds += logItem.Diamonds
			appendAssetFlow(c, c.Users[i], "refund", logItem.Type, 0, logItem.Diamonds, logItem.ID, msg)
		}
		if logItem.Amount > 0 {
			c.Users[i].Balance += logItem.Amount
			appendAssetFlow(c, c.Users[i], "refund", logItem.Type, logItem.Amount, 0, logItem.ID, msg)
		}
		break
	}
}

func markLocalLogFailedWithResult(id, msg string, raw json.RawMessage) {
	_ = store.Update(func(c *AppConfig) {
		for i := range c.Logs {
			if c.Logs[i].ID == id {
				if c.Logs[i].Type == "image" || c.Logs[i].Type == "video" {
					refundSyncedGenerationFailure(c, &c.Logs[i], firstString(msg, "生成任务失败，已退还钻石"))
					if hasAssetFlow(c, c.Logs[i].ID, "refund") && !strings.Contains(msg, "退还") {
						msg += "，已退还钻石"
					}
				}
				c.Logs[i].Status = "failed"
				c.Logs[i].Remark = msg
				if len(raw) > 0 {
					c.Logs[i].Result = string(raw)
				}
				c.Logs[i].SyncedAt = time.Now().Format("2006-01-02 15:04:05")
				return
			}
		}
	})
}

func failurePayload(submissionStatus, msg string, raw json.RawMessage) map[string]interface{} {
	out := map[string]interface{}{"status": "failed", "submission_status": submissionStatus, "cloud_task_created": false, "upstream_submitted": false, "error_msg": msg}
	if len(raw) > 0 {
		out["raw_response"] = string(raw)
		var parsed interface{}
		if json.Unmarshal(raw, &parsed) == nil {
			out["upstream_raw_response"] = parsed
		}
	}
	return out
}

func inspectStuckTasks(manual bool) int {
	cfg := store.Get()
	if !manual && !cfg.SiteSettings.TaskAutoFixEnabled {
		return 0
	}
	now := time.Now()
	fixed := 0
	if err := store.Update(func(c *AppConfig) {
		for i := range c.Logs {
			l := c.Logs[i]
			if l.Type != "image" && l.Type != "video" {
				continue
			}
			if normalizeTaskStatus(l.Status) == "succeeded" && l.Diamonds > 0 && strings.Contains(l.Remark, "云端提交状态未知") {
				settleSyncedGenerationSuccess(c, &c.Logs[i])
				c.Logs[i].Remark = successChargeRemark(c.Logs[i].Type)
				insertUsageLogDB(c.Logs[i])
				fixed++
				continue
			}
			if !recordActive(l.Status) {
				continue
			}
			created, ok := parseLocalTime(l.CreatedAt)
			if !ok {
				continue
			}
			limit := c.SiteSettings.ImageTaskTimeoutMinutes
			if l.Type == "video" {
				limit = c.SiteSettings.VideoTaskTimeoutMinutes
			}
			if limit <= 0 {
				limit = 30
			}
			if now.Sub(created) >= time.Duration(limit)*time.Minute {
				markLocalLogFailedRefund(c, i, fmt.Sprintf("任务超过%d分钟未完成，已自动失败退款", limit))
				pushNotification(c, "warning", "任务自动失败退款", l.Type+"任务 "+l.ID+" 超时未完成，系统已自动退款")
				fixed++
			}
		}
	}); err != nil {
		log.Printf("任务巡检写入MySQL失败: %v", err)
	}
	return fixed
}

func parseLocalTime(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	layouts := []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02T15:04:05.000Z07:00"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func taskNoFromRaw(raw json.RawMessage) string {
	var data map[string]interface{}
	_ = json.Unmarshal(raw, &data)
	if s, ok := data["task_no"].(string); ok {
		return s
	}
	if s, ok := data["request_id"].(string); ok {
		return s
	}
	return ""
}

func clientRequestIDFromRaw(raw json.RawMessage) string {
	var data map[string]interface{}
	_ = json.Unmarshal(raw, &data)
	return findStringValue(data, "client_request_id")
}

func progressFromRaw(raw json.RawMessage, fallback int) int {
	var data interface{}
	if json.Unmarshal(raw, &data) != nil {
		return fallback
	}
	if v, ok := findNumberValue(data, "progress"); ok {
		progress := int(v)
		if progress < 0 {
			return 0
		}
		if progress > 100 {
			return 100
		}
		return progress
	}
	return fallback
}

func errorMsgFromRaw(raw json.RawMessage) string {
	var data interface{}
	if json.Unmarshal(raw, &data) != nil {
		return ""
	}
	return firstString(findStringValue(data, "error_msg"), findStringValue(data, "message"), findStringValue(data, "upstream_message"))
}

func findNumberValue(v interface{}, key string) (float64, bool) {
	switch x := v.(type) {
	case map[string]interface{}:
		if n, ok := x[key].(float64); ok {
			return n, true
		}
		for _, child := range x {
			if found, ok := findNumberValue(child, key); ok {
				return found, true
			}
		}
	case []interface{}:
		for _, child := range x {
			if found, ok := findNumberValue(child, key); ok {
				return found, true
			}
		}
	}
	return 0, false
}

func findStringValue(v interface{}, key string) string {
	switch x := v.(type) {
	case map[string]interface{}:
		if s, ok := x[key].(string); ok && s != "" {
			return s
		}
		for _, child := range x {
			if found := findStringValue(child, key); found != "" {
				return found
			}
		}
	case []interface{}:
		for _, child := range x {
			if found := findStringValue(child, key); found != "" {
				return found
			}
		}
	}
	return ""
}

func initialRecordStatus(raw json.RawMessage) string {
	status := statusFromRaw(raw)
	if rawLooksSuccessful(raw) {
		return "succeeded"
	}
	if status == "" && taskNoFromRaw(raw) != "" {
		return "queued"
	}
	if status == "" {
		return "succeeded"
	}
	return status
}

func statusFromRaw(raw json.RawMessage) string {
	var data map[string]interface{}
	_ = json.Unmarshal(raw, &data)
	if s, ok := data["status"].(string); ok {
		return normalizeTaskStatus(s)
	}
	if s, ok := data["state"].(string); ok {
		return normalizeTaskStatus(s)
	}
	if s, ok := data["task_status"].(string); ok {
		return normalizeTaskStatus(s)
	}
	if rawLooksSuccessful(raw) {
		return "succeeded"
	}
	return ""
}

func rawLooksSuccessful(raw json.RawMessage) bool {
	var data interface{}
	if json.Unmarshal(raw, &data) != nil {
		return false
	}
	return containsMediaOrSuccess(data)
}

func containsMediaOrSuccess(v interface{}) bool {
	switch x := v.(type) {
	case map[string]interface{}:
		for _, key := range []string{"images", "videos", "image", "video", "image_url", "video_url", "output_url", "result_url", "b64_json"} {
			if containsMediaOrSuccess(x[key]) {
				return true
			}
		}
		for _, key := range []string{"result", "data", "output"} {
			if child, ok := x[key]; ok {
				if containsMediaOrSuccess(child) {
					return true
				}
			}
		}
	case []interface{}:
		for _, child := range x {
			if containsMediaOrSuccess(child) {
				return true
			}
		}
	case string:
		lower := strings.ToLower(x)
		return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:image/")
	}
	return false
}

func normalizeTaskStatus(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "success", "succeed", "succeeded", "completed", "complete", "done", "finish", "finished":
		return "succeeded"
	case "fail", "failed", "error", "cancel", "cancelled", "canceled":
		return "failed"
	case "running", "processing", "generating", "in_progress":
		return "running"
	case "queue", "queued", "pending", "waiting", "submitted":
		return "queued"
	default:
		return s
	}
}

func findLocalModel(cfg AppConfig, source, modelName string, id uint) (LocalModel, bool) {
	if source == "" {
		source = "official"
	}
	modelName = strings.TrimSpace(modelName)
	for _, m := range cfg.Models {
		if id > 0 && m.Source == source && m.ID == id {
			return m, true
		}
	}
	for _, m := range cfg.Models {
		if m.Source == source && m.ModelName == modelName {
			return m, true
		}
	}
	for _, m := range cfg.Models {
		if m.ModelName == modelName {
			return m, true
		}
	}
	for _, m := range cfg.Models {
		if m.Name == modelName {
			return m, true
		}
	}
	return LocalModel{}, false
}

func firstString(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
func normalizeLocalFunction(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "image" || v == "video" {
		return v
	}
	return "chat"
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func estimateUserChatCost(model LocalModel, prompt string) float64 {
	return float64(len([]rune(prompt))+maxInt(model.MaxTokens, 512)) * (model.SellInputPrice + model.SellOutputPrice) / 1000000
}

func estimatePromptRewriteCost(s SiteSettings, model LocalModel, prompt string) float64 {
	in := s.PromptRewriteInputPrice
	out := s.PromptRewriteOutputPrice
	if in <= 0 {
		in = model.SellInputPrice
	}
	if out <= 0 {
		out = model.SellOutputPrice
	}
	return float64(len([]rune(prompt))+maxInt(model.MaxTokens, 800)) * (in + out) / 1000000
}

func promptRewriteChargeFromCloud(raw json.RawMessage, s SiteSettings, model LocalModel, fallback float64) float64 {
	charge := chatChargeFromCloud(raw, model, fallback)
	if s.PromptRewriteInputPrice <= 0 && s.PromptRewriteOutputPrice <= 0 && s.PromptRewriteCachePrice <= 0 {
		return charge
	}
	var data interface{}
	_ = json.Unmarshal(raw, &data)
	in := int64Value(findAny(data, "input_tokens"))
	out := int64Value(findAny(data, "output_tokens"))
	cache := int64Value(findAny(data, "cache_tokens"))
	return (float64(in)*s.PromptRewriteInputPrice + float64(out)*s.PromptRewriteOutputPrice + float64(cache)*s.PromptRewriteCachePrice) / 1000000
}

func promptRewriteTokensFromCloud(raw json.RawMessage) int64 {
	var data interface{}
	_ = json.Unmarshal(raw, &data)
	return int64Value(findAny(data, "input_tokens")) + int64Value(findAny(data, "output_tokens")) + int64Value(findAny(data, "cache_tokens"))
}

func promptRewriteCostText(s SiteSettings) string {
	switch s.PromptRewriteBilling {
	case "free", "":
		return "免费"
	case "diamonds":
		return fmt.Sprintf("%d 钻石/次", s.PromptRewriteDiamonds)
	case "tokens":
		return "按输入/输出/缓存计费"
	}
	return "免费"
}

func chatTextFromCloud(raw json.RawMessage) string {
	var data interface{}
	if json.Unmarshal(raw, &data) != nil {
		return ""
	}
	return chatTextFromAny(data)
}
func chatTextFromAny(v interface{}) string {
	switch x := v.(type) {
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return ""
		}
		var nested interface{}
		if json.Unmarshal([]byte(s), &nested) == nil {
			if out := chatTextFromAny(nested); out != "" {
				return out
			}
		}
		if genericMessage(s) || s == "CNY" || s == "USD" || s == "chat" {
			return ""
		}
		return s
	case []interface{}:
		for _, c := range x {
			if s := chatTextFromAny(c); s != "" {
				return s
			}
		}
	case map[string]interface{}:
		if result, ok := x["result"]; ok {
			if s := chatTextFromAny(result); s != "" {
				return s
			}
		}
		for _, k := range []string{"message", "content", "text"} {
			if s, ok := x[k].(string); ok {
				if out := chatTextFromAny(s); out != "" {
					return out
				}
			}
		}
		if choices, ok := x["choices"].([]interface{}); ok {
			for _, c := range choices {
				if s := chatTextFromAny(c); s != "" {
					return s
				}
			}
		}
		for _, k := range []string{"raw_response", "data"} {
			if child, ok := x[k]; ok {
				if s := chatTextFromAny(child); s != "" {
					return s
				}
			}
		}
	}
	return ""
}
func findAny(v interface{}, key string) interface{} {
	switch x := v.(type) {
	case map[string]interface{}:
		if val, ok := x[key]; ok {
			return val
		}
		for _, c := range x {
			if val := findAny(c, key); val != nil {
				return val
			}
		}
	case []interface{}:
		for _, c := range x {
			if val := findAny(c, key); val != nil {
				return val
			}
		}
	}
	return nil
}
func int64Value(v interface{}) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	case string:
		i, _ := strconv.ParseInt(n, 10, 64)
		return i
	}
	return 0
}
func chatChargeFromCloud(raw json.RawMessage, model LocalModel, fallback float64) float64 {
	var data map[string]interface{}
	_ = json.Unmarshal(raw, &data)
	usage, _ := data["usage"].(map[string]interface{})
	input := floatFromAny(usage["input_tokens"])
	output := floatFromAny(usage["output_tokens"])
	cache := floatFromAny(usage["cache_tokens"])
	cost := (input*model.SellInputPrice + output*model.SellOutputPrice + cache*model.SellCachePrice) / 1000000
	if cost <= 0 {
		return fallback
	}
	return cost
}
func floatFromAny(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	default:
		return 0
	}
}

func defaultAbilities(function string) []string {
	switch strings.ToLower(function) {
	case "image":
		return []string{"image"}
	case "video":
		return []string{"video"}
	default:
		return []string{"chat"}
	}
}

func abilitiesFromCloud(capabilities string, function string) []string {
	parts := strings.Split(capabilities, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		v := strings.TrimSpace(part)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	if len(out) == 0 {
		return defaultAbilities(function)
	}
	return out
}

func defaultSizes(function string) string {
	switch strings.ToLower(function) {
	case "image":
		return "1024x1024, 1024x1792, 1792x1024"
	case "video":
		return "16:9, 9:16, 1:1"
	default:
		return ""
	}
}

func normalizeSupportedLocalDuration(value, supported string) string {
	value = normalizeDurationSecondsText(value)
	if value == "" || strings.TrimSpace(supported) == "" {
		return ""
	}
	for _, item := range strings.Split(supported, ",") {
		item = normalizeDurationSecondsText(item)
		if item == value {
			return value
		}
	}
	return ""
}

func normalizeDurationSecondsText(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.TrimSuffix(value, "seconds")
	value = strings.TrimSuffix(value, "second")
	value = strings.TrimSuffix(value, "secs")
	value = strings.TrimSuffix(value, "sec")
	value = strings.TrimSuffix(value, "秒")
	value = strings.TrimSuffix(value, "s")
	value = strings.TrimSpace(value)
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return ""
	}
	return strconv.Itoa(seconds)
}

func cloudRequest(cfg AppConfig, method, path string, payload interface{}) (*CloudResp, error) {
	res, err := cloudRawRequest(cfg, method, path, payload)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	var out CloudResp
	if err := json.Unmarshal(b, &out); err != nil {
		body := strings.TrimSpace(string(b))
		if strings.HasPrefix(strings.ToLower(body), "<!doctype") || strings.HasPrefix(strings.ToLower(body), "<html") {
			return nil, fmt.Errorf("云端返回了网页而不是API数据，请确认云端地址正确且 /api 已转发到云端后端服务")
		}
		if len(body) > 300 {
			body = body[:300] + "..."
		}
		return nil, fmt.Errorf("云端响应解析失败: %s", body)
	}
	return &out, nil
}

func cloudRawRequest(cfg AppConfig, method, path string, payload interface{}) (*http.Response, error) {
	if cfg.CloudBaseURL == "" {
		return nil, fmt.Errorf("请先配置云端地址")
	}
	if authCode := domainAuthCode(cfg.PID, cfg.APIKey, cfg.SiteDomain); authCode != "" {
		cfg.AuthCode = authCode
	}
	var body io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, strings.TrimRight(cfg.CloudBaseURL, "/")+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if payloadWantsStream(payload) {
		req.Header.Set("Accept", "text/event-stream")
	}
	req.Header.Set("X-AI-Cloud-PID", cfg.PID)
	req.Header.Set("X-AI-Cloud-Key", cfg.APIKey)
	req.Header.Set("X-AI-Cloud-Code", cfg.AuthCode)
	req.Header.Set("X-Client-Domain", cfg.SiteDomain)
	req.Header.Set("X-Client-Site-URL", cfg.SiteURL)
	requestID := clientRequestIDFromPayload(payload)
	if requestID == "" {
		requestID = randomToken()
	}
	req.Header.Set("X-Client-Request-ID", requestID)
	q := req.URL.Query()
	if cfg.PID != "" {
		q.Set("pid", cfg.PID)
	}
	if cfg.SiteDomain != "" {
		q.Set("domain", cfg.SiteDomain)
	}
	if cfg.LicenseToken != "" && cfg.LicenseExpAt > time.Now().Unix() {
		q.Set("license_token", cfg.LicenseToken)
	}
	req.URL.RawQuery = q.Encode()
	timeout := 8 * time.Second
	if path == "/api/deploy/client/connect" || path == "/api/cloud/status" {
		timeout = 5 * time.Second
	}
	if path == "/api/cloud/chat" {
		timeout = 180 * time.Second
	}
	if path == "/api/cloud/chat" && payloadWantsStream(payload) {
		timeout = 0
	}
	if path == "/api/cloud/images" || path == "/api/cloud/videos" {
		timeout = 60 * time.Second
	}
	client := &http.Client{Timeout: timeout}
	return client.Do(req)
}

func payloadWantsStream(payload interface{}) bool {
	if payload == nil {
		return false
	}
	if m, ok := payload.(map[string]interface{}); ok {
		if v, ok := m["stream"].(bool); ok {
			return v
		}
	}
	b, _ := json.Marshal(payload)
	var m map[string]interface{}
	if json.Unmarshal(b, &m) == nil {
		if v, ok := m["stream"].(bool); ok {
			return v
		}
	}
	return false
}

func sseWrite(w http.ResponseWriter, flusher http.Flusher, event string, data interface{}) {
	b, _ := json.Marshal(data)
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(b))
	flusher.Flush()
}

func sseRaw(w http.ResponseWriter, flusher http.Flusher, line string) {
	_, _ = w.Write([]byte(line))
	flusher.Flush()
}

func normalizeCloudChatStream(w http.ResponseWriter, flusher http.Flusher, body io.Reader) string {
	buf := make([]byte, 4096)
	pending := ""
	var full strings.Builder
	for {
		n, readErr := body.Read(buf)
		if n > 0 {
			pending += string(buf[:n])
			for {
				idx := strings.Index(pending, "\n\n")
				sepLen := 2
				if idx < 0 {
					idx = strings.Index(pending, "\r\n\r\n")
					sepLen = 4
				}
				if idx < 0 {
					break
				}
				block := pending[:idx]
				pending = pending[idx+sepLen:]
				emitNormalizedSSEBlock(w, flusher, block, &full)
			}
		}
		if readErr != nil {
			break
		}
	}
	if strings.TrimSpace(pending) != "" {
		emitNormalizedSSEBlock(w, flusher, pending, &full)
	}
	return full.String()
}

func emitNormalizedSSEBlock(w http.ResponseWriter, flusher http.Flusher, block string, full *strings.Builder) {
	event := "message"
	dataLines := []string{}
	for _, raw := range strings.Split(strings.ReplaceAll(block, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	for _, data := range dataLines {
		if data == "" || data == "[DONE]" {
			continue
		}
		var payload map[string]interface{}
		if json.Unmarshal([]byte(data), &payload) != nil {
			continue
		}
		if event == "error" || normalizeTaskStatus(stringFromMap(payload, "status")) == "failed" {
			sseWrite(w, flusher, "error", streamErrorPayload(classifyLocalError(data), firstString(stringFromMap(payload, "message"), stringFromMap(payload, "upstream_message"), "生成失败"), firstString(stringFromMap(payload, "upstream_raw_response"), data)))
			continue
		}
		if delta := streamDeltaText(payload); delta != "" {
			full.WriteString(delta)
			sseWrite(w, flusher, "delta", map[string]interface{}{"content": delta})
			continue
		}
		if event == "ai_cloud_done" || event == "done" || normalizeTaskStatus(stringFromMap(payload, "status")) == "succeeded" {
			if text := finalTextFromPayload(payload); text != "" && full.Len() == 0 {
				full.WriteString(text)
				sseWrite(w, flusher, "final", map[string]interface{}{"message": text})
			}
		}
	}
}

func streamDeltaText(payload map[string]interface{}) string {
	if s := stringFromMap(payload, "content"); s != "" {
		return s
	}
	if s := stringFromMap(payload, "message"); s != "" && !genericMessage(s) {
		return s
	}
	if s := stringFromMap(payload, "text"); s != "" {
		return s
	}
	if delta, ok := payload["delta"].(string); ok {
		return delta
	}
	if delta, ok := payload["delta"].(map[string]interface{}); ok {
		if s := stringFromMap(delta, "content"); s != "" {
			return s
		}
	}
	choices, _ := payload["choices"].([]interface{})
	if len(choices) == 0 {
		return ""
	}
	choice, _ := choices[0].(map[string]interface{})
	if delta, ok := choice["delta"].(map[string]interface{}); ok {
		if s, ok := delta["content"].(string); ok {
			return s
		}
	}
	if msg, ok := choice["message"].(map[string]interface{}); ok {
		if s, ok := msg["content"].(string); ok {
			return s
		}
	}
	return ""
}

func finalTextFromPayload(payload map[string]interface{}) string {
	if text := streamDeltaText(payload); text != "" {
		return text
	}
	for _, key := range []string{"message", "content", "text"} {
		if s := findStringValue(payload, key); s != "" && !genericMessage(s) {
			return s
		}
	}
	return ""
}

func genericMessage(s string) bool {
	s = strings.TrimSpace(s)
	switch s {
	case "success", "调用完成", "图片任务已提交", "视频任务已提交", "模型返回成功，已记录用量":
		return true
	}
	return false
}

func stringFromMap(m map[string]interface{}, key string) string {
	if s, ok := m[key].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func streamErrorPayload(errorType, message, raw string) map[string]interface{} {
	if errorType == "" {
		errorType = classifyLocalError(message + "\n" + raw)
	}
	return map[string]interface{}{"status": "failed", "error_type": errorType, "message": message, "upstream_raw_response": raw}
}

func classifyLocalError(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "超时") {
		return "timeout"
	}
	if strings.Contains(lower, "提交") || strings.Contains(lower, "创建请求失败") {
		return "submit_failed"
	}
	if strings.Contains(lower, "http ") || strings.Contains(lower, "响应") || strings.Contains(lower, "error") {
		return "upstream_failed"
	}
	return "failed"
}

func syncChatByClientRequest(cfg AppConfig, logID string, model LocalModel, userIdx int) bool {
	resp, err := cloudRequest(cfg, http.MethodGet, "/api/cloud/client-tasks/"+logID, nil)
	if err != nil || resp.Code != 200 {
		return false
	}
	charge := chatChargeFromCloud(resp.Data, model, 0)
	status := statusFromRaw(resp.Data)
	if status != "succeeded" {
		updateRecordByClientRequest(logID, resp.Data)
		return false
	}
	if err := store.Update(func(c *AppConfig) {
		if userIdx >= 0 && userIdx < len(c.Users) && charge > 0 && c.Users[userIdx].Balance >= charge {
			c.Users[userIdx].Balance -= charge
			appendAssetFlow(c, c.Users[userIdx], "consume", "chat", -charge, 0, logID, "聊天流式调用扣除余额")
		}
		updateLocalLog(c, logID, taskNoFromRaw(resp.Data), "succeeded", string(resp.Data), "聊天流式调用扣除余额", charge)
	}); err != nil {
		log.Printf("聊天流式扣费写入MySQL失败: %v", err)
		return false
	}
	return true
}

func latestLocalLogText(logID string) string {
	for _, item := range store.Get().Logs {
		if item.ID != logID {
			continue
		}
		var data interface{}
		if json.Unmarshal([]byte(item.Result), &data) == nil {
			if text := finalTextFromAny(data); text != "" {
				return text
			}
		}
	}
	return ""
}

func localTaskPayload(id string) map[string]interface{} {
	for _, item := range store.Get().Logs {
		if item.ID != id && item.TaskNo != id {
			continue
		}
		status := normalizeTaskStatus(item.Status)
		if item.Result != "" && rawLooksSuccessful(json.RawMessage(item.Result)) {
			status = "succeeded"
		}
		if status == "" {
			status = "submitted"
		}
		progress := 10
		if item.Result != "" {
			progress = progressFromRaw(json.RawMessage(item.Result), progress)
		}
		if status == "queued" && progress >= 20 {
			status = "running"
		}
		if status == "succeeded" {
			progress = 100
		}
		if status == "failed" && progress < 100 {
			progress = 100
		}
		submissionStatus := "submit_unknown"
		if item.TaskNo != "" {
			submissionStatus = "cloud_task_created"
		}
		if status == "succeeded" {
			submissionStatus = "succeeded"
		}
		if status == "failed" {
			submissionStatus = "failed"
		}
		payload := map[string]interface{}{"request_id": item.TaskNo, "client_request_id": item.ID, "task_no": item.TaskNo, "status": status, "submission_status": submissionStatus, "cloud_task_created": item.TaskNo != "", "upstream_submitted": item.TaskNo != "", "function": item.Type, "error_msg": item.Remark, "progress": progress}
		if item.Result != "" {
			payload["result"] = json.RawMessage(item.Result)
		}
		return payload
	}
	return nil
}

func finalTextFromAny(v interface{}) string {
	switch x := v.(type) {
	case map[string]interface{}:
		if text := streamDeltaText(x); text != "" {
			return text
		}
		for _, key := range []string{"message", "content", "text"} {
			if s := findStringValue(x, key); s != "" && !genericMessage(s) {
				return s
			}
		}
		for _, child := range x {
			if found := finalTextFromAny(child); found != "" {
				return found
			}
		}
	case []interface{}:
		for _, child := range x {
			if found := finalTextFromAny(child); found != "" {
				return found
			}
		}
	}
	return ""
}

func normalizeChatMessages(messages []map[string]string, fallback string) []map[string]string {
	out := make([]map[string]string, 0, len(messages)+1)
	for _, msg := range messages {
		role := strings.ToLower(strings.TrimSpace(msg["role"]))
		content := strings.TrimSpace(msg["content"])
		if content == "" {
			continue
		}
		if role != "assistant" && role != "system" {
			role = "user"
		}
		out = append(out, map[string]string{"role": role, "content": content})
		if len(out) >= 12 {
			break
		}
	}
	if len(out) == 0 && strings.TrimSpace(fallback) != "" {
		out = append(out, map[string]string{"role": "user", "content": strings.TrimSpace(fallback)})
	}
	return out
}

func normalizeOpenAIImages(image string, images []string, model LocalModel) []string {
	if !model.SupportReference {
		return nil
	}
	limit := model.MaxReferenceImages
	if limit <= 0 {
		limit = 1
	}
	all := make([]string, 0, len(images)+1)
	if strings.TrimSpace(image) != "" {
		all = append(all, image)
	}
	all = append(all, images...)
	out := make([]string, 0, limit)
	for _, img := range all {
		img = strings.TrimSpace(img)
		if img == "" {
			continue
		}
		if strings.HasPrefix(img, "data:image/") || strings.HasPrefix(img, "http://") || strings.HasPrefix(img, "https://") {
			out = append(out, img)
		}
		if len(out) >= limit {
			break
		}
	}
	return out
}

func addOpenAIImages(payload map[string]interface{}, images []string) {
	if len(images) == 1 {
		payload["image"] = images[0]
	}
	if len(images) > 1 {
		payload["images"] = images
	}
}

func clientRequestIDFromPayload(payload interface{}) string {
	if payload == nil {
		return ""
	}
	if m, ok := payload.(map[string]interface{}); ok {
		if s, ok := m["client_request_id"].(string); ok {
			return strings.TrimSpace(s)
		}
	}
	b, _ := json.Marshal(payload)
	var m map[string]interface{}
	if json.Unmarshal(b, &m) == nil {
		if s, ok := m["client_request_id"].(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func cloudRequestDebug(cfg AppConfig, method, apiPath string, payload map[string]string) (map[string]interface{}, error) {
	debug := map[string]interface{}{}
	if cfg.CloudBaseURL == "" {
		return debug, fmt.Errorf("请先配置云端地址")
	}
	if authCode := domainAuthCode(cfg.PID, cfg.APIKey, cfg.SiteDomain); authCode != "" {
		cfg.AuthCode = authCode
		if payload != nil {
			payload["auth_code"] = authCode
		}
	}
	url := strings.TrimRight(cfg.CloudBaseURL, "/") + apiPath
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest(method, url, bytes.NewReader(b))
	if err != nil {
		return debug, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-AI-Cloud-PID", cfg.PID)
	req.Header.Set("X-AI-Cloud-Key", cfg.APIKey)
	req.Header.Set("X-AI-Cloud-Code", cfg.AuthCode)
	req.Header.Set("X-Client-Domain", cfg.SiteDomain)
	req.Header.Set("X-Site-Domain", cfg.SiteDomain)
	req.Header.Set("X-Client-Request-ID", randomToken())
	q := req.URL.Query()
	if cfg.PID != "" {
		q.Set("pid", cfg.PID)
	}
	if cfg.SiteDomain != "" {
		q.Set("domain", cfg.SiteDomain)
	}
	req.URL.RawQuery = q.Encode()
	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return debug, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	var parsed CloudResp
	if err := json.Unmarshal(body, &parsed); err != nil {
		return debug, fmt.Errorf("云端响应解析失败")
	}
	debug["code"] = float64(parsed.Code)
	debug["msg"] = parsed.Msg
	debug["request_domain"] = cfg.SiteDomain
	debug["site_url"] = cfg.SiteURL
	debug["pid"] = cfg.PID
	debug["payload_domain"] = payload["domain"]
	var data map[string]interface{}
	if len(parsed.Data) > 0 {
		_ = json.Unmarshal(parsed.Data, &data)
	}
	if data != nil {
		debug["data"] = data
		for _, key := range []string{"domain_authorized", "domain_verify_enabled", "request_domain", "bound_domain", "reason", "request_pid"} {
			if value, ok := data[key]; ok {
				debug[key] = value
			}
		}
	}
	return debug, nil
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !store.Get().Installed {
			jsonResp(w, 409, "系统未安装", map[string]bool{"installed": false})
			return
		}
		token := bearerToken(r)
		sessions.Lock()
		exp, ok := sessions.items[token]
		sessions.Unlock()
		if !ok || time.Now().After(exp) {
			jsonResp(w, 401, "未登录", nil)
			return
		}
		next(w, r)
	}
}

func cloudConfigured(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := store.Get()
		currentDomain := requestDomain(r)
		if cfg.SiteDomain != currentDomain {
			cfg.SiteDomain = currentDomain
			cfg.AuthCode = domainAuthCode(cfg.PID, cfg.APIKey, currentDomain)
			cfg.LicenseToken = ""
			cfg.LicenseExpAt = 0
		}
		if cfg.CloudBaseURL == "" || cfg.PID == "" || cfg.APIKey == "" || cfg.AuthCode == "" || cfg.LicenseToken == "" || cfg.LicenseExpAt <= time.Now().Unix() {
			_ = refreshCloudLicense(r)
			cfg = store.Get()
		}
		if cfg.CloudBaseURL == "" || cfg.PID == "" || cfg.APIKey == "" || cfg.AuthCode == "" || cfg.LicenseToken == "" || cfg.LicenseExpAt <= time.Now().Unix() {
			jsonResp(w, 428, "请先完成云端配置并验证授权", map[string]bool{"cloud_configured": false})
			return
		}
		next(w, r)
	}
}

func proFeature(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = refreshCloudLicense(r)
		perms := buildClientPermissions(store.Get())
		if perms["is_pro"] != true {
			msg, _ := perms["free_reason"].(string)
			if msg == "" {
				msg = "免费版不支持该功能，请升级授权版"
			}
			jsonResp(w, 403, msg, perms)
			return
		}
		next(w, r)
	}
}

func bearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func domainFromRequest(r *http.Request) string {
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Header.Get("Host")
	}
	if host == "" {
		host = r.Host
	}
	if i := strings.Index(host, ","); i >= 0 {
		host = host[:i]
	}
	host = strings.TrimSpace(host)
	if strings.HasPrefix(host, "[") {
		if i := strings.LastIndex(host, "]"); i >= 0 {
			return strings.Trim(host[:i+1], "[]")
		}
	}
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}
	return strings.ToLower(host)
}

func requestDomain(r *http.Request) string {
	domain := strings.TrimSpace(r.Header.Get("X-Site-Domain"))
	if domain == "" {
		domain = strings.TrimSpace(r.URL.Query().Get("domain"))
	}
	if domain == "" {
		domain = domainFromRequest(r)
	}
	if domain == "" && store != nil {
		domain = store.Get().SiteDomain
	}
	return normalizeLocalDomain(domain)
}

func normalizeLocalDomain(domain string) string {
	domain = strings.TrimSpace(strings.ToLower(domain))
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimSuffix(domain, "/")
	if i := strings.Index(domain, "/"); i >= 0 {
		domain = domain[:i]
	}
	if strings.HasPrefix(domain, "[") {
		if i := strings.LastIndex(domain, "]"); i >= 0 {
			return strings.Trim(domain[:i+1], "[]")
		}
	}
	if i := strings.LastIndex(domain, ":"); i > 0 {
		domain = domain[:i]
	}
	return domain
}

func siteURLFromRequest(r *http.Request) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
		if r.TLS != nil {
			scheme = "https"
		}
	}
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Header.Get("Host")
	}
	if host == "" {
		host = r.Host
	}
	if i := strings.Index(host, ","); i >= 0 {
		host = host[:i]
	}
	return scheme + "://" + strings.TrimSpace(host)
}

func modelKey(source string, id uint, modelName string) string {
	if source == "" {
		source = "official"
	}
	if id > 0 {
		return fmt.Sprintf("%s:%d", source, id)
	}
	return legacyModelKey(source, modelName)
}

func legacyModelKey(source, modelName string) string {
	if source == "" {
		source = "official"
	}
	return source + ":" + modelName
}

func mapFloat(m map[string]interface{}, key string) float64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		f, _ := v.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f
	default:
		return 0
	}
}

func appendAssetFlow(c *AppConfig, u ClientUser, typ, scene string, balanceDelta float64, diamondsDelta int64, refID, remark string) {
	flow := AssetFlow{ID: randomToken(), UserID: u.ID, Username: u.Username, Type: typ, Scene: scene, BalanceDelta: balanceDelta, DiamondsDelta: diamondsDelta, BalanceAfter: u.Balance, DiamondsAfter: u.Diamonds, RefID: refID, Remark: remark, CreatedAt: time.Now().Format("2006-01-02 15:04:05")}
	c.AssetFlows = append([]AssetFlow{flow}, c.AssetFlows...)
	if len(c.AssetFlows) > 2000 {
		c.AssetFlows = c.AssetFlows[:2000]
	}
	insertAssetFlowDB(flow)
}

func addAssetFlowForUser(userID, typ, scene string, balanceDelta float64, diamondsDelta int64, refID, remark string) {
	if balanceDelta == 0 && diamondsDelta == 0 {
		return
	}
	_ = store.Update(func(c *AppConfig) {
		for _, u := range c.Users {
			if u.ID == userID {
				appendAssetFlow(c, u, typ, scene, balanceDelta, diamondsDelta, refID, remark)
				return
			}
		}
	})
}

func addAdminLog(r *http.Request, action, target, remark string) {
	ip := ""
	if r != nil {
		ip = clientIP(r)
	}
	_ = store.Update(func(c *AppConfig) {
		logEntry := AdminLog{ID: randomToken(), Action: action, Target: target, Remark: remark, IP: ip, CreatedAt: time.Now().Format("2006-01-02 15:04:05")}
		c.AdminLogs = append([]AdminLog{logEntry}, c.AdminLogs...)
		if len(c.AdminLogs) > 1000 {
			c.AdminLogs = c.AdminLogs[:1000]
		}
		insertAdminLogDB(logEntry)
	})
}

func pushNotification(c *AppConfig, level, title, content string) {
	c.Notifications = append([]Notification{{ID: randomToken(), Level: level, Title: title, Content: content, CreatedAt: time.Now().Format("2006-01-02 15:04:05")}}, c.Notifications...)
	if len(c.Notifications) > 300 {
		c.Notifications = c.Notifications[:300]
	}
}

func unreadNotifications(cfg AppConfig) int {
	n := 0
	for _, item := range cfg.Notifications {
		if !item.Read {
			n++
		}
	}
	return n
}
func userBalance(cfg AppConfig, id string) float64 {
	for _, u := range cfg.Users {
		if u.ID == id {
			return u.Balance
		}
	}
	return 0
}
func userDiamonds(cfg AppConfig, id string) int64 {
	for _, u := range cfg.Users {
		if u.ID == id {
			return u.Diamonds
		}
	}
	return 0
}

func clientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	return strings.Split(r.RemoteAddr, ":")[0]
}

var rateBuckets = struct {
	sync.Mutex
	Items map[string][]int64
}{Items: map[string][]int64{}}

func rateAllow(key string, limit int) bool {
	if limit <= 0 {
		limit = 20
	}
	now := time.Now().Unix()
	rateBuckets.Lock()
	defer rateBuckets.Unlock()
	list := rateBuckets.Items[key]
	kept := list[:0]
	for _, ts := range list {
		if now-ts < 60 {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= limit {
		rateBuckets.Items[key] = kept
		return false
	}
	rateBuckets.Items[key] = append(kept, now)
	return true
}

func blockedPrompt(s SiteSettings, prompt string) bool {
	lower := strings.ToLower(prompt)
	for _, word := range strings.FieldsFunc(s.SensitiveWords, func(r rune) bool { return r == ',' || r == '，' || r == '\n' || r == '|' || r == ' ' }) {
		word = strings.ToLower(strings.TrimSpace(word))
		if word != "" && strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

func userVIP(u ClientUser) bool {
	t, ok := parseLocalTime(u.VIPExpireAt)
	return ok && t.After(time.Now())
}
func h5UserVIP(r *http.Request) bool { u, ok := h5CurrentUser(r); return ok && userVIP(u) }
func truncateText(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n])
}

func mediaURLsFromLog(l UsageLog) []string {
	var roots []interface{}
	for _, raw := range []string{l.Result, l.Remark} {
		if raw == "" {
			continue
		}
		var parsed interface{}
		if json.Unmarshal([]byte(raw), &parsed) == nil {
			roots = append(roots, parsed)
		} else {
			roots = append(roots, raw)
		}
	}
	out := []string{}
	for _, root := range roots {
		collectMediaURLs(root, &out)
	}
	seen := map[string]bool{}
	unique := []string{}
	for _, u := range out {
		if !seen[u] {
			seen[u] = true
			unique = append(unique, u)
		}
	}
	return unique
}

func collectMediaURLs(v interface{}, out *[]string) {
	switch x := v.(type) {
	case string:
		s := strings.TrimSpace(x)
		if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "data:image/") || strings.HasPrefix(s, "data:video/") {
			*out = append(*out, s)
			return
		}
		if (strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")) || (strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]")) {
			var d interface{}
			if json.Unmarshal([]byte(s), &d) == nil {
				collectMediaURLs(d, out)
			}
		}
	case []interface{}:
		for _, child := range x {
			collectMediaURLs(child, out)
		}
	case map[string]interface{}:
		for _, key := range []string{"images", "videos", "image", "video", "image_url", "video_url", "output_url", "result_url", "url", "data", "result", "raw_response"} {
			collectMediaURLs(x[key], out)
		}
	}
}

func repairPayOrder(orderNo, remark string) bool {
	repaired := false
	if err := store.Update(func(c *AppConfig) {
		for i := range c.PayOrders {
			if c.PayOrders[i].OrderNo != orderNo || c.PayOrders[i].PayStatus == 1 {
				continue
			}
			c.PayOrders[i].PayStatus = 1
			c.PayOrders[i].PayTime = time.Now().Format("2006-01-02 15:04:05")
			for j := range c.Users {
				if c.Users[j].ID == c.PayOrders[i].UserID {
					c.Users[j].Balance += c.PayOrders[i].Balance
					c.Users[j].Diamonds += c.PayOrders[i].Diamonds
					appendAssetFlow(c, c.Users[j], "recharge", "pay_repair", c.PayOrders[i].Balance, c.PayOrders[i].Diamonds, orderNo, remark)
					break
				}
			}
			c.Logs = append([]UsageLog{{ID: randomToken(), UserID: c.PayOrders[i].UserID, Username: c.PayOrders[i].Username, Type: "recharge", Status: "succeeded", Amount: c.PayOrders[i].Balance, Diamonds: c.PayOrders[i].Diamonds, Prompt: c.PayOrders[i].PackageName, Remark: remark + ": " + orderNo, CreatedAt: time.Now().Format("2006-01-02 15:04:05")}}, c.Logs...)
			repaired = true
			return
		}
	}); err != nil {
		log.Printf("支付补单写入MySQL失败: %v", err)
		return false
	}
	return repaired
}

func insertAssetFlowDB(f AssetFlow) {
	if bizDB != nil {
		if _, err := bizDB.Exec(`INSERT INTO asset_flows(id,user_id,username,type,scene,balance_delta,diamonds_delta,balance_after,diamonds_after,ref_id,remark,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE username=VALUES(username), type=VALUES(type), scene=VALUES(scene), balance_delta=VALUES(balance_delta), diamonds_delta=VALUES(diamonds_delta), balance_after=VALUES(balance_after), diamonds_after=VALUES(diamonds_after), remark=VALUES(remark)`, f.ID, f.UserID, f.Username, f.Type, f.Scene, f.BalanceDelta, f.DiamondsDelta, f.BalanceAfter, f.DiamondsAfter, f.RefID, f.Remark, f.CreatedAt); err != nil {
			log.Printf("写入asset_flows失败: %v", err)
		}
	}
}
func insertAdminLogDB(l AdminLog) {
	if bizDB != nil {
		if _, err := bizDB.Exec(`INSERT INTO admin_logs(id,action,target,remark,ip,created_at) VALUES(?,?,?,?,?,?) ON DUPLICATE KEY UPDATE action=VALUES(action), target=VALUES(target), remark=VALUES(remark), ip=VALUES(ip)`, l.ID, l.Action, l.Target, l.Remark, l.IP, l.CreatedAt); err != nil {
			log.Printf("写入admin_logs失败: %v", err)
		}
	}
}
func insertPayOrderDB(o PayOrder) {
	if bizDB != nil {
		if _, err := bizDB.Exec(`INSERT INTO pay_orders(id,order_no,user_id,username,package_id,package_name,amount,balance,diamonds,pay_method,pay_status,pay_time,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE pay_status=VALUES(pay_status), pay_time=VALUES(pay_time), username=VALUES(username), amount=VALUES(amount), balance=VALUES(balance), diamonds=VALUES(diamonds)`, o.ID, o.OrderNo, o.UserID, o.Username, o.PackageID, o.PackageName, o.Amount, o.Balance, o.Diamonds, o.PayMethod, o.PayStatus, nullEmptyTime(o.PayTime), o.CreatedAt); err != nil {
			log.Printf("写入pay_orders失败: %v", err)
		}
	}
}
func insertUsageLogDB(l UsageLog) {
	if bizDB != nil {
		if _, err := bizDB.Exec(`INSERT INTO usage_logs(id,user_id,username,type,model_name,task_no,status,amount,diamonds,tokens,prompt,result,remark,created_at,synced_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE task_no=VALUES(task_no), status=VALUES(status), amount=VALUES(amount), diamonds=VALUES(diamonds), tokens=VALUES(tokens), result=VALUES(result), remark=VALUES(remark), synced_at=VALUES(synced_at)`, l.ID, l.UserID, l.Username, l.Type, l.ModelName, l.TaskNo, l.Status, l.Amount, l.Diamonds, l.Tokens, l.Prompt, l.Result, l.Remark, l.CreatedAt, nullEmptyTime(l.SyncedAt)); err != nil {
			log.Printf("写入usage_logs失败: %v", err)
		}
	}
}
func updateUsageLogDBByRef(id, taskNo, status, result, remark string) {
	if bizDB == nil {
		return
	}
	if strings.TrimSpace(status) == "" {
		status = "submitted"
	}
	remarkSQL := remark
	if strings.TrimSpace(remarkSQL) == "" {
		remarkSQL = successChargeRemark("")
	}
	args := []interface{}{taskNo, status, result, remarkSQL, time.Now().Format("2006-01-02 15:04:05")}
	where := []string{}
	if id != "" {
		where = append(where, "id=?")
		args = append(args, id)
	}
	if taskNo != "" {
		where = append(where, "task_no=?")
		args = append(args, taskNo)
	}
	if len(where) == 0 {
		return
	}
	q := `UPDATE usage_logs SET task_no=IF(?='',task_no,?), status=?, result=?, remark=?, synced_at=? WHERE ` + strings.Join(where, " OR ")
	args = append([]interface{}{taskNo, taskNo}, args[1:]...)
	if _, err := bizDB.Exec(q, args...); err != nil {
		log.Printf("更新usage_logs状态失败: %v", err)
	}
}
func insertWorkDB(w UserWork) {
	if bizDB != nil {
		media, _ := json.Marshal(w.Media)
		if _, err := bizDB.Exec(`INSERT INTO works(id,user_id,username,log_id,type,title,prompt,media_json,public,likes,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE title=VALUES(title), media_json=VALUES(media_json), public=VALUES(public), likes=VALUES(likes)`, w.ID, w.UserID, w.Username, w.LogID, w.Type, w.Title, w.Prompt, string(media), boolInt(w.Public), w.Likes, w.CreatedAt); err != nil {
			log.Printf("写入works失败: %v", err)
		}
	}
}
func nullEmptyTime(value string) interface{} {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func jsonResp(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"code": code, "msg": msg, "data": data})
}

func randomToken() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func mask(s string) string {
	if len(s) <= 8 {
		if s == "" {
			return ""
		}
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}

// handleUserAction handles DELETE /api/users/:id and POST /api/users/:id/recharge
func handleUserAction(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id = strings.TrimSuffix(id, "/recharge")
	isRecharge := strings.HasSuffix(strings.TrimSuffix(r.URL.Path, "/"), "/recharge")
	if id == "" {
		jsonResp(w, 400, "用户ID不能为空", nil)
		return
	}

	if r.Method == http.MethodDelete {
		found := false
		if err := store.Update(func(c *AppConfig) {
			for i, u := range c.Users {
				if u.ID == id {
					c.Users = append(c.Users[:i], c.Users[i+1:]...)
					found = true
					return
				}
			}
		}); err != nil {
			jsonResp(w, 500, "删除用户写入MySQL失败: "+err.Error(), nil)
			return
		}
		if !found {
			jsonResp(w, 404, "用户不存在", nil)
			return
		}
		jsonResp(w, 200, "用户已删除", nil)
		return
	}

	if r.Method == http.MethodPost && isRecharge {
		var req struct {
			BalanceAdd  float64 `json:"balance_add"`
			DiamondsAdd int64   `json:"diamonds_add"`
			Remark      string  `json:"remark"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonResp(w, 400, "请求格式错误", nil)
			return
		}
		if req.BalanceAdd < 0 || req.DiamondsAdd < 0 {
			jsonResp(w, 400, "充值金额不能为负数", nil)
			return
		}
		found := false
		if err := store.Update(func(c *AppConfig) {
			for i := range c.Users {
				if c.Users[i].ID == id {
					c.Users[i].Balance += req.BalanceAdd
					c.Users[i].Diamonds += req.DiamondsAdd
					found = true
					remark := req.Remark
					if remark == "" {
						remark = "后台手动充值"
					}
					logEntry := UsageLog{
						ID: randomToken(), UserID: id, Username: c.Users[i].Username,
						Type: "recharge", Status: "succeeded",
						Amount: req.BalanceAdd, Diamonds: req.DiamondsAdd,
						Remark: remark, CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
						SyncedAt: time.Now().Format("2006-01-02 15:04:05"),
					}
					c.Logs = append([]UsageLog{logEntry}, c.Logs...)
					appendAssetFlow(c, c.Users[i], "recharge", "admin", req.BalanceAdd, req.DiamondsAdd, logEntry.ID, remark)
					return
				}
			}
		}); err != nil {
			jsonResp(w, 500, "用户充值写入MySQL失败: "+err.Error(), nil)
			return
		}
		if !found {
			jsonResp(w, 404, "用户不存在", nil)
			return
		}
		jsonResp(w, 200, "充值成功", nil)
		return
	}

	jsonResp(w, 405, "method not allowed", nil)
}

// handlePackageAction handles DELETE /api/packages/:id
func handlePackageAction(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/packages/")
	if id == "" {
		jsonResp(w, 400, "套餐ID不能为空", nil)
		return
	}
	if r.Method != http.MethodDelete {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	found := false
	if err := store.Update(func(c *AppConfig) {
		for i, p := range c.Packages {
			if p.ID == id {
				c.Packages = append(c.Packages[:i], c.Packages[i+1:]...)
				found = true
				return
			}
		}
	}); err != nil {
		jsonResp(w, 500, "删除套餐写入MySQL失败: "+err.Error(), nil)
		return
	}
	if !found {
		jsonResp(w, 404, "套餐不存在", nil)
		return
	}
	jsonResp(w, 200, "套餐已删除", nil)
}

func handlePaySettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		cfg := store.Get().PaySettings
		cfg.Key = maskSecret(cfg.Key)
		jsonResp(w, 200, "success", cfg)
		return
	}
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	old := store.Get().PaySettings
	var req PaySettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	req.Gateway = strings.TrimRight(strings.TrimSpace(req.Gateway), "/")
	req.PID = strings.TrimSpace(req.PID)
	if req.Key == "" || strings.Contains(req.Key, "****") {
		req.Key = old.Key
	}
	if req.SiteName == "" {
		req.SiteName = "AI Cloud H5"
	}
	if err := store.Update(func(c *AppConfig) { c.PaySettings = req }); err != nil {
		jsonResp(w, 500, "支付配置写入MySQL失败: "+err.Error(), nil)
		return
	}
	out := req
	out.Key = maskSecret(out.Key)
	jsonResp(w, 200, "支付配置已保存", out)
}

func handlePayOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	orders := store.Get().PayOrders
	if len(orders) > 200 {
		orders = orders[:200]
	}
	jsonResp(w, 200, "success", orders)
}

func handleH5PayCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResp(w, 405, "method not allowed", nil)
		return
	}
	var req struct {
		UserID    string `json:"user_id"`
		PackageID string `json:"package_id"`
		PayMethod string `json:"pay_method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, "请求格式错误", nil)
		return
	}
	cfg := store.Get()
	pay := cfg.PaySettings
	if !pay.Enabled {
		jsonResp(w, 400, "支付功能未开启", nil)
		return
	}
	if pay.Gateway == "" || pay.PID == "" || pay.Key == "" {
		jsonResp(w, 400, "支付配置未完善", nil)
		return
	}
	if req.PayMethod == "alipay" && !pay.AlipayEnabled {
		jsonResp(w, 400, "支付宝支付未开启", nil)
		return
	}
	if req.PayMethod == "wxpay" && !pay.WxpayEnabled {
		jsonResp(w, 400, "微信支付未开启", nil)
		return
	}
	user, ok := h5CurrentUser(r)
	if !ok {
		jsonResp(w, 401, "请先登录", nil)
		return
	}
	pkg, ok := findPayPackage(cfg, req.PackageID)
	if !ok || pkg.Status != 1 {
		jsonResp(w, 400, "套餐不存在或已下架", nil)
		return
	}
	if pkg.Price <= 0 {
		jsonResp(w, 400, "套餐价格必须大于0", nil)
		return
	}
	orderNo := "P" + time.Now().Format("20060102150405") + randomToken()[:6]
	created := time.Now().Format("2006-01-02 15:04:05")
	order := PayOrder{ID: randomToken(), OrderNo: orderNo, UserID: user.ID, Username: user.Username, PackageID: pkg.ID, PackageName: pkg.Name, Amount: pkg.Price, Balance: pkg.Balance, Diamonds: pkg.Diamonds, PayMethod: req.PayMethod, PayStatus: 0, CreatedAt: created}
	if err := store.Update(func(c *AppConfig) { c.PayOrders = append([]PayOrder{order}, c.PayOrders...); insertPayOrderDB(order) }); err != nil {
		jsonResp(w, 500, "支付订单写入MySQL失败: "+err.Error(), nil)
		return
	}
	payURL := buildLocalPayURL(r, pay, order)
	jsonResp(w, 200, "支付订单已创建", map[string]interface{}{"order_no": orderNo, "pay_url": payURL, "amount": pkg.Price})
}

func handlePayNotify(w http.ResponseWriter, r *http.Request) {
	if confirmLocalPay(r) {
		_, _ = w.Write([]byte("success"))
		return
	}
	_, _ = w.Write([]byte("fail"))
}
func handlePayReturn(w http.ResponseWriter, r *http.Request) {
	_ = confirmLocalPay(r)
	http.Redirect(w, r, "/h5?pay_return=1", http.StatusFound)
}

func findPayUser(cfg AppConfig, id string) (ClientUser, bool) {
	for _, u := range cfg.Users {
		if u.ID == id {
			return u, true
		}
	}
	if len(cfg.Users) > 0 {
		return cfg.Users[0], true
	}
	return ClientUser{}, false
}
func findPayPackage(cfg AppConfig, id string) (UserPackage, bool) {
	for _, p := range cfg.Packages {
		if p.ID == id {
			return p, true
		}
	}
	return UserPackage{}, false
}

func buildLocalPayURL(r *http.Request, pay PaySettings, order PayOrder) string {
	gate := normalizePayGateway(pay.Gateway)
	params := map[string]string{"pid": pay.PID, "type": order.PayMethod, "out_trade_no": order.OrderNo, "notify_url": publicURL(r, "/api/payment/notify"), "return_url": publicURL(r, "/api/payment/return"), "name": order.PackageName, "money": fmt.Sprintf("%.2f", order.Amount), "sitename": firstString(pay.SiteName, "AI Cloud H5")}
	params["sign"] = buildPaySign(params, pay.Key)
	params["sign_type"] = "MD5"
	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}
	return gate + "?" + values.Encode()
}

func normalizePayGateway(gate string) string {
	gate = strings.TrimRight(strings.TrimSpace(gate), "/")
	if gate == "" {
		return ""
	}
	if strings.HasSuffix(strings.ToLower(gate), ".php") {
		return gate
	}
	return gate + "/submit.php"
}

func normalizeCloudBaseURL(value string) string {
	value = strings.TrimRight(strings.TrimSpace(value), "/")
	if value == "" {
		return ""
	}
	if !strings.HasPrefix(strings.ToLower(value), "http://") && !strings.HasPrefix(strings.ToLower(value), "https://") {
		value = "https://" + value
	}
	return value
}

func publicURL(r *http.Request, path string) string {
	scheme := "http"
	if r.Header.Get("X-Forwarded-Proto") == "https" || r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + path
}

func collectRequestParams(r *http.Request) map[string]string {
	_ = r.ParseForm()
	out := map[string]string{}
	for k, v := range r.Form {
		if len(v) > 0 {
			out[k] = v[0]
		}
	}
	return out
}

func buildPaySign(params map[string]string, key string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" && k != "sign_type" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	sum := md5.Sum([]byte(strings.Join(parts, "&") + key))
	return fmt.Sprintf("%x", sum)
}

func verifyPaySign(params map[string]string, key string) bool {
	if params["sign"] == "" {
		return false
	}
	calc := buildPaySign(params, key)
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(calc)), []byte(strings.ToLower(params["sign"]))) == 1
}
func mustFloat(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}
func hashPassword(s string) string {
	sum := sha256.Sum256([]byte("h5:" + s))
	return fmt.Sprintf("%x", sum)
}
func checkPassword(plain, hashed string) bool {
	if hashed == "" {
		return plain == ""
	}
	return hashPassword(plain) == hashed
}
func h5Token(userID string) string {
	return userID + "." + hashPassword(userID + ":" + store.Get().AdminPass)[:16]
}

func h5CurrentUser(r *http.Request) (ClientUser, bool) {
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return ClientUser{}, false
	}
	for _, u := range store.Get().Users {
		if u.ID == parts[0] && h5Token(u.ID) == token && u.Status == 1 {
			return u, true
		}
	}
	return ClientUser{}, false
}

func verifyH5EmailCode(email, code string) bool {
	h5EmailCodes.Lock()
	defer h5EmailCodes.Unlock()
	item, ok := h5EmailCodes.Items[email]
	if !ok || item.Exp < time.Now().Unix() || item.Code != strings.TrimSpace(code) {
		return false
	}
	delete(h5EmailCodes.Items, email)
	return true
}

func sendLocalSMTP(s SiteSettings, to, subject, body string) error {
	if s.SMTPHost == "" || s.SMTPPort == 0 || s.SMTPUser == "" || s.SMTPPass == "" {
		return fmt.Errorf("SMTP配置未完善")
	}
	from := firstString(s.SMTPFrom, s.SMTPUser)
	auth := smtp.PlainAuth("", s.SMTPUser, s.SMTPPass, s.SMTPHost)
	msg := []byte("To: " + to + "\r\nSubject: " + subject + "\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body)
	return smtp.SendMail(fmt.Sprintf("%s:%d", s.SMTPHost, s.SMTPPort), auth, from, []string{to}, msg)
}

func confirmLocalPay(r *http.Request) bool {
	params := collectRequestParams(r)
	cfg := store.Get()
	pay := cfg.PaySettings
	if pay.PID == "" || pay.Key == "" || params["pid"] != pay.PID || params["out_trade_no"] == "" {
		return false
	}
	if params["trade_status"] != "" && params["trade_status"] != "TRADE_SUCCESS" {
		return false
	}
	if !verifyPaySign(params, pay.Key) {
		return false
	}
	orderNo := params["out_trade_no"]
	paid := false
	if err := store.Update(func(c *AppConfig) {
		for i := range c.PayOrders {
			if c.PayOrders[i].OrderNo != orderNo {
				continue
			}
			if c.PayOrders[i].PayStatus == 1 {
				paid = true
				return
			}
			if params["money"] != "" && fmt.Sprintf("%.2f", c.PayOrders[i].Amount) != fmt.Sprintf("%.2f", mustFloat(params["money"])) {
				return
			}
			c.PayOrders[i].PayStatus = 1
			c.PayOrders[i].PayTime = time.Now().Format("2006-01-02 15:04:05")
			for j := range c.Users {
				if c.Users[j].ID == c.PayOrders[i].UserID {
					c.Users[j].Balance += c.PayOrders[i].Balance
					c.Users[j].Diamonds += c.PayOrders[i].Diamonds
					appendAssetFlow(c, c.Users[j], "recharge", "pay", c.PayOrders[i].Balance, c.PayOrders[i].Diamonds, orderNo, "支付订单到账")
				}
			}
			c.Logs = append([]UsageLog{{ID: randomToken(), UserID: c.PayOrders[i].UserID, Username: c.PayOrders[i].Username, Type: "recharge", Status: "succeeded", Amount: c.PayOrders[i].Balance, Diamonds: c.PayOrders[i].Diamonds, Prompt: c.PayOrders[i].PackageName, Remark: "支付订单到账: " + orderNo, CreatedAt: time.Now().Format("2006-01-02 15:04:05")}}, c.Logs...)
			paid = true
			return
		}
	}); err != nil {
		log.Printf("支付回调写入MySQL失败: %v", err)
		return false
	}
	return paid
}
