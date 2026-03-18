package repository

import (
	"admin-server/global"
	"admin-server/model"
	"errors"
)

// 公共错误定义
var (
	ErrHasChildren = errors.New("存在子节点，无法删除")
	ErrHasUsers    = errors.New("部门下存在用户，无法删除")
)

type OperationLogRepository struct{}

func NewOperationLogRepository() *OperationLogRepository {
	return &OperationLogRepository{}
}

// Create 创建操作日志
func (r *OperationLogRepository) Create(log *model.OperationLog) error {
	return global.DB.Create(log).Error
}

// List 获取操作日志列表
func (r *OperationLogRepository) List(page, pageSize int, keyword string, method string) ([]model.OperationLog, int64, error) {
	var logs []model.OperationLog
	var total int64

	db := global.DB.Model(&model.OperationLog{})

	if keyword != "" {
		db = db.Where("username LIKE ? OR path LIKE ? OR ip LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if method != "" {
		db = db.Where("method = ?", method)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&logs).Error

	return logs, total, err
}

// DeleteAll 清空日志
func (r *OperationLogRepository) DeleteAll() error {
	return global.DB.Exec("DELETE FROM sys_operation_logs").Error
}
