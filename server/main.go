package main

import (
	"fmt"
	"log"

	"admin-server/config"
	"admin-server/global"
	"admin-server/grpcserver"
	"admin-server/initialize"
	"admin-server/model"
	"admin-server/service"

	"go.uber.org/zap"
)

func main() {
	// 1. 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	global.Config = cfg

	// 2. 初始化日志 (增强版: 分级+轮转)
	if err := initialize.InitLogger(); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	defer global.Logger.Sync()
	global.Logger.Info("Logger initialized",
		zap.String("level", cfg.Log.Level),
		zap.String("directory", cfg.Log.Directory),
	)

	// 3. 初始化数据库 (多驱动支持)
	if err := initialize.InitDB(); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	global.Logger.Info("Database connected",
		zap.String("driver", cfg.Database.Driver),
		zap.String("dbname", cfg.Database.DBName),
	)

	// 4. 初始化Redis (单机/哨兵/集群) -- 可选组件，失败时降级运行
	if err := initialize.InitRedis(); err != nil {
		global.Logger.Warn("Redis unavailable, running in degraded mode (no cache, no token blacklist)",
			zap.Error(err),
		)
	} else {
		global.Logger.Info("Redis connected", zap.String("mode", cfg.Redis.Mode))
	}

	// 5. 初始化Casbin
	if err := initialize.InitCasbin(); err != nil {
		log.Fatalf("Failed to init casbin: %v", err)
	}
	global.Logger.Info("Casbin initialized")

	// 6. 初始化默认数据
	initDefaultData()

	// 7. 启动 gRPC 服务器 (可选)
	if cfg.GRPC.Enabled {
		grpcSrv := grpcserver.NewServer(cfg.GRPC.Port)
		go func() {
			if err := grpcSrv.Start(); err != nil {
				global.Logger.Error("gRPC server failed", zap.Error(err))
			}
		}()
		global.Logger.Info("gRPC server started", zap.Int("port", cfg.GRPC.Port))
	}

	// 8. 初始化路由
	router := initialize.InitRouter()

	// 9. 启动定时任务调度器
	service.GlobalScheduler.Start()

	// 10. 启动 HTTP 服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	global.Logger.Info("HTTP server starting",
		zap.String("address", addr),
		zap.String("mode", cfg.Server.Mode),
		zap.String("storage", cfg.Storage.Type),
	)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// initDefaultData 初始化默认数据（管理员账户、角色、菜单）
func initDefaultData() {
	// 创建默认管理员角色
	var roleCount int64
	global.DB.Model(&model.Role{}).Count(&roleCount)
	if roleCount == 0 {
		roles := []model.Role{
			{RoleKey: "admin", RoleName: "超级管理员", Sort: 1, Status: 1, Remark: "拥有系统所有权限"},
			{RoleKey: "editor", RoleName: "编辑员", Sort: 2, Status: 1, Remark: "拥有内容编辑权限"},
			{RoleKey: "viewer", RoleName: "观察者", Sort: 3, Status: 1, Remark: "仅拥有查看权限"},
		}
		global.DB.Create(&roles)
		global.Logger.Info("Default roles created")
	}

	// 创建默认管理员用户
	var userCount int64
	global.DB.Model(&model.User{}).Count(&userCount)
	if userCount == 0 {
		password, _ := service.HashPassword("admin123")
		admin := model.User{
			UUID:     service.GenerateUUID(),
			Username: "admin",
			Password: password,
			Nickname: "超级管理员",
			Status:   1,
		}
		global.DB.Create(&admin)

		// 分配管理员角色
		var adminRole model.Role
		global.DB.Where("role_key = ?", "admin").First(&adminRole)
		global.DB.Model(&admin).Association("Roles").Append(&adminRole)

		global.Logger.Info("Default admin user created (username: admin, password: admin123)")
	}

	// 创建默认菜单（增加字典管理、系统监控）
	var menuCount int64
	global.DB.Model(&model.Menu{}).Count(&menuCount)
	if menuCount == 0 {
		menus := []model.Menu{
			// 仪表盘
			{ID: 1, ParentID: 0, MenuType: 2, Title: "仪表盘", Name: "Dashboard", Path: "/dashboard", Component: "dashboard/index", Icon: "IconDashboard", Sort: 1, Visible: 1, Status: 1},

			// ===== 系统管理 =====
			{ID: 2, ParentID: 0, MenuType: 1, Title: "系统管理", Name: "System", Path: "/system", Icon: "IconSettings", Sort: 2, Visible: 1, Status: 1},
			{ID: 3, ParentID: 2, MenuType: 2, Title: "用户管理", Name: "User", Path: "/system/user", Component: "system/user/index", Icon: "IconUser", Sort: 1, Visible: 1, Status: 1},
			{ID: 4, ParentID: 3, MenuType: 3, Title: "新增用户", Permission: "sys:user:create", Sort: 1, Status: 1},
			{ID: 5, ParentID: 3, MenuType: 3, Title: "编辑用户", Permission: "sys:user:update", Sort: 2, Status: 1},
			{ID: 6, ParentID: 3, MenuType: 3, Title: "删除用户", Permission: "sys:user:delete", Sort: 3, Status: 1},
			{ID: 7, ParentID: 2, MenuType: 2, Title: "角色管理", Name: "Role", Path: "/system/role", Component: "system/role/index", Icon: "IconUserGroup", Sort: 2, Visible: 1, Status: 1},
			{ID: 8, ParentID: 7, MenuType: 3, Title: "新增角色", Permission: "sys:role:create", Sort: 1, Status: 1},
			{ID: 9, ParentID: 7, MenuType: 3, Title: "编辑角色", Permission: "sys:role:update", Sort: 2, Status: 1},
			{ID: 10, ParentID: 7, MenuType: 3, Title: "删除角色", Permission: "sys:role:delete", Sort: 3, Status: 1},
			{ID: 11, ParentID: 2, MenuType: 2, Title: "菜单管理", Name: "Menu", Path: "/system/menu", Component: "system/menu/index", Icon: "IconMenu", Sort: 3, Visible: 1, Status: 1},
			{ID: 12, ParentID: 11, MenuType: 3, Title: "新增菜单", Permission: "sys:menu:create", Sort: 1, Status: 1},
			{ID: 13, ParentID: 11, MenuType: 3, Title: "编辑菜单", Permission: "sys:menu:update", Sort: 2, Status: 1},
			{ID: 14, ParentID: 11, MenuType: 3, Title: "删除菜单", Permission: "sys:menu:delete", Sort: 3, Status: 1},
			{ID: 15, ParentID: 2, MenuType: 2, Title: "部门管理", Name: "Department", Path: "/system/department", Component: "system/department/index", Icon: "IconMindMapping", Sort: 4, Visible: 1, Status: 1},
			{ID: 16, ParentID: 15, MenuType: 3, Title: "新增部门", Permission: "sys:dept:create", Sort: 1, Status: 1},
			{ID: 17, ParentID: 15, MenuType: 3, Title: "编辑部门", Permission: "sys:dept:update", Sort: 2, Status: 1},
			{ID: 18, ParentID: 15, MenuType: 3, Title: "删除部门", Permission: "sys:dept:delete", Sort: 3, Status: 1},
			{ID: 19, ParentID: 2, MenuType: 2, Title: "字典管理", Name: "Dict", Path: "/system/dict", Component: "system/dict/index", Icon: "IconSafe", Sort: 5, Visible: 1, Status: 1},
			{ID: 20, ParentID: 2, MenuType: 2, Title: "系统监控", Name: "Monitor", Path: "/system/monitor", Component: "system/monitor/index", Icon: "IconDashboard", Sort: 6, Visible: 1, Status: 1},
			{ID: 21, ParentID: 2, MenuType: 2, Title: "API管理", Name: "APIResource", Path: "/system/api", Component: "system/api/index", Icon: "IconFile", Sort: 7, Visible: 1, Status: 1},
			{ID: 22, ParentID: 2, MenuType: 2, Title: "操作日志", Name: "OperationLog", Path: "/system/log", Component: "system/log/index", Icon: "IconFile", Sort: 8, Visible: 1, Status: 1},
			{ID: 23, ParentID: 2, MenuType: 2, Title: "系统配置", Name: "Setting", Path: "/system/setting", Component: "system/setting/index", Icon: "IconSettings", Sort: 9, Visible: 1, Status: 1},
			{ID: 24, ParentID: 2, MenuType: 2, Title: "通知中心", Name: "Notification", Path: "/system/notification", Component: "system/notification/index", Icon: "IconFile", Sort: 10, Visible: 1, Status: 1},
			{ID: 25, ParentID: 2, MenuType: 2, Title: "定时任务", Name: "Job", Path: "/system/job", Component: "system/job/index", Icon: "IconFile", Sort: 11, Visible: 1, Status: 1},

			// ===== 工作流 =====
			{ID: 30, ParentID: 0, MenuType: 2, Title: "工作流引擎", Name: "Workflow", Path: "/workflow", Component: "workflow/index", Icon: "IconFile", Sort: 3, Visible: 1, Status: 1},

			// ===== CMS 内容管理 =====
			{ID: 50, ParentID: 0, MenuType: 1, Title: "内容管理", Name: "CMS", Path: "/cms", Icon: "IconFile", Sort: 4, Visible: 1, Status: 1},
			{ID: 51, ParentID: 50, MenuType: 2, Title: "内容分类", Name: "CmsCategory", Path: "/cms/category", Component: "cms/category/index", Icon: "IconFile", Sort: 1, Visible: 1, Status: 1},
			{ID: 52, ParentID: 50, MenuType: 2, Title: "文章管理", Name: "CmsArticle", Path: "/cms/article", Component: "cms/article/index", Icon: "IconFile", Sort: 2, Visible: 1, Status: 1},
			{ID: 53, ParentID: 50, MenuType: 2, Title: "标签管理", Name: "CmsTag", Path: "/cms/tag", Component: "cms/tag/index", Icon: "IconFile", Sort: 3, Visible: 1, Status: 1},

			// ===== 工单系统 (示范业务) =====
			{ID: 60, ParentID: 0, MenuType: 2, Title: "工单系统", Name: "Ticket", Path: "/ticket", Component: "ticket/index", Icon: "IconFile", Sort: 5, Visible: 1, Status: 1},

			// ===== 开发者工具 =====
			{ID: 70, ParentID: 0, MenuType: 1, Title: "开发者工具", Name: "DevTools", Path: "/devtools", Icon: "IconFile", Sort: 99, Visible: 1, Status: 1},
			{ID: 71, ParentID: 70, MenuType: 2, Title: "代码生成器", Name: "Codegen", Path: "/devtools/codegen", Component: "devtools/codegen/index", Icon: "IconFile", Sort: 1, Visible: 1, Status: 1},
		}
		global.DB.Create(&menus)
		global.Logger.Info("Default menus created")

		// 给管理员角色分配所有菜单
		var adminRole model.Role
		global.DB.Where("role_key = ?", "admin").First(&adminRole)
		global.DB.Model(&adminRole).Association("Menus").Replace(&menus)
	}

	// 创建默认部门
	var deptCount int64
	global.DB.Model(&model.Department{}).Count(&deptCount)
	if deptCount == 0 {
		depts := []model.Department{
			{ID: 1, ParentID: 0, DeptName: "总公司", Leader: "管理员", Sort: 1, Status: 1},
			{ID: 2, ParentID: 1, DeptName: "技术部", Leader: "技术负责人", Sort: 1, Status: 1},
			{ID: 3, ParentID: 1, DeptName: "产品部", Leader: "产品负责人", Sort: 2, Status: 1},
			{ID: 4, ParentID: 1, DeptName: "运营部", Leader: "运营负责人", Sort: 3, Status: 1},
		}
		global.DB.Create(&depts)
		global.Logger.Info("Default departments created")
	}

	// 创建默认字典数据
	var dictCount int64
	global.DB.Model(&model.DictType{}).Count(&dictCount)
	if dictCount == 0 {
		dictTypes := []model.DictType{
			{DictName: "用户性别", DictType: "sys_user_sex", Status: 1},
			{DictName: "系统状态", DictType: "sys_status", Status: 1},
		}
		global.DB.Create(&dictTypes)

		dictData := []model.DictData{
			{DictType: "sys_user_sex", DictLabel: "男", DictValue: "1", DictSort: 1, Status: 1},
			{DictType: "sys_user_sex", DictLabel: "女", DictValue: "2", DictSort: 2, Status: 1},
			{DictType: "sys_status", DictLabel: "正常", DictValue: "1", DictSort: 1, Status: 1, TagType: "success"},
			{DictType: "sys_status", DictLabel: "停用", DictValue: "2", DictSort: 2, Status: 1, TagType: "danger"},
		}
		global.DB.Create(&dictData)
		global.Logger.Info("Default dict data created")
	}

	// 初始化 API 资源（所有受权限控制的 API 路由）
	var apiCount int64
	global.DB.Model(&model.API{}).Count(&apiCount)
	if apiCount == 0 {
		apis := []model.API{
			// 用户管理
			{Path: "/api/v1/users", Method: "GET", Group: "用户管理", Description: "获取用户列表"},
			{Path: "/api/v1/users/:id", Method: "GET", Group: "用户管理", Description: "获取用户详情"},
			{Path: "/api/v1/users", Method: "POST", Group: "用户管理", Description: "创建用户"},
			{Path: "/api/v1/users/:id", Method: "PUT", Group: "用户管理", Description: "更新用户"},
			{Path: "/api/v1/users/:id", Method: "DELETE", Group: "用户管理", Description: "删除用户"},
			{Path: "/api/v1/users/:id/status", Method: "PUT", Group: "用户管理", Description: "更新用户状态"},
			{Path: "/api/v1/users/:id/reset-password", Method: "PUT", Group: "用户管理", Description: "重置密码"},
			// 角色管理
			{Path: "/api/v1/roles", Method: "GET", Group: "角色管理", Description: "获取角色列表"},
			{Path: "/api/v1/roles/all", Method: "GET", Group: "角色管理", Description: "获取所有角色"},
			{Path: "/api/v1/roles/:id", Method: "GET", Group: "角色管理", Description: "获取角色详情"},
			{Path: "/api/v1/roles", Method: "POST", Group: "角色管理", Description: "创建角色"},
			{Path: "/api/v1/roles/:id", Method: "PUT", Group: "角色管理", Description: "更新角色"},
			{Path: "/api/v1/roles/:id", Method: "DELETE", Group: "角色管理", Description: "删除角色"},
			// 菜单管理
			{Path: "/api/v1/menus", Method: "GET", Group: "菜单管理", Description: "获取菜单树"},
			{Path: "/api/v1/menus/all", Method: "GET", Group: "菜单管理", Description: "获取所有菜单"},
			{Path: "/api/v1/menus/:id", Method: "GET", Group: "菜单管理", Description: "获取菜单详情"},
			{Path: "/api/v1/menus", Method: "POST", Group: "菜单管理", Description: "创建菜单"},
			{Path: "/api/v1/menus/:id", Method: "PUT", Group: "菜单管理", Description: "更新菜单"},
			{Path: "/api/v1/menus/:id", Method: "DELETE", Group: "菜单管理", Description: "删除菜单"},
			// 部门管理
			{Path: "/api/v1/departments", Method: "GET", Group: "部门管理", Description: "获取部门树"},
			{Path: "/api/v1/departments/:id", Method: "GET", Group: "部门管理", Description: "获取部门详情"},
			{Path: "/api/v1/departments", Method: "POST", Group: "部门管理", Description: "创建部门"},
			{Path: "/api/v1/departments/:id", Method: "PUT", Group: "部门管理", Description: "更新部门"},
			{Path: "/api/v1/departments/:id", Method: "DELETE", Group: "部门管理", Description: "删除部门"},
			// 操作日志
			{Path: "/api/v1/operation-logs", Method: "GET", Group: "操作日志", Description: "获取操作日志"},
			{Path: "/api/v1/operation-logs", Method: "DELETE", Group: "操作日志", Description: "清空操作日志"},
			// 字典管理
			{Path: "/api/v1/dict/types", Method: "GET", Group: "字典管理", Description: "获取字典类型列表"},
			{Path: "/api/v1/dict/types", Method: "POST", Group: "字典管理", Description: "创建字典类型"},
			{Path: "/api/v1/dict/types/:id", Method: "PUT", Group: "字典管理", Description: "更新字典类型"},
			{Path: "/api/v1/dict/types/:id", Method: "DELETE", Group: "字典管理", Description: "删除字典类型"},
			{Path: "/api/v1/dict/data", Method: "POST", Group: "字典管理", Description: "创建字典数据"},
			{Path: "/api/v1/dict/data/:id", Method: "PUT", Group: "字典管理", Description: "更新字典数据"},
			{Path: "/api/v1/dict/data/:id", Method: "DELETE", Group: "字典管理", Description: "删除字典数据"},
			// 系统监控
			{Path: "/api/v1/monitor/server", Method: "GET", Group: "系统监控", Description: "获取服务器信息"},
			// API 资源管理
			{Path: "/api/v1/apis", Method: "GET", Group: "API管理", Description: "获取API列表"},
			{Path: "/api/v1/apis/all", Method: "GET", Group: "API管理", Description: "获取所有API"},
			{Path: "/api/v1/apis/groups", Method: "GET", Group: "API管理", Description: "获取API分组"},
			{Path: "/api/v1/apis/:id", Method: "GET", Group: "API管理", Description: "获取API详情"},
			{Path: "/api/v1/apis", Method: "POST", Group: "API管理", Description: "创建API"},
			{Path: "/api/v1/apis/:id", Method: "PUT", Group: "API管理", Description: "更新API"},
			{Path: "/api/v1/apis/:id", Method: "DELETE", Group: "API管理", Description: "删除API"},
			// RBAC 权限管理
			{Path: "/api/v1/casbin/policies", Method: "GET", Group: "权限管理", Description: "获取角色权限"},
			{Path: "/api/v1/casbin/policies/all", Method: "GET", Group: "权限管理", Description: "获取所有策略"},
			{Path: "/api/v1/casbin/policies", Method: "PUT", Group: "权限管理", Description: "更新角色权限"},
			{Path: "/api/v1/casbin/role-apis", Method: "GET", Group: "权限管理", Description: "获取角色API列表"},
			{Path: "/api/v1/casbin/role-users", Method: "GET", Group: "权限管理", Description: "获取角色用户"},
			{Path: "/api/v1/casbin/sync", Method: "POST", Group: "权限管理", Description: "同步用户角色"},
		}
		global.DB.Create(&apis)
		global.Logger.Info("Default API resources created", zap.Int("count", len(apis)))
	}

	// 初始化 Casbin RBAC 策略
	initCasbinPolicies()
}

// initCasbinPolicies 初始化 Casbin 策略：角色-API 绑定 + 用户-角色 绑定
func initCasbinPolicies() {
	policies := global.Casbin.GetPolicy()
	if len(policies) > 0 {
		return // 已有策略，跳过
	}

	// ------ 编辑员 (editor) 策略：可查看和编辑，不可删除系统配置 ------
	editorPolicies := [][]string{
		// 用户管理（查看）
		{"editor", "/api/v1/users", "GET"},
		{"editor", "/api/v1/users/:id", "GET"},
		// 角色管理（查看）
		{"editor", "/api/v1/roles", "GET"},
		{"editor", "/api/v1/roles/all", "GET"},
		{"editor", "/api/v1/roles/:id", "GET"},
		// 菜单（查看）
		{"editor", "/api/v1/menus", "GET"},
		{"editor", "/api/v1/menus/all", "GET"},
		{"editor", "/api/v1/menus/:id", "GET"},
		// 部门（查看+编辑）
		{"editor", "/api/v1/departments", "GET"},
		{"editor", "/api/v1/departments/:id", "GET"},
		{"editor", "/api/v1/departments", "POST"},
		{"editor", "/api/v1/departments/:id", "PUT"},
		// 操作日志（查看）
		{"editor", "/api/v1/operation-logs", "GET"},
		// 字典（查看+编辑）
		{"editor", "/api/v1/dict/types", "GET"},
		{"editor", "/api/v1/dict/types", "POST"},
		{"editor", "/api/v1/dict/types/:id", "PUT"},
		{"editor", "/api/v1/dict/data", "POST"},
		{"editor", "/api/v1/dict/data/:id", "PUT"},
		// 系统监控
		{"editor", "/api/v1/monitor/server", "GET"},
	}

	// ------ 观察者 (viewer) 策略：仅查看 ------
	viewerPolicies := [][]string{
		{"viewer", "/api/v1/users", "GET"},
		{"viewer", "/api/v1/users/:id", "GET"},
		{"viewer", "/api/v1/roles", "GET"},
		{"viewer", "/api/v1/roles/all", "GET"},
		{"viewer", "/api/v1/roles/:id", "GET"},
		{"viewer", "/api/v1/menus", "GET"},
		{"viewer", "/api/v1/menus/all", "GET"},
		{"viewer", "/api/v1/departments", "GET"},
		{"viewer", "/api/v1/departments/:id", "GET"},
		{"viewer", "/api/v1/operation-logs", "GET"},
		{"viewer", "/api/v1/dict/types", "GET"},
		{"viewer", "/api/v1/monitor/server", "GET"},
	}

	global.Casbin.AddPolicies(editorPolicies)
	global.Casbin.AddPolicies(viewerPolicies)

	// ------ 用户-角色绑定 (g 策略) ------
	// 从数据库同步（admin 用户绑定 admin 角色）
	type userRole struct {
		Username string
		RoleKey  string
	}
	var urs []userRole
	global.DB.Raw(`
		SELECT u.username, r.role_key 
		FROM sys_users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN sys_roles r ON r.id = ur.role_id
		WHERE u.status = 1 AND r.status = 1
	`).Scan(&urs)

	var groupingRules [][]string
	for _, ur := range urs {
		groupingRules = append(groupingRules, []string{ur.Username, ur.RoleKey})
	}
	if len(groupingRules) > 0 {
		global.Casbin.AddGroupingPolicies(groupingRules)
	}

	global.Casbin.SavePolicy()
	global.Logger.Info("Casbin policies initialized",
		zap.Int("editorRules", len(editorPolicies)),
		zap.Int("viewerRules", len(viewerPolicies)),
		zap.Int("userRoleBindings", len(groupingRules)),
	)

	// ------ 系统配置种子数据 ------
	var configCount int64
	global.DB.Model(&model.SysConfig{}).Count(&configCount)
	if configCount == 0 {
		configs := []model.SysConfig{
			{ConfigKey: "site_name", ConfigValue: "GoAdminX", ConfigName: "站点名称"},
			{ConfigKey: "site_subtitle", ConfigValue: "Enterprise Admin Platform", ConfigName: "站点副标题"},
			{ConfigKey: "site_footer", ConfigValue: "GoAdminX Enterprise Admin Platform", ConfigName: "页脚版权信息"},
			{ConfigKey: "login_captcha_enabled", ConfigValue: "false", ConfigName: "登录验证码开关"},
			{ConfigKey: "register_enabled", ConfigValue: "false", ConfigName: "开放注册"},
			{ConfigKey: "login_max_retry", ConfigValue: "5", ConfigName: "登录失败冻结次数"},
			{ConfigKey: "password_min_length", ConfigValue: "6", ConfigName: "密码最小长度"},
			{ConfigKey: "password_expire_days", ConfigValue: "0", ConfigName: "密码过期天数(0=永不过期)"},
			{ConfigKey: "upload_max_size", ConfigValue: "10", ConfigName: "上传文件最大(MB)"},
			{ConfigKey: "upload_allowed_types", ConfigValue: "jpg,jpeg,png,gif,pdf,doc,docx,xls,xlsx", ConfigName: "允许上传类型"},
			{ConfigKey: "notify_sound_enabled", ConfigValue: "true", ConfigName: "系统音效提示"},
			{ConfigKey: "default_language", ConfigValue: "zh-CN", ConfigName: "系统默认语言"},
		}
		global.DB.Create(&configs)
		global.Logger.Info("Default system configs created", zap.Int("count", len(configs)))
	}
}

