package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/services"
	"ai-cloud/utils"
)

type ChannelController struct {
	channelSvc *services.ChannelService
}

func NewChannelController() *ChannelController {
	return &ChannelController{channelSvc: &services.ChannelService{}}
}

func (cc *ChannelController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")
	ownerType := c.Query("owner_type")

	var channels []models.Channel
	var total int64
	query := db.Model(&models.Channel{})
	if ownerType == "system" {
		query = query.Where("zz_id = 0")
	} else if ownerType == "zhanzhang" {
		query = query.Where("zz_id > 0")
	}
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&channels)

	result := make([]gin.H, 0, len(channels))
	for _, ch := range channels {
		ownerName := "系统"
		if ch.ZZID > 0 {
			var zz models.ZhanZhang
			if db.Select("username").First(&zz, ch.ZZID).Error == nil {
				ownerName = zz.Username
			}
		}
		var modelCount int64
		if ch.ZZID == 0 {
			db.Model(&models.Model{}).Where("channel_id = ?", ch.ID).Count(&modelCount)
		} else {
			db.Model(&models.CustomModel{}).Where("channel_id = ?", ch.ID).Count(&modelCount)
		}
		result = append(result, gin.H{
			"id": ch.ID, "zz_id": ch.ZZID, "owner_type": map[bool]string{true: "zhanzhang", false: "system"}[ch.ZZID > 0], "owner_name": ownerName,
			"name": ch.Name, "api_url": ch.APIURL, "api_key": utils.MaskSecret(ch.APIKey), "secret": utils.MaskSecret(ch.Secret),
			"timeout": ch.Timeout, "max_concurrency": ch.MaxConcurrency, "load_weight": ch.LoadWeight, "status": ch.Status,
			"connect_status": ch.ConnectStatus, "connect_msg": ch.ConnectMsg, "success_rate": ch.SuccessRate,
			"total_calls": ch.TotalCalls, "success_calls": ch.SuccessCalls, "current_calls": ch.CurrentCalls, "model_count": modelCount,
			"created_at": ch.CreatedAt, "updated_at": ch.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, utils.PageResponse(200, "success", result, total))
}

func (cc *ChannelController) Create(c *gin.Context) {
	var channel models.Channel
	if err := c.ShouldBindJSON(&channel); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误: "+err.Error(), nil))
		return
	}

	if err := db.Create(&channel).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "创建失败: "+err.Error(), nil))
		return
	}

	go cc.autoTest(channel.ID)

	channel.APIKey = utils.MaskSecret(channel.APIKey)
	channel.Secret = utils.MaskSecret(channel.Secret)
	LogOperation(c, "channel", channel.ID, "create", "管理员创建系统渠道 %s", channel.Name)
	c.JSON(http.StatusOK, utils.Response(200, "创建成功", channel))
}

func (cc *ChannelController) Update(c *gin.Context) {
	id := c.Param("id")
	var channel models.Channel
	if err := db.First(&channel, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "渠道不存在", nil))
		return
	}

	var updates models.Channel
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if updates.APIKey == "" || updates.APIKey == utils.MaskSecret(channel.APIKey) {
		updates.APIKey = channel.APIKey
	}
	if updates.Secret == "" || updates.Secret == utils.MaskSecret(channel.Secret) {
		updates.Secret = channel.Secret
	}

	db.Model(&channel).Updates(updates)

	go cc.autoTest(channel.ID)
	LogOperation(c, "channel", channel.ID, "update", "管理员更新渠道 %s", channel.Name)

	c.JSON(http.StatusOK, utils.Response(200, "更新成功", channel))
}

func (cc *ChannelController) Delete(c *gin.Context) {
	id := c.Param("id")
	var channel models.Channel
	db.First(&channel, id)
	if err := db.Delete(&models.Channel{}, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	LogOperation(c, "channel", channel.ID, "delete", "管理员删除渠道 %s", channel.Name)
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}

func (cc *ChannelController) TestConnection(c *gin.Context) {
	id := c.Param("id")
	var channel models.Channel
	if err := db.First(&channel, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "渠道不存在", nil))
		return
	}

	started := time.Now()
	result := cc.channelSvc.TestConnection(channel.APIURL, channel.APIKey, channel.Timeout)
	recordChannelCall(channel.ID, channel.Name, channel.APIURL, result.Success, result.Message, started)

	connectStatus := 0
	if result.Success {
		connectStatus = 1
	}
	db.Model(&channel).Updates(map[string]interface{}{
		"connect_status": connectStatus,
		"connect_msg":    result.Message,
	})

	c.JSON(http.StatusOK, utils.Response(200, "测试完成", result))
}

func (cc *ChannelController) PullModels(c *gin.Context) {
	id := c.Param("id")
	var channel models.Channel
	if err := db.First(&channel, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "渠道不存在", nil))
		return
	}

	models, err := cc.channelSvc.FetchModels(channel.APIURL, channel.APIKey, channel.Timeout)
	if err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "拉取失败: "+err.Error(), nil))
		return
	}

	var result []map[string]interface{}
	for _, m := range models {
		result = append(result, map[string]interface{}{
			"id":       m.ID,
			"object":   m.Object,
			"created":  m.Created,
			"owned_by": m.OwnedBy,
		})
	}

	c.JSON(http.StatusOK, utils.Response(200, "拉取成功", result))
}

func (cc *ChannelController) TestConcurrency(c *gin.Context) {
	id := c.Param("id")
	var channel models.Channel
	if err := db.First(&channel, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "渠道不存在", nil))
		return
	}

	concurrency, _ := strconv.Atoi(c.DefaultQuery("n", "5"))
	if concurrency < 1 || concurrency > 50 {
		concurrency = 5
	}

	type testResult struct {
		Index    int    `json:"index"`
		Success  bool   `json:"success"`
		Message  string `json:"message"`
		Duration int64  `json:"duration_ms"`
	}
	results := make([]testResult, concurrency)
	ch := make(chan testResult, concurrency)

	start := time.Now()
	for i := 0; i < concurrency; i++ {
		go func(idx int) {
			tStart := time.Now()
			result := cc.channelSvc.TestConnection(channel.APIURL, channel.APIKey, channel.Timeout)
			recordChannelCall(channel.ID, channel.Name, channel.APIURL, result.Success, result.Message, tStart)
			ch <- testResult{
				Index:    idx,
				Success:  result.Success,
				Message:  result.Message,
				Duration: time.Since(tStart).Milliseconds(),
			}
		}(i)
	}

	for i := 0; i < concurrency; i++ {
		r := <-ch
		results[r.Index] = r
	}
	totalDuration := time.Since(start).Milliseconds()

	successCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		}
	}

	c.JSON(http.StatusOK, utils.Response(200, "并发测试完成", gin.H{
		"concurrency":    concurrency,
		"total_duration": totalDuration,
		"success_count":  successCount,
		"fail_count":     concurrency - successCount,
		"results":        results,
	}))
}

func (cc *ChannelController) autoTest(channelID uint) {
	var channel models.Channel
	if err := db.First(&channel, channelID).Error; err != nil {
		return
	}
	started := time.Now()
	result := cc.channelSvc.TestConnection(channel.APIURL, channel.APIKey, channel.Timeout)
	recordChannelCall(channel.ID, channel.Name, channel.APIURL, result.Success, result.Message, started)
	connectStatus := 0
	if result.Success {
		connectStatus = 1
	}
	db.Model(&channel).Updates(map[string]interface{}{
		"connect_status": connectStatus,
		"connect_msg":    result.Message,
	})
}
