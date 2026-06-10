package controllers

import (
	"net/http"
	"runtime"
	"time"

	"ai-cloud/models"
	"ai-cloud/utils"
	"github.com/gin-gonic/gin"
)

func MonitorStatus(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var runningTasks, failedLastHour, pendingOrders int64
	db.Model(&models.ModelTaskLog{}).Where("status IN ?", []string{"queued", "running"}).Count(&runningTasks)
	db.Model(&models.ModelTaskLog{}).Where("status = ? AND updated_at >= ?", "failed", time.Now().Add(-time.Hour)).Count(&failedLastHour)
	db.Model(&models.RechargeRecord{}).Where("pay_status = ?", 0).Count(&pendingOrders)
	dbStats := gin.H{}
	if sqlDB, err := db.DB(); err == nil {
		stats := sqlDB.Stats()
		dbStats = gin.H{"open": stats.OpenConnections, "in_use": stats.InUse, "idle": stats.Idle, "wait_count": stats.WaitCount}
	}
	alerts := []string{}
	failedThreshold := int64(getConfigInt("monitor_failed_tasks_per_hour", 20))
	if failedThreshold > 0 && failedLastHour >= failedThreshold {
		alerts = append(alerts, "最近1小时失败任务过多")
	}
	runningThreshold := int64(getConfigInt("monitor_running_tasks", 100))
	if runningThreshold > 0 && runningTasks >= runningThreshold {
		alerts = append(alerts, "当前排队/运行任务过多")
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"status": func() string {
			if len(alerts) > 0 {
				return "warning"
			}
			return "ok"
		}(),
		"alerts":  alerts,
		"runtime": gin.H{"goroutines": runtime.NumGoroutine(), "alloc_mb": m.Alloc / 1024 / 1024, "sys_mb": m.Sys / 1024 / 1024},
		"db":      dbStats,
		"tasks":   gin.H{"running": runningTasks, "failed_last_hour": failedLastHour},
		"orders":  gin.H{"pending": pendingOrders},
	}))
}
