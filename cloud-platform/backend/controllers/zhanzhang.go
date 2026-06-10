package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type ZZController struct{}

type ZhanZhangListItem struct {
	models.ZhanZhang
	TotalRecharge   float64                 `json:"total_recharge"`
	TotalConsume    float64                 `json:"total_consume"`
	TotalCalls      int64                   `json:"total_calls"`
	LastCallAt      *time.Time              `json:"last_call_at"`
	ClientHeartbeat *models.ClientHeartbeat `json:"client_heartbeat,omitempty"`
}

func (zc *ZZController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")
	authVersion := c.Query("auth_version")
	status := c.Query("status")

	var zzList []models.ZhanZhang
	var total int64
	query := db.Model(&models.ZhanZhang{})
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("username LIKE ? OR email LIKE ? OR phone LIKE ? OR domain LIKE ? OR pid LIKE ? OR api_key LIKE ?", like, like, like, like, like, like)
	}
	if authVersion != "" {
		query = query.Where("auth_version = ?", authVersion)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&zzList)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", zc.buildZhanZhangListItems(zzList), total))
}

func (zc *ZZController) buildZhanZhangListItems(zzList []models.ZhanZhang) []ZhanZhangListItem {
	items := make([]ZhanZhangListItem, 0, len(zzList))
	for _, zz := range zzList {
		item := ZhanZhangListItem{ZhanZhang: zz}
		var lastCall sql.NullTime
		db.Model(&models.RechargeRecord{}).Where("zz_id = ? AND pay_status = 1", zz.ID).Select("COALESCE(SUM(amount),0)").Row().Scan(&item.TotalRecharge)
		db.Model(&models.TokenLog{}).Where("zz_id = ? AND cost > 0", zz.ID).Select("COALESCE(SUM(cost),0), COUNT(*), MAX(created_at)").Row().Scan(&item.TotalConsume, &item.TotalCalls, &lastCall)
		if lastCall.Valid {
			item.LastCallAt = &lastCall.Time
		}
		var heartbeat models.ClientHeartbeat
		if db.Where("zz_id = ?", zz.ID).First(&heartbeat).Error == nil {
			item.ClientHeartbeat = &heartbeat
		}
		items = append(items, item)
	}
	return items
}

func (zc *ZZController) Create(c *gin.Context) {
	var req struct {
		Username    string `json:"username" binding:"required"`
		Password    string `json:"password" binding:"required"`
		Email       string `json:"email" binding:"required"`
		Phone       string `json:"phone"`
		Domain      string `json:"domain"`
		AuthVersion string `json:"auth_version"`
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
	if req.Email == "" {
		c.JSON(http.StatusOK, utils.Response(400, "邮箱不能为空", nil))
		return
	}

	hashedPwd, _ := utils.HashPassword(req.Password)
	authVersion := "free"
	if req.AuthVersion != "" {
		authVersion = req.AuthVersion
	}

	zz := models.ZhanZhang{
		PID:         utils.GeneratePID(),
		ApiKey:      utils.GenerateAPIKey(),
		Username:    req.Username,
		Password:    hashedPwd,
		Email:       req.Email,
		Phone:       req.Phone,
		Domain:      normalizeDomain(req.Domain),
		AuthVersion: authVersion,
		ChatTokens:  10000,
		ImageCount:  10,
		VideoCount:  5,
		Status:      1,
	}

	if err := db.Create(&zz).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "创建失败", nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "创建成功", zz))
}

func (zc *ZZController) Update(c *gin.Context) {
	id := c.Param("id")
	var zz models.ZhanZhang
	if err := db.First(&zz, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	delete(updates, "password")
	delete(updates, "pid")

	db.Model(&zz).Updates(updates)
	c.JSON(http.StatusOK, utils.Response(200, "更新成功", zz))
}

func (zc *ZZController) Delete(c *gin.Context) {
	id := c.Param("id")
	var zz models.ZhanZhang
	if err := db.First(&zz, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	if err := db.Delete(&zz).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	LogOperation(c, "zhanzhang", zz.ID, "delete", "删除站长 %s", zz.Username)
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (zc *ZZController) Authorize(c *gin.Context) {
	id := c.Param("id")
	var zz models.ZhanZhang
	if err := db.First(&zz, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	var req struct {
		AuthVersion string `json:"auth_version" binding:"required"`
		Months      int    `json:"months" binding:"required"`
		Domain      string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	if req.AuthVersion != "free" && req.Months <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "授权版月数必须大于0", nil))
		return
	}
	var authExp *time.Time
	if req.AuthVersion != "free" {
		exp := time.Now().AddDate(0, req.Months, 0)
		authExp = &exp
	}
	updates := map[string]interface{}{
		"auth_version":     req.AuthVersion,
		"auth_expire_time": authExp,
	}
	if req.AuthVersion == "free" {
		updates["auth_expire_time"] = nil
	}
	domain := normalizeDomain(req.Domain)
	if domain != "" {
		updates["domain"] = domain
	}

	db.Model(&zz).Updates(updates)

	zz.AuthVersion = req.AuthVersion
	if req.AuthVersion == "free" {
		zz.AuthExpireTime = nil
	} else {
		zz.AuthExpireTime = authExp
	}
	if domain != "" {
		zz.Domain = domain
	}
	LogOperation(c, "zhanzhang", zz.ID, "authorize", "授权站长 %s 为 %s，%d个月", zz.Username, req.AuthVersion, req.Months)

	c.JSON(http.StatusOK, utils.Response(200, "授权成功", gin.H{
		"pid":          zz.PID,
		"auth_version": zz.AuthVersion,
		"expire_time": func() string {
			if authExp == nil {
				return "永久"
			}
			return authExp.Format("2006-01-02")
		}(),
	}))
}

func (zc *ZZController) ToggleStatus(c *gin.Context) {
	id := c.Param("id")
	var zz models.ZhanZhang
	if err := db.First(&zz, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	newStatus := 1
	msg := "解冻成功"
	if zz.Status == 1 {
		newStatus = 0
		msg = "冻结成功"
	}
	db.Model(&zz).Update("status", newStatus)
	LogOperation(c, "zhanzhang", zz.ID, "toggle_status", "%s站长 %s", msg, zz.Username)

	c.JSON(http.StatusOK, utils.Response(200, msg, nil))
}

func (zc *ZZController) AddQuota(c *gin.Context) {
	id := c.Param("id")
	var zz models.ZhanZhang
	if err := db.First(&zz, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	var req struct {
		ChatTokens int64   `json:"chat_tokens"`
		ImageCount int64   `json:"image_count"`
		VideoCount int64   `json:"video_count"`
		Balance    float64 `json:"balance"`
		Mode       string  `json:"mode"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	mode := req.Mode
	if mode == "" {
		mode = "add"
	}
	updates := map[string]interface{}{}
	if mode == "set" {
		updates["chat_tokens"] = maxInt64(req.ChatTokens, 0)
		updates["image_count"] = maxInt64(req.ImageCount, 0)
		updates["video_count"] = maxInt64(req.VideoCount, 0)
		updates["balance"] = maxFloat64(req.Balance, 0)
	} else {
		updates["chat_tokens"] = maxInt64(zz.ChatTokens+req.ChatTokens, 0)
		updates["image_count"] = maxInt64(zz.ImageCount+req.ImageCount, 0)
		updates["video_count"] = maxInt64(zz.VideoCount+req.VideoCount, 0)
		updates["balance"] = maxFloat64(zz.Balance+req.Balance, 0)
	}
	old := zz
	db.Model(&zz).Updates(updates)
	if mode == "set" {
		services.CreateBalanceLog(db, &old, services.BalanceLogInput{Action: "admin_set", Source: "admin", RefID: id, BalanceChange: maxFloat64(req.Balance, 0) - old.Balance, ChatTokenChange: maxInt64(req.ChatTokens, 0) - old.ChatTokens, ImageChange: maxInt64(req.ImageCount, 0) - old.ImageCount, VideoChange: maxInt64(req.VideoCount, 0) - old.VideoCount, Remark: "管理员设置额度"})
	} else {
		services.CreateBalanceLog(db, &old, services.BalanceLogInput{Action: "admin_adjust", Source: "admin", RefID: id, BalanceChange: req.Balance, ChatTokenChange: req.ChatTokens, ImageChange: req.ImageCount, VideoChange: req.VideoCount, Remark: "管理员调整额度"})
	}
	LogOperation(c, "zhanzhang", zz.ID, "quota", "调整站长 %s 额度，模式:%s Token:%d 图片:%d 视频:%d 余额:%.2f", zz.Username, mode, req.ChatTokens, req.ImageCount, req.VideoCount, req.Balance)

	c.JSON(http.StatusOK, utils.Response(200, "额度调整成功", nil))
}

func maxInt64(v, min int64) int64 {
	if v < min {
		return min
	}
	return v
}

func maxFloat64(v, min float64) float64 {
	if v < min {
		return min
	}
	return v
}

func (zc *ZZController) LoginAs(c *gin.Context) {
	id := c.Param("id")
	var zz models.ZhanZhang
	if err := db.First(&zz, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	token, err := utils.GenerateToken(zz.ID, zz.Username, "zhanzhang")
	if err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "生成Token失败", nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "模拟登录成功", gin.H{
		"token":        token,
		"username":     zz.Username,
		"role":         "zhanzhang",
		"pid":          zz.PID,
		"auth_version": zz.AuthVersion,
	}))
}

func (zc *ZZController) Dashboard(c *gin.Context) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"pid":              zz.PID,
		"username":         zz.Username,
		"email":            zz.Email,
		"domain":           zz.Domain,
		"auth_version":     zz.AuthVersion,
		"auth_expire_time": zz.AuthExpireTime,
		"chat_tokens":      zz.ChatTokens,
		"image_count":      zz.ImageCount,
		"video_count":      zz.VideoCount,
		"balance":          zz.Balance,
		"monthly_fee_paid": zz.MonthlyFeePaid,
		"monthly_fee_exp":  zz.MonthlyFeeExp,
		"permissions":      zc.buildPermissions(&zz),
	}))
}

func (zc *ZZController) Profile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"username":           zz.Username,
		"email":              zz.Email,
		"phone":              zz.Phone,
		"domain":             zz.Domain,
		"pid":                zz.PID,
		"api_key":            zz.ApiKey,
		"auth_code":          utils.GenerateDomainAuthCode(zz.PID, zz.ApiKey, zz.Domain),
		"auth_version":       zz.AuthVersion,
		"auth_expire_time":   zz.AuthExpireTime,
		"monthly_fee_exp":    zz.MonthlyFeeExp,
		"monthly_fee_paid":   zz.MonthlyFeePaid,
		"balance":            zz.Balance,
		"domain_change_left": zz.DomainChangeLeft,
		"notify_email":       zz.NotifyEmail,
		"notify_monthly_fee": zz.NotifyMonthlyFee,
		"notify_balance":     zz.NotifyBalance,
		"notify_quota":       zz.NotifyQuota,
		"notify_model_error": zz.NotifyModelError,
		"permissions":        zc.buildPermissions(&zz),
	}))
}

func (zc *ZZController) Permissions(c *gin.Context) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", zc.buildPermissions(&zz)))
}

func (zc *ZZController) buildPermissions(zz *models.ZhanZhang) gin.H {
	pro := zz.AuthVersion == "pro" && (zz.AuthExpireTime == nil || zz.AuthExpireTime.After(time.Now()))
	authExpired := zz.AuthVersion == "pro" && zz.AuthExpireTime != nil && !zz.AuthExpireTime.After(time.Now())
	monthlyPaidActive := zz.MonthlyFeePaid == 1 && zz.MonthlyFeeExp != nil && zz.MonthlyFeeExp.After(time.Now())
	monthlyActive := pro && monthlyPaidActive
	monthlyPaused := monthlyPaidActive && !pro
	freeReason := "免费版仅支持首页、充值、官方模型浏览、账单和个人中心；请升级授权版解锁完整功能"
	if authExpired {
		freeReason = "授权已到期，请续费授权版后继续使用完整功能"
	}
	return gin.H{
		"auth_version":            zz.AuthVersion,
		"is_pro":                  pro,
		"is_free":                 !pro,
		"auth_expired":            authExpired,
		"email_bound":             zz.Email != "",
		"domain":                  zz.Domain,
		"domain_verify_enabled":   getConfigValue("domain_verify_status", "1") == "1",
		"monthly_fee_paid":        zz.MonthlyFeePaid == 1,
		"monthly_fee_active":      monthlyActive,
		"monthly_fee_paid_active": monthlyPaidActive,
		"monthly_fee_paused":      monthlyPaused,
		"monthly_fee_exp":         zz.MonthlyFeeExp,
		"can_open_custom_model":   pro,
		"can_use_custom_model":    monthlyActive,
		"custom_model_available":  monthlyActive,
		"can_view_dashboard":      true,
		"can_recharge":            true,
		"can_view_official_model": true,
		"can_view_bills":          true,
		"can_manage_profile":      true,
		"can_manage_custom_model": pro,
		"can_manage_channel":      pro,
		"can_change_domain":       pro,
		"can_regenerate_key":      pro,
		"can_use_client":          pro,
		"free_reason":             freeReason,
		"auth_upgrade_price":      getConfigFloat("auth_upgrade_price", 399),
		"auth_upgrade_years":      1,
		"monthly_fee":             getConfigFloat("monthly_fee", 99),
		"can_test_model":          pro,
		"can_use_cloud_api":       true,
		"reason": func() string {
			if authExpired {
				return "授权已到期，自定义模型月租暂停使用，请先续费授权"
			}
			if !pro {
				return "免费版不支持该功能，请升级授权版"
			}
			if zz.MonthlyFeePaid != 1 || zz.MonthlyFeeExp == nil || !zz.MonthlyFeeExp.After(time.Now()) {
				return "自定义模型月租未开通或已到期"
			}
			return ""
		}(),
	}
}

func (zc *ZZController) requirePro(c *gin.Context) (*models.ZhanZhang, bool) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return nil, false
	}
	perms := zc.buildPermissions(&zz)
	if perms["is_pro"] != true {
		msg, _ := perms["free_reason"].(string)
		if msg == "" {
			msg = "免费版不支持该功能，请升级授权版"
		}
		c.JSON(http.StatusOK, utils.Response(403, msg, perms))
		return &zz, false
	}
	return &zz, true
}

func (zc *ZZController) customModelUnavailableMsg(zz *models.ZhanZhang) string {
	perms := zc.buildPermissions(zz)
	if perms["monthly_fee_active"] == true {
		return ""
	}
	if perms["monthly_fee_paused"] == true {
		return "授权已到期，月租暂停使用，续费授权后恢复"
	}
	if perms["is_pro"] != true {
		return "免费版不支持自定义模型，请先升级授权版"
	}
	return "自定义模型月租未开通或已到期"
}

func (zc *ZZController) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	var req struct {
		Email            string `json:"email"`
		OldEmailCode     string `json:"old_email_code"`
		NewEmailCode     string `json:"new_email_code"`
		Phone            string `json:"phone"`
		Password         string `json:"password"`
		NotifyEmail      *int   `json:"notify_email"`
		NotifyMonthlyFee *int   `json:"notify_monthly_fee"`
		NotifyBalance    *int   `json:"notify_balance"`
		NotifyQuota      *int   `json:"notify_quota"`
		NotifyModelError *int   `json:"notify_model_error"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	updates := map[string]interface{}{}
	if req.Email != "" && req.Email != zz.Email {
		if zz.Email != "" {
			if !verifyProfileEmailCode(zz.Email, req.OldEmailCode) {
				c.JSON(http.StatusOK, utils.Response(400, "旧邮箱验证码错误或已过期", nil))
				return
			}
		}
		if !verifyProfileEmailCode(req.Email, req.NewEmailCode) {
			c.JSON(http.StatusOK, utils.Response(400, "邮箱验证码错误或已过期", nil))
			return
		}
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Password != "" {
		hashedPwd, _ := utils.HashPassword(req.Password)
		updates["password"] = hashedPwd
	}
	if req.NotifyEmail != nil {
		updates["notify_email"] = normalizeSwitch(*req.NotifyEmail)
	}
	if req.NotifyMonthlyFee != nil {
		updates["notify_monthly_fee"] = normalizeSwitch(*req.NotifyMonthlyFee)
	}
	if req.NotifyBalance != nil {
		updates["notify_balance"] = normalizeSwitch(*req.NotifyBalance)
	}
	if req.NotifyQuota != nil {
		updates["notify_quota"] = normalizeSwitch(*req.NotifyQuota)
	}
	if req.NotifyModelError != nil {
		updates["notify_model_error"] = normalizeSwitch(*req.NotifyModelError)
	}
	db.Model(&zz).Updates(updates)

	c.JSON(http.StatusOK, utils.Response(200, "更新成功", nil))
}

func normalizeSwitch(v int) int {
	if v == 1 {
		return 1
	}
	return 0
}

func (zc *ZZController) SendProfileEmailCode(c *gin.Context) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	var req struct {
		Email string `json:"email" binding:"required"`
		Type  string `json:"type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "请填写邮箱", nil))
		return
	}
	if req.Type == "old" && req.Email != zz.Email {
		c.JSON(http.StatusOK, utils.Response(400, "旧邮箱与当前绑定邮箱不一致", nil))
		return
	}
	code := fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	if err := sendSMTPMail(req.Email, "AI Cloud 邮箱换绑验证码", "您的邮箱换绑验证码是: "+code+"，10分钟内有效。如非本人操作，请忽略。"); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "验证码发送失败: "+err.Error(), nil))
		return
	}
	storeProfileEmailCode(req.Email, code)
	c.JSON(http.StatusOK, utils.Response(200, "验证码已发送", nil))
}

func (zc *ZZController) Recharge(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req struct {
		Type       string  `json:"type" binding:"required"`
		Amount     float64 `json:"amount"`
		ChatTokens int64   `json:"chat_tokens"`
		ImageCount int64   `json:"image_count"`
		VideoCount int64   `json:"video_count"`
		Balance    float64 `json:"balance"`
		Months     int     `json:"months"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if req.Amount <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "订单金额必须大于0", nil))
		return
	}
	if threshold := getConfigFloat("low_price_threshold", 0); threshold > 0 && req.Amount < threshold {
		c.JSON(http.StatusOK, utils.Response(400, fmt.Sprintf("订单金额低于最低支付阈值 %.4f 元", threshold), nil))
		return
	}

	orderNo := utils.GenerateOrderNo()
	record := models.RechargeRecord{
		ZZID:       userID,
		OrderNo:    orderNo,
		Type:       req.Type,
		Amount:     req.Amount,
		ChatTokens: req.ChatTokens,
		ImageCount: req.ImageCount,
		VideoCount: req.VideoCount,
		Balance:    req.Balance,
		Months:     req.Months,
		PayStatus:  0,
	}
	db.Create(&record)

	c.JSON(http.StatusOK, utils.Response(200, "订单创建成功", gin.H{
		"order_no": orderNo,
		"amount":   req.Amount,
	}))
}

func (zc *ZZController) RechargeRecords(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var records []models.RechargeRecord
	var total int64
	query := db.Model(&models.RechargeRecord{}).Where("zz_id = ?", userID)
	if c.Query("type") != "" {
		query = query.Where("type = ?", c.Query("type"))
	}
	if c.Query("status") != "" {
		query = query.Where("pay_status = ?", c.Query("status"))
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", records, total))
}

func (zc *ZZController) CustomModels(c *gin.Context) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	db.First(&zz, userID)
	perms := zc.buildPermissions(&zz)
	monthlyActive := perms["monthly_fee_active"] == true
	monthlyPaused := perms["monthly_fee_paused"] == true
	var list []models.CustomModel
	db.Where("zz_id = ?", userID).Preload("Category").Order("id DESC").Find(&list)
	for i := range list {
		list[i].APIKey = utils.MaskSecret(list[i].APIKey)
		if !monthlyActive {
			list[i].Status = 0
			list[i].ConnectStatus = 2
			if monthlyPaused {
				list[i].ConnectMsg = "授权已到期，月租暂停使用"
			} else {
				list[i].ConnectMsg = "月租已到期，模型已停用"
			}
		}
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", list))
}

func (zc *ZZController) CreateCustomModel(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req struct {
		Name               string `json:"name" binding:"required"`
		ModelName          string `json:"model_name" binding:"required"`
		CategoryID         uint   `json:"category_id" binding:"required"`
		ChannelID          uint   `json:"channel_id" binding:"required"`
		Function           string `json:"function"`
		Capabilities       string `json:"capabilities"`
		SupportReference   bool   `json:"support_reference"`
		MaxReferenceImages int    `json:"max_reference_images"`
		SupportedSizes     string `json:"supported_sizes"`
		SupportedDurations string `json:"supported_durations"`
		Params             string `json:"params"`
		MaxTokens          int    `json:"max_tokens"`
		Status             int    `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	if msg := zc.customModelUnavailableMsg(&zz); msg != "" {
		c.JSON(http.StatusOK, utils.Response(403, msg, zc.buildPermissions(&zz)))
		return
	}

	var channel models.Channel
	if err := db.Where("id = ? AND zz_id = ?", req.ChannelID, userID).First(&channel).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "请选择自己的渠道商", nil))
		return
	}
	status := req.Status
	if status == 0 {
		status = 1
	}
	model := models.CustomModel{
		ZZID:               userID,
		CategoryID:         req.CategoryID,
		ChannelID:          req.ChannelID,
		Name:               req.Name,
		ModelName:          req.ModelName,
		Function:           normalizeModelFunction(req.Function),
		Capabilities:       normalizeModelCapabilities(req.Function, req.Capabilities),
		SupportReference:   req.SupportReference,
		MaxReferenceImages: req.MaxReferenceImages,
		SupportedSizes:     strings.TrimSpace(req.SupportedSizes),
		SupportedDurations: strings.TrimSpace(req.SupportedDurations),
		APIURL:             channel.APIURL,
		APIKey:             channel.APIKey,
		Params:             req.Params,
		MaxTokens:          clampMaxTokens(req.MaxTokens, 4096),
		Status:             status,
	}

	if err := db.Create(&model).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "添加失败", nil))
		return
	}
	go zc.testCustomModelConnectivity(model.ID)
	LogOperation(c, "custom_model", model.ID, "create", "站长添加自定义模型 %s", model.Name)
	model.APIKey = utils.MaskSecret(model.APIKey)
	c.JSON(http.StatusOK, utils.Response(200, "添加成功", model))
}

func (zc *ZZController) testCustomModelConnectivity(modelID uint) {
	var model models.CustomModel
	if err := db.Preload("Category").First(&model, modelID).Error; err != nil {
		return
	}
	result := testCustomModelByCategory(&model)
	connectStatus := 2
	if result.Success {
		connectStatus = 1
	}
	updates := map[string]interface{}{"connect_status": connectStatus, "connect_msg": truncateRunes(result.Message, 500)}
	if !result.Success {
		updates["status"] = 0
	}
	db.Model(&model).Updates(updates)
}

func testCustomModelByCategory(model *models.CustomModel) *services.TestResult {
	mode := functionToMode(model.Function)
	timeout := modelTestTimeout(mode, 30)
	svc := &services.ChannelService{}
	switch mode {
	case utils.CapabilityImageGeneration:
		return svc.TestImageModel(model.APIURL, model.APIKey, model.ModelName, timeout)
	case utils.CapabilityVideoGeneration:
		return svc.TestVideoModel(model.APIURL, model.APIKey, model.ModelName, timeout)
	default:
		return svc.TestModel(model.APIURL, model.APIKey, model.ModelName, timeout)
	}
}

func (zc *ZZController) BatchTestCustomModels(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(http.StatusOK, utils.Response(400, "请选择要测试的模型", nil))
		return
	}
	ids := append([]uint(nil), req.IDs...)
	task := services.StartAsyncTask(fmt.Sprintf("批量测试%d个自定义模型", len(ids)), func() error {
		for _, id := range ids {
			var model models.CustomModel
			if err := db.Where("id = ? AND zz_id = ?", id, userID).First(&model).Error; err != nil {
				continue
			}
			zc.testCustomModelConnectivity(model.ID)
		}
		return nil
	})
	c.JSON(http.StatusOK, utils.Response(200, "批量测试任务已提交", task))
}

func (zc *ZZController) UpdateCustomModel(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var model models.CustomModel
	if err := db.Where("id = ? AND zz_id = ?", id, userID).First(&model).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "模型不存在", nil))
		return
	}

	var req struct {
		Name               string `json:"name"`
		CategoryID         uint   `json:"category_id"`
		ChannelID          uint   `json:"channel_id"`
		Function           string `json:"function"`
		Capabilities       string `json:"capabilities"`
		SupportReference   bool   `json:"support_reference"`
		MaxReferenceImages int    `json:"max_reference_images"`
		SupportedSizes     string `json:"supported_sizes"`
		SupportedDurations string `json:"supported_durations"`
		Params             string `json:"params"`
		MaxTokens          int    `json:"max_tokens"`
		Status             *int   `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.CategoryID > 0 {
		updates["category_id"] = req.CategoryID
	}
	if req.Function != "" {
		updates["function"] = normalizeModelFunction(req.Function)
	}
	fn := model.Function
	if v, ok := updates["function"].(string); ok {
		fn = v
	}
	updates["capabilities"] = normalizeModelCapabilities(fn, req.Capabilities)
	updates["support_reference"] = req.SupportReference
	if req.SupportReference && req.MaxReferenceImages < 1 {
		req.MaxReferenceImages = 1
	}
	if !req.SupportReference {
		req.MaxReferenceImages = 0
	}
	updates["max_reference_images"] = req.MaxReferenceImages
	updates["supported_sizes"] = strings.TrimSpace(req.SupportedSizes)
	updates["supported_durations"] = strings.TrimSpace(req.SupportedDurations)
	if req.ChannelID > 0 && req.ChannelID != model.ChannelID {
		var channel models.Channel
		if err := db.Where("id = ? AND zz_id = ?", req.ChannelID, userID).First(&channel).Error; err != nil {
			c.JSON(http.StatusOK, utils.Response(400, "请选择自己的渠道商", nil))
			return
		}
		updates["channel_id"] = req.ChannelID
		updates["api_url"] = channel.APIURL
		updates["api_key"] = channel.APIKey
	}
	updates["params"] = req.Params
	if req.MaxTokens > 0 {
		updates["max_tokens"] = clampMaxTokens(req.MaxTokens, 4096)
	}
	if req.Status != nil && (*req.Status == 0 || *req.Status == 1) {
		updates["status"] = *req.Status
	}
	db.Model(&model).Updates(updates)
	LogOperation(c, "custom_model", model.ID, "update", "站长更新自定义模型 %s", model.Name)
	model.APIKey = utils.MaskSecret(model.APIKey)
	c.JSON(http.StatusOK, utils.Response(200, "更新成功", model))
}

func (zc *ZZController) DeleteCustomModel(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	id := c.Param("id")
	if err := db.Where("id = ? AND zz_id = ?", id, userID).Delete(&models.CustomModel{}).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	LogOperation(c, "custom_model", 0, "delete", "站长删除自定义模型 ID:%s", id)
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (zc *ZZController) TestCustomModel(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var req struct {
		Mode      string `json:"mode"`
		Message   string `json:"message"`
		Prompt    string `json:"prompt"`
		Size      string `json:"size"`
		N         int    `json:"n"`
		MaxTokens int    `json:"max_tokens"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Message == "" {
		req.Message = "你好，请简单介绍一下你自己"
	}
	var model models.CustomModel
	if err := db.Where("id = ? AND zz_id = ?", id, userID).First(&model).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "模型不存在", nil))
		return
	}
	req.MaxTokens = clampMaxTokens(req.MaxTokens, model.MaxTokens)
	if model.Status != 1 {
		c.JSON(http.StatusOK, utils.Response(400, "模型已停用，不能请求", nil))
		return
	}
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	if zz.AuthVersion != "pro" {
		c.JSON(http.StatusOK, utils.Response(403, "免费版不支持模型测试", zc.buildPermissions(&zz)))
		return
	}
	if msg := zc.customModelUnavailableMsg(&zz); msg != "" {
		notifyMonthlyFeeIfNeeded(&zz)
		c.JSON(http.StatusOK, utils.Response(403, msg, zc.buildPermissions(&zz)))
		return
	}
	if req.Mode == "" {
		req.Mode = functionToMode(model.Function)
	}
	if req.Mode == utils.CapabilityImageGeneration && req.Prompt == "" {
		req.Prompt = req.Message
	}
	if req.Mode == utils.CapabilityVideoGeneration && req.Prompt == "" {
		req.Prompt = req.Message
	}
	if req.N <= 0 {
		req.N = 1
	}
	needTokens := int64(len([]rune(req.Message)) + req.MaxTokens)
	if req.Mode == utils.CapabilityImageGeneration {
		needTokens = int64(len([]rune(req.Prompt)))
	}
	if req.Mode == utils.CapabilityVideoGeneration {
		needTokens = int64(len([]rune(req.Prompt)))
	}
	if req.Mode == utils.CapabilityChat && zz.ChatTokens < needTokens {
		msg := fmt.Sprintf("聊天Token不足，预计需要%d，请充值", needTokens)
		notifyQuotaIfNeeded(&zz, msg)
		c.JSON(http.StatusOK, utils.Response(400, msg, nil))
		return
	}
	if req.Mode == utils.CapabilityImageGeneration && zz.ImageCount < int64(req.N) {
		notifyQuotaIfNeeded(&zz, "图片次数不足，请充值")
		c.JSON(http.StatusOK, utils.Response(400, "图片次数不足，请充值", nil))
		return
	}
	if req.Mode == utils.CapabilityImageGeneration && zz.ChatTokens < needTokens {
		msg := fmt.Sprintf("图片提示词Token不足，预计需要%d，请充值", needTokens)
		notifyQuotaIfNeeded(&zz, msg)
		c.JSON(http.StatusOK, utils.Response(400, msg, nil))
		return
	}
	if req.Mode == utils.CapabilityVideoGeneration && zz.VideoCount < 1 {
		notifyQuotaIfNeeded(&zz, "视频次数不足，请充值")
		c.JSON(http.StatusOK, utils.Response(400, "视频次数不足，请充值", nil))
		return
	}
	if req.Mode == utils.CapabilityVideoGeneration && zz.ChatTokens < needTokens {
		msg := fmt.Sprintf("视频提示词Token不足，预计需要%d，请充值", needTokens)
		notifyQuotaIfNeeded(&zz, msg)
		c.JSON(http.StatusOK, utils.Response(400, msg, nil))
		return
	}
	timeout := modelTestTimeout(req.Mode, 30)
	channelLimit := 10
	if model.ChannelID > 0 {
		var channel models.Channel
		if err := db.Where("id = ? AND zz_id = ?", model.ChannelID, userID).First(&channel).Error; err != nil {
			c.JSON(http.StatusOK, utils.Response(400, "渠道不存在", nil))
			return
		}
		if channel.Status != 1 {
			c.JSON(http.StatusOK, utils.Response(400, "渠道已停用", nil))
			return
		}
		model.APIURL = channel.APIURL
		model.APIKey = channel.APIKey
		timeout = modelTestTimeout(req.Mode, channel.Timeout)
		channelLimit = channel.MaxConcurrency
	}
	if req.Mode == utils.CapabilityChat && c.GetHeader("Accept") == "text/event-stream" {
		zc.streamCustomModelTest(c, userID, &model, req.Message, req.MaxTokens, timeout)
		return
	}

	svc := &services.ChannelService{}
	var result *services.TestResult
	chargeCategory := normalizeModelFunction(model.Function)
	started := time.Now()
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: userID, Source: "custom", Function: chargeCategory, ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: req.Prompt + req.Message, RequestBody: req})
	accepted, runErr := services.TryRunZZLimited(db, userID, func() error {
		channelAccepted, channelErr := services.TryRunChannelLimited(db, model.ChannelID, channelLimit, func() error {
			if req.Mode == utils.CapabilityImageGeneration {
				result = svc.ImageModel(model.APIURL, model.APIKey, model.ModelName, req.Prompt, req.N, req.Size, timeout)
				chargeCategory = "image"
			} else if req.Mode == utils.CapabilityVideoGeneration {
				result = svc.VideoModel(model.APIURL, model.APIKey, model.ModelName, req.Prompt, timeout)
				chargeCategory = "video"
			} else {
				result = svc.ChatModel(model.APIURL, model.APIKey, model.ModelName, req.Message, req.MaxTokens, timeout)
				chargeCategory = "chat"
			}
			return nil
		})
		if !channelAccepted {
			return channelErr
		}
		return channelErr
	})
	if !accepted || runErr != nil {
		msg := "当前模型调用繁忙，请稍后重试"
		if runErr != nil {
			msg = runErr.Error()
		}
		_ = services.FailModelTaskLog(db, taskLog, msg)
		c.JSON(http.StatusOK, utils.Response(429, msg, nil))
		return
	}
	recordChannelCall(model.ChannelID, "", model.APIURL, result.Success, result.Message, started)
	if result.Success {
		chargeCategory = chargeCategoryFromResult(result, chargeCategory)
		if err := services.NewBillingService(db).ChargeZZCustomUsageAndFinishTask(taskLog.ID, chargeCategory, result); err != nil {
			_ = services.FailModelTaskLog(db, taskLog, "测试成功但扣费失败: "+err.Error())
			c.JSON(http.StatusOK, utils.Response(400, "测试成功但扣费失败: "+err.Error(), nil))
			return
		}
		db.Model(&model).Updates(map[string]interface{}{
			"total_calls": gorm.Expr("total_calls + ?", 1),
			"total_cost":  gorm.Expr("total_cost + ?", result.Cost),
		})
		result.Message += "，已扣除对应额度"
	} else {
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
	}
	LogOperation(c, "custom_model", model.ID, "test", "站长测试自定义模型 %s，结果:%v", model.Name, result.Success)

	c.JSON(http.StatusOK, utils.Response(200, "测试完成", result))
}

func (zc *ZZController) streamCustomModelTest(c *gin.Context, userID uint, model *models.CustomModel, message string, maxTokens int, timeout int) {
	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	if !ok {
		c.JSON(http.StatusOK, utils.Response(500, "当前环境不支持流式输出", nil))
		return
	}
	started := time.Now()
	channelLimit := 10
	if model.ChannelID > 0 {
		var channel models.Channel
		if db.First(&channel, model.ChannelID).Error == nil && channel.MaxConcurrency > 0 {
			channelLimit = channel.MaxConcurrency
		}
	}
	var result *services.TestResult
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: userID, Source: "custom", Function: "chat", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: message, RequestBody: map[string]interface{}{"message": message, "max_tokens": maxTokens}})
	accepted, runErr := services.TryRunZZLimited(db, userID, func() error {
		channelAccepted, channelErr := services.TryRunChannelLimited(db, model.ChannelID, channelLimit, func() error {
			result = (&services.ChannelService{}).ChatModelStream(model.APIURL, model.APIKey, model.ModelName, message, maxTokens, timeout, func(line string) {
				_, _ = w.Write([]byte(line + "\n\n"))
				flusher.Flush()
			})
			return nil
		})
		if !channelAccepted {
			return channelErr
		}
		return channelErr
	})
	if !accepted || runErr != nil {
		msg := "当前模型调用繁忙，请稍后重试"
		if runErr != nil {
			msg = runErr.Error()
		}
		_ = services.FailModelTaskLog(db, taskLog, msg)
		_, _ = w.Write([]byte("event: error\ndata: " + msg + "\n\n"))
		flusher.Flush()
		return
	}
	recordChannelCall(model.ChannelID, "", model.APIURL, result.Success, result.Message, started)
	if result.Success {
		category := chargeCategoryFromResult(result, "chat")
		if err := services.NewBillingService(db).ChargeZZCustomUsageAndFinishTask(taskLog.ID, category, result); err != nil {
			_ = services.FailModelTaskLog(db, taskLog, "测试成功但扣费失败: "+err.Error())
			_, _ = w.Write([]byte("event: billing_error\ndata: " + err.Error() + "\n\n"))
			flusher.Flush()
			return
		}
		db.Model(model).Updates(map[string]interface{}{"total_calls": gorm.Expr("total_calls + ?", 1), "total_cost": gorm.Expr("total_cost + ?", result.Cost)})
	} else {
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
	}
	summary, _ := json.Marshal(result)
	_, _ = w.Write([]byte("event: ai_cloud_done\ndata: " + string(summary) + "\n\n"))
	flusher.Flush()
}

func (zc *ZZController) OfficialModels(c *gin.Context) {
	var list []models.Model
	db.Where("status = 1").Preload("Category").Find(&list)

	type OfficialModelInfo struct {
		ID                 uint    `json:"id"`
		Name               string  `json:"name"`
		ModelName          string  `json:"model_name"`
		Function           string  `json:"function"`
		Category           string  `json:"category"`
		Description        string  `json:"description"`
		InputPrice         float64 `json:"input_price"`
		OutputPrice        float64 `json:"output_price"`
		CachePrice         float64 `json:"cache_price"`
		ImagePrice         float64 `json:"image_price"`
		VideoPrice         float64 `json:"video_price"`
		PriceType          string  `json:"price_type"`
		Capabilities       string  `json:"capabilities"`
		SupportReference   bool    `json:"support_reference"`
		MaxReferenceImages int     `json:"max_reference_images"`
		SupportedSizes     string  `json:"supported_sizes"`
		SupportedDurations string  `json:"supported_durations"`
	}

	var result []OfficialModelInfo
	for _, m := range list {
		catName := ""
		if m.Category != nil {
			catName = m.Category.Name
		}
		result = append(result, OfficialModelInfo{
			ID:                 m.ID,
			Name:               m.Name,
			ModelName:          m.ModelName,
			Function:           normalizeModelFunction(m.Function),
			Category:           catName,
			Description:        m.Description,
			InputPrice:         m.InputPrice,
			OutputPrice:        m.OutputPrice,
			CachePrice:         m.CachePrice,
			ImagePrice:         m.ImagePrice,
			VideoPrice:         m.VideoPrice,
			PriceType:          modelPriceType(m.InputPrice, m.OutputPrice, m.CachePrice, m.ImagePrice, m.VideoPrice),
			Capabilities:       m.Capabilities,
			SupportReference:   m.SupportReference,
			MaxReferenceImages: m.MaxReferenceImages,
			SupportedSizes:     m.SupportedSizes,
			SupportedDurations: m.SupportedDurations,
		})
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", result))
}

func (zc *ZZController) ImageTasks(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	var tasks []models.ImageGenerationTask
	db.Where("zz_id = ?", userID).Order("id DESC").Limit(50).Find(&tasks)
	c.JSON(http.StatusOK, utils.Response(200, "success", tasks))
}

func (zc *ZZController) ImageTaskDetail(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	var task models.ImageGenerationTask
	if err := db.Where("id = ? AND zz_id = ?", c.Param("id"), userID).First(&task).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "任务不存在", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", task))
}

func (zc *ZZController) DeleteImageTask(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	if err := db.Where("id = ? AND zz_id = ?", c.Param("id"), userID).Delete(&models.ImageGenerationTask{}).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (zc *ZZController) CreateImageTask(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	c.JSON(http.StatusOK, utils.Response(410, "旧图片任务接口已停用，请使用统一模型任务接口", nil))
	return

	userID := c.GetUint("user_id")
	var req struct {
		Source  string `json:"source"`
		ModelID uint   `json:"model_id"`
		Prompt  string `json:"prompt" binding:"required"`
		Size    string `json:"size"`
		N       int    `json:"n"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if req.Source != "custom" {
		req.Source = "official"
	}
	if req.N <= 0 {
		req.N = 1
	}
	if req.Size == "" {
		req.Size = "1024x1024"
	}
	modelName, errMsg := zc.validateImageTaskRequest(userID, req.Source, req.ModelID, req.Prompt, req.N)
	if errMsg != "" {
		c.JSON(http.StatusOK, utils.Response(400, errMsg, nil))
		return
	}
	task := models.ImageGenerationTask{ZZID: userID, Source: req.Source, ModelID: req.ModelID, ModelName: modelName, Prompt: req.Prompt, Size: req.Size, N: req.N, Status: "queued", Progress: 5}
	if err := db.Create(&task).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "创建任务失败", nil))
		return
	}
	go zc.runImageTask(task.ID)
	c.JSON(http.StatusOK, utils.Response(200, "任务已创建", task))
}

func (zc *ZZController) validateImageTaskRequest(userID uint, source string, modelID uint, prompt string, n int) (string, string) {
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		return "", "站长不存在"
	}
	if source == "custom" {
		if msg := zc.customModelUnavailableMsg(&zz); msg != "" {
			notifyMonthlyFeeIfNeeded(&zz)
			return "", msg
		}
		var model models.CustomModel
		if err := db.Where("id = ? AND zz_id = ?", modelID, userID).First(&model).Error; err != nil {
			return "", "模型不存在"
		}
		if model.Status != 1 {
			return "", "模型已停用，不能请求"
		}
		needTokens := int64(len([]rune(prompt)))
		if zz.ImageCount < int64(n) {
			notifyQuotaIfNeeded(&zz, "图片次数不足，请充值")
			return "", "图片次数不足，请充值"
		}
		if zz.ChatTokens < needTokens {
			msg := fmt.Sprintf("图片提示词Token不足，预计需要%d，请充值", needTokens)
			notifyQuotaIfNeeded(&zz, msg)
			return "", msg
		}
		return model.ModelName, ""
	}
	if zz.AuthVersion != "pro" {
		return "", "免费版不支持模型测试"
	}
	var model models.Model
	if err := db.First(&model, modelID).Error; err != nil {
		return "", "模型不存在"
	}
	estimatedCost := estimateOfficialCost(&model, "image", int64(len([]rune(prompt))), 0, 0)
	if n > 1 {
		estimatedCost += float64(n-1) * model.ImagePrice
	}
	if zz.Balance < estimatedCost {
		msg := fmt.Sprintf("余额不足，预计至少需要%.6f元，请充值", estimatedCost)
		notifyBalanceIfNeeded(&zz, msg)
		return "", msg
	}
	return model.ModelName, ""
}

func (zc *ZZController) runImageTask(taskID uint) {
	var task models.ImageGenerationTask
	if err := db.First(&task, taskID).Error; err != nil {
		return
	}
	db.Model(&task).Updates(map[string]interface{}{"status": "running", "progress": 20})
	if task.Source == "custom" {
		zc.runCustomImageTask(&task)
	} else {
		zc.runOfficialImageTask(&task)
	}
}

func (zc *ZZController) runCustomImageTask(task *models.ImageGenerationTask) {
	var model models.CustomModel
	if err := db.Where("id = ? AND zz_id = ?", task.ModelID, task.ZZID).First(&model).Error; err != nil {
		zc.failImageTask(task.ID, "模型不存在")
		return
	}
	if model.Status != 1 {
		zc.failImageTask(task.ID, "模型已停用，不能请求")
		return
	}
	timeout := modelTestTimeout(utils.CapabilityImageGeneration, 30)
	if model.ChannelID > 0 {
		var channel models.Channel
		if err := db.Where("id = ? AND zz_id = ?", model.ChannelID, task.ZZID).First(&channel).Error; err != nil {
			zc.failImageTask(task.ID, "渠道不存在")
			return
		}
		model.APIURL = channel.APIURL
		model.APIKey = channel.APIKey
		timeout = modelTestTimeout(utils.CapabilityImageGeneration, channel.Timeout)
	}
	db.Model(task).Update("progress", 45)
	started := time.Now()
	result := (&services.ChannelService{}).ImageModel(model.APIURL, model.APIKey, model.ModelName, task.Prompt, task.N, task.Size, timeout)
	recordChannelCall(model.ChannelID, "", model.APIURL, result.Success, result.Message, started)
	if !result.Success {
		zc.failImageTaskWithResult(task.ID, result)
		return
	}
	db.Model(task).Update("progress", 75)
	if err := services.NewBillingService(db).ChargeZZUsage(task.ZZID, chargeCategoryFromResult(result, "image"), model.ModelName, model.ID, result.InputTokens, result.OutputTokens, result.CacheTokens, result.ImageCount, result.Cost); err != nil {
		zc.failImageTask(task.ID, "生成成功但扣费失败: "+err.Error())
		return
	}
	db.Model(&model).Updates(map[string]interface{}{"total_calls": gorm.Expr("total_calls + ?", 1), "total_cost": gorm.Expr("total_cost + ?", result.Cost)})
	zc.completeImageTask(task.ID, result)
}

func (zc *ZZController) runOfficialImageTask(task *models.ImageGenerationTask) {
	var zz models.ZhanZhang
	if err := db.First(&zz, task.ZZID).Error; err != nil {
		zc.failImageTask(task.ID, "站长不存在")
		return
	}
	var model models.Model
	if err := db.Preload("Channel").First(&model, task.ModelID).Error; err != nil {
		zc.failImageTask(task.ID, "模型不存在")
		return
	}
	if model.Channel == nil {
		zc.failImageTask(task.ID, "模型未关联渠道")
		return
	}
	if model.Status != 1 {
		zc.failImageTask(task.ID, "模型已下架，不能请求")
		return
	}
	if zz.Balance <= 0 {
		zc.failImageTask(task.ID, "余额不足，请充值后使用")
		return
	}
	estimatedCost := estimateOfficialCost(&model, "image", int64(len([]rune(task.Prompt))), 0, 0) + float64(task.N-1)*model.ImagePrice
	reserved := estimatedCost
	if reserved == 0 {
		reserved = 0.000001
	}
	billing := services.NewBillingService(db)
	if err := billing.ReserveZZBalance(task.ZZID, reserved); err != nil {
		zc.failImageTask(task.ID, err.Error())
		return
	}
	db.Model(task).Update("progress", 45)
	started := time.Now()
	result := (&services.ChannelService{}).ImageModel(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, task.Prompt, task.N, task.Size, modelTestTimeout(utils.CapabilityImageGeneration, model.Channel.Timeout))
	recordChannelCall(model.ChannelID, model.Channel.Name, model.Channel.APIURL, result.Success, result.Message, started)
	if !result.Success {
		billing.RefundZZBalance(task.ZZID, reserved)
		zc.failImageTaskWithResult(task.ID, result)
		return
	}
	db.Model(task).Update("progress", 75)
	category := chargeCategoryFromResult(result, "image")
	cost := calculateOfficialTestCost(&model, result, category)
	result.Cost = cost
	if err := billing.FinalizeZZBalance(task.ZZID, reserved, cost, category, model.ModelName, model.ID, result.InputTokens, result.OutputTokens, result.CacheTokens); err != nil {
		zc.failImageTask(task.ID, "生成成功但扣费失败: "+err.Error())
		return
	}
	db.Model(&model).Updates(map[string]interface{}{"total_calls": gorm.Expr("total_calls + ?", 1), "total_tokens": gorm.Expr("total_tokens + ?", result.InputTokens+result.OutputTokens+result.CacheTokens), "total_cost": gorm.Expr("total_cost + ?", cost)})
	zc.completeImageTask(task.ID, result)
}

func (zc *ZZController) completeImageTask(taskID uint, result *services.TestResult) {
	images, _ := json.Marshal(result.Images)
	videos, _ := json.Marshal(result.Videos)
	db.Model(&models.ImageGenerationTask{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"status":       "succeeded",
		"progress":     100,
		"images":       string(images),
		"videos":       string(videos),
		"raw_response": result.RawResponse,
		"cost":         result.Cost,
	})
}

func (zc *ZZController) failImageTask(taskID uint, msg string) {
	db.Model(&models.ImageGenerationTask{}).Where("id = ?", taskID).Updates(map[string]interface{}{"status": "failed", "progress": 100, "error_msg": msg})
}

func (zc *ZZController) failImageTaskWithResult(taskID uint, result *services.TestResult) {
	msg := "生成失败"
	if result != nil && result.Message != "" {
		msg = result.Message
	}
	updates := map[string]interface{}{"status": "failed", "progress": 100, "error_msg": msg}
	if result != nil {
		updates["raw_response"] = result.RawResponse
	}
	db.Model(&models.ImageGenerationTask{}).Where("id = ?", taskID).Updates(updates)
}

func (zc *ZZController) Bills(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	view := c.DefaultQuery("view", "token")
	if view == "balance" {
		var logs []models.BalanceLog
		var total int64
		query := db.Model(&models.BalanceLog{}).Where("zz_id = ?", userID).Where("action IN ?", []string{"admin_adjust", "admin_set", "daily_gift", "quota_add", "balance_add", "package_add", "monthly_open", "auth_upgrade", "recharge_paid", "balance_pay"})
		action := c.Query("action")
		if action != "" {
			query = query.Where("action = ?", action)
		}
		if startDate != "" {
			query = query.Where("created_at >= ?", startDate+" 00:00:00")
		}
		if endDate != "" {
			query = query.Where("created_at <= ?", endDate+" 23:59:59")
		}
		query.Count(&total)
		query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)
		c.JSON(http.StatusOK, utils.PageResponse(200, "success", logs, total))
		return
	}

	var logs []models.TokenLog
	var total int64
	query := db.Model(&models.TokenLog{}).Where("zz_id = ?", userID)
	modelSource := c.Query("model_source")
	if modelSource != "" {
		query = query.Where("model_source = ?", modelSource)
	}
	if startDate != "" {
		query = query.Where("created_at >= ?", startDate+" 00:00:00")
	}
	if endDate != "" {
		query = query.Where("created_at <= ?", endDate+" 23:59:59")
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", logs, total))
}

func (zc *ZZController) ZZOperationLogs(c *gin.Context) {
	userID := c.GetUint("user_id")
	username := c.GetString("username")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var logs []models.OperationLog
	var total int64
	query := db.Model(&models.OperationLog{}).Where("operator_id = ? AND operator = ?", userID, username)
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", logs, total))
}

func (zc *ZZController) AILogs(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	logType := strings.TrimSpace(c.Query("type"))
	status := strings.TrimSpace(c.Query("status"))
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	type aiLogRow struct {
		ID              uint      `json:"id"`
		TaskNo          string    `json:"task_no"`
		Type            string    `json:"type"`
		ModelName       string    `json:"model_name"`
		Status          string    `json:"status"`
		Progress        int       `json:"progress"`
		Cost            float64   `json:"cost"`
		InputTokens     int64     `json:"input_tokens"`
		OutputTokens    int64     `json:"output_tokens"`
		CacheTokens     int64     `json:"cache_tokens"`
		ImageCount      int64     `json:"image_count"`
		VideoCount      int64     `json:"video_count"`
		DurationSeconds int64     `json:"duration_seconds"`
		IP              string    `json:"ip"`
		UserAgent       string    `json:"user_agent"`
		ErrorMsg        string    `json:"error_msg"`
		CreatedAt       time.Time `json:"created_at"`
	}
	var tasks []models.ModelTaskLog
	total := int64(0)
	q := db.Model(&models.ModelTaskLog{}).Where("zz_id = ? AND function IN ?", userID, []string{"chat", "image", "video"})
	if logType != "" {
		q = q.Where("function = ?", logType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if startDate != "" {
		q = q.Where("created_at >= ?", startDate+" 00:00:00")
	}
	if endDate != "" {
		q = q.Where("created_at <= ?", endDate+" 23:59:59")
	}
	q.Count(&total)
	q.Select("id, task_no, function, model_name, status, progress, cost, input_tokens, output_tokens, cache_tokens, image_count, video_count, error_msg, request_body, started_at, finished_at, created_at").Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&tasks)
	rows := make([]aiLogRow, 0, len(tasks))
	for _, item := range tasks {
		duration := int64(0)
		if item.StartedAt != nil && item.FinishedAt != nil {
			duration = int64(item.FinishedAt.Sub(*item.StartedAt).Seconds())
		}
		ip, ua := requestMetaFromTask(item.RequestBody)
		rows = append(rows, aiLogRow{ID: item.ID, TaskNo: item.TaskNo, Type: item.Function, ModelName: item.ModelName, Status: item.Status, Progress: item.Progress, Cost: item.Cost, InputTokens: item.InputTokens, OutputTokens: item.OutputTokens, CacheTokens: item.CacheTokens, ImageCount: item.ImageCount, VideoCount: item.VideoCount, DurationSeconds: duration, IP: ip, UserAgent: ua, ErrorMsg: truncateRunes(sanitizeUpstreamMessage(item.ErrorMsg), 160), CreatedAt: item.CreatedAt})
	}
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", rows, total))
}

func requestMetaFromTask(raw string) (string, string) {
	var data map[string]interface{}
	if json.Unmarshal([]byte(raw), &data) != nil {
		return "", ""
	}
	ip := ""
	ua := ""
	for _, key := range []string{"ip", "client_ip", "server_ip"} {
		if s, ok := data[key].(string); ok && s != "" {
			ip = s
			break
		}
	}
	for _, key := range []string{"user_agent", "userAgent", "ua"} {
		if s, ok := data[key].(string); ok && s != "" {
			ua = s
			break
		}
	}
	return ip, ua
}

func (zc *ZZController) DeleteBill(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	result := db.Where("id = ? AND zz_id = ?", id, userID).Delete(&models.TokenLog{})
	if result.Error != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	if result.RowsAffected == 0 {
		result = db.Where("id = ? AND zz_id = ?", id, userID).Delete(&models.BalanceLog{})
		if result.Error != nil {
			c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
			return
		}
	}
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (zc *ZZController) DeleteZZOperationLog(c *gin.Context) {
	userID := c.GetUint("user_id")
	username := c.GetString("username")
	id := c.Param("id")
	if err := db.Where("id = ? AND operator_id = ? AND operator = ?", id, userID, username).Delete(&models.OperationLog{}).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (zc *ZZController) RegenerateApiKey(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	newKey := utils.GenerateAPIKey()
	db.Model(&zz).Update("api_key", newKey)
	c.JSON(http.StatusOK, utils.Response(200, "生成成功", gin.H{"api_key": newKey}))
}

func (zc *ZZController) RequestDomainChange(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	var req struct {
		NewDomain string `json:"new_domain" binding:"required"`
		EmailCode string `json:"email_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	now := time.Now()
	limit := getConfigInt("domain_change_limit", 3)
	if limit < 0 {
		limit = 0
	}
	if zz.Email == "" {
		c.JSON(http.StatusOK, utils.Response(400, "请先绑定邮箱", nil))
		return
	}
	if !verifyDomainEmailCode(zz.Email, req.EmailCode) {
		c.JSON(http.StatusOK, utils.Response(400, "邮箱验证码错误或已过期", nil))
		return
	}

	left := limit
	if zz.DomainChangeTime != nil && zz.DomainChangeTime.Month() == now.Month() && zz.DomainChangeTime.Year() == now.Year() {
		left = zz.DomainChangeLeft
		if left <= 0 {
			c.JSON(http.StatusOK, utils.Response(400, "本月修改次数已用完", nil))
			return
		}
	}
	if limit <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "本月修改次数已用完", nil))
		return
	}
	newDomain := normalizeDomain(req.NewDomain)
	if newDomain == "" {
		c.JSON(http.StatusOK, utils.Response(400, "新域名无效", nil))
		return
	}
	left--

	db.Model(&zz).Updates(map[string]interface{}{
		"domain":             newDomain,
		"domain_change_left": left,
		"domain_change_time": now,
	})

	db.Create(&models.DomainChangeLog{
		ZZID:      userID,
		OldDomain: zz.Domain,
		NewDomain: newDomain,
		Status:    1,
	})

	c.JSON(http.StatusOK, utils.Response(200, "域名修改成功", gin.H{
		"domain":      newDomain,
		"change_left": left,
	}))
}

func (zc *ZZController) SendDomainEmailCode(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	if zz.Email == "" {
		c.JSON(http.StatusOK, utils.Response(400, "请先绑定邮箱", nil))
		return
	}
	code := fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	if err := sendSMTPMail(zz.Email, "AI Cloud 域名修改验证码", "您的域名修改验证码是: "+code+"，10分钟内有效。如非本人操作，请忽略。"); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "验证码发送失败: "+err.Error(), nil))
		return
	}
	storeDomainEmailCode(zz.Email, code)
	c.JSON(http.StatusOK, utils.Response(200, "验证码已发送", nil))
}

func (zc *ZZController) DomainChangeRecords(c *gin.Context) {
	userID := c.GetUint("user_id")
	var logs []models.DomainChangeLog
	db.Where("zz_id = ?", userID).Order("id DESC").Limit(20).Find(&logs)
	c.JSON(http.StatusOK, utils.Response(200, "success", logs))
}

func (zc *ZZController) CheckMonthlyFee(c *gin.Context) {
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	db.First(&zz, userID)

	perms := zc.buildPermissions(&zz)
	paid := perms["monthly_fee_paid_active"] == true
	active := perms["monthly_fee_active"] == true
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"monthly_fee_paid":     paid,
		"monthly_fee_exp":      zz.MonthlyFeeExp,
		"monthly_fee_active":   active,
		"monthly_fee_paused":   perms["monthly_fee_paused"],
		"can_use_custom_model": active,
		"notice": func() string {
			if perms["monthly_fee_paused"] == true {
				return "授权已到期，月租权益暂停使用，续费授权后恢复。"
			}
			return getConfigValue("custom_model_expired_notice", "自定义会员已到期，请续费后继续使用自定义模型功能。")
		}(),
	}))
}

func (zc *ZZController) ZZChannels(c *gin.Context) {
	userID := c.GetUint("user_id")
	var list []models.Channel
	db.Where("zz_id = ?", userID).Find(&list)

	type ZZChannel struct {
		ID            uint    `json:"id"`
		Name          string  `json:"name"`
		APIURL        string  `json:"api_url"`
		ConnectStatus int     `json:"connect_status"`
		ConnectMsg    string  `json:"connect_msg"`
		Status        int     `json:"status"`
		ModelCount    int64   `json:"model_count"`
		TotalCalls    int64   `json:"total_calls"`
		SuccessCalls  int64   `json:"success_calls"`
		SuccessRate   float64 `json:"success_rate"`
		IsOwn         bool    `json:"is_own"`
	}

	var zz models.ZhanZhang
	db.First(&zz, userID)
	perms := zc.buildPermissions(&zz)
	monthlyActive := perms["monthly_fee_active"] == true
	monthlyPaused := perms["monthly_fee_paused"] == true
	var result []ZZChannel
	for _, ch := range list {
		var count int64
		db.Model(&models.CustomModel{}).Where("channel_id = ? AND zz_id = ?", ch.ID, userID).Count(&count)
		connectStatus := ch.ConnectStatus
		connectMsg := ch.ConnectMsg
		status := ch.Status
		if !monthlyActive {
			connectStatus = 2
			if monthlyPaused {
				connectMsg = "授权已到期，月租暂停使用"
			} else {
				connectMsg = "月租已到期，渠道已停用"
			}
			status = 0
		}
		result = append(result, ZZChannel{
			ID:            ch.ID,
			Name:          ch.Name,
			APIURL:        ch.APIURL,
			ConnectStatus: connectStatus,
			ConnectMsg:    connectMsg,
			Status:        status,
			ModelCount:    count,
			TotalCalls:    ch.TotalCalls,
			SuccessCalls:  ch.SuccessCalls,
			SuccessRate:   ch.SuccessRate,
			IsOwn:         ch.ZZID == userID,
		})
	}
	if len(result) == 0 {
		result = []ZZChannel{}
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", result))
}

func (zc *ZZController) ZZPullModels(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	channelID := c.Param("id")
	var channel models.Channel
	if err := db.Where("id = ? AND zz_id = ?", channelID, userID).First(&channel).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "渠道不存在", nil))
		return
	}

	svc := &services.ChannelService{}
	models, err := svc.FetchModels(channel.APIURL, channel.APIKey, channel.Timeout)
	if err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "拉取失败: "+err.Error(), nil))
		return
	}

	var result []map[string]interface{}
	for _, m := range models {
		result = append(result, map[string]interface{}{
			"id":       m.ID,
			"object":   m.Object,
			"owned_by": m.OwnedBy,
		})
	}
	c.JSON(http.StatusOK, utils.Response(200, "拉取成功", result))
}

func (zc *ZZController) CreateZZChannel(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	var req struct {
		Name   string `json:"name" binding:"required"`
		APIURL string `json:"api_url" binding:"required"`
		APIKey string `json:"api_key" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "请填写完整参数", nil))
		return
	}

	channel := models.Channel{
		ZZID:           userID,
		Name:           req.Name,
		APIURL:         req.APIURL,
		APIKey:         req.APIKey,
		Timeout:        30,
		MaxConcurrency: 10,
		LoadWeight:     100,
		Status:         1,
	}
	if err := db.Create(&channel).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "添加失败: "+err.Error(), nil))
		return
	}
	LogOperation(c, "channel", channel.ID, "create", "站长添加渠道 %s", channel.Name)

	go func(channelID uint) {
		var ch models.Channel
		if db.First(&ch, channelID).Error != nil {
			return
		}
		svc := &services.ChannelService{}
		started := time.Now()
		result := svc.TestConnection(ch.APIURL, ch.APIKey, ch.Timeout)
		recordChannelCall(ch.ID, ch.Name, ch.APIURL, result.Success, result.Message, started)
		connectStatus := 0
		if result.Success {
			connectStatus = 1
		}
		db.Model(&ch).Updates(map[string]interface{}{
			"connect_status": connectStatus,
			"connect_msg":    result.Message,
		})
	}(channel.ID)

	channel.APIKey = utils.MaskSecret(channel.APIKey)
	c.JSON(http.StatusOK, utils.Response(200, "添加成功", channel))
}

func (zc *ZZController) DeleteZZChannel(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var ch models.Channel
	if db.Where("id = ? AND zz_id = ?", id, userID).First(&ch).Error != nil {
		c.JSON(http.StatusOK, utils.Response(404, "渠道不存在", nil))
		return
	}
	db.Delete(&ch)
	LogOperation(c, "channel", ch.ID, "delete", "站长删除渠道 %s", ch.Name)
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (zc *ZZController) CheckCustomModelQuota(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var customModel models.CustomModel
	if err := db.Where("id = ? AND zz_id = ?", id, userID).First(&customModel).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "模型不存在", nil))
		return
	}

	var zz models.ZhanZhang
	db.First(&zz, userID)

	canUse := false
	msg := ""
	function := normalizeModelFunction(customModel.Function)

	if unavailable := zc.customModelUnavailableMsg(&zz); unavailable != "" {
		msg = unavailable
	} else if function == "chat" && zz.ChatTokens <= 0 {
		msg = "聊天Token额度不足"
	} else if function == "image" && zz.ImageCount <= 0 {
		msg = "图片生成次数不足"
	} else if function == "video" && zz.VideoCount <= 0 {
		msg = "视频生成次数不足"
	} else {
		canUse = true
		msg = "可用"
	}

	c.JSON(http.StatusOK, utils.Response(200, msg, gin.H{"can_use": canUse}))
}

func (zc *ZZController) TestOfficialModel(c *gin.Context) {
	if _, ok := zc.requirePro(c); !ok {
		return
	}
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var req struct {
		Mode      string `json:"mode"`
		Message   string `json:"message"`
		Prompt    string `json:"prompt"`
		Size      string `json:"size"`
		N         int    `json:"n"`
		MaxTokens int    `json:"max_tokens"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Message == "" {
		req.Message = "你好，请简单介绍一下你自己"
	}
	var model models.Model
	if err := db.Preload("Channel").First(&model, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "模型不存在", nil))
		return
	}
	req.MaxTokens = clampMaxTokens(req.MaxTokens, model.MaxTokens)
	if model.Status != 1 {
		c.JSON(http.StatusOK, utils.Response(400, "模型已下架，不能请求", nil))
		return
	}
	if model.Channel == nil {
		c.JSON(http.StatusOK, utils.Response(400, "模型未关联渠道", nil))
		return
	}
	if model.Channel.Status != 1 {
		c.JSON(http.StatusOK, utils.Response(400, "模型渠道已停用", nil))
		return
	}
	var zz models.ZhanZhang
	if err := db.First(&zz, userID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}
	if zz.AuthVersion != "pro" {
		c.JSON(http.StatusOK, utils.Response(403, "免费版不支持模型测试", zc.buildPermissions(&zz)))
		return
	}
	if req.Mode == "" {
		req.Mode = functionToMode(model.Function)
	}
	if req.Mode == utils.CapabilityImageGeneration && req.Prompt == "" {
		req.Prompt = req.Message
	}
	if req.Mode == utils.CapabilityVideoGeneration && req.Prompt == "" {
		req.Prompt = req.Message
	}
	if req.N <= 0 {
		req.N = 1
	}
	estimateInput := int64(len([]rune(req.Message)))
	estimateOutput := int64(req.MaxTokens)
	estimateCategory := "chat"
	if req.Mode == utils.CapabilityImageGeneration {
		estimateInput = int64(len([]rune(req.Prompt)))
		estimateOutput = 0
		estimateCategory = "image"
	} else if req.Mode == utils.CapabilityVideoGeneration {
		estimateInput = int64(len([]rune(req.Prompt)))
		estimateOutput = 0
		estimateCategory = "video"
	}
	estimatedCost := estimateOfficialCost(&model, estimateCategory, estimateInput, estimateOutput, 0)
	if req.Mode == utils.CapabilityImageGeneration && req.N > 1 {
		estimatedCost += float64(req.N-1) * model.ImagePrice
	}
	if zz.Balance <= 0 {
		msg := "余额不足，请充值后使用"
		notifyBalanceIfNeeded(&zz, msg)
		c.JSON(http.StatusOK, utils.Response(400, msg, nil))
		return
	}
	if zz.Balance < estimatedCost {
		msg := fmt.Sprintf("余额不足，预计至少需要%.6f元，请充值", estimatedCost)
		notifyBalanceIfNeeded(&zz, msg)
		c.JSON(http.StatusOK, utils.Response(400, msg, nil))
		return
	}
	if req.Mode == utils.CapabilityChat && c.GetHeader("Accept") == "text/event-stream" {
		zc.streamOfficialModelTest(c, userID, &model, req.Message, req.MaxTokens, estimatedCost)
		return
	}
	reserved := estimatedCost
	if reserved == 0 {
		reserved = 0.000001
	}
	billing := services.NewBillingService(db)
	if err := billing.ReserveZZBalance(userID, reserved); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, err.Error(), nil))
		return
	}
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: userID, Source: "official", Function: estimateCategory, ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: req.Prompt + req.Message, Reserved: reserved, RequestBody: req})
	if taskLog.ID == 0 {
		billing.RefundZZBalance(userID, reserved)
		c.JSON(http.StatusOK, utils.Response(500, taskLog.ErrorMsg, nil))
		return
	}
	svc := &services.ChannelService{}
	var result *services.TestResult
	chargeCategory := estimateCategory
	started := time.Now()
	accepted, runErr := services.TryRunZZLimited(db, userID, func() error {
		channelAccepted, channelErr := services.TryRunChannelLimited(db, model.ChannelID, model.Channel.MaxConcurrency, func() error {
			if req.Mode == utils.CapabilityImageGeneration {
				result = svc.ImageModel(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, req.Prompt, req.N, req.Size, modelTestTimeout(req.Mode, model.Channel.Timeout))
				chargeCategory = "image"
			} else if req.Mode == utils.CapabilityVideoGeneration {
				result = svc.VideoModel(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, req.Prompt, modelTestTimeout(req.Mode, model.Channel.Timeout))
				chargeCategory = "video"
			} else {
				result = svc.ChatModel(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, req.Message, req.MaxTokens, modelTestTimeout(req.Mode, model.Channel.Timeout))
				chargeCategory = "chat"
			}
			return nil
		})
		if !channelAccepted {
			return channelErr
		}
		return channelErr
	})
	if !accepted || runErr != nil {
		msg := "当前模型调用繁忙，请稍后重试"
		if runErr != nil {
			msg = runErr.Error()
		}
		_ = billing.RefundReservedTaskBalance(taskLog.ID, msg)
		_ = services.FailModelTaskLog(db, taskLog, msg)
		c.JSON(http.StatusOK, utils.Response(429, msg, nil))
		return
	}
	recordChannelCall(model.ChannelID, model.Channel.Name, model.Channel.APIURL, result.Success, result.Message, started)
	if result.Success {
		chargeCategory = chargeCategoryFromResult(result, chargeCategory)
		cost := calculateOfficialTestCost(&model, result, chargeCategory)
		result.Cost = cost
		if err := billing.FinalizeZZBalanceAndFinishChatTask(taskLog.ID, reserved, cost, chargeCategory, result); err != nil {
			_ = services.FailModelTaskLog(db, taskLog, "测试成功但扣费失败: "+err.Error())
			c.JSON(http.StatusOK, utils.Response(400, "测试成功但扣费失败: "+err.Error(), nil))
			return
		}
		db.Model(&model).Updates(map[string]interface{}{
			"total_calls":  gorm.Expr("total_calls + ?", 1),
			"total_tokens": gorm.Expr("total_tokens + ?", result.InputTokens+result.OutputTokens+result.CacheTokens),
			"total_cost":   gorm.Expr("total_cost + ?", cost),
		})
		result.Message += "，已扣除余额"
	} else {
		_ = billing.RefundReservedTaskBalance(taskLog.ID, safeResultMessage(result))
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
	}
	LogOperation(c, "official_model", model.ID, "test", "站长测试官方模型 %s，结果:%v，费用:%.6f", model.Name, result.Success, result.Cost)
	c.JSON(http.StatusOK, utils.Response(200, "测试完成", result))
}

func (zc *ZZController) streamOfficialModelTest(c *gin.Context, userID uint, model *models.Model, message string, maxTokens int, estimatedCost float64) {
	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	if !ok {
		c.JSON(http.StatusOK, utils.Response(500, "当前环境不支持流式输出", nil))
		return
	}
	billing := services.NewBillingService(db)
	reserved := estimatedCost
	if reserved == 0 {
		reserved = 0.000001
	}
	if err := billing.ReserveZZBalance(userID, reserved); err != nil {
		_, _ = w.Write([]byte("event: error\ndata: " + err.Error() + "\n\n"))
		flusher.Flush()
		return
	}
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{ZZID: userID, Source: "official", Function: "chat", ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: message, Reserved: reserved, RequestBody: map[string]interface{}{"message": message, "max_tokens": maxTokens}})
	if taskLog.ID == 0 {
		billing.RefundZZBalance(userID, reserved)
		_, _ = w.Write([]byte("event: error\ndata: " + taskLog.ErrorMsg + "\n\n"))
		flusher.Flush()
		return
	}
	started := time.Now()
	var result *services.TestResult
	accepted, runErr := services.TryRunZZLimited(db, userID, func() error {
		channelAccepted, channelErr := services.TryRunChannelLimited(db, model.ChannelID, model.Channel.MaxConcurrency, func() error {
			result = (&services.ChannelService{}).ChatModelStream(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, message, maxTokens, modelTestTimeout(utils.CapabilityChat, model.Channel.Timeout), func(line string) {
				_, _ = w.Write([]byte(line + "\n\n"))
				flusher.Flush()
			})
			return nil
		})
		if !channelAccepted {
			return channelErr
		}
		return channelErr
	})
	if !accepted || runErr != nil {
		msg := "当前模型调用繁忙，请稍后重试"
		if runErr != nil {
			msg = runErr.Error()
		}
		_ = billing.RefundReservedTaskBalance(taskLog.ID, msg)
		_ = services.FailModelTaskLog(db, taskLog, msg)
		_, _ = w.Write([]byte("event: error\ndata: " + msg + "\n\n"))
		flusher.Flush()
		return
	}
	recordChannelCall(model.ChannelID, model.Channel.Name, model.Channel.APIURL, result.Success, result.Message, started)
	if result.Success {
		category := chargeCategoryFromResult(result, "chat")
		cost := calculateOfficialTestCost(model, result, category)
		result.Cost = cost
		if err := billing.FinalizeZZBalanceAndFinishChatTask(taskLog.ID, reserved, cost, category, result); err != nil {
			_ = services.FailModelTaskLog(db, taskLog, "调用成功但扣费失败: "+err.Error())
			_, _ = w.Write([]byte("event: billing_error\ndata: " + err.Error() + "\n\n"))
			flusher.Flush()
			return
		}
		db.Model(model).Updates(map[string]interface{}{"total_calls": gorm.Expr("total_calls + ?", 1), "total_tokens": gorm.Expr("total_tokens + ?", result.InputTokens+result.OutputTokens+result.CacheTokens), "total_cost": gorm.Expr("total_cost + ?", cost)})
	} else {
		_ = billing.RefundReservedTaskBalance(taskLog.ID, safeResultMessage(result))
		_ = services.FinishModelTaskLog(db, taskLog, result, 0)
	}
	summary, _ := json.Marshal(result)
	_, _ = w.Write([]byte("event: ai_cloud_done\ndata: " + string(summary) + "\n\n"))
	flusher.Flush()
}

func chargeCategoryFromResult(result *services.TestResult, fallback string) string {
	if result.VideoCount > 0 || result.OutputType == "video" {
		return "video"
	}
	if result.ImageCount > 0 || result.OutputType == "image" {
		return "image"
	}
	return "chat"
}

func modelTestTimeout(mode string, configured int) int {
	if configured <= 0 {
		configured = 30
	}
	minTimeout := 180
	if mode == utils.CapabilityImageGeneration {
		minTimeout = 300
	} else if mode == utils.CapabilityVideoGeneration {
		minTimeout = 600
	}
	if configured < minTimeout {
		return minTimeout
	}
	return configured
}

func notifyMonthlyFeeIfNeeded(zz *models.ZhanZhang) {
	if zz == nil || zz.NotifyEmail != 1 || zz.NotifyMonthlyFee != 1 || zz.Email == "" {
		return
	}
	if zz.MonthlyFeePaid != 1 || zz.MonthlyFeeExp == nil {
		return
	}
	warnDays, _ := strconv.Atoi(getConfigValue("monthly_fee_warn_days", "3"))
	daysLeft := int(time.Until(*zz.MonthlyFeeExp).Hours() / 24)
	if time.Now().Before(*zz.MonthlyFeeExp) && daysLeft > warnDays {
		return
	}
	body := renderMailTemplate(getConfigValue("mail_tpl_monthly_fee", ""), map[string]string{
		"username":    zz.Username,
		"expire_time": zz.MonthlyFeeExp.Format("2006-01-02 15:04:05"),
		"days_left":   fmt.Sprintf("%d", daysLeft),
	})
	if err := sendSMTPMail(zz.Email, "月租到期提醒", body); err != nil {
		fmt.Printf("send monthly fee notify failed: %v\n", err)
	}
}

func notifyBalanceIfNeeded(zz *models.ZhanZhang, reason string) {
	if zz == nil || zz.NotifyEmail != 1 || zz.NotifyBalance != 1 || zz.Email == "" {
		return
	}
	threshold := getConfigFloat("balance_warn_threshold", 1)
	if zz.Balance > threshold && reason == "" {
		return
	}
	body := renderMailTemplate(getConfigValue("mail_tpl_balance", ""), map[string]string{
		"username":  zz.Username,
		"balance":   fmt.Sprintf("%.6f", zz.Balance),
		"threshold": fmt.Sprintf("%.6f", threshold),
		"reason":    reason,
	})
	if err := sendSMTPMail(zz.Email, "余额不足提醒", body); err != nil {
		fmt.Printf("send balance notify failed: %v\n", err)
	}
}

func notifyQuotaIfNeeded(zz *models.ZhanZhang, reason string) {
	if zz == nil || zz.NotifyEmail != 1 || zz.NotifyQuota != 1 || zz.Email == "" {
		return
	}
	chatThreshold := getConfigInt64("chat_token_warn_threshold", 1000)
	imageThreshold := getConfigInt64("image_count_warn_threshold", 1)
	videoThreshold := getConfigInt64("video_count_warn_threshold", 1)
	if reason == "" && zz.ChatTokens > chatThreshold && zz.ImageCount > imageThreshold && zz.VideoCount > videoThreshold {
		return
	}
	body := renderMailTemplate(getConfigValue("mail_tpl_quota", ""), map[string]string{
		"username":        zz.Username,
		"chat_tokens":     fmt.Sprintf("%d", zz.ChatTokens),
		"image_count":     fmt.Sprintf("%d", zz.ImageCount),
		"video_count":     fmt.Sprintf("%d", zz.VideoCount),
		"chat_threshold":  fmt.Sprintf("%d", chatThreshold),
		"image_threshold": fmt.Sprintf("%d", imageThreshold),
		"video_threshold": fmt.Sprintf("%d", videoThreshold),
		"reason":          reason,
	})
	if err := sendSMTPMail(zz.Email, "额度不足提醒", body); err != nil {
		fmt.Printf("send quota notify failed: %v\n", err)
	}
}

func renderMailTemplate(tpl string, values map[string]string) string {
	if tpl == "" {
		tpl = "{{reason}}"
	}
	for key, value := range values {
		tpl = strings.ReplaceAll(tpl, "{{"+key+"}}", value)
	}
	return tpl
}

func calculateOfficialTestCost(model *models.Model, result *services.TestResult, category string) float64 {
	cost := (float64(result.InputTokens)*model.InputPrice + float64(result.OutputTokens)*model.OutputPrice + float64(result.CacheTokens)*model.CachePrice) / 1000000
	if category == "image" {
		cost += float64(result.ImageCount) * model.ImagePrice
	}
	if category == "video" {
		videoCount := result.VideoCount
		if videoCount <= 0 {
			videoCount = 1
		}
		cost += float64(videoCount) * model.VideoPrice
	}
	return cost
}

func estimateOfficialCost(model *models.Model, category string, inputTokens, outputTokens, cacheTokens int64) float64 {
	switch category {
	case "image":
		cost := float64(inputTokens)*model.InputPrice/1000000 + model.ImagePrice
		if cost > 0 {
			return cost
		}
	case "video":
		if model.VideoPrice > 0 {
			return model.VideoPrice
		}
	default:
		cost := (float64(inputTokens)*model.InputPrice + float64(outputTokens)*model.OutputPrice + float64(cacheTokens)*model.CachePrice) / 1000000
		if cost > 0 {
			return cost
		}
	}
	return 0
}

func (zc *ZZController) DailyStats(c *gin.Context) {
	userID := c.GetUint("user_id")
	if id := c.Param("id"); id != "" {
		if parsed, err := strconv.Atoi(id); err == nil && parsed > 0 {
			userID = uint(parsed)
		}
	}

	type DailyStat struct {
		Date         string  `json:"date"`
		InputTokens  int64   `json:"input_tokens"`
		OutputTokens int64   `json:"output_tokens"`
		CacheTokens  int64   `json:"cache_tokens"`
		Cost         float64 `json:"cost"`
		Calls        int64   `json:"calls"`
	}

	var stats []DailyStat
	db.Raw(`SELECT DATE(created_at) as date, COALESCE(SUM(input_tokens),0) as input_tokens, COALESCE(SUM(output_tokens),0) as output_tokens, COALESCE(SUM(cache_tokens),0) as cache_tokens, COALESCE(SUM(cost),0) as cost, COUNT(*) as calls FROM token_logs WHERE zz_id = ? AND cost > 0 GROUP BY DATE(created_at) ORDER BY date DESC LIMIT 30`, userID).Scan(&stats)

	var totalTokens int64
	var totalCost float64
	var totalCalls int64
	db.Raw(`SELECT COALESCE(SUM(input_tokens+output_tokens+cache_tokens),0), COALESCE(SUM(cost),0), COUNT(*) FROM token_logs WHERE zz_id = ? AND cost > 0`, userID).Row().Scan(&totalTokens, &totalCost, &totalCalls)

	var todayTokens int64
	var todayCost float64
	var todayCalls int64
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)
	db.Raw(`SELECT COALESCE(SUM(input_tokens+output_tokens+cache_tokens),0), COALESCE(SUM(cost),0), COUNT(*) FROM token_logs WHERE zz_id = ? AND cost > 0 AND created_at >= ? AND created_at < ?`, userID, todayStart, tomorrowStart).Row().Scan(&todayTokens, &todayCost, &todayCalls)

	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"daily":        stats,
		"total_tokens": totalTokens,
		"total_cost":   totalCost,
		"total_calls":  totalCalls,
		"today_tokens": todayTokens,
		"today_cost":   todayCost,
		"today_calls":  todayCalls,
	}))
}

func (zc *ZZController) AdminViewZZModels(c *gin.Context) {
	zzID := c.Param("id")
	var list []models.CustomModel
	db.Where("zz_id = ?", zzID).Preload("Category").Order("id DESC").Find(&list)
	for i := range list {
		list[i].APIKey = utils.MaskSecret(list[i].APIKey)
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", list))
}

func (zc *ZZController) AdminEditZZ(c *gin.Context) {
	id := c.Param("id")
	var zz models.ZhanZhang
	if err := db.First(&zz, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "站长不存在", nil))
		return
	}

	var req struct {
		Username      string `json:"username"`
		Password      string `json:"password"`
		Email         string `json:"email"`
		Phone         string `json:"phone"`
		Domain        string `json:"domain"`
		MonthlyFeeExp string `json:"monthly_fee_exp"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	updates := map[string]interface{}{}
	if req.Username != "" && req.Username != zz.Username {
		var exist models.ZhanZhang
		if db.Where("username = ? AND id <> ?", req.Username, zz.ID).First(&exist).Error == nil {
			c.JSON(http.StatusOK, utils.Response(400, "用户名已存在", nil))
			return
		}
		updates["username"] = req.Username
	}
	if req.Password != "" {
		if len(req.Password) < 6 {
			c.JSON(http.StatusOK, utils.Response(400, "密码至少6位", nil))
			return
		}
		hashedPwd, _ := utils.HashPassword(req.Password)
		updates["password"] = hashedPwd
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	updates["phone"] = req.Phone
	updates["domain"] = normalizeDomain(req.Domain)
	if req.MonthlyFeeExp != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", req.MonthlyFeeExp, time.Local); err == nil {
			updates["monthly_fee_exp"] = &t
		}
	}

	db.Model(&zz).Updates(updates)

	LogOperation(c, "zhanzhang", zz.ID, "edit", "编辑站长 %s 信息", zz.Username)

	c.JSON(http.StatusOK, utils.Response(200, "更新成功", nil))
}

func (zc *ZZController) ZZCategories(c *gin.Context) {
	var categories []models.ModelCategory
	db.Order("sort ASC").Find(&categories)
	if len(categories) == 0 {
		categories = []models.ModelCategory{}
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", categories))
}

func (zc *ZZController) ZZConfig(c *gin.Context) {
	var cfg models.SysConfig
	var monthlyFee, chatRatio, imageRatio, videoRatio, warnDays string
	if db.Where("`key` = ?", "monthly_fee").First(&cfg).Error == nil {
		monthlyFee = cfg.Value
	} else {
		monthlyFee = "99"
	}
	if db.Where("`key` = ?", "chat_token_ratio").First(&cfg).Error == nil {
		chatRatio = cfg.Value
	} else {
		chatRatio = "1:10000"
	}
	if db.Where("`key` = ?", "image_count_ratio").First(&cfg).Error == nil {
		imageRatio = cfg.Value
	} else {
		imageRatio = "1:10"
	}
	if db.Where("`key` = ?", "video_count_ratio").First(&cfg).Error == nil {
		videoRatio = cfg.Value
	} else {
		videoRatio = "1:5"
	}
	if db.Where("`key` = ?", "monthly_fee_warn_days").First(&cfg).Error == nil {
		warnDays = cfg.Value
	} else {
		warnDays = "3"
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{
		"monthly_fee":                 monthlyFee,
		"chat_token_ratio":            chatRatio,
		"image_count_ratio":           imageRatio,
		"video_count_ratio":           videoRatio,
		"monthly_fee_warn_days":       warnDays,
		"pay_status":                  getConfigValue("pay_status", "1"),
		"pay_alipay_status":           getConfigValue("pay_alipay_status", "1"),
		"pay_wxpay_status":            getConfigValue("pay_wxpay_status", "1"),
		"custom_model_expired_notice": getConfigValue("custom_model_expired_notice", "自定义会员已到期，请续费后继续使用自定义模型功能。"),
		"auth_upgrade_price":          getConfigValue("auth_upgrade_price", "399"),
	}))
}

func (zc *ZZController) OperationLogs(c *gin.Context) {
	zzID := c.Query("zz_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var logs []models.OperationLog
	var total int64
	query := db.Model(&models.OperationLog{})
	if zzID != "" {
		query = query.Where("target_type = 'zhanzhang' AND target_id = ?", zzID)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&logs)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", logs, total))
}
