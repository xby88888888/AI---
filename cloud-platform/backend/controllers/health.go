package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/utils"
)

const BuildVersion = "2026-05-10.38"

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Response(200, "ok", gin.H{
		"version": BuildVersion,
		"time":    time.Now().Format(time.RFC3339),
		"routes": []string{
			"POST /api/zz/channels",
			"POST /api/zz/pay/create",
			"GET/POST /api/payment/notify",
			"GET /api/payment/return",
			"GET /api/cloud/models",
			"POST /api/cloud/chat",
			"POST /api/cloud/images",
			"POST /api/admin/models/batch-delete",
		},
	}))
}
