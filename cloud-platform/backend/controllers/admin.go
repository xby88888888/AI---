package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/utils"
)

func GetDashboardStats(c *gin.Context) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)
	weekStart := todayStart.AddDate(0, 0, -6)
	var todayTokens, todayCalls, paidOrders, pendingOrders int64
	var todayRevenue, todayOrderAmount float64
	db.Model(&models.TokenLog{}).Where("created_at >= ? AND created_at < ? AND cost > 0", todayStart, tomorrowStart).Select("COALESCE(SUM(input_tokens+output_tokens+cache_tokens),0), COALESCE(SUM(cost),0), COUNT(*)").Row().Scan(&todayTokens, &todayRevenue, &todayCalls)
	db.Model(&models.RechargeRecord{}).Where("pay_status = 1 AND pay_time >= ? AND pay_time < ?", todayStart, tomorrowStart).Count(&paidOrders)
	db.Model(&models.RechargeRecord{}).Where("pay_status = 1 AND pay_time >= ? AND pay_time < ?", todayStart, tomorrowStart).Select("COALESCE(SUM(amount),0)").Row().Scan(&todayOrderAmount)
	db.Model(&models.RechargeRecord{}).Where("pay_status = 0").Count(&pendingOrders)

	costRate := getConfigFloat("upstream_cost_rate", 0)
	todayCost := todayRevenue * costRate
	todayProfit := todayRevenue - todayCost
	var todayNewZZ int64
	db.Model(&models.ZhanZhang{}).Where("created_at >= ? AND created_at < ?", todayStart, tomorrowStart).Count(&todayNewZZ)

	type DailyTrend struct {
		Date   string  `json:"date"`
		Tokens int64   `json:"tokens"`
		Calls  int64   `json:"calls"`
		Cost   float64 `json:"cost"`
	}
	var trend []DailyTrend
	db.Raw(`SELECT DATE(created_at) as date, COALESCE(SUM(input_tokens+output_tokens+cache_tokens),0) as tokens, COUNT(*) as calls, COALESCE(SUM(CASE WHEN cost > 0 THEN cost ELSE 0 END),0) as cost FROM token_logs WHERE created_at >= ? AND cost > 0 GROUP BY DATE(created_at) ORDER BY date ASC`, weekStart).Scan(&trend)
	if len(trend) == 0 {
		trend = []DailyTrend{}
	}

	var activeZZ, totalZZ int64
	db.Model(&models.ZhanZhang{}).Count(&totalZZ)
	db.Model(&models.ZhanZhang{}).Where("monthly_fee_paid = 1 AND monthly_fee_exp IS NOT NULL AND monthly_fee_exp > ?", now).Count(&activeZZ)

	type ModelProfit struct {
		ModelName string  `json:"model_name"`
		Calls     int64   `json:"calls"`
		Tokens    int64   `json:"tokens"`
		Revenue   float64 `json:"revenue"`
	}
	var modelProfits []ModelProfit
	db.Raw(`SELECT model_name, COUNT(*) as calls, COALESCE(SUM(input_tokens+output_tokens+cache_tokens),0) as tokens, COALESCE(SUM(cost),0) as revenue FROM token_logs WHERE created_at >= ? AND cost > 0 GROUP BY model_name ORDER BY revenue DESC LIMIT 10`, weekStart).Scan(&modelProfits)
	type ChannelFailure struct {
		ChannelName string  `json:"channel_name"`
		Failures    int64   `json:"failures"`
		Total       int64   `json:"total"`
		FailureRate float64 `json:"failure_rate"`
	}
	var channelFailures []ChannelFailure
	db.Raw(`SELECT channel_name, SUM(CASE WHEN success = 0 THEN 1 ELSE 0 END) as failures, COUNT(*) as total, SUM(CASE WHEN success = 0 THEN 1 ELSE 0 END) / COUNT(*) as failure_rate FROM api_request_logs WHERE created_at >= ? GROUP BY channel_name ORDER BY failures DESC LIMIT 10`, weekStart).Scan(&channelFailures)

	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"today_tokens":       todayTokens,
		"today_calls":        todayCalls,
		"today_revenue":      todayRevenue,
		"today_cost":         todayCost,
		"today_profit":       todayProfit,
		"today_order_amount": todayOrderAmount,
		"today_new_zz":       todayNewZZ,
		"paid_orders":        paidOrders,
		"pending_orders":     pendingOrders,
		"daily_trend":        trend,
		"model_profits":      modelProfits,
		"channel_failures":   channelFailures,
		"active_zz":          activeZZ,
		"total_zz":           totalZZ,
	}))
}
