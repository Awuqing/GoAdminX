package service

import (
	"errors"

	"admin-server/model"
	"admin-server/repository"
)

type MenuService struct {
	menuRepo *repository.MenuRepository
}

func NewMenuService() *MenuService {
	return &MenuService{
		menuRepo: repository.NewMenuRepository(),
	}
}

// ListTree 获取菜单树
func (s *MenuService) ListTree() ([]model.Menu, error) {
	menus, err := s.menuRepo.ListAll()
	if err != nil {
		return nil, err
	}
	return buildMenuTree(menus, 0), nil
}

// ListAll 获取所有菜单（平铺）
func (s *MenuService) ListAll() ([]model.Menu, error) {
	return s.menuRepo.ListAll()
}

// GetByID 获取菜单详情
func (s *MenuService) GetByID(id uint) (*model.Menu, error) {
	return s.menuRepo.FindByID(id)
}

// Create 创建菜单
func (s *MenuService) Create(req *model.MenuCreateRequest) error {
	menu := &model.Menu{
		ParentID:   req.ParentID,
		MenuType:   req.MenuType,
		Title:      req.Title,
		Name:       req.Name,
		Path:       req.Path,
		Component:  req.Component,
		Icon:       req.Icon,
		Sort:       req.Sort,
		Permission: req.Permission,
		Visible:    req.Visible,
		Status:     req.Status,
	}
	return s.menuRepo.Create(menu)
}

// Update 更新菜单
func (s *MenuService) Update(id uint, req *model.MenuUpdateRequest) error {
	menu, err := s.menuRepo.FindByID(id)
	if err != nil {
		return errors.New("菜单不存在")
	}

	menu.ParentID = req.ParentID
	menu.MenuType = req.MenuType
	menu.Title = req.Title
	menu.Name = req.Name
	menu.Path = req.Path
	menu.Component = req.Component
	menu.Icon = req.Icon
	menu.Sort = req.Sort
	menu.Permission = req.Permission
	if req.Visible > 0 {
		menu.Visible = req.Visible
	}
	if req.Status > 0 {
		menu.Status = req.Status
	}

	return s.menuRepo.Update(menu)
}

// Delete 删除菜单
func (s *MenuService) Delete(id uint) error {
	if s.menuRepo.HasChildren(id) {
		return errors.New("存在子菜单，无法删除")
	}
	return s.menuRepo.Delete(id)
}
