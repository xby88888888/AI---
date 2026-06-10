package controllers

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-cloud/models"
)

var db *gorm.DB

func SetDB(database *gorm.DB) {
	db = database
}

func LogOperation(c *gin.Context, targetType string, targetID uint, action, detail string, args ...interface{}) {
	if db == nil {
		return
	}
	operatorID := c.GetUint("user_id")
	operatorName := c.GetString("username")
	if operatorName == "" {
		operatorName = c.GetString("role")
	}
	if len(args) > 0 {
		detail = fmt.Sprintf(detail, args...)
	}
	db.Create(&models.OperationLog{
		OperatorID: operatorID,
		Operator:   operatorName,
		TargetType: targetType,
		TargetID:   targetID,
		Action:     action,
		Detail:     detail,
	})
}
