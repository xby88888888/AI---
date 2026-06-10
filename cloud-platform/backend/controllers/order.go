package controllers

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type OrderController struct{}

type OrderView struct {
	models.RechargeRecord
	ExpireAt       *time.Time `json:"expire_at"`
	ExpireSeconds  int64      `json:"expire_seconds"`
	ExpireTip      string     `json:"expire_tip"`
	TimeoutMinutes int64      `json:"timeout_minutes"`
}

func (oc *OrderController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")
	zzID := c.Query("zz_id")

	var orders []models.RechargeRecord
	var total int64
	query := db.Model(&models.RechargeRecord{})
	if status != "" {
		query = query.Where("pay_status = ?", status)
	} else {
		query = query.Where("1 = 1")
	}
	if zzID != "" {
		query = query.Where("zz_id = ?", zzID)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", buildOrderViews(orders), total))
}

func (oc *OrderController) Confirm(c *gin.Context) {
	id := c.Param("id")
	var order models.RechargeRecord
	if err := db.First(&order, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "订单不存在", nil))
		return
	}
	if order.PayStatus == 1 {
		c.JSON(http.StatusOK, utils.Response(400, "订单已支付", nil))
		return
	}

	if err := services.NewBillingService(db).ConfirmOrder(id); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "确认支付失败: "+err.Error(), nil))
		return
	}
	LogOperation(c, "order", order.ID, "confirm", "管理员确认订单 %s 支付", order.OrderNo)

	c.JSON(http.StatusOK, utils.Response(200, "确认支付成功", nil))
}

func (oc *OrderController) Cancel(c *gin.Context) {
	id := c.Param("id")
	db.Transaction(func(tx *gorm.DB) error {
		var order models.RechargeRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND pay_status = 0", id).First(&order).Error; err != nil {
			return err
		}
		if err := tx.Model(&order).Update("pay_status", 2).Error; err != nil {
			return err
		}
		if order.PackageID > 0 {
			return tx.Model(&models.RechargePackage{}).Where("id = ? AND sold_count > 0", order.PackageID).Update("sold_count", gorm.Expr("sold_count - 1")).Error
		}
		return nil
	})
	LogOperation(c, "order", 0, "cancel", "管理员取消订单 ID:%s", id)
	c.JSON(http.StatusOK, utils.Response(200, "已取消", nil))
}

func (oc *OrderController) Delete(c *gin.Context) {
	id := c.Param("id")
	var order models.RechargeRecord
	if err := db.First(&order, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "订单不存在", nil))
		return
	}
	if err := db.Delete(&order).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	LogOperation(c, "order", order.ID, "delete", "管理员删除订单 %s", order.OrderNo)
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (oc *OrderController) Clear(c *gin.Context) {
	status := c.Query("status")
	query := db.Model(&models.RechargeRecord{})
	if status != "" {
		query = query.Where("pay_status = ?", status)
	}
	if err := query.Delete(&models.RechargeRecord{}).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "清理失败", nil))
		return
	}
	LogOperation(c, "order", 0, "clear", "管理员清理订单，状态:%s", status)
	c.JSON(http.StatusOK, utils.Response(200, "清理成功", nil))
}

func (oc *OrderController) ZZOrders(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var orders []models.RechargeRecord
	var total int64
	query := db.Model(&models.RechargeRecord{}).Where("zz_id = ?", userID)
	if c.Query("type") != "" {
		query = query.Where("type = ?", c.Query("type"))
	}
	if c.Query("status") != "" {
		query = query.Where("pay_status = ?", c.Query("status"))
	}
	if c.Query("order_no") != "" {
		query = query.Where("order_no = ?", c.Query("order_no"))
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", buildOrderViews(orders), total))
}

func buildOrderViews(orders []models.RechargeRecord) []OrderView {
	timeoutMinutes := getUnpaidOrderTimeoutMinutes()
	now := time.Now()
	views := make([]OrderView, 0, len(orders))
	for _, order := range orders {
		view := OrderView{RechargeRecord: order, TimeoutMinutes: timeoutMinutes}
		if order.PayStatus == 0 && timeoutMinutes > 0 {
			expireAt := order.CreatedAt.Add(time.Duration(timeoutMinutes) * time.Minute)
			view.ExpireAt = &expireAt
			seconds := int64(expireAt.Sub(now).Seconds())
			if seconds < 0 {
				seconds = 0
			}
			view.ExpireSeconds = seconds
			view.ExpireTip = fmt.Sprintf("请在%d分钟内完成支付，超时订单自动取消并释放库存", timeoutMinutes)
		}
		views = append(views, view)
	}
	return views
}

func getUnpaidOrderTimeoutMinutes() int64 {
	var value string
	db.Model(&models.SysConfig{}).Where("`key` = ?", "unpaid_order_timeout_minutes").Pluck("value", &value)
	minutes, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 30
	}
	return minutes
}

func (oc *OrderController) PayWithBalance(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req struct {
		PackageID  uint    `json:"package_id"`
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
	if req.PackageID > 0 {
		if !oc.fillPackageOrder(c, req.PackageID, &req.Type, &req.Amount, &req.Balance, &req.ChatTokens, &req.ImageCount, &req.VideoCount, &req.Months) {
			return
		}
	}
	if req.Type == "auth_upgrade" {
		req.Amount = getConfigFloat("auth_upgrade_price", 399)
		req.Months = 12
	}

	orderNo := utils.GenerateOrderNo()
	record := models.RechargeRecord{
		PackageID:  req.PackageID,
		OrderNo:    orderNo,
		Type:       req.Type,
		Amount:     req.Amount,
		ChatTokens: req.ChatTokens,
		ImageCount: req.ImageCount,
		VideoCount: req.VideoCount,
		Balance:    req.Balance,
		Months:     req.Months,
	}
	if err := services.NewBillingService(db).PayWithBalance(userID, record); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, utils.Response(200, "余额支付成功", gin.H{"order_no": orderNo}))
}

func (oc *OrderController) CreatePay(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req struct {
		PackageID  uint    `json:"package_id"`
		Type       string  `json:"type" binding:"required"`
		Amount     float64 `json:"amount"`
		ChatTokens int64   `json:"chat_tokens"`
		ImageCount int64   `json:"image_count"`
		VideoCount int64   `json:"video_count"`
		Balance    float64 `json:"balance"`
		Months     int     `json:"months"`
		PayMethod  string  `json:"pay_method" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if req.PackageID > 0 {
		if !oc.fillPackageOrder(c, req.PackageID, &req.Type, &req.Amount, &req.Balance, &req.ChatTokens, &req.ImageCount, &req.VideoCount, &req.Months) {
			return
		}
	}

	var payGate, pid, key, payStatus, alipayStatus, wxpayStatus string
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_gateway").Pluck("value", &payGate)
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_pid").Pluck("value", &pid)
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_key").Pluck("value", &key)
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_status").Pluck("value", &payStatus)
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_alipay_status").Pluck("value", &alipayStatus)
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_wxpay_status").Pluck("value", &wxpayStatus)

	if payStatus == "0" {
		c.JSON(http.StatusOK, utils.Response(400, "在线支付已关闭", nil))
		return
	}
	if req.PayMethod == "alipay" && alipayStatus == "0" {
		c.JSON(http.StatusOK, utils.Response(400, "支付宝支付已关闭", nil))
		return
	}
	if req.PayMethod == "wxpay" && wxpayStatus == "0" {
		c.JSON(http.StatusOK, utils.Response(400, "微信支付已关闭", nil))
		return
	}

	if pid == "" || key == "" {
		c.JSON(http.StatusOK, utils.Response(400, "请先在系统配置中填写支付商户ID(PID)和密钥(Key)", nil))
		return
	}
	if req.Type == "auth_upgrade" {
		req.Amount = getConfigFloat("auth_upgrade_price", 399)
		req.Months = 12
	}
	if req.Amount <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "支付金额必须大于0", nil))
		return
	}
	if req.Type == "monthly" && req.Months <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "续费月数必须大于0", nil))
		return
	}
	if req.Type == "chat" && req.ChatTokens <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "Token数量必须大于0", nil))
		return
	}
	if req.Type == "image" && req.ImageCount <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "图片次数必须大于0", nil))
		return
	}
	if req.Type == "video" && req.VideoCount <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "视频条数必须大于0", nil))
		return
	}
	if req.Type == "balance" && req.Balance <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "到账余额必须大于0", nil))
		return
	}
	if req.Type == "package" && req.Balance <= 0 && req.ChatTokens <= 0 && req.ImageCount <= 0 && req.VideoCount <= 0 && req.Months <= 0 {
		c.JSON(http.StatusOK, utils.Response(400, "套餐权益不能为空", nil))
		return
	}
	productName := map[string]string{
		"monthly":      "月租续费",
		"auth_upgrade": "升级付费授权版1年",
		"chat":         "聊天Token充值",
		"image":        "图片次数充值",
		"video":        "视频条数充值",
		"balance":      "余额充值",
		"package":      "套餐充值",
	}[req.Type]
	if productName == "" {
		c.JSON(http.StatusOK, utils.Response(400, "未知充值类型", nil))
		return
	}

	orderNo := utils.GenerateOrderNo()
	record := models.RechargeRecord{
		PackageID:  req.PackageID,
		ZZID:       userID,
		OrderNo:    orderNo,
		Type:       req.Type,
		Amount:     req.Amount,
		ChatTokens: req.ChatTokens,
		ImageCount: req.ImageCount,
		VideoCount: req.VideoCount,
		Balance:    req.Balance,
		Months:     req.Months,
		PayMethod:  req.PayMethod,
		PayStatus:  0,
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if record.PackageID > 0 {
			if err := oc.reservePackagePurchase(tx, userID, record.PackageID); err != nil {
				return err
			}
		}
		return tx.Create(&record).Error
	}); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, err.Error(), nil))
		return
	}

	paySvc := services.NewPayService(normalizePayGateway(payGate), pid, key)
	var payType string
	switch req.PayMethod {
	case "alipay":
		payType = "alipay"
	case "wxpay":
		payType = "wxpay"
	default:
		payType = "alipay"
	}

	payURL := paySvc.BuildPayURL(map[string]string{
		"pid":          pid,
		"type":         payType,
		"out_trade_no": orderNo,
		"notify_url":   getNotifyURL(c),
		"return_url":   getPayReturnURL(c),
		"name":         productName,
		"money":        fmt.Sprintf("%.2f", req.Amount),
		"sitename":     "AI Cloud",
	})

	c.JSON(http.StatusOK, utils.Response(200, "创建成功", gin.H{"pay_url": payURL, "order_no": orderNo}))
}

func (oc *OrderController) fillPackageOrder(c *gin.Context, packageID uint, typ *string, amount *float64, balance *float64, chatTokens *int64, imageCount *int64, videoCount *int64, months *int) bool {
	var pkg models.RechargePackage
	if err := db.Where("id = ? AND status = 1", packageID).First(&pkg).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "套餐不存在或已下架", nil))
		return false
	}
	*typ = "package"
	*amount = pkg.Amount
	*balance = pkg.Balance
	*chatTokens = pkg.ChatTokens
	*imageCount = pkg.ImageCount
	*videoCount = pkg.VideoCount
	*months = pkg.Months
	return true
}

func (oc *OrderController) reservePackagePurchase(tx *gorm.DB, zzID uint, packageID uint) error {
	var pkg models.RechargePackage
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = 1", packageID).First(&pkg).Error; err != nil {
		return fmt.Errorf("套餐不存在或已下架")
	}
	if pkg.Stock > 0 && pkg.SoldCount >= pkg.Stock {
		return fmt.Errorf("套餐已售罄")
	}
	if pkg.BuyLimit > 0 {
		var bought int64
		tx.Model(&models.RechargeRecord{}).Where("zz_id = ? AND package_id = ? AND pay_status IN ?", zzID, packageID, []int{0, 1}).Count(&bought)
		if bought >= int64(pkg.BuyLimit) {
			return fmt.Errorf("该套餐每个站长最多购买%d次", pkg.BuyLimit)
		}
	}
	return tx.Model(&pkg).Update("sold_count", gorm.Expr("sold_count + 1")).Error
}

func getNotifyURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.Header.Get("X-Forwarded-Proto") == "https" || c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host + "/api/payment/notify"
}

func getPayReturnURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.Header.Get("X-Forwarded-Proto") == "https" || c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host + "/api/payment/return"
}

func (oc *OrderController) PayNotify(c *gin.Context) {
	if oc.handlePayCallback(c) {
		c.String(200, "success")
		return
	}
	c.String(200, "fail")
}

func (oc *OrderController) PayReturn(c *gin.Context) {
	params := collectPayParams(c)
	oc.handlePayCallback(c)
	orderNo := params["out_trade_no"]
	if orderNo != "" {
		c.Redirect(http.StatusFound, "/#/zz/bills?tab=orders&order_no="+url.QueryEscape(orderNo))
		return
	}
	c.Redirect(http.StatusFound, "/#/zz/bills?tab=orders")
}

func (oc *OrderController) handlePayCallback(c *gin.Context) bool {
	params := collectPayParams(c)

	var payGate, pid, key string
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_gateway").Pluck("value", &payGate)
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_pid").Pluck("value", &pid)
	db.Model(&models.SysConfig{}).Where("`key` = ?", "pay_key").Pluck("value", &key)

	if params["pid"] != "" && params["pid"] != pid {
		logPayCallback("fail", params, "商户ID不匹配")
		return false
	}
	if params["pid"] == "" || params["sign"] == "" {
		logPayCallback("fail", params, "缺少商户ID或签名")
		return false
	}
	if params["trade_status"] != "" && params["trade_status"] != "TRADE_SUCCESS" {
		logPayCallback("fail", params, "支付状态不是成功")
		return false
	}
	if params["out_trade_no"] == "" {
		logPayCallback("fail", params, "缺少商户订单号")
		return false
	}

	paySvc := services.NewPayService(normalizePayGateway(payGate), pid, key)
	if !paySvc.VerifySign(params) {
		logPayCallback("fail", params, "签名验证失败")
		return false
	}
	var order models.RechargeRecord
	if err := db.Where("order_no = ?", params["out_trade_no"]).First(&order).Error; err != nil {
		logPayCallback("fail", params, "订单不存在")
		return false
	}
	if params["money"] != "" {
		money, err := strconv.ParseFloat(params["money"], 64)
		if err != nil || fmt.Sprintf("%.2f", money) != fmt.Sprintf("%.2f", order.Amount) {
			logPayCallback("fail", params, fmt.Sprintf("支付金额不匹配，应付%.2f 实付%s", order.Amount, params["money"]))
			return false
		}
	}

	if err := services.NewBillingService(db).ConfirmOrderByNo(params["out_trade_no"]); err != nil {
		logPayCallback("fail", params, err.Error())
		return false
	}
	logPayCallback("success", params, "支付回调入账成功")
	return true
}

func normalizePayGateway(gate string) string {
	gate = strings.TrimSpace(gate)
	if gate == "" {
		return gate
	}
	if strings.HasSuffix(gate, "/") {
		gate = strings.TrimSuffix(gate, "/")
	}
	if strings.HasSuffix(strings.ToLower(gate), ".php") {
		return gate
	}
	return gate + "/submit.php"
}

func logPayCallback(status string, params map[string]string, detail string) {
	msg := fmt.Sprintf("支付回调%s，订单:%s 平台单号:%s 金额:%s 状态:%s 详情:%s", status, params["out_trade_no"], params["trade_no"], params["money"], params["trade_status"], detail)
	db.Create(&models.OperationLog{Operator: "system", TargetType: "payment", Action: "callback", Detail: msg})
}

func collectPayParams(c *gin.Context) map[string]string {
	params := make(map[string]string)
	copyValues := func(values url.Values) {
		for k, v := range values {
			if len(v) > 0 {
				params[k] = v[0]
			}
		}
	}
	copyValues(c.Request.URL.Query())
	if err := c.Request.ParseForm(); err == nil {
		copyValues(c.Request.PostForm)
		copyValues(c.Request.Form)
	}
	return params
}
