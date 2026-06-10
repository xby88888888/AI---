package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-cloud/models"
)

type BillingService struct {
	db *gorm.DB
}

type BalanceLogInput struct {
	Action          string
	Source          string
	RefID           string
	ModelSource     string
	HasSnapshot     bool
	BalanceBefore   float64
	BalanceAfter    float64
	ChatTokenBefore int64
	ChatTokenAfter  int64
	ImageBefore     int64
	ImageAfter      int64
	VideoBefore     int64
	VideoAfter      int64
	BalanceChange   float64
	ChatTokenChange int64
	ImageChange     int64
	VideoChange     int64
	Remark          string
}

func NewBillingService(db *gorm.DB) *BillingService {
	return &BillingService{db: db}
}

func CreateBalanceLog(tx *gorm.DB, zz *models.ZhanZhang, input BalanceLogInput) error {
	if zz == nil || zz.ID == 0 {
		return nil
	}
	log := models.BalanceLog{
		ZZID:            zz.ID,
		ZZUsername:      zz.Username,
		Action:          input.Action,
		Source:          input.Source,
		RefID:           input.RefID,
		ModelSource:     input.ModelSource,
		BalanceBefore:   zz.Balance,
		BalanceChange:   input.BalanceChange,
		BalanceAfter:    zz.Balance + input.BalanceChange,
		ChatTokenBefore: zz.ChatTokens,
		ChatTokenChange: input.ChatTokenChange,
		ChatTokenAfter:  zz.ChatTokens + input.ChatTokenChange,
		ImageBefore:     zz.ImageCount,
		ImageChange:     input.ImageChange,
		ImageAfter:      zz.ImageCount + input.ImageChange,
		VideoBefore:     zz.VideoCount,
		VideoChange:     input.VideoChange,
		VideoAfter:      zz.VideoCount + input.VideoChange,
		Remark:          input.Remark,
	}
	if input.HasSnapshot {
		log.BalanceBefore = input.BalanceBefore
		log.BalanceAfter = input.BalanceAfter
		log.ChatTokenBefore = input.ChatTokenBefore
		log.ChatTokenAfter = input.ChatTokenAfter
		log.ImageBefore = input.ImageBefore
		log.ImageAfter = input.ImageAfter
		log.VideoBefore = input.VideoBefore
		log.VideoAfter = input.VideoAfter
	} else {
		if input.BalanceChange == 0 {
			log.BalanceAfter = zz.Balance
		}
		if input.ChatTokenChange == 0 {
			log.ChatTokenAfter = zz.ChatTokens
		}
		if input.ImageChange == 0 {
			log.ImageAfter = zz.ImageCount
		}
		if input.VideoChange == 0 {
			log.VideoAfter = zz.VideoCount
		}
	}
	return tx.Create(&log).Error
}

func (s *BillingService) ConfirmOrder(orderID string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var order models.RechargeRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			return err
		}
		return s.confirmLoadedOrder(tx, &order)
	})
}

func (s *BillingService) ConfirmOrderByNo(orderNo string) error {
	if orderNo == "" {
		return errors.New("订单号为空")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var order models.RechargeRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", orderNo).First(&order).Error; err != nil {
			return err
		}
		return s.confirmLoadedOrder(tx, &order)
	})
}

func (s *BillingService) PayWithBalance(zzID uint, record models.RechargeRecord) error {
	if err := validateRechargeRecord(record); err != nil {
		return err
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, zzID).Error; err != nil {
			return err
		}
		if record.PackageID > 0 {
			if err := s.reservePackagePurchase(tx, zzID, record.PackageID); err != nil {
				return err
			}
		}
		if zz.Balance < record.Amount {
			return errors.New("余额不足")
		}
		if record.Type == "balance" {
			return errors.New("余额支付不能用于充值余额")
		}

		now := time.Now()
		record.ZZID = zzID
		record.PayMethod = "balance"
		record.PayStatus = 1
		record.PayTime = &now
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		if err := tx.Model(&zz).Update("balance", gorm.Expr("balance - ?", record.Amount)).Error; err != nil {
			return err
		}
		if err := CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "balance_pay", Source: "order", RefID: record.OrderNo, BalanceChange: -record.Amount, Remark: "余额支付订单"}); err != nil {
			return err
		}
		return s.applyOrderBenefit(tx, &zz, &record, now)
	})
}

func (s *BillingService) reservePackagePurchase(tx *gorm.DB, zzID uint, packageID uint) error {
	var pkg models.RechargePackage
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = 1", packageID).First(&pkg).Error; err != nil {
		return errors.New("套餐不存在或已下架")
	}
	if pkg.Stock > 0 && pkg.SoldCount >= pkg.Stock {
		return errors.New("套餐已售罄")
	}
	if pkg.BuyLimit > 0 {
		var bought int64
		tx.Model(&models.RechargeRecord{}).Where("zz_id = ? AND package_id = ? AND pay_status IN ?", zzID, packageID, []int{0, 1}).Count(&bought)
		if bought >= int64(pkg.BuyLimit) {
			return fmt.Errorf("该套餐每个站长最多购买%d次", pkg.BuyLimit)
		}
	}
	return tx.Model(&pkg).Update("sold_count", gorm.Expr("sold_count + 1")).Error
}

func (s *BillingService) ReportUsage(pid, apiKey string, modelID uint, modelName string, inputTokens, outputTokens, cacheTokens, imageCount, videoCount int64, cost float64, requestMode, outputType string) error {
	if pid == "" || apiKey == "" {
		return errors.New("PID或API Key为空")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(&models.ZhanZhang{PID: pid, ApiKey: apiKey, Status: 1}).First(&zz).Error; err != nil {
			return err
		}

		category := normalizeUsageCategory(requestMode)
		if normalizedOutput := normalizeUsageCategory(outputType); normalizedOutput != "" {
			category = normalizedOutput
		}
		if videoCount > 0 {
			category = "video"
		} else if imageCount > 0 {
			category = "image"
		}
		category = normalizeUsageCategory(category)
		if category == "" {
			category = "chat"
		}

		usedTokens := inputTokens + outputTokens + cacheTokens
		beforeBalance := zz.Balance
		beforeTokens := zz.ChatTokens
		beforeImages := zz.ImageCount
		beforeVideos := zz.VideoCount
		balanceLog := BalanceLogInput{Action: "quota_deduct", Source: "deploy_report", RefID: modelName, ModelSource: "custom", ChatTokenChange: -usedTokens, Remark: "客户端自定义模型用量上报扣额度"}
		if category == "image" {
			if imageCount <= 0 {
				imageCount = 1
			}
			if zz.ImageCount < imageCount {
				return errors.New("图片生成次数不足")
			}
			if err := tx.Model(&zz).Update("image_count", gorm.Expr("image_count - ?", imageCount)).Error; err != nil {
				return err
			}
			balanceLog.ChatTokenChange = 0
			balanceLog.ImageChange = -imageCount
		} else if category == "video" {
			if videoCount <= 0 {
				videoCount = 1
			}
			if zz.VideoCount < videoCount {
				return errors.New("视频生成次数不足")
			}
			if err := tx.Model(&zz).Update("video_count", gorm.Expr("video_count - ?", videoCount)).Error; err != nil {
				return err
			}
			balanceLog.ChatTokenChange = 0
			balanceLog.VideoChange = -videoCount
		} else if usedTokens > 0 {
			if zz.ChatTokens < usedTokens {
				return errors.New("聊天Token额度不足")
			}
			if err := tx.Model(&zz).Update("chat_tokens", gorm.Expr("chat_tokens - ?", usedTokens)).Error; err != nil {
				return err
			}
		}

		log := models.TokenLog{
			ZZID:         zz.ID,
			ZZUsername:   zz.Username,
			ModelSource:  "custom",
			Category:     category,
			ModelID:      modelID,
			ModelName:    modelName,
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
			CacheTokens:  cacheTokens,
			ImageCount:   imageCount,
			VideoCount:   videoCount,
			Cost:         cost,
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		balanceLog.HasSnapshot = true
		balanceLog.BalanceBefore = beforeBalance
		balanceLog.BalanceAfter = beforeBalance
		balanceLog.ChatTokenBefore = beforeTokens
		balanceLog.ChatTokenAfter = beforeTokens + balanceLog.ChatTokenChange
		balanceLog.ImageBefore = beforeImages
		balanceLog.ImageAfter = beforeImages + balanceLog.ImageChange
		balanceLog.VideoBefore = beforeVideos
		balanceLog.VideoAfter = beforeVideos + balanceLog.VideoChange
		if err := CreateBalanceLog(tx, &zz, balanceLog); err != nil {
			return err
		}

		if modelID > 0 {
			return tx.Exec("UPDATE models SET total_calls = total_calls + 1, total_tokens = total_tokens + ?, total_cost = total_cost + ? WHERE id = ?", usedTokens, cost, modelID).Error
		}
		return nil
	})
}

func normalizeUsageCategory(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "image", "images", "image_generation", "image-generation", "picture":
		return "image"
	case "video", "videos", "video_generation", "video-generation":
		return "video"
	case "chat", "text", "completion", "completions", "chat_completion", "chat-completion":
		return "chat"
	default:
		return ""
	}
}

func (s *BillingService) ChargeZZUsage(zzID uint, category, modelName string, modelID uint, inputTokens, outputTokens, cacheTokens, imageCount int64, cost float64) error {
	return s.ChargeZZCustomUsage(zzID, category, modelName, modelID, inputTokens, outputTokens, cacheTokens, imageCount, cost)
}

func (s *BillingService) ChargeZZCustomUsage(zzID uint, category, modelName string, modelID uint, inputTokens, outputTokens, cacheTokens, imageCount int64, cost float64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, zzID).Error; err != nil {
			return err
		}
		beforeBalance := zz.Balance
		beforeTokens := zz.ChatTokens
		beforeImages := zz.ImageCount
		beforeVideos := zz.VideoCount

		usedTokens := inputTokens + outputTokens + cacheTokens
		videoCount := int64(0)
		if category == "video" {
			videoCount = 1
		}
		if category == "image" && imageCount <= 0 {
			imageCount = 1
		}
		if usedTokens <= 0 && imageCount <= 0 && videoCount <= 0 {
			return errors.New("上游未返回可计费用量")
		}
		balanceLog := BalanceLogInput{Action: "quota_deduct", Source: "usage", RefID: modelName, ModelSource: "custom", ChatTokenChange: -usedTokens, Remark: "自定义模型用量扣额度"}
		if usedTokens > 0 {
			if zz.ChatTokens < usedTokens {
				return errors.New("聊天Token额度不足")
			}
			if err := tx.Model(&zz).Update("chat_tokens", gorm.Expr("chat_tokens - ?", usedTokens)).Error; err != nil {
				return err
			}
		}
		if imageCount > 0 {
			if zz.ImageCount < imageCount {
				return errors.New("图片生成次数不足")
			}
			if err := tx.Model(&zz).Update("image_count", gorm.Expr("image_count - ?", imageCount)).Error; err != nil {
				return err
			}
			balanceLog.ImageChange = -imageCount
		}
		if videoCount > 0 {
			if zz.VideoCount < videoCount {
				return errors.New("视频生成次数不足")
			}
			if err := tx.Model(&zz).Update("video_count", gorm.Expr("video_count - ?", videoCount)).Error; err != nil {
				return err
			}
			balanceLog.VideoChange = -videoCount
		}

		log := models.TokenLog{
			ZZID:         zz.ID,
			ZZUsername:   zz.Username,
			ModelSource:  "custom",
			Category:     category,
			ModelID:      modelID,
			ModelName:    modelName,
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
			CacheTokens:  cacheTokens,
			ImageCount:   imageCount,
			VideoCount:   videoCount,
			Cost:         cost,
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		balanceLog.HasSnapshot = true
		balanceLog.BalanceBefore = beforeBalance
		balanceLog.BalanceAfter = beforeBalance
		balanceLog.ChatTokenBefore = beforeTokens
		balanceLog.ChatTokenAfter = beforeTokens + balanceLog.ChatTokenChange
		balanceLog.ImageBefore = beforeImages
		balanceLog.ImageAfter = beforeImages + balanceLog.ImageChange
		balanceLog.VideoBefore = beforeVideos
		balanceLog.VideoAfter = beforeVideos + balanceLog.VideoChange
		return CreateBalanceLog(tx, &zz, balanceLog)
	})
}

func (s *BillingService) ChargeZZBalance(zzID uint, amount float64, category, modelName string, modelID uint, inputTokens, outputTokens, cacheTokens int64) error {
	if amount < 0 {
		return errors.New("扣费金额异常")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, zzID).Error; err != nil {
			return err
		}
		beforeBalance := zz.Balance
		if zz.Balance < amount {
			return errors.New("余额不足")
		}
		if err := tx.Model(&zz).Update("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
			return err
		}
		log := models.TokenLog{
			ZZID:         zz.ID,
			ZZUsername:   zz.Username,
			ModelSource:  "official",
			Category:     category,
			ModelID:      modelID,
			ModelName:    modelName,
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
			CacheTokens:  cacheTokens,
			Cost:         amount,
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "balance_deduct", Source: "model", RefID: modelName, ModelSource: "official", HasSnapshot: true, BalanceBefore: beforeBalance, BalanceChange: -amount, BalanceAfter: beforeBalance - amount, ChatTokenBefore: zz.ChatTokens, ChatTokenAfter: zz.ChatTokens, ImageBefore: zz.ImageCount, ImageAfter: zz.ImageCount, VideoBefore: zz.VideoCount, VideoAfter: zz.VideoCount, Remark: "官方模型余额扣费"})
	})
}

func (s *BillingService) ReserveZZBalance(zzID uint, amount float64) error {
	if amount < 0 {
		return errors.New("预扣金额异常")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, zzID).Error; err != nil {
			return err
		}
		if zz.Balance < amount {
			return errors.New("余额不足")
		}
		if amount <= 0 {
			return nil
		}
		return tx.Model(&zz).Update("balance", gorm.Expr("balance - ?", amount)).Error
	})
}

func (s *BillingService) FinalizeZZBalance(zzID uint, reserved, finalAmount float64, category, modelName string, modelID uint, inputTokens, outputTokens, cacheTokens int64) error {
	if reserved < 0 || finalAmount < 0 {
		return errors.New("扣费金额异常")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, zzID).Error; err != nil {
			return err
		}
		beforeBalance := zz.Balance
		delta := finalAmount - reserved
		if delta > 0 {
			if zz.Balance < delta {
				return errors.New("余额不足")
			}
			if err := tx.Model(&zz).Update("balance", gorm.Expr("balance - ?", delta)).Error; err != nil {
				return err
			}
		} else if delta < 0 {
			if err := tx.Model(&zz).Update("balance", gorm.Expr("balance + ?", -delta)).Error; err != nil {
				return err
			}
		}
		log := models.TokenLog{ZZID: zz.ID, ZZUsername: zz.Username, ModelSource: "official", Category: category, ModelID: modelID, ModelName: modelName, InputTokens: inputTokens, OutputTokens: outputTokens, CacheTokens: cacheTokens, Cost: finalAmount}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		if finalAmount > 0 {
			if err := CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "model_charge", Source: "model", RefID: modelName, ModelSource: "official", HasSnapshot: true, BalanceBefore: beforeBalance + reserved, BalanceChange: -finalAmount, BalanceAfter: beforeBalance + reserved - finalAmount, ChatTokenBefore: zz.ChatTokens, ChatTokenAfter: zz.ChatTokens, ImageBefore: zz.ImageCount, ImageAfter: zz.ImageCount, VideoBefore: zz.VideoCount, VideoAfter: zz.VideoCount, Remark: "官方模型余额扣费"}); err != nil {
				return err
			}
		}
		if delta < 0 {
			return CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "refund", Source: "model", RefID: modelName, ModelSource: "official", BalanceChange: -delta, Remark: "官方模型预扣差额退款"})
		}
		return nil
	})
}

func (s *BillingService) FinalizeZZBalanceAndFinishChatTask(taskID uint, reserved, finalAmount float64, category string, result *TestResult) error {
	if taskID == 0 || reserved < 0 || finalAmount < 0 {
		return errors.New("扣费参数异常")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var task models.ModelTaskLog
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return err
		}
		if task.Status == "succeeded" {
			return nil
		}
		if task.Reserved > 0 {
			reserved = task.Reserved
		}
		if reserved <= 0 && task.Cost <= 0 {
			return errors.New("任务预扣已退款或不存在，不能完成扣费结算")
		}
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, task.ZZID).Error; err != nil {
			return err
		}
		beforeBalance := zz.Balance
		delta := finalAmount - reserved
		if delta > 0 {
			if zz.Balance < delta {
				return errors.New("余额不足")
			}
			if err := tx.Model(&zz).Update("balance", gorm.Expr("balance - ?", delta)).Error; err != nil {
				return err
			}
		} else if delta < 0 {
			if err := tx.Model(&zz).Update("balance", gorm.Expr("balance + ?", -delta)).Error; err != nil {
				return err
			}
		}
		inputTokens, outputTokens, cacheTokens := int64(0), int64(0), int64(0)
		if result != nil {
			inputTokens, outputTokens, cacheTokens = result.InputTokens, result.OutputTokens, result.CacheTokens
		}
		if category == "" {
			category = task.Function
		}
		log := models.TokenLog{ZZID: zz.ID, ZZUsername: zz.Username, ModelSource: "official", Category: category, ModelID: task.ModelID, ModelName: task.ModelName, InputTokens: inputTokens, OutputTokens: outputTokens, CacheTokens: cacheTokens, Cost: finalAmount}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		if finalAmount > 0 {
			if err := CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "model_charge", Source: "model", RefID: task.ModelName, ModelSource: "official", HasSnapshot: true, BalanceBefore: beforeBalance + reserved, BalanceChange: -finalAmount, BalanceAfter: beforeBalance + reserved - finalAmount, ChatTokenBefore: zz.ChatTokens, ChatTokenAfter: zz.ChatTokens, ImageBefore: zz.ImageCount, ImageAfter: zz.ImageCount, VideoBefore: zz.VideoCount, VideoAfter: zz.VideoCount, Remark: "官方模型余额扣费"}); err != nil {
				return err
			}
		}
		if delta < 0 {
			if err := CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "refund", Source: "model", RefID: task.ModelName, ModelSource: "official", BalanceChange: -delta, Remark: "官方模型预扣差额退款"}); err != nil {
				return err
			}
		}
		return tx.Model(&task).Updates(ModelTaskFinishUpdates(result, finalAmount)).Error
	})
}

func (s *BillingService) ChargeZZCustomUsageAndFinishTask(taskID uint, category string, result *TestResult) error {
	if taskID == 0 || result == nil {
		return errors.New("任务或结果为空")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var task models.ModelTaskLog
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return err
		}
		if task.Status == "succeeded" {
			return nil
		}
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, task.ZZID).Error; err != nil {
			return err
		}
		beforeBalance, beforeTokens, beforeImages, beforeVideos := zz.Balance, zz.ChatTokens, zz.ImageCount, zz.VideoCount
		inputTokens, outputTokens, cacheTokens := result.InputTokens, result.OutputTokens, result.CacheTokens
		usedTokens := inputTokens + outputTokens + cacheTokens
		imageCount, videoCount := result.ImageCount, int64(0)
		if category == "video" {
			videoCount = 1
		}
		if category == "image" && imageCount <= 0 {
			imageCount = 1
		}
		if usedTokens <= 0 && imageCount <= 0 && videoCount <= 0 {
			return errors.New("上游未返回可计费用量")
		}
		balanceLog := BalanceLogInput{Action: "quota_deduct", Source: "usage", RefID: task.ModelName, ModelSource: "custom", ChatTokenChange: -usedTokens, Remark: "自定义模型用量扣额度"}
		if usedTokens > 0 {
			if zz.ChatTokens < usedTokens {
				return errors.New("聊天Token额度不足")
			}
			if err := tx.Model(&zz).Update("chat_tokens", gorm.Expr("chat_tokens - ?", usedTokens)).Error; err != nil {
				return err
			}
		}
		if imageCount > 0 {
			if zz.ImageCount < imageCount {
				return errors.New("图片生成次数不足")
			}
			if err := tx.Model(&zz).Update("image_count", gorm.Expr("image_count - ?", imageCount)).Error; err != nil {
				return err
			}
			balanceLog.ImageChange = -imageCount
		}
		if videoCount > 0 {
			if zz.VideoCount < videoCount {
				return errors.New("视频生成次数不足")
			}
			if err := tx.Model(&zz).Update("video_count", gorm.Expr("video_count - ?", videoCount)).Error; err != nil {
				return err
			}
			balanceLog.VideoChange = -videoCount
		}
		log := models.TokenLog{ZZID: zz.ID, ZZUsername: zz.Username, ModelSource: "custom", Category: category, ModelID: task.ModelID, ModelName: task.ModelName, InputTokens: inputTokens, OutputTokens: outputTokens, CacheTokens: cacheTokens, ImageCount: imageCount, VideoCount: videoCount, Cost: result.Cost}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		balanceLog.HasSnapshot = true
		balanceLog.BalanceBefore, balanceLog.BalanceAfter = beforeBalance, beforeBalance
		balanceLog.ChatTokenBefore, balanceLog.ChatTokenAfter = beforeTokens, beforeTokens+balanceLog.ChatTokenChange
		balanceLog.ImageBefore, balanceLog.ImageAfter = beforeImages, beforeImages+balanceLog.ImageChange
		balanceLog.VideoBefore, balanceLog.VideoAfter = beforeVideos, beforeVideos+balanceLog.VideoChange
		if err := CreateBalanceLog(tx, &zz, balanceLog); err != nil {
			return err
		}
		return tx.Model(&task).Updates(ModelTaskFinishUpdates(result, result.Cost)).Error
	})
}

func (s *BillingService) FinalizeZZBalanceAndFinishTask(taskID uint, finalAmount float64, category string, result *TestResult) (bool, error) {
	if taskID == 0 || finalAmount < 0 {
		return false, errors.New("扣费参数异常")
	}
	finished := false
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var task models.ModelTaskLog
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return err
		}
		if task.Status == "succeeded" {
			return nil
		}
		if task.Reserved <= 0 {
			if task.Cost <= 0 {
				return errors.New("任务预扣已退款或不存在，不能完成扣费结算")
			}
			updates := ModelTaskFinishUpdates(result, finalAmount)
			if task.Cost > 0 {
				updates["cost"] = task.Cost
			}
			if err := tx.Model(&task).Updates(updates).Error; err != nil {
				return err
			}
			finished = true
			return nil
		}

		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, task.ZZID).Error; err != nil {
			return err
		}

		reserved := task.Reserved
		delta := finalAmount - reserved
		beforeBalance := zz.Balance
		if delta > 0 {
			if zz.Balance < delta {
				return errors.New("余额不足")
			}
			if err := tx.Model(&zz).Update("balance", gorm.Expr("balance - ?", delta)).Error; err != nil {
				return err
			}
		} else if delta < 0 {
			if err := tx.Model(&zz).Update("balance", gorm.Expr("balance + ?", -delta)).Error; err != nil {
				return err
			}
		}

		inputTokens, outputTokens, cacheTokens := int64(0), int64(0), int64(0)
		if result != nil {
			inputTokens = result.InputTokens
			outputTokens = result.OutputTokens
			cacheTokens = result.CacheTokens
		}
		if category == "" {
			category = task.Function
		}
		log := models.TokenLog{ZZID: zz.ID, ZZUsername: zz.Username, ModelSource: "official", Category: category, ModelID: task.ModelID, ModelName: task.ModelName, InputTokens: inputTokens, OutputTokens: outputTokens, CacheTokens: cacheTokens, Cost: finalAmount}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		if finalAmount > 0 {
			if err := CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "model_charge", Source: "model", RefID: task.ModelName, ModelSource: "official", HasSnapshot: true, BalanceBefore: beforeBalance + reserved, BalanceChange: -finalAmount, BalanceAfter: beforeBalance + reserved - finalAmount, ChatTokenBefore: zz.ChatTokens, ChatTokenAfter: zz.ChatTokens, ImageBefore: zz.ImageCount, ImageAfter: zz.ImageCount, VideoBefore: zz.VideoCount, VideoAfter: zz.VideoCount, Remark: "官方模型余额扣费"}); err != nil {
				return err
			}
		}
		if delta < 0 {
			if err := CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "refund", Source: "model", RefID: task.ModelName, ModelSource: "official", BalanceChange: -delta, Remark: "官方模型预扣差额退款"}); err != nil {
				return err
			}
		}

		updates := ModelTaskFinishUpdates(result, finalAmount)
		if err := tx.Model(&task).Updates(updates).Error; err != nil {
			return err
		}
		finished = true
		return nil
	})
	return finished, err
}

func (s *BillingService) RefundZZBalance(zzID uint, amount float64) error {
	return s.RefundZZBalanceForModel(zzID, amount, "", 0, "refund")
}

func (s *BillingService) RefundZZBalanceForModel(zzID uint, amount float64, modelName string, modelID uint, category string) error {
	if amount <= 0 {
		return nil
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, zzID).Error; err != nil {
			return err
		}
		if err := tx.Model(&zz).Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "refund", Source: "model", RefID: modelName, ModelSource: "official", BalanceChange: amount, Remark: "官方模型预扣失败退款"})
	})
}

func (s *BillingService) RefundReservedTaskBalance(taskID uint, reason string) error {
	if taskID == 0 {
		return nil
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var task models.ModelTaskLog
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return err
		}
		if task.Reserved <= 0 {
			return nil
		}
		var zz models.ZhanZhang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, task.ZZID).Error; err != nil {
			return err
		}
		amount := task.Reserved
		if err := tx.Model(&zz).Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
			return err
		}
		if err := tx.Model(&task).Update("reserved", 0).Error; err != nil {
			return err
		}
		remark := reason
		if remark == "" {
			remark = "官方模型预扣失败退款"
		}
		return CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "refund", Source: "model", RefID: task.ModelName, ModelSource: "official", BalanceChange: amount, Remark: remark})
	})
}

func (s *BillingService) confirmLoadedOrder(tx *gorm.DB, order *models.RechargeRecord) error {
	if order.PayStatus == 1 {
		return nil
	}
	if order.PayStatus == 2 {
		return errors.New("订单已取消")
	}

	var zz models.ZhanZhang
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zz, order.ZZID).Error; err != nil {
		return err
	}

	now := time.Now()
	if err := tx.Model(order).Updates(map[string]interface{}{"pay_status": 1, "pay_time": &now}).Error; err != nil {
		return err
	}
	if order.PayMethod != "balance" && order.Amount > 0 {
		if err := CreateBalanceLog(tx, &zz, BalanceLogInput{Action: "recharge_paid", Source: "order", RefID: order.OrderNo, BalanceChange: 0, Remark: fmt.Sprintf("订单支付成功，金额 %.2f 元", order.Amount)}); err != nil {
			return err
		}
	}
	return s.applyOrderBenefit(tx, &zz, order, now)
}

func (s *BillingService) applyOrderBenefit(tx *gorm.DB, zz *models.ZhanZhang, order *models.RechargeRecord, now time.Time) error {
	switch order.Type {
	case "auth_upgrade":
		newExp := now.AddDate(1, 0, 0)
		if zz.AuthExpireTime != nil && zz.AuthExpireTime.After(now) {
			newExp = zz.AuthExpireTime.AddDate(1, 0, 0)
		}
		if err := tx.Model(zz).Updates(map[string]interface{}{"auth_version": "pro", "auth_expire_time": newExp}).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, zz, BalanceLogInput{Action: "auth_upgrade", Source: "order", RefID: order.OrderNo, Remark: "升级付费授权版1年"})
	case "monthly":
		newExp := now.AddDate(0, order.Months, 0)
		if zz.MonthlyFeeExp != nil && zz.MonthlyFeeExp.After(now) {
			newExp = zz.MonthlyFeeExp.AddDate(0, order.Months, 0)
		}
		if err := tx.Model(zz).Updates(map[string]interface{}{"monthly_fee_paid": 1, "monthly_fee_exp": newExp}).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, zz, BalanceLogInput{Action: "monthly_open", Source: "order", RefID: order.OrderNo, Remark: fmt.Sprintf("开通自定义模型月租%d个月", order.Months)})
	case "chat":
		if err := tx.Model(zz).Update("chat_tokens", gorm.Expr("chat_tokens + ?", order.ChatTokens)).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, zz, BalanceLogInput{Action: "quota_add", Source: "order", RefID: order.OrderNo, ChatTokenChange: order.ChatTokens, Remark: "充值Token到账"})
	case "image":
		if err := tx.Model(zz).Update("image_count", gorm.Expr("image_count + ?", order.ImageCount)).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, zz, BalanceLogInput{Action: "quota_add", Source: "order", RefID: order.OrderNo, ImageChange: order.ImageCount, Remark: "充值图片额度到账"})
	case "video":
		if err := tx.Model(zz).Update("video_count", gorm.Expr("video_count + ?", order.VideoCount)).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, zz, BalanceLogInput{Action: "quota_add", Source: "order", RefID: order.OrderNo, VideoChange: order.VideoCount, Remark: "充值视频额度到账"})
	case "balance":
		if err := tx.Model(zz).Update("balance", gorm.Expr("balance + ?", order.Balance)).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, zz, BalanceLogInput{Action: "balance_add", Source: "order", RefID: order.OrderNo, BalanceChange: order.Balance, Remark: "充值余额到账"})
	case "package":
		updates := map[string]interface{}{}
		if order.Balance > 0 {
			updates["balance"] = gorm.Expr("balance + ?", order.Balance)
		}
		if order.ChatTokens > 0 {
			updates["chat_tokens"] = gorm.Expr("chat_tokens + ?", order.ChatTokens)
		}
		if order.ImageCount > 0 {
			updates["image_count"] = gorm.Expr("image_count + ?", order.ImageCount)
		}
		if order.VideoCount > 0 {
			updates["video_count"] = gorm.Expr("video_count + ?", order.VideoCount)
		}
		if order.Months > 0 {
			newExp := now.AddDate(0, order.Months, 0)
			if zz.MonthlyFeeExp != nil && zz.MonthlyFeeExp.After(now) {
				newExp = zz.MonthlyFeeExp.AddDate(0, order.Months, 0)
			}
			updates["monthly_fee_paid"] = 1
			updates["monthly_fee_exp"] = newExp
		}
		if err := tx.Model(zz).Updates(updates).Error; err != nil {
			return err
		}
		return CreateBalanceLog(tx, zz, BalanceLogInput{Action: "package_add", Source: "order", RefID: order.OrderNo, BalanceChange: order.Balance, ChatTokenChange: order.ChatTokens, ImageChange: order.ImageCount, VideoChange: order.VideoCount, Remark: "套餐权益到账"})
	}
	return nil
}

func validateRechargeRecord(record models.RechargeRecord) error {
	if record.Amount <= 0 {
		return errors.New("支付金额必须大于0")
	}
	switch record.Type {
	case "balance":
		if record.Balance <= 0 {
			return errors.New("到账余额必须大于0")
		}
	case "package":
		if record.Balance <= 0 && record.ChatTokens <= 0 && record.ImageCount <= 0 && record.VideoCount <= 0 && record.Months <= 0 {
			return errors.New("套餐权益不能为空")
		}
	case "auth_upgrade":
		// no extra quota fields required
	case "monthly":
		if record.Months <= 0 {
			return errors.New("续费月数必须大于0")
		}
	case "chat":
		if record.ChatTokens <= 0 {
			return errors.New("Token数量必须大于0")
		}
	case "image":
		if record.ImageCount <= 0 {
			return errors.New("图片次数必须大于0")
		}
	case "video":
		if record.VideoCount <= 0 {
			return errors.New("视频条数必须大于0")
		}
	default:
		return fmt.Errorf("未知充值类型: %s", record.Type)
	}
	return nil
}
