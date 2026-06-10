package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/utils"
)

type PublicController struct{}

func (pc *PublicController) DomainQuery(c *gin.Context) {
	domain := normalizeDomain(c.Query("domain"))
	if domain == "" {
		var req struct {
			Domain string `json:"domain"`
		}
		_ = c.ShouldBindJSON(&req)
		domain = normalizeDomain(req.Domain)
	}
	if domain == "" {
		c.JSON(http.StatusOK, utils.Response(400, "请输入域名", nil))
		return
	}
	var zz models.ZhanZhang
	var list []models.ZhanZhang
	if err := db.Where("status = 1").Find(&list).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "域名未授权", gin.H{"authorized": false, "domain": domain}))
		return
	}
	found := false
	for _, item := range list {
		if strings.EqualFold(normalizeDomain(item.Domain), domain) {
			zz = item
			found = true
			break
		}
	}
	if !found {
		c.JSON(http.StatusOK, utils.Response(404, "域名未授权", gin.H{"authorized": false, "domain": domain}))
		return
	}
	expire := "永久"
	if zz.AuthVersion != "free" && zz.AuthExpireTime != nil {
		expire = zz.AuthExpireTime.Format("2006-01-02")
	}
	c.JSON(http.StatusOK, utils.Response(200, "域名已授权", gin.H{"authorized": true, "domain": domain, "auth_version": zz.AuthVersion, "expire_time": expire}))
}
