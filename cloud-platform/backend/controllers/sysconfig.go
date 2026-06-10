package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/utils"
)

type SysConfigController struct{}

func (sc *SysConfigController) GetAll(c *gin.Context) {
	var configs []models.SysConfig
	db.Find(&configs)

	result := make(map[string]string)
	for _, cfg := range configs {
		if cfg.Key == "pay_key" || cfg.Key == "smtp_password" {
			result[cfg.Key] = utils.MaskSecret(cfg.Value)
		} else {
			result[cfg.Key] = cfg.Value
		}
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", result))
}

func (sc *SysConfigController) Update(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	for k, v := range req {
		var cfg models.SysConfig
		if db.Where("`key` = ?", k).First(&cfg).Error == nil {
			if (k == "pay_key" || k == "smtp_password") && (v == "" || v == utils.MaskSecret(cfg.Value)) {
				continue
			}
			db.Model(&cfg).Update("value", v)
		} else {
			if (k == "pay_key" || k == "smtp_password") && v == "" {
				continue
			}
			db.Create(&models.SysConfig{Key: k, Value: v})
		}
	}
	c.JSON(http.StatusOK, utils.Response(200, "保存成功", nil))
}

func (sc *SysConfigController) TestEmail(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "请填写测试邮箱", nil))
		return
	}
	if err := sendSMTPMail(req.Email, "AI Cloud SMTP测试邮件", "这是一封SMTP测试邮件，收到此邮件表示邮箱发送配置正常。"); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "发送失败: "+err.Error(), nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "测试邮件已发送", nil))
}

func (sc *SysConfigController) GetValue(c *gin.Context) {
	key := c.Query("key")
	var cfg models.SysConfig
	if db.Where("`key` = ?", key).First(&cfg).Error != nil {
		c.JSON(http.StatusOK, utils.Response(404, "配置不存在", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", cfg.Value))
}
