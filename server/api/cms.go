package api

import (
	"time"

	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type CmsAPI struct{}

func NewCmsAPI() *CmsAPI { return &CmsAPI{} }

// --- 分类 ---
func (a *CmsAPI) ListCategories(c *gin.Context) {
	var cats []model.CmsCategory
	global.DB.Order("sort asc, id asc").Find(&cats)
	common.Success(c, buildCategoryTree(cats, 0))
}

func (a *CmsAPI) CreateCategory(c *gin.Context) {
	var req model.CmsCategoryCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	cat := model.CmsCategory{
		ParentID: req.ParentID, Name: req.Name, Slug: req.Slug,
		Sort: req.Sort, Status: req.Status, Remark: req.Remark,
	}
	global.DB.Create(&cat)
	common.Success(c, cat)
}

func (a *CmsAPI) UpdateCategory(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.CmsCategoryCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	global.DB.Model(&model.CmsCategory{}).Where("id = ?", id).Updates(map[string]interface{}{
		"parent_id": req.ParentID, "name": req.Name, "slug": req.Slug,
		"sort": req.Sort, "status": req.Status, "remark": req.Remark,
	})
	common.SuccessWithMessage(c, "更新成功")
}

func (a *CmsAPI) DeleteCategory(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var childCount int64
	global.DB.Model(&model.CmsCategory{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		common.Fail(c, common.CodeDeleteNotAllowed, "存在子分类，无法删除")
		return
	}
	global.DB.Delete(&model.CmsCategory{}, id)
	common.SuccessWithMessage(c, "删除成功")
}

// --- 文章 ---
func (a *CmsAPI) ListArticles(c *gin.Context) {
	page, pageSize := common.GetPage(c)
	keyword := c.Query("keyword")
	categoryID := c.Query("categoryId")
	status := c.Query("status")

	db := global.DB.Model(&model.CmsArticle{}).Preload("Category").Preload("Author").Preload("Tags")
	if keyword != "" {
		db = db.Where("title LIKE ?", "%"+keyword+"%")
	}
	if categoryID != "" {
		db = db.Where("category_id = ?", categoryID)
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}
	var total int64
	db.Count(&total)
	var articles []model.CmsArticle
	db.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&articles)
	common.SuccessWithPage(c, articles, total, page, pageSize)
}

func (a *CmsAPI) GetArticle(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var article model.CmsArticle
	if err := global.DB.Preload("Category").Preload("Author").Preload("Tags").First(&article, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "文章不存在")
		return
	}
	common.Success(c, article)
}

func (a *CmsAPI) CreateArticle(c *gin.Context) {
	var req model.CmsArticleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	userID, _ := c.Get("userID")
	uid, _ := userID.(uint)
	article := model.CmsArticle{
		Title: req.Title, Summary: req.Summary, Content: req.Content,
		Cover: req.Cover, CategoryID: req.CategoryID, AuthorID: uid, Status: req.Status,
	}
	if req.Status == 2 {
		now := time.Now()
		article.PublishedAt = &now
	}
	global.DB.Create(&article)
	if len(req.TagIDs) > 0 {
		var tags []model.CmsTag
		global.DB.Where("id IN ?", req.TagIDs).Find(&tags)
		global.DB.Model(&article).Association("Tags").Replace(&tags)
	}
	common.Success(c, article)
}

func (a *CmsAPI) UpdateArticle(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.CmsArticleUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var article model.CmsArticle
	if err := global.DB.First(&article, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "文章不存在")
		return
	}
	updates := map[string]interface{}{
		"title": req.Title, "summary": req.Summary, "content": req.Content,
		"cover": req.Cover, "category_id": req.CategoryID, "status": req.Status,
	}
	if req.Status == 2 && article.PublishedAt == nil {
		now := time.Now()
		updates["published_at"] = &now
	}
	global.DB.Model(&article).Updates(updates)
	if req.TagIDs != nil {
		var tags []model.CmsTag
		global.DB.Where("id IN ?", req.TagIDs).Find(&tags)
		global.DB.Model(&article).Association("Tags").Replace(&tags)
	}
	common.SuccessWithMessage(c, "更新成功")
}

func (a *CmsAPI) DeleteArticle(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	global.DB.Select("Tags").Delete(&model.CmsArticle{}, id)
	common.SuccessWithMessage(c, "删除成功")
}

func (a *CmsAPI) PublishArticle(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var body struct {
		Status int `json:"status" binding:"oneof=2 3 4"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	updates := map[string]interface{}{"status": body.Status}
	if body.Status == 2 {
		now := time.Now()
		updates["published_at"] = &now
	}
	global.DB.Model(&model.CmsArticle{}).Where("id = ?", id).Updates(updates)
	common.SuccessWithMessage(c, "操作成功")
}

// --- 标签 ---
func (a *CmsAPI) ListTags(c *gin.Context) {
	var tags []model.CmsTag
	global.DB.Order("id ASC").Find(&tags)
	common.Success(c, tags)
}

func (a *CmsAPI) CreateTag(c *gin.Context) {
	var req model.CmsTagCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	tag := model.CmsTag{Name: req.Name, Slug: req.Slug, Color: req.Color}
	if err := global.DB.Create(&tag).Error; err != nil {
		common.Fail(c, common.CodeInternalError, "标签已存在或创建失败")
		return
	}
	common.Success(c, tag)
}

func (a *CmsAPI) UpdateTag(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.CmsTagCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	global.DB.Model(&model.CmsTag{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name": req.Name, "slug": req.Slug, "color": req.Color,
	})
	common.SuccessWithMessage(c, "更新成功")
}

func (a *CmsAPI) DeleteTag(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	global.DB.Exec("DELETE FROM cms_article_tags WHERE cms_tag_id = ?", id)
	global.DB.Delete(&model.CmsTag{}, id)
	common.SuccessWithMessage(c, "删除成功")
}

func buildCategoryTree(cats []model.CmsCategory, parentID uint) []model.CmsCategory {
	var tree []model.CmsCategory
	for _, cat := range cats {
		if cat.ParentID == parentID {
			cat.Children = buildCategoryTree(cats, cat.ID)
			tree = append(tree, cat)
		}
	}
	return tree
}
