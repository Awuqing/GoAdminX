import request from './request';

export function getOperationLogs(params: { page: number; pageSize: number; keyword?: string; method?: string }) {
  return request.get('/operation-logs', { params });
}

export function deleteAllLogs() {
  return request.delete('/operation-logs');
}
