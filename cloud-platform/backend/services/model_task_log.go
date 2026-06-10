package services

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"ai-cloud/models"
)

type ModelTaskInput struct {
	ZZID        uint
	Source      string
	Function    string
	ModelID     uint
	ModelName   string
	ChannelID   uint
	Prompt      string
	Reserved    float64
	Status      string
	RequestBody interface{}
}

func StartModelTaskLog(db *gorm.DB, input ModelTaskInput) *models.ModelTaskLog {
	now := time.Now()
	body, _ := json.Marshal(input.RequestBody)
	log := &models.ModelTaskLog{
		TaskNo:      "mtask-" + uuid.NewString(),
		ZZID:        input.ZZID,
		Source:      input.Source,
		Function:    input.Function,
		ModelID:     input.ModelID,
		ModelName:   input.ModelName,
		ChannelID:   input.ChannelID,
		Prompt:      input.Prompt,
		RequestBody: string(body),
		Status:      "running",
		Progress:    10,
		Reserved:    input.Reserved,
		StartedAt:   &now,
	}
	if input.Status != "" {
		log.Status = input.Status
		if input.Status == "queued" {
			log.Progress = 0
			log.StartedAt = nil
		}
	}
	if err := db.Create(log).Error; err != nil {
		log.ID = 0
		log.Status = "failed"
		log.ErrorMsg = "创建云端任务失败: " + err.Error()
	}
	return log
}

func FinishModelTaskLog(db *gorm.DB, task *models.ModelTaskLog, result *TestResult, cost float64) error {
	if task == nil || task.ID == 0 {
		return nil
	}
	updates := ModelTaskFinishUpdates(result, cost)
	query := db.Model(task)
	if task.Function == "image" || task.Function == "video" {
		query = query.Where("status IN ?", []string{"running", "queued", "failed"})
	}
	return query.Updates(updates).Error
}

func EnsureModelTaskSucceeded(db *gorm.DB, taskID uint, result *TestResult, cost float64) bool {
	if taskID == 0 || result == nil || !result.Success {
		return false
	}
	updates := ModelTaskFinishUpdates(result, cost)
	res := db.Model(&models.ModelTaskLog{}).
		Where("id = ? AND status <> ?", taskID, "succeeded").
		Updates(updates)
	return res.Error == nil && res.RowsAffected > 0
}

func LooksSuccessfulResult(result *TestResult) bool {
	return result != nil && (result.Success || len(result.Images) > 0 || len(result.Videos) > 0 || result.ImageCount > 0 || result.VideoCount > 0)
}

func ModelTaskFinishUpdates(result *TestResult, cost float64) map[string]interface{} {
	now := time.Now()
	updates := map[string]interface{}{"status": "succeeded", "progress": 100, "finished_at": &now, "cost": cost, "reserved": 0}
	if result == nil {
		return updates
	}
	updates["raw_response"] = safeRawResponse(result.RawResponse)
	updates["input_tokens"] = result.InputTokens
	updates["output_tokens"] = result.OutputTokens
	updates["cache_tokens"] = result.CacheTokens
	updates["image_count"] = result.ImageCount
	updates["video_count"] = result.VideoCount
	payload := map[string]interface{}{"message": result.Message, "images": result.Images, "videos": result.Videos, "output_type": result.OutputType}
	if b, err := json.Marshal(payload); err == nil {
		updates["result"] = string(b)
	}
	if !result.Success {
		updates["status"] = "failed"
		updates["progress"] = 100
		updates["error_msg"] = result.Message
	}
	return updates
}

func UpdateModelTaskProgress(db *gorm.DB, task *models.ModelTaskLog, result *TestResult, progress int) {
	if task == nil || task.ID == 0 || result == nil {
		return
	}
	updates := map[string]interface{}{"status": "running", "progress": progress}
	if task.Function == "image" || task.Function == "video" {
		var current models.ModelTaskLog
		if err := db.Select("status").First(&current, task.ID).Error; err == nil && current.Status == "succeeded" {
			return
		}
	}
	if LooksSuccessfulResult(result) {
		updates["status"] = "succeeded"
		updates["progress"] = 100
		now := time.Now()
		updates["finished_at"] = &now
		updates["reserved"] = 0
	}
	if result.RawResponse != "" {
		updates["raw_response"] = safeRawResponse(result.RawResponse)
	}
	if result.Message != "" {
		updates["error_msg"] = result.Message
	}
	if result.InputTokens > 0 {
		updates["input_tokens"] = result.InputTokens
	}
	if result.OutputTokens > 0 {
		updates["output_tokens"] = result.OutputTokens
	}
	if result.CacheTokens > 0 {
		updates["cache_tokens"] = result.CacheTokens
	}
	if result.ImageCount > 0 {
		updates["image_count"] = result.ImageCount
	}
	if result.VideoCount > 0 {
		updates["video_count"] = result.VideoCount
	}
	if result.Success {
		payload := map[string]interface{}{"message": result.Message, "images": result.Images, "videos": result.Videos, "output_type": result.OutputType}
		if b, err := json.Marshal(payload); err == nil {
			updates["result"] = string(b)
		}
	}
	db.Model(task).Updates(updates)
}

func safeRawResponse(s string) string {
	s = strings.TrimSpace(s)
	const limit = 60000
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "\n...[truncated raw_response]"
}

func FailModelTaskLog(db *gorm.DB, task *models.ModelTaskLog, errMsg string) error {
	if task == nil || task.ID == 0 {
		return nil
	}
	now := time.Now()
	return db.Model(task).Updates(map[string]interface{}{"status": "failed", "progress": 100, "error_msg": errMsg, "finished_at": &now, "reserved": 0}).Error
}
