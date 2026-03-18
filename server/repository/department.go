package repository

import (
	"admin-server/global"
	"admin-server/model"
)

type DepartmentRepository struct{}

func NewDepartmentRepository() *DepartmentRepository {
	return &DepartmentRepository{}
}

// FindByID 根据ID查找部门
func (r *DepartmentRepository) FindByID(id uint) (*model.Department, error) {
	var dept model.Department
	err := global.DB.Where("id = ?", id).First(&dept).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

// ListAll 获取所有部门
func (r *DepartmentRepository) ListAll() ([]model.Department, error) {
	var depts []model.Department
	err := global.DB.Order("sort ASC, id ASC").Find(&depts).Error
	return depts, err
}

// Create 创建部门
func (r *DepartmentRepository) Create(dept *model.Department) error {
	return global.DB.Create(dept).Error
}

// Update 更新部门
func (r *DepartmentRepository) Update(dept *model.Department) error {
	return global.DB.Save(dept).Error
}

// Delete 删除部门
func (r *DepartmentRepository) Delete(id uint) error {
	// 检查是否有子部门
	var count int64
	global.DB.Model(&model.Department{}).Where("parent_id = ?", id).Count(&count)
	if count > 0 {
		return ErrHasChildren
	}
	// 检查部门下是否有用户
	global.DB.Model(&model.User{}).Where("department_id = ?", id).Count(&count)
	if count > 0 {
		return ErrHasUsers
	}
	return global.DB.Delete(&model.Department{}, id).Error
}
