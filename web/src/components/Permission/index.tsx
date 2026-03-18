import React from 'react';
import { useUserStore } from '../../store/user';

interface PermissionProps {
  value: string;
  children: React.ReactNode;
}

export default function Permission({ value, children }: PermissionProps) {
  const { hasPermission } = useUserStore();

  if (hasPermission(value)) {
    return <>{children}</>;
  }
  
  return null;
}
