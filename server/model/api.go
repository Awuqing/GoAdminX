package model

import "time"

// API API资源模型，用于Casbin策略管理
type API struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	Path        string `json:"path" gorm:"size:255;not null;comment:API路径"`
	Method      string `json:"method" gorm:"size:16;not null;comment:请求方法"`
	Group       string `json:"group" gorm:"size:64;comment:API分组"`
	Description string `json:"description" gorm:"size:255;comment:API描述"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (API) TableName() string {
	return "sys_apis"
}
