package api

import (
	"net/http"
	"strconv"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// ListTickets 工单列表
func ListTickets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	status := c.Query("status")
	priority := c.Query("priority")
	keyword := c.Query("keyword")

	var total int64
	var list []model.Ticket
	query := global.DB.Model(&model.Ticket{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}
	if keyword != "" {
		query = query.Where("title LIKE ?", "%"+keyword+"%")
	}
	query.Count(&total)
	query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}

// GetTicket 工单详情
func GetTicket(c *gin.Context) {
	id := c.Param("id")
	var ticket model.Ticket
	if err := global.DB.First(&ticket, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "工单不存在"})
		return
	}
	// 获取评论
	var comments []model.TicketComment
	global.DB.Where("ticket_id = ?", id).Order("created_at ASC").Find(&comments)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"ticket": ticket, "comments": comments}})
}

// CreateTicket 创建工单
func CreateTicket(c *gin.Context) {
	var req model.Ticket
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	userID, _ := c.Get("userID")
	req.CreatorID = userID.(uint)
	req.Status = "open"
	if err := global.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": req})
}

// UpdateTicket 更新工单
func UpdateTicket(c *gin.Context) {
	id := c.Param("id")
	var req model.Ticket
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	global.DB.Model(&model.Ticket{}).Where("id = ?", id).Updates(map[string]interface{}{
		"title": req.Title, "content": req.Content, "category": req.Category,
		"priority": req.Priority, "status": req.Status, "assignee_id": req.AssigneeID,
	})
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// DeleteTicket 删除工单
func DeleteTicket(c *gin.Context) {
	id := c.Param("id")
	global.DB.Delete(&model.Ticket{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已删除"})
}

// AddTicketComment 添加工单评论
func AddTicketComment(c *gin.Context) {
	id := c.Param("id")
	ticketID, _ := strconv.ParseUint(id, 10, 32)
	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	userID, _ := c.Get("userID")
	username, _ := c.Get("username")
	comment := model.TicketComment{
		TicketID: uint(ticketID),
		UserID:   userID.(uint),
		Username: username.(string),
		Content:  req.Content,
	}
	global.DB.Create(&comment)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": comment})
}

// TicketSummary 工单统计
func TicketSummary(c *gin.Context) {
	var openCount, inProgressCount, resolvedCount, closedCount int64
	global.DB.Model(&model.Ticket{}).Where("status = ?", "open").Count(&openCount)
	global.DB.Model(&model.Ticket{}).Where("status = ?", "in_progress").Count(&inProgressCount)
	global.DB.Model(&model.Ticket{}).Where("status = ?", "resolved").Count(&resolvedCount)
	global.DB.Model(&model.Ticket{}).Where("status = ?", "closed").Count(&closedCount)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"open": openCount, "inProgress": inProgressCount,
		"resolved": resolvedCount, "closed": closedCount,
		"total": openCount + inProgressCount + resolvedCount + closedCount,
	}})
}
