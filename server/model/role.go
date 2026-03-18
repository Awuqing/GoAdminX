package model

import "time"

// Role 角色模型
type Role struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	RoleKey   string `json:"roleKey" gorm:"uniqueIndex;size:64;not null;comment:角色标识"`
	RoleName  string `json:"roleName" gorm:"size:64;not null;comment:角色名称"`
	Sort      int    `json:"sort" gorm:"default:0"`
	Status    int    `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Remark    string `json:"remark" gorm:"size:255"`
	Menus     []Menu `json:"menus,omitempty" gorm:"many2many:role_menus"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Role) TableName() string {
	return "sys_roles"
}

// RoleCreateRequest 创建角色请求
type RoleCreateRequest struct {
	RoleKey  string `json:"roleKey" binding:"required,min=2,max=64"`
	RoleName string `json:"roleName" binding:"required,min=2,max=64"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status" binding:"oneof=1 2"`
	Remark   string `json:"remark" binding:"max=255"`
	MenuIDs  []uint `json:"menuIds"`
}

// RoleUpdateRequest 更新角色请求
type RoleUpdateRequest struct {
	RoleName string `json:"roleName" binding:"required,min=2,max=64"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status" binding:"omitempty,oneof=1 2"`
	Remark   string `json:"remark" binding:"max=255"`
	MenuIDs  []uint `json:"menuIds"`
}
