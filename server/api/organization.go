package api

import (
	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type OrganizationAPI struct{}

func NewOrganizationAPI() *OrganizationAPI { return &OrganizationAPI{} }

func (a *OrganizationAPI) ListTree(c *gin.Context) {
	var orgs []model.Organization
	if err := global.DB.Order("sort asc, id asc").Find(&orgs).Error; err != nil {
		common.Fail(c, common.CodeInternalError, "获取组织列表失败")
		return
	}
	common.Success(c, buildOrgTree(orgs, 0))
}

func (a *OrganizationAPI) GetByID(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var org model.Organization
	if err := global.DB.First(&org, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "组织不存在")
		return
	}
	common.Success(c, org)
}

func (a *OrganizationAPI) Create(c *gin.Context) {
	var req model.OrganizationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var count int64
	global.DB.Model(&model.Organization{}).Where("org_code = ?", req.OrgCode).Count(&count)
	if count > 0 {
		common.Fail(c, common.CodeInvalidParams, "组织编码已存在")
		return
	}
	org := model.Organization{
		ParentID: req.ParentID, OrgName: req.OrgName, OrgCode: req.OrgCode,
		OrgType: req.OrgType, LegalPerson: req.LegalPerson,
		ContactPerson: req.ContactPerson, ContactPhone: req.ContactPhone,
		ContactEmail: req.ContactEmail, Address: req.Address,
		Sort: req.Sort, Status: req.Status, Remark: req.Remark,
	}
	if err := global.DB.Create(&org).Error; err != nil {
		common.Fail(c, common.CodeInternalError, "创建组织失败")
		return
	}
	common.Success(c, org)
}

func (a *OrganizationAPI) Update(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.OrganizationUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var org model.Organization
	if err := global.DB.First(&org, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "组织不存在")
		return
	}
	global.DB.Model(&org).Updates(map[string]interface{}{
		"parent_id": req.ParentID, "org_name": req.OrgName, "org_code": req.OrgCode,
		"org_type": req.OrgType, "legal_person": req.LegalPerson,
		"contact_person": req.ContactPerson, "contact_phone": req.ContactPhone,
		"contact_email": req.ContactEmail, "address": req.Address,
		"sort": req.Sort, "status": req.Status, "remark": req.Remark,
	})
	common.SuccessWithMessage(c, "更新成功")
}

func (a *OrganizationAPI) Delete(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var childCount int64
	global.DB.Model(&model.Organization{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		common.Fail(c, common.CodeDeleteNotAllowed, "存在子组织，无法删除")
		return
	}
	global.DB.Delete(&model.Organization{}, id)
	common.SuccessWithMessage(c, "删除成功")
}

func buildOrgTree(orgs []model.Organization, parentID uint) []model.Organization {
	var tree []model.Organization
	for _, org := range orgs {
		if org.ParentID == parentID {
			org.Children = buildOrgTree(orgs, org.ID)
			tree = append(tree, org)
		}
	}
	return tree
}
