package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/utils"
)

type RechargePackageController struct{}

func (pc *RechargePackageController) AdminList(c *gin.Context) {
	var list []models.RechargePackage
	db.Order("sort ASC, id DESC").Find(&list)
	c.JSON(http.StatusOK, utils.Response(200, "success", list))
}

func (pc *RechargePackageController) PublicList(c *gin.Context) {
	var list []models.RechargePackage
	db.Where("status = 1").Order("sort ASC, id DESC").Find(&list)
	c.JSON(http.StatusOK, utils.Response(200, "success", list))
}

func (pc *RechargePackageController) Create(c *gin.Context) {
	var pkg models.RechargePackage
	if err := c.ShouldBindJSON(&pkg); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if err := validateRechargePackage(pkg); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, err.Error(), nil))
		return
	}
	if pkg.Status == 0 {
		pkg.Status = 1
	}
	if err := db.Create(&pkg).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "创建失败", nil))
		return
	}
	LogOperation(c, "recharge_package", pkg.ID, "create", "创建充值套餐 %s", pkg.Name)
	c.JSON(http.StatusOK, utils.Response(200, "创建成功", pkg))
}

func (pc *RechargePackageController) Update(c *gin.Context) {
	id := c.Param("id")
	var pkg models.RechargePackage
	if err := db.First(&pkg, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "套餐不存在", nil))
		return
	}
	var updates models.RechargePackage
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if err := validateRechargePackage(updates); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, err.Error(), nil))
		return
	}
	if err := db.Model(&pkg).Updates(updates).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "更新失败", nil))
		return
	}
	LogOperation(c, "recharge_package", pkg.ID, "update", "更新充值套餐 %s", updates.Name)
	c.JSON(http.StatusOK, utils.Response(200, "更新成功", nil))
}

func (pc *RechargePackageController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&models.RechargePackage{}, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	uintID, _ := strconv.ParseUint(id, 10, 64)
	LogOperation(c, "recharge_package", uint(uintID), "delete", "删除充值套餐 ID:%s", id)
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func validateRechargePackage(pkg models.RechargePackage) error {
	if pkg.Name == "" {
		return errText("套餐名称不能为空")
	}
	if pkg.Amount <= 0 {
		return errText("支付金额必须大于0")
	}
	if pkg.Balance <= 0 && pkg.ChatTokens <= 0 && pkg.ImageCount <= 0 && pkg.VideoCount <= 0 && pkg.Months <= 0 {
		return errText("至少配置一种到账权益")
	}
	if pkg.BuyLimit < 0 {
		return errText("每站长限购次数不能小于0")
	}
	if pkg.Stock < 0 {
		return errText("套餐库存不能小于0")
	}
	if pkg.SoldCount < 0 {
		return errText("已售数量不能小于0")
	}
	if pkg.Stock > 0 && pkg.SoldCount > pkg.Stock {
		return errText("已售数量不能大于库存")
	}
	return nil
}

type errText string

func (e errText) Error() string { return string(e) }
