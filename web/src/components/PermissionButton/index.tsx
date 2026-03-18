import { ReactNode } from 'react';
import { Button } from '@arco-design/web-react';
import { usePermission } from '../../hooks/usePermission';

interface PermissionButtonProps {
  permission: string | string[];
  children: ReactNode;
  [key: string]: any;
}

export default function PermissionButton({ permission, children, ...rest }: PermissionButtonProps) {
  const { hasPermission } = usePermission();

  if (!hasPermission(permission)) {
    return null;
  }

  return <Button {...rest}>{children}</Button>;
}
