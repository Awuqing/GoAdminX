package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	UUID         string         `json:"uuid" gorm:"uniqueIndex;size:36"`
	Username     string         `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Password     string         `json:"-" gorm:"size:128;not null"`
	Nickname     string         `json:"nickname" gorm:"size:64"`
	Avatar       string         `json:"avatar" gorm:"size:255"`
	Email        string         `json:"email" gorm:"size:128"`
	Phone        string         `json:"phone" gorm:"size:20"`
	Status       int            `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	DepartmentID uint           `json:"departmentId" gorm:"default:0"`
	Department   *Department    `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	Roles        []Role         `json:"roles" gorm:"many2many:user_roles"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

func (User) TableName() string {
	return "sys_users"
}

// UserLoginRequest 登录请求
type UserLoginRequest struct {
	Username string `json:"username" binding:"required,min=2,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

// UserCreateRequest 创建用户请求
type UserCreateRequest struct {
	Username     string `json:"username" binding:"required,min=2,max=64"`
	Password     string `json:"password" binding:"required,min=6,max=128"`
	Nickname     string `json:"nickname" binding:"max=64"`
	Email        string `json:"email" binding:"omitempty,email"`
	Phone        string `json:"phone" binding:"max=20"`
	Status       int    `json:"status" binding:"oneof=1 2"`
	DepartmentID uint   `json:"departmentId"`
	RoleIDs      []uint `json:"roleIds"`
}

// UserUpdateRequest 更新用户请求
type UserUpdateRequest struct {
	Nickname     string `json:"nickname" binding:"max=64"`
	Email        string `json:"email" binding:"omitempty,email"`
	Phone        string `json:"phone" binding:"max=20"`
	Status       int    `json:"status" binding:"omitempty,oneof=1 2"`
	DepartmentID uint   `json:"departmentId"`
	RoleIDs      []uint `json:"roleIds"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required,min=6"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}
