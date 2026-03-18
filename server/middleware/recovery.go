package middleware

import (
	"net/http"

	"admin-server/global"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Recovery Panic恢复中间件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				if global.Logger != nil {
					global.Logger.Error("Panic recovered",
						zap.Any("error", err),
						zap.String("path", c.Request.URL.Path),
					)
				}
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":    10005,
					"message": "服务器内部错误",
				})
			}
		}()
		c.Next()
	}
}
