package controllers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type DeployController struct{}

func (dc *DeployController) ClientConnect(c *gin.Context) {
	var req struct {
		PID      string `json:"pid"`
		APIKey   string `json:"api_key"`
		AuthCode string `json:"auth_code" binding:"required"`
		Domain   string `json:"domain" binding:"required"`
		SiteURL  string `json:"site_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	domain := normalizeDomain(req.Domain)
	domainVerify := configSwitchOn("domain_verify_status", true)
	if domain == "" {
		c.JSON(http.StatusOK, utils.Response(400, "当前访问域名无效", nil))
		return
	}

	pid := strings.TrimSpace(req.PID)
	apiKey := strings.TrimSpace(req.APIKey)
	zz, ok := findZhanZhangForConnect(domain, pid, domainVerify)
	if !ok && pid != "" {
		if byPID, pidFound := findZhanZhangByPIDAny(pid); pidFound {
			if byPID.Status != 1 {
				c.JSON(http.StatusOK, utils.Response(10001, "站长账号已禁用", gin.H{"domain_authorized": false, "domain_verify_enabled": domainVerify, "request_domain": domain, "request_pid": pid, "account_status": byPID.Status}))
				return
			}
			bound := normalizeDomain(byPID.Domain)
			authMatchesRequestDomain := strings.EqualFold(req.AuthCode, utils.GenerateDomainAuthCode(byPID.PID, byPID.ApiKey, domain))
			if domainVerify && bound != "" && !strings.EqualFold(bound, domain) && authMatchesRequestDomain {
				now := time.Now()
				db.Model(&byPID).Updates(map[string]interface{}{"domain": domain, "domain_change_time": now})
				db.Create(&models.DomainChangeLog{ZZID: byPID.ID, OldDomain: byPID.Domain, NewDomain: domain, Status: 1})
				byPID.Domain = domain
				bound = domain
			}
			if domainVerify && bound != "" && !strings.EqualFold(bound, domain) {
				c.JSON(http.StatusOK, utils.Response(10002, "域名未授权", gin.H{"domain_authorized": false, "domain_verify_enabled": domainVerify, "request_domain": domain, "bound_domain": bound, "request_pid": pid, "reason": "PID存在，但当前访问域名与该站长绑定域名不一致"}))
				return
			}
			if domainVerify && bound == "" {
				c.JSON(http.StatusOK, utils.Response(10002, "域名未授权", gin.H{"domain_authorized": false, "domain_verify_enabled": domainVerify, "request_domain": domain, "request_pid": pid, "reason": "PID存在，但该站长未绑定授权域名"}))
				return
			}
			zz = byPID
			ok = true
		}
	}
	if !ok {
		code := 10002
		msg := "域名未授权"
		if !domainVerify {
			code = 10001
			msg = "PID不存在或账号未启用"
		}
		c.JSON(http.StatusOK, utils.Response(code, msg, gin.H{"domain_authorized": false, "domain_verify_enabled": domainVerify, "request_domain": domain, "request_pid": pid, "reason": "未找到匹配的站长记录，请确认PID属于当前云端数据库"}))
		return
	}
	if zz.AuthExpireTime != nil && zz.AuthExpireTime.Before(time.Now()) {
		c.JSON(http.StatusOK, utils.Response(10002, "授权已过期", gin.H{"domain_authorized": false, "request_domain": domain}))
		return
	}
	if !strings.EqualFold(req.AuthCode, utils.GenerateDomainAuthCode(zz.PID, zz.ApiKey, domain)) {
		c.JSON(http.StatusOK, utils.Response(10002, "授权码不正确", gin.H{"domain_authorized": false, "request_domain": domain}))
		return
	}

	fullVerified := false
	if pid != "" || apiKey != "" {
		if zz.PID != pid || zz.ApiKey != apiKey {
			c.JSON(http.StatusOK, utils.Response(10001, "PID或API Key不正确", gin.H{"domain_authorized": true, "domain": domain}))
			return
		}
		fullVerified = true
	}

	data := gin.H{
		"domain_authorized":     true,
		"domain_verify_enabled": domainVerify,
		"domain":                domain,
		"pid":                   zz.PID,
		"username":              zz.Username,
		"auth_version":          zz.AuthVersion,
		"full_verified":         fullVerified,
		"need_api_key":          !fullVerified,
	}
	if fullVerified {
		data["license_token"] = utils.GenerateLicenseToken(zz.PID, domain, time.Now().Add(30*time.Minute).Unix())
		data["license_expires_in"] = 1800
	}
	c.JSON(http.StatusOK, utils.Response(200, "连接验证成功", data))
}

func (dc *DeployController) VerifyAuthCode(c *gin.Context) {
	var req struct {
		AuthCode string `json:"auth_code" binding:"required"`
		Domain   string `json:"domain" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	domain := normalizeDomain(req.Domain)
	if domain == "" {
		c.JSON(http.StatusOK, utils.Response(400, "当前访问域名无效", nil))
		return
	}
	zz, ok := findZhanZhangByDomain(domain, "")
	if !ok {
		c.JSON(http.StatusOK, utils.Response(403, "域名未授权", gin.H{"domain_authorized": false, "request_domain": domain, "reason": "当前域名未绑定授权，请确认云端后台绑定的是纯域名且与当前访问域名一致"}))
		return
	}
	if zz.AuthExpireTime != nil && zz.AuthExpireTime.Before(time.Now()) {
		c.JSON(http.StatusOK, utils.Response(403, "授权已过期", gin.H{"domain_authorized": false, "request_domain": domain}))
		return
	}
	if !strings.EqualFold(req.AuthCode, utils.GenerateDomainAuthCode(zz.PID, zz.ApiKey, domain)) {
		c.JSON(http.StatusOK, utils.Response(403, "授权码不正确", gin.H{"domain_authorized": false, "request_domain": domain}))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "授权码验证成功", gin.H{"domain_authorized": true, "domain": domain, "auth_version": zz.AuthVersion}))
}

func findZhanZhangByDomain(domain string, pid string) (models.ZhanZhang, bool) {
	return findZhanZhangForConnect(domain, pid, true)
}

func findZhanZhangByPID(pid string) (models.ZhanZhang, bool) {
	var zz models.ZhanZhang
	if pid == "" {
		return zz, false
	}
	if err := db.Where("p_id = ? AND status = 1", pid).First(&zz).Error; err != nil {
		return zz, false
	}
	return zz, true
}

func findZhanZhangByPIDAny(pid string) (models.ZhanZhang, bool) {
	var zz models.ZhanZhang
	if pid == "" {
		return zz, false
	}
	if err := db.Where("p_id = ?", pid).First(&zz).Error; err != nil {
		return zz, false
	}
	return zz, true
}

func findZhanZhangForConnect(domain string, pid string, domainVerify bool) (models.ZhanZhang, bool) {
	domain = normalizeDomain(domain)
	var empty models.ZhanZhang
	if domain == "" && domainVerify {
		return empty, false
	}
	var list []models.ZhanZhang
	query := db.Where("status = 1")
	if pid != "" {
		query = query.Where("p_id = ?", pid)
	}
	if err := query.Find(&list).Error; err != nil {
		return empty, false
	}
	for _, zz := range list {
		if !domainVerify || strings.EqualFold(normalizeDomain(zz.Domain), domain) {
			return zz, true
		}
	}
	return empty, false
}

func (dc *DeployController) VerifyPID(c *gin.Context) {
	var req struct {
		PID      string `json:"pid" binding:"required"`
		APIKey   string `json:"api_key" binding:"required"`
		AuthCode string `json:"auth_code"`
		Domain   string `json:"domain"`
		SiteURL  string `json:"site_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	var zz models.ZhanZhang
	if err := db.Where(&models.ZhanZhang{PID: req.PID, Status: 1}).First(&zz).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "PID无效，未授权或已禁用", nil))
		return
	}

	if zz.AuthExpireTime != nil && zz.AuthExpireTime.Before(time.Now()) {
		c.JSON(http.StatusOK, utils.Response(400, "授权已过期", nil))
		return
	}
	if zz.ApiKey != req.APIKey {
		c.JSON(http.StatusOK, utils.Response(401, "API Key不匹配", nil))
		return
	}

	domainVerify := configSwitchOn("domain_verify_status", true)
	if domainVerify {
		boundDomain := normalizeDomain(zz.Domain)
		requestDomain := normalizeDomain(req.Domain)
		if requestDomain == "" {
			requestDomain = normalizeDomain(c.GetHeader("X-Client-Domain"))
		}
		if boundDomain == "" {
			c.JSON(http.StatusOK, utils.Response(403, "域名未授权", gin.H{"domain_authorized": false, "reason": "站长未绑定授权域名"}))
			return
		}
		if requestDomain == "" {
			c.JSON(http.StatusOK, utils.Response(403, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": boundDomain, "reason": "缺少当前访问域名"}))
			return
		}
		if !strings.EqualFold(requestDomain, boundDomain) {
			c.JSON(http.StatusOK, utils.Response(403, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": boundDomain, "request_domain": requestDomain, "reason": "当前访问域名未授权"}))
			return
		}
		if req.AuthCode == "" {
			c.JSON(http.StatusOK, utils.Response(403, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": boundDomain, "reason": "缺少域名授权码"}))
			return
		}
		if req.AuthCode != utils.GenerateDomainAuthCode(zz.PID, zz.ApiKey, boundDomain) {
			c.JSON(http.StatusOK, utils.Response(403, "域名未授权", gin.H{"domain_authorized": false, "bound_domain": boundDomain, "reason": "域名授权码无效"}))
			return
		}
	}

	var modelList []models.Model
	db.Where("status = 1").Preload("Category").Find(&modelList)

	type DeployModel struct {
		ID          uint    `json:"id"`
		Name        string  `json:"name"`
		ModelName   string  `json:"model_name"`
		Category    string  `json:"category"`
		InputPrice  float64 `json:"input_price"`
		OutputPrice float64 `json:"output_price"`
		CachePrice  float64 `json:"cache_price"`
		ImagePrice  float64 `json:"image_price"`
		VideoPrice  float64 `json:"video_price"`
		MaxTokens   int     `json:"max_tokens"`
	}

	var models []DeployModel
	for _, m := range modelList {
		catName := ""
		if m.Category != nil {
			catName = m.Category.Name
		}
		models = append(models, DeployModel{
			ID:          m.ID,
			Name:        m.Name,
			ModelName:   m.ModelName,
			Category:    catName,
			InputPrice:  m.InputPrice,
			OutputPrice: m.OutputPrice,
			CachePrice:  m.CachePrice,
			ImagePrice:  m.ImagePrice,
			VideoPrice:  m.VideoPrice,
			MaxTokens:   m.MaxTokens,
		})
	}

	c.JSON(http.StatusOK, utils.Response(200, "验证成功", gin.H{
		"pid":                zz.PID,
		"license_token":      utils.GenerateLicenseToken(zz.PID, zz.Domain, time.Now().Add(30*time.Minute).Unix()),
		"license_expires_in": 1800,
		"username":           zz.Username,
		"auth_version":       zz.AuthVersion,
		"permissions": gin.H{
			"is_pro":                zz.AuthVersion == "pro",
			"is_free":               zz.AuthVersion != "pro",
			"can_use_cloud_api":     true,
			"can_test_model":        zz.AuthVersion == "pro",
			"can_open_custom_model": zz.AuthVersion == "pro",
			"domain_verify_enabled": domainVerify,
			"domain_authorized":     true,
		},
		"domain":      zz.Domain,
		"chat_tokens": zz.ChatTokens,
		"image_count": zz.ImageCount,
		"video_count": zz.VideoCount,
		"models":      models,
	}))
}

func (dc *DeployController) ReportUsage(c *gin.Context) {
	var req struct {
		PID          string  `json:"pid" binding:"required"`
		APIKey       string  `json:"api_key" binding:"required"`
		ModelID      uint    `json:"model_id"`
		ModelName    string  `json:"model_name"`
		InputTokens  int64   `json:"input_tokens"`
		OutputTokens int64   `json:"output_tokens"`
		CacheTokens  int64   `json:"cache_tokens"`
		ImageCount   int64   `json:"image_count"`
		VideoCount   int64   `json:"video_count"`
		RequestMode  string  `json:"request_mode"`
		Function     string  `json:"function"`
		OutputType   string  `json:"output_type"`
		Cost         float64 `json:"cost"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	requestMode := req.RequestMode
	if requestMode == "" {
		requestMode = req.Function
	}
	if err := services.NewBillingService(db).ReportUsage(req.PID, req.APIKey, req.ModelID, req.ModelName, req.InputTokens, req.OutputTokens, req.CacheTokens, req.ImageCount, req.VideoCount, req.Cost, requestMode, req.OutputType); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "上报失败: "+err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "上报成功", nil))
}
