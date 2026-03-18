package global

import (
	"github.com/casbin/casbin/v2"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"admin-server/config"
)

var (
	Config *config.Config
	DB     *gorm.DB
	Redis  redis.UniversalClient // 支持单机/哨兵/集群
	Casbin *casbin.Enforcer
	Logger *zap.Logger
)
