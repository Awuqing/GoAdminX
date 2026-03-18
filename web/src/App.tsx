import { Routes, Route, Navigate } from 'react-router-dom';
import RouteGuard from './router/guard';
import Layout from './layout';
import Login from './pages/login';
import Error403 from './pages/error/403';
import Error404 from './pages/error/404';
import { useUserStore } from './store/user';
import { generateDynamicRoutes } from './router/dynamic';

function App() {
  const { menus } = useUserStore();

  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route path="/" element={<RouteGuard><Layout /></RouteGuard>}>
        <Route index element={<Navigate to="/dashboard" replace />} />
        {/* 核心：根据后端返回的菜单树动态挂载路由 */}
        {menus && menus.length > 0 && generateDynamicRoutes(menus)}
        <Route path="403" element={<Error403 />} />
        <Route path="*" element={<Error404 />} />
      </Route>
    </Routes>
  );
}

export default App;

