package api

import (
	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type TenantAPI struct{}

func NewTenantAPI() *TenantAPI { return &TenantAPI{} }

func (a *TenantAPI) ListTenants(c *gin.Context) {
	page, pageSize := common.GetPage(c)
	keyword := c.Query("keyword")
	db := global.DB.Model(&model.Tenant{}).Preload("Package")
	if keyword != "" {
		db = db.Where("tenant_name LIKE ? OR tenant_code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	db.Count(&total)
	var tenants []model.Tenant
	db.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&tenants)
	common.SuccessWithPage(c, tenants, total, page, pageSize)
}

func (a *TenantAPI) GetTenant(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var tenant model.Tenant
	if err := global.DB.Preload("Package").First(&tenant, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "租户不存在")
		return
	}
	common.Success(c, tenant)
}

func (a *TenantAPI) CreateTenant(c *gin.Context) {
	var req model.TenantCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var count int64
	global.DB.Model(&model.Tenant{}).Where("tenant_code = ?", req.TenantCode).Count(&count)
	if count > 0 {
		common.Fail(c, common.CodeInvalidParams, "租户编码已存在")
		return
	}
	tenant := model.Tenant{
		TenantName: req.TenantName, TenantCode: req.TenantCode,
		ContactName: req.ContactName, ContactPhone: req.ContactPhone, ContactEmail: req.ContactEmail,
		PackageID: req.PackageID, MaxUsers: req.MaxUsers,
		Logo: req.Logo, Domain: req.Domain, Status: req.Status, Remark: req.Remark,
	}
	if err := global.DB.Create(&tenant).Error; err != nil {
		common.Fail(c, common.CodeInternalError, "创建失败")
		return
	}
	common.Success(c, tenant)
}

func (a *TenantAPI) UpdateTenant(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.TenantUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var tenant model.Tenant
	if err := global.DB.First(&tenant, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "租户不存在")
		return
	}
	global.DB.Model(&tenant).Updates(map[string]interface{}{
		"tenant_name": req.TenantName, "contact_name": req.ContactName,
		"contact_phone": req.ContactPhone, "contact_email": req.ContactEmail,
		"package_id": req.PackageID, "max_users": req.MaxUsers,
		"logo": req.Logo, "domain": req.Domain, "status": req.Status, "remark": req.Remark,
	})
	common.SuccessWithMessage(c, "更新成功")
}

func (a *TenantAPI) DeleteTenant(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	global.DB.Delete(&model.Tenant{}, id)
	common.SuccessWithMessage(c, "删除成功")
}

func (a *TenantAPI) TenantSummary(c *gin.Context) {
	var totalTenants, activeTenants int64
	global.DB.Model(&model.Tenant{}).Count(&totalTenants)
	global.DB.Model(&model.Tenant{}).Where("status = 1").Count(&activeTenants)
	common.Success(c, gin.H{"totalTenants": totalTenants, "activeTenants": activeTenants})
}

// -- 套餐管理 --

func (a *TenantAPI) ListPackages(c *gin.Context) {
	var packages []model.TenantPackage
	global.DB.Order("id ASC").Find(&packages)
	common.Success(c, packages)
}

func (a *TenantAPI) CreatePackage(c *gin.Context) {
	var req model.TenantPackageCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	pkg := model.TenantPackage{PackageName: req.PackageName, MenuIDs: req.MenuIDs, Status: req.Status, Remark: req.Remark}
	global.DB.Create(&pkg)
	common.Success(c, pkg)
}

func (a *TenantAPI) UpdatePackage(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.TenantPackageUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var pkg model.TenantPackage
	if err := global.DB.First(&pkg, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "套餐不存在")
		return
	}
	global.DB.Model(&pkg).Updates(map[string]interface{}{
		"package_name": req.PackageName, "menu_ids": req.MenuIDs, "status": req.Status, "remark": req.Remark,
	})
	common.SuccessWithMessage(c, "更新成功")
}

func (a *TenantAPI) DeletePackage(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var count int64
	global.DB.Model(&model.Tenant{}).Where("package_id = ?", id).Count(&count)
	if count > 0 {
		common.Fail(c, common.CodeDeleteNotAllowed, "有租户正在使用该套餐")
		return
	}
	global.DB.Delete(&model.TenantPackage{}, id)
	common.SuccessWithMessage(c, "删除成功")
}
