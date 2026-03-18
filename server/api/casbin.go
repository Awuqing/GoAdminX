package api

import (
	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type CasbinAPI struct{}

func NewCasbinAPI() *CasbinAPI { return &CasbinAPI{} }

// CasbinPolicy Casbin 策略数据结构
type CasbinPolicy struct {
	RoleKey string `json:"roleKey"` // 角色标识 (sub)
	Path    string `json:"path"`    // API 路径 (obj)
	Method  string `json:"method"`  // 请求方法 (act)
}

// GetPolicies 获取角色的 API 权限列表
func (a *CasbinAPI) GetPolicies(c *gin.Context) {
	roleKey := c.Query("roleKey")
	if roleKey == "" {
		common.Fail(c, common.CodeInvalidParam, "缺少角色标识")
		return
	}

	policies := global.Casbin.GetFilteredPolicy(0, roleKey)

	var result []CasbinPolicy
	for _, p := range policies {
		if len(p) >= 3 {
			result = append(result, CasbinPolicy{
				RoleKey: p[0],
				Path:    p[1],
				Method:  p[2],
			})
		}
	}

	common.OkWithData(c, result)
}

// UpdatePolicies 批量更新角色的 API 权限
func (a *CasbinAPI) UpdatePolicies(c *gin.Context) {
	var req struct {
		RoleKey string `json:"roleKey" binding:"required"`
		APIs    []struct {
			Path   string `json:"path"`
			Method string `json:"method"`
		} `json:"apis"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}

	// 不允许修改 admin 角色（admin 在中间件中直接跳过权限检查）
	if req.RoleKey == "admin" {
		common.Fail(c, common.CodeInvalidParam, "超级管理员角色无需配置API权限")
		return
	}

	// 删除角色的所有旧策略
	global.Casbin.RemoveFilteredPolicy(0, req.RoleKey)

	// 添加新策略
	var rules [][]string
	for _, api := range req.APIs {
		rules = append(rules, []string{req.RoleKey, api.Path, api.Method})
	}
	if len(rules) > 0 {
		global.Casbin.AddPolicies(rules)
	}

	// 持久化
	global.Casbin.SavePolicy()

	common.Ok(c)
}

// GetAllPolicies 获取所有策略（管理员调试用）
func (a *CasbinAPI) GetAllPolicies(c *gin.Context) {
	policies := global.Casbin.GetPolicy()
	var result []CasbinPolicy
	for _, p := range policies {
		if len(p) >= 3 {
			result = append(result, CasbinPolicy{
				RoleKey: p[0],
				Path:    p[1],
				Method:  p[2],
			})
		}
	}
	common.OkWithData(c, result)
}

// GetRoleUsers 获取角色下的用户绑定（Casbin g 类型策略）
func (a *CasbinAPI) GetRoleUsers(c *gin.Context) {
	roleKey := c.Query("roleKey")
	if roleKey == "" {
		common.Fail(c, common.CodeInvalidParam, "缺少角色标识")
		return
	}
	users, _ := global.Casbin.GetUsersForRole(roleKey)
	common.OkWithData(c, users)
}

// SyncRoleUsers 将数据库中的用户-角色关系同步到 Casbin
func (a *CasbinAPI) SyncRoleUsers(c *gin.Context) {
	type userRole struct {
		Username string
		RoleKey  string
	}

	var urs []userRole
	global.DB.Raw(`
		SELECT u.username, r.role_key 
		FROM sys_users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN sys_roles r ON r.id = ur.role_id
		WHERE u.status = 1 AND r.status = 1
	`).Scan(&urs)

	// 清空所有 g 策略
	global.Casbin.RemoveFilteredGroupingPolicy(0)

	// 重新添加
	var groupingRules [][]string
	for _, ur := range urs {
		groupingRules = append(groupingRules, []string{ur.Username, ur.RoleKey})
	}
	if len(groupingRules) > 0 {
		global.Casbin.AddGroupingPolicies(groupingRules)
	}
	global.Casbin.SavePolicy()

	common.OkWithData(c, gin.H{
		"synced": len(groupingRules),
	})
}

// GetRoleAPIs 获取角色已授权的 API ID 列表（前端勾选用）
func (a *CasbinAPI) GetRoleAPIs(c *gin.Context) {
	roleKey := c.Query("roleKey")
	if roleKey == "" {
		common.Fail(c, common.CodeInvalidParam, "缺少角色标识")
		return
	}

	policies := global.Casbin.GetFilteredPolicy(0, roleKey)

	// 查找匹配的 API IDs
	var apiIDs []uint
	for _, p := range policies {
		if len(p) >= 3 {
			var api model.API
			if err := global.DB.Where("path = ? AND method = ?", p[1], p[2]).First(&api).Error; err == nil {
				apiIDs = append(apiIDs, api.ID)
			}
		}
	}

	common.OkWithData(c, apiIDs)
}
