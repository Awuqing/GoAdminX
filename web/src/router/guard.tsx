import { ReactNode, useEffect, useState } from 'react';
import { Navigate } from 'react-router-dom';
import { Spin } from '@arco-design/web-react';
import { useUserStore } from '../store/user';

interface RouteGuardProps {
  children: ReactNode;
}

export default function RouteGuard({ children }: RouteGuardProps) {
  const { isLogged, userInfo, fetchUserInfo } = useUserStore();
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (isLogged && !userInfo) {
      fetchUserInfo().finally(() => setLoading(false));
    } else {
      setLoading(false);
    }
  }, [isLogged, userInfo, fetchUserInfo]);

  if (!isLogged) {
    return <Navigate to="/login" replace />;
  }

  if (loading) {
    return (
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100vh' }}>
        <Spin size={40} tip="加载中..." />
      </div>
    );
  }

  return <>{children}</>;
}
