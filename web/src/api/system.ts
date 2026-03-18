import request from './request';

// 字典类型
export function getDictTypes(params: { page: number; pageSize: number; keyword?: string }) {
  return request.get('/dict/types', { params });
}

export function createDictType(data: any) {
  return request.post('/dict/types', data);
}

export function updateDictType(id: number, data: any) {
  return request.put(`/dict/types/${id}`, data);
}

export function deleteDictType(id: number) {
  return request.delete(`/dict/types/${id}`);
}

// 字典数据
export function getDictData(dictType: string) {
  return request.get('/dict/data', { params: { dictType } });
}

export function createDictData(data: any) {
  return request.post('/dict/data', data);
}

export function updateDictData(id: number, data: any) {
  return request.put(`/dict/data/${id}`, data);
}

export function deleteDictData(id: number) {
  return request.delete(`/dict/data/${id}`);
}

// 系统监控
export function getServerInfo() {
  return request.get('/monitor/server');
}

// 个人中心
export function getProfile() {
  return request.get('/profile');
}

export function updateProfile(data: any) {
  return request.put('/profile', data);
}

export function updateAvatar(data: { avatar: string }) {
  return request.put('/profile/avatar', data);
}

// 文件上传
export function uploadFile(file: File) {
  const formData = new FormData();
  formData.append('file', file);
  return request.post('/upload', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
}
