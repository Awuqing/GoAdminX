package api

import (
	"admin-server/common"
	"admin-server/model"
	"admin-server/service"

	"github.com/gin-gonic/gin"
)

type MenuAPI struct {
	menuService *service.MenuService
}

func NewMenuAPI() *MenuAPI {
	return &MenuAPI{
		menuService: service.NewMenuService(),
	}
}

// ListTree 获取菜单树
func (a *MenuAPI) ListTree(c *gin.Context) {
	tree, err := a.menuService.ListTree()
	if err != nil {
		common.Fail(c, common.CodeInternalError, "获取菜单树失败")
		return
	}
	common.Success(c, tree)
}

// ListAll 获取所有菜单（平铺）
func (a *MenuAPI) ListAll(c *gin.Context) {
	menus, err := a.menuService.ListAll()
	if err != nil {
		common.Fail(c, common.CodeInternalError, "获取菜单列表失败")
		return
	}
	common.Success(c, menus)
}

// GetByID 获取菜单详情
func (a *MenuAPI) GetByID(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的菜单ID")
		return
	}

	menu, err := a.menuService.GetByID(id)
	if err != nil {
		common.Fail(c, common.CodeNotFound, "菜单不存在")
		return
	}
	common.Success(c, menu)
}

// Create 创建菜单
func (a *MenuAPI) Create(c *gin.Context) {
	var req model.MenuCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if req.Visible == 0 {
		req.Visible = 1
	}
	if req.Status == 0 {
		req.Status = 1
	}

	if err := a.menuService.Create(&req); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "创建成功")
}

// Update 更新菜单
func (a *MenuAPI) Update(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的菜单ID")
		return
	}

	var req model.MenuUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	if err := a.menuService.Update(id, &req); err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.SuccessWithMessage(c, "更新成功")
}

// Delete 删除菜单
func (a *MenuAPI) Delete(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的菜单ID")
		return
	}

	if err := a.menuService.Delete(id); err != nil {
		common.Fail(c, common.CodeDeleteNotAllowed, err.Error())
		return
	}
	common.SuccessWithMessage(c, "删除成功")
}
