package model

import (
	"time"

	"gorm.io/gorm"
)

// CmsCategory 内容分类
type CmsCategory struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	ParentID  uint           `json:"parentId" gorm:"default:0;comment:父分类ID"`
	Name      string         `json:"name" gorm:"size:128;not null;comment:分类名称"`
	Slug      string         `json:"slug" gorm:"uniqueIndex;size:128;comment:URL别名"`
	Sort      int            `json:"sort" gorm:"default:0;comment:排序"`
	Status    int            `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Remark    string         `json:"remark" gorm:"size:500;comment:备注"`
	Children  []CmsCategory  `json:"children,omitempty" gorm:"-"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (CmsCategory) TableName() string {
	return "cms_categories"
}

// CmsArticle 文章
type CmsArticle struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"size:255;not null;comment:标题"`
	Summary     string         `json:"summary" gorm:"size:500;comment:摘要"`
	Content     string         `json:"content" gorm:"type:text;comment:正文"`
	Cover       string         `json:"cover" gorm:"size:255;comment:封面图"`
	CategoryID  uint           `json:"categoryId" gorm:"index;comment:分类ID"`
	Category    *CmsCategory   `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	AuthorID    uint           `json:"authorId" gorm:"index;comment:作者ID"`
	Author      *User          `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
	Tags        []CmsTag       `json:"tags" gorm:"many2many:cms_article_tags"`
	Status      int            `json:"status" gorm:"default:1;comment:1=草稿 2=已发布 3=已下架"`
	ViewCount   int            `json:"viewCount" gorm:"default:0;comment:浏览量"`
	PublishedAt *time.Time     `json:"publishedAt" gorm:"comment:发布时间"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

func (CmsArticle) TableName() string {
	return "cms_articles"
}

// CmsTag 标签
type CmsTag struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"uniqueIndex;size:64;not null;comment:标签名"`
	Slug      string    `json:"slug" gorm:"uniqueIndex;size:64;comment:URL别名"`
	Color     string    `json:"color" gorm:"size:20;comment:标签颜色"`
	CreatedAt time.Time `json:"createdAt"`
}

func (CmsTag) TableName() string {
	return "cms_tags"
}

// CmsCategoryCreateRequest 创建分类
type CmsCategoryCreateRequest struct {
	ParentID uint   `json:"parentId"`
	Name     string `json:"name" binding:"required,max=128"`
	Slug     string `json:"slug" binding:"max=128"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status" binding:"oneof=1 2"`
	Remark   string `json:"remark" binding:"max=500"`
}

// CmsArticleCreateRequest 创建文章
type CmsArticleCreateRequest struct {
	Title      string `json:"title" binding:"required,max=255"`
	Summary    string `json:"summary" binding:"max=500"`
	Content    string `json:"content"`
	Cover      string `json:"cover"`
	CategoryID uint   `json:"categoryId"`
	TagIDs     []uint `json:"tagIds"`
	Status     int    `json:"status" binding:"oneof=1 2 3"`
}

// CmsArticleUpdateRequest 更新文章
type CmsArticleUpdateRequest struct {
	Title      string `json:"title" binding:"required,max=255"`
	Summary    string `json:"summary" binding:"max=500"`
	Content    string `json:"content"`
	Cover      string `json:"cover"`
	CategoryID uint   `json:"categoryId"`
	TagIDs     []uint `json:"tagIds"`
	Status     int    `json:"status" binding:"omitempty,oneof=1 2 3"`
}

// CmsTagCreateRequest 创建标签
type CmsTagCreateRequest struct {
	Name  string `json:"name" binding:"required,max=64"`
	Slug  string `json:"slug" binding:"max=64"`
	Color string `json:"color" binding:"max=20"`
}
