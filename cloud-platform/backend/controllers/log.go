package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/utils"
)

type LogController struct{}

func (lc *LogController) AILogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	logType := strings.TrimSpace(c.Query("type"))
	status := strings.TrimSpace(c.Query("status"))
	zzID := strings.TrimSpace(c.Query("zz_id"))
	model := strings.TrimSpace(c.Query("model"))
	taskNo := strings.TrimSpace(c.Query("task_no"))
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	type aiLogRow struct {
		ID              uint      `json:"id"`
		TaskNo          string    `json:"task_no"`
		ZZID            uint      `json:"zz_id"`
		Type            string    `json:"type"`
		ModelName       string    `json:"model_name"`
		Status          string    `json:"status"`
		Progress        int       `json:"progress"`
		Cost            float64   `json:"cost"`
		InputTokens     int64     `json:"input_tokens"`
		OutputTokens    int64     `json:"output_tokens"`
		CacheTokens     int64     `json:"cache_tokens"`
		ImageCount      int64     `json:"image_count"`
		VideoCount      int64     `json:"video_count"`
		DurationSeconds int64     `json:"duration_seconds"`
		IP              string    `json:"ip"`
		UserAgent       string    `json:"user_agent"`
		ErrorMsg        string    `json:"error_msg"`
		CreatedAt       time.Time `json:"created_at"`
	}
	var tasks []models.ModelTaskLog
	var total int64
	q := db.Model(&models.ModelTaskLog{}).Where("function IN ?", []string{"chat", "image", "video"})
	if logType != "" {
		q = q.Where("function = ?", logType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if zzID != "" {
		q = q.Where("zz_id = ?", zzID)
	}
	if taskNo != "" {
		q = q.Where("task_no LIKE ?", "%"+taskNo+"%")
	}
	if model != "" {
		q = q.Where("model_name LIKE ?", "%"+model+"%")
	}
	if startDate != "" {
		q = q.Where("created_at >= ?", startDate+" 00:00:00")
	}
	if endDate != "" {
		q = q.Where("created_at <= ?", endDate+" 23:59:59")
	}
	q.Count(&total)
	q.Select("id, task_no, zz_id, function, model_name, status, progress, cost, input_tokens, output_tokens, cache_tokens, image_count, video_count, error_msg, request_body, started_at, finished_at, created_at").Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&tasks)
	rows := make([]aiLogRow, 0, len(tasks))
	for _, item := range tasks {
		duration := int64(0)
		if item.StartedAt != nil && item.FinishedAt != nil {
			duration = int64(item.FinishedAt.Sub(*item.StartedAt).Seconds())
		}
		ip, ua := requestMetaFromTask(item.RequestBody)
		rows = append(rows, aiLogRow{ID: item.ID, TaskNo: item.TaskNo, ZZID: item.ZZID, Type: item.Function, ModelName: item.ModelName, Status: item.Status, Progress: item.Progress, Cost: item.Cost, InputTokens: item.InputTokens, OutputTokens: item.OutputTokens, CacheTokens: item.CacheTokens, ImageCount: item.ImageCount, VideoCount: item.VideoCount, DurationSeconds: duration, IP: ip, UserAgent: ua, ErrorMsg: truncateRunes(sanitizeUpstreamMessage(item.ErrorMsg), 180), CreatedAt: item.CreatedAt})
	}
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", rows, total))
}

func (lc *LogController) TokenLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	zzID := c.Query("zz_id")

	var logs []models.TokenLog
	var total int64
	query := db.Model(&models.TokenLog{})
	if zzID != "" {
		query = query.Where("zz_id = ?", zzID)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)

	var totalTokens int64
	var totalCost float64
	var totalCalls int64
	summaryQuery := db.Model(&models.TokenLog{})
	if zzID != "" {
		summaryQuery = summaryQuery.Where("zz_id = ?", zzID)
	}
	summaryQuery.Select("COALESCE(SUM(input_tokens + output_tokens + cache_tokens),0), COALESCE(SUM(cost),0), COUNT(*)").Row().Scan(&totalTokens, &totalCost, &totalCalls)
	resp := utils.PageResponse(200, "success", logs, total)
	resp["summary"] = gin.H{"total_tokens": totalTokens, "total_cost": totalCost, "total_calls": totalCalls}
	c.JSON(http.StatusOK, resp)
}

func (lc *LogController) BalanceLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	zzID := c.Query("zz_id")
	action := c.Query("action")
	var logs []models.BalanceLog
	var total int64
	query := db.Model(&models.BalanceLog{}).Where("action IN ?", []string{"admin_adjust", "admin_set", "daily_gift", "quota_add", "balance_add", "package_add", "monthly_open", "auth_upgrade", "recharge_paid", "balance_pay"})
	if zzID != "" {
		query = query.Where("zz_id = ?", zzID)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", logs, total))
}

func (lc *LogController) APIRequestLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	channelID := c.Query("channel_id")

	var logs []models.APIRequestLog
	var total int64
	query := db.Model(&models.APIRequestLog{})
	if channelID != "" {
		query = query.Where("channel_id = ?", channelID)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", logs, total))
}

func (lc *LogController) ModelCallLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	zzID := c.Query("zz_id")
	modelID := c.Query("model_id")

	var logs []models.TokenLog
	var total int64
	query := db.Model(&models.TokenLog{})
	if zzID != "" {
		query = query.Where("zz_id = ?", zzID)
	}
	if modelID != "" {
		query = query.Where("model_id = ?", modelID)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", logs, total))
}

func (lc *LogController) RechargeLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	zzID := c.Query("zz_id")

	var records []models.RechargeRecord
	var total int64
	query := db.Model(&models.RechargeRecord{})
	if zzID != "" {
		query = query.Where("zz_id = ?", zzID)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", records, total))
}

func (lc *LogController) ImageTaskLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	zzID := c.Query("zz_id")
	status := c.Query("status")

	var records []models.ModelTaskLog
	var total int64
	query := db.Model(&models.ModelTaskLog{}).Where("function IN ?", []string{"image", "video"})
	if zzID != "" {
		query = query.Where("zz_id = ?", zzID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)
	query.Select("id, task_no, zz_id, source, function, model_id, model_name, channel_id, status, progress, prompt, result, raw_response, cost, image_count, video_count, error_msg, created_at, updated_at").Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records)
	for i := range records {
		records[i].ErrorMsg = truncateRunes(sanitizeUpstreamMessage(records[i].ErrorMsg), 180)
	}
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", records, total))
}

func (lc *LogController) ModelTaskLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	zzID := c.Query("zz_id")
	status := c.Query("status")
	function := c.Query("function")
	taskNo := strings.TrimSpace(c.Query("task_no"))
	model := strings.TrimSpace(c.Query("model"))
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	detail := c.Query("detail") == "1"
	var records []models.ModelTaskLog
	var total int64
	query := db.Model(&models.ModelTaskLog{})
	if zzID != "" {
		query = query.Where("zz_id = ?", zzID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if function != "" {
		query = query.Where("function = ?", function)
	}
	if taskNo != "" {
		query = query.Where("task_no LIKE ?", "%"+taskNo+"%")
	}
	if model != "" {
		query = query.Where("model_name LIKE ?", "%"+model+"%")
	}
	if startDate != "" {
		query = query.Where("created_at >= ?", startDate+" 00:00:00")
	}
	if endDate != "" {
		query = query.Where("created_at <= ?", endDate+" 23:59:59")
	}
	query.Count(&total)
	if detail {
		query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records)
	} else {
		query.Select("id, task_no, zz_id, source, function, model_id, model_name, channel_id, status, progress, cost, reserved, attempts, input_tokens, output_tokens, cache_tokens, image_count, video_count, error_msg, started_at, finished_at, created_at, updated_at").Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records)
		for i := range records {
			records[i].ErrorMsg = truncateRunes(sanitizeUpstreamMessage(records[i].ErrorMsg), 180)
		}
	}
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", records, total))
}

func (lc *LogController) ModelTaskDetail(c *gin.Context) {
	id := c.Param("id")
	var task models.ModelTaskLog
	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "任务不存在", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", task))
}

func (lc *LogController) Clear(c *gin.Context) {
	typeName := c.Param("type")
	var err error
	switch typeName {
	case "token", "model-call":
		err = db.Where("1 = 1").Delete(&models.TokenLog{}).Error
	case "balance":
		err = db.Where("1 = 1").Delete(&models.BalanceLog{}).Error
	case "api-request":
		err = db.Where("1 = 1").Delete(&models.APIRequestLog{}).Error
	case "operation":
		err = db.Where("1 = 1").Delete(&models.OperationLog{}).Error
	case "recharge":
		err = db.Where("1 = 1").Delete(&models.RechargeRecord{}).Error
	case "image-task":
		err = db.Where("function IN ?", []string{"image", "video"}).Delete(&models.ModelTaskLog{}).Error
	case "model-task":
		err = db.Where("1 = 1").Delete(&models.ModelTaskLog{}).Error
	default:
		c.JSON(http.StatusOK, utils.Response(400, "未知日志类型", nil))
		return
	}
	if err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "清理失败", nil))
		return
	}
	LogOperation(c, "log", 0, "clear", "管理员清理日志类型:%s", typeName)
	c.JSON(http.StatusOK, utils.Response(200, "清理成功", nil))
}

func (lc *LogController) Delete(c *gin.Context) {
	typeName := c.Param("type")
	id := c.Param("id")
	var err error
	switch typeName {
	case "token", "model-call":
		err = db.Delete(&models.TokenLog{}, id).Error
	case "balance":
		err = db.Delete(&models.BalanceLog{}, id).Error
	case "api-request":
		err = db.Delete(&models.APIRequestLog{}, id).Error
	case "operation":
		err = db.Delete(&models.OperationLog{}, id).Error
	case "recharge":
		err = db.Delete(&models.RechargeRecord{}, id).Error
	case "image-task":
		err = db.Where("id = ? AND function IN ?", id, []string{"image", "video"}).Delete(&models.ModelTaskLog{}).Error
	case "model-task":
		err = db.Delete(&models.ModelTaskLog{}, id).Error
	default:
		c.JSON(http.StatusOK, utils.Response(400, "未知日志类型", nil))
		return
	}
	if err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	LogOperation(c, "log", 0, "delete", "管理员删除日志类型:%s ID:%s", typeName, id)
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}
