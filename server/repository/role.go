package repository

import (
	"admin-server/global"
	"admin-server/model"

	"gorm.io/gorm"
)

type RoleRepository struct{}

func NewRoleRepository() *RoleRepository {
	return &RoleRepository{}
}

// FindByID 根据ID查找角色
func (r *RoleRepository) FindByID(id uint) (*model.Role, error) {
	var role model.Role
	err := global.DB.Preload("Menus").Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// FindByIDs 根据ID列表查找角色
func (r *RoleRepository) FindByIDs(ids []uint) ([]model.Role, error) {
	var roles []model.Role
	err := global.DB.Where("id IN ?", ids).Find(&roles).Error
	return roles, err
}

// FindByRoleKey 根据角色标识查找
func (r *RoleRepository) FindByRoleKey(roleKey string) (*model.Role, error) {
	var role model.Role
	err := global.DB.Where("role_key = ?", roleKey).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// List 获取角色列表
func (r *RoleRepository) List(page, pageSize int, keyword string) ([]model.Role, int64, error) {
	var roles []model.Role
	var total int64

	db := global.DB.Model(&model.Role{})

	if keyword != "" {
		db = db.Where("role_name LIKE ? OR role_key LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := db.Offset(offset).Limit(pageSize).Order("sort ASC, id ASC").Find(&roles).Error
	return roles, total, err
}

// ListAll 获取所有启用的角色
func (r *RoleRepository) ListAll() ([]model.Role, error) {
	var roles []model.Role
	err := global.DB.Where("status = 1").Order("sort ASC").Find(&roles).Error
	return roles, err
}

// Create 创建角色
func (r *RoleRepository) Create(role *model.Role) error {
	return global.DB.Create(role).Error
}

// Update 更新角色
func (r *RoleRepository) Update(role *model.Role) error {
	return global.DB.Save(role).Error
}

// Delete 删除角色
func (r *RoleRepository) Delete(id uint) error {
	return global.DB.Transaction(func(tx *gorm.DB) error {
		// 检查角色是否被用户使用
		var count int64
		tx.Table("user_roles").Where("role_id = ?", id).Count(&count)
		if count > 0 {
			return gorm.ErrRecordNotFound // 角色被使用中
		}
		// 清除角色菜单关联
		if err := tx.Exec("DELETE FROM role_menus WHERE role_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Role{}, id).Error
	})
}

// SetMenus 设置角色菜单
func (r *RoleRepository) SetMenus(roleID uint, menus []model.Menu) error {
	role := model.Role{ID: roleID}
	return global.DB.Model(&role).Association("Menus").Replace(menus)
}

// ExistsByRoleKey 检查角色标识是否存在
func (r *RoleRepository) ExistsByRoleKey(roleKey string, excludeID ...uint) bool {
	var count int64
	db := global.DB.Model(&model.Role{}).Where("role_key = ?", roleKey)
	if len(excludeID) > 0 {
		db = db.Where("id != ?", excludeID[0])
	}
	db.Count(&count)
	return count > 0
}
