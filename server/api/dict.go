package api

import (
	"net/http"

	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type DictAPI struct{}

func NewDictAPI() *DictAPI { return &DictAPI{} }

// ListTypes 字典类型列表
func (a *DictAPI) ListTypes(c *gin.Context) {
	page, pageSize := common.GetPage(c)
	keyword := c.Query("keyword")

	var types []model.DictType
	var total int64
	db := global.DB.Model(&model.DictType{})
	if keyword != "" {
		db = db.Where("dict_name LIKE ? OR dict_type LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	db.Count(&total)
	db.Offset((page - 1) * pageSize).Limit(pageSize).Order("created_at DESC").Find(&types)

	common.OkWithPage(c, types, total, page, pageSize)
}

// CreateType 创建字典类型
func (a *DictAPI) CreateType(c *gin.Context) {
	var dt model.DictType
	if err := c.ShouldBindJSON(&dt); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	if err := global.DB.Create(&dt).Error; err != nil {
		common.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	common.OkWithData(c, dt)
}

// UpdateType 更新字典类型
func (a *DictAPI) UpdateType(c *gin.Context) {
	id := common.GetID(c)
	var dt model.DictType
	if err := c.ShouldBindJSON(&dt); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	if err := global.DB.Where("id = ?", id).Updates(&dt).Error; err != nil {
		common.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	common.Ok(c)
}

// DeleteType 删除字典类型
func (a *DictAPI) DeleteType(c *gin.Context) {
	id := common.GetID(c)
	// 删除类型及其数据
	var dt model.DictType
	if err := global.DB.First(&dt, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "字典类型不存在")
		return
	}
	global.DB.Where("dict_type = ?", dt.DictType).Delete(&model.DictData{})
	global.DB.Delete(&dt)
	common.Ok(c)
}

// ListData 字典数据列表
func (a *DictAPI) ListData(c *gin.Context) {
	dictType := c.Query("dictType")
	if dictType == "" {
		common.Fail(c, common.CodeInvalidParam, "缺少字典类型参数")
		return
	}
	var data []model.DictData
	global.DB.Where("dict_type = ?", dictType).Order("dict_sort ASC").Find(&data)
	common.OkWithData(c, data)
}

// CreateData 创建字典数据
func (a *DictAPI) CreateData(c *gin.Context) {
	var dd model.DictData
	if err := c.ShouldBindJSON(&dd); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	if err := global.DB.Create(&dd).Error; err != nil {
		common.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	common.OkWithData(c, dd)
}

// UpdateData 更新字典数据
func (a *DictAPI) UpdateData(c *gin.Context) {
	id := common.GetID(c)
	var dd model.DictData
	if err := c.ShouldBindJSON(&dd); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	if err := global.DB.Where("id = ?", id).Updates(&dd).Error; err != nil {
		common.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	common.Ok(c)
}

// DeleteData 删除字典数据
func (a *DictAPI) DeleteData(c *gin.Context) {
	id := common.GetID(c)
	global.DB.Delete(&model.DictData{}, id)
	common.Ok(c)
}
