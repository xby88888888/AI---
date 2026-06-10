package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"

	"ai-cloud/models"
)

func StartLogCleanupJob(db *gorm.DB) {
	go func() {
		for {
			if err := CleanupExpiredLogs(db); err != nil {
				log.Printf("日志自动清理失败: %v", err)
			}
			interval := getServiceConfigInt64(db, "log_cleanup_interval_hours", 24)
			if interval <= 0 {
				interval = 24
			}
			time.Sleep(time.Duration(interval) * time.Hour)
		}
	}()
}

func CleanupExpiredLogs(db *gorm.DB) error {
	days := getServiceConfigInt64(db, "log_retention_days", 90)
	if days <= 0 {
		return nil
	}
	batchSize := int(getServiceConfigInt64(db, "log_cleanup_batch_size", 1000))
	if batchSize <= 0 || batchSize > 10000 {
		batchSize = 1000
	}
	deadline := time.Now().AddDate(0, 0, -int(days))
	if getServiceConfigValue(db, "log_archive_enabled", "0") == "1" {
		if err := ArchiveExpiredLogs(db, deadline); err != nil {
			return err
		}
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := deleteExpiredInBatches[models.TokenLog](tx, deadline, batchSize); err != nil {
			return err
		}
		if err := deleteExpiredInBatches[models.APIRequestLog](tx, deadline, batchSize); err != nil {
			return err
		}
		if err := deleteExpiredInBatches[models.OperationLog](tx, deadline, batchSize); err != nil {
			return err
		}
		if err := deleteExpiredInBatches[models.ImageGenerationTask](tx, deadline, batchSize); err != nil {
			return err
		}
		if err := deleteExpiredInBatches[models.ModelTaskLog](tx, deadline, batchSize); err != nil {
			return err
		}
		return nil
	})
}

func deleteExpiredInBatches[T any](tx *gorm.DB, deadline time.Time, batchSize int) error {
	for {
		var ids []uint
		if err := tx.Model(new(T)).Where("created_at < ?", deadline).Limit(batchSize).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		if err := tx.Where("id IN ?", ids).Delete(new(T)).Error; err != nil {
			return err
		}
		if len(ids) < batchSize {
			return nil
		}
	}
}

func ArchiveExpiredLogs(db *gorm.DB, deadline time.Time) error {
	dir := getServiceConfigValue(db, "log_archive_dir", "data/archives")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	stamp := time.Now().Format("20060102_150405")
	path := filepath.Join(dir, fmt.Sprintf("logs_%s_before_%s.txt", stamp, deadline.Format("20060102")))
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _ = fmt.Fprintf(file, "archive_before=%s\n", deadline.Format(time.RFC3339))
	counts := map[string]int64{}
	var n int64
	db.Model(&models.TokenLog{}).Where("created_at < ?", deadline).Count(&n)
	counts["token_logs"] = n
	db.Model(&models.APIRequestLog{}).Where("created_at < ?", deadline).Count(&n)
	counts["api_request_logs"] = n
	db.Model(&models.OperationLog{}).Where("created_at < ?", deadline).Count(&n)
	counts["operation_logs"] = n
	db.Model(&models.ImageGenerationTask{}).Where("created_at < ?", deadline).Count(&n)
	counts["image_generation_tasks"] = n
	db.Model(&models.ModelTaskLog{}).Where("created_at < ?", deadline).Count(&n)
	counts["model_task_logs"] = n
	for name, count := range counts {
		_, _ = fmt.Fprintf(file, "%s=%d\n", name, count)
	}
	return nil
}
