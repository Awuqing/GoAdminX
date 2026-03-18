package api

import (
	"admin-server/common"
	"admin-server/model"
	"admin-server/service"

	"github.com/gin-gonic/gin"
)

type DepartmentAPI struct {
	deptService *service.DepartmentService
}

func NewDepartmentAPI() *DepartmentAPI {
	return &DepartmentAPI{
		deptService: service.NewDepartmentService(),
	}
}

// ListTree 获取部门树
func (a *DepartmentAPI) ListTree(c *gin.Context) {
	tree, err := a.deptService.ListTree()
	if err != nil {
		common.Fail(c, common.CodeInternalError, "获取部门树失败")
		return
	}
	common.Success(c, tree)
}

// GetByID 获取部门详情
func (a *DepartmentAPI) GetByID(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的部门ID")
		return
	}

	dept, err := a.deptService.GetByID(id)
	if err != nil {
		common.Fail(c, common.CodeNotFound, "部门不存在")
		return
	}
	common.Success(c, dept)
}

// Create 创建部门
func (a *DepartmentAPI) Create(c *gin.Context) {
	var req model.DepartmentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if req.Status == 0 {
		req.Status = 1
	}

	if err := a.deptService.Create(&req); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "创建成功")
}

// Update 更新部门
func (a *DepartmentAPI) Update(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的部门ID")
		return
	}

	var req model.DepartmentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if err := a.deptService.Update(id, &req); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "更新成功")
}

// Delete 删除部门
func (a *DepartmentAPI) Delete(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的部门ID")
		return
	}

	if err := a.deptService.Delete(id); err != nil {
		common.Fail(c, common.CodeDeleteNotAllowed, err.Error())
		return
	}
	common.SuccessWithMessage(c, "删除成功")
}
