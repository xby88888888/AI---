package services

import (
	"log"
	"time"

	"gorm.io/gorm"

	"ai-cloud/models"
)

func StartOrderMaintenanceJob(db *gorm.DB) {
	go func() {
		for {
			if err := CancelExpiredUnpaidOrders(db); err != nil {
				log.Printf("未支付订单超时取消失败: %v", err)
			}
			time.Sleep(5 * time.Minute)
		}
	}()
}

func CancelExpiredUnpaidOrders(db *gorm.DB) error {
	minutes := getServiceConfigInt64(db, "unpaid_order_timeout_minutes", 30)
	if minutes <= 0 {
		return nil
	}
	deadline := time.Now().Add(-time.Duration(minutes) * time.Minute)
	return db.Transaction(func(tx *gorm.DB) error {
		var orders []models.RechargeRecord
		if err := tx.Where("pay_status = 0 AND created_at < ?", deadline).Find(&orders).Error; err != nil {
			return err
		}
		for _, order := range orders {
			if err := tx.Model(&order).Update("pay_status", 2).Error; err != nil {
				return err
			}
			if order.PackageID > 0 {
				if err := tx.Model(&models.RechargePackage{}).Where("id = ? AND sold_count > 0", order.PackageID).Update("sold_count", gorm.Expr("sold_count - 1")).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
