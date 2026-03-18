package middleware

import (
	"net/http"
	"sync"
	"time"

	"admin-server/common"

	"github.com/gin-gonic/gin"
)

// RateLimiter 基于 Token Bucket 的限流器
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     int           // 每秒生成 token 数
	capacity int           // 桶容量
	cleanup  time.Duration // 过期清理间隔
}

type bucket struct {
	tokens    float64
	lastCheck time.Time
}

// NewRateLimiter 创建限流器
func NewRateLimiter(rate, capacity int) *RateLimiter {
	rl := &RateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     rate,
		capacity: capacity,
		cleanup:  5 * time.Minute,
	}
	// 后台清理过期桶
	go rl.cleanupLoop()
	return rl
}

func (rl *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(rl.cleanup)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for key, b := range rl.buckets {
			if now.Sub(b.lastCheck) > rl.cleanup {
				delete(rl.buckets, key)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, exists := rl.buckets[key]
	now := time.Now()
	if !exists {
		rl.buckets[key] = &bucket{tokens: float64(rl.capacity - 1), lastCheck: now}
		return true
	}

	// 补充 token
	elapsed := now.Sub(b.lastCheck).Seconds()
	b.tokens += elapsed * float64(rl.rate)
	if b.tokens > float64(rl.capacity) {
		b.tokens = float64(rl.capacity)
	}
	b.lastCheck = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// RateLimit 限流中间件
func RateLimit(rate, capacity int) gin.HandlerFunc {
	limiter := NewRateLimiter(rate, capacity)
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !limiter.allow(ip) {
			common.FailWithStatus(c, http.StatusTooManyRequests, 42900, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
