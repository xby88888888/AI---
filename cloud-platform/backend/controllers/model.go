package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type ModelController struct {
	channelSvc *services.ChannelService
}

func NewModelController() *ModelController {
	return &ModelController{channelSvc: &services.ChannelService{}}
}

func (mc *ModelController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	categoryID := c.Query("category_id")
	keyword := c.Query("keyword")

	var modelList []models.Model
	var total int64
	query := db.Model(&models.Model{}).Preload("Category").Preload("Channel")
	if categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}
	if keyword != "" {
		query = query.Where("name LIKE ? OR model_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&modelList)

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", modelList, total))
}

func (mc *ModelController) Create(c *gin.Context) {
	var model models.Model
	if err := c.ShouldBindJSON(&model); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	model.Function = normalizeModelFunction(model.Function)
	model.Capabilities = normalizeModelCapabilities(model.Function, model.Capabilities)
	model.SupportedSizes = strings.TrimSpace(model.SupportedSizes)
	model.SupportedDurations = strings.TrimSpace(model.SupportedDurations)
	if !model.SupportReference {
		model.MaxReferenceImages = 0
	} else if model.MaxReferenceImages < 1 {
		model.MaxReferenceImages = 1
	}

	if err := db.Create(&model).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "创建失败", nil))
		return
	}

	db.Preload("Category").Preload("Channel").First(&model, model.ID)
	c.JSON(http.StatusOK, utils.Response(200, "添加成功", model))
}

func (mc *ModelController) Update(c *gin.Context) {
	id := c.Param("id")
	var model models.Model
	if err := db.First(&model, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "模型不存在", nil))
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	if v, ok := updates["function"].(string); ok {
		updates["function"] = normalizeModelFunction(v)
	}
	fn := model.Function
	if v, ok := updates["function"].(string); ok {
		fn = v
	}
	if v, ok := updates["capabilities"].(string); ok {
		updates["capabilities"] = normalizeModelCapabilities(fn, v)
	}
	if v, ok := updates["supported_sizes"].(string); ok {
		updates["supported_sizes"] = strings.TrimSpace(v)
	}
	if v, ok := updates["supported_durations"].(string); ok {
		updates["supported_durations"] = strings.TrimSpace(v)
	}
	db.Model(&model).Updates(updates)
	c.JSON(http.StatusOK, utils.Response(200, "更新成功", nil))
}

func (mc *ModelController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&models.Model{}, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "下架成功", nil))
}

func (mc *ModelController) BatchDelete(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(http.StatusOK, utils.Response(400, "请选择要删除的模型", nil))
		return
	}
	if len(req.IDs) > 5000 {
		c.JSON(http.StatusOK, utils.Response(400, "单次最多提交5000个模型", nil))
		return
	}
	ids := append([]uint(nil), req.IDs...)
	task := services.StartAsyncTask(fmt.Sprintf("批量删除%d个模型", len(ids)), func() error {
		return db.Where("id IN ?", ids).Delete(&models.Model{}).Error
	})
	c.JSON(http.StatusOK, utils.Response(200, "批量删除任务已提交", task))
}

func (mc *ModelController) TaskStatus(c *gin.Context) {
	task, ok := services.GetAsyncTask(c.Param("id"))
	if !ok {
		c.JSON(http.StatusOK, utils.Response(404, "任务不存在", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", task))
}

func (mc *ModelController) BatchImport(c *gin.Context) {
	var req struct {
		ChannelID  uint `json:"channel_id" binding:"required"`
		CategoryID uint `json:"category_id" binding:"required"`
		Models     []struct {
			ID string `json:"id"`
		} `json:"models" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}

	var channel models.Channel
	if err := db.First(&channel, req.ChannelID).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "渠道不存在", nil))
		return
	}

	count := 0
	for _, m := range req.Models {
		var exist models.Model
		if db.Where("model_name = ? AND channel_id = ?", m.ID, req.ChannelID).First(&exist).Error == nil {
			continue
		}
		model := models.Model{
			CategoryID:   req.CategoryID,
			ChannelID:    req.ChannelID,
			Name:         m.ID,
			ModelName:    m.ID,
			Function:     "chat",
			Capabilities: "",
			APIPath:      "/v1/chat/completions",
			Status:       1,
			MaxTokens:    4096,
			MinTokens:    1,
		}
		if err := db.Create(&model).Error; err == nil {
			count++
		}
	}

	c.JSON(http.StatusOK, utils.Response(200, "批量导入完成", gin.H{"imported": count}))
}

func (mc *ModelController) TestModel(c *gin.Context) {
	id := c.Param("id")
	var model models.Model
	if err := db.Preload("Category").Preload("Channel").First(&model, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "模型不存在", nil))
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

	started := time.Now()
	var result *services.TestResult
	taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{Source: "admin", Function: normalizeModelFunction(model.Function), ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: "模型连通测试", RequestBody: gin.H{"model_id": model.ID}})
	accepted, err := services.TryRunChannelLimited(db, model.ChannelID, model.Channel.MaxConcurrency, func() error {
		result = mc.testModelByCategory(&model)
		return nil
	})
	if !accepted || err != nil {
		result = &services.TestResult{Success: false, Message: err.Error()}
	}
	_ = services.FinishModelTaskLog(db, taskLog, result, 0)
	recordChannelCall(model.ChannelID, model.Channel.Name, model.Channel.APIURL, result.Success, result.Message, started)

	updateModelConnectivity(&model, result)

	c.JSON(http.StatusOK, utils.Response(200, "测试完成", result))
}

func (mc *ModelController) BatchTest(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(http.StatusOK, utils.Response(400, "请选择要测试的模型", nil))
		return
	}
	ids := append([]uint(nil), req.IDs...)
	task := services.StartAsyncTask(fmt.Sprintf("批量测试%d个模型", len(ids)), func() error {
		for _, id := range ids {
			var model models.Model
			if err := db.Preload("Category").Preload("Channel").First(&model, id).Error; err != nil || model.Channel == nil || model.Channel.Status != 1 {
				continue
			}
			started := time.Now()
			var result *services.TestResult
			taskLog := services.StartModelTaskLog(db, services.ModelTaskInput{Source: "admin", Function: normalizeModelFunction(model.Function), ModelID: model.ID, ModelName: model.ModelName, ChannelID: model.ChannelID, Prompt: "批量模型连通测试", RequestBody: gin.H{"model_id": model.ID}})
			accepted, err := services.TryRunChannelLimited(db, model.ChannelID, model.Channel.MaxConcurrency, func() error {
				result = mc.testModelByCategory(&model)
				return nil
			})
			if !accepted || err != nil {
				result = &services.TestResult{Success: false, Message: err.Error()}
			}
			_ = services.FinishModelTaskLog(db, taskLog, result, 0)
			recordChannelCall(model.ChannelID, model.Channel.Name, model.Channel.APIURL, result.Success, result.Message, started)
			updateModelConnectivity(&model, result)
		}
		return nil
	})
	c.JSON(http.StatusOK, utils.Response(200, "批量测试任务已提交", task))
}

func (mc *ModelController) testModelByCategory(model *models.Model) *services.TestResult {
	mode := functionToMode(model.Function)
	timeout := modelTestTimeout(mode, model.Channel.Timeout)
	switch mode {
	case utils.CapabilityImageGeneration:
		return mc.channelSvc.TestImageModel(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, timeout)
	case utils.CapabilityVideoGeneration:
		return mc.channelSvc.TestVideoModel(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, timeout)
	default:
		return mc.channelSvc.TestModel(model.Channel.APIURL, model.Channel.APIKey, model.ModelName, timeout)
	}
}

func normalizeModelFunction(function string) string {
	switch function {
	case "image", "image_generation":
		return "image"
	case "video", "video_generation":
		return "video"
	default:
		return "chat"
	}
}

func normalizeModelCapabilities(function, capabilities string) string {
	capabilities = strings.TrimSpace(capabilities)
	if capabilities != "" {
		return capabilities
	}
	switch normalizeModelFunction(function) {
	case "image":
		return "image"
	case "video":
		return "video"
	default:
		return "chat"
	}
}

func normalizeSupportedDuration(value, supported string) string {
	value = strings.TrimSpace(value)
	if value == "" || strings.TrimSpace(supported) == "" {
		return ""
	}
	for _, item := range strings.Split(supported, ",") {
		item = strings.TrimSpace(item)
		if item == value {
			return value
		}
	}
	return ""
}

func functionToMode(function string) string {
	switch normalizeModelFunction(function) {
	case "image":
		return utils.CapabilityImageGeneration
	case "video":
		return utils.CapabilityVideoGeneration
	default:
		return utils.CapabilityChat
	}
}

func clampMaxTokens(requested int, modelMax int) int {
	if requested <= 0 {
		requested = 512
	}
	if modelMax <= 0 {
		modelMax = 4096
	}
	if requested > modelMax {
		return modelMax
	}
	return requested
}

func updateModelConnectivity(model *models.Model, result *services.TestResult) {
	updates := map[string]interface{}{"connect_status": 2, "connect_msg": result.Message}
	if result.Success {
		updates["connect_status"] = 1
	} else {
		updates["status"] = 0
	}
	db.Model(model).Updates(updates)
}

func (mc *ModelController) Categories(c *gin.Context) {
	var categories []models.ModelCategory
	db.Order("sort ASC").Find(&categories)
	c.JSON(http.StatusOK, utils.Response(200, "success", categories))
}

func (mc *ModelController) CreateCategory(c *gin.Context) {
	var cat models.ModelCategory
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if err := db.Create(&cat).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "创建失败", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "创建成功", cat))
}

func (mc *ModelController) UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var cat models.ModelCategory
	if err := db.First(&cat, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "分类不存在", nil))
		return
	}
	var updates models.ModelCategory
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	db.Model(&cat).Updates(updates)
	c.JSON(http.StatusOK, utils.Response(200, "更新成功", cat))
}

func (mc *ModelController) DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&models.ModelCategory{}, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (mc *ModelController) PublicModels(c *gin.Context) {
	var modelList []models.Model
	db.Where("status = 1").Preload("Category").Find(&modelList)

	type PublicModel struct {
		ID          uint    `json:"id"`
		Name        string  `json:"name"`
		ModelName   string  `json:"model_name"`
		Category    string  `json:"category"`
		Description string  `json:"description"`
		InputPrice  float64 `json:"input_price"`
		OutputPrice float64 `json:"output_price"`
		CachePrice  float64 `json:"cache_price"`
		ImagePrice  float64 `json:"image_price"`
		VideoPrice  float64 `json:"video_price"`
		MaxTokens   int     `json:"max_tokens"`
		Status      int     `json:"status"`
	}

	var result []PublicModel
	for _, m := range modelList {
		catName := ""
		if m.Category != nil {
			catName = m.Category.Name
		}
		result = append(result, PublicModel{
			ID:          m.ID,
			Name:        m.Name,
			ModelName:   m.ModelName,
			Category:    catName,
			Description: m.Description,
			InputPrice:  m.InputPrice,
			OutputPrice: m.OutputPrice,
			CachePrice:  m.CachePrice,
			ImagePrice:  m.ImagePrice,
			VideoPrice:  m.VideoPrice,
			MaxTokens:   m.MaxTokens,
			Status:      m.Status,
		})
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", result))
}

func (mc *ModelController) ModelStats(c *gin.Context) {
	id := c.Param("id")
	var model models.Model
	if err := db.First(&model, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "模型不存在", nil))
		return
	}

	stats := gin.H{
		"total_calls":  model.TotalCalls,
		"total_tokens": model.TotalTokens,
		"total_cost":   model.TotalCost,
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", stats))
}
