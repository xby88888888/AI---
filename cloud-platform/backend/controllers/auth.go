package controllers

import (
	"crypto/tls"
	"fmt"
	"mime"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/utils"
)

type AuthController struct{}

type emailCodeEntry struct {
	Code      string
	ExpiresAt time.Time
}

var registerEmailCodes sync.Map
var domainEmailCodes sync.Map
var profileEmailCodes sync.Map
var loginLimit sync.Map

type loginAttempt struct {
	Count     int
	ExpiresAt time.Time
}

func checkLoginLimit(c *gin.Context, key string) bool {
	limit := getConfigInt("login_fail_limit", 10)
	if limit <= 0 {
		return true
	}
	fullKey := c.ClientIP() + ":" + key
	if val, ok := loginLimit.Load(fullKey); ok {
		item := val.(loginAttempt)
		if time.Now().Before(item.ExpiresAt) && item.Count >= limit {
			c.JSON(http.StatusOK, utils.Response(429, "登录失败次数过多，请稍后再试", nil))
			return false
		}
	}
	return true
}

func recordLoginFail(c *gin.Context, key string) {
	fullKey := c.ClientIP() + ":" + key
	window := 10 * time.Minute
	item := loginAttempt{Count: 1, ExpiresAt: time.Now().Add(window)}
	if val, ok := loginLimit.Load(fullKey); ok {
		old := val.(loginAttempt)
		if time.Now().Before(old.ExpiresAt) {
			item = loginAttempt{Count: old.Count + 1, ExpiresAt: old.ExpiresAt}
		}
	}
	loginLimit.Store(fullKey, item)
}

func clearLoginFail(c *gin.Context, key string) {
	loginLimit.Delete(c.ClientIP() + ":" + key)
}

func (ac *AuthController) AdminLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if !checkLoginLimit(c, "admin:"+req.Username) {
		return
	}

	var admin models.Admin
	if err := db.Where("username = ? AND status = 1", req.Username).First(&admin).Error; err != nil {
		recordLoginFail(c, "admin:"+req.Username)
		c.JSON(http.StatusOK, utils.Response(400, "账号不存在或已禁用", nil))
		return
	}

	if !utils.CheckPassword(req.Password, admin.Password) {
		recordLoginFail(c, "admin:"+req.Username)
		c.JSON(http.StatusOK, utils.Response(400, "密码错误", nil))
		return
	}
	clearLoginFail(c, "admin:"+req.Username)

	token, err := utils.GenerateToken(admin.ID, admin.Username, "admin")
	if err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "生成Token失败", nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "登录成功", gin.H{
		"token":    token,
		"username": admin.Username,
		"role":     "admin",
		"nickname": admin.Nickname,
	}))
}

func (ac *AuthController) AdminProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var admin models.Admin
	if err := db.First(&admin, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "管理员不存在", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"id":       admin.ID,
		"username": admin.Username,
		"nickname": admin.Nickname,
	}))
}

func (ac *AuthController) UpdateAdminProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var admin models.Admin
	if err := db.First(&admin, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "管理员不存在", nil))
		return
	}
	var req struct {
		Username    string `json:"username"`
		Nickname    string `json:"nickname"`
		OldPassword string `json:"old_password"`
		Password    string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	updates := map[string]interface{}{}
	if req.Username != "" && req.Username != admin.Username {
		var exist models.Admin
		if db.Where("username = ? AND id <> ?", req.Username, admin.ID).First(&exist).Error == nil {
			c.JSON(http.StatusOK, utils.Response(400, "用户名已存在", nil))
			return
		}
		updates["username"] = req.Username
	}
	updates["nickname"] = req.Nickname
	if req.Password != "" {
		if len(req.Password) < 6 {
			c.JSON(http.StatusOK, utils.Response(400, "新密码至少6位", nil))
			return
		}
		if req.OldPassword == "" || !utils.CheckPassword(req.OldPassword, admin.Password) {
			c.JSON(http.StatusOK, utils.Response(400, "原密码错误", nil))
			return
		}
		hashedPwd, _ := utils.HashPassword(req.Password)
		updates["password"] = hashedPwd
	}
	if len(updates) == 0 {
		c.JSON(http.StatusOK, utils.Response(400, "没有可更新内容", nil))
		return
	}
	if err := db.Model(&admin).Updates(updates).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "更新失败", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "更新成功", nil))
}

func (ac *AuthController) ZZLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if !checkLoginLimit(c, "zz:"+req.Username) {
		return
	}

	var zz models.ZhanZhang
	if err := db.Where("username = ? AND status = 1", req.Username).First(&zz).Error; err != nil {
		recordLoginFail(c, "zz:"+req.Username)
		c.JSON(http.StatusOK, utils.Response(400, "账号不存在或已禁用", nil))
		return
	}

	if !utils.CheckPassword(req.Password, zz.Password) {
		recordLoginFail(c, "zz:"+req.Username)
		c.JSON(http.StatusOK, utils.Response(400, "密码错误", nil))
		return
	}
	clearLoginFail(c, "zz:"+req.Username)
	now := time.Now()
	db.Model(&zz).Update("last_login_at", &now)

	token, err := utils.GenerateToken(zz.ID, zz.Username, "zhanzhang")
	if err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "生成Token失败", nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "登录成功", gin.H{
		"token":        token,
		"username":     zz.Username,
		"role":         "zhanzhang",
		"pid":          zz.PID,
		"auth_version": zz.AuthVersion,
	}))
}

func (ac *AuthController) ZZRegister(c *gin.Context) {
	var req struct {
		Username  string `json:"username" binding:"required"`
		Password  string `json:"password" binding:"required"`
		Email     string `json:"email"`
		EmailCode string `json:"email_code"`
		Domain    string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	var exist models.ZhanZhang
	if db.Where("username = ?", req.Username).First(&exist).Error == nil {
		c.JSON(http.StatusOK, utils.Response(400, "用户名已存在", nil))
		return
	}

	if getConfigValue("register_email_verify", "0") == "1" {
		if req.Email == "" {
			c.JSON(http.StatusOK, utils.Response(400, "请填写邮箱", nil))
			return
		}
		if !verifyRegisterEmailCode(req.Email, req.EmailCode) {
			c.JSON(http.StatusOK, utils.Response(400, "邮箱验证码错误或已过期", nil))
			return
		}
	}

	hashedPwd, _ := utils.HashPassword(req.Password)

	zz := models.ZhanZhang{
		PID:         utils.GeneratePID(),
		ApiKey:      utils.GenerateAPIKey(),
		Username:    req.Username,
		Password:    hashedPwd,
		Email:       req.Email,
		Domain:      normalizeDomain(req.Domain),
		AuthVersion: "free",
		ChatTokens:  getConfigInt64("register_gift_chat_tokens", 10000),
		ImageCount:  getConfigInt64("register_gift_image_count", 10),
		VideoCount:  getConfigInt64("register_gift_video_count", 5),
		Balance:     getConfigFloat("register_gift_balance", 0),
		Status:      1,
	}

	if err := db.Create(&zz).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "注册失败", nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "注册成功", gin.H{
		"pid":      zz.PID,
		"username": zz.Username,
	}))
}

func (ac *AuthController) RegisterConfig(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"email_verify": getConfigValue("register_email_verify", "0") == "1",
	}))
}

func (ac *AuthController) SendRegisterEmailCode(c *gin.Context) {
	if getConfigValue("register_email_verify", "0") != "1" {
		c.JSON(http.StatusOK, utils.Response(400, "邮箱验证未开启", nil))
		return
	}
	var req struct {
		Email string `json:"email" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "请填写邮箱", nil))
		return
	}
	code := fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	if err := sendSMTPMail(req.Email, "AI Cloud 注册验证码", "您的注册验证码是: "+code+"，10分钟内有效。"); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "验证码发送失败: "+err.Error(), nil))
		return
	}
	registerEmailCodes.Store(strings.ToLower(req.Email), emailCodeEntry{Code: code, ExpiresAt: time.Now().Add(10 * time.Minute)})
	c.JSON(http.StatusOK, utils.Response(200, "验证码已发送", nil))
}

func verifyRegisterEmailCode(email, code string) bool {
	if email == "" || code == "" {
		return false
	}
	val, ok := registerEmailCodes.Load(strings.ToLower(email))
	if !ok {
		return false
	}
	entry := val.(emailCodeEntry)
	if time.Now().After(entry.ExpiresAt) || entry.Code != code {
		return false
	}
	registerEmailCodes.Delete(strings.ToLower(email))
	return true
}

func storeDomainEmailCode(email, code string) {
	domainEmailCodes.Store(strings.ToLower(email), emailCodeEntry{Code: code, ExpiresAt: time.Now().Add(10 * time.Minute)})
}

func verifyDomainEmailCode(email, code string) bool {
	if email == "" || code == "" {
		return false
	}
	val, ok := domainEmailCodes.Load(strings.ToLower(email))
	if !ok {
		return false
	}
	entry := val.(emailCodeEntry)
	if time.Now().After(entry.ExpiresAt) || entry.Code != code {
		return false
	}
	domainEmailCodes.Delete(strings.ToLower(email))
	return true
}

func storeProfileEmailCode(email, code string) {
	profileEmailCodes.Store(strings.ToLower(email), emailCodeEntry{Code: code, ExpiresAt: time.Now().Add(10 * time.Minute)})
}

func verifyProfileEmailCode(email, code string) bool {
	if email == "" || code == "" {
		return false
	}
	val, ok := profileEmailCodes.Load(strings.ToLower(email))
	if !ok {
		return false
	}
	entry := val.(emailCodeEntry)
	if time.Now().After(entry.ExpiresAt) || entry.Code != code {
		return false
	}
	profileEmailCodes.Delete(strings.ToLower(email))
	return true
}

func sendSMTPMail(to, subject, body string) error {
	host := getConfigValue("smtp_host", "")
	port := getConfigValue("smtp_port", "465")
	from := getConfigValue("smtp_email", "")
	fromName := getConfigValue("smtp_from_name", "AI Cloud")
	password := getConfigValue("smtp_password", "")
	if host == "" || from == "" || password == "" {
		return fmt.Errorf("请先配置SMTP服务器、发件邮箱和邮箱密码")
	}
	auth := smtp.PlainAuth("", from, password, host)
	encodedSubject := mime.QEncoding.Encode("UTF-8", subject)
	fromHeader := from
	if fromName != "" {
		fromHeader = mime.QEncoding.Encode("UTF-8", fromName) + " <" + from + ">"
	}
	contentType := "text/plain"
	if strings.Contains(strings.ToLower(body), "<html") || strings.Contains(strings.ToLower(body), "<div") {
		contentType = "text/html"
	}
	msg := []byte("From: " + fromHeader + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + encodedSubject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: " + contentType + "; charset=UTF-8\r\n" +
		"Content-Transfer-Encoding: 8bit\r\n\r\n" + body)
	if port == "465" {
		conn, err := tls.Dial("tcp", host+":"+port, &tls.Config{ServerName: host})
		if err != nil {
			return err
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer client.Close()
		if err := client.Auth(auth); err != nil {
			return err
		}
		if err := client.Mail(from); err != nil {
			return err
		}
		if err := client.Rcpt(to); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write(msg); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		return client.Quit()
	}
	return smtp.SendMail(host+":"+port, auth, from, []string{to}, msg)
}

func getConfigValue(key, def string) string {
	var cfg models.SysConfig
	if db != nil && db.Where("`key` = ?", key).First(&cfg).Error == nil {
		return cfg.Value
	}
	return def
}

func getConfigInt64(key string, def int64) int64 {
	v, err := strconv.ParseInt(getConfigValue(key, fmt.Sprintf("%d", def)), 10, 64)
	if err != nil {
		return def
	}
	return v
}

func getConfigFloat(key string, def float64) float64 {
	v, err := strconv.ParseFloat(getConfigValue(key, fmt.Sprintf("%f", def)), 64)
	if err != nil {
		return def
	}
	return v
}
