package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"admin-server/common"
	"admin-server/global"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims JWT声明
type JWTClaims struct {
	UserID   uint   `json:"userId"`
	Username string `json:"username"`
	UUID     string `json:"uuid"`
	jwt.RegisteredClaims
}

// GenerateToken 生成JWT Token
func GenerateToken(userID uint, username, uuid string) (string, error) {
	cfg := global.Config.JWT
	claims := JWTClaims{
		UserID:   userID,
		Username: username,
		UUID:     uuid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.Expires) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    cfg.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.Secret))
}

// ParseToken 解析JWT Token
func ParseToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(global.Config.JWT.Secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// InvalidateToken 将Token加入黑名单
func InvalidateToken(tokenString string) error {
	// 降级模式: Redis 不可用时跳过黑名单
	if global.Redis == nil {
		return nil
	}

	claims, err := ParseToken(tokenString)
	if err != nil {
		return err
	}

	// 将token加入Redis黑名单，过期时间与token过期时间一致
	expiration := time.Until(claims.ExpiresAt.Time)
	if expiration > 0 {
		return global.Redis.Set(context.Background(),
			fmt.Sprintf("jwt:blacklist:%s", tokenString),
			"1",
			expiration,
		).Err()
	}
	return nil
}

// IsTokenBlacklisted 检查Token是否在黑名单中
func IsTokenBlacklisted(tokenString string) bool {
	// 降级模式: Redis 不可用时不检查黑名单
	if global.Redis == nil {
		return false
	}
	result, err := global.Redis.Get(context.Background(),
		fmt.Sprintf("jwt:blacklist:%s", tokenString),
	).Result()
	return err == nil && result == "1"
}

// JWTAuth JWT认证中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		// 优先从 Authorization header 提取
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			}
		}

		// 备选: 从 query 参数提取 (用于 SSE/WebSocket)
		if tokenString == "" {
			tokenString = c.Query("token")
		}

		if tokenString == "" {
			common.FailWithStatus(c, http.StatusUnauthorized, common.CodeUnauthorized, "未提供认证信息")
			c.Abort()
			return
		}

		// 检查黑名单
		if IsTokenBlacklisted(tokenString) {
			common.FailWithStatus(c, http.StatusUnauthorized, common.CodeUnauthorized, "Token已失效")
			c.Abort()
			return
		}

		claims, err := ParseToken(tokenString)
		if err != nil {
			common.FailWithStatus(c, http.StatusUnauthorized, common.CodeUnauthorized, "Token无效或已过期")
			c.Abort()
			return
		}

		// 将用户信息存入Context
		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("uuid", claims.UUID)
		c.Set("token", tokenString)

		c.Next()
	}
}

// GetUserID 从Context获取用户ID
func GetUserID(c *gin.Context) uint {
	id, exists := c.Get("userId")
	if !exists {
		return 0
	}
	return id.(uint)
}

// GetUsername 从Context获取用户名
func GetUsername(c *gin.Context) string {
	username, exists := c.Get("username")
	if !exists {
		return ""
	}
	return username.(string)
}
