package model

import "time"

// SysConfig 系统配置 Key-Value 参数表
type SysConfig struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ConfigKey   string    `json:"configKey" gorm:"uniqueIndex;size:128;not null;comment:配置键"`
	ConfigValue string    `json:"configValue" gorm:"type:text;comment:配置值"`
	ConfigName  string    `json:"configName" gorm:"size:255;comment:配置名称"`
	Remark      string    `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (SysConfig) TableName() string {
	return "sys_configs"
}
