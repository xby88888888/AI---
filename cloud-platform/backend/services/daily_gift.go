package services

import (
	"log"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-cloud/models"
)

func StartDailyGiftJob(db *gorm.DB) {
	go func() {
		for {
			if err := ApplyDailyGift(db); err != nil {
				log.Printf("每日赠送任务失败: %v", err)
			}
			now := time.Now()
			next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 5, 0, 0, now.Location())
			time.Sleep(time.Until(next))
		}
	}()
}

func ApplyDailyGift(db *gorm.DB) error { return ApplyDailyGiftWithOperator(db, "system") }

func ApplyDailyGiftWithOperator(db *gorm.DB, operator string) error {
	now := time.Now()
	today := now.Format("2006-01-02")
	return db.Transaction(func(tx *gorm.DB) error {
		if getServiceConfigValue(tx, "daily_gift_status", "0") != "1" {
			return nil
		}

		var marker models.SysConfig
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("`key` = ?", "daily_gift_last_date").First(&marker).Error; err != nil {
			marker = models.SysConfig{Key: "daily_gift_last_date", Value: ""}
			if err := tx.Create(&marker).Error; err != nil {
				return err
			}
		}
		if marker.Value == today {
			return nil
		}

		chatTokens := getServiceConfigInt64(tx, "daily_gift_chat_tokens", 0)
		imageCount := getServiceConfigInt64(tx, "daily_gift_image_count", 0)
		videoCount := getServiceConfigInt64(tx, "daily_gift_video_count", 0)
		var userCount int64
		tx.Model(&models.ZhanZhang{}).Where("status = 1").Count(&userCount)
		logRow := models.DailyGiftLog{GiftDate: today, ChatTokens: chatTokens, ImageCount: imageCount, VideoCount: videoCount, UserCount: userCount, Status: 1, Operator: operator}
		if chatTokens <= 0 && imageCount <= 0 && videoCount <= 0 {
			logRow.Message = "未配置赠送额度"
			if err := tx.Create(&logRow).Error; err != nil {
				return err
			}
			return tx.Model(&marker).Update("value", today).Error
		}

		updates := map[string]interface{}{}
		if chatTokens > 0 {
			updates["chat_tokens"] = gorm.Expr("chat_tokens + ?", chatTokens)
		}
		if imageCount > 0 {
			updates["image_count"] = gorm.Expr("image_count + ?", imageCount)
		}
		if videoCount > 0 {
			updates["video_count"] = gorm.Expr("video_count + ?", videoCount)
		}
		if err := tx.Model(&models.ZhanZhang{}).Where("status = 1").Updates(updates).Error; err != nil {
			logRow.Status = 0
			logRow.Message = err.Error()
			tx.Create(&logRow)
			return err
		}
		var users []models.ZhanZhang
		if err := tx.Where("status = 1").Find(&users).Error; err != nil {
			logRow.Status = 0
			logRow.Message = err.Error()
			tx.Create(&logRow)
			return err
		}
		for i := range users {
			if err := CreateBalanceLog(tx, &users[i], BalanceLogInput{Action: "daily_gift", Source: "daily_gift", RefID: today, ChatTokenChange: chatTokens, ImageChange: imageCount, VideoChange: videoCount, Remark: "每日赠送额度"}); err != nil {
				logRow.Status = 0
				logRow.Message = err.Error()
				tx.Create(&logRow)
				return err
			}
		}
		logRow.Message = "发放成功"
		if err := tx.Create(&logRow).Error; err != nil {
			return err
		}
		return tx.Model(&marker).Update("value", today).Error
	})
}

func getServiceConfigInt64(tx *gorm.DB, key string, defaultValue int64) int64 {
	value := getServiceConfigValue(tx, key, "")
	if value == "" {
		return defaultValue
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return defaultValue
	}
	return n
}
