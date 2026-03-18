// i18n locale system
const locales: Record<string, Record<string, string>> = {
  'zh-CN': {
    // Layout
    'nav.dashboard': '工作台',
    'nav.system': '系统管理',
    'nav.system.user': '用户管理',
    'nav.system.role': '角色管理',
    'nav.system.menu': '菜单管理',
    'nav.system.department': '部门管理',
    'nav.system.dict': '字典管理',
    'nav.system.monitor': '系统监控',
    'nav.system.log': '操作日志',
    'nav.system.api': 'API 资源',
    'nav.system.setting': '系统配置',
    'nav.system.notification': '通知中心',
    'nav.system.job': '定时任务',
    'nav.workflow': '工作流引擎',
    'nav.cms': '内容管理',
    'nav.cms.article': '文章管理',
    'nav.cms.category': '分类管理',
    'nav.cms.tag': '标签管理',
    'nav.ticket': '工单系统',
    'nav.devtools': '开发者工具',
    'nav.devtools.codegen': '代码生成器',

    // Common
    'common.save': '保存',
    'common.cancel': '取消',
    'common.confirm': '确认',
    'common.delete': '删除',
    'common.edit': '编辑',
    'common.create': '创建',
    'common.search': '搜索',
    'common.reset': '重置',
    'common.export': '导出',
    'common.import': '导入',
    'common.status': '状态',
    'common.operation': '操作',
    'common.success': '操作成功',
    'common.failed': '操作失败',
    'common.loading': '加载中...',
    'common.noData': '暂无数据',
    'common.total': '共 {total} 条',

    // Auth
    'auth.login': '登录',
    'auth.logout': '退出登录',
    'auth.logoutConfirm': '确定要退出当前会话吗？',
    'auth.username': '用户名',
    'auth.password': '密码',
    'auth.remember': '记住密码',

    // Dashboard
    'dashboard.greeting.morning': '早安',
    'dashboard.greeting.afternoon': '午安',
    'dashboard.greeting.evening': '晚上好',
    'dashboard.users': '系统用户数',
    'dashboard.roles': '系统角色数',
    'dashboard.articles': 'CMS 文章数',
    'dashboard.tickets': '工单总数',
    'dashboard.openTickets': '待处理工单',
    'dashboard.pendingApprovals': '待审批流程',
    'dashboard.activeJobs': '运行中任务',
    'dashboard.workflows': '工作流定义',

    // User
    'user.title': '用户管理',
    'user.create': '创建用户',
    'user.nickname': '昵称',
    'user.email': '邮箱',
    'user.phone': '手机号',
    'user.status.active': '正常',
    'user.status.disabled': '停用',
    'user.resetPassword': '重置密码',

    // Profile
    'profile.title': '个人中心',
    'profile.changePassword': '修改密码',
    'profile.oldPassword': '当前密码',
    'profile.newPassword': '新密码',
    'profile.confirmPassword': '确认新密码',
    'profile.uploadAvatar': '上传头像',

    // CMS
    'cms.article.title': '文章管理',
    'cms.article.create': '撰写文章',
    'cms.article.status.draft': '草稿',
    'cms.article.status.pending': '待审核',
    'cms.article.status.published': '已发布',
    'cms.article.status.archived': '已下架',

    // Notification
    'notification.title': '通知中心',
    'notification.markAllRead': '全部已读',
    'notification.type.system': '系统公告',
    'notification.type.personal': '个人消息',
    'notification.type.todo': '待办提醒',

    // Theme
    'theme.light': '浅色模式',
    'theme.dark': '深色模式',
  },
  'en-US': {
    // Layout
    'nav.dashboard': 'Dashboard',
    'nav.system': 'System',
    'nav.system.user': 'Users',
    'nav.system.role': 'Roles',
    'nav.system.menu': 'Menus',
    'nav.system.department': 'Departments',
    'nav.system.dict': 'Dictionary',
    'nav.system.monitor': 'Monitor',
    'nav.system.log': 'Logs',
    'nav.system.api': 'API Resources',
    'nav.system.setting': 'Settings',
    'nav.system.notification': 'Notifications',
    'nav.system.job': 'Scheduled Jobs',
    'nav.workflow': 'Workflows',
    'nav.cms': 'CMS',
    'nav.cms.article': 'Articles',
    'nav.cms.category': 'Categories',
    'nav.cms.tag': 'Tags',
    'nav.ticket': 'Tickets',
    'nav.devtools': 'DevTools',
    'nav.devtools.codegen': 'Code Generator',

    // Common
    'common.save': 'Save',
    'common.cancel': 'Cancel',
    'common.confirm': 'Confirm',
    'common.delete': 'Delete',
    'common.edit': 'Edit',
    'common.create': 'Create',
    'common.search': 'Search',
    'common.reset': 'Reset',
    'common.export': 'Export',
    'common.import': 'Import',
    'common.status': 'Status',
    'common.operation': 'Actions',
    'common.success': 'Success',
    'common.failed': 'Failed',
    'common.loading': 'Loading...',
    'common.noData': 'No data',
    'common.total': 'Total {total}',

    // Auth
    'auth.login': 'Login',
    'auth.logout': 'Logout',
    'auth.logoutConfirm': 'Are you sure you want to log out?',
    'auth.username': 'Username',
    'auth.password': 'Password',
    'auth.remember': 'Remember me',

    // Dashboard
    'dashboard.greeting.morning': 'Good morning',
    'dashboard.greeting.afternoon': 'Good afternoon',
    'dashboard.greeting.evening': 'Good evening',
    'dashboard.users': 'Users',
    'dashboard.roles': 'Roles',
    'dashboard.articles': 'Articles',
    'dashboard.tickets': 'Tickets',
    'dashboard.openTickets': 'Open Tickets',
    'dashboard.pendingApprovals': 'Pending Approvals',
    'dashboard.activeJobs': 'Active Jobs',
    'dashboard.workflows': 'Workflows',

    // User
    'user.title': 'User Management',
    'user.create': 'Create User',
    'user.nickname': 'Nickname',
    'user.email': 'Email',
    'user.phone': 'Phone',
    'user.status.active': 'Active',
    'user.status.disabled': 'Disabled',
    'user.resetPassword': 'Reset Password',

    // Profile
    'profile.title': 'Profile',
    'profile.changePassword': 'Change Password',
    'profile.oldPassword': 'Current Password',
    'profile.newPassword': 'New Password',
    'profile.confirmPassword': 'Confirm Password',
    'profile.uploadAvatar': 'Upload Avatar',

    // CMS
    'cms.article.title': 'Articles',
    'cms.article.create': 'Write Article',
    'cms.article.status.draft': 'Draft',
    'cms.article.status.pending': 'Pending',
    'cms.article.status.published': 'Published',
    'cms.article.status.archived': 'Archived',

    // Notification
    'notification.title': 'Notifications',
    'notification.markAllRead': 'Mark All Read',
    'notification.type.system': 'System',
    'notification.type.personal': 'Personal',
    'notification.type.todo': 'Todo',

    // Theme
    'theme.light': 'Light Mode',
    'theme.dark': 'Dark Mode',
  },
};

export default locales;
