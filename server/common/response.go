package common

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PageResult 分页结果
type PageResult struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithMessage 带消息的成功响应
func SuccessWithMessage(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: message,
	})
}

// SuccessWithPage 分页成功响应
func SuccessWithPage(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: PageResult{
			List:     list,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	})
}

// Fail 失败响应
func Fail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// FailWithStatus 带HTTP状态码的失败响应
func FailWithStatus(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Response{
		Code:    code,
		Message: message,
	})
}

// 便捷别名
func Ok(c *gin.Context)                                                { SuccessWithMessage(c, "success") }
func OkWithData(c *gin.Context, data interface{})                      { Success(c, data) }
func OkWithPage(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	SuccessWithPage(c, list, total, page, pageSize)
}

// 错误码定义
const (
	CodeSuccess          = 0
	CodeInvalidParam     = 10001 // 别名
	CodeInvalidParams    = 10001
	CodeUnauthorized     = 10002
	CodeForbidden        = 10003
	CodeNotFound         = 10004
	CodeInternalError    = 10005
	CodeUserDisabled     = 10006
	CodePasswordError    = 10007
	CodeUserExists       = 10008
	CodeRoleExists       = 10009
	CodeDeleteNotAllowed = 10010
)
