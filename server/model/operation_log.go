package model

import "time"

// OperationLog 操作日志模型
type OperationLog struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"userId" gorm:"comment:操作用户ID"`
	Username     string    `json:"username" gorm:"size:64;comment:操作用户名"`
	Method       string    `json:"method" gorm:"size:16;comment:请求方法"`
	Path         string    `json:"path" gorm:"size:255;comment:请求路径"`
	Status       int       `json:"status" gorm:"comment:响应状态码"`
	Latency      int64     `json:"latency" gorm:"comment:响应时间(ms)"`
	IP           string    `json:"ip" gorm:"size:64;comment:请求IP"`
	UserAgent    string    `json:"userAgent" gorm:"size:512;comment:User-Agent"`
	RequestBody  string    `json:"requestBody" gorm:"type:text;comment:请求体"`
	ResponseBody string    `json:"responseBody" gorm:"type:text;comment:响应体"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (OperationLog) TableName() string {
	return "sys_operation_logs"
}
