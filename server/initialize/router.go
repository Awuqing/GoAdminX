package initialize

import (
	"admin-server/api"
	"admin-server/middleware"

	"github.com/gin-gonic/gin"
)

// InitRouter 初始化路由
func InitRouter() *gin.Engine {
	r := gin.New()

	// 全局中间件
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimit(100, 200)) // 每秒100请求，桶容量200
	r.Use(middleware.OperationLogger()) // 自动记录写操作日志

	// API实例
	authAPI := api.NewAuthAPI()
	userAPI := api.NewUserAPI()
	roleAPI := api.NewRoleAPI()
	menuAPI := api.NewMenuAPI()
	deptAPI := api.NewDepartmentAPI()
	logAPI := api.NewOperationLogAPI()
	uploadAPI := api.NewUploadAPI()
	dictAPI := api.NewDictAPI()
	monitorAPI := api.NewMonitorAPI()
	profileAPI := api.NewProfileAPI()
	apiResourceAPI := api.NewAPIResourceAPI()
	casbinAPI := api.NewCasbinAPI()
	orgAPI := api.NewOrganizationAPI()
	_ = orgAPI // retained for backend middleware, frontend pages removed
	tenantAPI := api.NewTenantAPI()
	_ = tenantAPI // retained for backend middleware, frontend pages removed
	dataCenterAPI := api.NewDataCenterAPI()
	_ = dataCenterAPI // retained for potential API use, frontend pages removed
	cmsAPI := api.NewCmsAPI()
	paymentAPI := api.NewPaymentAPI()
	_ = paymentAPI // retained for backend reference, frontend pages removed

	// 公共路由（无需认证）
	public := r.Group("/api/v1")
	{
		public.POST("/auth/login", authAPI.Login)
	}

	// 需要认证的路由
	auth := r.Group("/api/v1")
	auth.Use(middleware.JWTAuth())
	{
		// 认证相关
		auth.POST("/auth/logout", authAPI.Logout)
		auth.GET("/auth/info", authAPI.GetUserInfo)
		auth.PUT("/auth/password", authAPI.ChangePassword)

		// 文件上传
		auth.POST("/upload", uploadAPI.Upload)

		// 个人中心
		auth.GET("/profile", profileAPI.GetProfile)
		auth.PUT("/profile", profileAPI.UpdateProfile)
		auth.PUT("/profile/avatar", profileAPI.UpdateAvatar)

		// 字典数据查询（公共，登录即可）
		auth.GET("/dict/data", dictAPI.ListData)
	}

	// 需要认证 + 权限检查的路由
	authorized := r.Group("/api/v1")
	authorized.Use(middleware.JWTAuth())
	authorized.Use(middleware.CasbinAuth())
	{
		// 用户管理
		authorized.GET("/users", userAPI.List)
		authorized.GET("/users/:id", userAPI.GetByID)
		authorized.POST("/users", userAPI.Create)
		authorized.PUT("/users/:id", userAPI.Update)
		authorized.DELETE("/users/:id", userAPI.Delete)
		authorized.PUT("/users/:id/status", userAPI.UpdateStatus)
		authorized.PUT("/users/:id/reset-password", userAPI.ResetPassword)

		// 角色管理
		authorized.GET("/roles", roleAPI.List)
		authorized.GET("/roles/all", roleAPI.ListAll)
		authorized.GET("/roles/:id", roleAPI.GetByID)
		authorized.POST("/roles", roleAPI.Create)
		authorized.PUT("/roles/:id", roleAPI.Update)
		authorized.DELETE("/roles/:id", roleAPI.Delete)

		// 菜单管理
		authorized.GET("/menus", menuAPI.ListTree)
		authorized.GET("/menus/all", menuAPI.ListAll)
		authorized.GET("/menus/:id", menuAPI.GetByID)
		authorized.POST("/menus", menuAPI.Create)
		authorized.PUT("/menus/:id", menuAPI.Update)
		authorized.DELETE("/menus/:id", menuAPI.Delete)

		// 部门管理
		authorized.GET("/departments", deptAPI.ListTree)
		authorized.GET("/departments/:id", deptAPI.GetByID)
		authorized.POST("/departments", deptAPI.Create)
		authorized.PUT("/departments/:id", deptAPI.Update)
		authorized.DELETE("/departments/:id", deptAPI.Delete)

		// 操作日志
		authorized.GET("/operation-logs", logAPI.List)
		authorized.DELETE("/operation-logs", logAPI.DeleteAll)

		// 字典管理
		authorized.GET("/dict/types", dictAPI.ListTypes)
		authorized.POST("/dict/types", dictAPI.CreateType)
		authorized.PUT("/dict/types/:id", dictAPI.UpdateType)
		authorized.DELETE("/dict/types/:id", dictAPI.DeleteType)
		authorized.POST("/dict/data", dictAPI.CreateData)
		authorized.PUT("/dict/data/:id", dictAPI.UpdateData)
		authorized.DELETE("/dict/data/:id", dictAPI.DeleteData)

		// 系统监控
		authorized.GET("/monitor/server", monitorAPI.ServerInfo)

		// API 资源管理
		authorized.GET("/apis", apiResourceAPI.List)
		authorized.GET("/apis/all", apiResourceAPI.ListAll)
		authorized.GET("/apis/groups", apiResourceAPI.ListGroups)
		authorized.GET("/apis/:id", apiResourceAPI.GetByID)
		authorized.POST("/apis", apiResourceAPI.Create)
		authorized.PUT("/apis/:id", apiResourceAPI.Update)
		authorized.DELETE("/apis/:id", apiResourceAPI.Delete)

		// RBAC 权限策略管理
		authorized.GET("/casbin/policies", casbinAPI.GetPolicies)
		authorized.GET("/casbin/policies/all", casbinAPI.GetAllPolicies)
		authorized.PUT("/casbin/policies", casbinAPI.UpdatePolicies)
		authorized.GET("/casbin/role-apis", casbinAPI.GetRoleAPIs)
		authorized.GET("/casbin/role-users", casbinAPI.GetRoleUsers)
		authorized.POST("/casbin/sync", casbinAPI.SyncRoleUsers)

		// CMS 分类
		authorized.GET("/cms/categories", cmsAPI.ListCategories)
		authorized.POST("/cms/categories", cmsAPI.CreateCategory)
		authorized.PUT("/cms/categories/:id", cmsAPI.UpdateCategory)
		authorized.DELETE("/cms/categories/:id", cmsAPI.DeleteCategory)

		// CMS 文章
		authorized.GET("/cms/articles", cmsAPI.ListArticles)
		authorized.GET("/cms/articles/:id", cmsAPI.GetArticle)
		authorized.POST("/cms/articles", cmsAPI.CreateArticle)
		authorized.PUT("/cms/articles/:id", cmsAPI.UpdateArticle)
		authorized.DELETE("/cms/articles/:id", cmsAPI.DeleteArticle)
		authorized.PUT("/cms/articles/:id/publish", cmsAPI.PublishArticle)

		// CMS 标签
		authorized.GET("/cms/tags", cmsAPI.ListTags)
		authorized.POST("/cms/tags", cmsAPI.CreateTag)
		authorized.PUT("/cms/tags/:id", cmsAPI.UpdateTag)
		authorized.DELETE("/cms/tags/:id", cmsAPI.DeleteTag)

		// 系统配置
		authorized.GET("/system/configs", api.GetSysConfigs)
		authorized.PUT("/system/configs", api.SaveSysConfigs)

		// 通知消息中心
		authorized.GET("/notifications", api.ListNotifications)
		authorized.GET("/notifications/unread", api.GetUnreadCount)
		authorized.PUT("/notifications/:id/read", api.MarkRead)
		authorized.PUT("/notifications/read-all", api.MarkAllRead)
		authorized.POST("/notifications", api.SendNotification)
		authorized.DELETE("/notifications/:id", api.DeleteNotification)

		// 定时任务
		authorized.GET("/jobs", api.ListJobs)
		authorized.POST("/jobs", api.CreateJob)
		authorized.PUT("/jobs/:id", api.UpdateJob)
		authorized.DELETE("/jobs/:id", api.DeleteJob)
		authorized.PUT("/jobs/:id/toggle", api.ToggleJobStatus)
		authorized.POST("/jobs/:id/run", api.RunJobNow)
		authorized.GET("/job-logs", api.ListJobLogs)

		// 工作流/审批
		authorized.GET("/workflows", api.ListWorkflows)
		authorized.POST("/workflows", api.CreateWorkflow)
		authorized.PUT("/workflows/:id", api.UpdateWorkflow)
		authorized.DELETE("/workflows/:id", api.DeleteWorkflow)
		authorized.GET("/workflow-instances", api.ListWorkflowInstances)
		authorized.POST("/workflow-instances", api.StartWorkflow)
		authorized.PUT("/workflow-instances/:id/approve", api.ApproveInstance)
		authorized.GET("/workflow-instances/:id/records", api.GetInstanceRecords)
		authorized.GET("/workflow-todos", api.GetMyTodos)

		// 工单系统
		authorized.GET("/tickets", api.ListTickets)
		authorized.GET("/tickets/:id", api.GetTicket)
		authorized.POST("/tickets", api.CreateTicket)
		authorized.PUT("/tickets/:id", api.UpdateTicket)
		authorized.DELETE("/tickets/:id", api.DeleteTicket)
		authorized.POST("/tickets/:id/comments", api.AddTicketComment)
		authorized.GET("/tickets/summary", api.TicketSummary)

		// 代码生成器
		authorized.GET("/codegen/tables", api.CodegenListTables)
		authorized.GET("/codegen/tables/:table/columns", api.CodegenGetColumns)
		authorized.POST("/codegen/generate", api.CodegenGenerate)

		// 数据导出
		authorized.GET("/export/users", api.ExportUsers)
		authorized.GET("/export/tickets", api.ExportTickets)

		// SSE 实时通知
		authorized.GET("/sse/notifications", api.SSENotifications)

		// 仪表盘统计
		authorized.GET("/dashboard/stats", api.DashboardStats)

		// 代码生成器 - 写入项目
		authorized.POST("/codegen/write", api.CodegenWrite)

		// CSV 导入
		authorized.POST("/import/users", api.ImportUsers)
	}

	return r
}

