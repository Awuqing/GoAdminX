package model

import "time"

// Tenant 租户模型
type Tenant struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	TenantName    string    `json:"tenantName" gorm:"size:128;not null;comment:租户名称"`
	TenantCode    string    `json:"tenantCode" gorm:"uniqueIndex;size:64;not null;comment:租户编码"`
	ContactName   string    `json:"contactName" gorm:"size:64;comment:联系人"`
	ContactPhone  string    `json:"contactPhone" gorm:"size:20;comment:联系电话"`
	ContactEmail  string    `json:"contactEmail" gorm:"size:128;comment:联系邮箱"`
	PackageID     uint      `json:"packageId" gorm:"default:0;comment:套餐ID"`
	Package       *TenantPackage `json:"package,omitempty" gorm:"foreignKey:PackageID"`
	ExpireDate    *time.Time `json:"expireDate" gorm:"comment:到期日期"`
	MaxUsers      int       `json:"maxUsers" gorm:"default:10;comment:最大用户数"`
	Logo          string    `json:"logo" gorm:"size:255;comment:租户Logo"`
	Domain        string    `json:"domain" gorm:"size:255;comment:绑定域名"`
	Status        int       `json:"status" gorm:"default:1;comment:1=启用 2=禁用 3=过期"`
	Remark        string    `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func (Tenant) TableName() string {
	return "sys_tenants"
}

// TenantPackage 租户套餐
type TenantPackage struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	PackageName string    `json:"packageName" gorm:"size:64;not null;comment:套餐名称"`
	MenuIDs     string    `json:"menuIds" gorm:"type:text;comment:关联菜单ID列表(JSON数组)"`
	Status      int       `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Remark      string    `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (TenantPackage) TableName() string {
	return "sys_tenant_packages"
}

// TenantCreateRequest 创建租户
type TenantCreateRequest struct {
	TenantName   string `json:"tenantName" binding:"required,max=128"`
	TenantCode   string `json:"tenantCode" binding:"required,max=64"`
	ContactName  string `json:"contactName" binding:"max=64"`
	ContactPhone string `json:"contactPhone" binding:"max=20"`
	ContactEmail string `json:"contactEmail" binding:"omitempty,email"`
	PackageID    uint   `json:"packageId"`
	ExpireDate   string `json:"expireDate"`
	MaxUsers     int    `json:"maxUsers"`
	Logo         string `json:"logo"`
	Domain       string `json:"domain"`
	Status       int    `json:"status" binding:"oneof=1 2 3"`
	Remark       string `json:"remark" binding:"max=500"`
}

// TenantUpdateRequest 更新租户
type TenantUpdateRequest struct {
	TenantName   string `json:"tenantName" binding:"required,max=128"`
	ContactName  string `json:"contactName" binding:"max=64"`
	ContactPhone string `json:"contactPhone" binding:"max=20"`
	ContactEmail string `json:"contactEmail" binding:"omitempty,email"`
	PackageID    uint   `json:"packageId"`
	ExpireDate   string `json:"expireDate"`
	MaxUsers     int    `json:"maxUsers"`
	Logo         string `json:"logo"`
	Domain       string `json:"domain"`
	Status       int    `json:"status" binding:"omitempty,oneof=1 2 3"`
	Remark       string `json:"remark" binding:"max=500"`
}

// TenantPackageCreateRequest 创建套餐
type TenantPackageCreateRequest struct {
	PackageName string `json:"packageName" binding:"required,max=64"`
	MenuIDs     string `json:"menuIds"`
	Status      int    `json:"status" binding:"oneof=1 2"`
	Remark      string `json:"remark" binding:"max=500"`
}

// TenantPackageUpdateRequest 更新套餐
type TenantPackageUpdateRequest struct {
	PackageName string `json:"packageName" binding:"required,max=64"`
	MenuIDs     string `json:"menuIds"`
	Status      int    `json:"status" binding:"omitempty,oneof=1 2"`
	Remark      string `json:"remark" binding:"max=500"`
}
