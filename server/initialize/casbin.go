package initialize

import (
	"admin-server/global"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
)

// InitCasbin 初始化Casbin
func InitCasbin() error {
	adapter, err := gormadapter.NewAdapterByDB(global.DB)
	if err != nil {
		return err
	}

	enforcer, err := casbin.NewEnforcer(global.Config.Casbin.ModelPath, adapter)
	if err != nil {
		return err
	}

	if err = enforcer.LoadPolicy(); err != nil {
		return err
	}

	global.Casbin = enforcer
	return nil
}
