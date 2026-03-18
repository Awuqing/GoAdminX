package service

import (
	"errors"

	"admin-server/model"
	"admin-server/repository"
)

type RoleService struct {
	roleRepo *repository.RoleRepository
	menuRepo *repository.MenuRepository
}

func NewRoleService() *RoleService {
	return &RoleService{
		roleRepo: repository.NewRoleRepository(),
		menuRepo: repository.NewMenuRepository(),
	}
}

// List 获取角色列表
func (s *RoleService) List(page, pageSize int, keyword string) ([]model.Role, int64, error) {
	return s.roleRepo.List(page, pageSize, keyword)
}

// ListAll 获取所有角色
func (s *RoleService) ListAll() ([]model.Role, error) {
	return s.roleRepo.ListAll()
}

// GetByID 获取角色详情
func (s *RoleService) GetByID(id uint) (*model.Role, error) {
	return s.roleRepo.FindByID(id)
}

// Create 创建角色
func (s *RoleService) Create(req *model.RoleCreateRequest) error {
	if s.roleRepo.ExistsByRoleKey(req.RoleKey) {
		return errors.New("角色标识已存在")
	}

	role := &model.Role{
		RoleKey:  req.RoleKey,
		RoleName: req.RoleName,
		Sort:     req.Sort,
		Status:   req.Status,
		Remark:   req.Remark,
	}

	if err := s.roleRepo.Create(role); err != nil {
		return err
	}

	// 分配菜单
	if len(req.MenuIDs) > 0 {
		menus, err := s.menuRepo.FindByIDs(req.MenuIDs)
		if err != nil {
			return err
		}
		return s.roleRepo.SetMenus(role.ID, menus)
	}

	return nil
}

// Update 更新角色
func (s *RoleService) Update(id uint, req *model.RoleUpdateRequest) error {
	role, err := s.roleRepo.FindByID(id)
	if err != nil {
		return errors.New("角色不存在")
	}

	if role.RoleKey == "admin" {
		return errors.New("不能修改超级管理员角色")
	}

	role.RoleName = req.RoleName
	role.Sort = req.Sort
	if req.Status > 0 {
		role.Status = req.Status
	}
	role.Remark = req.Remark

	if err := s.roleRepo.Update(role); err != nil {
		return err
	}

	// 更新菜单
	if req.MenuIDs != nil {
		menus, err := s.menuRepo.FindByIDs(req.MenuIDs)
		if err != nil {
			return err
		}
		return s.roleRepo.SetMenus(id, menus)
	}

	return nil
}

// Delete 删除角色
func (s *RoleService) Delete(id uint) error {
	role, err := s.roleRepo.FindByID(id)
	if err != nil {
		return errors.New("角色不存在")
	}
	if role.RoleKey == "admin" {
		return errors.New("不能删除超级管理员角色")
	}
	return s.roleRepo.Delete(id)
}
