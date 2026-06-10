package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"ai-cloud/models"
	"ai-cloud/utils"
)

type AnnouncementController struct{}

func (ac *AnnouncementController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var list []models.Announcement
	var total int64
	query := db.Model(&models.Announcement{})
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, utils.PageResponse(200, "success", list, total))
}

func (ac *AnnouncementController) Latest(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	userID := c.GetUint("user_id")
	var zz models.ZhanZhang
	if userID > 0 {
		db.First(&zz, userID)
	}
	var list []models.Announcement
	db.Where("status = 1").Order("id DESC").Limit(50).Find(&list)
	filtered := make([]models.Announcement, 0, limit)
	for _, ann := range list {
		if announcementMatches(ann, zz) {
			filtered = append(filtered, ann)
		}
		if len(filtered) >= limit {
			break
		}
	}
	c.JSON(http.StatusOK, utils.Response(200, "success", filtered))
}

func (ac *AnnouncementController) Create(c *gin.Context) {
	var ann models.Announcement
	if err := c.ShouldBindJSON(&ann); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	if err := db.Create(&ann).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "创建失败", nil))
		return
	}
	if ann.EmailNotify == 1 && ann.Status == 1 {
		go sendAnnouncementEmails(ann)
	}
	c.JSON(http.StatusOK, utils.Response(200, "创建成功", ann))
}

func announcementMatches(ann models.Announcement, zz models.ZhanZhang) bool {
	if zz.ID == 0 {
		return ann.TargetType == "" || ann.TargetType == "all"
	}
	switch ann.TargetType {
	case "pro":
		return zz.AuthVersion == "pro"
	case "free":
		return zz.AuthVersion != "pro"
	case "selected":
		ids := map[uint]bool{}
		var raw []uint
		if json.Unmarshal([]byte(ann.TargetIDs), &raw) == nil {
			for _, id := range raw {
				ids[id] = true
			}
		}
		return ids[zz.ID]
	default:
		return true
	}
}

func sendAnnouncementEmails(ann models.Announcement) {
	var users []models.ZhanZhang
	query := db.Where("status = 1 AND email <> ''")
	if ann.TargetType == "pro" {
		query = query.Where("auth_version = ?", "pro")
	} else if ann.TargetType == "free" {
		query = query.Where("auth_version <> ?", "pro")
	} else if ann.TargetType == "selected" {
		var ids []uint
		if json.Unmarshal([]byte(ann.TargetIDs), &ids) == nil && len(ids) > 0 {
			query = query.Where("id IN ?", ids)
		} else {
			return
		}
	}
	query.Find(&users)
	body := ann.Content
	if !strings.Contains(strings.ToLower(body), "<div") && !strings.Contains(strings.ToLower(body), "<html") {
		body = "<div style=\"font-family:Arial,sans-serif;line-height:1.8;color:#1f2937\"><h2>" + ann.Title + "</h2><p>" + ann.Content + "</p></div>"
	}
	for _, user := range users {
		_ = sendSMTPMail(user.Email, ann.Title, body)
	}
}

func (ac *AnnouncementController) Update(c *gin.Context) {
	id := c.Param("id")
	var ann models.Announcement
	if err := db.First(&ann, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(404, "公告不存在", nil))
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusOK, utils.Response(400, "参数错误", nil))
		return
	}
	db.Model(&ann).Updates(updates)
	c.JSON(http.StatusOK, utils.Response(200, "更新成功", nil))
}

func (ac *AnnouncementController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&models.Announcement{}, id).Error; err != nil {
		c.JSON(http.StatusOK, utils.Response(500, "删除失败", nil))
		return
	}
	c.JSON(http.StatusOK, utils.Response(200, "删除成功", nil))
}
