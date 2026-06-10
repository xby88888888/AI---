package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-cloud/models"
)

const modelTaskQueueKey = "ai-cloud:model-task-queue"

func StartModelTaskWorkers(db *gorm.DB) {
	workers := getServiceConfigInt(db, "model_task_workers", 3)
	if workers <= 0 {
		workers = 3
	}
	for i := 0; i < workers; i++ {
		go modelTaskWorker(db, i)
	}
}

func EnqueueModelTask(db *gorm.DB, taskID uint) {
	if taskID == 0 {
		return
	}
	if client := RedisClient(db); client != nil {
		_ = client.LPush(context.Background(), modelTaskQueueKey, fmt.Sprintf("%d", taskID)).Err()
	}
}

func modelTaskWorker(db *gorm.DB, workerID int) {
	for {
		taskID := popModelTaskID(db)
		if taskID == 0 {
			time.Sleep(2 * time.Second)
			continue
		}
		if err := RunModelTask(db, taskID); err != nil {
			log.Printf("模型任务执行失败 worker=%d task=%d err=%v", workerID, taskID, err)
		}
	}
}

func popModelTaskID(db *gorm.DB) uint {
	if client := RedisClient(db); client != nil {
		res, err := client.BRPop(context.Background(), 2*time.Second, modelTaskQueueKey).Result()
		if err == nil && len(res) == 2 {
			var id uint
			_, _ = fmt.Sscanf(res[1], "%d", &id)
			return id
		}
	}
	var task models.ModelTaskLog
	if err := db.Where("status = ?", "queued").Order("id ASC").First(&task).Error; err == nil {
		return task.ID
	}
	return 0
}

func RunModelTask(db *gorm.DB, taskID uint) error {
	var task models.ModelTaskLog
	claimed := false
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return err
		}
		if task.Status != "queued" {
			return nil
		}
		now := time.Now()
		if err := tx.Model(&task).Updates(map[string]interface{}{"status": "running", "progress": 10, "attempts": gorm.Expr("attempts + 1"), "started_at": &now}).Error; err != nil {
			return err
		}
		claimed = true
		return nil
	})
	if err != nil || !claimed {
		return err
	}

	var model models.Model
	if err := db.Preload("Channel").First(&model, task.ModelID).Error; err != nil {
		failQueuedModelTask(db, &task, "模型不存在")
		return nil
	}
	if model.Status != 1 || model.Channel == nil || model.Channel.Status != 1 {
		failQueuedModelTask(db, &task, "模型或渠道不可用")
		return nil
	}

	var req map[string]interface{}
	_ = json.Unmarshal([]byte(task.RequestBody), &req)
	result := &TestResult{Success: false, Message: "未知任务类型"}
	accepted, runErr := TryRunZZLimited(db, task.ZZID, func() error {
		channelAccepted, channelErr := TryRunChannelLimited(db, model.ChannelID, model.Channel.MaxConcurrency, func() error {
			svc := &ChannelService{}
			timeout := getTaskTimeout(task.Function, model.Channel.Timeout)
			onProgress := func(r *TestResult, progress int) { UpdateModelTaskProgress(db, &task, r, progress) }
			switch task.Function {
			case "image":
				prompt := stringValue(req["prompt"])
				n := intValue(req["n"], 1)
				size := stringValue(req["size"])
				result = svc.imageModelRequest(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, prompt, n, size, stringValue(req["aspect_ratio"]), stringValue(req["response_format"]), stringValue(req["image"]), stringSliceValue(req["images"]), timeout, onProgress)
			case "video":
				prompt := stringValue(req["prompt"])
				result = svc.videoModelRequest(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, prompt, stringValue(req["size"]), stringValue(req["aspect_ratio"]), stringValue(req["duration"]), stringValue(req["image"]), stringSliceValue(req["images"]), timeout, onProgress)
			}
			return nil
		})
		if !channelAccepted {
			return channelErr
		}
		return channelErr
	})
	if !accepted || runErr != nil {
		failQueuedModelTask(db, &task, limiterMessage(runErr))
		return nil
	}

	if LooksSuccessfulResult(result) {
		result.Success = true
		var current models.ModelTaskLog
		if err := db.First(&current, task.ID).Error; err == nil && current.Status == "succeeded" {
			return nil
		}
		category := task.Function
		cost := calculateTaskCost(&model, result, category)
		result.Cost = cost
		billing := NewBillingService(db)
		finished, err := billing.FinalizeZZBalanceAndFinishTask(task.ID, cost, category, result)
		if err != nil {
			if current.Cost > 0 || current.Reserved <= 0 {
				EnsureModelTaskSucceeded(db, task.ID, result, current.Cost)
				return nil
			}
			failSettlingModelTask(db, &task, "调用成功但扣费失败: "+err.Error())
			return nil
		}
		if finished {
			db.Model(&model).Updates(map[string]interface{}{"total_calls": gorm.Expr("total_calls + ?", 1), "total_tokens": gorm.Expr("total_tokens + ?", result.InputTokens+result.OutputTokens+result.CacheTokens), "total_cost": gorm.Expr("total_cost + ?", cost)})
		}
		return nil
	}
	if result != nil && result.RawResponse != "" && strings.Contains(strings.ToLower(result.Message), "仍在处理中") {
		UpdateModelTaskProgress(db, &task, result, 45)
		db.Model(&task).Updates(map[string]interface{}{"status": "running", "error_msg": "", "raw_response": result.RawResponse})
		return nil
	}
	_ = NewBillingService(db).RefundReservedTaskBalance(task.ID, "模型任务失败退款")
	_ = FinishModelTaskLog(db, &task, result, 0)
	return nil
}

func RefreshModelTaskOnce(db *gorm.DB, taskID uint) {
	var task models.ModelTaskLog
	if err := db.First(&task, taskID).Error; err != nil {
		return
	}
	if task.Status != "running" && task.Status != "queued" && task.Status != "failed" {
		return
	}
	_ = RefreshLoadedModelTaskOnce(db, &task)
}

func RefreshLoadedModelTaskOnce(db *gorm.DB, task *models.ModelTaskLog) bool {
	if task == nil || task.ID == 0 {
		return false
	}
	if task.Function != "image" && task.Function != "video" {
		inferTaskFunction(task)
	}
	if task.Function != "image" && task.Function != "video" {
		return false
	}
	var model models.Model
	if err := db.Preload("Channel").First(&model, task.ModelID).Error; err != nil {
		return false
	}
	if model.Channel == nil {
		return false
	}
	var req map[string]interface{}
	_ = json.Unmarshal([]byte(task.RequestBody), &req)
	var first map[string]interface{}
	if task.RawResponse != "" {
		parts := strings.Split(task.RawResponse, "\n")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "[poll]" || part == "" {
				continue
			}
			if json.Unmarshal([]byte(part), &first) == nil && first != nil && extractTaskID(first) != "" {
				break
			}
		}
	}
	if first == nil {
		first = req
	}
	if first == nil {
		return false
	}
	svc := &ChannelService{}
	timeout := getTaskRefreshTimeout(db, task.Function)
	onProgress := func(r *TestResult, progress int) { UpdateModelTaskProgress(db, task, r, progress) }
	var result *TestResult
	if task.Function == "image" {
		result = svc.pollImageTask(model.Channel.APIURL, model.Channel.APIKey, first, timeout, onProgress)
	}
	if task.Function == "video" {
		result = svc.pollVideoTask(model.Channel.APIURL, model.Channel.APIKey, first, timeout, onProgress)
	}
	if !LooksSuccessfulResult(result) {
		if taskRefreshFailed(result) {
			_ = NewBillingService(db).RefundReservedTaskBalance(task.ID, "查询上游失败退款")
			_ = FinishModelTaskLog(db, task, result, 0)
		}
		return false
	}
	result.Success = true
	var current models.ModelTaskLog
	if err := db.First(&current, task.ID).Error; err == nil && current.Status == "succeeded" {
		return true
	}
	category := task.Function
	cost := calculateTaskCost(&model, result, category)
	result.Cost = cost
	finished, err := NewBillingService(db).FinalizeZZBalanceAndFinishTask(task.ID, cost, category, result)
	if err != nil {
		if current.Cost > 0 || current.Reserved <= 0 {
			return EnsureModelTaskSucceeded(db, task.ID, result, current.Cost)
		}
		return false
	}
	if finished {
		db.Model(&model).Updates(map[string]interface{}{"total_calls": gorm.Expr("total_calls + ?", 1), "total_tokens": gorm.Expr("total_tokens + ?", result.InputTokens+result.OutputTokens+result.CacheTokens), "total_cost": gorm.Expr("total_cost + ?", cost)})
	}
	return true
}

func taskRefreshFailed(result *TestResult) bool {
	if result == nil {
		return false
	}
	msg := strings.ToLower(result.Message)
	if msg == "" {
		return false
	}
	return strings.Contains(msg, "生成失败") || strings.Contains(msg, "failed") || strings.Contains(msg, "error") || strings.Contains(msg, "cancel")
}

func inferTaskFunction(task *models.ModelTaskLog) {
	text := strings.ToLower(task.Function + "\n" + task.RequestBody + "\n" + task.RawResponse + "\n" + task.ErrorMsg)
	if strings.Contains(text, "images/generations") || strings.Contains(text, "/images/") || strings.Contains(text, "image_url") || strings.Contains(text, "b64_json") {
		task.Function = "image"
		return
	}
	if strings.Contains(text, "videos/generations") || strings.Contains(text, "/videos/") || strings.Contains(text, "video_url") {
		task.Function = "video"
	}
}

func failQueuedModelTask(db *gorm.DB, task *models.ModelTaskLog, msg string) {
	_ = NewBillingService(db).RefundReservedTaskBalance(task.ID, msg)
	_ = FailModelTaskLog(db, task, msg)
}

func failSettlingModelTask(db *gorm.DB, task *models.ModelTaskLog, msg string) {
	db.Model(task).Updates(map[string]interface{}{"status": "failed", "progress": 100, "error_msg": msg, "reserved": 0, "finished_at": time.Now()})
}

func getTaskTimeout(function string, configured int) int {
	if configured <= 0 {
		configured = 30
	}
	if function == "image" && configured < 300 {
		return 300
	}
	if function == "video" && configured < 600 {
		return 600
	}
	return configured
}

func getTaskRefreshTimeout(db *gorm.DB, function string) int {
	key := "image_task_refresh_timeout"
	def := 120
	if function == "video" {
		key = "video_task_refresh_timeout"
		def = 180
	}
	value := getServiceConfigInt(db, key, def)
	if value <= 0 {
		return def
	}
	return value
}

func stringValue(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func intValue(v interface{}, def int) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return def
	}
}

func stringSliceValue(v interface{}) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []interface{}:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s := stringValue(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		if s := stringValue(v); s != "" {
			return []string{s}
		}
	}
	return nil
}

func limiterMessage(err error) string {
	if err == nil {
		return "当前模型调用繁忙，请稍后重试"
	}
	return err.Error()
}

func calculateTaskCost(model *models.Model, result *TestResult, category string) float64 {
	cost := (float64(result.InputTokens)*model.InputPrice + float64(result.OutputTokens)*model.OutputPrice + float64(result.CacheTokens)*model.CachePrice) / 1000000
	if category == "image" {
		cost += float64(result.ImageCount) * model.ImagePrice
	}
	if category == "video" {
		videoCount := result.VideoCount
		if videoCount <= 0 {
			videoCount = 1
		}
		cost += float64(videoCount) * model.VideoPrice
	}
	return cost
}
