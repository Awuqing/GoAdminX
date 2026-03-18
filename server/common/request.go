package common

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// PageRequest 分页请求
type PageRequest struct {
	Page     int    `form:"page" binding:"min=1"`
	PageSize int    `form:"pageSize" binding:"min=1,max=100"`
	Keyword  string `form:"keyword"`
}

// GetPageRequest 从请求中获取分页参数
func GetPageRequest(c *gin.Context) PageRequest {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	return PageRequest{
		Page:     page,
		PageSize: pageSize,
		Keyword:  c.Query("keyword"),
	}
}

// GetIDParam 从URL参数中获取ID
func GetIDParam(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// GetPage 便捷获取分页参数（返回 page, pageSize）
func GetPage(c *gin.Context) (int, int) {
	req := GetPageRequest(c)
	return req.Page, req.PageSize
}

// GetID 便捷获取ID参数
func GetID(c *gin.Context) uint {
	id, _ := GetIDParam(c)
	return id
}
