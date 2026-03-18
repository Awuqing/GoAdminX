import { useUserStore } from '../store/user';

export function usePermission() {
  const hasPermission = useUserStore((state) => state.hasPermission);
  const permissions = useUserStore((state) => state.permissions);

  const checkPermission = (permission: string | string[]): boolean => {
    if (Array.isArray(permission)) {
      return permission.some((p) => hasPermission(p));
    }
    return hasPermission(permission);
  };

  return {
    permissions,
    hasPermission: checkPermission,
  };
}
