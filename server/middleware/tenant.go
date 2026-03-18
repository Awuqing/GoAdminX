package middleware

import (
	"admin-server/global"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TenantScope 多租户 GORM 全局 Scope
// 当用户上下文中存在 tenantID 时，自动为查询添加 tenant_id 条件
// 使用方式: 在需要租户隔离的查询前调用 global.DB.Scopes(TenantScopeFromContext(c))
func TenantScopeFromContext(c *gin.Context) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		tenantID, exists := c.Get("tenantID")
		if !exists || tenantID == nil {
			return db // 超级管理员或无租户场景不过滤
		}
		if tid, ok := tenantID.(uint); ok && tid > 0 {
			return db.Where("tenant_id = ?", tid)
		}
		return db
	}
}

// SetTenantID 设置租户上下文中间件 (从 JWT claims 或 header 提取)
func SetTenantID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 优先从 JWT claims 中提取 (如果 claims 中有 tenantID)
		if tid, exists := c.Get("tenantID"); exists && tid != nil {
			c.Next()
			return
		}
		// 备选: 从 X-Tenant-ID header 提取
		tenantHeader := c.GetHeader("X-Tenant-ID")
		if tenantHeader != "" {
			c.Set("tenantID", tenantHeader)
		}
		c.Next()
	}
}

// TenantAutoSet GORM 回调: 自动在创建时设置 tenant_id
func RegisterTenantCallbacks(db *gorm.DB) {
	_ = db.Callback().Create().Before("gorm:create").Register("set_tenant_id", func(tx *gorm.DB) {
		if tx.Statement.Context != nil {
			if ginCtx, ok := tx.Statement.Context.Value("GinContextKey").(*gin.Context); ok {
				if tid, exists := ginCtx.Get("tenantID"); exists {
					tx.Statement.SetColumn("tenant_id", tid)
				}
			}
		}
	})
	global.Logger.Info("Multi-tenant GORM callbacks registered")
}
