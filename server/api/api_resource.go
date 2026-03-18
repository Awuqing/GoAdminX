package api

import (
	"net/http"

	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type APIResourceAPI struct{}

func NewAPIResourceAPI() *APIResourceAPI { return &APIResourceAPI{} }

// List 获取 API 列表
func (a *APIResourceAPI) List(c *gin.Context) {
	page, pageSize := common.GetPage(c)
	keyword := c.Query("keyword")
	group := c.Query("group")

	var apis []model.API
	var total int64
	db := global.DB.Model(&model.API{})
	if keyword != "" {
		db = db.Where("path LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if group != "" {
		db = db.Where("`group` = ?", group)
	}
	db.Count(&total)
	db.Offset((page - 1) * pageSize).Limit(pageSize).Order("`group` ASC, path ASC").Find(&apis)

	common.OkWithPage(c, apis, total, page, pageSize)
}

// ListAll 获取所有 API（用于权限分配）
func (a *APIResourceAPI) ListAll(c *gin.Context) {
	var apis []model.API
	global.DB.Order("`group` ASC, path ASC").Find(&apis)

	// 按分组聚合
	grouped := make(map[string][]model.API)
	var groups []string
	for _, api := range apis {
		if _, exists := grouped[api.Group]; !exists {
			groups = append(groups, api.Group)
		}
		grouped[api.Group] = append(grouped[api.Group], api)
	}

	type GroupedAPIs struct {
		Group string      `json:"group"`
		APIs  []model.API `json:"apis"`
	}
	var result []GroupedAPIs
	for _, g := range groups {
		result = append(result, GroupedAPIs{Group: g, APIs: grouped[g]})
	}
	common.OkWithData(c, result)
}

// GetByID 获取 API 详情
func (a *APIResourceAPI) GetByID(c *gin.Context) {
	id := common.GetID(c)
	var api model.API
	if err := global.DB.First(&api, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "API不存在")
		return
	}
	common.OkWithData(c, api)
}

// Create 创建 API
func (a *APIResourceAPI) Create(c *gin.Context) {
	var api model.API
	if err := c.ShouldBindJSON(&api); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	// 检查重复
	var count int64
	global.DB.Model(&model.API{}).Where("path = ? AND method = ?", api.Path, api.Method).Count(&count)
	if count > 0 {
		common.Fail(c, common.CodeInvalidParam, "API已存在（路径+方法重复）")
		return
	}
	if err := global.DB.Create(&api).Error; err != nil {
		common.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	common.OkWithData(c, api)
}

// Update 更新 API
func (a *APIResourceAPI) Update(c *gin.Context) {
	id := common.GetID(c)
	var oldAPI model.API
	if err := global.DB.First(&oldAPI, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "API不存在")
		return
	}

	var req model.API
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}

	// 如果 path 或 method 变化，需要更新 Casbin 策略
	if oldAPI.Path != req.Path || oldAPI.Method != req.Method {
		// 更新所有引用此 API 的 Casbin 规则
		global.Casbin.RemoveFilteredPolicy(1, oldAPI.Path, oldAPI.Method)
	}

	global.DB.Model(&model.API{}).Where("id = ?", id).Updates(map[string]interface{}{
		"path":        req.Path,
		"method":      req.Method,
		"group":       req.Group,
		"description": req.Description,
	})
	common.Ok(c)
}

// Delete 删除 API
func (a *APIResourceAPI) Delete(c *gin.Context) {
	id := common.GetID(c)
	var api model.API
	if err := global.DB.First(&api, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "API不存在")
		return
	}

	// 同时清除相关 Casbin 策略
	global.Casbin.RemoveFilteredPolicy(1, api.Path, api.Method)

	global.DB.Delete(&api)
	common.Ok(c)
}

// ListGroups 获取所有 API 分组
func (a *APIResourceAPI) ListGroups(c *gin.Context) {
	var groups []string
	global.DB.Model(&model.API{}).Distinct("`group`").Pluck("`group`", &groups)
	common.OkWithData(c, groups)
}
