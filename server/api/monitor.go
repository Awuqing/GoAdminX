package api

import (
	"runtime"
	"time"

	"admin-server/common"
	"admin-server/global"

	"github.com/gin-gonic/gin"
)

type MonitorAPI struct{}

func NewMonitorAPI() *MonitorAPI { return &MonitorAPI{} }

var startTime = time.Now()

// ServerInfo 获取服务器信息
func (a *MonitorAPI) ServerInfo(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 数据库连接池状态
	var dbStats map[string]interface{}
	if sqlDB, err := global.DB.DB(); err == nil {
		stats := sqlDB.Stats()
		dbStats = map[string]interface{}{
			"maxOpenConnections": stats.MaxOpenConnections,
			"openConnections":    stats.OpenConnections,
			"inUse":              stats.InUse,
			"idle":               stats.Idle,
			"waitCount":          stats.WaitCount,
		}
	}

	info := gin.H{
		"go": gin.H{
			"version":      runtime.Version(),
			"goroutines":   runtime.NumGoroutine(),
			"cpuNum":       runtime.NumCPU(),
			"goArch":       runtime.GOARCH,
			"goOs":         runtime.GOOS,
		},
		"memory": gin.H{
			"allocMB":      m.Alloc / 1024 / 1024,
			"totalAllocMB": m.TotalAlloc / 1024 / 1024,
			"sysMB":        m.Sys / 1024 / 1024,
			"numGC":        m.NumGC,
			"heapAllocMB":  m.HeapAlloc / 1024 / 1024,
			"heapSysMB":    m.HeapSys / 1024 / 1024,
			"heapIdleMB":   m.HeapIdle / 1024 / 1024,
			"heapInuseMB":  m.HeapInuse / 1024 / 1024,
		},
		"server": gin.H{
			"uptime":   time.Since(startTime).String(),
			"bootTime": startTime.Format("2006-01-02 15:04:05"),
		},
		"database": dbStats,
	}

	common.OkWithData(c, info)
}
