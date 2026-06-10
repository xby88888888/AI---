package models

import (
	"time"

	"gorm.io/gorm"
)

type Admin struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"uniqueIndex;size:64" json:"username"`
	Password  string         `gorm:"size:255" json:"-"`
	Nickname  string         `gorm:"size:64" json:"nickname"`
	Role      string         `gorm:"size:20;default:admin" json:"role"`
	Status    int            `gorm:"default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Channel struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	ZZID           uint           `gorm:"index;default:0" json:"zz_id"`
	Name           string         `gorm:"size:128" json:"name"`
	APIURL         string         `gorm:"size:512" json:"api_url"`
	APIKey         string         `gorm:"size:512" json:"api_key"`
	Secret         string         `gorm:"size:512" json:"secret"`
	Timeout        int            `gorm:"default:30" json:"timeout"`
	MaxConcurrency int            `gorm:"default:10" json:"max_concurrency"`
	LoadWeight     int            `gorm:"default:100" json:"load_weight"`
	Status         int            `gorm:"default:1" json:"status"`
	ConnectStatus  int            `gorm:"default:0" json:"connect_status"`
	ConnectMsg     string         `gorm:"size:512" json:"connect_msg"`
	SuccessRate    float64        `gorm:"default:0" json:"success_rate"`
	TotalCalls     int64          `gorm:"default:0" json:"total_calls"`
	SuccessCalls   int64          `gorm:"default:0" json:"success_calls"`
	CurrentCalls   int64          `gorm:"default:0" json:"current_calls"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

type ModelCategory struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:64" json:"name"`
	Code      string         `gorm:"uniqueIndex;size:32" json:"code"`
	Sort      int            `gorm:"default:0" json:"sort"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Model struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	CategoryID         uint           `gorm:"index" json:"category_id"`
	ChannelID          uint           `gorm:"index" json:"channel_id"`
	GroupName          string         `gorm:"size:64" json:"group_name"`
	Name               string         `gorm:"size:128" json:"name"`
	ModelName          string         `gorm:"size:128" json:"model_name"`
	Description        string         `gorm:"size:512" json:"description"`
	APIPath            string         `gorm:"size:256" json:"api_path"`
	Function           string         `gorm:"size:32;default:chat" json:"function"`
	Capabilities       string         `gorm:"type:text" json:"capabilities"`
	SupportReference   bool           `gorm:"default:false" json:"support_reference"`
	MaxReferenceImages int            `gorm:"default:0" json:"max_reference_images"`
	SupportedSizes     string         `gorm:"size:512" json:"supported_sizes"`
	SupportedDurations string         `gorm:"size:256" json:"supported_durations"`
	NativeParams       string         `gorm:"type:text" json:"native_params"`
	Status             int            `gorm:"default:1" json:"status"`
	InputPrice         float64        `gorm:"default:0" json:"input_price"`
	OutputPrice        float64        `gorm:"default:0" json:"output_price"`
	CachePrice         float64        `gorm:"default:0" json:"cache_price"`
	ImagePrice         float64        `gorm:"default:0" json:"image_price"`
	VideoPrice         float64        `gorm:"default:0" json:"video_price"`
	MaxTokens          int            `gorm:"default:4096" json:"max_tokens"`
	MinTokens          int            `gorm:"default:1" json:"min_tokens"`
	ConnectStatus      int            `gorm:"default:0" json:"connect_status"`
	ConnectMsg         string         `gorm:"size:512" json:"connect_msg"`
	TotalCalls         int64          `gorm:"default:0" json:"total_calls"`
	TotalTokens        int64          `gorm:"default:0" json:"total_tokens"`
	TotalCost          float64        `gorm:"default:0" json:"total_cost"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
	Category           *ModelCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Channel            *Channel       `gorm:"foreignKey:ChannelID" json:"channel,omitempty"`
}

type ZhanZhang struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	PID              string         `gorm:"uniqueIndex;size:64" json:"pid"`
	ApiKey           string         `gorm:"size:64" json:"api_key"`
	Username         string         `gorm:"uniqueIndex;size:64" json:"username"`
	Password         string         `gorm:"size:255" json:"-"`
	Email            string         `gorm:"size:128" json:"email"`
	Phone            string         `gorm:"size:32" json:"phone"`
	Domain           string         `gorm:"size:256" json:"domain"`
	AuthVersion      string         `gorm:"size:20;default:free" json:"auth_version"`
	AuthExpireTime   *time.Time     `json:"auth_expire_time"`
	ChatTokens       int64          `gorm:"default:0" json:"chat_tokens"`
	ImageCount       int64          `gorm:"default:0" json:"image_count"`
	VideoCount       int64          `gorm:"default:0" json:"video_count"`
	Balance          float64        `gorm:"default:0" json:"balance"`
	MonthlyFeePaid   int            `gorm:"default:0" json:"monthly_fee_paid"`
	MonthlyFeeExp    *time.Time     `json:"monthly_fee_exp"`
	DomainChangeLeft int            `gorm:"default:3" json:"domain_change_left"`
	DomainChangeTime *time.Time     `json:"domain_change_time"`
	NotifyEmail      int            `gorm:"default:1" json:"notify_email"`
	NotifyMonthlyFee int            `gorm:"default:1" json:"notify_monthly_fee"`
	NotifyBalance    int            `gorm:"default:1" json:"notify_balance"`
	NotifyQuota      int            `gorm:"default:1" json:"notify_quota"`
	NotifyModelError int            `gorm:"default:1" json:"notify_model_error"`
	LastLoginAt      *time.Time     `json:"last_login_at"`
	Status           int            `gorm:"default:1" json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

type RechargeRecord struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	ZZID       uint       `gorm:"index" json:"zz_id"`
	PackageID  uint       `gorm:"default:0;index" json:"package_id"`
	OrderNo    string     `gorm:"uniqueIndex;size:64" json:"order_no"`
	Type       string     `gorm:"size:32" json:"type"`
	Amount     float64    `json:"amount"`
	ChatTokens int64      `gorm:"default:0" json:"chat_tokens"`
	ImageCount int64      `gorm:"default:0" json:"image_count"`
	VideoCount int64      `gorm:"default:0" json:"video_count"`
	Balance    float64    `gorm:"default:0" json:"balance"`
	Months     int        `gorm:"default:0" json:"months"`
	PayMethod  string     `gorm:"size:32" json:"pay_method"`
	PayStatus  int        `gorm:"default:0" json:"pay_status"`
	PayTime    *time.Time `json:"pay_time"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type RechargePackage struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:128" json:"name"`
	Description string         `gorm:"size:512" json:"description"`
	Amount      float64        `gorm:"default:0" json:"amount"`
	Balance     float64        `gorm:"default:0" json:"balance"`
	ChatTokens  int64          `gorm:"default:0" json:"chat_tokens"`
	ImageCount  int64          `gorm:"default:0" json:"image_count"`
	VideoCount  int64          `gorm:"default:0" json:"video_count"`
	Months      int            `gorm:"default:0" json:"months"`
	BuyLimit    int            `gorm:"default:0" json:"buy_limit"`
	Stock       int            `gorm:"default:0" json:"stock"`
	SoldCount   int            `gorm:"default:0" json:"sold_count"`
	Sort        int            `gorm:"default:0" json:"sort"`
	Status      int            `gorm:"default:1" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type DailyGiftLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	GiftDate   string    `gorm:"size:16;index" json:"gift_date"`
	ChatTokens int64     `gorm:"default:0" json:"chat_tokens"`
	ImageCount int64     `gorm:"default:0" json:"image_count"`
	VideoCount int64     `gorm:"default:0" json:"video_count"`
	UserCount  int64     `gorm:"default:0" json:"user_count"`
	Status     int       `gorm:"default:1" json:"status"`
	Message    string    `gorm:"size:512" json:"message"`
	Operator   string    `gorm:"size:64" json:"operator"`
	CreatedAt  time.Time `json:"created_at"`
}

type TokenLog struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ZZID         uint      `gorm:"index;index:idx_token_zz_created" json:"zz_id"`
	ZZUsername   string    `gorm:"size:64" json:"zz_username"`
	ModelSource  string    `gorm:"size:32;index" json:"model_source"`
	Category     string    `gorm:"size:32" json:"category"`
	ModelID      uint      `gorm:"index" json:"model_id"`
	ModelName    string    `gorm:"size:128" json:"model_name"`
	InputTokens  int64     `json:"input_tokens"`
	OutputTokens int64     `json:"output_tokens"`
	CacheTokens  int64     `json:"cache_tokens"`
	ImageCount   int64     `gorm:"default:0" json:"image_count"`
	VideoCount   int64     `gorm:"default:0" json:"video_count"`
	Cost         float64   `json:"cost"`
	CreatedAt    time.Time `gorm:"index:idx_token_zz_created" json:"created_at"`
}

type BalanceLog struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ZZID            uint      `gorm:"index" json:"zz_id"`
	ZZUsername      string    `gorm:"size:64" json:"zz_username"`
	Action          string    `gorm:"size:64;index" json:"action"`
	Source          string    `gorm:"size:64;index" json:"source"`
	RefID           string    `gorm:"size:128;index" json:"ref_id"`
	ModelSource     string    `gorm:"size:32;index" json:"model_source"`
	BalanceBefore   float64   `gorm:"default:0" json:"balance_before"`
	BalanceChange   float64   `gorm:"default:0" json:"balance_change"`
	BalanceAfter    float64   `gorm:"default:0" json:"balance_after"`
	ChatTokenBefore int64     `gorm:"default:0" json:"chat_token_before"`
	ChatTokenChange int64     `gorm:"default:0" json:"chat_token_change"`
	ChatTokenAfter  int64     `gorm:"default:0" json:"chat_token_after"`
	ImageBefore     int64     `gorm:"default:0" json:"image_before"`
	ImageChange     int64     `gorm:"default:0" json:"image_change"`
	ImageAfter      int64     `gorm:"default:0" json:"image_after"`
	VideoBefore     int64     `gorm:"default:0" json:"video_before"`
	VideoChange     int64     `gorm:"default:0" json:"video_change"`
	VideoAfter      int64     `gorm:"default:0" json:"video_after"`
	Remark          string    `gorm:"size:512" json:"remark"`
	CreatedAt       time.Time `json:"created_at"`
}

type APIRequestLog struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ChannelID    uint      `gorm:"index" json:"channel_id"`
	ChannelName  string    `gorm:"size:128" json:"channel_name"`
	RequestURL   string    `gorm:"size:1024" json:"request_url"`
	Method       string    `gorm:"size:10" json:"method"`
	StatusCode   int       `json:"status_code"`
	ResponseTime int64     `json:"response_time"`
	Success      int       `gorm:"default:0" json:"success"`
	ErrorMsg     string    `gorm:"size:1024" json:"error_msg"`
	CreatedAt    time.Time `json:"created_at"`
}

type ClientHeartbeat struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ZZID          uint      `gorm:"uniqueIndex" json:"zz_id"`
	PID           string    `gorm:"size:64;index" json:"pid"`
	Domain        string    `gorm:"size:256" json:"domain"`
	ClientVersion string    `gorm:"size:64" json:"client_version"`
	Language      string    `gorm:"size:64" json:"language"`
	Runtime       string    `gorm:"size:128" json:"runtime"`
	ServerIP      string    `gorm:"size:64" json:"server_ip"`
	OS            string    `gorm:"size:128" json:"os"`
	SiteURL       string    `gorm:"size:256" json:"site_url"`
	LatencyMS     int64     `gorm:"default:0" json:"latency_ms"`
	Status        string    `gorm:"size:32;default:online" json:"status"`
	LastError     string    `gorm:"size:512" json:"last_error"`
	LastSeenAt    time.Time `gorm:"index" json:"last_seen_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type SysConfig struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Key   string `gorm:"uniqueIndex;size:64" json:"key"`
	Value string `gorm:"type:text" json:"value"`
	Desc  string `gorm:"size:256" json:"desc"`
}

type CustomModel struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	ZZID               uint           `gorm:"index" json:"zz_id"`
	CategoryID         uint           `gorm:"index" json:"category_id"`
	ChannelID          uint           `gorm:"default:0" json:"channel_id"`
	Name               string         `gorm:"size:128" json:"name"`
	ModelName          string         `gorm:"size:128" json:"model_name"`
	Function           string         `gorm:"size:32;default:chat" json:"function"`
	Capabilities       string         `gorm:"type:text" json:"capabilities"`
	SupportReference   bool           `gorm:"default:false" json:"support_reference"`
	MaxReferenceImages int            `gorm:"default:0" json:"max_reference_images"`
	SupportedSizes     string         `gorm:"size:512" json:"supported_sizes"`
	SupportedDurations string         `gorm:"size:256" json:"supported_durations"`
	APIURL             string         `gorm:"size:512" json:"api_url"`
	APIKey             string         `gorm:"size:512" json:"api_key"`
	Params             string         `gorm:"type:text" json:"params"`
	MaxTokens          int            `gorm:"default:4096" json:"max_tokens"`
	Status             int            `gorm:"default:1" json:"status"`
	ConnectStatus      int            `gorm:"default:0" json:"connect_status"`
	ConnectMsg         string         `gorm:"size:512" json:"connect_msg"`
	TotalCalls         int64          `gorm:"default:0" json:"total_calls"`
	TotalCost          float64        `gorm:"default:0" json:"total_cost"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
	Category           *ModelCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

type Announcement struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:256" json:"title"`
	Content     string    `gorm:"type:text" json:"content"`
	Type        string    `gorm:"size:20;default:info" json:"type"`
	TargetType  string    `gorm:"size:20;default:all" json:"target_type"`
	TargetIDs   string    `gorm:"type:text" json:"target_ids"`
	EmailNotify int       `gorm:"default:0" json:"email_notify"`
	Status      int       `gorm:"default:1" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DomainChangeLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ZZID      uint      `gorm:"index" json:"zz_id"`
	OldDomain string    `gorm:"size:256" json:"old_domain"`
	NewDomain string    `gorm:"size:256" json:"new_domain"`
	Status    int       `gorm:"default:0" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type OperationLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	OperatorID uint      `gorm:"index" json:"operator_id"`
	Operator   string    `gorm:"size:64" json:"operator"`
	TargetType string    `gorm:"size:32" json:"target_type"`
	TargetID   uint      `json:"target_id"`
	Action     string    `gorm:"size:64" json:"action"`
	Detail     string    `gorm:"size:1024" json:"detail"`
	CreatedAt  time.Time `json:"created_at"`
}

type ImageGenerationTask struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ZZID        uint      `gorm:"index" json:"zz_id"`
	Source      string    `gorm:"size:20;index" json:"source"`
	ModelID     uint      `gorm:"index" json:"model_id"`
	ModelName   string    `gorm:"size:128" json:"model_name"`
	Prompt      string    `gorm:"type:text" json:"prompt"`
	Size        string    `gorm:"size:32" json:"size"`
	N           int       `gorm:"default:1" json:"n"`
	Status      string    `gorm:"size:20;index" json:"status"`
	Progress    int       `gorm:"default:0" json:"progress"`
	ErrorMsg    string    `gorm:"type:text" json:"error_msg"`
	Images      string    `gorm:"type:text" json:"images"`
	Videos      string    `gorm:"type:text" json:"videos"`
	RawResponse string    `gorm:"type:text" json:"raw_response"`
	Cost        float64   `gorm:"default:0" json:"cost"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ModelTaskLog struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	TaskNo       string     `gorm:"uniqueIndex;size:64" json:"task_no"`
	ZZID         uint       `gorm:"index;index:idx_model_task_zz_created" json:"zz_id"`
	Source       string     `gorm:"size:20;index" json:"source"`
	Function     string     `gorm:"size:20;index" json:"function"`
	ModelID      uint       `gorm:"index" json:"model_id"`
	ModelName    string     `gorm:"size:128" json:"model_name"`
	ChannelID    uint       `gorm:"index" json:"channel_id"`
	Status       string     `gorm:"size:20;index;index:idx_model_task_status_cost;index:idx_model_task_status_updated;index:idx_model_task_status_reserved;index:idx_model_task_status_usage" json:"status"`
	Progress     int        `gorm:"default:0" json:"progress"`
	Prompt       string     `gorm:"type:text" json:"prompt"`
	RequestBody  string     `gorm:"type:longtext" json:"request_body"`
	Result       string     `gorm:"type:longtext" json:"result"`
	RawResponse  string     `gorm:"type:longtext" json:"raw_response"`
	ErrorMsg     string     `gorm:"type:text" json:"error_msg"`
	InputTokens  int64      `gorm:"default:0;index:idx_model_task_status_usage" json:"input_tokens"`
	OutputTokens int64      `gorm:"default:0;index:idx_model_task_status_usage" json:"output_tokens"`
	CacheTokens  int64      `gorm:"default:0;index:idx_model_task_status_usage" json:"cache_tokens"`
	ImageCount   int64      `gorm:"default:0;index:idx_model_task_status_usage" json:"image_count"`
	VideoCount   int64      `gorm:"default:0;index:idx_model_task_status_usage" json:"video_count"`
	Cost         float64    `gorm:"default:0;index:idx_model_task_status_cost" json:"cost"`
	Reserved     float64    `gorm:"default:0;index:idx_model_task_status_reserved" json:"reserved"`
	Attempts     int        `gorm:"default:0" json:"attempts"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	CreatedAt    time.Time  `gorm:"index:idx_model_task_zz_created" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"index:idx_model_task_status_updated" json:"updated_at"`
}

type PayConfig struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	PayGate string `gorm:"size:256" json:"pay_gate"`
	PID     string `gorm:"size:64" json:"pid"`
	Key     string `gorm:"size:128" json:"key"`
	Status  int    `gorm:"default:1" json:"status"`
}
