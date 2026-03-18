import { create } from 'zustand';
import { getUserInfo } from '../api/auth';

interface UserInfo {
  id: number;
  username: string;
  nickname: string;
  avatar: string;
  email: string;
}

interface MenuItem {
  id: number;
  parentId: number;
  menuType: number;
  title: string;
  name: string;
  path: string;
  component: string;
  icon: string;
  sort: number;
  permission: string;
  visible: number;
  children?: MenuItem[];
}

interface UserState {
  token: string;
  userInfo: UserInfo | null;
  roles: string[];
  permissions: string[];
  menus: MenuItem[];
  isLogged: boolean;
  setToken: (token: string) => void;
  fetchUserInfo: () => Promise<void>;
  hasPermission: (permission: string) => boolean;
  logout: () => void;
}

export const useUserStore = create<UserState>((set, get) => ({
  token: localStorage.getItem('token') || '',
  userInfo: null,
  roles: [],
  permissions: [],
  menus: [],
  isLogged: !!localStorage.getItem('token'),

  setToken: (token: string) => {
    localStorage.setItem('token', token);
    set({ token, isLogged: true });
  },

  fetchUserInfo: async () => {
    try {
      const res: any = await getUserInfo();
      set({
        userInfo: res.data.user,
        roles: res.data.roles,
        permissions: res.data.permissions,
        menus: res.data.menus,
      });
    } catch (error) {
      get().logout();
    }
  },

  hasPermission: (permission: string) => {
    const { permissions } = get();
    if (permissions.includes('*:*:*')) return true;
    return permissions.includes(permission);
  },

  logout: () => {
    localStorage.removeItem('token');
    localStorage.removeItem('userInfo');
    set({
      token: '',
      userInfo: null,
      roles: [],
      permissions: [],
      menus: [],
      isLogged: false,
    });
  },
}));
