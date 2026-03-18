package api

import (
	"fmt"
	"net/http"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// ExportUsers 导出用户列表为 CSV
func ExportUsers(c *gin.Context) {
	var users []model.User
	global.DB.Find(&users)

	csv := "ID,用户名,昵称,邮箱,状态\n"
	for _, u := range users {
		status := "启用"
		if u.Status != 1 {
			status = "禁用"
		}
		csv += fmt.Sprintf("%d,%s,%s,%s,%s\n", u.ID, u.Username, u.Nickname, u.Email, status)
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=users_export.csv")
	c.Data(http.StatusOK, "text/csv", []byte("\xEF\xBB\xBF"+csv)) // BOM for Excel
}

// ExportTickets 导出工单列表为 CSV
func ExportTickets(c *gin.Context) {
	var tickets []model.Ticket
	global.DB.Find(&tickets)

	csv := "ID,标题,分类,优先级,状态,创建时间\n"
	for _, t := range tickets {
		csv += fmt.Sprintf("%d,%s,%s,%s,%s,%s\n", t.ID, t.Title, t.Category, t.Priority, t.Status, t.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=tickets_export.csv")
	c.Data(http.StatusOK, "text/csv", []byte("\xEF\xBB\xBF"+csv))
}
