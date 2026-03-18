package model

import "time"

// Menu 菜单模型
type Menu struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	ParentID   uint   `json:"parentId" gorm:"default:0;comment:父菜单ID"`
	MenuType   int    `json:"menuType" gorm:"comment:1=目录 2=菜单 3=按钮"`
	Title      string `json:"title" gorm:"size:64;not null;comment:菜单标题"`
	Name       string `json:"name" gorm:"size:64;comment:路由名称"`
	Path       string `json:"path" gorm:"size:255;comment:路由路径"`
	Component  string `json:"component" gorm:"size:255;comment:组件路径"`
	Icon       string `json:"icon" gorm:"size:64;comment:图标"`
	Sort       int    `json:"sort" gorm:"default:0;comment:排序"`
	Permission string `json:"permission" gorm:"size:128;comment:权限标识"`
	Visible    int    `json:"visible" gorm:"default:1;comment:1=显示 2=隐藏"`
	Status     int    `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Children   []Menu `json:"children,omitempty" gorm:"-"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (Menu) TableName() string {
	return "sys_menus"
}

// MenuCreateRequest 创建菜单请求
type MenuCreateRequest struct {
	ParentID   uint   `json:"parentId"`
	MenuType   int    `json:"menuType" binding:"required,oneof=1 2 3"`
	Title      string `json:"title" binding:"required,min=1,max=64"`
	Name       string `json:"name" binding:"max=64"`
	Path       string `json:"path" binding:"max=255"`
	Component  string `json:"component" binding:"max=255"`
	Icon       string `json:"icon" binding:"max=64"`
	Sort       int    `json:"sort"`
	Permission string `json:"permission" binding:"max=128"`
	Visible    int    `json:"visible" binding:"oneof=1 2"`
	Status     int    `json:"status" binding:"oneof=1 2"`
}

// MenuUpdateRequest 更新菜单请求
type MenuUpdateRequest struct {
	ParentID   uint   `json:"parentId"`
	MenuType   int    `json:"menuType" binding:"required,oneof=1 2 3"`
	Title      string `json:"title" binding:"required,min=1,max=64"`
	Name       string `json:"name" binding:"max=64"`
	Path       string `json:"path" binding:"max=255"`
	Component  string `json:"component" binding:"max=255"`
	Icon       string `json:"icon" binding:"max=64"`
	Sort       int    `json:"sort"`
	Permission string `json:"permission" binding:"max=128"`
	Visible    int    `json:"visible" binding:"omitempty,oneof=1 2"`
	Status     int    `json:"status" binding:"omitempty,oneof=1 2"`
}
