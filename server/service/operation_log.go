package service

import (
	"admin-server/model"
	"admin-server/repository"
)

type OperationLogService struct {
	logRepo *repository.OperationLogRepository
}

func NewOperationLogService() *OperationLogService {
	return &OperationLogService{
		logRepo: repository.NewOperationLogRepository(),
	}
}

// Create 创建操作日志
func (s *OperationLogService) Create(log *model.OperationLog) error {
	return s.logRepo.Create(log)
}

// List 获取操作日志列表
func (s *OperationLogService) List(page, pageSize int, keyword, method string) ([]model.OperationLog, int64, error) {
	return s.logRepo.List(page, pageSize, keyword, method)
}

// DeleteAll 清空日志
func (s *OperationLogService) DeleteAll() error {
	return s.logRepo.DeleteAll()
}
