package api

import (
	"admin-server/common"
	"admin-server/model"
	"admin-server/service"

	"github.com/gin-gonic/gin"
)

type RoleAPI struct {
	roleService *service.RoleService
}

func NewRoleAPI() *RoleAPI {
	return &RoleAPI{
		roleService: service.NewRoleService(),
	}
}

// List 获取角色列表
func (a *RoleAPI) List(c *gin.Context) {
	pageReq := common.GetPageRequest(c)

	roles, total, err := a.roleService.List(pageReq.Page, pageReq.PageSize, pageReq.Keyword)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "获取角色列表失败")
		return
	}
	common.SuccessWithPage(c, roles, total, pageReq.Page, pageReq.PageSize)
}

// ListAll 获取所有角色（下拉选择用）
func (a *RoleAPI) ListAll(c *gin.Context) {
	roles, err := a.roleService.ListAll()
	if err != nil {
		common.Fail(c, common.CodeInternalError, "获取角色列表失败")
		return
	}
	common.Success(c, roles)
}

// GetByID 获取角色详情
func (a *RoleAPI) GetByID(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的角色ID")
		return
	}

	role, err := a.roleService.GetByID(id)
	if err != nil {
		common.Fail(c, common.CodeNotFound, "角色不存在")
		return
	}
	common.Success(c, role)
}

// Create 创建角色
func (a *RoleAPI) Create(c *gin.Context) {
	var req model.RoleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if req.Status == 0 {
		req.Status = 1
	}

	if err := a.roleService.Create(&req); err != nil {
		common.Fail(c, common.CodeRoleExists, err.Error())
		return
	}
	common.SuccessWithMessage(c, "创建成功")
}

// Update 更新角色
func (a *RoleAPI) Update(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的角色ID")
		return
	}

	var req model.RoleUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if err := a.roleService.Update(id, &req); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "更新成功")
}

// Delete 删除角色
func (a *RoleAPI) Delete(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的角色ID")
		return
	}

	if err := a.roleService.Delete(id); err != nil {
		common.Fail(c, common.CodeDeleteNotAllowed, err.Error())
		return
	}
	common.SuccessWithMessage(c, "删除成功")
}
