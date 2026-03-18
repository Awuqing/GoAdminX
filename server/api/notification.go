package api

import (
	"fmt"
	"net/http"
	"strconv"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// ListNotifications 获取当前用户的通知列表
func ListNotifications(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)
	nType := c.Query("type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	var total int64
	var list []model.Notification

	query := global.DB.Where("receiver_id = ? OR receiver_id = 0", uid)
	if nType != "" {
		query = query.Where("type = ?", nType)
	}
	query.Model(&model.Notification{}).Count(&total)
	query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	// 未读数
	var unread int64
	global.DB.Model(&model.Notification{}).Where("(receiver_id = ? OR receiver_id = 0) AND is_read = ?", uid, false).Count(&unread)

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total, "unread": unread}})
}

// GetUnreadCount 获取未读数
func GetUnreadCount(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)
	var count int64
	global.DB.Model(&model.Notification{}).Where("(receiver_id = ? OR receiver_id = 0) AND is_read = ?", uid, false).Count(&count)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": count})
}

// MarkRead 标记已读
func MarkRead(c *gin.Context) {
	id := c.Param("id")
	global.DB.Model(&model.Notification{}).Where("id = ?", id).Update("is_read", true)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已标记已读"})
}

// MarkAllRead 全部已读
func MarkAllRead(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)
	global.DB.Model(&model.Notification{}).Where("(receiver_id = ? OR receiver_id = 0) AND is_read = ?", uid, false).Update("is_read", true)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "全部已标记已读"})
}

// SendNotification 发送通知/公告
func SendNotification(c *gin.Context) {
	var req model.Notification
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	userID, _ := c.Get("userID")
	req.SenderID = userID.(uint)
	if err := global.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "发送失败"})
		return
	}

	// SSE 推送
	if req.ReceiverID == 0 {
		// 广播通知
		var unread int64
		global.DB.Model(&model.Notification{}).Where("is_read = ?", false).Count(&unread)
		PushToAll(fmt.Sprintf(`{"unread":%d,"title":"%s"}`, unread, req.Title))
	} else {
		// 个人通知
		var unread int64
		global.DB.Model(&model.Notification{}).Where("(receiver_id = ? OR receiver_id = 0) AND is_read = ?", req.ReceiverID, false).Count(&unread)
		PushToUser(req.ReceiverID, fmt.Sprintf(`{"unread":%d,"title":"%s"}`, unread, req.Title))
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "通知已发送"})
}

// DeleteNotification 删除通知
func DeleteNotification(c *gin.Context) {
	id := c.Param("id")
	global.DB.Delete(&model.Notification{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已删除"})
}
