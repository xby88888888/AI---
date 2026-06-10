package routes

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/config"
	"ai-cloud/controllers"
	"ai-cloud/middleware"
)

type Options struct {
	Installed func() bool
	Install   func(config.Config, string, string) error
}

func SetupRouter(opts ...Options) *gin.Engine {
	option := Options{Installed: func() bool { return true }}
	if len(opts) > 0 {
		option = opts[0]
		if option.Installed == nil {
			option.Installed = func() bool { return true }
		}
	}
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.GET("/api/health", controllers.Health)
	installer := controllers.InstallController{IsInstalled: option.Installed, Install: option.Install}
	r.GET("/api/install/status", installer.Status)
	r.POST("/api/install", installer.Submit)
	r.Use(func(c *gin.Context) {
		path := c.Request.URL.Path
		installAPI := path == "/api/install/status" || path == "/api/install" || path == "/api/health"
		if !option.Installed() && !installAPI && len(path) >= 4 && path[:4] == "/api" {
			c.JSON(http.StatusOK, gin.H{"code": 409, "msg": "系统未安装", "data": gin.H{"installed": false}})
			c.Abort()
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	{
		auth := controllers.AuthController{}
		api.POST("/admin/login", auth.AdminLogin)
		api.POST("/zz/register", auth.ZZRegister)
		api.GET("/zz/register/config", auth.RegisterConfig)
		api.POST("/zz/register/email-code", auth.SendRegisterEmailCode)
		api.POST("/zz/login", auth.ZZLogin)
		opsPublic := controllers.OpsController{}
		api.GET("/client/version", opsPublic.ClientVersion)

		admin := api.Group("/admin")
		admin.Use(middleware.IPRateLimit("admin", 600, time.Minute))
		admin.Use(middleware.AuthMiddleware("admin"))
		{
			admin.GET("/profile", auth.AdminProfile)
			admin.PUT("/profile", auth.UpdateAdminProfile)

			cc := controllers.NewChannelController()
			admin.GET("/channels", cc.List)
			admin.POST("/channels", cc.Create)
			admin.PUT("/channels/:id", cc.Update)
			admin.DELETE("/channels/:id", cc.Delete)
			admin.POST("/channels/:id/test", cc.TestConnection)
			admin.POST("/channels/:id/pull-models", cc.PullModels)
			admin.POST("/channels/:id/concurrency-test", cc.TestConcurrency)

			mc := controllers.NewModelController()
			admin.GET("/models", mc.List)
			admin.POST("/models", mc.Create)
			admin.PUT("/models/:id", mc.Update)
			admin.DELETE("/models/:id", mc.Delete)
			admin.POST("/models/batch-delete", mc.BatchDelete)
			admin.POST("/models/batch-test", mc.BatchTest)
			admin.GET("/tasks/:id", mc.TaskStatus)
			admin.POST("/models/batch-import", mc.BatchImport)
			admin.POST("/models/:id/test", mc.TestModel)
			admin.GET("/models/:id/stats", mc.ModelStats)
			admin.GET("/categories", mc.Categories)
			admin.POST("/categories", mc.CreateCategory)
			admin.PUT("/categories/:id", mc.UpdateCategory)
			admin.DELETE("/categories/:id", mc.DeleteCategory)

			zc := controllers.ZZController{}
			admin.GET("/zhanzhangs", zc.List)
			admin.POST("/zhanzhangs", zc.Create)
			admin.PUT("/zhanzhangs/:id", zc.AdminEditZZ)
			admin.DELETE("/zhanzhangs/:id", zc.Delete)
			admin.POST("/zhanzhangs/:id/authorize", zc.Authorize)
			admin.POST("/zhanzhangs/:id/toggle-status", zc.ToggleStatus)
			admin.POST("/zhanzhangs/:id/add-quota", zc.AddQuota)
			admin.POST("/zhanzhangs/:id/login-as", zc.LoginAs)
			admin.POST("/zhanzhangs/:id/regenerate-key", zc.RegenerateApiKey)
			admin.GET("/zhanzhangs/:id/custom-models", zc.AdminViewZZModels)
			admin.GET("/zhanzhangs/:id/daily-stats", zc.DailyStats)

			lc := controllers.LogController{}
			admin.GET("/ai-logs", lc.AILogs)
			admin.GET("/logs/token", lc.TokenLogs)
			admin.GET("/logs/balance", lc.BalanceLogs)
			admin.GET("/logs/api-request", lc.APIRequestLogs)
			admin.GET("/logs/model-call", lc.ModelCallLogs)
			admin.GET("/logs/recharge", lc.RechargeLogs)
			admin.GET("/logs/image-task", lc.ImageTaskLogs)
			admin.GET("/logs/model-task", lc.ModelTaskLogs)
			admin.GET("/logs/model-task/:id", lc.ModelTaskDetail)
			admin.DELETE("/logs/:type/:id", lc.Delete)
			admin.DELETE("/logs/:type", lc.Clear)

			ol := controllers.ZZController{}
			admin.GET("/logs/operation", ol.OperationLogs)

			sc := controllers.SysConfigController{}
			admin.GET("/configs", sc.GetAll)
			admin.PUT("/configs", sc.Update)
			admin.POST("/configs/test-email", sc.TestEmail)
			gc := controllers.DailyGiftController{}
			admin.GET("/daily-gifts", gc.Logs)
			admin.POST("/daily-gifts/run", gc.Run)

			anc := controllers.AnnouncementController{}
			admin.GET("/announcements", anc.List)
			admin.POST("/announcements", anc.Create)
			admin.PUT("/announcements/:id", anc.Update)
			admin.DELETE("/announcements/:id", anc.Delete)

			oc := controllers.OrderController{}
			admin.GET("/orders", oc.List)
			admin.POST("/orders/:id/confirm", oc.Confirm)
			admin.POST("/orders/:id/cancel", oc.Cancel)
			admin.DELETE("/orders/:id", oc.Delete)
			admin.DELETE("/orders", oc.Clear)

			rpc := controllers.RechargePackageController{}
			admin.GET("/recharge-packages", rpc.AdminList)
			admin.POST("/recharge-packages", rpc.Create)
			admin.PUT("/recharge-packages/:id", rpc.Update)
			admin.DELETE("/recharge-packages/:id", rpc.Delete)

			admin.GET("/stats/dashboard", controllers.GetDashboardStats)
			admin.GET("/monitor/status", controllers.MonitorStatus)
			ops := controllers.OpsController{}
			admin.GET("/ops/anomalies", ops.BillingAnomalies)
			admin.POST("/ops/model-tasks/:id/refresh-upstream", ops.RefreshModelTask)
			admin.POST("/ops/model-tasks/:id/retry", ops.RetryModelTask)
			admin.POST("/ops/model-tasks/:id/fail-refund", ops.FailRefundModelTask)
		}

		zz := api.Group("/zz")
		zz.Use(middleware.IPRateLimit("zz", 600, time.Minute))
		zz.Use(middleware.AuthMiddleware("zhanzhang"))
		{
			zc := controllers.ZZController{}
			zz.GET("/dashboard", zc.Dashboard)
			ztc := controllers.NewModelController()
			zz.GET("/tasks/:id", ztc.TaskStatus)
			zz.GET("/profile", zc.Profile)
			zz.PUT("/profile", zc.UpdateProfile)
			zz.POST("/profile/email-code", zc.SendProfileEmailCode)
			zz.GET("/permissions", zc.Permissions)
			zz.POST("/recharge", zc.Recharge)
			zz.GET("/recharge-records", zc.RechargeRecords)
			zz.GET("/custom-models", zc.CustomModels)
			zz.POST("/custom-models", zc.CreateCustomModel)
			zz.PUT("/custom-models/:id", zc.UpdateCustomModel)
			zz.DELETE("/custom-models/:id", zc.DeleteCustomModel)
			zz.GET("/custom-models/:id/check-quota", zc.CheckCustomModelQuota)
			zz.GET("/official-models", zc.OfficialModels)
			zz.GET("/image-tasks", zc.ImageTasks)
			zz.POST("/image-tasks", zc.CreateImageTask)
			zz.GET("/image-tasks/:id", zc.ImageTaskDetail)
			zz.DELETE("/image-tasks/:id", zc.DeleteImageTask)
			zz.GET("/bills", zc.Bills)
			zz.GET("/ai-logs", zc.AILogs)
			zz.DELETE("/bills/:id", zc.DeleteBill)
			zz.GET("/logs/operation", zc.ZZOperationLogs)
			zz.DELETE("/logs/operation/:id", zc.DeleteZZOperationLog)
			zz.POST("/regenerate-key", zc.RegenerateApiKey)
			zz.POST("/request-domain-change", zc.RequestDomainChange)
			zz.POST("/domain-change/email-code", zc.SendDomainEmailCode)
			zz.GET("/domain-change-logs", zc.DomainChangeRecords)
			zz.GET("/monthly-fee-status", zc.CheckMonthlyFee)
			zz.GET("/config", zc.ZZConfig)
			zz.GET("/categories", zc.ZZCategories)
			zz.GET("/channels", zc.ZZChannels)
			zz.POST("/channels", zc.CreateZZChannel)
			zz.DELETE("/channels/:id", zc.DeleteZZChannel)
			zz.POST("/channels/:id/pull-models", zc.ZZPullModels)
			zz.GET("/daily-stats", zc.DailyStats)

			oc := controllers.OrderController{}
			zz.POST("/pay/balance", oc.PayWithBalance)
			zz.POST("/pay/create", oc.CreatePay)
			zz.GET("/orders", oc.ZZOrders)
			pkg := controllers.RechargePackageController{}
			zz.GET("/recharge-packages", pkg.PublicList)
		}

		deploy := api.Group("/deploy")
		{
			dc := controllers.DeployController{}
			deploy.POST("/client/connect", dc.ClientConnect)
			deploy.POST("/verify-auth-code", dc.VerifyAuthCode)
			deploy.POST("/verify", dc.VerifyPID)
			deploy.POST("/report", dc.ReportUsage)
		}

		cloud := api.Group("/cloud")
		{
			cc := controllers.CloudController{}
			cloud.GET("/status", cc.Status)
			cloud.POST("/heartbeat", cc.Heartbeat)
			cloud.GET("/config", cc.Config)
			cloud.GET("/models", cc.Models)
			cloud.POST("/chat", cc.Chat)
			cloud.POST("/images", cc.Image)
			cloud.POST("/videos", cc.Video)
			cloud.GET("/tasks/:task_no", cc.Task)
			cloud.GET("/client-tasks/:request_id", cc.ClientTask)
		}

		api.GET("/public/models", func(c *gin.Context) {
			mc := controllers.NewModelController()
			mc.PublicModels(c)
		})
		pub := controllers.PublicController{}
		api.GET("/public/domain-query", pub.DomainQuery)
		api.POST("/public/domain-query", pub.DomainQuery)

		anc := controllers.AnnouncementController{}
		api.GET("/public/announcements/latest", middleware.OptionalAuthMiddleware(), anc.Latest)

		oc := controllers.OrderController{}
		api.GET("/payment/notify", oc.PayNotify)
		api.POST("/payment/notify", oc.PayNotify)
		api.GET("/payment/return", oc.PayReturn)
	}

	r.GET("/", func(c *gin.Context) {
		c.File("./public/index.html")
	})
	r.Static("/assets", "./public/assets")
	r.NoRoute(func(c *gin.Context) {
		path := filepath.Clean(c.Request.URL.Path)
		if path != "/" && filepath.Ext(path) != "" {
			c.File(filepath.Join("./public", path))
			return
		}
		c.File("./public/index.html")
	})

	return r
}
