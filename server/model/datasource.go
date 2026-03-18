package model

import "time"

// DataSource 数据源配置
type DataSource struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:128;not null;comment:数据源名称"`
	Type      string    `json:"type" gorm:"size:20;not null;comment:数据库类型(mysql/postgres/sqlite)"`
	Host      string    `json:"host" gorm:"size:255;comment:主机地址"`
	Port      int       `json:"port" gorm:"comment:端口"`
	DBName    string    `json:"dbName" gorm:"size:128;comment:数据库名"`
	Username  string    `json:"username" gorm:"size:128;comment:用户名"`
	Password  string    `json:"-" gorm:"size:255;comment:密码(加密存储)"`
	Charset   string    `json:"charset" gorm:"size:20;default:utf8mb4;comment:字符集"`
	Status    int       `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Remark    string    `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (DataSource) TableName() string {
	return "sys_datasources"
}

// DataSourceCreateRequest 创建数据源
type DataSourceCreateRequest struct {
	Name     string `json:"name" binding:"required,max=128"`
	Type     string `json:"type" binding:"required,oneof=mysql postgres sqlite"`
	Host     string `json:"host" binding:"max=255"`
	Port     int    `json:"port"`
	DBName   string `json:"dbName" binding:"max=128"`
	Username string `json:"username" binding:"max=128"`
	Password string `json:"password"`
	Charset  string `json:"charset"`
	Status   int    `json:"status" binding:"oneof=1 2"`
	Remark   string `json:"remark" binding:"max=500"`
}

// DataSourceUpdateRequest 更新数据源
type DataSourceUpdateRequest struct {
	Name     string `json:"name" binding:"required,max=128"`
	Type     string `json:"type" binding:"required,oneof=mysql postgres sqlite"`
	Host     string `json:"host" binding:"max=255"`
	Port     int    `json:"port"`
	DBName   string `json:"dbName" binding:"max=128"`
	Username string `json:"username" binding:"max=128"`
	Password string `json:"password"`
	Charset  string `json:"charset"`
	Status   int    `json:"status" binding:"omitempty,oneof=1 2"`
	Remark   string `json:"remark" binding:"max=500"`
}

// SQLQueryRequest 在线查询请求
type SQLQueryRequest struct {
	SQL string `json:"sql" binding:"required"`
}
