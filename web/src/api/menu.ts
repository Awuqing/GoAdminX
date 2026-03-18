import request from './request';

export function getMenuTree() {
  return request.get('/menus');
}

export function getAllMenus() {
  return request.get('/menus/all');
}

export function getMenuById(id: number) {
  return request.get(`/menus/${id}`);
}

export function createMenu(data: any) {
  return request.post('/menus', data);
}

export function updateMenu(id: number, data: any) {
  return request.put(`/menus/${id}`, data);
}

export function deleteMenu(id: number) {
  return request.delete(`/menus/${id}`);
}
