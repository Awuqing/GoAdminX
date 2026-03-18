import request from './request';

export function getRoleList(params: { page: number; pageSize: number; keyword?: string }) {
  return request.get('/roles', { params });
}

export function getAllRoles() {
  return request.get('/roles/all');
}

export function getRoleById(id: number) {
  return request.get(`/roles/${id}`);
}

export function createRole(data: any) {
  return request.post('/roles', data);
}

export function updateRole(id: number, data: any) {
  return request.put(`/roles/${id}`, data);
}

export function deleteRole(id: number) {
  return request.delete(`/roles/${id}`);
}
