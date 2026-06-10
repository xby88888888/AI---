package controllers

import (
	"regexp"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-cloud/models"
)

func recordChannelCall(channelID uint, channelName, requestURL string, success bool, errMsg string, started time.Time) {
	if channelID == 0 {
		return
	}
	var channel models.Channel
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&channel, channelID).Error; err != nil {
			return err
		}
		totalCalls := channel.TotalCalls + 1
		successCalls := channel.SuccessCalls
		if success {
			successCalls++
		}
		successRate := 0.0
		if totalCalls > 0 {
			successRate = float64(successCalls) / float64(totalCalls)
		}
		connectStatus := 2
		if success {
			connectStatus = 1
		}
		return tx.Model(&channel).Updates(map[string]interface{}{
			"total_calls":    totalCalls,
			"success_calls":  successCalls,
			"success_rate":   successRate,
			"connect_status": connectStatus,
			"connect_msg":    truncateRunes(errMsg, 500),
		}).Error
	}); err != nil {
		return
	}
	if channelName == "" {
		channelName = channel.Name
	}
	if requestURL == "" {
		requestURL = channel.APIURL
	}
	statusCode := 500
	if success {
		statusCode = 200
	}
	db.Create(&models.APIRequestLog{
		ChannelID:    channelID,
		ChannelName:  channelName,
		RequestURL:   requestURL,
		Method:       "POST",
		StatusCode:   statusCode,
		ResponseTime: time.Since(started).Milliseconds(),
		Success:      map[bool]int{true: 1, false: 0}[success],
		ErrorMsg:     truncateRunes(sanitizeUpstreamMessage(errMsg), 1000),
	})
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

var sensitiveURLPattern = regexp.MustCompile(`https?://[^\s"'<>，。；、]+`)

func sanitizeUpstreamMessage(text string) string {
	if text == "" {
		return ""
	}
	return sensitiveURLPattern.ReplaceAllString(text, "[上游地址已隐藏]")
}
