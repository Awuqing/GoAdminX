package middleware

import (
	"net/http"

	"admin-server/common"
	"admin-server/global"

	"github.com/gin-gonic/gin"
)

// CasbinAuth Casbin权限检查中间件
func CasbinAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取当前用户的角色
		username := GetUsername(c)
		if username == "" {
			common.FailWithStatus(c, http.StatusUnauthorized, common.CodeUnauthorized, "未获取到用户信息")
			c.Abort()
			return
		}

		// 超级管理员跳过权限检查
		if username == "admin" {
			c.Next()
			return
		}

		// 检查权限
		obj := c.Request.URL.Path
		act := c.Request.Method

		ok, err := global.Casbin.Enforce(username, obj, act)
		if err != nil {
			common.FailWithStatus(c, http.StatusInternalServerError, common.CodeInternalError, "权限检查失败")
			c.Abort()
			return
		}

		if !ok {
			common.FailWithStatus(c, http.StatusForbidden, common.CodeForbidden, "无权访问该资源")
			c.Abort()
			return
		}

		c.Next()
	}
}
