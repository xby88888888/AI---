package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type CloudController struct{}

type cloudImageReq struct {
	Source         string   `json:"source"`
	ModelID        uint     `json:"model_id"`
	Model          string   `json:"model" binding:"required"`
	Prompt         string   `json:"prompt" binding:"required"`
	N              int      `json:"n"`
	Size           string   `json:"size"`
	AspectRatio    string   `json:"aspect_ratio"`
	ResponseFormat string   `json:"response_format"`
	Image          string   `json:"image"`
	Images         []string `json:"images"`
}

type cloudVideoReq struct {
	Source      string   `json:"source"`
	ModelID     uint     `json:"model_id"`
	Model       string   `json:"model" binding:"required"`
	Prompt      string   `json:"prompt" binding:"required"`
	Size        string   `json:"size"`
	AspectRatio string   `json:"aspect_ratio"`
	Duration    string   `json:"duration"`
	Image       string   `json:"image"`
	Images      []string `json:"images"`
}

type cloudHeartbeatReq struct {
	Domain        string `json:"domain"`
	ClientVersion string `json:"client_version"`
	Language      string `json:"language"`
	Runtime       string `json:"runtime"`
	ServerIP      string `json:"server_ip"`
	OS            string `json:"os"`
	SiteURL       string `json:"site_url"`
	LatencyMS     int64  `json:"latency_ms"`
	LastError     string `json:"last_error"`
}

const (
	CloudErrParam       = 10000
	CloudErrAuth        = 10001
	CloudErrDomain      = 10002
	CloudErrBalance     = 10003
	CloudErrModel       = 10004
	CloudErrRateLimit   = 10005
	CloudErrTask        = 10006
	CloudErrUpstream    = 10007
	CloudErrMaintenance = 10008
)

func cloudError(c *gin.Context, code int, msg string, data interface{}) {
	if result, ok := data.(*services.TestResult); ok && result != nil {
		c.JSON(http.StatusOK, utils.Response(code, msg, gin.H{"connected": false, "status": "abnormal", "detail": result, "upstream_message": result.Message, "upstream_raw_response": result.RawResponse, "error_type": classifyErrorMessage(result.Message + "\n" + result.RawResponse)}))
		return
	}
	if dataMap, ok := data.(gin.H); ok {
		dataMap["connected"] = false
		dataMap["status"] = "abnormal"
		c.JSON(http.StatusOK, utils.Response(code, msg, dataMap))
		return
	}
	c.JSON(http.StatusOK, utils.Response(code, msg, gin.H{"connected": false, "status": "abnormal", "detail": data}))
}

func classifyErrorMessage(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "超时") {
		return "timeout"
	}
	if strings.Contains(lower, "创建请求失败") || strings.Contains(lower, "提交") {
		return "submit_failed"
	}
	if strings.Contains(lower, "http ") || strings.Contains(lower, "响应:") || strings.Contains(lower, "error") {
		return "upstream_failed"
	}
	return "failed"
}

func cloudPayload(requestID string, data interface{}, result *services.TestResult, cost float64, charged bool, billID uint) gin.H {
	usage := gin.H{"input_tokens": int64(0), "output_tokens": int64(0), "cache_tokens": int64(0), "image_count": int64(0), "video_count": int64(0)}
	if result != nil {
		usage = gin.H{"input_tokens": result.InputTokens, "output_tokens": result.OutputTokens, "cache_tokens": result.CacheTokens, "image_count": result.ImageCount, "video_count": result.VideoCount}
	}
	return gin.H{
		"request_id": requestID,
		"task_no":    requestID,
		"data":       data,
		"usage":      usage,
		"billing": gin.H{
			"cloud_cost": cost,
			"currency":   "CNY",
			"charged":    charged,
			"bill_id":    billID,
		},
	}
}

func taskPayload(task *models.ModelTaskLog) gin.H {
	usage := gin.H{"input_tokens": task.InputTokens, "output_tokens": task.OutputTokens, "cache_tokens": task.CacheTokens, "image_count": task.ImageCount, "video_count": task.VideoCount}
	status := task.Status
	if status != "failed" && status != "succeeded" && taskHasSuccessfulResult(task) {
		status = "succeeded"
	}
	progress := task.Progress
	if status == "succeeded" && progress < 100 {
		progress = 100
	}
	clientRequestID := clientRequestIDFromTask(task.RequestBody)
	upstreamTaskID := upstreamTaskIDFromTask(task.RawResponse)
	upstreamSubmitted := upstreamTaskID != "" || taskHasSuccessfulResult(task)
	submissionStatus := taskSubmissionStatus(status, upstreamSubmitted, task.ErrorMsg)
	return gin.H{
		"request_id":         task.TaskNo,
		"client_request_id":  clientRequestID,
		"task_no":            task.TaskNo,
		"status":             status,
		"submission_status":  submissionStatus,
		"cloud_task_created": task.TaskNo != "",
		"upstream_submitted": upstreamSubmitted,
		"upstream_task_id":   upstreamTaskID,
		"progress":           progress,
		"function":           task.Function,
		"result":             task.Result,
		"raw_response":       task.RawResponse,
		"error_msg":          task.ErrorMsg,
		"usage":              usage,
		"billing": gin.H{
			"cloud_cost": task.Cost,
			"currency":   "CNY",
			"charged":    status == "succeeded",
			"bill_id":    task.ID,
		},
	}
}

func taskSubmissionStatus(status string, upstreamSubmitted bool, errMsg string) string {
	if status == "succeeded" {
		return "succeeded"
	}
	if status == "failed" {
		if upstreamSubmitted {
			return "upstream_failed"
		}
		return "failed_before_upstream_task"
	}
	if upstreamSubmitted {
		return "upstream_processing"
	}
	return "cloud_queued"
}

func upstreamTaskIDFromTask(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	for _, part := range strings.Split(raw, "\n") {
		part = strings.TrimSpace(part)
		if part == "" || strings.HasPrefix(part, "[") {
			continue
		}
		var data interface{}
		if json.Unmarshal([]byte(part), &data) == nil {
			if id := findStringInPayloadAnyKeys(data, []string{"task_id", "taskId", "id", "video_id", "image_id", "job_id", "jobId", "request_id", "requestId", "prediction_id", "predictionId"}); id != "" {
				return id
			}
		}
	}
	return ""
}

func findStringInPayloadAnyKeys(v interface{}, keys []string) string {
	switch x := v.(type) {
	case map[string]interface{}:
		for _, key := range keys {
			if s, ok := x[key].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
		for _, child := range x {
			if found := findStringInPayloadAnyKeys(child, keys); found != "" {
				return found
			}
		}
	case []interface{}:
		for _, child := range x {
			if found := findStringInPayloadAnyKeys(child, keys); found != "" {
				return found
			}
		}
	}
	return ""
}

func taskHasSuccessfulResult(task *models.ModelTaskLog) bool {
	if task == nil {
		return false
	}
	if task.ImageCount > 0 || task.VideoCount > 0 {
		return true
	}
	return payloadHasMedia(task.Result)
}

func payloadHasMedia(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	var data interface{}
	if json.Unmarshal([]byte(text), &data) == nil {
		return payloadAnyHasMedia(data)
	}
	return strings.HasPrefix(strings.ToLower(text), "data:image/")
}

func payloadAnyHasMedia(v interface{}) bool {
	switch x := v.(type) {
	case map[string]interface{}:
		for _, key := range []string{"images", "videos", "image", "video", "image_url", "video_url", "output_url", "result_url", "b64_json"} {
			if payloadAnyHasMedia(x[key]) {
				return true
			}
		}
		for _, key := range []string{"result", "data", "output"} {
			if child, ok := x[key]; ok && payloadAnyHasMedia(child) {
				return true
			}
		}
	case []interface{}:
		for _, child := range x {
			if payloadAnyHasMedia(child) {
				return true
			}
		}
	case string:
		lower := strings.ToLower(strings.TrimSpace(x))
		return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:image/")
	}
	return false
}

func clientRequestIDFromTask(raw string) string {
	var data interface{}
	if json.Unmarshal([]byte(raw), &data) != nil {
		return ""
	}
	return findStringInPayload(data, "client_request_id")
}

func findStringInPayload(v interface{}, key string) string {
	switch x := v.(type) {
	case map[string]interface{}:
		if s, ok := x[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
		for _, child := range x {
			if found := findStringInPayload(child, key); found != "" {
				return found
			}
		}
	case []interface{}:
		for _, child := range x {
			if found := findStringInPayload(child, key); found != "" {
				return found
			}
		}
	}
	return ""
}

func (cc *CloudController) Models(c *gin.Context) {
	if !cc.checkMaintenance(c) {
		return
	}
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	if !cc.checkCloudRate(c, &zz) {
		return
	}

	var list []models.Model
	db.Where("status = 1").Preload("Category").Preload("Channel").Find(&list)

	type CloudModel struct {
		ID                 uint    `json:"id"`
		Source             string  `json:"source"`
		Name               string  `json:"name"`
		ModelName          string  `json:"model_name"`
		Function           string  `json:"function"`
		Category           string  `json:"category"`
		Description        string  `json:"description"`
		InputPrice         float64 `json:"input_price"`
		OutputPrice        float64 `json:"output_price"`
		CachePrice         float64 `json:"cache_price"`
		ImagePrice         float64 `json:"image_price"`
		VideoPrice         float64 `json:"video_price"`
		MaxTokens          int     `json:"max_tokens"`
		ConnectStatus      int     `json:"connect_status"`
		ConnectMsg         string  `json:"connect_msg"`
		Available          bool    `json:"available"`
		UnavailableReason  string  `json:"unavailable_reason"`
		CostPricing        gin.H   `json:"cost_pricing"`
		SellPricing        gin.H   `json:"sell_pricing_template"`
		PriceType          string  `json:"price_type"`
		Capabilities       string  `json:"capabilities"`
		SupportReference   bool    `json:"support_reference"`
		MaxReferenceImages int     `json:"max_reference_images"`
		SupportedSizes     string  `json:"supported_sizes"`
		SupportedDurations string  `json:"supported_durations"`
	}

	result := make([]CloudModel, 0, len(list))
	for _, item := range list {
		category := ""
		if item.Category != nil {
			category = item.Category.Name
		}
		result = append(result, CloudModel{
			ID:                item.ID,
			Source:            "official",
			Name:              item.Name,
			ModelName:         item.ModelName,
			Function:          normalizeModelFunction(item.Function),
			Category:          category,
			Description:       item.Description,
			InputPrice:        item.InputPrice,
			OutputPrice:       item.OutputPrice,
			CachePrice:        item.CachePrice,
			ImagePrice:        item.ImagePrice,
			VideoPrice:        item.VideoPrice,
			MaxTokens:         item.MaxTokens,
			ConnectStatus:     item.ConnectStatus,
			ConnectMsg:        item.ConnectMsg,
			Available:         item.Status == 1 && item.ConnectStatus != 2 && item.Channel != nil && item.Channel.Status == 1,
			UnavailableReason: modelUnavailableReason(&item),
			CostPricing: gin.H{
				"currency":                        "CNY",
				"input_price_per_million_tokens":  item.InputPrice,
				"output_price_per_million_tokens": item.OutputPrice,
				"cache_price_per_million_tokens":  item.CachePrice,
				"image_price_per_item":            item.ImagePrice,
				"video_price_per_item":            item.VideoPrice,
			},
			SellPricing: gin.H{
				"note":                            "站长客户端可基于 cost_pricing 自行设置售卖价，云端只按成本价扣站长余额。",
				"input_price_per_million_tokens":  0,
				"output_price_per_million_tokens": 0,
				"image_price_per_item":            0,
				"video_price_per_item":            0,
			},
			PriceType:          modelPriceType(item.InputPrice, item.OutputPrice, item.CachePrice, item.ImagePrice, item.VideoPrice),
			Capabilities:       item.Capabilities,
			SupportReference:   item.SupportReference,
			MaxReferenceImages: item.MaxReferenceImages,
			SupportedSizes:     item.SupportedSizes,
			SupportedDurations: item.SupportedDurations,
		})
	}

	perms := cloudPermissions(&zz)
	customAvailable := perms["custom_model_available"] == true
	customReason, _ := perms["custom_model_unavailable_reason"].(string)
	var customList []models.CustomModel
	db.Where("zz_id = ?", zz.ID).Preload("Category").Find(&customList)
	for _, item := range customList {
		category := ""
		if item.Category != nil {
			category = item.Category.Name
		}
		available := customAvailable && item.Status == 1 && item.ConnectStatus != 2
		unavailableReason := ""
		if !customAvailable {
			unavailableReason = customReason
		} else if item.Status != 1 {
			unavailableReason = "自定义模型已停用"
		} else if item.ConnectStatus == 2 {
			unavailableReason = item.ConnectMsg
			if unavailableReason == "" {
				unavailableReason = "自定义模型连通异常"
			}
		}
		result = append(result, CloudModel{
			ID:                item.ID,
			Source:            "custom",
			Name:              item.Name,
			ModelName:         item.ModelName,
			Function:          normalizeModelFunction(item.Function),
			Category:          category,
			Description:       "站长自定义模型",
			MaxTokens:         item.MaxTokens,
			ConnectStatus:     item.ConnectStatus,
			ConnectMsg:        item.ConnectMsg,
			Available:         available,
			UnavailableReason: unavailableReason,
			CostPricing: gin.H{
				"currency":                        "CNY",
				"input_price_per_million_tokens":  0,
				"output_price_per_million_tokens": 0,
				"cache_price_per_million_tokens":  0,
				"image_price_per_item":            0,
				"video_price_per_item":            0,
				"note":                            "自定义模型成本由站长自有渠道承担，云端不下发自定义渠道密钥和成本价。",
			},
			SellPricing: gin.H{
				"note":                            "站长客户端可自行设置自定义模型售卖价。",
				"input_price_per_million_tokens":  0,
				"output_price_per_million_tokens": 0,
				"image_price_per_item":            0,
				"video_price_per_item":            0,
			},
			PriceType:          "custom",
			Capabilities:       item.Capabilities,
			SupportReference:   item.SupportReference,
			MaxReferenceImages: item.MaxReferenceImages,
			SupportedSizes:     item.SupportedSizes,
			SupportedDurations: item.SupportedDurations,
		})
	}

	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"pid":                   zz.PID,
		"permissions":           perms,
		"balance":               zz.Balance,
		"chat_tokens":           zz.ChatTokens,
		"image_count":           zz.ImageCount,
		"video_count":           zz.VideoCount,
		"models_updated_at":     getModelsUpdatedAt(),
		"suggested_markup_rate": getConfigFloat("suggested_markup_rate", 1.3),
		"pricing_note":          "官方模型返回云端成本价；自定义模型只返回模型元信息，不下发自定义渠道API Key/API URL。",
		"models":                result,
	}))
}

func (cc *CloudController) Config(c *gin.Context) {
	started := time.Now()
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	if !cc.checkCloudRate(c, &zz) {
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"request_id":       fmt.Sprintf("conn-%d", started.UnixNano()),
		"pid":              zz.PID,
		"domain":           zz.Domain,
		"permissions":      cloudPermissions(&zz),
		"auth_version":     zz.AuthVersion,
		"auth_expire_time": zz.AuthExpireTime,
		"monthly_fee_paid": zz.MonthlyFeePaid,
		"monthly_fee_exp":  zz.MonthlyFeeExp,
		"account": gin.H{
			"balance":     zz.Balance,
			"chat_tokens": zz.ChatTokens,
			"image_count": zz.ImageCount,
			"video_count": zz.VideoCount,
		},
		"client_version": gin.H{
			"latest_version": getConfigValue("client_latest_version", "1.0.0"),
			"min_version":    getConfigValue("client_min_version", "1.0.0"),
			"download_url":   getConfigValue("client_download_url", ""),
			"force_update":   getConfigValue("client_force_update", "0") == "1",
			"update_notes":   getConfigValue("client_update_notes", ""),
		},
		"cloud_api": gin.H{
			"status":      getConfigValue("cloud_api_status", "1"),
			"maintenance": !configSwitchOn("cloud_api_status", true),
			"message":     getConfigValue("cloud_maintenance_message", "云端维护中，请稍后再试。"),
		},
		"endpoints": gin.H{
			"models": "/api/cloud/models",
			"chat":   "/api/cloud/chat",
			"images": "/api/cloud/images",
			"videos": "/api/cloud/videos",
			"task":   "/api/cloud/tasks/{task_no}",
		},
		"pricing_fields": gin.H{
			"cost": []string{"input_price_per_million_tokens", "output_price_per_million_tokens", "cache_price_per_million_tokens", "image_price_per_item", "video_price_per_item"},
			"sell": []string{"input_price_per_million_tokens", "output_price_per_million_tokens", "image_price_per_item", "video_price_per_item"},
		},
	}))
}

func (cc *CloudController) Status(c *gin.Context) {
	started := time.Now()
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	latency := time.Since(started).Milliseconds()
	status := "ok"
	statusText := "normal"
	message := "云端连接正常"
	maintenance := !configSwitchOn("cloud_api_status", true)
	if maintenance {
		status = "maintenance"
		statusText = "maintenance"
		message = getConfigValue("cloud_maintenance_message", "云端维护中，请稍后再试。")
	} else if zz.Balance <= 0 {
		status = "warning"
		statusText = "warning"
		message = "云端连接正常，但余额不足"
	}
	c.JSON(http.StatusOK, utils.Response(200, message, gin.H{
		"request_id":  fmt.Sprintf("conn-%d", started.UnixNano()),
		"status":      status,
		"status_text": statusText,
		"connected":   true,
		"latency_ms":  latency,
		"pid":         zz.PID,
		"domain":      zz.Domain,
		"permissions": cloudPermissions(&zz),
		"account": gin.H{
			"balance":     zz.Balance,
			"chat_tokens": zz.ChatTokens,
			"image_count": zz.ImageCount,
			"video_count": zz.VideoCount,
		},
		"client_version": gin.H{
			"latest_version": getConfigValue("client_latest_version", "1.0.0"),
			"min_version":    getConfigValue("client_min_version", "1.0.0"),
			"force_update":   getConfigValue("client_force_update", "0") == "1",
		},
		"cloud_api": gin.H{"maintenance": maintenance, "message": getConfigValue("cloud_maintenance_message", "云端维护中，请稍后再试。")},
	}))
}

func (cc *CloudController) Heartbeat(c *gin.Context) {
	started := time.Now()
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	var req cloudHeartbeatReq
	_ = c.ShouldBindJSON(&req)
	if req.ServerIP == "" {
		req.ServerIP = c.ClientIP()
	}
	if req.Domain == "" {
		req.Domain = zz.Domain
	}
	now := time.Now()
	updates := models.ClientHeartbeat{ZZID: zz.ID, PID: zz.PID, Domain: req.Domain, ClientVersion: req.ClientVersion, Language: req.Language, Runtime: req.Runtime, ServerIP: req.ServerIP, OS: req.OS, SiteURL: req.SiteURL, LatencyMS: req.LatencyMS, Status: "online", LastError: req.LastError, LastSeenAt: now}
	var heartbeat models.ClientHeartbeat
	if err := db.Where("zz_id = ?", zz.ID).First(&heartbeat).Error; err == nil {
		db.Model(&heartbeat).Updates(updates)
	} else {
		db.Create(&updates)
	}
	c.JSON(http.StatusOK, utils.Response(200, "心跳成功", gin.H{
		"connected":   true,
		"status":      "online",
		"latency_ms":  time.Since(started).Milliseconds(),
		"server_time": now.Format("2006-01-02 15:04:05"),
		"cloud_api":   gin.H{"maintenance": !configSwitchOn("cloud_api_status", true), "message": getConfigValue("cloud_maintenance_message", "云端维护中，请稍后再试。")},
	}))
}

func cloudPermissions(zz *models.ZhanZhang) gin.H {
	now := time.Now()
	pro := zz.AuthVersion == "pro" && (zz.AuthExpireTime == nil || zz.AuthExpireTime.After(now))
	authExpired := zz.AuthVersion == "pro" && zz.AuthExpireTime != nil && !zz.AuthExpireTime.After(now)
	monthlyPaidActive := zz.MonthlyFeePaid == 1 && zz.MonthlyFeeExp != nil && zz.MonthlyFeeExp.After(now)
	monthlyActive := pro && monthlyPaidActive
	reason := ""
	if authExpired {
		reason = "授权已到期，月租暂停使用"
	} else if !pro {
		reason = "免费版不支持自定义模型"
	} else if !monthlyPaidActive {
		reason = "月租已到期，模型已停用"
	}
	return gin.H{
		"auth_version":                    zz.AuthVersion,
		"auth_expire_time":                zz.AuthExpireTime,
		"auth_expired":                    authExpired,
		"is_pro":                          pro,
		"is_free":                         !pro,
		"monthly_fee_paid":                zz.MonthlyFeePaid == 1,
		"monthly_fee_paid_active":         monthlyPaidActive,
		"monthly_fee_active":              monthlyActive,
		"monthly_fee_paused":              monthlyPaidActive && !pro,
		"monthly_fee_exp":                 zz.MonthlyFeeExp,
		"custom_model_available":          monthlyActive,
		"custom_model_unavailable_reason": reason,
		"can_view_dashboard":              true,
		"can_recharge":                    true,
		"can_view_official_model":         true,
		"can_view_bills":                  true,
		"can_manage_profile":              true,
		"can_manage_custom_model":         pro,
		"can_manage_channel":              pro,
		"can_change_domain":               pro,
		"can_regenerate_key":              pro,
		"can_use_client":                  pro,
		"free_reason": func() string {
			if authExpired {
				return "授权已到期，请续费授权版后继续使用完整功能"
			}
			return "免费版仅支持首页、充值、官方模型浏览、账单和个人中心；请升级授权版解锁完整功能"
		}(),
		"can_use_cloud_api":     true,
		"can_test_model":        pro,
		"can_open_custom_model": pro,
		"domain_verify_enabled": configSwitchOn("domain_verify_status", true),
	}
}

func (cc *CloudController) Chat(c *gin.Context) {
	if !cc.checkMaintenance(c) {
		return
	}
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	if !cc.checkCloudRate(c, &zz) {
		return
	}
	var req struct {
		Source          string                 `json:"source"`
		ModelID         uint                   `json:"model_id"`
		Model           string                 `json:"model" binding:"required"`
		Message         string                 `json:"message"`
		Messages        []services.ChatMessage `json:"messages"`
		MaxTokens       int                    `json:"max_tokens"`
		Stream          bool                   `json:"stream"`
		ClientRequestID string                 `json:"client_request_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		cloudError(c, CloudErrParam, "参数错误", nil)
		return
	}
	if req.Message == "" && len(req.Messages) > 0 {
		req.Message = req.Messages[len(req.Messages)-1].Content
	}
	if req.Message == "" {
		cloudError(c, CloudErrParam, "message不能为空", nil)
		return
	}
	if req.Source == "custom" {
		cc.customChat(c, &zz, req.ModelID, req.Model, req.Message, req.Messages, req.MaxTokens, req.Stream)
		return
	}
	model, ok := cc.loadModel(c, req.ModelID, req.Model)
	if !ok {
		return
	}
	req.MaxTokens = clampMaxTokens(req.MaxTokens, model.MaxTokens)
	if model.Function != "" && normalizeModelFunction(model.Function) != "chat" {
		cloudError(c, CloudErrModel, "该模型不是聊天功能模型", nil)
		return
	}
	if zz.Balance <= 0 {
		cloudError(c, CloudErrBalance, "余额不足，请充值后使用", nil)
		return
	}
	estimatedCost := estimateOfficialCost(&model, "chat", int64(len([]rune(req.Message))), int64(req.MaxTokens), 0)
	if zz.Balance < estimatedCost {
		cloudError(c, CloudErrBalance, fmt.Sprintf("余额不足，预计至少需要%.6f元", estimatedCost), nil)
		return
	}

	billing := services.NewBillingService(db)
	reserved := estimatedCost
	if reserved == 0 {
		reserved = 0.000001
	}
	if err := billing.ReserveZZBalance(zz.ID, reserved); err != nil {
		cloudError(c, CloudErrBalance, err.Error(), nil)
		return
	}
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: zz.ID, Source: clientTaskSource(c), Function: "chat", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: req.Message, Reserved: reserved, RequestBody: enrichClientRequest(c, req)})
	if taskLog.ID == 0 {
		billing.RefundZZBalance(zz.ID, reserved)
		msg := taskLog.ErrorMsg
		if msg == "" {
			msg = "创建云端任务失败"
		}
		cloudError(c, CloudErrTask, msg, nil)
		return
	}

	if req.Stream {
		cc.chatStream(c, &zz, &model, req.Message, req.Messages, req.MaxTokens, reserved, billing, taskLog)
		return
	}

	var result *services.TestResult
	started := time.Now()
	accepted, err := services.TryRunZZLimited(db, zz.ID, func() error {
		channelAccepted, channelErr := services.TryRunChannelLimited(db, model.ChannelID, model.Channel.MaxConcurrency, func() error {
			result = (&services.ChannelService{}).ChatModelWithMessages(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, req.Message, req.Messages, req.MaxTokens, modelTestTimeout(utils.CapabilityChat, model.Channel.Timeout))
			return nil
		})
		if !channelAccepted {
			return channelErr
		}
		return channelErr
	})
	if !accepted || err != nil {
		_ = billing.RefundReservedTaskBalance(taskLog.ID, limiterErrorMessage(err))
		_ = services.FailModelTaskLog(db, taskLog, limiterErrorMessage(err))
		cloudError(c, CloudErrRateLimit, limiterErrorMessage(err), nil)
		return
	}
	recordChannelCall(model.ChannelID, model.Channel.Name, model.Channel.APIURL, result != nil && result.Success, safeResultMessage(result), started)
	if result != nil && result.Success {
		category := chargeCategoryFromResult(result, "chat")
		cost := calculateOfficialTestCost(&model, result, category)
		result.Cost = cost
		if err := billing.FinalizeZZBalanceAndFinishChatTask(taskLog.ID, reserved, cost, category, result); err != nil {
			_ = services.FailModelTaskLog(db, taskLog, "调用成功但扣费失败: "+err.Error())
			cloudError(c, CloudErrBalance, "调用成功但扣费失败: "+err.Error(), result)
			return
		}
		cc.updateModelStats(&model, result, cost)
		db.First(taskLog, taskLog.ID)
	} else {
		_ = billing.RefundReservedTaskBalance(taskLog.ID, safeResultMessage(result))
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
		db.First(taskLog, taskLog.ID)
		cloudError(c, CloudErrUpstream, safeResultMessage(result), result)
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "调用完成", cloudPayload(taskLog.TaskNo, result, result, taskLog.Cost, taskLog.Status == "succeeded", taskLog.ID)))
}

func (cc *CloudController) chatStream(c *gin.Context, zz *models.ZhanZhang, model *models.Model, message string, messages []services.ChatMessage, maxTokens int, estimatedCost float64, billing *services.BillingService, taskLog *models.ModelTaskLog) {
	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	if !ok {
		_ = billing.RefundReservedTaskBalance(taskLog.ID, "当前环境不支持流式输出")
		_ = services.FailModelTaskLog(db, taskLog, "当前环境不支持流式输出")
		cloudError(c, CloudErrUpstream, "当前环境不支持流式输出", nil)
		return
	}

	var result *services.TestResult
	started := time.Now()
	streamParser := newSSEDeltaParser()
	accepted, err := services.TryRunZZLimited(db, zz.ID, func() error {
		channelAccepted, channelErr := services.TryRunChannelLimited(db, model.ChannelID, model.Channel.MaxConcurrency, func() error {
			result = (&services.ChannelService{}).ChatModelStreamWithMessages(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, message, messages, maxTokens, modelTestTimeout(utils.CapabilityChat, model.Channel.Timeout), func(chunk string) {
				for _, delta := range streamParser.Push(chunk) {
					payload, _ := json.Marshal(gin.H{"content": delta})
					_, _ = w.Write([]byte("event: delta\ndata: " + string(payload) + "\n\n"))
				}
				flusher.Flush()
			})
			return nil
		})
		if !channelAccepted {
			return channelErr
		}
		return channelErr
	})
	if !accepted || err != nil {
		_ = billing.RefundReservedTaskBalance(taskLog.ID, limiterErrorMessage(err))
		_ = services.FailModelTaskLog(db, taskLog, limiterErrorMessage(err))
		payload, _ := json.Marshal(gin.H{"error_type": "submit_failed", "message": limiterErrorMessage(err), "status": "failed"})
		_, _ = w.Write([]byte("event: error\ndata: " + string(payload) + "\n\n"))
		flusher.Flush()
		return
	}
	for _, delta := range streamParser.Flush() {
		payload, _ := json.Marshal(gin.H{"content": delta})
		_, _ = w.Write([]byte("event: delta\ndata: " + string(payload) + "\n\n"))
		flusher.Flush()
	}
	recordChannelCall(model.ChannelID, model.Channel.Name, model.Channel.APIURL, result != nil && result.Success, safeResultMessage(result), started)
	charged := false
	cost := 0.0
	if result != nil && result.Success {
		category := chargeCategoryFromResult(result, "chat")
		cost = calculateOfficialTestCost(model, result, category)
		result.Cost = cost
		if err := billing.FinalizeZZBalanceAndFinishChatTask(taskLog.ID, estimatedCost, cost, category, result); err != nil {
			_ = services.FailModelTaskLog(db, taskLog, "调用成功但扣费失败: "+err.Error())
			_, _ = w.Write([]byte(fmt.Sprintf("event: billing_error\ndata: %s\n\n", err.Error())))
			flusher.Flush()
			return
		}
		cc.updateModelStats(model, result, cost)
		charged = true
	} else {
		_ = billing.RefundReservedTaskBalance(taskLog.ID, safeResultMessage(result))
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
		payload, _ := json.Marshal(gin.H{"error_type": classifyErrorMessage(safeResultMessage(result)), "message": safeResultMessage(result), "upstream_raw_response": func() string {
			if result != nil {
				return result.RawResponse
			}
			return ""
		}(), "status": "failed"})
		_, _ = w.Write([]byte("event: error\ndata: " + string(payload) + "\n\n"))
		flusher.Flush()
		return
	}
	db.First(taskLog, taskLog.ID)
	payload := cloudPayload(taskLog.TaskNo, result, result, taskLog.Cost, charged, taskLog.ID)
	summary, _ := json.Marshal(payload)
	_, _ = w.Write([]byte("event: ai_cloud_done\ndata: " + string(summary) + "\n\n"))
	flusher.Flush()
}

type sseDeltaParser struct{ pending string }

func newSSEDeltaParser() *sseDeltaParser { return &sseDeltaParser{} }

func (p *sseDeltaParser) Push(chunk string) []string {
	p.pending += chunk
	out := []string{}
	for {
		idx := strings.Index(p.pending, "\n\n")
		sepLen := 2
		if idx < 0 {
			idx = strings.Index(p.pending, "\r\n\r\n")
			sepLen = 4
		}
		if idx < 0 {
			break
		}
		block := p.pending[:idx]
		p.pending = p.pending[idx+sepLen:]
		out = append(out, extractSSEDeltaChunks(block)...)
	}
	return out
}

func (p *sseDeltaParser) Flush() []string {
	if strings.TrimSpace(p.pending) == "" {
		return nil
	}
	out := extractSSEDeltaChunks(p.pending)
	p.pending = ""
	return out
}

func extractSSEDeltaChunks(chunk string) []string {
	out := []string{}
	for _, line := range strings.Split(strings.ReplaceAll(chunk, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var data map[string]interface{}
		if json.Unmarshal([]byte(payload), &data) != nil {
			continue
		}
		if delta := openAISSEDDelta(data); delta != "" {
			out = append(out, delta)
		}
	}
	return out
}

func openAISSEDDelta(data map[string]interface{}) string {
	choices, _ := data["choices"].([]interface{})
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

func (cc *CloudController) customChat(c *gin.Context, zz *models.ZhanZhang, modelID uint, modelName, message string, messages []services.ChatMessage, maxTokens int, stream bool) {
	model, ok := cc.loadCustomModel(c, zz.ID, modelID, modelName, "chat")
	if !ok {
		return
	}
	if maxTokens <= 0 {
		maxTokens = model.MaxTokens
	}
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: zz.ID, Source: clientCustomTaskSource(c), Function: "chat", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: message, RequestBody: enrichClientRequest(c, gin.H{"source": "custom", "model": modelName, "message": message, "max_tokens": maxTokens})})
	if stream {
		cc.customChatStream(c, zz, &model, message, messages, maxTokens, taskLog)
		return
	}
	result := (&services.ChannelService{}).ChatModelWithMessages(model.APIURL, model.APIKey, model.ModelName, message, messages, maxTokens, modelTestTimeout(utils.CapabilityChat, 30))
	if result == nil || !result.Success {
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
		cloudError(c, CloudErrUpstream, safeResultMessage(result), result)
		return
	}
	category := chargeCategoryFromResult(result, "chat")
	if err := services.NewBillingService(db).ChargeZZCustomUsageAndFinishTask(taskLog.ID, category, result); err != nil {
		_ = services.FailModelTaskLog(db, taskLog, err.Error())
		cloudError(c, CloudErrBalance, err.Error(), result)
		return
	}
	db.First(taskLog, taskLog.ID)
	c.JSON(http.StatusOK, utils.Response(200, "调用完成", cloudPayload(taskLog.TaskNo, result, result, result.Cost, true, taskLog.ID)))
}

func (cc *CloudController) customChatStream(c *gin.Context, zz *models.ZhanZhang, model *models.CustomModel, message string, messages []services.ChatMessage, maxTokens int, taskLog *models.ModelTaskLog) {
	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	if !ok {
		_ = services.FailModelTaskLog(db, taskLog, "当前环境不支持流式输出")
		return
	}
	streamParser := newSSEDeltaParser()
	started := time.Now()
	result := (&services.ChannelService{}).ChatModelStreamWithMessages(model.APIURL, model.APIKey, model.ModelName, message, messages, maxTokens, modelTestTimeout(utils.CapabilityChat, 30), func(chunk string) {
		for _, delta := range streamParser.Push(chunk) {
			payload, _ := json.Marshal(gin.H{"content": delta})
			_, _ = w.Write([]byte("event: delta\ndata: " + string(payload) + "\n\n"))
		}
		flusher.Flush()
	})
	for _, delta := range streamParser.Flush() {
		payload, _ := json.Marshal(gin.H{"content": delta})
		_, _ = w.Write([]byte("event: delta\ndata: " + string(payload) + "\n\n"))
		flusher.Flush()
	}
	recordChannelCall(model.ChannelID, model.Name, model.APIURL, result != nil && result.Success, safeResultMessage(result), started)
	if result == nil || !result.Success {
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
		payload, _ := json.Marshal(gin.H{"error_type": classifyErrorMessage(safeResultMessage(result)), "message": safeResultMessage(result), "status": "failed"})
		_, _ = w.Write([]byte("event: error\ndata: " + string(payload) + "\n\n"))
		flusher.Flush()
		return
	}
	category := chargeCategoryFromResult(result, "chat")
	if err := services.NewBillingService(db).ChargeZZCustomUsageAndFinishTask(taskLog.ID, category, result); err != nil {
		_ = services.FailModelTaskLog(db, taskLog, err.Error())
		payload, _ := json.Marshal(gin.H{"error_type": "billing_failed", "message": err.Error(), "status": "failed"})
		_, _ = w.Write([]byte("event: error\ndata: " + string(payload) + "\n\n"))
		flusher.Flush()
		return
	}
	db.First(taskLog, taskLog.ID)
	payload := cloudPayload(taskLog.TaskNo, result, result, result.Cost, true, taskLog.ID)
	summary, _ := json.Marshal(payload)
	_, _ = w.Write([]byte("event: ai_cloud_done\ndata: " + string(summary) + "\n\n"))
	flusher.Flush()
}

func (cc *CloudController) customImage(c *gin.Context, zz *models.ZhanZhang, modelID uint, modelName, prompt string, n int, size string, aspectRatio string, responseFormat string, image string, images []string) {
	model, ok := cc.loadCustomModel(c, zz.ID, modelID, modelName, "image")
	if !ok {
		return
	}
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: zz.ID, Source: clientCustomTaskSource(c), Function: "image", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: prompt, RequestBody: enrichClientRequest(c, gin.H{"source": "custom", "model": modelName, "prompt": prompt, "n": n, "size": size, "aspect_ratio": aspectRatio, "response_format": responseFormat, "image": image, "images": images})})
	result := (&services.ChannelService{}).ImageModelOpenAI(model.APIURL, model.APIKey, model.ModelName, prompt, n, size, aspectRatio, responseFormat, image, images, modelTestTimeout(utils.CapabilityImageGeneration, 30))
	if result == nil || !result.Success {
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
		cloudError(c, CloudErrUpstream, safeResultMessage(result), result)
		return
	}
	if err := services.NewBillingService(db).ChargeZZCustomUsageAndFinishTask(taskLog.ID, "image", result); err != nil {
		_ = services.FailModelTaskLog(db, taskLog, err.Error())
		cloudError(c, CloudErrBalance, err.Error(), result)
		return
	}
	db.First(taskLog, taskLog.ID)
	c.JSON(http.StatusOK, utils.Response(200, "图片生成完成", cloudPayload(taskLog.TaskNo, result, result, result.Cost, true, taskLog.ID)))
}

func (cc *CloudController) customVideo(c *gin.Context, zz *models.ZhanZhang, modelID uint, modelName, prompt string, size string, aspectRatio string, duration string, image string, images []string) {
	model, ok := cc.loadCustomModel(c, zz.ID, modelID, modelName, "video")
	if !ok {
		return
	}
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: zz.ID, Source: clientCustomTaskSource(c), Function: "video", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: prompt, RequestBody: enrichClientRequest(c, gin.H{"source": "custom", "model": modelName, "prompt": prompt, "size": size, "aspect_ratio": aspectRatio, "duration": duration, "image": image, "images": images})})
	result := (&services.ChannelService{}).VideoModelWithOpenAIImages(model.APIURL, model.APIKey, model.ModelName, prompt, size, aspectRatio, duration, image, images, modelTestTimeout(utils.CapabilityVideoGeneration, 30))
	if result == nil || !result.Success {
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
		cloudError(c, CloudErrUpstream, safeResultMessage(result), result)
		return
	}
	if err := services.NewBillingService(db).ChargeZZCustomUsageAndFinishTask(taskLog.ID, "video", result); err != nil {
		_ = services.FailModelTaskLog(db, taskLog, err.Error())
		cloudError(c, CloudErrBalance, err.Error(), result)
		return
	}
	db.First(taskLog, taskLog.ID)
	c.JSON(http.StatusOK, utils.Response(200, "视频生成完成", cloudPayload(taskLog.TaskNo, result, result, result.Cost, true, taskLog.ID)))
}

func (cc *CloudController) loadCustomModel(c *gin.Context, zzID uint, modelID uint, name, function string) (models.CustomModel, bool) {
	var zz models.ZhanZhang
	if err := db.First(&zz, zzID).Error; err != nil {
		cloudError(c, CloudErrAuth, "站长不存在", nil)
		return models.CustomModel{}, false
	}
	perms := cloudPermissions(&zz)
	if perms["custom_model_available"] != true {
		cloudError(c, CloudErrModel, fmt.Sprintf("%v", perms["custom_model_unavailable_reason"]), nil)
		return models.CustomModel{}, false
	}
	var model models.CustomModel
	query := db.Where("zz_id = ?", zzID)
	var err error
	if modelID > 0 {
		err = query.Where("id = ?", modelID).First(&model).Error
	} else {
		err = query.Where("model_name = ? OR name = ?", name, name).First(&model).Error
	}
	if err != nil {
		cloudError(c, CloudErrModel, "自定义模型不存在", nil)
		return model, false
	}
	if model.Status != 1 || model.ConnectStatus == 2 {
		msg := model.ConnectMsg
		if msg == "" {
			msg = "自定义模型已停用"
		}
		cloudError(c, CloudErrModel, msg, nil)
		return model, false
	}
	if normalizeModelFunction(model.Function) != function {
		cloudError(c, CloudErrModel, "自定义模型功能类型不匹配", nil)
		return model, false
	}
	return model, true
}

func (cc *CloudController) Image(c *gin.Context) {
	if !cc.checkMaintenance(c) {
		return
	}
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	if !cc.checkCloudRate(c, &zz) {
		return
	}
	var req cloudImageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		cloudError(c, CloudErrParam, "参数错误", nil)
		return
	}
	if req.N <= 0 {
		req.N = 1
	}
	if req.Source == "custom" {
		cc.customImage(c, &zz, req.ModelID, req.Model, req.Prompt, req.N, req.Size, req.AspectRatio, req.ResponseFormat, req.Image, req.Images)
		return
	}

	model, ok := cc.loadModel(c, req.ModelID, req.Model)
	if !ok {
		return
	}
	if model.Function != "" && normalizeModelFunction(model.Function) != "image" {
		cloudError(c, CloudErrModel, "该模型不是图片生成功能模型", nil)
		return
	}
	if zz.Balance <= 0 {
		cloudError(c, CloudErrBalance, "余额不足，请充值后使用", nil)
		return
	}
	estimatedCost := estimateOfficialCost(&model, "image", int64(len([]rune(req.Prompt))), 0, 0) + float64(req.N-1)*model.ImagePrice
	if zz.Balance < estimatedCost {
		cloudError(c, CloudErrBalance, fmt.Sprintf("余额不足，预计至少需要%.6f元", estimatedCost), nil)
		return
	}

	reserved := estimatedCost
	if reserved == 0 {
		reserved = 0.000001
	}
	billing := services.NewBillingService(db)
	if err := billing.ReserveZZBalance(zz.ID, reserved); err != nil {
		cloudError(c, CloudErrBalance, err.Error(), nil)
		return
	}
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: zz.ID, Source: clientTaskSource(c), Function: "image", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: req.Prompt, Reserved: reserved, Status: "queued", RequestBody: enrichClientRequest(c, req)})
	if taskLog.ID == 0 {
		billing.RefundZZBalance(zz.ID, reserved)
		msg := taskLog.ErrorMsg
		if msg == "" {
			msg = "创建云端任务失败"
		}
		cloudError(c, CloudErrUpstream, msg, nil)
		return
	}
	services.EnqueueModelTask(db, taskLog.ID)
	c.JSON(http.StatusOK, utils.Response(200, "图片任务已提交", taskPayload(taskLog)))
}

func (cc *CloudController) Video(c *gin.Context) {
	if !cc.checkMaintenance(c) {
		return
	}
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	if !cc.checkCloudRate(c, &zz) {
		return
	}
	var req cloudVideoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		cloudError(c, CloudErrParam, "参数错误", nil)
		return
	}
	if req.Source == "custom" {
		cc.customVideo(c, &zz, req.ModelID, req.Model, req.Prompt, req.Size, req.AspectRatio, req.Duration, req.Image, req.Images)
		return
	}
	model, ok := cc.loadModel(c, req.ModelID, req.Model)
	if !ok {
		return
	}
	if model.Function != "" && normalizeModelFunction(model.Function) != "video" {
		cloudError(c, CloudErrModel, "该模型不是视频生成功能模型", nil)
		return
	}
	if zz.Balance <= 0 {
		cloudError(c, CloudErrBalance, "余额不足，请充值后使用", nil)
		return
	}
	estimatedCost := estimateOfficialCost(&model, "video", int64(len([]rune(req.Prompt))), 0, 0)
	if zz.Balance < estimatedCost {
		cloudError(c, CloudErrBalance, fmt.Sprintf("余额不足，预计至少需要%.6f元", estimatedCost), nil)
		return
	}
	reserved := estimatedCost
	if reserved == 0 {
		reserved = 0.000001
	}
	billing := services.NewBillingService(db)
	if err := billing.ReserveZZBalance(zz.ID, reserved); err != nil {
		cloudError(c, CloudErrBalance, err.Error(), nil)
		return
	}
	req.Duration = normalizeSupportedDuration(req.Duration, model.SupportedDurations)
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: zz.ID, Source: clientTaskSource(c), Function: "video", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: req.Prompt, Reserved: reserved, Status: "queued", RequestBody: enrichClientRequest(c, req)})
	if taskLog.ID == 0 {
		billing.RefundZZBalance(zz.ID, reserved)
		msg := taskLog.ErrorMsg
		if msg == "" {
			msg = "创建云端任务失败"
		}
		cloudError(c, CloudErrUpstream, msg, nil)
		return
	}
	services.EnqueueModelTask(db, taskLog.ID)
	c.JSON(http.StatusOK, utils.Response(200, "视频任务已提交", taskPayload(taskLog)))
}

func (cc *CloudController) Task(c *gin.Context) {
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	taskNo := strings.TrimSpace(c.Param("task_no"))
	var task models.ModelTaskLog
	if err := db.Where("task_no = ? AND zz_id = ?", taskNo, zz.ID).First(&task).Error; err != nil {
		cloudError(c, CloudErrTask, "任务不存在", nil)
		return
	}
	if task.Status == "running" || task.Status == "queued" || task.Status == "failed" {
		services.RefreshModelTaskOnce(db, task.ID)
		db.First(&task, task.ID)
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", taskPayload(&task)))
}

func (cc *CloudController) ClientTask(c *gin.Context) {
	zz, ok := cc.authenticate(c)
	if !ok {
		return
	}
	requestID := strings.TrimSpace(c.Param("request_id"))
	if requestID == "" {
		cloudError(c, CloudErrTask, "客户端请求号不能为空", nil)
		return
	}
	var task models.ModelTaskLog
	if err := db.Where("zz_id = ? AND request_body LIKE ?", zz.ID, "%"+requestID+"%").Order("id DESC").First(&task).Error; err != nil {
		cloudError(c, CloudErrTask, "任务不存在", nil)
		return
	}
	if task.Status == "running" || task.Status == "queued" || task.Status == "failed" {
		services.RefreshModelTaskOnce(db, task.ID)
		db.First(&task, task.ID)
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", taskPayload(&task)))
}

func safeResultMessage(result *services.TestResult) string {
	if result == nil {
		return "未返回结果"
	}
	return result.Message
}

func limiterErrorMessage(err error) string {
	if err == nil {
		return "当前模型调用繁忙，请稍后重试"
	}
	return err.Error()
}

func (cc *CloudController) authenticate(c *gin.Context) (models.ZhanZhang, bool) {
	pid := c.GetHeader("X-AI-Cloud-PID")
	apiKey := c.GetHeader("X-AI-Cloud-Key")
	if apiKey == "" {
		auth := c.GetHeader("Authorization")
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			apiKey = strings.TrimSpace(auth[7:])
		}
	}
	if pid == "" {
		pid = c.Query("pid")
	}
	if apiKey == "" {
		apiKey = c.Query("api_key")
	}
	if (pid == "" || apiKey == "") && c.Request.Body != nil {
		body, _ := c.GetRawData()
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		var payload map[string]interface{}
		if json.Unmarshal(body, &payload) == nil {
			if pid == "" {
				if v, ok := payload["pid"].(string); ok {
					pid = strings.TrimSpace(v)
				}
			}
			if apiKey == "" {
				if v, ok := payload["api_key"].(string); ok {
					apiKey = strings.TrimSpace(v)
				}
			}
		}
	}
	pid = strings.TrimSpace(pid)
	apiKey = strings.TrimSpace(apiKey)
	var zz models.ZhanZhang
	if pid == "" || apiKey == "" {
		cloudError(c, CloudErrAuth, "缺少PID或API Key", nil)
		return zz, false
	}
	if err := db.Where(&models.ZhanZhang{PID: pid}).First(&zz).Error; err != nil {
		cloudError(c, CloudErrAuth, "PID不存在", nil)
		return zz, false
	}
	if zz.Status != 1 {
		cloudError(c, CloudErrAuth, "站长账号已禁用", nil)
		return zz, false
	}
	licenseToken := cc.getLicenseToken(c)
	if zz.ApiKey != apiKey {
		cloudError(c, CloudErrAuth, "API Key不匹配，请检查是否重新生成过Key", nil)
		return zz, false
	}
	if !cc.verifyDomain(c, &zz, licenseToken) {
		return zz, false
	}
	return zz, true
}

func (cc *CloudController) checkCloudRate(c *gin.Context, zz *models.ZhanZhang) bool {
	limit := getConfigInt("api_key_rate_per_minute", 120)
	if limit <= 0 {
		return true
	}
	ok, err := services.CheckRateLimit(db, fmt.Sprintf("api-key:%s", zz.ApiKey), limit, time.Minute)
	if err != nil || !ok {
		cloudError(c, CloudErrRateLimit, "请求过于频繁，请稍后重试", nil)
		return false
	}
	return true
}

func getConfigInt(key string, defaultValue int) int {
	var value string
	db.Model(&models.SysConfig{}).Where("`key` = ?", key).Pluck("value", &value)
	n, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return n
}

func getModelsUpdatedAt() string {
	configured := strings.TrimSpace(getConfigValue("models_updated_at", ""))
	if configured != "" {
		return configured
	}
	var updatedAt time.Time
	db.Model(&models.Model{}).Select("MAX(updated_at)").Row().Scan(&updatedAt)
	if updatedAt.IsZero() {
		return ""
	}
	return updatedAt.Format("2006-01-02 15:04:05")
}

func modelUnavailableReason(model *models.Model) string {
	if model == nil {
		return "模型不存在"
	}
	if model.Status != 1 {
		return "模型已下架"
	}
	if model.Channel == nil {
		return "模型未关联渠道"
	}
	if model.Channel.Status != 1 {
		return "模型渠道已停用"
	}
	if model.ConnectStatus == 2 {
		if model.ConnectMsg != "" {
			return model.ConnectMsg
		}
		return "模型连通异常"
	}
	return ""
}

func modelPriceType(prices ...float64) string {
	for _, price := range prices {
		if price > 0 {
			return "paid"
		}
	}
	return "free"
}

func (cc *CloudController) checkMaintenance(c *gin.Context) bool {
	if configSwitchOn("cloud_api_status", true) {
		return true
	}
	cloudError(c, CloudErrMaintenance, getConfigValue("cloud_maintenance_message", "云端维护中，请稍后再试。"), gin.H{"maintenance": true})
	return false
}

func enrichClientRequest(c *gin.Context, req interface{}) gin.H {
	body, _ := json.Marshal(req)
	payload := gin.H{}
	_ = json.Unmarshal(body, &payload)
	clientRequestID := ""
	if v, ok := payload["client_request_id"].(string); ok {
		clientRequestID = strings.TrimSpace(v)
	}
	if clientRequestID == "" {
		clientRequestID = strings.TrimSpace(c.GetHeader("X-Client-Request-ID"))
	}
	if clientRequestID != "" {
		payload["client_request_id"] = clientRequestID
	}
	if domain := strings.TrimSpace(c.GetHeader("X-Client-Domain")); domain != "" {
		payload["client_domain"] = domain
	}
	if siteURL := strings.TrimSpace(c.GetHeader("X-Client-Site-URL")); siteURL != "" {
		payload["client_site_url"] = siteURL
	}
	payload["request_from"] = clientTaskSource(c)
	return payload
}

func clientTaskSource(c *gin.Context) string {
	if strings.TrimSpace(c.GetHeader("X-Client-Request-ID")) != "" || strings.TrimSpace(c.GetHeader("X-Client-Domain")) != "" {
		return "client"
	}
	return "cloud"
}

func clientCustomTaskSource(c *gin.Context) string {
	if clientTaskSource(c) == "client" {
		return "client_custom"
	}
	return "custom"
}

func (cc *CloudController) getLicenseToken(c *gin.Context) string {
	token := strings.TrimSpace(c.Query("license_token"))
	if token != "" {
		return token
	}
	if c.Request.Body == nil {
		return ""
	}
	body, _ := c.GetRawData()
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	var payload map[string]interface{}
	if json.Unmarshal(body, &payload) == nil {
		if v, ok := payload["license_token"].(string); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (cc *CloudController) verifyDomain(c *gin.Context, zz *models.ZhanZhang, licenseToken string) bool {
	if !configSwitchOn("domain_verify_status", true) {
		return true
	}
	bound := normalizeDomain(zz.Domain)
	if bound == "" {
		cloudError(c, CloudErrDomain, "域名未授权", gin.H{"domain_authorized": false, "reason": "站长未绑定授权域名"})
		return false
	}
	requestDomain := normalizeDomain(c.Query("domain"))
	if requestDomain == "" {
		requestDomain = normalizeDomain(c.GetHeader("X-Client-Domain"))
	}
	authCode := strings.TrimSpace(c.Query("auth_code"))
	if authCode == "" {
		authCode = strings.TrimSpace(c.GetHeader("X-AI-Cloud-Code"))
	}
	if authCode == "" && c.Request.Body != nil {
		body, _ := c.GetRawData()
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		var payload map[string]interface{}
		if json.Unmarshal(body, &payload) == nil {
			if v, ok := payload["auth_code"].(string); ok {
				authCode = strings.TrimSpace(v)
			}
			if requestDomain == "" {
				if v, ok := payload["domain"].(string); ok {
					requestDomain = normalizeDomain(v)
				}
			}
		}
	}
	if requestDomain == "" {
		cloudError(c, CloudErrDomain, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": bound, "reason": "缺少当前访问域名"})
		return false
	}
	if !strings.EqualFold(requestDomain, bound) {
		cloudError(c, CloudErrDomain, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": bound, "request_domain": requestDomain, "reason": "当前访问域名未授权"})
		return false
	}
	if licenseToken != "" {
		if !utils.VerifyLicenseToken(licenseToken, zz.PID, bound) {
			cloudError(c, CloudErrDomain, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": bound, "reason": "授权令牌无效或已过期"})
			return false
		}
		return true
	}
	if authCode == "" || !strings.EqualFold(authCode, utils.GenerateDomainAuthCode(zz.PID, zz.ApiKey, bound)) {
		cloudError(c, CloudErrDomain, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": bound, "reason": "缺少或无效的域名授权码"})
		return false
	}
	return true
}

func normalizeDomain(domain string) string {
	return utils.NormalizeDomain(domain)
}

func configSwitchOn(key string, defaultOn bool) bool {
	def := "0"
	if defaultOn {
		def = "1"
	}
	value := strings.TrimSpace(strings.ToLower(getConfigValue(key, def)))
	switch value {
	case "1", "true", "on", "open", "enabled", "enable", "normal", "yes":
		return true
	case "0", "false", "off", "close", "closed", "disabled", "disable", "maintenance", "no":
		return false
	default:
		return defaultOn
	}
}

func (cc *CloudController) loadModel(c *gin.Context, modelID uint, name string) (models.Model, bool) {
	var model models.Model
	query := db.Preload("Channel").Where("status = 1")
	var err error
	if modelID > 0 {
		err = query.Where("id = ?", modelID).First(&model).Error
	} else {
		err = query.Where("model_name = ? OR name = ?", name, name).First(&model).Error
	}
	if err != nil {
		cloudError(c, CloudErrModel, "模型不存在或未启用", nil)
		return model, false
	}
	if model.Channel == nil {
		cloudError(c, CloudErrModel, "模型未关联渠道", nil)
		return model, false
	}
	if model.Channel.Status != 1 {
		cloudError(c, CloudErrModel, "模型渠道已停用", nil)
		return model, false
	}
	return model, true
}

func (cc *CloudController) updateModelStats(model *models.Model, result *services.TestResult, cost float64) {
	db.Model(model).Updates(map[string]interface{}{
		"total_calls":  gorm.Expr("total_calls + ?", 1),
		"total_tokens": gorm.Expr("total_tokens + ?", result.InputTokens+result.OutputTokens+result.CacheTokens),
		"total_cost":   gorm.Expr("total_cost + ?", cost),
	})
}
