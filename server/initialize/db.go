package initialize

import (
	"time"

	"admin-server/global"
	"admin-server/model"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 初始化数据库连接，支持多驱动
func InitDB() error {
	cfg := global.Config.Database

	logMode := logger.Info
	if global.Config.Server.Mode == "release" {
		logMode = logger.Silent
	}

	var dialector gorm.Dialector
	switch cfg.Driver {
	case "postgres", "kingbase":
		// PostgreSQL 和人大金仓 KingBase 兼容 PG 协议
		dialector = postgres.Open(cfg.DSN())
	case "sqlite":
		dialector = sqlite.Open(cfg.DSN())
	case "dm":
		// 达梦数据库兼容 MySQL 协议（使用 mysql 驱动连接）
		dialector = mysql.Open(cfg.DSN())
	default: // mysql
		dialector = mysql.Open(cfg.DSN())
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logMode),
		// 性能优化: 预编译缓存
		PrepareStmt: true,
	})
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	// 连接池优化
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	if cfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	}
	if cfg.ConnMaxIdleTime > 0 {
		sqlDB.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTime) * time.Second)
	}

	global.DB = db

	// 自动迁移
	return autoMigrate()
}

// autoMigrate 自动迁移数据库表
func autoMigrate() error {
	return global.DB.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Menu{},
		&model.Department{},
		&model.API{},
		&model.OperationLog{},
		&model.DictType{},
		&model.DictData{},
		// 企业级扩展
		&model.Organization{},
		&model.Tenant{},
		&model.TenantPackage{},
		&model.DataSource{},
		&model.CmsCategory{},
		&model.CmsArticle{},
		&model.CmsTag{},
		&model.PayChannel{},
		&model.PayOrder{},
		&model.PayRefund{},
		&model.SysConfig{},
		&model.Notification{},
		&model.Job{},
		&model.JobLog{},
		&model.Workflow{},
		&model.WorkflowInstance{},
		&model.WorkflowRecord{},
		&model.Ticket{},
		&model.TicketComment{},
	)
}
