import request from './request';

export function getDepartmentTree() {
  return request.get('/departments');
}

export function getDepartmentById(id: number) {
  return request.get(`/departments/${id}`);
}

export function createDepartment(data: any) {
  return request.post('/departments', data);
}

export function updateDepartment(id: number, data: any) {
  return request.put(`/departments/${id}`, data);
}

export function deleteDepartment(id: number) {
  return request.delete(`/departments/${id}`);
}
