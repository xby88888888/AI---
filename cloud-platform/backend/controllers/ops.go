package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type OpsController struct{}

func (oc *OpsController) ClientVersion(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"latest_version": getConfigValue("client_latest_version", "1.0.0"),
		"min_version":    getConfigValue("client_min_version", "1.0.0"),
		"download_url":   getConfigValue("client_download_url", ""),
		"force_update":   getConfigValue("client_force_update", "0") == "1",
		"update_notes":   getConfigValue("client_update_notes", ""),
	}))
}

func (oc *OpsController) BillingAnomalies(c *gin.Context) {
	typeName := c.DefaultQuery("type", "zero_cost_success")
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
	selectFields := "id, task_no, zz_id, source, function, model_id, model_name, channel_id, status, progress, cost, reserved, attempts, input_tokens, output_tokens, cache_tokens, image_count, video_count, error_msg, started_at, finished_at, created_at, updated_at"
	stuckMinutes := getConfigInt("task_stuck_minutes", 30)
	cutoff := time.Now().Add(-time.Duration(stuckMinutes) * time.Minute)
	switch typeName {
	case "zero_cost_success":
		var rows []models.ModelTaskLog
		var total int64
		q := db.Model(&models.ModelTaskLog{}).Where("status = ? AND cost = 0", "succeeded")
		q.Count(&total)
		q.Select(selectFields).Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows)
		c.JSON(http.StatusOK, utils.PageResponse(200, "success", rows, total))
	case "reserved_unfinished":
		var rows []models.ModelTaskLog
		var total int64
		q := db.Model(&models.ModelTaskLog{}).Where("reserved > 0 AND status IN ?", []string{"queued", "running"})
		q.Count(&total)
		q.Select(selectFields).Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows)
		c.JSON(http.StatusOK, utils.PageResponse(200, "success", rows, total))
	case "stuck_running":
		var rows []models.ModelTaskLog
		var total int64
		q := db.Model(&models.ModelTaskLog{}).Where("status IN ? AND updated_at < ?", []string{"queued", "running"}, cutoff)
		q.Count(&total)
		q.Select(selectFields).Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows)
		c.JSON(http.StatusOK, utils.PageResponse(200, "success", rows, total))
	case "success_no_usage":
		var rows []models.ModelTaskLog
		var total int64
		q := db.Model(&models.ModelTaskLog{}).Where("status = ? AND input_tokens = 0 AND output_tokens = 0 AND cache_tokens = 0 AND image_count = 0 AND video_count = 0", "succeeded")
		q.Count(&total)
		q.Select(selectFields).Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows)
		c.JSON(http.StatusOK, utils.PageResponse(200, "success", rows, total))
	default:
		c.JSON(http.StatusOK, utils.Response(400, "未知异常类型", nil))
	}
}

func (oc *OpsController) RetryModelTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var task models.ModelTaskLog
	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "任务不存在", nil))
		return
	}
	if (task.Source != "cloud" && task.Source != "client") || (task.Function != "image" && task.Function != "video") {
		c.JSON(http.StatusOK, utils.Response(400, "仅支持重试云端/客户端图片视频任务", nil))
		return
	}
	updates := map[string]interface{}{"status": "queued", "progress": 0, "error_msg": "", "result": "", "raw_response": "", "cost": 0, "input_tokens": 0, "output_tokens": 0, "cache_tokens": 0, "image_count": 0, "video_count": 0, "started_at": nil, "finished_at": nil}
	if err := db.Model(&task).Updates(updates).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "重试失败", nil))
		return
	}
	services.EnqueueModelTask(db, task.ID)
	LogOperation(c, "model_task", task.ID, "retry", "重试模型任务 %s", task.TaskNo)
	c.JSON(http.StatusOK, utils.Response(200, "已重新入队", nil))
}

func (oc *OpsController) RefreshModelTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var task models.ModelTaskLog
	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "任务不存在", nil))
		return
	}
	if !normalizeRepairTaskFunction(&task) {
		c.JSON(http.StatusOK, utils.Response(400, "仅支持查询图片/视频任务", nil))
		return
	}
	if services.RefreshLoadedModelTaskOnce(db, &task) {
		LogOperation(c, "model_task", task.ID, "refresh_upstream", "从上游取回任务结果 %s", task.TaskNo)
		c.JSON(http.StatusOK, utils.Response(200, "上游任务已完成，已同步结果", gin.H{"synced": true}))
		return
	}
	c.JSON(http.StatusOK, utils.Response(409, "未从上游查询到完成结果，可确认后重新入队生成", gin.H{"synced": false}))
}

func normalizeRepairTaskFunction(task *models.ModelTaskLog) bool {
	if task == nil {
		return false
	}
	if task.Function == "image" || task.Function == "video" {
		return true
	}
	text := strings.ToLower(task.Function + "\n" + task.RequestBody + "\n" + task.RawResponse + "\n" + task.ErrorMsg)
	if strings.Contains(text, "images/generations") || strings.Contains(text, "/images/") || strings.Contains(text, "image_url") || strings.Contains(text, "b64_json") {
		task.Function = "image"
		return true
	}
	if strings.Contains(text, "videos/generations") || strings.Contains(text, "/videos/") || strings.Contains(text, "video_url") {
		task.Function = "video"
		return true
	}
	return false
}

func (oc *OpsController) FailRefundModelTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var task models.ModelTaskLog
	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "任务不存在", nil))
		return
	}
	if task.Status == "succeeded" {
		c.JSON(http.StatusOK, utils.Response(400, "已成功任务不能直接标记失败", nil))
		return
	}
	if err := services.NewBillingService(db).RefundReservedTaskBalance(task.ID, "管理员标记失败并退款"); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "处理失败: "+err.Error(), nil))
		return
	}
	now := time.Now()
	if err := db.Model(&task).Updates(map[string]interface{}{"status": "failed", "progress": 100, "error_msg": "管理员标记失败并退款", "reserved": 0, "finished_at": &now}).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "处理失败: "+err.Error(), nil))
		return
	}
	LogOperation(c, "model_task", task.ID, "fail_refund", "标记失败并退款模型任务 %s", task.TaskNo)
	c.JSON(http.StatusOK, utils.Response(200, "已标记失败并退款", nil))
}
