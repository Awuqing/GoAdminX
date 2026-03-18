package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"admin-server/global"

	"github.com/gin-gonic/gin"
)

// CacheMiddleware Redis 缓存中间件：对 GET 请求结果缓存
func CacheMiddleware(ttl time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 降级模式: Redis 不可用时直接跳过缓存
		if global.Redis == nil {
			c.Next()
			return
		}

		// 仅缓存 GET 请求
		if c.Request.Method != http.MethodGet {
			c.Next()
			return
		}

		// 生成缓存 Key
		hash := sha256.Sum256([]byte(c.Request.URL.RequestURI()))
		cacheKey := "cache:" + hex.EncodeToString(hash[:])

		// 尝试读取缓存
		cached, err := global.Redis.Get(context.Background(), cacheKey).Bytes()
		if err == nil && len(cached) > 0 {
			c.Header("X-Cache", "HIT")
			c.Data(http.StatusOK, "application/json; charset=utf-8", cached)
			c.Abort()
			return
		}

		// 使用自定义 ResponseWriter 捕获响应
		writer := &cacheWriter{ResponseWriter: c.Writer, body: make([]byte, 0)}
		c.Writer = writer

		c.Next()

		// 仅缓存成功响应
		if c.Writer.Status() == http.StatusOK && len(writer.body) > 0 {
			global.Redis.Set(context.Background(), cacheKey, writer.body, ttl)
		}
		c.Header("X-Cache", "MISS")
	}
}

type cacheWriter struct {
	gin.ResponseWriter
	body []byte
}

func (w *cacheWriter) Write(data []byte) (int, error) {
	w.body = append(w.body, data...)
	return w.ResponseWriter.Write(data)
}
