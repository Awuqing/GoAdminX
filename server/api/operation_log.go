package api

import (
	"admin-server/common"
	"admin-server/service"

	"github.com/gin-gonic/gin"
)

type OperationLogAPI struct {
	logService *service.OperationLogService
}

func NewOperationLogAPI() *OperationLogAPI {
	return &OperationLogAPI{
		logService: service.NewOperationLogService(),
	}
}

// List 获取操作日志列表
func (a *OperationLogAPI) List(c *gin.Context) {
	pageReq := common.GetPageRequest(c)
	method := c.Query("method")

	logs, total, err := a.logService.List(pageReq.Page, pageReq.PageSize, pageReq.Keyword, method)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "获取日志列表失败")
		return
	}
	common.SuccessWithPage(c, logs, total, pageReq.Page, pageReq.PageSize)
}

// DeleteAll 清空日志
func (a *OperationLogAPI) DeleteAll(c *gin.Context) {
	if err := a.logService.DeleteAll(); err != nil {
		common.Fail(c, common.CodeInternalError, "清空日志失败")
		return
	}
	common.SuccessWithMessage(c, "日志已清空")
}
