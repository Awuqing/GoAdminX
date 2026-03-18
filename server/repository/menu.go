package repository

import (
	"admin-server/global"
	"admin-server/model"
)

type MenuRepository struct{}

func NewMenuRepository() *MenuRepository {
	return &MenuRepository{}
}

// FindByID 根据ID查找菜单
func (r *MenuRepository) FindByID(id uint) (*model.Menu, error) {
	var menu model.Menu
	err := global.DB.Where("id = ?", id).First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

// FindByIDs 根据ID列表查找菜单
func (r *MenuRepository) FindByIDs(ids []uint) ([]model.Menu, error) {
	var menus []model.Menu
	err := global.DB.Where("id IN ?", ids).Find(&menus).Error
	return menus, err
}

// ListAll 获取所有菜单
func (r *MenuRepository) ListAll() ([]model.Menu, error) {
	var menus []model.Menu
	err := global.DB.Order("sort ASC, id ASC").Find(&menus).Error
	return menus, err
}

// ListByRoleIDs 根据角色ID获取菜单
func (r *MenuRepository) ListByRoleIDs(roleIDs []uint) ([]model.Menu, error) {
	var menus []model.Menu
	err := global.DB.Distinct().
		Joins("JOIN role_menus ON role_menus.menu_id = sys_menus.id").
		Where("role_menus.role_id IN ?", roleIDs).
		Order("sort ASC, id ASC").
		Find(&menus).Error
	return menus, err
}

// Create 创建菜单
func (r *MenuRepository) Create(menu *model.Menu) error {
	return global.DB.Create(menu).Error
}

// Update 更新菜单
func (r *MenuRepository) Update(menu *model.Menu) error {
	return global.DB.Save(menu).Error
}

// Delete 删除菜单
func (r *MenuRepository) Delete(id uint) error {
	// 检查是否有子菜单
	var count int64
	global.DB.Model(&model.Menu{}).Where("parent_id = ?", id).Count(&count)
	if count > 0 {
		return ErrHasChildren
	}
	return global.DB.Delete(&model.Menu{}, id).Error
}

// HasChildren 检查是否有子菜单
func (r *MenuRepository) HasChildren(id uint) bool {
	var count int64
	global.DB.Model(&model.Menu{}).Where("parent_id = ?", id).Count(&count)
	return count > 0
}
