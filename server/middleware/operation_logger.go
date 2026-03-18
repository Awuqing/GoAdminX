package middleware

import (
	"bytes"
	"io"
	"time"

	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

// OperationLogger 自动记录操作日志中间件
func OperationLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 只记录写操作 (POST/PUT/DELETE)
		method := c.Request.Method
		if method == "GET" || method == "OPTIONS" || method == "HEAD" {
			c.Next()
			return
		}

		// 读取请求体
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		start := time.Now()
		c.Next()
		latency := time.Since(start).Milliseconds()

		// 截断请求体（最多 2KB）
		reqBody := string(bodyBytes)
		if len(reqBody) > 2048 {
			reqBody = reqBody[:2048] + "...(truncated)"
		}

		// 获取用户ID
		var userID uint
		if uid, exists := c.Get("userID"); exists {
			userID = uid.(uint)
		}

		log := model.OperationLog{
			UserID:      userID,
			Method:      method,
			Path:        c.Request.URL.Path,
			Status:      c.Writer.Status(),
			Latency:     latency,
			IP:          c.ClientIP(),
			UserAgent:   c.Request.UserAgent(),
			RequestBody: reqBody,
		}
		// 异步写入，不阻塞请求
		go func() {
			global.DB.Create(&log)
		}()
	}
}
