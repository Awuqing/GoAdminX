package initialize

import (
	"context"
	"fmt"

	"admin-server/global"

	"github.com/go-redis/redis/v8"
)

// InitRedis 初始化Redis连接，支持单机/哨兵/集群
func InitRedis() error {
	cfg := global.Config.Redis

	var client redis.UniversalClient

	switch cfg.Mode {
	case "sentinel":
		client = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:    cfg.MasterName,
			SentinelAddrs: cfg.Addrs,
			Password:      cfg.Password,
			DB:            cfg.DB,
			PoolSize:      cfg.PoolSize,
		})
	case "cluster":
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    cfg.Addrs,
			Password: cfg.Password,
			PoolSize: cfg.PoolSize,
		})
	default: // standalone
		client = redis.NewClient(&redis.Options{
			Addr:     cfg.Addr(),
			Password: cfg.Password,
			DB:       cfg.DB,
			PoolSize: cfg.PoolSize,
		})
	}

	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		return fmt.Errorf("failed to connect to redis (%s mode): %w", cfg.Mode, err)
	}

	global.Redis = client
	return nil
}
