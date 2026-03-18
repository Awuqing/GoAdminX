import React, { lazy, Suspense } from 'react';
import { Route, Navigate } from 'react-router-dom';
import FallbackLoading from '../components/FallbackLoading';

// Vite 特性：动态导入所有 pages 下的 tsx 文件
const modules = import.meta.glob('../pages/**/*.tsx');

// 将组件路径映射为 lazy 组件
export const loadComponent = (componentPath: string) => {
  // 补全路径格式，例如把 "system/user/index" 变成 "../pages/system/user/index.tsx"
  const path = `../pages/${componentPath}.tsx`;
  const importFn = modules[path] as () => Promise<any>;
  
  if (!importFn) {
    console.warn(`[Router] 找不到组件路径: ${path}`);
    return lazy(() => import('../pages/error/404'));
  }
  
  return lazy(importFn);
};

// 递归生成动态路由
export const generateDynamicRoutes = (menus: any[]) => {
  const routes: React.ReactNode[] = [];

  const traverse = (menuList: any[]) => {
    menuList.forEach((menu) => {
      // menuType: 1(目录), 2(菜单), 3(按钮)
      // 只有菜单类型且有 component 的才生成 Route
      if (menu.menuType === 2 && menu.component && menu.path) {
        const Component = loadComponent(menu.component);
        // 去除 path 前面的斜杠（如果作为嵌套路由使用）
        const routePath = menu.path.startsWith('/') ? menu.path.slice(1) : menu.path;
        
        routes.push(
          <Route
            key={menu.path}
            path={routePath}
            element={
              <Suspense fallback={<FallbackLoading />}>
                <Component />
              </Suspense>
            }
          />
        );
      }

      if (menu.children && menu.children.length > 0) {
        traverse(menu.children);
      }
    });
  };

  traverse(menus);
  return routes;
};
