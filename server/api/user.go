package api

import (
	"strconv"

	"admin-server/common"
	"admin-server/model"
	"admin-server/service"

	"github.com/gin-gonic/gin"
)

type UserAPI struct {
	userService *service.UserService
}

func NewUserAPI() *UserAPI {
	return &UserAPI{
		userService: service.NewUserService(),
	}
}

// List 获取用户列表
func (a *UserAPI) List(c *gin.Context) {
	pageReq := common.GetPageRequest(c)
	deptID, _ := strconv.ParseUint(c.Query("deptId"), 10, 64)
	status, _ := strconv.Atoi(c.Query("status"))

	users, total, err := a.userService.List(pageReq.Page, pageReq.PageSize, pageReq.Keyword, uint(deptID), status)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "获取用户列表失败")
		return
	}
	common.SuccessWithPage(c, users, total, pageReq.Page, pageReq.PageSize)
}

// GetByID 获取用户详情
func (a *UserAPI) GetByID(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的用户ID")
		return
	}

	user, err := a.userService.GetByID(id)
	if err != nil {
		common.Fail(c, common.CodeNotFound, "用户不存在")
		return
	}
	common.Success(c, user)
}

// Create 创建用户
func (a *UserAPI) Create(c *gin.Context) {
	var req model.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if req.Status == 0 {
		req.Status = 1
	}

	if err := a.userService.Create(&req); err != nil {
		common.Fail(c, common.CodeUserExists, err.Error())
		return
	}
	common.SuccessWithMessage(c, "创建成功")
}

// Update 更新用户
func (a *UserAPI) Update(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的用户ID")
		return
	}

	var req model.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if err := a.userService.Update(id, &req); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "更新成功")
}

// Delete 删除用户
func (a *UserAPI) Delete(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的用户ID")
		return
	}

	if err := a.userService.Delete(id); err != nil {
		common.Fail(c, common.CodeDeleteNotAllowed, err.Error())
		return
	}
	common.SuccessWithMessage(c, "删除成功")
}

// UpdateStatus 更新用户状态
func (a *UserAPI) UpdateStatus(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的用户ID")
		return
	}

	var req struct {
		Status int `json:"status" binding:"required,oneof=1 2"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误")
		return
	}

	if err := a.userService.UpdateStatus(id, req.Status); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "状态更新成功")
}

// ResetPassword 重置密码
func (a *UserAPI) ResetPassword(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的用户ID")
		return
	}

	if err := a.userService.ResetPassword(id); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "密码已重置为 123456")
}
