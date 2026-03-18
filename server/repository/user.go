package repository

import (
	"admin-server/global"
	"admin-server/model"

	"gorm.io/gorm"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// FindByUsername 根据用户名查找用户
func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var user model.User
	err := global.DB.Preload("Roles").Preload("Department").
		Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID 根据ID查找用户
func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := global.DB.Preload("Roles").Preload("Department").
		Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// List 获取用户列表
func (r *UserRepository) List(page, pageSize int, keyword string, deptID uint, status int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	db := global.DB.Model(&model.User{})

	if keyword != "" {
		db = db.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if deptID > 0 {
		db = db.Where("department_id = ?", deptID)
	}
	if status > 0 {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := db.Preload("Roles").Preload("Department").
		Offset(offset).Limit(pageSize).
		Order("id DESC").
		Find(&users).Error

	return users, total, err
}

// Create 创建用户
func (r *UserRepository) Create(user *model.User) error {
	return global.DB.Create(user).Error
}

// Update 更新用户
func (r *UserRepository) Update(user *model.User) error {
	return global.DB.Save(user).Error
}

// Delete 删除用户
func (r *UserRepository) Delete(id uint) error {
	return global.DB.Transaction(func(tx *gorm.DB) error {
		// 清除用户角色关联
		if err := tx.Exec("DELETE FROM user_roles WHERE user_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&model.User{}, id).Error
	})
}

// UpdateStatus 更新用户状态
func (r *UserRepository) UpdateStatus(id uint, status int) error {
	return global.DB.Model(&model.User{}).Where("id = ?", id).
		Update("status", status).Error
}

// UpdatePassword 更新密码
func (r *UserRepository) UpdatePassword(id uint, password string) error {
	return global.DB.Model(&model.User{}).Where("id = ?", id).
		Update("password", password).Error
}

// SetRoles 设置用户角色
func (r *UserRepository) SetRoles(userID uint, roles []model.Role) error {
	user := model.User{ID: userID}
	return global.DB.Model(&user).Association("Roles").Replace(roles)
}

// ExistsByUsername 检查用户名是否存在
func (r *UserRepository) ExistsByUsername(username string, excludeID ...uint) bool {
	var count int64
	db := global.DB.Model(&model.User{}).Where("username = ?", username)
	if len(excludeID) > 0 {
		db = db.Where("id != ?", excludeID[0])
	}
	db.Count(&count)
	return count > 0
}
