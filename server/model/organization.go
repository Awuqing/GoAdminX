package model

import "time"

// Organization 组织/公司模型（集团-公司-部门三级架构的上两层）
type Organization struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	ParentID       uint           `json:"parentId" gorm:"default:0;comment:父组织ID"`
	OrgName        string         `json:"orgName" gorm:"size:128;not null;comment:组织名称"`
	OrgCode        string         `json:"orgCode" gorm:"uniqueIndex;size:64;comment:组织编码"`
	OrgType        int            `json:"orgType" gorm:"default:1;comment:1=集团 2=公司 3=分公司"`
	LegalPerson    string         `json:"legalPerson" gorm:"size:64;comment:法人代表"`
	ContactPerson  string         `json:"contactPerson" gorm:"size:64;comment:联系人"`
	ContactPhone   string         `json:"contactPhone" gorm:"size:20;comment:联系电话"`
	ContactEmail   string         `json:"contactEmail" gorm:"size:128;comment:联系邮箱"`
	Address        string         `json:"address" gorm:"size:255;comment:地址"`
	Sort           int            `json:"sort" gorm:"default:0;comment:排序"`
	Status         int            `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Remark         string         `json:"remark" gorm:"size:500;comment:备注"`
	Children       []Organization `json:"children,omitempty" gorm:"-"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
}

func (Organization) TableName() string {
	return "sys_organizations"
}

// OrganizationCreateRequest 创建组织请求
type OrganizationCreateRequest struct {
	ParentID      uint   `json:"parentId"`
	OrgName       string `json:"orgName" binding:"required,max=128"`
	OrgCode       string `json:"orgCode" binding:"required,max=64"`
	OrgType       int    `json:"orgType" binding:"oneof=1 2 3"`
	LegalPerson   string `json:"legalPerson" binding:"max=64"`
	ContactPerson string `json:"contactPerson" binding:"max=64"`
	ContactPhone  string `json:"contactPhone" binding:"max=20"`
	ContactEmail  string `json:"contactEmail" binding:"omitempty,email"`
	Address       string `json:"address" binding:"max=255"`
	Sort          int    `json:"sort"`
	Status        int    `json:"status" binding:"oneof=1 2"`
	Remark        string `json:"remark" binding:"max=500"`
}

// OrganizationUpdateRequest 更新组织请求
type OrganizationUpdateRequest struct {
	ParentID      uint   `json:"parentId"`
	OrgName       string `json:"orgName" binding:"required,max=128"`
	OrgCode       string `json:"orgCode" binding:"max=64"`
	OrgType       int    `json:"orgType" binding:"omitempty,oneof=1 2 3"`
	LegalPerson   string `json:"legalPerson" binding:"max=64"`
	ContactPerson string `json:"contactPerson" binding:"max=64"`
	ContactPhone  string `json:"contactPhone" binding:"max=20"`
	ContactEmail  string `json:"contactEmail" binding:"omitempty,email"`
	Address       string `json:"address" binding:"max=255"`
	Sort          int    `json:"sort"`
	Status        int    `json:"status" binding:"omitempty,oneof=1 2"`
	Remark        string `json:"remark" binding:"max=500"`
}
