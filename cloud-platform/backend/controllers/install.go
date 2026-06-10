package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ai-cloud/config"
	"ai-cloud/utils"
)

type InstallController struct {
	IsInstalled func() bool
	Install     func(config.Config, string, string) error
}

func (ic InstallController) Status(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Response(200, "success", gin.H{"installed": ic.IsInstalled != nil && ic.IsInstalled()}))
}

func (ic InstallController) Submit(c *gin.Context) {
	if ic.IsInstalled != nil && ic.IsInstalled() {
		c.JSON(http.StatusOK, utils.Response(400, "系统已安装", nil))
		return
	}
	var req struct {
		Server        config.ServerConfig   `json:"server"`
		Database      config.DatabaseConfig `json:"database" binding:"required"`
		JWT           config.JWTConfig      `json:"jwt"`
		Redis         config.RedisConfig    `json:"redis"`
		AdminUsername string                `json:"admin_username" binding:"required"`
		AdminPassword string                `json:"admin_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if req.Server.Port == "" {
		req.Server.Port = "8080"
	}
	if req.Server.Mode == "" {
		req.Server.Mode = "release"
	}
	if req.JWT.Secret == "" {
		req.JWT.Secret = utils.RandomString(48)
	}
	if req.JWT.ExpireHour <= 0 {
		req.JWT.ExpireHour = 72
	}
	if req.Database.Type == "" {
		req.Database.Type = "mysql"
	}
	cfg := config.Config{Server: req.Server, Database: req.Database, JWT: req.JWT, Redis: req.Redis}
	if ic.Install == nil {
		c.JSON(http.StatusOK, utils.Response(500, "安装器未初始化", nil))
		return
	}
	if err := ic.Install(cfg, req.AdminUsername, req.AdminPassword); err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "安装失败: "+err.Error(), nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "安装成功，请刷新页面登录后台", nil))
}
