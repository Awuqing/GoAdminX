import { useState, useEffect, useRef } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import {
  Layout as ArcoLayout, Menu, Dropdown, Avatar, Breadcrumb, Message, Modal,
  Typography, Space, Divider, Badge, Tooltip, Select
} from '@arco-design/web-react';
import {
  IconDashboard, IconSettings, IconUser, IconUserGroup, IconMenu as IconMenuIcon,
  IconMindMapping, IconFile, IconMenuFold, IconMenuUnfold, IconPoweroff,
  IconLock, IconSafe, IconNotification, IconFullscreen, IconFullscreenExit,
  IconApps, IconMoon, IconSun, IconLanguage
} from '@arco-design/web-react/icon';
import { useUserStore } from '../store/user';
import { logout as logoutApi } from '../api/auth';

const Sider = ArcoLayout.Sider;
const Header = ArcoLayout.Header;
const Footer = ArcoLayout.Footer;
const Content = ArcoLayout.Content;
const MenuItem = Menu.Item;
const SubMenu = Menu.SubMenu;

const iconMap: Record<string, any> = {
  IconDashboard: <IconDashboard />,
  IconSettings: <IconSettings />,
  IconUser: <IconUser />,
  IconUserGroup: <IconUserGroup />,
  IconMenu: <IconMenuIcon />,
  IconMindMapping: <IconMindMapping />,
  IconFile: <IconFile />,
  IconSafe: <IconSafe />,
};

export default function Layout() {
  const navigate = useNavigate();
  const location = useLocation();
  const { userInfo, menus, logout } = useUserStore();
  const [collapsed, setCollapsed] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [unreadCount, setUnreadCount] = useState(0);
  const [darkMode, setDarkMode] = useState(() => {
    const saved = localStorage.getItem('darkMode');
    return saved === 'true';
  });
  const [lang, setLang] = useState(() => localStorage.getItem('lang') || 'zh-CN');
  const sseRef = useRef<EventSource | null>(null);

  // Restore dark mode on mount
  useEffect(() => {
    if (darkMode) {
      document.body.setAttribute('arco-theme', 'dark');
    }
  }, []);

  // SSE real-time notification
  useEffect(() => {
    const token = localStorage.getItem('token');
    if (!token) return;
    const baseUrl = (import.meta as any).env?.VITE_API_BASE_URL || '';
    const url = `${baseUrl}/api/v1/sse/notifications?token=${token}`;
    const es = new EventSource(url);
    es.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data);
        if (data.unread !== undefined) setUnreadCount(data.unread);
      } catch {}
    };
    es.onerror = () => { /* reconnect is automatic */ };
    sseRef.current = es;
    return () => { es.close(); };
  }, []);

  // Dark mode toggle with persistence
  const toggleDarkMode = () => {
    const next = !darkMode;
    setDarkMode(next);
    localStorage.setItem('darkMode', String(next));
    if (next) {
      document.body.setAttribute('arco-theme', 'dark');
    } else {
      document.body.removeAttribute('arco-theme');
    }
  };

  // Language change with persistence
  const handleLangChange = (newLang: string) => {
    setLang(newLang);
    localStorage.setItem('lang', newLang);
  };

  const handleMenuClick = (key: string) => {
    navigate(key);
  };

  const handleLogout = () => {
    Modal.confirm({
      title: '安全退出确认',
      content: '您确定要退出当前会话吗？未保存的数据将会丢失。',
      okText: '确认退出',
      cancelText: '取消',
      onOk: async () => {
        try {
          await logoutApi();
        } catch (e) { /* ignore */ }
        logout();
        navigate('/login');
        Message.success('已安全退出系统');
      },
    });
  };

  const toggleFullscreen = () => {
    if (!document.fullscreenElement) {
      document.documentElement.requestFullscreen().then(() => setIsFullscreen(true));
    } else {
      document.exitFullscreen().then(() => setIsFullscreen(false));
    }
  };

  const getBreadcrumb = () => {
    const pathMap: Record<string, string> = {
      '/dashboard': '工作台',
      '/system': '系统管理',
      '/system/user': '用户管理',
      '/system/role': '角色管理',
      '/system/menu': '菜单管理',
      '/system/department': '部门管理',
      '/system/dict': '字典管理',
      '/system/monitor': '系统监控',
      '/system/log': '操作日志',
      '/system/api': 'API 资源',
      '/system/setting': '系统配置',
      '/system/notification': '通知中心',
      '/system/job': '定时任务',
      '/profile': '个人中心',
      '/cms': '内容管理',
      '/cms/article': '文章管理',
      '/cms/category': '分类管理',
      '/cms/tag': '标签管理',
      '/workflow': '工作流引擎',
      '/ticket': '工单系统',
      '/devtools': '开发者工具',
      '/devtools/codegen': '代码生成器',
    };
    const parts = location.pathname.split('/').filter(Boolean);
    const items: { title: string; path: string }[] = [{ title: '首页', path: '/dashboard' }];
    let currentPath = '';
    parts.forEach((part) => {
      currentPath += `/${part}`;
      if (pathMap[currentPath]) {
        items.push({ title: pathMap[currentPath], path: currentPath });
      }
    });
    return items;
  };

  const renderMenuItems = (menuList: any[]) => {
    return menuList
      .filter((item: any) => item.visible === 1 && item.menuType !== 3)
      .map((item: any) => {
        if (item.children && item.children.length > 0) {
          const visibleChildren = item.children.filter((c: any) => c.visible === 1 && c.menuType !== 3);
          if (visibleChildren.length > 0) {
            return (
              <SubMenu
                key={item.path || `sub-${item.id}`}
                title={<span>{iconMap[item.icon]} {item.title}</span>}
              >
                {renderMenuItems(item.children)}
              </SubMenu>
            );
          }
        }
        return (
          <MenuItem key={item.path}>
            {iconMap[item.icon]} {item.title}
          </MenuItem>
        );
      });
  };

  const getGreeting = () => {
    const hour = new Date().getHours();
    if (hour < 9) return '早安';
    if (hour < 12) return '上午好';
    if (hour < 14) return '午安';
    if (hour < 18) return '下午好';
    return '晚上好';
  };

  const dropList = (
    <Menu onClickMenuItem={(key) => {
      if (key === 'logout') handleLogout();
      else if (key === 'profile') navigate('/profile');
      else if (key === 'password') navigate('/profile');
    }}>
      <div style={{ padding: '12px 20px', borderBottom: '1px solid var(--color-border)' }}>
        <Typography.Text bold>{userInfo?.nickname || userInfo?.username || '管理员'}</Typography.Text>
        <br />
        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
          系统管理员
        </Typography.Text>
      </div>
      <MenuItem key="profile"><IconUser style={{ marginRight: 8, color: 'rgb(var(--primary-6))' }} />个人中心</MenuItem>
      <MenuItem key="password"><IconLock style={{ marginRight: 8, color: 'rgb(var(--warning-6))' }} />修改密码</MenuItem>
      <Divider style={{ margin: '4px 0' }} />
      <Menu.Item key="logout"><IconPoweroff style={{ marginRight: 8, color: 'rgb(var(--danger-6))' }} />退出登录</Menu.Item>
    </Menu>
  );

  const breadcrumbItems = getBreadcrumb();

  return (
    <ArcoLayout style={{ height: '100vh' }}>
      {/* Light-theme Sider */}
      <Sider
        collapsed={collapsed}
        onCollapse={setCollapsed}
        collapsible
        trigger={null}
        breakpoint="xl"
        width={220}
        collapsedWidth={48}
        style={{
          overflow: 'auto',
          background: '#fff',
          boxShadow: '2px 0 8px 0 rgba(29,35,41,0.05)',
        }}
      >
        {/* Logo */}
        <div style={{
          height: 60,
          display: 'flex',
          alignItems: 'center',
          justifyContent: collapsed ? 'center' : 'flex-start',
          padding: collapsed ? '0' : '0 20px',
          borderBottom: '1px solid var(--color-border)',
        }}>
          <div style={{
            width: 32,
            height: 32,
            borderRadius: 8,
            background: 'linear-gradient(135deg, rgb(var(--primary-5)), rgb(var(--primary-7)))',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            flexShrink: 0,
          }}>
            <IconSafe style={{ fontSize: 18, color: '#fff' }} />
          </div>
          {!collapsed && (
            <div style={{ marginLeft: 12, overflow: 'hidden' }}>
              <Typography.Title heading={6} style={{
                margin: 0,
                whiteSpace: 'nowrap',
                fontSize: 15,
                fontWeight: 700,
                letterSpacing: 0.5,
                color: 'var(--color-text-1)',
              }}>
                GoAdminX
              </Typography.Title>
              <Typography.Text type="secondary" style={{
                fontSize: 11,
                whiteSpace: 'nowrap',
              }}>
                Enterprise Platform
              </Typography.Text>
            </div>
          )}
        </div>

        {/* Light-theme Menu */}
        <Menu
          selectedKeys={[location.pathname]}
          defaultOpenKeys={['/system']}
          onClickMenuItem={handleMenuClick}
          collapse={collapsed}
          style={{ width: '100%', border: 'none' }}
          levelIndent={28}
        >
          {menus.length > 0 ? renderMenuItems(menus) : (
            <>
              <MenuItem key="/dashboard"><IconDashboard /> 工作台</MenuItem>
              <SubMenu key="/system" title={<span><IconSettings /> 系统管理</span>}>
                <MenuItem key="/system/user"><IconUser /> 用户管理</MenuItem>
                <MenuItem key="/system/role"><IconUserGroup /> 角色管理</MenuItem>
                <MenuItem key="/system/menu"><IconMenuIcon /> 菜单管理</MenuItem>
                <MenuItem key="/system/department"><IconMindMapping /> 部门管理</MenuItem>
                <MenuItem key="/system/dict"><IconSafe /> 字典管理</MenuItem>
                <MenuItem key="/system/monitor"><IconDashboard /> 系统监控</MenuItem>
                <MenuItem key="/system/log"><IconFile /> 操作日志</MenuItem>
              </SubMenu>
            </>
          )}
        </Menu>

        {/* Sider Footer - Version */}
        {!collapsed && (
          <div style={{
            position: 'absolute',
            bottom: 0,
            width: '100%',
            padding: '12px 20px',
            borderTop: '1px solid var(--color-border)',
          }}>
            <Typography.Text type="secondary" style={{ fontSize: 11 }}>
              GoAdminX v3.0
            </Typography.Text>
          </div>
        )}
      </Sider>

      <ArcoLayout>
        {/* Header */}
        <Header style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          paddingLeft: 20,
          paddingRight: 20,
          borderBottom: '1px solid var(--color-border)',
          height: 60,
          background: '#fff',
        }}>
          {/* Left: collapse + breadcrumb */}
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <Tooltip content={collapsed ? '展开菜单' : '收起菜单'}>
              <span
                onClick={() => setCollapsed(!collapsed)}
                style={{
                  cursor: 'pointer',
                  fontSize: 18,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  width: 32,
                  height: 32,
                  borderRadius: 4,
                  color: 'var(--color-text-2)',
                }}
              >
                {collapsed ? <IconMenuUnfold /> : <IconMenuFold />}
              </span>
            </Tooltip>
            <Breadcrumb>
              {breadcrumbItems.map((item, idx) => (
                <Breadcrumb.Item key={idx}>
                  {idx < breadcrumbItems.length - 1 ? (
                    <a onClick={() => navigate(item.path)}>{item.title}</a>
                  ) : item.title}
                </Breadcrumb.Item>
              ))}
            </Breadcrumb>
          </div>

          {/* Right: toolbar + user */}
          <Space size={4}>
            {/* Language switch */}
            <Select size="small" value={lang} onChange={handleLangChange}
              style={{ width: 80 }} bordered={false}
              options={[
                { label: '中文', value: 'zh-CN' },
                { label: 'EN', value: 'en-US' },
              ]} />

            {/* Dark mode toggle */}
            <Tooltip content={darkMode ? '浅色模式' : '深色模式'}>
              <span onClick={toggleDarkMode} style={{
                cursor: 'pointer', display: 'flex', alignItems: 'center',
                justifyContent: 'center', width: 36, height: 36, borderRadius: 4,
                fontSize: 18, color: 'var(--color-text-2)',
              }}>
                {darkMode ? <IconSun /> : <IconMoon />}
              </span>
            </Tooltip>

            {/* Notification badge (SSE-powered) */}
            <Tooltip content="通知中心">
              <Badge count={unreadCount} dot={unreadCount > 0}>
                <span onClick={() => navigate('/system/notification')} style={{
                  cursor: 'pointer', display: 'flex', alignItems: 'center',
                  justifyContent: 'center', width: 36, height: 36, borderRadius: 4,
                  fontSize: 18, color: 'var(--color-text-2)',
                }}>
                  <IconNotification />
                </span>
              </Badge>
            </Tooltip>

            {/* Fullscreen */}
            <Tooltip content={isFullscreen ? '退出全屏' : '全屏模式'}>
              <span onClick={toggleFullscreen} style={{
                cursor: 'pointer', display: 'flex', alignItems: 'center',
                justifyContent: 'center', width: 36, height: 36, borderRadius: 4,
                fontSize: 18, color: 'var(--color-text-2)',
              }}>
                {isFullscreen ? <IconFullscreenExit /> : <IconFullscreen />}
              </span>
            </Tooltip>

            <Divider type="vertical" style={{ margin: '0 8px' }} />

            {/* User dropdown */}
            <Dropdown droplist={dropList} position="br">
              <div style={{
                display: 'flex',
                alignItems: 'center',
                gap: 10,
                cursor: 'pointer',
                padding: '4px 12px 4px 4px',
                borderRadius: 20,
              }}>
                <Avatar size={30} style={{
                  backgroundColor: 'rgb(var(--primary-6))',
                  fontSize: 13,
                  fontWeight: 600,
                }}>
                  {userInfo?.nickname?.[0] || userInfo?.username?.[0] || 'A'}
                </Avatar>
                <Typography.Text style={{ fontSize: 13, fontWeight: 500 }}>
                  {getGreeting()}, {userInfo?.nickname || userInfo?.username || '管理员'}
                </Typography.Text>
              </div>
            </Dropdown>
          </Space>
        </Header>

        {/* Content */}
        <Content style={{
          padding: 20,
          overflow: 'auto',
          background: 'var(--color-fill-2)',
        }}>
          <Outlet />
        </Content>

        {/* Footer */}
        <Footer style={{
          height: 40,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          borderTop: '1px solid var(--color-border)',
          background: '#fff',
        }}>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            GoAdminX Enterprise Admin Platform {new Date().getFullYear()} Powered by React and Arco Design
          </Typography.Text>
        </Footer>
      </ArcoLayout>
    </ArcoLayout>
  );
}
