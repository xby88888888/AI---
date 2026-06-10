package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type DailyGiftController struct{}

func (gc *DailyGiftController) Logs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	var list []models.DailyGiftLog
	var total int64
	db.Model(&models.DailyGiftLog{}).Count(&total)
	db.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", list, total))
}

func (gc *DailyGiftController) Run(c *gin.Context) {
	var status string
	db.Model(&models.SysConfig{}).Where("`key` = ?", "daily_gift_status").Pluck("value", &status)
	if status != "1" {
		c.JSON(http.StatusOK, utils.Response(400, "每日赠送已关闭，不能手动执行", nil))
		return
	}
	if err := services.ApplyDailyGiftWithOperator(db, "admin"); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "发放失败: "+err.Error(), nil))
		return
	}
	LogOperation(c, "daily_gift", 0, "run", "管理员手动执行每日赠送")
	c.JSON(http.StatusOK, utils.Response(200, "执行完成", nil))
}
