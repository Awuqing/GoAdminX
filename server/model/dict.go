package model

import "gorm.io/gorm"

// DictType 字典类型
type DictType struct {
	gorm.Model
	DictName string `json:"dictName" gorm:"size:100;comment:字典名称"`
	DictType string `json:"dictType" gorm:"size:100;uniqueIndex;comment:字典类型标识"`
	Status   int    `json:"status" gorm:"default:1;comment:状态 1-正常 2-停用"`
	Remark   string `json:"remark" gorm:"size:500;comment:备注"`
}

func (DictType) TableName() string { return "sys_dict_type" }

// DictData 字典数据
type DictData struct {
	gorm.Model
	DictType  string `json:"dictType" gorm:"size:100;index;comment:字典类型"`
	DictLabel string `json:"dictLabel" gorm:"size:100;comment:字典标签"`
	DictValue string `json:"dictValue" gorm:"size:100;comment:字典值"`
	DictSort  int    `json:"dictSort" gorm:"default:0;comment:排序"`
	Status    int    `json:"status" gorm:"default:1;comment:状态 1-正常 2-停用"`
	TagType   string `json:"tagType" gorm:"size:50;comment:标签类型(success/warning/danger)"`
	Remark    string `json:"remark" gorm:"size:500;comment:备注"`
}

func (DictData) TableName() string { return "sys_dict_data" }
