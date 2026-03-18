package api

import (
	"net/http"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// DashboardStats 获取仪表盘真实统计数据
func DashboardStats(c *gin.Context) {
	var userCount int64
	global.DB.Model(&model.User{}).Count(&userCount)

	var roleCount int64
	global.DB.Model(&model.Role{}).Count(&roleCount)

	var articleCount int64
	global.DB.Model(&model.CmsArticle{}).Count(&articleCount)

	var ticketCount int64
	global.DB.Model(&model.Ticket{}).Count(&ticketCount)

	var openTickets int64
	global.DB.Model(&model.Ticket{}).Where("status = ?", "open").Count(&openTickets)

	var notificationCount int64
	global.DB.Model(&model.Notification{}).Count(&notificationCount)

	var jobCount int64
	global.DB.Model(&model.Job{}).Where("status = ?", 1).Count(&jobCount)

	var workflowCount int64
	global.DB.Model(&model.Workflow{}).Count(&workflowCount)

	var pendingApprovals int64
	global.DB.Model(&model.WorkflowInstance{}).Where("status = ?", "pending").Count(&pendingApprovals)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"users":            userCount,
			"roles":            roleCount,
			"articles":         articleCount,
			"tickets":          ticketCount,
			"openTickets":      openTickets,
			"notifications":    notificationCount,
			"activeJobs":       jobCount,
			"workflows":        workflowCount,
			"pendingApprovals": pendingApprovals,
		},
	})
}
