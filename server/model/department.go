package model

import "time"

// Department 部门模型
type Department struct {
	ID        uint         `json:"id" gorm:"primaryKey"`
	ParentID  uint         `json:"parentId" gorm:"default:0;comment:父部门ID"`
	DeptName  string       `json:"deptName" gorm:"size:64;not null;comment:部门名称"`
	Leader    string       `json:"leader" gorm:"size:64;comment:负责人"`
	Phone     string       `json:"phone" gorm:"size:20;comment:联系电话"`
	Email     string       `json:"email" gorm:"size:128;comment:邮箱"`
	Sort      int          `json:"sort" gorm:"default:0;comment:排序"`
	Status    int          `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Children  []Department `json:"children,omitempty" gorm:"-"`
	CreatedAt time.Time    `json:"createdAt"`
	UpdatedAt time.Time    `json:"updatedAt"`
}

func (Department) TableName() string {
	return "sys_departments"
}

// DepartmentCreateRequest 创建部门请求
type DepartmentCreateRequest struct {
	ParentID uint   `json:"parentId"`
	DeptName string `json:"deptName" binding:"required,min=1,max=64"`
	Leader   string `json:"leader" binding:"max=64"`
	Phone    string `json:"phone" binding:"max=20"`
	Email    string `json:"email" binding:"omitempty,email"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status" binding:"oneof=1 2"`
}

// DepartmentUpdateRequest 更新部门请求
type DepartmentUpdateRequest struct {
	ParentID uint   `json:"parentId"`
	DeptName string `json:"deptName" binding:"required,min=1,max=64"`
	Leader   string `json:"leader" binding:"max=64"`
	Phone    string `json:"phone" binding:"max=20"`
	Email    string `json:"email" binding:"omitempty,email"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status" binding:"omitempty,oneof=1 2"`
}
